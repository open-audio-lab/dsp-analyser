// web-installation — haelt package.json, Lockfile und installierte Pakete gegeneinander.
//
// ZUSAGE: Jeder Eintrag im Lockfile zeigt auf das Archiv seines Namens und seiner Fassung in der
// npm-Registry und traegt eine Pruefsumme. Ohne
// --lockfile ist zusaetzlich jedes Paket in genau dieser Fassung installiert und kein weiteres.
//
// GRENZE: Ein fehlendes optionales Paket ist kein Befund, weil npm Pakete fremder Plattformen
// auslaesst. Fehlt eines der eigenen Plattform, scheitert das Werkzeug, das es braucht.
//
// AUSGAENGE: 0 passt · 1 Abweichung oder unlesbare Datei.
import { existsSync, readFileSync, readdirSync } from 'node:fs';
import { join } from 'node:path';
import { argv, exit } from 'node:process';
import { fileURLToPath } from 'node:url';

const lies = (pfad) => JSON.parse(readFileSync(pfad, 'utf8'));
const gleich = (a, b) => JSON.stringify(Object.entries(a ?? {}).sort()) === JSON.stringify(Object.entries(b ?? {}).sort());

export function pruefeLockfile(ui) {
  const paket = lies(join(ui, 'package.json'));
  const { '': wurzel, ...pakete } = lies(join(ui, 'package-lock.json')).packages;
  const befunde = paket.overrides ? ['package.json: overrides stehen nicht im Lockfile und sind nicht zulaessig'] : [];
  for (const feld of ['dependencies', 'devDependencies', 'optionalDependencies', 'peerDependencies']) {
    if (!gleich(paket[feld], wurzel?.[feld])) {
      befunde.push(`Lockfile passt bei ${feld} nicht zu package.json, Abhilfe: make web-lock`);
    }
  }
  for (const [pfad, p] of Object.entries(pakete)) {
    const name = pfad.split('node_modules/').at(-1);
    if (p.resolved !== `https://registry.npmjs.org/${name}/-/${name.split('/').at(-1)}-${p.version}.tgz`) {
      befunde.push(`${pfad}: Quelle ist nicht das Archiv dieses Pakets in der npm-Registry`);
    }
    if (!/^sha512-[A-Za-z0-9+/]{86}==$/.test(p.integrity ?? '')) {
      befunde.push(`${pfad}: Pruefsumme sha512 fehlt`);
    }
  }
  return befunde;
}

// installiert liefert die Pfade aller Pakete unter dir/node_modules in der Form des Lockfiles.
function installiert(ui, basis = 'node_modules') {
  if (!existsSync(join(ui, basis))) return [];
  return readdirSync(join(ui, basis))
    .filter((name) => !name.startsWith('.'))
    .flatMap((name) => (name.startsWith('@') ? readdirSync(join(ui, basis, name)).map((n) => `${name}/${n}`) : [name]))
    .map((name) => `${basis}/${name}`)
    .flatMap((pfad) => [pfad, ...installiert(ui, `${pfad}/node_modules`)]);
}

export function pruefeInstallation(ui) {
  const vermerk = join(ui, 'node_modules/.package-lock.json');
  if (!existsSync(vermerk)) return ['Pakete sind nicht installiert'];
  const { '': _, ...soll } = lies(join(ui, 'package-lock.json')).packages;
  const ist = lies(vermerk).packages;
  const vorhanden = new Set(installiert(ui));
  const befunde = [];
  for (const [pfad, p] of Object.entries(soll)) {
    if (!vorhanden.has(pfad)) {
      if (!p.optional) befunde.push(`${pfad} fehlt`);
      continue;
    }
    const fassung = lies(join(ui, pfad, 'package.json')).version;
    if (fassung !== p.version || ist[pfad]?.version !== p.version || ist[pfad]?.integrity !== p.integrity) {
      befunde.push(`${pfad}: Soll ${p.version}, Ist ${fassung}, oder die Pruefsumme weicht ab`);
    }
  }
  for (const pfad of vorhanden) {
    if (!(pfad in soll)) befunde.push(`${pfad} steht nicht im Lockfile`);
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
