// Gegenproben zu browser-ergebnis.mjs, gestartet von make browser-check.
import assert from 'node:assert/strict';
import { test } from 'node:test';

import { pruefeErgebnis, pruefePins } from './browser-ergebnis.mjs';

const angaben = {
  browsers: [
    { name: 'chromium', revision: '1', browserVersion: '1.2.3' },
    { name: 'firefox', revision: '7', browserVersion: '4.5' },
  ],
};
const cft = 'https://cdn.playwright.dev/builds/cft/1.2.3/linux64/chrome-linux64.zip';
const bau = 'https://cdn.playwright.dev/dbazure/download/playwright/builds/firefox/7/firefox-ubuntu-24.04.zip';
const pins = { chromium: `1.2.3 aa ${cft}`, firefox: `4.5 bb ${bau}` };

test('passende Pins sind ohne Befund', () => assert.deepEqual(pruefePins(angaben, pins), []));

for (const [name, abweichung] of Object.entries({
  'andere Version': { chromium: `1.2.4 aa ${cft}` },
  'andere Baunummer': { firefox: `4.5 bb ${bau.replace('/7/', '/8/')}` },
  'andere Quelle': { chromium: `1.2.3 aa ${cft.replace('cdn.playwright.dev', 'example.org')}` },
})) {
  test(`Pins: ${name}`, () => assert.equal(pruefePins(angaben, { ...pins, ...abweichung }).length, 1));
}

test('Pins: Playwright nennt den Browser nicht', () => assert.equal(pruefePins({ browsers: [] }, pins).length, 2));

const alle = ['chromium-1280', 'chromium-360', 'firefox-1280', 'firefox-360'];
const lauf = (projectName, mehr = {}) => ({ projectName, expectedStatus: 'passed', results: [{ status: 'passed' }], ...mehr });
const bericht = (laeufe, errors = []) => ({
  errors,
  suites: [{ file: 'a.pw.ts', specs: [], suites: [{ title: 'Gruppe', specs: [{ title: 'Fall', tests: laeufe }] }] }],
});
const mitErstem = (mehr) => bericht(alle.map((p, i) => lauf(p, i === 0 ? mehr : {})));

test('vollständiges Ergebnis ist ohne Befund', () =>
  assert.deepEqual(pruefeErgebnis(bericht(alle.map((p) => lauf(p))), ['a.pw.ts']), []));

for (const [name, b] of Object.entries({
  'übersprungen': mitErstem({ expectedStatus: 'skipped', results: [{ status: 'skipped' }] }),
  'nicht gelaufen': mitErstem({ results: [] }),
  'gescheitert': mitErstem({ results: [{ status: 'failed' }] }),
  'Fehlschlag erwartet': mitErstem({ expectedStatus: 'failed', results: [{ status: 'failed' }] }),
  'erst im zweiten Anlauf bestanden': mitErstem({ results: [{ status: 'failed' }, { status: 'passed' }] }),
  'eine Kombination fehlt': bericht(alle.slice(1).map((p) => lauf(p))),
  'fremde Kombination': bericht([...alle, 'webkit'].map((p) => lauf(p))),
  'Fehler außerhalb': bericht(alle.map((p) => lauf(p)), [{ message: 'x' }]),
})) {
  test(`Ergebnis: ${name}`, () => assert.equal(pruefeErgebnis(b, ['a.pw.ts']).length, 1));
}

test('Ergebnis: Testdatei ohne Fall', () =>
  assert.equal(pruefeErgebnis(bericht(alle.map((p) => lauf(p))), ['a.pw.ts', 'b.pw.ts']).length, 1));
test('Ergebnis: keine Testdatei', () => assert.equal(pruefeErgebnis({ errors: [], suites: [] }, []).length, 1));
