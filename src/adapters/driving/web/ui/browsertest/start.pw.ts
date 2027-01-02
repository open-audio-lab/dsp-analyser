// Startseite im echten Browser, bedient nur über die Tastatur.
import { erwartePassendeBreite, expect, oeffne, test, tippe } from './umgebung';

// Chromium meldet eine abgelehnte Anfrage und eine fehlende Verbindung in der Konsole, Firefox nicht.
const abgelehnt = /^error: Failed to load resource: the server responded with a status of 401 /;
const ohneVerbindung = /^error: Failed to load resource: net::ERR_CONNECTION_REFUSED$/;

test('zeigt Rollen, Beschriftungen und Fokus', async ({ page, programm }) => {
  await page.goto(programm.adresse);
  await expect(page.getByLabel('Startcode')).toBeFocused();
  await expect(page.locator('body')).toMatchAriaSnapshot(`
    - banner:
      - status: Lokaler Betrieb · Keine Sitzung
    - main:
      - heading "Sitzung öffnen" [level=1]
      - textbox "Startcode"
      - button "Sitzung öffnen"
  `);
  await erwartePassendeBreite(page);
  // Die Farbe belegt, dass die Content Security Policy das eigene CSS zulässt.
  await expect(page.locator('body')).toHaveCSS('background-color', 'rgb(242, 246, 247)');

  await page.keyboard.press('Tab');
  const knopf = page.getByRole('button', { name: 'Sitzung öffnen' });
  await expect(knopf).toBeFocused();
  await expect(knopf).toHaveCSS('outline-style', 'solid');
});

test('öffnet die Sitzung nach einem falschen Code und behält sie beim Neuladen', async ({
  page,
  programm,
  meldungen,
}) => {
  meldungen.erwarte(abgelehnt);
  await page.goto(programm.adresse);
  await expect(page.getByLabel('Startcode')).toBeFocused();
  await tippe(page, 'falsch');
  await expect(page.getByRole('alert')).toContainText('ungültig oder verbraucht');
  await expect(page.getByLabel('Startcode')).toBeFocused();
  await erwartePassendeBreite(page);

  await tippe(page, programm.code);
  await expect(page.getByRole('status')).toContainText('Sitzung aktiv');
  await expect(page.getByRole('heading', { name: 'Einrichten' })).toBeFocused();
  expect(await page.content()).not.toContain(programm.code);
  expect(page.url()).toBe(programm.adresse);

  await page.reload();
  await expect(page.getByRole('status')).toContainText('Sitzung aktiv');
  await erwartePassendeBreite(page);
});

test('lehnt einen verbrauchten Code ab, die erste Sitzung gilt weiter', async ({
  page,
  context,
  programm,
  meldungen,
}) => {
  meldungen.erwarte(abgelehnt);
  await page.goto(programm.adresse);
  await expect(page.getByLabel('Startcode')).toBeFocused();
  await tippe(page, programm.code);
  await expect(page.getByRole('status')).toContainText('Sitzung aktiv');

  const zweite = await context.newPage();
  await zweite.goto(programm.adresse);
  await expect(zweite.getByLabel('Startcode')).toBeFocused();
  await tippe(zweite, programm.code);
  await expect(zweite.getByRole('alert')).toContainText('ungültig oder verbraucht');

  await page.reload();
  await expect(page.getByRole('status')).toContainText('Sitzung aktiv');
});

test('nennt ein beendetes Programm', async ({ page, programm, meldungen }) => {
  meldungen.erwarte(ohneVerbindung);
  await page.goto(programm.adresse);
  await expect(page.getByLabel('Startcode')).toBeFocused();
  expect(await programm.beende()).toBe(0);
  await tippe(page, programm.code);
  await expect(page.getByRole('alert')).toContainText('Keine Antwort vom Programm');
});

test('liest eine Ablehnung, während die Seite noch eine große Datei sendet', async ({ page, programm, meldungen }) => {
  meldungen.erwarte(/^error: Failed to load resource: the server responded with a status of 409 /);
  await oeffne(page, programm);
  const antwort = await page.evaluate(async () => {
    const formular = new FormData();
    formular.append('file', new Blob([new Uint8Array(64 * 1024 * 1024)]), 'aufnahme.wav');
    const antwort = await fetch('/api/jobs', {
      method: 'POST',
      headers: {
        Authorization: `Bearer ${sessionStorage.getItem('dsp-analyser-token') ?? ''}`,
        'Idempotency-Key': '7',
      },
      body: formular,
    });
    return { status: antwort.status, inhalt: (await antwort.json()) as unknown };
  });
  expect(antwort).toEqual({
    status: 409,
    inhalt: { code: null, part: null, module: null, field: null, message: 'Startnummer ist nicht die nächste freie' },
  });
});

test('sperrt ein fremdes Skript und meldet den Verstoß', async ({ page, programm, meldungen }) => {
  // Chromium und Firefox melden den Verstoß mit eigenem Wortlaut.
  const verstoss =
    /^error: (Executing inline script violates the following Content Security Policy directive 'script-src 'self''|\[JavaScript Error: "Content-Security-Policy: .* blocked an inline script \(script-src-elem\))/;
  meldungen.erwarte(verstoss);
  await page.goto(programm.adresse);
  await page.evaluate(() => {
    const skript = document.createElement('script');
    skript.textContent = 'window.fremd = 1';
    document.head.append(skript);
  });
  await expect.poll(() => meldungen.alle.some((text) => verstoss.test(text))).toBe(true);
  expect(await page.evaluate(() => 'fremd' in window)).toBe(false);
});

test('öffnet ohne Startcode sofort, in jedem Tab', { tag: '@ohne-startcode' }, async ({
  page,
  context,
  programm,
  meldungen,
}) => {
  await page.goto(programm.adresse);
  await expect(page.getByRole('heading', { name: 'Einrichten' })).toBeFocused();
  await expect(page.getByRole('status')).toContainText('Sitzung aktiv');
  await erwartePassendeBreite(page);

  const zweite = await context.newPage();
  await zweite.goto(programm.adresse);
  await expect(zweite.getByRole('heading', { name: 'Einrichten' })).toBeFocused();

  // Der zweite Tab sperrt den ersten nicht aus, dessen Token gilt nach dem Neuladen weiter.
  const zugang = (): Promise<string> => page.evaluate(() => JSON.stringify({ ...sessionStorage }));
  const vorher = await zugang();
  await page.reload();
  await expect(page.getByRole('heading', { name: 'Einrichten' })).toBeFocused();
  expect((await zugang()) === vorher, 'unverändertes Token').toBe(true);

  // Ein Token aus einem früheren Programmlauf ersetzt die Seite selbst.
  meldungen.erwarte(abgelehnt);
  await page.evaluate(() => {
    for (const name of Object.keys(sessionStorage)) sessionStorage.setItem(name, 'alt');
  });
  await page.reload();
  await expect(page.getByRole('heading', { name: 'Einrichten' })).toBeFocused();
});
