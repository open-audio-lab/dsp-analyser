import { defineConfig } from '@playwright/test';

// KOPPLUNG: tools/harness/browser.sh setzt die Umgebung und hält Namen, Zahl und Ausgang der Fälle
// mit tools/harness/browser-ergebnis.mjs gegen das Soll.
function umgebung(name: string): string {
  const wert = process.env[name];
  if (!wert) throw new Error(`${name} fehlt, Aufruf über make browser-check`);
  return wert;
}

const ausgabe = umgebung('AUSGABE');

export default defineConfig({
  testDir: '.',
  testMatch: '**/*.pw.ts',
  outputDir: `${ausgabe}/dateien`,
  reporter: [['list'], ['json', { outputFile: `${ausgabe}/ergebnis.json` }]],
  forbidOnly: true,
  retries: 0,
  fullyParallel: true,
  // Zwei Browser zugleich begrenzen den Arbeitsspeicher.
  workers: 2,
  timeout: 20_000,
  globalTimeout: 90_000,
  use: { screenshot: 'only-on-failure' },
  projects: [1280, 360].flatMap((width) => [
    {
      name: `chromium-${width}`,
      metadata: { version: umgebung('CHROMIUM_VERSION') },
      use: {
        browserName: 'chromium' as const,
        viewport: { width, height: 864 },
        launchOptions: { executablePath: umgebung('CHROMIUM_PROGRAMM'), chromiumSandbox: true },
      },
    },
    {
      name: `firefox-${width}`,
      metadata: { version: umgebung('FIREFOX_VERSION') },
      use: {
        browserName: 'firefox' as const,
        viewport: { width, height: 864 },
        launchOptions: { executablePath: umgebung('FIREFOX_PROGRAMM') },
      },
    },
  ]),
});
