// Gegenproben zu web-suche.mjs und web-installation.mjs, gestartet von make web-check.
import assert from 'node:assert/strict';
import { mkdirSync, mkdtempSync, rmSync, symlinkSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { dirname, join } from 'node:path';
import { test } from 'node:test';

import { pruefeInstallation, pruefeLockfile } from './web-installation.mjs';
import { fremdeEinbindungen, suche, sucheIn } from './web-suche.mjs';

for (const text of [
  '{@html x}', '{ @html x}', 'a.innerHTML = b', 'a.outerHTML', 'a.insertAdjacentHTML(b)', 'a.setHTMLUnsafe(b)',
  'r.createContextualFragment(b)', 'new DOMParser()', '<iframe srcdoc="x">', 'document.write(x)',
  'document\n  .writeln(x)', 'eval(x)', 'globalThis.eval', 'new Function(x)', 'Function(x)',
  '<p style="color: red">', '<p\nstyle = "x">', '<p STYLE=x>', '<p style={x}>', '<svelte:options css="injected" />',
  "css: 'injected'", 'createRawSnippet(f)', 'document["write"](x)', 'f.contentDocument?.write(x)', 'document?.[`write`]',
  'warningFilter: f', "@import 'a.css'", 'onwarn() {}', '<p>\n  <style>p {}</style></p>',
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

function ablage(t, dateien) {
  const dir = mkdtempSync(join(tmpdir(), 'web-'));
  t.after(() => rmSync(dir, { recursive: true }));
  for (const [pfad, inhalt] of Object.entries(dateien)) {
    mkdirSync(dirname(join(dir, pfad)), { recursive: true });
    writeFileSync(join(dir, pfad), typeof inhalt === 'string' ? inhalt : JSON.stringify(inhalt));
  }
  return dir;
}

test('Suche liest alle Dateien außer Paketen und Lockfile', (t) => {
  const dir = ablage(t, {
    'src/.a/b.ts': 'eval', 'c.json': 'eval', 'package-lock.json': 'eval', 'node_modules/x/y.js': 'eval',
    'src/node_modules/z.js': 'eval',
  });
  symlinkSync('/tmp', join(dir, 'link'));
  assert.equal(sucheIn(dir).length, 4);
});

test('Suche meldet eine Konfiguration von Svelte', (t) =>
  assert.equal(sucheIn(ablage(t, { 'a.ts': '', 'svelte.config.js': '' })).length, 1));

test('Suche ohne Datei ist ein Befund', (t) => assert.equal(sucheIn(ablage(t, {})).length, 1));

const summe = `sha512-${'A'.repeat(86)}==`;
const quelle = 'https://registry.npmjs.org/a/-/a-1.0.0.tgz';
const eintrag = (mehr) => ({ version: '1.0.0', resolved: quelle, integrity: summe, ...mehr });
const projekt = (t, { a = {}, vermerk = {}, mehr = {}, paket = '1.0.0', felder = {} } = {}) =>
  ablage(t, {
    'package.json': { devDependencies: { a: paket }, ...felder },
    'package-lock.json': {
      packages: {
        '': { devDependencies: { a: '1.0.0' } },
        'node_modules/a': eintrag(a),
        'node_modules/@s/b': eintrag({ optional: true, resolved: 'https://registry.npmjs.org/@s/b/-/b-1.0.0.tgz' }),
      },
    },
    'node_modules/.package-lock.json': { packages: { 'node_modules/a': eintrag(vermerk) } },
    'node_modules/a/package.json': { version: '1.0.0' },
    ...mehr,
  });

test('passende Installation ist ohne Befund', (t) => {
  const dir = projekt(t);
  assert.deepEqual([...pruefeLockfile(dir), ...pruefeInstallation(dir)], []);
});

for (const [name, abweichung] of Object.entries({
  'andere Fassung in package.json': { paket: '2.0.0' },
  'fremde Quelle': { a: { resolved: 'https://example.org/a.tgz' } },
  'Archiv eines anderen Pakets': { a: { resolved: 'https://registry.npmjs.org/b/-/b-1.0.0.tgz' } },
  'Archiv einer anderen Fassung': { a: { resolved: 'https://registry.npmjs.org/a/-/a-1.0.1.tgz' } },
  'overrides': { felder: { overrides: { a: '1.0.0' } } },
  'fehlende Quelle': { a: { resolved: undefined } },
  'fehlende Prüfsumme': { a: { integrity: undefined } },
})) {
  test(`Lockfile: ${name}`, (t) => assert.equal(pruefeLockfile(projekt(t, abweichung)).length, 1));
}

for (const [name, abweichung] of Object.entries({
  'anderer Stand im Lockfile': { a: { version: '1.0.1' } },
  'andere Prüfsumme': { vermerk: { integrity: 'x' } },
  'andere Fassung auf der Platte': { mehr: { 'node_modules/a/package.json': { version: '3.0.0' } } },
  'fremdes Paket': { mehr: { 'node_modules/c/package.json': { version: '1.0.0' } } },
  'fremdes Paket mit Namensraum': { mehr: { 'node_modules/@s/c/package.json': { version: '1.0.0' } } },
  'fremdes Paket in einem Paket': { mehr: { 'node_modules/a/node_modules/c/package.json': { version: '1.0.0' } } },
})) {
  test(`Installation: ${name}`, (t) => assert.equal(pruefeInstallation(projekt(t, abweichung)).length, 1));
}

test('Installation: Paket und Vermerk fehlen', (t) => {
  const dir = projekt(t);
  rmSync(join(dir, 'node_modules/a'), { recursive: true });
  assert.deepEqual(pruefeInstallation(dir), ['node_modules/a fehlt']);
  rmSync(join(dir, 'node_modules'), { recursive: true });
  assert.deepEqual(pruefeInstallation(dir), ['Pakete sind nicht installiert']);
});
