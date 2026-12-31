// Umgebung der Browsertests: gestartetes Full-Programm, geprüfter Browser, gesperrtes Netz und
// überwachte Meldungen. Jeder Test bezieht test und expect von hier.
import { spawn } from 'node:child_process';
import { connect } from 'node:net';

import { test as basis, expect, type BrowserContext, type Page } from '@playwright/test';

export { expect };

export interface Programm {
  adresse: string;
  code: string;
  // Beendet das Programm mit Strg+C und liefert den Exitcode.
  beende: () => Promise<number | null>;
}

export interface Meldungen {
  alle: string[];
  // Lässt Meldungen dieser Form im laufenden Test zu.
  erwarte: (form: RegExp) => void;
}

function verbindungsfehler(host: string): Promise<string> {
  return new Promise((fertig) => {
    const verbindung = connect({ host, port: 80, timeout: 2000 });
    const ende = (ausgang: string) => {
      verbindung.destroy();
      fertig(ausgang);
    };
    verbindung.on('connect', () => ende('verbunden'));
    verbindung.on('timeout', () => ende('keine Antwort'));
    verbindung.on('error', (fehler: NodeJS.ErrnoException) => ende(fehler.code ?? fehler.message));
  });
}

// Der Name des Projekts nennt die Breite, tools/harness/browser-ergebnis.mjs hält die Namen fest.
function sollBreite(projekt: string): number {
  return Number(projekt.split('-')[1]);
}

export const test = basis.extend<
  { programm: Programm; meldungen: Meldungen; breite: void },
  { geprueft: void }
>({
  geprueft: [
    async ({ browser }, use, info) => {
      expect(browser.version(), 'Version des gestarteten Browsers').toBe(info.project.metadata['version']);
      // 192.0.2.1 ist eine Adresse für Dokumentation. Ohne Weg nach außen scheitert schon der Aufbau.
      expect(await verbindungsfehler('192.0.2.1'), 'externes Netz').toBe('ENETUNREACH');
      await use();
    },
    { scope: 'worker', auto: true },
  ],

  breite: [
    async ({ page }, use, info) => {
      expect(page.viewportSize()?.width, 'Breite der Seite').toBe(sollBreite(info.project.name));
      await use();
    },
    { auto: true },
  ],

  programm: async ({ browser, context: _ }, use, info) => {
    // Das Programm nennt den Startcode nur an einem Terminal.
    const prozess = spawn('script', ['-qec', 'exec "$PROGRAMM" web', '/dev/null'], { stdio: 'pipe' });
    let ausgabe = '';
    prozess.stdout.on('data', (text) => (ausgabe += String(text)));
    prozess.stderr.on('data', (text) => (ausgabe += String(text)));
    const schluss = new Promise<number | null>((fertig) => prozess.on('exit', fertig));
    const beende = () => {
      if (prozess.exitCode === null) prozess.stdin.write('\x03');
      return schluss;
    };

    await expect.poll(() => ausgabe, { message: 'Ausgabe des Programms', timeout: 8000 }).toContain('Strg+C');
    const adresse = /http:\/\/127\.0\.0\.1:\d+\//.exec(ausgabe)?.[0] ?? '';
    const code = /Startcode: (\S+)/.exec(ausgabe)?.[1] ?? '';
    expect([adresse, code], 'Adresse und Startcode').not.toContain('');
    await use({ adresse, code, beende });
    // Die Seiten schließen vor dem Programm, damit keine noch lädt, wenn es endet. Nach einem Fehler
    // bleiben sie für das Bild offen.
    if (info.status === 'passed') {
      for (const seite of browser.contexts().flatMap((k) => k.pages())) {
        await seite.evaluate(() => 0);
        await seite.close();
      }
    }
    expect(await beende(), 'Exitcode nach Strg+C').toBe(0);
  },

  meldungen: [
    async ({ browser, context }, use) => {
      const alle: string[] = [];
      const erwartet: RegExp[] = [];
      const ueberwache = (kontext: BrowserContext) => {
        kontext.on('console', (meldung) => alle.push(`${meldung.type()}: ${meldung.text()}`));
        kontext.on('weberror', (fehler) => alle.push(`Ausnahme: ${fehler.error().message}`));
      };
      ueberwache(context);
      browser.on('context', ueberwache);
      await use({ alle, erwarte: (form) => erwartet.push(form) });
      // Eine Antwort der Seite kommt nach ihren früheren Meldungen an.
      for (const seite of browser.contexts().flatMap((k) => k.pages())) await seite.evaluate(() => 0);
      browser.off('context', ueberwache);
      expect(alle.filter((text) => !erwartet.some((form) => form.test(text))), 'unerwartete Meldungen').toEqual([]);
    },
    { auto: true },
  ],
});

export async function tippe(seite: Page, text: string): Promise<void> {
  await seite.keyboard.press('Control+a');
  await seite.keyboard.type(text);
  await seite.keyboard.press('Enter');
}

// Öffnet die Sitzung und wartet auf die Ansicht „Einrichten“.
export async function oeffne(seite: Page, programm: Programm): Promise<void> {
  await seite.goto(programm.adresse);
  await expect(seite.getByLabel('Startcode')).toBeFocused();
  await tippe(seite, programm.code);
  await expect(seite.getByRole('heading', { name: 'Einrichten' })).toBeFocused();
}

// Prüft, dass nichts über den rechten Rand ragt und kein Wort mitten im Wort umbricht. An Binde-,
// Gedanken- und Schrägstrich und am weichen Trennzeichen darf es umbrechen.
export async function erwartePassendeBreite(seite: Page): Promise<void> {
  const zerteilt = await seite.evaluate(() => {
    const funde: string[] = [];
    const texte = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT);
    for (let knoten = texte.nextNode(); knoten !== null; knoten = texte.nextNode()) {
      for (const wort of (knoten.textContent ?? '').matchAll(/[^\s/\u2010-\u2015\u00ad-]+/g)) {
        const bereich = document.createRange();
        bereich.setStart(knoten, wort.index);
        bereich.setEnd(knoten, wort.index + wort[0].length);
        if (new Set([...bereich.getClientRects()].map((r) => r.top)).size > 1) funde.push(wort[0]);
      }
    }
    return funde;
  });
  expect(zerteilt, 'zerteilte Wörter').toEqual([]);
  const [inhalt, fenster] = await seite.evaluate(() => [document.documentElement.scrollWidth, innerWidth]);
  expect(fenster, 'Breite des Fensters').toBe(sollBreite(test.info().project.name));
  expect(inhalt, 'Breite des Inhalts').toBeLessThanOrEqual(fenster ?? 0);
}
