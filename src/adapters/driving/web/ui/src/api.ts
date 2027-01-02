// Nachrichten und Aufrufe des lokalen Servers nach SPEC-067.
import { liesErgebnis, liesStatus, type Ergebnis, type Laufstatus } from './lauf';
import { alsObjekt, alsText, type Roh } from './lesen';
import { liesAngebot, type Angebot, type Modul } from './module';

// Danach gilt das Programm als nicht erreichbar.
const fristMs = 10_000;
// Ein volles Ergebnis umfasst mehrere zehn MB.
const ergebnisfristMs = 60_000;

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

export interface Ablehnung {
  art: 'abgelehnt';
  status: number;
  // Betroffener Teil des Formulars, etwa file.
  teil: string | null;
  grund: string;
}

export type Stoerung = { art: 'getrennt' } | { art: 'unerwartet'; status: number };
export type Antwort<T> = { art: 'ok'; inhalt: T } | { art: 'verweigert' } | Stoerung;

type Leser<T> = (roh: Roh) => T | null;

const ausweis = (token: string): RequestInit => ({ headers: { Authorization: `Bearer ${token}` } });

// fragtStartcode nennt, ob die Sitzung einen Startcode verlangt.
export function fragtStartcode(): Promise<Antwort<boolean>> {
  return rufe('/session', {}, ({ start_code_required: verlangt }) => (typeof verlangt === 'boolean' ? verlangt : null));
}

// Ohne verlangten Startcode ist code leer.
// Der Code steht im Inhalt der Anfrage, nie in der Adresse.
export function tauscheCode(code: string): Promise<Antwort<string>> {
  return rufe(
    '/session',
    { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify({ code }) },
    (roh) => alsText(roh['token']),
  );
}

export function ladeAuftragsstand(token: string): Promise<Antwort<Auftragsstand>> {
  return rufe('/api/jobs', ausweis(token), liesAuftragsstand);
}

export function ladeAngebot(token: string): Promise<Antwort<Angebot>> {
  return rufe('/api/modules', ausweis(token), liesAngebot);
}

export function ladeStatus(token: string, lauf: Laufangabe): Promise<Antwort<Laufstatus>> {
  return rufe(lauf.status_url, ausweis(token), (roh) => {
    const status = liesStatus(roh);
    return status?.id === lauf.id ? status : null;
  });
}

export function ladeErgebnis(token: string, lauf: Laufangabe): Promise<Antwort<Ergebnis>> {
  return rufe(`${lauf.status_url}/result`, ausweis(token), liesErgebnis, ergebnisfristMs);
}

// sendeAuftrag überträgt die Datei mit den Vorgaben der Module. fetch meldet keinen Fortschritt beim Senden,
// deshalb XMLHttpRequest. Stockt die Übertragung, beendet sie der Server.
export function sendeAuftrag(
  token: string,
  nummer: number,
  datei: File,
  module: Modul[],
  gesendet: (bytes: number) => void,
): Promise<Antwort<Auftragsstand> | Ablehnung> {
  const formular = new FormData();
  const config = { modules: module.map(({ id }) => ({ id, parameters: {} })) };
  formular.append('profile', JSON.stringify({ config, resource_ids: [], raw_format: null }));
  formular.append('file', datei);

  return new Promise((fertig) => {
    const anfrage = new XMLHttpRequest();
    anfrage.upload.onprogress = ({ loaded }) => gesendet(loaded);
    anfrage.onload = () => {
      const { status, responseText } = anfrage;
      // Mit 200 statt 202 nennt der Server den Lauf, der diese Nummer schon hat. Diese Datei misst er nicht.
      if (status === 200) {
        fertig({ art: 'abgelehnt', status, teil: null, grund: 'Ein anderer Tab hat inzwischen eine Messung gestartet' });
        return;
      }
      fertig((status === 401 ? null : liesAblehnung(status, responseText)) ?? deute(status, responseText, liesAuftragsstand));
    };
    anfrage.onerror = () => fertig({ art: 'getrennt' });
    anfrage.onabort = () => fertig({ art: 'getrennt' });
    anfrage.open('POST', '/api/jobs');
    anfrage.setRequestHeader('Authorization', `Bearer ${token}`);
    anfrage.setRequestHeader('Idempotency-Key', String(nummer));
    anfrage.send(formular);
  });
}

function liesAuftragsstand(roh: Roh): Auftragsstand | null {
  const { reserved_start, last_job, next_start } = roh;
  const gueltig =
    (reserved_start === null || typeof reserved_start === 'number') &&
    (last_job === null || istLaufangabe(last_job)) &&
    typeof next_start === 'number';
  return gueltig ? { reserved_start, last_job, next_start } : null;
}

function istLaufangabe(roh: unknown): roh is Laufangabe {
  const { id, start, status_url } = alsObjekt(roh) ?? {};
  return typeof id === 'string' && typeof start === 'number' && typeof status_url === 'string';
}

function liesAblehnung(status: number, text: string): Ablehnung | null {
  if (status < 400) return null;
  try {
    const roh = alsObjekt(JSON.parse(text)) ?? {};
    const grund = alsText(roh['message']);
    return grund === null ? null : { art: 'abgelehnt', status, teil: alsText(roh['part']), grund };
  } catch {
    return null;
  }
}

async function rufe<T>(pfad: string, anfrage: RequestInit, lies: Leser<T>, frist = fristMs): Promise<Antwort<T>> {
  try {
    const antwort = await fetch(pfad, { ...anfrage, signal: AbortSignal.timeout(frist) });
    return deute(antwort.status, await antwort.text(), lies);
  } catch {
    return { art: 'getrennt' };
  }
}

// lies liefert null, wenn die Antwort nicht die vereinbarte Form hat.
function deute<T>(status: number, text: string, lies: Leser<T>): Antwort<T> {
  if (status === 401) return { art: 'verweigert' };
  const unerwartet = { art: 'unerwartet', status } as const;
  if (status < 200 || status > 299) return unerwartet;
  try {
    const roh: unknown = JSON.parse(text);
    const inhalt = typeof roh === 'object' && roh !== null ? lies(roh as Roh) : null;
    return inhalt === null ? unerwartet : { art: 'ok', inhalt };
  } catch {
    return unerwartet;
  }
}

// stoerungstext beschreibt eine Antwort, die weder Erfolg noch Ablehnung ist.
export function stoerungstext(antwort: Stoerung): string {
  return antwort.art === 'getrennt'
    ? 'Keine Antwort vom Programm. Bitte im Terminal prüfen, ob es noch läuft.'
    : `Das Programm hat unerwartet geantwortet (Status ${antwort.status}).`;
}
