// Module nach SPEC-067, geprüft beim Lesen und aufbereitet für die Anzeige.

export interface Bereich {
  minimum: number;
  maximum: number;
}

export interface Parameter extends Bereich {
  id: string;
  name: string;
  unit: string;
  default: number;
}

export interface Modul {
  id: string;
  name: string;
  version: string;
  parameters: Parameter[];
  constraints: string[];
  channels: Bereich;
  sample_rate_hz: Bereich;
  dependencies: string[];
}

type Roh = Record<string, unknown>;

const alsObjekt = (wert: unknown): Roh | null => (typeof wert === 'object' && wert !== null ? (wert as Roh) : null);

const alsText = (wert: unknown): string | null => (typeof wert === 'string' && wert !== '' ? wert : null);

// alsListe liefert null, wenn ein Eintrag nicht lesbar ist.
function alsListe<T>(wert: unknown, lies: (eintrag: unknown) => T | null): T[] | null {
  if (!Array.isArray(wert)) return null;
  const liste: T[] = [];
  for (const eintrag of wert) {
    const gelesen = lies(eintrag);
    if (gelesen === null) return null;
    liste.push(gelesen);
  }
  return liste;
}

function alsBereich(wert: unknown): Bereich | null {
  const { minimum, maximum } = alsObjekt(wert) ?? {};
  return typeof minimum === 'number' && typeof maximum === 'number' ? { minimum, maximum } : null;
}

function alsParameter(wert: unknown): Parameter | null {
  const roh = alsObjekt(wert) ?? {};
  const [id, name, unit] = [alsText(roh['id']), alsText(roh['name']), alsText(roh['unit'])];
  const [bereich, vorgabe] = [alsBereich(wert), roh['default']];
  if (id === null || name === null || unit === null || bereich === null || typeof vorgabe !== 'number') return null;
  return { id, name, unit, default: vorgabe, ...bereich };
}

function alsModul(wert: unknown): Modul | null {
  const roh = alsObjekt(wert) ?? {};
  const [id, name, version] = [alsText(roh['id']), alsText(roh['name']), alsText(roh['version'])];
  const parameters = alsListe(roh['parameters'], alsParameter);
  const constraints = alsListe(roh['constraints'], alsText);
  const dependencies = alsListe(roh['dependencies'], alsText);
  const [channels, sample_rate_hz] = [alsBereich(roh['channels']), alsBereich(roh['sample_rate_hz'])];
  if (id === null || name === null || version === null) return null;
  if (parameters === null || constraints === null || dependencies === null) return null;
  if (channels === null || sample_rate_hz === null) return null;
  return { id, name, version, parameters, constraints, channels, sample_rate_hz, dependencies };
}

export const liesModule = (roh: Roh): Modul[] | null => alsListe(roh['modules'], alsModul);

const zahl = new Intl.NumberFormat('de-DE', { maximumFractionDigits: 20 });

// Die Einheit 1 kennzeichnet einen Wert ohne Einheit.
const einheiten: Record<string, string> = { frames: 'Frames', '1': '' };

export function mitEinheit(wert: number | string, einheit: string): string {
  const text = typeof wert === 'number' ? zahl.format(wert) : wert;
  return `${text} ${einheiten[einheit] ?? einheit}`.trimEnd();
}

export function bereichstext({ minimum, maximum }: Bereich, einheit = '1'): string {
  const text = minimum === maximum ? zahl.format(minimum) : `${zahl.format(minimum)} bis ${zahl.format(maximum)}`;
  return mitEinheit(text, einheit);
}
