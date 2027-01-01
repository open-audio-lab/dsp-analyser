// Nachrichten und Aufrufe des lokalen Servers nach SPEC-067.
import { liesModule, type Modul } from './module';

// Danach gilt das Programm als nicht erreichbar.
const fristMs = 10_000;

export interface Laufangabe {
  id: string;
  start: number;
  status_url: string;
}

export interface Auftragsstand {
  reserved_start: number | null;
  last_job: Laufangabe | null;
  next_start: number;
}

export type Antwort<T> =
  | { art: 'ok'; inhalt: T }
  | { art: 'verweigert' }
  | { art: 'getrennt' }
  | { art: 'unerwartet'; status: number };

// Der Code steht im Inhalt der Anfrage, nie in der Adresse.
export function tauscheCode(code: string): Promise<Antwort<string>> {
  return rufe(
    '/session',
    { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ code }) },
    (roh) => (typeof roh['token'] === 'string' && roh['token'] !== '' ? roh['token'] : null),
  );
}

export function ladeAuftragsstand(token: string): Promise<Antwort<Auftragsstand>> {
  return rufe('/api/jobs', { headers: { Authorization: `Bearer ${token}` } }, (roh) => {
    const { reserved_start, last_job, next_start } = roh;
    const gueltig =
      (reserved_start === null || typeof reserved_start === 'number') &&
      (last_job === null || istLaufangabe(last_job)) &&
      typeof next_start === 'number';
    return gueltig ? { reserved_start, last_job, next_start } : null;
  });
}

function istLaufangabe(roh: unknown): roh is Laufangabe {
  if (typeof roh !== 'object' || roh === null) return false;
  const { id, start, status_url } = roh as Record<string, unknown>;
  return typeof id === 'string' && typeof start === 'number' && typeof status_url === 'string';
}

export function ladeModule(token: string): Promise<Antwort<Modul[]>> {
  return rufe('/api/modules', { headers: { Authorization: `Bearer ${token}` } }, liesModule);
}

// lies liefert null, wenn die Antwort nicht die vereinbarte Form hat.
async function rufe<T>(
  pfad: string,
  anfrage: RequestInit,
  lies: (roh: Record<string, unknown>) => T | null,
): Promise<Antwort<T>> {
  let antwort: Response;
  try {
    antwort = await fetch(pfad, { ...anfrage, signal: AbortSignal.timeout(fristMs) });
  } catch {
    return { art: 'getrennt' };
  }
  if (antwort.status === 401) return { art: 'verweigert' };

  const unerwartet = { art: 'unerwartet', status: antwort.status } as const;
  if (!antwort.ok) return unerwartet;
  try {
    const roh: unknown = await antwort.json();
    const inhalt = typeof roh === 'object' && roh !== null ? lies(roh as Record<string, unknown>) : null;
    return inhalt === null ? unerwartet : { art: 'ok', inhalt };
  } catch {
    return unerwartet;
  }
}

// stoerung beschreibt eine Antwort, die weder Erfolg noch Ablehnung ist.
export function stoerung(antwort: { art: 'getrennt' } | { art: 'unerwartet'; status: number }): string {
  return antwort.art === 'getrennt'
    ? 'Keine Antwort vom Programm. Bitte im Terminal prüfen, ob es noch läuft.'
    : `Das Programm hat unerwartet geantwortet (Status ${antwort.status}).`;
}
