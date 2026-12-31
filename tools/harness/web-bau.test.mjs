// Gegenproben zur Sperre nurEigeneDateien in vite.config.ts, gestartet von make web-bundle-check.
import assert from 'node:assert/strict';
import { mkdtempSync, rmSync, writeFileSync } from 'node:fs';
import { tmpdir } from 'node:os';
import { join } from 'node:path';
import { test } from 'node:test';
import { fileURLToPath } from 'node:url';

const ui = fileURLToPath(new URL('../../src/adapters/driving/web/ui', import.meta.url));
const { build } = await import(join(ui, 'node_modules/vite/dist/node/index.js'));

const baue = (mehr = {}, eingang = {}) =>
  build({ root: ui, logLevel: 'silent', build: { write: false, ...eingang }, ...mehr });

test('Bau aus eigenen Dateien gelingt', () => baue());

test('Modul von außerhalb bricht den Bau ab', async (t) => {
  const dir = mkdtempSync(join(tmpdir(), 'web-'));
  t.after(() => rmSync(dir, { recursive: true }));
  writeFileSync(join(dir, 'fremd.js'), 'console.log(7)');
  await assert.rejects(baue({}, { rolldownOptions: { input: join(dir, 'fremd.js') } }), /gehört nicht zu den ausgelieferten Quellen/);
});

test('Browsertest als Modul bricht den Bau ab', () =>
  assert.rejects(
    baue({}, { rolldownOptions: { input: join(ui, 'browsertest/umgebung.ts?raw') } }),
    /gehört nicht zu den ausgelieferten Quellen/,
  ));

for (const originalFileName of ['../x.png', '/x.png', 'browsertest/x.png']) {
  test(`Datei ${originalFileName} bricht den Bau ab`, () => {
    const plugin = {
      name: 'fremde-datei',
      buildStart() {
        this.emitFile({ type: 'asset', name: 'x.png', originalFileName, source: 'x' });
      },
    };
    return assert.rejects(baue({ plugins: [plugin] }), /gehört nicht zu den ausgelieferten Quellen/);
  });
}
