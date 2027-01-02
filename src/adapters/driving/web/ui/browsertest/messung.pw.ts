// Datei wählen, messen und Werte lesen, bedient nur über die Tastatur.
import { erwartePassendeBreite, expect, messe, oeffne, test, type Page } from './umgebung';

const zeilen = (seite: Page): Promise<string[][]> =>
  seite.locator('tbody tr').evaluateAll((z) => z.map((zeile) => [...zeile.children].map((f) => f.textContent ?? '')));

const ueberschrift = (seite: Page, name: string) => seite.getByRole('heading', { name, level: 1 });

async function druecke(seite: Page, name: string): Promise<void> {
  await seite.getByRole('button', { name }).focus();
  await seite.keyboard.press('Enter');
}

test('misst die Referenzdatei und behält das Ergebnis beim Neuladen', async ({ page, programm }) => {
  await oeffne(page, programm);
  await messe(page, 'referenz.wav');
  await expect(ueberschrift(page, 'Ergebnisse')).toBeFocused();

  await expect(page.locator('thead th')).toHaveText(['Zeit in s', 'Frames', 'Kanal', 'Größe', 'Wert', 'Einheit', 'Status']);
  for (const neuladen of [true, false]) {
    await expect(page.getByRole('table')).toHaveCount(1);
    await expect(page.getByRole('main')).toContainText('referenz.wav');
    const ist = await zeilen(page);
    expect(ist.map(([zeit, frames, kanal, groesse, , einheit, status]) => [zeit, frames, kanal, groesse, einheit, status])).toEqual([
      ['0,00000 bis 0,02133', '0 bis 1.023', '0', 'RMS', 'FS', 'Gültig'],
      ['0,00000 bis 0,02133', '0 bis 1.023', '0', 'Spitzenwert', 'FS', 'Gültig'],
      ['0,00000 bis 0,02133', '0 bis 1.023', '0', 'RMS-Pegel', 'dBFS', 'Gültig'],
      ['0,02133 bis 0,02135', '1.024 bis 1.024', '0', 'RMS', 'FS', 'Gültig'],
      ['0,02133 bis 0,02135', '1.024 bis 1.024', '0', 'Spitzenwert', 'FS', 'Gültig'],
      ['0,02133 bis 0,02135', '1.024 bis 1.024', '0', 'RMS-Pegel', 'dBFS', 'Nicht definiert: Stille'],
    ]);
    // Sollwerte und Fehlergrenzen aus SPEC-050.
    const werte = ist.map((zeile) => zeile[4] ?? '');
    for (const [i, soll, grenze] of [[0, Math.sqrt(1 / 8), 1e-6], [1, 0.5, 1e-6], [2, -9.030899869919436, 1e-5]] as const) {
      expect(Math.abs(Number(werte[i]?.replace(',', '.')) - soll), `Zeile ${i}: ${werte[i]}`).toBeLessThanOrEqual(grenze);
    }
    expect(werte.slice(3)).toEqual(['0,000000', '0,000000', '–']);
    await erwartePassendeBreite(page);
    if (neuladen) await page.reload();
  }

  // Ist die Tabelle breiter als das Fenster, erreicht Tab ihren Bereich und Pfeil rechts verschiebt ihn.
  const bereich = page.locator('.tabelle');
  if (await bereich.evaluate((b) => b.scrollWidth > b.clientWidth)) {
    await page.getByRole('button', { name: 'Neue Analyse' }).focus();
    await page.keyboard.press('Tab');
    await expect(bereich).toBeFocused();
    await page.keyboard.press('ArrowRight');
    await expect.poll(() => bereich.evaluate((b) => b.scrollLeft)).toBeGreaterThan(0);
  }

  // Zwei Ansichten und ein Neuladen ergaben genau einen Start.
  const naechste = await page.evaluate(async () => {
    const ausweis = { Authorization: `Bearer ${sessionStorage.getItem('dsp-analyser-token') ?? ''}` };
    return ((await (await fetch('/api/jobs', { headers: ausweis })).json()) as { next_start: number }).next_start;
  });
  expect(naechste).toBe(2);
});

test('lehnt eine abgeschnittene Datei ab und misst danach eine leere und eine stille', async ({ page, programm, meldungen }) => {
  meldungen.erwarte(/^error: Failed to load resource: the server responded with a status of 422 /);
  await oeffne(page, programm);
  await messe(page, 'abgeschnitten.wav');
  await expect(page.getByRole('alert')).toContainText(/^Nicht gestartet: .+ Bitte eine andere Datei auswählen\.$/);
  await expect(ueberschrift(page, 'Einrichten')).toBeFocused();
  await erwartePassendeBreite(page);

  await messe(page, 'leer.wav');
  await expect(ueberschrift(page, 'Ergebnisse')).toBeFocused();
  await expect(page.getByRole('main')).toContainText('Die Aufnahme enthält keine Audiodaten');
  await expect(page.getByRole('table')).toHaveCount(0);

  await druecke(page, 'Neue Analyse');
  await expect(page.getByRole('main')).toContainText('verfällt das bisherige Ergebnis');
  await messe(page, 'stille.wav');
  await expect(page.getByRole('main')).toContainText('stille.wav');
  await expect(page.getByRole('table')).toHaveCount(1);
  const pegel = (await zeilen(page)).filter((z) => z[3] === 'RMS-Pegel');
  expect(pegel.map((z) => [z[2], z[4], z[6]])).toEqual([
    ['0', '–', 'Nicht definiert: Stille'],
    ['1', '–', 'Nicht definiert: Stille'],
  ]);
});

test('misst beide Kanäle eines hörbaren Stereosignals', async ({ page, programm }) => {
  await oeffne(page, programm);
  await messe(page, 'sinus-stereo.wav');
  await expect(ueberschrift(page, 'Ergebnisse')).toBeFocused();
  const fenster = (await zeilen(page)).slice(0, 6);
  expect(fenster.map((z) => [z[1], z[2], z[3]])).toEqual(
    ['0', '1'].flatMap((kanal) => ['RMS', 'Spitzenwert', 'RMS-Pegel'].map((groesse) => ['0 bis 1.023', kanal, groesse])),
  );
  for (const [i, soll] of [Math.sqrt(1 / 8), 0.5, -9.0309, Math.sqrt(1 / 32), 0.25, -15.0515].entries()) {
    const wert = fenster[i]?.[4] ?? '';
    expect(Math.abs(Number(wert.replace(',', '.').replace('−', '-')) - soll), `Zeile ${i}: ${wert}`).toBeLessThanOrEqual(1e-4);
  }
});

test('zeigt nach einem Fehler in der Messung Grund und Teilstand', async ({ page, programm }) => {
  await oeffne(page, programm);
  await messe(page, 'ungueltiger-wert.wav');
  await expect(page.getByRole('button', { name: 'Teilstand ansehen' })).toBeVisible();
  await expect(ueberschrift(page, 'Analyse')).toBeFocused();
  await expect(page.getByRole('main').getByRole('status')).toHaveText('Messung fehlgeschlagen');
  await expect(page.getByRole('main')).toContainText(/Grund: .*Frame 5000/);
  await erwartePassendeBreite(page);

  await druecke(page, 'Teilstand ansehen');
  await expect(page.getByRole('main')).toContainText('Unvollständig, die Messung endete vorzeitig');
  const teil = await zeilen(page);
  expect(teil.length).toBeGreaterThan(0);
  expect(teil[0]?.slice(3, 6)).toEqual(['RMS', '0,250000', 'FS']);
});

test('zeigt den Fortschritt und verbindet nach einer Störung erneut', async ({ page, programm, meldungen }) => {
  meldungen.erwarte(/^error: Failed to load resource: net::ERR_FAILED$/);
  await oeffne(page, programm);
  // Die Messung ist zu kurz zum Beobachten. Der Status ist deshalb zurückversetzt, bis der Fall ihn freigibt.
  await page.route(/\/api\/jobs\/[^/]+$/, async (weg) => {
    const antwort = await weg.fetch();
    const status = (await antwort.json()) as Record<string, unknown>;
    const lage = { phase: 'analysis', completion_status: null, sequence: 0, frames: 48000 * 300 };
    await weg.fulfill({
      response: antwort,
      json: { ...status, ...lage, expected_frames: 48000 * 1500, result_fit_frames: 58_036_224 },
    });
  });
  await messe(page, 'referenz.wav');
  await expect(page.getByRole('progressbar', { name: '20 % der Aufnahme gemessen' })).toBeVisible();
  await expect(page.getByRole('main')).toContainText('5:00 min von 25:00 min');
  await expect(page.getByRole('main')).toContainText('passen nur bis 20:09 min');
  await expect(page.getByRole('navigation').getByRole('button')).toHaveCount(0);
  await erwartePassendeBreite(page);
  const kennung = await page.getByRole('region', { name: 'Auftragsdetails' }).locator('code').textContent();

  await page.reload();
  await expect(page.getByRole('progressbar')).toBeVisible();
  await expect(page.getByRole('region', { name: 'Auftragsdetails' })).toContainText(kennung ?? 'fehlt');

  await page.route('**/api/**', (weg) => weg.abort());
  await expect(page.getByRole('alert')).toContainText('Der gezeigte Stand ist veraltet');
  await expect(page.getByRole('banner')).toContainText('Verbindung gestört');
  await expect(page.getByRole('progressbar')).toBeVisible();
  await erwartePassendeBreite(page);

  // Läuft die Messung noch, geht der Fokus an die Überschrift.
  await page.unroute('**/api/**');
  await druecke(page, 'Erneut verbinden');
  await expect(ueberschrift(page, 'Analyse')).toBeFocused();
  await expect(page.getByRole('alert')).toHaveCount(0);

  await page.unrouteAll({ behavior: 'wait' });
  await expect(ueberschrift(page, 'Ergebnisse')).toBeFocused();
  await expect(page.getByRole('banner')).toContainText('Sitzung aktiv');
});

test('ordnet Werte aus einem duplizierten Tab nicht der eigenen Datei zu', async ({ page, programm }) => {
  await oeffne(page, programm);
  // window.open übergibt den Speicher des Tabs wie das Duplizieren im Browser.
  const [zweiter] = await Promise.all([page.waitForEvent('popup'), page.evaluate(() => void window.open('/'))]);
  zweiter.on('filechooser', () => undefined);
  await messe(zweiter, 'referenz.wav');
  await expect(ueberschrift(zweiter, 'Ergebnisse')).toBeFocused();
  await zweiter.close();

  await messe(page, 'stille.wav');
  await expect(page.getByRole('alert')).toContainText('Nicht gestartet: Ein anderer Tab hat inzwischen eine Messung gestartet');
  await expect(ueberschrift(page, 'Einrichten')).toBeFocused();
  await expect(page.getByRole('region', { name: 'Audiodatei' })).toContainText('stille.wav');
  await druecke(page, 'Ergebnisse');
  await expect(page.getByRole('table')).toHaveCount(1);
  await expect(page.getByRole('main')).not.toContainText('stille.wav');

  await druecke(page, 'Einrichten');
  await druecke(page, 'Analyse starten');
  await expect(page.getByRole('main')).toContainText('stille.wav');
  await expect(ueberschrift(page, 'Ergebnisse')).toBeFocused();
  expect((await zeilen(page)).map((z) => z[4])).toEqual(['0,000000', '0,000000', '–', '0,000000', '0,000000', '–']);
});
