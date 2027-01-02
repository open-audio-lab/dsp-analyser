// Auftragsstatus und Ergebnis nach SPEC-067 und SPEC-003, geprüft beim Lesen.
import { alsObjekt, alsText, type Roh } from './lesen';

const phasen = ['analysis', 'completing', 'cancelling', 'finished'] as const;
const abschluesse = ['complete', 'incomplete', 'cancelled', 'failed'] as const;

export type Phase = (typeof phasen)[number];
export type Abschluss = (typeof abschluesse)[number];

export interface Diagnose {
  code: string | null;
  message: string;
}

export interface Laufstatus {
  id: string;
  sequence: number;
  phase: Phase;
  completion_status: Abschluss | null;
  diagnosis: Diagnose | null;
  rate_hz: number;
  frames: number;
  expected_frames: number | null;
  result_fit_frames: number | null;
  build_version: string;
  module_versions: Record<string, unknown>;
}

const alsAuswahl = <T extends string>(wert: unknown, auswahl: readonly T[]): T | null =>
  auswahl.find((eintrag) => eintrag === wert) ?? null;

const istZahl = (wert: unknown): wert is number => typeof wert === 'number';
const istZahlOderNull = (wert: unknown): wert is number | null => wert === null || istZahl(wert);

// liesStatus verlangt zum Ende einen Abschluss und vor dem Ende keinen.
export function liesStatus(roh: Roh): Laufstatus | null {
  const [id, build_version] = [alsText(roh['id']), alsText(roh['build_version'])];
  const phase = alsAuswahl(roh['phase'], phasen);
  const completion_status = alsAuswahl(roh['completion_status'], abschluesse);
  const module_versions = alsObjekt(roh['module_versions']);
  const { sequence, rate_hz, frames, expected_frames, result_fit_frames } = roh;
  const diagnosis = alsDiagnose(roh['diagnosis']);
  if (id === null || build_version === null || phase === null || module_versions === null) return null;
  if ((phase === 'finished') !== (completion_status !== null) || diagnosis === undefined) return null;
  if (!istZahl(sequence) || !istZahl(rate_hz) || rate_hz <= 0 || !istZahl(frames)) return null;
  if (!istZahlOderNull(expected_frames) || !istZahlOderNull(result_fit_frames)) return null;
  return {
    id, sequence, phase, completion_status, diagnosis, rate_hz, frames, expected_frames, result_fit_frames,
    build_version, module_versions,
  };
}

// alsDiagnose liefert undefined, wenn die Angabe nicht lesbar ist.
function alsDiagnose(wert: unknown): Diagnose | null | undefined {
  if (wert === null) return null;
  const { code, message } = alsObjekt(wert) ?? {};
  return typeof message === 'string' ? { code: alsText(code), message } : undefined;
}

export interface Wert {
  name: string;
  value: number | null;
  unit: string | null;
  status: string;
  reason: string | null;
}

// Messung ist ein Datensatz mit Werten oder eine Lücke ohne Werte.
export interface Messung {
  luecke: boolean;
  kanal: number | null;
  start: number;
  ende: number;
  rate: number;
  endgueltig: boolean;
  werte: Wert[];
}

export interface Ergebnis {
  messungen: Messung[];
  // Der letzte Datensatz nennt den Abschluss des Laufs. Ohne ihn ist das Ergebnis unvollständig.
  abgeschlossen: boolean;
}

// liesErgebnis liefert die Messungen in der Reihenfolge ihrer Bestätigung. Eine spätere Revision ersetzt die
// frühere an deren Platz.
export function liesErgebnis(roh: unknown): Ergebnis | null {
  if (!Array.isArray(roh)) return null;
  const messungen = new Map<string, Messung>();
  for (const eintrag of roh) {
    const satz = alsObjekt(eintrag);
    if (satz === null) return null;
    if (satz['kind'] !== 'measurement' && satz['kind'] !== 'gap') continue;
    const messung = alsMessung(satz);
    if (messung === null) return null;
    messungen.set(JSON.stringify([satz['module_id'], satz['event_id']]), messung);
  }
  const abgeschlossen = alsText(alsObjekt(roh.at(-1))?.['completion_status']) !== null;
  return { messungen: [...messungen.values()], abgeschlossen };
}

function alsMessung(satz: Roh): Messung | null {
  const { channel: kanal, start_frame: start, end_frame: ende, rate_hz: rate } = satz;
  const angaben = alsObjekt(satz['values']);
  if (!istZahlOderNull(kanal) || !istZahl(start) || !istZahl(ende) || !istZahl(rate) || angaben === null) return null;
  const werte: Wert[] = [];
  for (const [name, angabe] of Object.entries(angaben)) {
    const { value, unit, status, reason } = alsObjekt(angabe) ?? {};
    if (!istZahlOderNull(value) || typeof status !== 'string') return null;
    werte.push({ name, value, unit: alsText(unit), status, reason: alsText(reason) });
  }
  return { luecke: satz['kind'] === 'gap', kanal, start, ende, rate, endgueltig: satz['final'] === true, werte };
}
