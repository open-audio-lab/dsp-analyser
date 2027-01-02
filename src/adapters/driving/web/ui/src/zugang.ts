// Sitzungstoken und Startnummern liegen im Speicher des Tabs und überstehen das Neuladen (SPEC-067). Sperrt der
// Browser diesen Speicher, gelten sie bis zum Neuladen.
import { alsObjekt } from './lesen';

const tokenSchluessel = 'dsp-analyser-token';
const startSchluessel = 'dsp-analyser-starts';

function lies(schluessel: string): string | null {
  try {
    return sessionStorage.getItem(schluessel);
  } catch {
    return null;
  }
}

function merke(schluessel: string, wert: string): void {
  try {
    sessionStorage.setItem(schluessel, wert);
  } catch {
    // Der Wert bleibt in der Ansicht.
  }
}

export const leseToken = (): string | null => lies(tokenSchluessel);

export const merkeToken = (token: string): void => merke(tokenSchluessel, token);

export function vergissZugang(): void {
  try {
    sessionStorage.removeItem(tokenSchluessel);
    sessionStorage.removeItem(startSchluessel);
  } catch {
    // Ohne Speicher ist nichts zu entfernen.
  }
}

// Starts ordnet den Startnummern dieses Tabs die Namen ihrer Dateien zu.
export type Starts = Map<number, string>;

export function leseStarts(): Starts {
  try {
    const roh = alsObjekt(JSON.parse(lies(startSchluessel) ?? '{}')) ?? {};
    return new Map(Object.entries(roh).map(([nummer, name]) => [Number(nummer), String(name)]));
  } catch {
    return new Map();
  }
}

export const merkeStarts = (starts: Starts): void => merke(startSchluessel, JSON.stringify(Object.fromEntries(starts)));
