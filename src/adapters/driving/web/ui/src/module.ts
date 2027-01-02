// Module und Grenzen nach SPEC-067, geprüft beim Lesen und aufbereitet für die Anzeige.
import { alsListe, alsObjekt, alsText, type Roh } from './lesen';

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

export interface Grenzen {
  input_file_bytes: number;
  result_store_bytes: number;
}

export interface Angebot {
  module: Modul[];
  grenzen: Grenzen;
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

export function liesAngebot(roh: Roh): Angebot | null {
  const module = alsListe(roh['modules'], alsModul);
  const { input_file_bytes, result_store_bytes } = alsObjekt(roh['limits']) ?? {};
  if (module === null || typeof input_file_bytes !== 'number' || typeof result_store_bytes !== 'number') return null;
  return { module, grenzen: { input_file_bytes, result_store_bytes } };
}
