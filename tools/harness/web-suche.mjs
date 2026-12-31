// web-suche — sucht in den Quellen der Web-Oberflaeche nach ausgeschlossenen Namen.
//
// ZUSAGE: Gelesen wird jede Datei unter dem Quellverzeichnis ausser node_modules und dem
// Lockfile. Die Namen stehen in ADR-0006, dazu kommen Kommentare, die Befunde von TypeScript
// oder Svelte unterdruecken. Ein symbolischer Link ist ein Befund.
//
// GRENZE: Textsuche. Zusammengesetzte Namen erkennt sie nicht, und ein Treffer in einem
// Kommentar oder Text zaehlt mit. Dateien ausserhalb des Quellverzeichnisses liest sie nicht.
//
// AUSGAENGE: 0 ohne Befund · 1 Befund oder keine Datei gefunden.
import { readFileSync, readdirSync } from 'node:fs';
import { join, relative } from 'node:path';
import { argv, exit } from 'node:process';
import { fileURLToPath } from 'node:url';

const muster = [
  ['{@html}', /\{\s*@html/g],
  ['HTML aus Text', /\b(innerHTML|outerHTML|insertAdjacentHTML|setHTMLUnsafe|createContextualFragment|DOMParser)\b/g],
  ['srcdoc', /\bsrcdoc\b/gi],
  ['document.write', /\bdocument\s*\??\.\s*write/g],
  ['eval', /(?<![\w$])eval(?![\w$])/g],
  ['Konstruktor Function', /\bnew\s+Function\b|(?<![\w$])Function\s*\(/g],
  ['css="injected"', /\bcss["']?\s*[=:]\s*\{?\s*["'`]?injected/gi],
  ['Unterdrueckung von Befunden', /@ts-(ignore|nocheck|expect-error)|svelte-ignore/g],
];
const stil = ['Stilattribut, zulaessig ist style:', /(?<!\b(?:const|let|var)\s+)(?<![\w:.$-])style\s*=/gi];

export function suche(datei, text) {
  const liste = /\.(svelte|html)$/.test(datei) ? [...muster, stil] : muster;
  return liste.flatMap(([name, ausdruck]) =>
    [...text.matchAll(ausdruck)].map((t) => `${datei}:${text.slice(0, t.index).split('\n').length}: ${name}`),
  );
}

export function sucheIn(wurzel) {
  let dateien = 0;
  const lauf = (dir) =>
    readdirSync(dir, { withFileTypes: true }).flatMap((e) => {
      const pfad = join(dir, e.name);
      const rel = relative(wurzel, pfad);
      if (rel === 'node_modules' || rel === 'package-lock.json') return [];
      if (e.isDirectory()) return lauf(pfad);
      if (!e.isFile()) return [`${rel}: keine gewoehnliche Datei`];
      dateien += 1;
      return suche(rel, readFileSync(pfad, 'utf8'));
    });
  const befunde = lauf(wurzel);
  return dateien === 0 ? ['keine Datei gefunden'] : befunde;
}

if (argv[1] === fileURLToPath(import.meta.url)) {
  const befunde = sucheIn(argv[2]);
  for (const b of befunde) console.error(`web: BEFUND ${b}`);
  exit(befunde.length === 0 ? 0 : 1);
}
