import { svelte } from '@sveltejs/vite-plugin-svelte';
import { defineConfig } from 'vitest/config';

export default defineConfig(({ mode }) => ({
  plugins: [svelte()],
  // Das Bündel hängt nur von den Quellen ab, nicht von .env-Dateien.
  envDir: false,
  // Die Tests laden die Laufzeit von Svelte für den Browser.
  resolve: mode === 'test' ? { conditions: ['browser'] } : {},
  build: {
    // Die Content Security Policy lässt keine Ressource als data: zu.
    assetsInlineLimit: 0,
    modulePreload: { polyfill: false },
    // embed übergeht Verzeichnisse mit führendem Punkt, dort läge die Datei ohne diese Angabe.
    license: { fileName: 'lizenzen.txt' },
  },
  test: {
    environment: 'jsdom',
    include: ['src/**/*.test.ts'],
    allowOnly: false,
    maxWorkers: 2,
  },
}));
