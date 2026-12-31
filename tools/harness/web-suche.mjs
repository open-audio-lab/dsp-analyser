// web-suche — sucht in den Quellen der Web-Oberflaeche nach ausgeschlossenen Namen.
//
// ZUSAGE: Gelesen wird jede Datei unter dem Quellverzeichnis ausser node_modules und dem
// Lockfile. Die Namen stehen in ADR-0006, dazu kommen createRawSnippet, @import und was Befunde von
// TypeScript oder Svelte unterdrueckt. Ein symbolischer Link und eine svelte.config.* sind Befunde.
// Skripte, CSS und Konfiguration binden nur Pakete aus package.json und eigene Dateien ein.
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
  ['Unterdrueckung von Befunden', /@ts-(ignore|nocheck|expect-error)|svelte-ignore|\b(warningFilter|onwarn)\b/g],
];
const stile = [
  ['Stilattribut, zulaessig ist style:', /(?<!\b(?:const|let|var)\s+)(?<![\w:.$-])style\s*=/gi],
  // Den Stilblock der Komponente erkennt die Suche daran, dass er am Zeilenanfang steht.
  // Ein Stilblock in einem Element, der ebenfalls dort steht, bleibt unerkannt.
  ['Stilblock in einem Element', /(?<!^)<style\b/gim],
];

export function suche(datei, text) {
  const liste = /\.(svelte|html)$/.test(datei) ? [...muster, ...stile] : muster;
  return liste.flatMap(([name, ausdruck]) =>
    [...text.matchAll(ausdruck)].map((t) => `${datei}:${text.slice(0, t.index).split('\n').length}: ${name}`),
  );
}

// einbindung findet den Namen hinter import, from und require, auch in CSS (composes, @value).
const einbindung = /\b(?:from|import|require)\s*\(?\s*(["'`])([^"'`\n]+)\1/g;

// fremdeEinbindungen meldet jeden Namen, der weder ein Paket aus direkt noch eine Datei unter dem
// Quellverzeichnis nennt.
export function fremdeEinbindungen(datei, text, direkt) {
  return [...text.matchAll(einbindung)]
    .map((t) => t[2])
    .filter((name) => {
      if (name.startsWith('.')) {
        return /^(\.\.(\/|$)|node_modules\/)/.test(posix.join(posix.dirname(datei), name));
      }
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
      if (rel === 'node_modules' || rel === 'package-lock.json') return [];
      if (e.isDirectory()) return lauf(pfad);
      if (!e.isFile()) return [`${rel}: keine gewoehnliche Datei`];
      if (/^svelte\.config\./.test(e.name)) return [`${rel}: Einstellungen gehoeren in vite.config.ts`];
      dateien += 1;
      const text = readFileSync(pfad, 'utf8');
      return [...suche(rel, text), ...fremdeEinbindungen(rel, text, direkt)];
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
