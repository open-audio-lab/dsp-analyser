// Ansicht „Einrichten“ mit den Modulen, die das gebaute Programm liefert.
import { erwartePassendeBreite, expect, oeffne, test } from './umgebung';

// Chromium meldet eine abgelehnte Anfrage und eine fehlende Verbindung in der Konsole, Firefox nicht.
const abgelehnt = /^error: Failed to load resource: the server responded with a status of 401 /;
const ohneVerbindung = /^error: Failed to load resource: net::ERR_CONNECTION_REFUSED$/;

test('zeigt Dateiwahl, Grenzen und das Pegelmodul mit Vorgaben', async ({ page, programm }) => {
  await oeffne(page, programm);
  await expect(page.locator('body')).toMatchAriaSnapshot(`
    - banner:
      - status: Lokaler Betrieb · Sitzung aktiv
    - navigation "Schritte":
      - list:
        - listitem: Einrichten
        - listitem: Analyse
        - listitem: Ergebnisse
    - main:
      - heading "Einrichten" [level=1]
      - region "Audiodatei":
        - heading "Audiodatei" [level=2]
        - button "Datei auswählen"
      - heading "Messung mit diesen Vorgaben" [level=2]
      - region "Pegel":
        - heading "Pegel" [level=3]
        - table "Einstellungen":
          - rowgroup:
            - row "Einstellung Vorgabe Zulässig"
          - rowgroup:
            - row "Fensterlänge 1.024 Frames 1 bis 192.000 Frames"
            - row "Schrittweite 1.024 Frames 1 bis 192.000 Frames"
  `);
  const modul = page.getByRole('region', { name: 'Pegel' });
  await expect(modul).toContainText('Kennung level · Version 1.0.0');
  await expect(modul).toContainText('Fensterlänge höchstens das 64-Fache der Schrittweite');
  await expect(modul).toContainText('1 bis 8');
  await expect(modul).toContainText('8.000 bis 192.000 Hz');

  const schritt = page.getByRole('listitem').filter({ hasText: 'Einrichten' });
  await expect(schritt).toHaveAttribute('aria-current', 'step');
  await expect(schritt).toHaveCSS('text-decoration-line', 'underline');
  // Ohne Auftrag sind die anderen Schritte nicht bedienbar.
  await expect(page.getByRole('navigation').getByRole('button')).toHaveCount(0);
  const datei = page.getByRole('region', { name: 'Audiodatei' });
  await expect(datei).toContainText(/Größte Datei\s*4 GiB/);
  await expect(datei).toContainText(/Platz für Ergebnisse\s*64 MiB/);

  const start = page.getByRole('button', { name: 'Analyse starten' });
  await expect(start).toHaveAccessibleDescription('Bitte zuerst eine Datei auswählen.');
  await start.focus();
  await page.keyboard.press('Enter');
  await expect(datei.getByRole('button')).toBeFocused();
  await erwartePassendeBreite(page);
});

test('verweist bei verlorener Sitzung auf den Neustart', async ({ page, programm, meldungen }) => {
  meldungen.erwarte(abgelehnt);
  await oeffne(page, programm);
  await page.evaluate(() => {
    for (const name of Object.keys(sessionStorage)) sessionStorage.setItem(name, 'alt');
  });
  await page.reload();
  await expect(page.getByLabel('Startcode')).toBeFocused();
  await expect(page.getByRole('main')).toContainText('neu starten');
  await expect(page.getByRole('region', { name: 'Pegel' })).toHaveCount(0);
  await erwartePassendeBreite(page);
});

test('meldet ein beendetes Programm beim erneuten Verbinden', async ({ page, programm, meldungen }) => {
  meldungen.erwarte(ohneVerbindung);
  meldungen.erwarte(/^error: Failed to load resource: net::ERR_FAILED$/);
  await oeffne(page, programm);
  // Die Seite lädt neu, während nur die API ausfällt. Danach endet das Programm wirklich.
  await page.route('**/api/**', (weg) => weg.abort());
  await page.reload();
  await expect(page.getByRole('main')).toContainText('Keine Antwort vom Programm');
  await page.unroute('**/api/**');
  expect(await programm.beende()).toBe(0);

  // Text und Knopf stehen schon vorher da, den neuen Versuch belegt erst die gescheiterte Anfrage.
  const versuch = page.waitForEvent('requestfailed', (anfrage) => anfrage.url().endsWith('/api/modules'));
  await page.getByRole('button').focus();
  await page.keyboard.press('Enter');
  await versuch;
  await expect(page.getByRole('main')).toContainText('Keine Antwort vom Programm');
  await expect(page.getByRole('button')).toBeVisible();
  await erwartePassendeBreite(page);
});
