import { svelte } from '@sveltejs/vite-plugin-svelte';
import type { Plugin } from 'vite';
import { defineConfig } from 'vitest/config';

// nurEigeneDateien bricht den Bau ab, wenn ein Modul oder eine ausgelieferte Datei von außerhalb
// dieses Verzeichnisses stammt, etwa aus einem node_modules weiter oben. Was CSS
// oder diese Konfiguration selbst einbindet, erscheint hier nicht, das prüft web-suche.mjs.
function nurEigeneDateien(): Plugin {
  let wurzel = '';

  return {
    name: 'nur-eigene-dateien',
    apply: 'build',
    configResolved(config) {
      wurzel = `${config.root}/`;
    },
    generateBundle(_, bundle) {
      const module = [...this.getModuleIds()]
        .map((id) => id.replace(/^\0+/, '').replace(/[?#].*$/, ''))
        .filter((datei) => datei.startsWith('/') && !datei.startsWith(wurzel));
      const dateien = Object.values(bundle)
        .flatMap((d) => (d.type === 'asset' ? d.originalFileNames : []))
        .filter((datei) => datei.startsWith('../') || (datei.startsWith('/') && !datei.startsWith(wurzel)));
      for (const datei of [...module, ...dateien]) {
        this.error(`Datei außerhalb der Web-Quellen: ${datei}`);
      }
    },
  };
}

export default defineConfig(({ mode }) => ({
  plugins: [svelte({ configFile: false }), nurEigeneDateien()],
  // Der Bau liest keine .env-Dateien und sucht keine PostCSS-Konfiguration.
  envDir: false,
  css: { postcss: {} },
  // Jede ausgelieferte Datei geht aus den geprüften Quellen hervor, ein Verzeichnis public gilt nicht.
  publicDir: false,
  // Die Tests laden die Laufzeit von Svelte für den Browser.
  resolve: mode === 'test' ? { conditions: ['browser'] } : {},
  build: {
    // Die Content Security Policy lässt keine Ressource als data: zu.
    assetsInlineLimit: 0,
    modulePreload: { polyfill: false },
    // Der Name beginnt nicht mit einem Punkt, damit embed die Datei aufnimmt.
    license: { fileName: 'lizenzen.txt' },
  },
  test: {
    environment: 'jsdom',
    // Die Tests unter browsertest startet make browser-check.
    include: ['src/**/*.test.ts'],
    allowOnly: false,
    maxWorkers: 2,
  },
}));
