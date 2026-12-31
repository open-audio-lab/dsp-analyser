// browser-ergebnis — haelt die Pins der Browser und das Ergebnis des Browsertests gegen das Soll.
//
// ZUSAGE: pins vergleicht Versionen und Archivadressen mit den Angaben der installierten Fassung
// von Playwright. ergebnis verlangt, dass jede Testdatei Faelle hat und jeder Fall in jeder
// Kombination aus Browser und Breite genau einmal lief und bestand. Ein uebersprungener, als
// fehlschlagend erwarteter oder wiederholter Fall ist ein Befund.
//
// KOPPLUNG: Gelesen werden browsers.json aus playwright-core und der JSON-Bericht von Playwright.
//
// GRENZE: Ein Fall, den die Konfiguration mit grep ausblendet, fehlt auch im Bericht.
//
// AUSGAENGE: 0 passt · 1 Befund oder unlesbare Datei.
import { readFileSync, readdirSync, realpathSync } from 'node:fs';
import { dirname, join } from 'node:path';
import { argv, env, exit } from 'node:process';
import { fileURLToPath } from 'node:url';

const kombinationen = ['chromium-1280', 'chromium-360', 'firefox-1280', 'firefox-360'];

export function pruefePins(angaben, pins) {
  const befunde = [];
  const adressen = {
    chromium: (b) => `https://cdn.playwright.dev/builds/cft/${b.browserVersion}/linux64/chrome-linux64.zip`,
    firefox: (b) =>
      `https://cdn.playwright.dev/dbazure/download/playwright/builds/firefox/${b.revision}/firefox-ubuntu-24.04.zip`,
  };
  for (const [name, adresse] of Object.entries(adressen)) {
    const soll = angaben.browsers.find((b) => b.name === name);
    const [version, , archiv] = pins[name].split(' ');
    if (!soll) befunde.push(`${name}: Playwright nennt diesen Browser nicht`);
    else {
      if (version !== soll.browserVersion) befunde.push(`${name}: Pin ${version}, Playwright nennt ${soll.browserVersion}`);
      if (archiv !== adresse(soll)) befunde.push(`${name}: Archiv ${archiv}, erwartet ${adresse(soll)}`);
    }
  }
  return befunde;
}

export function pruefeErgebnis(bericht, dateien) {
  const faelle = new Map();
  const sammle = (suite, datei, titel) => {
    for (const spec of suite.specs ?? []) {
      const name = [...titel, spec.title].join(' › ');
      const fall = faelle.get(`${datei}: ${name}`) ?? [];
      faelle.set(`${datei}: ${name}`, [...fall, ...spec.tests]);
    }
    for (const s of suite.suites ?? []) sammle(s, datei, [...titel, s.title]);
  };
  for (const suite of bericht.suites) sammle(suite, suite.file, []);

  const befunde = bericht.errors.map((f) => `Fehler ausserhalb eines Falls: ${f.message}`);
  if (dateien.length === 0) befunde.push('keine Testdatei gefunden');
  for (const datei of dateien) {
    if (![...faelle.keys()].some((f) => f.startsWith(`${datei}: `))) befunde.push(`${datei}: kein Fall gelaufen`);
  }
  for (const [name, laeufe] of faelle) {
    const ist = laeufe.map((l) => l.projectName).sort();
    if (ist.join() !== kombinationen.join()) befunde.push(`${name}: gelaufen in ${ist.join(', ') || 'keiner Kombination'}`);
    for (const l of laeufe) {
      const stand = l.results.map((r) => r.status).join(', ') || 'nicht gelaufen';
      if (l.expectedStatus !== 'passed') {
        befunde.push(`${name} in ${l.projectName}: im Test als ${l.expectedStatus} vorgesehen, verlangt ist passed`);
      } else if (stand !== 'passed') befunde.push(`${name} in ${l.projectName}: ${stand}, verlangt ist passed`);
    }
  }
  return befunde;
}

const lies = (pfad) => JSON.parse(readFileSync(pfad, 'utf8'));

// angaben folgt den Verweisen von pnpm bis zu playwright-core.
function angaben(ui) {
  const test = realpathSync(join(ui, 'node_modules/@playwright/test'));
  const playwright = realpathSync(join(test, '../../playwright'));
  return lies(join(dirname(playwright), 'playwright-core/browsers.json'));
}

if (argv[1] === fileURLToPath(import.meta.url)) {
  const [, , art, pfad, tests] = argv;
  try {
    const befunde =
      art === 'pins'
        ? pruefePins(angaben(pfad), { chromium: env.CHROMIUM_PIN, firefox: env.FIREFOX_PIN })
        : pruefeErgebnis(lies(pfad), readdirSync(tests).filter((d) => d.endsWith('.pw.ts')));
    for (const b of befunde) console.error(`browser: BEFUND ${b}`);
    exit(befunde.length === 0 ? 0 : 1);
  } catch (fehler) {
    console.error(`browser: BEFUND ${fehler.message}`);
    exit(1);
  }
}
