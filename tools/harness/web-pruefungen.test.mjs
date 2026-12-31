// Gegenproben zu web-suche.mjs und web-installation.mjs, gestartet von make web-check.
import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, rmSync, symlinkSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { test } from 'node:test';

import { pruefeInstallation, pruefeLockfile } from './web-installation.mjs';
import { falscherOrt, fremdeEinbindungen, suche, sucheIn } from './web-suche.mjs';

for (const text of [
  '{@html x}', '{ @html x}', 'a.innerHTML = b', 'a.outerHTML', 'a.insertAdjacentHTML(b)', 'a.setHTMLUnsafe(b)',
  'r.createContextualFragment(b)', 'new DOMParser()', '<iframe srcdoc="x">', 'document.write(x)',
  'document\n  .writeln(x)', 'eval(x)', 'globalThis.eval', 'new Function(x)', 'Function(x)',
  '<p style="color: red">', '<p\nstyle = "x">', '<p STYLE=x>', '<p style={x}>', '<svelte:options css="injected" />',
  "css: 'injected'", 'createRawSnippet(f)', 'document["write"](x)', 'f.contentDocument?.write(x)', 'document?.[`write`]',
  'warningFilter: f', "@import 'a.css'", 'onwarn() {}', '<p>\n  <style>p {}</style></p>',
  "import.meta.glob('../x')", 'import.meta["glob"](x)',
  '// @ts-ignore', '// @ts-nocheck', '// @ts-expect-error', '<!-- svelte-ignore x -->',
]) {
  test(`Suche meldet ${JSON.stringify(text)}`, () => assert.equal(suche('a.svelte', text).length, 1));
}

for (const text of [
  '<p style:color={x}>', '<style>p { color: red }</style>', 'const style = x', 'function (a) {}', 'evaluate(x)',
  'let f: Function', 'let { style } = $props()', '<p title={style}>', "css: 'external'", 'element.textContent = x',
]) {
  test(`Suche übergeht ${JSON.stringify(text)}`, () => assert.deepEqual(suche('a.svelte', text), []));
}

for (const text of [
  "import x from 'fremd'", "import 'fremd/a.css'", "import('fremd')", "export * from 'fremd'", "require('fremd')",
  "import x from '../../a'", "import '/a'", "import fs from 'node:fs'", "import x from '../node_modules/fremd/i.js'",
  "import 'svelte/../fremd'", "import 'sveltekit'", ".a { composes: b from '../../b.css' }", "@value c from 'fremd/c.css';",
  "import {\n  a,\n} from 'fremd'", 'import x from "fremd"',
]) {
  test(`Einbindung gemeldet ${JSON.stringify(text)}`, () =>
    assert.equal(fremdeEinbindungen('src/a.ts', text, ['svelte']).length, 1));
}

for (const text of [
  "import { mount } from 'svelte'", "import x from 'svelte/store'", "import './a.css'", "import x from '../a'",
  ".a { composes: b from './b.css' }", 'Array.from(x)', 'import.meta.env',
]) {
  test(`Einbindung zulässig ${JSON.stringify(text)}`, () =>
    assert.deepEqual(fremdeEinbindungen('src/a.ts', text, ['svelte']), []));
}

for (const text of [
  "test.skip('a')", "test.step.skip('a')", 'test.fixme()', "test.fail('a')", "test.only('a')", 'async ({ playwright }) => {}',
  'chromium.launch()', 'x.connectOverCDP(y)', 'test.step["skip"](x)', 'test.use({})', 'test.extend({})',
]) {
  test(`Suche im Browsertest meldet ${JSON.stringify(text)}`, () => {
    assert.equal(suche('browsertest/a.pw.ts', text).length, 1);
    assert.equal(suche('src/a.ts', text).length, 0);
  });
}

for (const [datei, name] of [
  ['src/a.ts', '@playwright/test'], ['src/a.ts', '@types/node'], ['src/a.ts', '../browsertest/umgebung'],
  ['browsertest/a.pw.ts', '@playwright/test'], ['browsertest/a.pw.ts', 'node:child_process'],
  ['browsertest/umgebung.ts', 'node:fs'], ['browsertest/umgebung.ts', '@playwright/test/reporter'],
  ['browsertest/playwright.config.ts', 'node:net'], ['browsertest/umgebung.ts', '../src/api'],
]) {
  test(`Einbindung gemeldet: ${name} in ${datei}`, () =>
    assert.equal(fremdeEinbindungen(datei, `import '${name}'`, ['@playwright/test', '@types/node']).length, 1));
}

for (const [datei, name] of [
  ['browsertest/umgebung.ts', '@playwright/test'], ['browsertest/umgebung.ts', 'node:child_process'],
  ['browsertest/umgebung.ts', 'node:net'], ['browsertest/playwright.config.ts', '@playwright/test'],
  ['browsertest/a.pw.ts', './umgebung'],
]) {
  test(`Einbindung zulässig: ${name} in ${datei}`, () =>
    assert.deepEqual(fremdeEinbindungen(datei, `import '${name}'`, ['@playwright/test']), []));
}

for (const datei of [
  'src/a.spec.ts', 'src/a.test.js', 'a.test.ts', 'src/a.pw.ts', 'browsertest/a.ts', 'browsertest/a.test.ts',
  'browsertest/b/a.pw.ts', 'browsertest/a.pw.js', 'browsertest/package.json',
]) {
  test(`Ort gemeldet: ${datei}`, () => assert.equal(falscherOrt(datei).length, 1));
}

for (const datei of ['src/a.test.ts', 'src/b/a.test.ts', 'src/a.ts', 'browsertest/a.pw.ts', 'browsertest/umgebung.ts']) {
  test(`Ort zulässig: ${datei}`, () => assert.deepEqual(falscherOrt(datei), []));
}

function ablage(t, dateien) {
  const dir = mkdtempSync(join(tmpdir(), 'web-'));
  t.after(() => rmSync(dir, { recursive: true }));
  for (const [pfad, inhalt] of Object.entries(dateien)) {
    mkdirSync(dirname(join(dir, pfad)), { recursive: true });
    writeFileSync(join(dir, pfad), typeof inhalt === 'string' ? inhalt : JSON.stringify(inhalt));
  }
  return dir;
}

test('Suche meldet einen Verweis auf den Browsertest', () => {
  const text = "new URL('../browsertest/umgebung.ts?inline', import.meta.url)";
  assert.equal(suche('src/a.ts', text).length, 1);
  assert.equal(suche('browsertest/umgebung.ts', text).length, 0);
});

test('Suche liest alle Dateien außer Paketen und Lockfile', (t) => {
  const dir = ablage(t, {
    'src/.a/b.ts': 'eval', 'c.json': 'eval', 'pnpm-lock.yaml': 'eval', 'node_modules/x/y.js': 'eval',
    'src/node_modules/z.js': 'eval',
  });
  symlinkSync('/tmp', join(dir, 'link'));
  assert.equal(sucheIn(dir).length, 4);
});

test('Suche meldet eine Konfiguration von Svelte', (t) =>
  assert.equal(sucheIn(ablage(t, { 'a.ts': '', 'svelte.config.js': '' })).length, 1));

test('Suche ohne Datei ist ein Befund', (t) => assert.equal(sucheIn(ablage(t, {})).length, 1));

const summe = `resolution: {integrity: sha512-${'A'.repeat(86)}==}`;
const lockfile = ({ fassung = '1.0.0', quelle = summe, kopf = "lockfileVersion: '9.0'", mehr = '' } = {}) => `${kopf}

importers:

  .:
    devDependencies:
      a:
        specifier: ${fassung}
        version: ${fassung}

packages:

  '@s/b@1.0.0':
    ${summe}
    os: [darwin]

  '@s/c@2.0.0':
    ${summe}

  a@${fassung}:
    ${quelle}
    engines: {node: '>=18'}
${mehr}
snapshots:

  a@${fassung}: {}
`;
const paketdatei = (name, version) => JSON.stringify({ name, version });
const projekt = (t, { einstellungen = 'hoist: false\n', paket = '1.0.0', lock = {}, vermerk = lock, mehr = {} } = {}) => {
  const dir = ablage(t, {
    'package.json': { devDependencies: { a: paket } },
    'pnpm-lock.yaml': lockfile(lock),
    'pnpm-workspace.yaml': einstellungen,
    'node_modules/.pnpm/lock.yaml': lockfile(vermerk),
    'node_modules/.pnpm/a@1.0.0/node_modules/a/package.json': paketdatei('a', '1.0.0'),
    'node_modules/.pnpm/@s+c@2.0.0_a@1.0.0/node_modules/@s/c/package.json': paketdatei('@s/c', '2.0.0'),
    ...mehr,
  });
  symlinkSync('.pnpm/a@1.0.0/node_modules/a', join(dir, 'node_modules/a'));
  return dir;
};

test('passende Installation ist ohne Befund', (t) => {
  const dir = projekt(t);
  assert.deepEqual([...pruefeLockfile(dir), ...pruefeInstallation(dir)], []);
});

for (const [name, abweichung] of Object.entries({
  'andere Fassung in package.json': { paket: '2.0.0' },
  'overrides in den Einstellungen': { einstellungen: 'hoist: false\noverrides:\n  a: 2.0.0\n' },
  'overrides mit Leerzeichen': { einstellungen: 'overrides :\n  a: 2.0.0\n' },
  'overrides in Anführungszeichen': { einstellungen: '"overrides":\n  a: 2.0.0\n' },
  'ausgelassene Pakete': { einstellungen: 'ignoredOptionalDependencies:\n  - a\n' },
  'Einstellungen in einer Zeile': { einstellungen: '{overrides: {a: 2.0.0}}\n' },
  'Datei .pnpmfile': { mehr: { '.pnpmfile.cjs': '' } },
  'fehlende Prüfsumme': { lock: { quelle: 'engines: {}' } },
  'andere Quelle': { lock: { quelle: summe.replace('}', ', tarball: https://example.org/a.tgz}') } },
  'Quelle aus git': { lock: { quelle: 'resolution: {commit: abc, repo: https://example.org/a, type: git}' } },
})) {
  test(`Lockfile: ${name}`, (t) => assert.equal(pruefeLockfile(projekt(t, abweichung)).length, 1));
}

for (const [name, lock] of Object.entries({
  'andere Version des Formats': { kopf: "lockfileVersion: '10.0'" },
  'zweites Dokument': { mehr: '---\n' },
})) {
  test(`Lockfile: ${name}`, (t) => assert.throws(() => pruefeLockfile(projekt(t, { lock })), /erwartete Form/));
}

for (const [name, abweichung] of Object.entries({
  'anderer Stand im Lockfile': { vermerk: { fassung: '1.0.1' } },
  'andere Fassung auf der Platte': {
    mehr: { 'node_modules/.pnpm/a@1.0.0/node_modules/a/package.json': paketdatei('a', '3.0.0') },
  },
  'anderes Paket auf der Platte': {
    mehr: { 'node_modules/.pnpm/a@1.0.0/node_modules/a/package.json': paketdatei('b', '1.0.0') },
  },
  'fremdes Paket in der Ablage': {
    mehr: { 'node_modules/.pnpm/d@1.0.0/node_modules/d/package.json': paketdatei('d', '1.0.0') },
  },
  'fremdes Paket oben': { mehr: { 'node_modules/d/package.json': paketdatei('d', '1.0.0') } },
  'fremdes Paket mit Namensraum': { mehr: { 'node_modules/@s/d/package.json': paketdatei('@s/d', '1.0.0') } },
})) {
  test(`Installation: ${name}`, (t) => assert.equal(pruefeInstallation(projekt(t, abweichung)).length, 1));
}

test('Installation: Paket, Verweis und Ablage fehlen', (t) => {
  const dir = projekt(t);
  rmSync(join(dir, 'node_modules/.pnpm/@s+c@2.0.0_a@1.0.0'), { recursive: true });
  assert.deepEqual(pruefeInstallation(dir), ['@s/c@2.0.0 fehlt']);
  rmSync(join(dir, 'node_modules/a'));
  assert.deepEqual(pruefeInstallation(dir), ['@s/c@2.0.0 fehlt', 'a fehlt']);
  rmSync(join(dir, 'node_modules'), { recursive: true });
  assert.deepEqual(pruefeInstallation(dir), ['Pakete sind nicht installiert']);
});
