// web-suche — sucht in den Quellen der Web-Oberflaeche nach ausgeschlossenen Namen.
//
// ZUSAGE: Gelesen wird jede Datei unter dem Quellverzeichnis ausser node_modules und dem
// Lockfile. Die Namen stehen in ADR-0006, dazu kommen createRawSnippet, @import, import.meta.glob und was Befunde von
// TypeScript oder Svelte unterdrueckt. Ein symbolischer Link und eine svelte.config.* sind Befunde.
// Skripte, CSS und Konfiguration binden nur Pakete aus package.json und eigene Dateien ein.
// Node-Module und das Paket des Browsertests stehen nur den Dateien aus nurDort offen. Tests liegen
// nur dort, wo Vitest oder Playwright sie findet.
//
// GRENZE: Textsuche. Zusammengesetzte Namen erkennt sie nicht, und ein Treffer in einem
// Kommentar oder Text zaehlt mit. Ein Kommentar zwischen import oder from und dem
// Namen verdeckt die Einbindung.
//
// AUSGAENGE: 0 ohne Befund · 1 Befund oder keine Datei gefunden.
import { readFileSync, readdirSync } from 'node:fs';
import { join, posix, relative } from 'node:path';
import { argv, exit } from 'node:process';
import { fileURLToPath } from 'node:url';

const muster = [
  ['HTML ohne Maskierung', /\{\s*@html|\bcreateRawSnippet\b/g],
  ['HTML aus Text', /\b(innerHTML|outerHTML|insertAdjacentHTML|setHTMLUnsafe|createContextualFragment|DOMParser)\b/g],
  ['srcdoc', /\bsrcdoc\b/gi],
  ['document.write', /document\s*(\??\.\s*write|(\?\.)?\s*\[\s*["'`]write)/gi],
  ['eval', /(?<![\w$])eval(?![\w$])/g],
  ['Konstruktor Function', /\bnew\s+Function\b|(?<![\w$])Function\s*\(/g],
  ['css="injected"', /\bcss["']?\s*[=:]\s*\{?\s*["'`]?injected/gi],
  ['@import, CSS bindet das Skript ueber import ein', /@import\b/gi],
  ['import.meta.glob bindet Dateien ohne pruefbaren Namen ein', /\bimport\s*\.\s*meta\s*(\?\.)?\s*[.[]\s*["'`]?glob/g],
  ['Unterdrueckung von Befunden', /@ts-(ignore|nocheck|expect-error)|svelte-ignore|\b(warningFilter|onwarn)\b/g],
];
const stile = [
  ['Stilattribut, zulaessig ist style:', /(?<!\b(?:const|let|var)\s+)(?<![\w:.$-])style\s*=/gi],
  // Den Stilblock der Komponente erkennt die Suche daran, dass er am Zeilenanfang steht.
  // Ein Stilblock in einem Element, der ebenfalls dort steht, bleibt unerkannt.
  ['Stilblock in einem Element', /(?<!^)<style\b/gim],
];

const imBrowsertest = (pfad) => pfad.startsWith('browsertest/');

// Fuer die Faelle des Browsertests. Der Bericht von Playwright zeigt weder einen ausgelassenen Schritt
// noch einen Browser, den der Fall selbst startet.
const faelle = [
  ['ausgelassener Fall oder Schritt', /[.[]\s*["'`]?(skip|fixme|fail|only)\b/g],
  ['geaenderte Umgebung', /\btest\s*[.[]\s*["'`]?(use|extend)\b/g],
  ['eigener Browser', /\b(playwright|launch\w*|connect\w*)\b/g],
];

export function suche(datei, text) {
  const fremd = imBrowsertest(datei) ? [] : [['Verweis auf den Browsertest', /\bbrowsertest\//g]];
  const mehr = /\.(svelte|html)$/.test(datei) ? stile : /\.pw\.ts$/.test(datei) ? faelle : [];
  const liste = [...muster, ...fremd, ...mehr];
  return liste.flatMap(([name, ausdruck]) =>
    [...text.matchAll(ausdruck)].map((t) => `${datei}:${text.slice(0, t.index).split('\n').length}: ${name}`),
  );
}

// einbindung findet den Namen hinter import, from und require, auch in CSS (composes, @value).
const einbindung = /\b(?:from|import|require)\s*\(?\s*(["'`])([^"'`\n]+)\1/g;

// Diese Namen darf nur die genannte Datei einbinden. Ein Test bekommt Playwright ueber umgebung.ts
// und damit immer deren Pruefungen.
const nurDort = {
  '@playwright/test': ['browsertest/umgebung.ts', 'browsertest/playwright.config.ts'],
  '@types/node': [],
  'node:child_process': ['browsertest/umgebung.ts'],
  'node:net': ['browsertest/umgebung.ts'],
};

// falscherOrt meldet Tests, die kein Testlaeufer findet, und fremde Dateien im Browsertest.
export function falscherOrt(datei) {
  const zulaessig = imBrowsertest(datei)
    ? /^browsertest\/([\w-]+\.pw\.ts|umgebung\.ts|playwright\.config\.ts|tsconfig\.json)$/.test(datei)
    : !/\.(pw|spec|test)\./.test(datei) || /^src\/.+\.test\.ts$/.test(datei);
  return zulaessig ? [] : [`${datei}: Tests heissen src/**/*.test.ts oder browsertest/*.pw.ts`];
}

// fremdeEinbindungen meldet jeden Namen, der weder ein Paket aus direkt noch eine Datei unter dem
// Quellverzeichnis nennt.
export function fremdeEinbindungen(datei, text, direkt) {
  return [...text.matchAll(einbindung)]
    .map((t) => t[2])
    .filter((name) => {
      if (name.startsWith('.')) {
        const ziel = posix.join(posix.dirname(datei), name);
        return /^(\.\.(\/|$)|node_modules\/)/.test(ziel) || imBrowsertest(ziel) !== imBrowsertest(datei);
      }
      const begrenzt = Object.keys(nurDort).find((n) => name === n || name.startsWith(`${n}/`));
      if (begrenzt) return name !== begrenzt || !nurDort[begrenzt].includes(datei);
      return !direkt.some((paket) => name === paket || name.startsWith(`${paket}/`)) || name.includes('/..');
    })
    .map((name) => `${datei}: Einbindung '${name}', zulaessig sind Pakete aus package.json und eigene Dateien`);
}

export function sucheIn(wurzel, direkt = []) {
  let dateien = 0;
  const lauf = (dir) =>
    readdirSync(dir, { withFileTypes: true }).flatMap((e) => {
      const pfad = join(dir, e.name);
      const rel = relative(wurzel, pfad);
      if (rel === 'node_modules' || rel === 'pnpm-lock.yaml') return [];
      if (e.isDirectory()) return lauf(pfad);
      if (!e.isFile()) return [`${rel}: keine gewoehnliche Datei`];
      if (/^svelte\.config\./.test(e.name)) return [`${rel}: Einstellungen gehoeren in vite.config.ts`];
      dateien += 1;
      const text = readFileSync(pfad, 'utf8');
      return [...falscherOrt(rel), ...suche(rel, text), ...fremdeEinbindungen(rel, text, direkt)];
    });
  const befunde = lauf(wurzel);
  return dateien === 0 ? ['keine Datei gefunden'] : befunde;
}

if (argv[1] === fileURLToPath(import.meta.url)) {
  const paket = JSON.parse(readFileSync(join(argv[2], 'package.json'), 'utf8'));
  const befunde = sucheIn(argv[2], Object.keys({ ...paket.dependencies, ...paket.devDependencies }));
  for (const b of befunde) console.error(`web: BEFUND ${b}`);
  exit(befunde.length === 0 ? 0 : 1);
}
