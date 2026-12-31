// web-installation — haelt package.json, Lockfile und installierte Pakete gegeneinander.
//
// ZUSAGE: Das Lockfile nennt die direkten Pakete in den Fassungen aus package.json, und jedes
// Paket darin traegt eine Pruefsumme und keine Quelle ausserhalb der Registry. pnpm-workspace.yaml
// enthaelt nur zugelassene Einstellungen, eine .pnpmfile besteht nicht. Ohne --lockfile
// stammt die Installation zusaetzlich aus genau diesem Lockfile, jedes Paket liegt in seiner
// Fassung vor und kein weiteres.
//
// KOPPLUNG: Gelesen werden pnpm-lock.yaml in Version 9.0 und die Ablage node_modules/.pnpm, wie
// pnpm sie schreibt. Eine andere Version des Lockfiles ist ein Befund.
//
// GRENZE: Ein fehlendes Paket mit os, cpu oder libc ist kein Befund, weil pnpm Pakete fremder
// Plattformen auslaesst. Den Inhalt der Dateien vergleicht das Skript nicht.
//
// AUSGAENGE: 0 passt · 1 Abweichung oder unlesbare Datei.
import { existsSync, lstatSync, readFileSync, readdirSync } from 'node:fs';
import { join } from 'node:path';
import { argv, exit } from 'node:process';
import { fileURLToPath } from 'node:url';

// Zugelassene Einstellungen von pnpm. Keine davon ersetzt eine Fassung aus package.json oder
// laesst ein Paket weg.
const einstellungen = new Set([
  'registries', 'minimumReleaseAge', 'minimumReleaseAgeIgnoreMissingTime', 'minimumReleaseAgeExclude',
  'blockExoticSubdeps', 'strictDepBuilds', 'nodeLinker', 'hoist', 'packageImportMethod', 'updateNotifier',
]);

const ohneZitat = (text) => text.replace(/^(['"])(.*)\1$/, '$2');

// abschnitt liefert die Zeilen unter einem Schluessel der obersten Ebene.
function abschnitt(text, name) {
  const zeilen = text.split('\n');
  const start = zeilen.indexOf(`${name}:`);
  if (start < 0) return [];
  const ende = zeilen.findIndex((z, i) => i > start && /^\S/.test(z));
  return zeilen.slice(start + 1, ende < 0 ? undefined : ende);
}

export function liesLockfile(text) {
  if (!text.startsWith("lockfileVersion: '9.0'\n") || /^---/m.test(text)) {
    throw new Error('pnpm-lock.yaml hat nicht die erwartete Form der Version 9.0');
  }
  const direkt = {};
  let name;
  for (const zeile of abschnitt(text, 'importers')) {
    name = /^ {6}(\S+):$/.exec(zeile)?.[1] ?? name;
    const fassung = /^ {8}specifier: (\S+)$/.exec(zeile)?.[1];
    if (fassung) direkt[ohneZitat(name)] = ohneZitat(fassung);
  }
  const pakete = {};
  let paket;
  for (const zeile of abschnitt(text, 'packages')) {
    const schluessel = /^ {2}(\S+):$/.exec(zeile)?.[1];
    if (schluessel) paket = pakete[ohneZitat(schluessel)] = { quelle: '', plattform: false };
    else if (/^ {4}resolution: /.test(zeile)) paket.quelle = zeile.trim();
    else if (/^ {4}(os|cpu|libc): /.test(zeile)) paket.plattform = true;
  }
  if (Object.keys(pakete).length === 0) throw new Error('pnpm-lock.yaml nennt kein Paket');
  return { direkt, pakete };
}

const lies = (...pfad) => readFileSync(join(...pfad), 'utf8');
const sortiert = (o) => JSON.stringify(Object.entries(o).sort());

export function pruefeLockfile(ui) {
  const paket = JSON.parse(lies(ui, 'package.json'));
  const { direkt, pakete } = liesLockfile(lies(ui, 'pnpm-lock.yaml'));
  const befunde = [];
  for (const zeile of lies(ui, 'pnpm-workspace.yaml').split('\n').filter((z) => /^[^\s#]/.test(z))) {
    if (!einstellungen.has(/^(\w+):(\s|$)/.exec(zeile)?.[1])) {
      befunde.push(`pnpm-workspace.yaml: '${zeile}' ist keine zugelassene Einstellung`);
    }
  }
  for (const datei of readdirSync(ui).filter((d) => d.startsWith('.pnpmfile'))) {
    befunde.push(`${datei} ist nicht zulaessig, die Datei kann Fassungen aendern`);
  }
  if (sortiert({ ...paket.dependencies, ...paket.devDependencies, ...paket.optionalDependencies }) !== sortiert(direkt)) {
    befunde.push('Lockfile passt nicht zu package.json, Abhilfe: make web-lock');
  }
  for (const [name, p] of Object.entries(pakete)) {
    if (!/^resolution: \{integrity: sha512-[A-Za-z0-9+/]{86}==\}$/.test(p.quelle)) {
      befunde.push(`${name}: Pruefsumme sha512 fehlt oder die Quelle ist nicht die Registry`);
    }
  }
  return befunde;
}

export function pruefeInstallation(ui) {
  const ablage = join(ui, 'node_modules/.pnpm');
  if (!existsSync(join(ablage, 'lock.yaml'))) return ['Pakete sind nicht installiert'];
  const lockfile = lies(ui, 'pnpm-lock.yaml');
  if (lies(ablage, 'lock.yaml') !== lockfile) return ['Installiert ist ein anderer Stand als im Lockfile'];

  const { direkt, pakete } = liesLockfile(lockfile);
  const vorhanden = new Set();
  const befunde = [];
  for (const dir of readdirSync(ablage).filter((d) => d !== 'lock.yaml' && d !== 'node_modules')) {
    const [, ordner, fassung] = /^(@?[^@]+)@([^_(]+)/.exec(dir) ?? [];
    const name = ordner?.replace('+', '/');
    if (!(`${name}@${fassung}` in pakete)) {
      befunde.push(`${dir} steht nicht im Lockfile`);
      continue;
    }
    vorhanden.add(`${name}@${fassung}`);
    const inhalt = JSON.parse(lies(ablage, dir, 'node_modules', name, 'package.json'));
    if (inhalt.name !== name || inhalt.version !== fassung) {
      befunde.push(`${name}: Soll ${fassung}, Ist ${inhalt.name} ${inhalt.version}`);
    }
  }
  for (const [name, p] of Object.entries(pakete)) {
    if (!vorhanden.has(name) && !p.plattform) befunde.push(`${name} fehlt`);
  }
  const oben = readdirSync(join(ui, 'node_modules'))
    .filter((n) => !n.startsWith('.'))
    .flatMap((n) => (n.startsWith('@') ? readdirSync(join(ui, 'node_modules', n)).map((m) => `${n}/${m}`) : [n]));
  for (const name of oben) {
    if (!(name in direkt)) befunde.push(`${name} steht nicht in package.json`);
    else if (!lstatSync(join(ui, 'node_modules', name)).isSymbolicLink()) befunde.push(`${name} stammt nicht von pnpm`);
  }
  for (const name of Object.keys(direkt)) {
    if (!oben.includes(name)) befunde.push(`${name} fehlt`);
  }
  return befunde;
}

if (argv[1] === fileURLToPath(import.meta.url)) {
  const nurLockfile = argv[2] === '--lockfile';
  const ui = argv[nurLockfile ? 3 : 2];
  try {
    const befunde = pruefeLockfile(ui);
    if (!nurLockfile && befunde.length === 0) {
      befunde.push(...pruefeInstallation(ui).map((b) => `${b}, Abhilfe: make web-install`));
    }
    for (const b of befunde) console.error(`web: BEFUND ${b}`);
    exit(befunde.length === 0 ? 0 : 1);
  } catch (fehler) {
    console.error(`web: BEFUND ${fehler.message}`);
    exit(1);
  }
}
