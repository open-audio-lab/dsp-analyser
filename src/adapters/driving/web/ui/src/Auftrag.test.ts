// Ablauf eines Auftrags in der Oberfläche, gegen einen nachgestellten Server.
import { flushSync, mount, unmount } from 'svelte';
import { afterEach, beforeEach, expect, test, vi } from 'vitest';

import App from './App.svelte';

const modul = {
  id: 'level',
  name: 'Pegel',
  version: '1.0.0',
  parameters: [{ id: 'w', name: 'Fensterlänge', unit: 'frames', default: 1024, minimum: 1, maximum: 192000 }],
  constraints: [],
  channels: { minimum: 1, maximum: 8 },
  sample_rate_hz: { minimum: 8000, maximum: 192000 },
  dependencies: [],
};

interface Lauf {
  id: string;
  start: number;
  status_url: string;
}

// server hält, was der echte Server zum jeweiligen Zeitpunkt antwortet.
let server: {
  reserved_start: number | null;
  last_job: Lauf | null;
  next_start: number;
  grenze: number;
  status: Record<string, unknown>;
  ergebnis: unknown;
  // Ersetzt die Antwort zu einem Pfad, ohne Antwort ist die Verbindung getrennt.
  stattdessen: Map<string, (() => Response) | null>;
};
let app: Record<string, unknown> | undefined;
let abrufe: string[];

const lauf = (start: number): Lauf => ({ id: `L${start}`, start, status_url: `/api/jobs/L${start}` });

const laufend = (mehr: Record<string, unknown> = {}): Record<string, unknown> => ({
  id: 'L1',
  sequence: 1,
  phase: 'analysis',
  completion_status: null,
  diagnosis: null,
  rate_hz: 48000,
  frames: 24000,
  expected_frames: 96000,
  result_fit_frames: null,
  build_version: 'v1',
  module_versions: { level: '1.0.0' },
  ...mehr,
});

const beendet = (mehr: Record<string, unknown> = {}): Record<string, unknown> =>
  laufend({ sequence: 9, phase: 'finished', completion_status: 'complete', frames: 96000, ...mehr });

const messung = (i: number, mehr: Record<string, unknown> = {}): Record<string, unknown> => ({
  kind: 'measurement',
  module_id: 'level',
  event_id: `0:${i}`,
  channel: 0,
  start_frame: i * 1024,
  end_frame: (i + 1) * 1024,
  rate_hz: 48000,
  final: true,
  completion_status: null,
  values: { rms: { value: 0.35355339, unit: 'FS', status: 'valid', reason: null } },
  ...mehr,
});

const ende = (abschluss = 'complete'): Record<string, unknown> => ({ kind: 'completion', completion_status: abschluss });

// Übertragung des Browsers, deren Verlauf der Test steuert.
class Uebertragung {
  static alle: Uebertragung[] = [];
  upload: { onprogress?: (e: { loaded: number }) => void } = {};
  onload?: () => void;
  onerror?: () => void;
  status = 0;
  responseText = '';
  ziel = '';
  koepfe: Record<string, string> = {};
  formular = new FormData();

  open(methode: string, pfad: string): void {
    this.ziel = `${methode} ${pfad}`;
  }
  setRequestHeader(name: string, wert: string): void {
    this.koepfe[name] = wert;
  }
  send(formular: FormData): void {
    this.formular = formular;
    Uebertragung.alle.push(this);
  }
  sendet(bytes: number): void {
    this.upload.onprogress?.({ loaded: bytes });
    flushSync();
  }
  antwortet(status: number, inhalt: unknown): void {
    this.status = status;
    this.responseText = typeof inhalt === 'string' ? inhalt : JSON.stringify(inhalt);
    this.onload?.();
  }
}

const stand = (): Record<string, unknown> => {
  const { reserved_start, last_job, next_start } = server;
  return { reserved_start, last_job, next_start };
};

const text = (): string => (document.body.textContent ?? '').replace(/\s+/g, ' ');
const finde = (teil: string): Promise<void> => vi.waitFor(() => expect(text()).toContain(teil), { timeout: 4000 });
const schritt = (): string | undefined => document.querySelector('nav [aria-current=step]')?.textContent?.trim();

function knopf(name: string): HTMLButtonElement {
  const treffer = [...document.querySelectorAll('button')].filter((k) => k.textContent?.trim() === name);
  if (treffer[0] === undefined || treffer.length > 1) throw new Error(`${treffer.length} Knöpfe „${name}“`);
  return treffer[0];
}

const waehlbar = (): string[] => [...document.querySelectorAll('nav button')].map((k) => k.textContent?.trim() ?? '');

async function oeffne(): Promise<void> {
  app = mount(App, { target: document.body });
  await vi.waitFor(() => expect(schritt()).toBeDefined());
}

async function neuLaden(): Promise<void> {
  if (app !== undefined) await unmount(app);
  await oeffne();
}

function waehle(datei: File | null): void {
  const feld = document.querySelector<HTMLInputElement>('input[type=file]');
  if (feld === null) throw new Error('Dateifeld fehlt');
  Object.defineProperty(feld, 'files', { configurable: true, value: datei === null ? [] : [datei] });
  feld.dispatchEvent(new Event('change', { bubbles: true }));
  flushSync();
}

const datei = (name = 'a.wav', inhalt: BlobPart = 'x'.repeat(4096)): File => new File([inhalt], name);

// Wählt eine Datei, startet und liefert die begonnene Übertragung.
function starte(name = 'a.wav'): Uebertragung {
  waehle(datei(name));
  knopf('Analyse starten').click();
  flushSync();
  const neueste = Uebertragung.alle.at(-1);
  if (neueste === undefined) throw new Error('keine Übertragung');
  return neueste;
}

function nimmAn(uebertragung: Uebertragung, nummer: number): void {
  server.last_job = lauf(nummer);
  server.next_start = nummer + 1;
  uebertragung.antwortet(202, stand());
}

beforeEach(() => {
  sessionStorage.clear();
  sessionStorage.setItem('dsp-analyser-token', 'T1');
  Uebertragung.alle = [];
  abrufe = [];
  server = {
    reserved_start: null,
    last_job: null,
    next_start: 1,
    grenze: 8192,
    status: laufend(),
    ergebnis: [messung(0), ende()],
    stattdessen: new Map(),
  };
  vi.stubGlobal('XMLHttpRequest', Uebertragung);
  vi.stubGlobal('fetch', (pfad: string) => {
    abrufe.push(pfad);
    const eigene = server.stattdessen.get(pfad);
    if (eigene === null) return Promise.reject(new TypeError('getrennt'));
    if (eigene !== undefined) return Promise.resolve(eigene());
    const inhalte: Record<string, unknown> = {
      '/api/jobs': stand(),
      '/api/modules': { modules: [modul], limits: { input_file_bytes: server.grenze, result_store_bytes: 67108864 } },
      ...(server.last_job && {
        [server.last_job.status_url]: server.status,
        [`${server.last_job.status_url}/result`]: server.ergebnis,
      }),
    };
    return Promise.resolve(
      pfad in inhalte ? new Response(JSON.stringify(inhalte[pfad])) : new Response('{"message":"fehlt"}', { status: 404 }),
    );
  });
});

afterEach(async () => {
  if (app !== undefined) await unmount(app);
  app = undefined;
  vi.unstubAllGlobals();
});

test('führt von der Dateiwahl über die Messung zum Ergebnis', async () => {
  await oeffne();
  expect(knopf('Analyse starten').getAttribute('aria-disabled')).toBe('true');
  expect(text()).toContain('Bitte zuerst eine Datei auswählen');
  expect(waehlbar()).toEqual([]);

  const u = starte();
  expect(schritt()).toBe('Analyse');
  expect([u.ziel, u.koepfe]).toEqual(['POST /api/jobs', { Authorization: 'Bearer T1', 'Idempotency-Key': '1' }]);
  expect(JSON.parse(String(u.formular.get('profile')))).toEqual({
    config: { modules: [{ id: 'level', parameters: {} }] },
    resource_ids: [],
    raw_format: null,
  });
  expect((u.formular.get('file') as File).size).toBe(4096);
  expect(sessionStorage.getItem('dsp-analyser-starts')).toBe('{"1":"a.wav"}');

  u.sendet(1024);
  expect(text()).toContain('Übertragen: 1 KiB von 4 KiB');
  expect(text()).toContain('Datei wird übertragen');
  expect(document.querySelector('progress')?.value).toBe(1024);
  u.sendet(5000);
  expect(text()).toContain('Auftrag wird geprüft');
  expect(text()).toContain('Datei übertragen: abgeschlossen');

  nimmAn(u, 1);
  await finde('25 % der Aufnahme gemessen');
  expect(text()).toContain('0,500 s von 2,000 s · 24.000 von 96.000 Frames');
  expect(text()).toContain('Messung ausführen: läuft');
  expect(document.querySelector('main [role=status]')?.textContent).toBe('Messung läuft');
  expect(waehlbar()).toEqual([]);

  server.status = laufend({ sequence: 2, phase: 'completing', frames: 96000 });
  await finde('Ergebnis abschließen: läuft');
  server.status = beendet();
  await finde('Messwerte');
  expect(schritt()).toBe('Ergebnisse');
  expect(text()).toContain('a.wav');
  await vi.waitFor(() => expect(document.activeElement?.textContent).toBe('Ergebnisse'));
  expect(waehlbar()).toEqual(['Einrichten', 'Analyse']);
  expect(Uebertragung.alle).toHaveLength(1);

  // Für die nächste Messung ist eine neue Wahl nötig, das Programm hat die Datei freigegeben.
  knopf('Einrichten').click();
  flushSync();
  expect(text()).toContain('Datei auswählen');
  expect(text()).not.toContain('a.wav');
});

test('zeigt Werte, Stille, Lücken und vorläufige Werte mit Status', async () => {
  server.last_job = lauf(1);
  server.status = beendet();
  const wert = (value: number | null, unit: string, status = 'valid', reason: string | null = null) => ({
    value, unit, status, reason,
  });
  server.ergebnis = [
    messung(0, {
      values: { a: wert(1, '1'), peak: wert(0.5, 'FS'), rms: wert(0.35355339, 'FS'), rms_dbfs: wert(-9.030899869919436, 'dBFS') },
    }),
    messung(1, {
      channel: 1,
      end_frame: 1025,
      final: false,
      values: { rms: wert(0, 'FS'), peak: wert(1.5e-9, 'FS'), rms_dbfs: wert(null, 'dBFS', 'undefined', 'silence') },
    }),
    messung(2, { kind: 'gap', channel: null, values: {} }),
    messung(0, { event_id: '0:1', channel: 1, values: { neu: wert(2, '1', 'extrapolated', 'x') } }),
    ende(),
  ];
  await oeffne();
  await finde('Messwerte');

  const zeilen = [...document.querySelectorAll('tbody tr')].map((z) => [...z.children].map((f) => f.textContent));
  const fenster = ['0,00000 bis 0,02133', '0 bis 1.023', '0'];
  const koepfe = [...document.querySelectorAll('thead th')].map((k) => k.textContent);
  expect(koepfe).toEqual(['Zeit in s', 'Frames', 'Kanal', 'Größe', 'Wert', 'Einheit', 'Status']);
  expect(zeilen).toEqual([
    [...fenster, 'RMS', '0,353553', 'FS', 'Gültig'],
    [...fenster, 'Spitzenwert', '0,500000', 'FS', 'Gültig'],
    [...fenster, 'RMS-Pegel', '-9,03090', 'dBFS', 'Gültig'],
    [...fenster, 'a', '1,000000', '', 'Gültig'],
    // Die spätere Revision desselben Ereignisses steht an der Stelle der früheren.
    ['0,00000 bis 0,02133', '0 bis 1.023', '1', 'neu', '2,000000', '', 'Hochgerechnet: x'],
    ['0,04267 bis 0,06400', '2.048 bis 3.071', 'alle', 'Lücke', '–', '', 'Keine Messung'],
  ]);

  server.ergebnis = [
    messung(1, {
      end_frame: 1025,
      final: false,
      values: { rms: wert(0, 'FS'), peak: wert(1.5e-9, 'FS'), rms_dbfs: wert(null, 'dBFS', 'undefined', 'silence') },
    }),
    ende(),
  ];
  await neuLaden();
  await finde('Stille');
  expect([...document.querySelectorAll('tbody tr')].map((z) => [...z.children].slice(4).map((f) => f.textContent))).toEqual([
    ['0,000000', 'FS', 'Gültig, nicht endgültig'],
    ['1,5E-9', 'FS', 'Gültig, nicht endgültig'],
    ['–', 'dBFS', 'Nicht definiert: Stille, nicht endgültig'],
  ]);
});

test('teilt ein großes Ergebnis in Seiten', async () => {
  server.last_job = lauf(1);
  server.status = beendet();
  server.ergebnis = [...Array.from({ length: 113_352 }, (_, i) => messung(i)), ende()];
  await oeffne();
  await finde('Seite 1 von 2.268');
  const zeilen = (): number => document.querySelectorAll('tbody tr').length;
  const erste = (): string | null | undefined => document.querySelector('tbody td + td')?.textContent;
  expect([zeilen(), erste()]).toEqual([50, '0 bis 1.023']);

  knopf('Zurück').click();
  flushSync();
  expect(erste()).toBe('0 bis 1.023');
  knopf('Weiter').click();
  flushSync();
  expect(erste()).toBe('51.200 bis 52.223');

  const feld = document.querySelector<HTMLInputElement>('input[type=number]');
  if (feld === null) throw new Error('Seitenfeld fehlt');
  for (const [eingabe, soll, rest] of [['9999', '2268', 2], ['-3', '1', 50], ['', '1', 50], ['2268', '2268', 2]] as const) {
    feld.value = eingabe;
    feld.dispatchEvent(new Event('change', { bubbles: true }));
    flushSync();
    expect([feld.value, zeilen()]).toEqual([soll, rest]);
  }
  knopf('Weiter').click();
  flushSync();
  expect(text()).toContain('Seite 2.268 von 2.268');
}, 20_000);

test.each([
  [413, { part: 'file', message: 'Datei ist zu groß' }, 'Nicht gestartet: Datei ist zu groß. Bitte eine kleinere Datei auswählen.'],
  [422, { part: 'file', message: 'kein RIFF' }, 'Nicht gestartet: kein RIFF. Bitte eine andere Datei auswählen.'],
  [422, { part: 'profile', message: 'x' }, 'Nicht gestartet: x. Bitte erneut starten.'],
  [507, { part: 'file', message: 'x' }, 'Platz schaffen'],
  [503, { part: null, message: 'x' }, 'Bitte das Programm neu starten.'],
  [408, { part: null, message: 'Übertragung stockt' }, 'Übertragung stockt. Bitte erneut starten.'],
  [500, 'kein JSON', 'Die Übertragung wurde unterbrochen'],
])('nennt nach einer Ablehnung Grund und nächsten Schritt: %i', async (status, inhalt, soll) => {
  await oeffne();
  const u = starte();
  server.next_start = 2;
  u.antwortet(status, inhalt);
  await finde(soll);
  expect(document.querySelector('main [role=alert]')?.textContent).toContain(soll);
  expect(schritt()).toBe('Einrichten');
  // Die Datei bleibt gewählt, der nächste Versuch nimmt die nächste freie Nummer.
  expect(text()).toContain('a.wav');
  knopf('Analyse starten').click();
  flushSync();
  expect(Uebertragung.alle.at(-1)?.koepfe['Idempotency-Key']).toBe('2');
  expect(text()).not.toContain(soll);

  // Der gelungene zweite Versuch führt zum Ergebnis, die alte Ablehnung spielt keine Rolle mehr.
  server.status = beendet({ id: 'L2' });
  nimmAn(Uebertragung.alle.at(-1) ?? u, 2);
  await finde('Messwerte');
  expect(schritt()).toBe('Ergebnisse');
});

test('erhält das bisherige Ergebnis bei einer Ablehnung und ersetzt es nach der Annahme', async () => {
  server.last_job = lauf(1);
  server.next_start = 2;
  server.status = beendet();
  sessionStorage.setItem('dsp-analyser-starts', '{"1":"alt.wav"}');
  await oeffne();
  await finde('alt.wav');

  knopf('Neue Analyse').click();
  flushSync();
  expect(text()).toContain('Mit der Annahme der neuen Messung verfällt das bisherige Ergebnis');
  expect(text()).toContain('Datei auswählen');
  const u = starte('neu.wav');
  expect(text()).toContain('neu.wav');
  expect(waehlbar()).toEqual(['Ergebnisse']);
  // Stand und Kennung des vorigen Laufs gehören nicht zum neuen Start.
  const ohneAltes = (): void => {
    for (const alt of ['100 %', 'L1', 'Auftragsdetails']) expect(text()).not.toContain(alt);
  };
  ohneAltes();
  u.sendet(5000);
  expect(text()).toContain('Auftrag wird geprüft');
  ohneAltes();
  knopf('Ergebnisse').click();
  flushSync();
  // Während der Übertragung ist kein weiterer Start möglich.
  expect(text()).not.toContain('Neue Analyse');
  expect(text()).toContain('alt.wav');
  expect(text()).not.toContain('neu.wav');

  server.next_start = 3;
  u.antwortet(422, { part: 'file', message: 'defekt' });
  await finde('Nicht gestartet: defekt');
  knopf('Ergebnisse').click();
  flushSync();
  expect(text()).toContain('alt.wav');
  expect(text()).toContain('0,353553');

  knopf('Einrichten').click();
  flushSync();
  const zweiter = starte('neu.wav');
  server.status = laufend({ id: 'L3' });
  nimmAn(zweiter, 3);
  await finde('25 %');
  expect(waehlbar()).toEqual([]);
  expect(text()).toContain('neu.wav');
  expect(text()).toContain('L3');
});

test('startet je Klick nur einmal und sendet keine zu große Datei', async () => {
  server.grenze = 2048;
  await oeffne();
  waehle(datei());
  expect(text()).toContain('Die Datei ist größer als 2 KiB. Bitte eine kleinere Datei auswählen.');
  knopf('Analyse starten').click();
  await vi.waitFor(() => expect(document.activeElement?.textContent?.trim()).toBe('Datei wechseln'));
  expect(Uebertragung.alle).toHaveLength(0);

  waehle(datei('b.wav', 'x'));
  // Ein abgebrochener Dialog lässt die Wahl unverändert.
  waehle(null);
  expect(text()).toContain('b.wav');
  const start = knopf('Analyse starten');
  start.click();
  start.click();
  expect(Uebertragung.alle).toHaveLength(1);
});

test('klärt einen Start mit unterbrochener Antwort über die gemerkte Nummer', async () => {
  await oeffne();
  const u = starte();
  server.reserved_start = 1;
  server.next_start = 2;
  u.onerror?.();
  await vi.waitFor(() => expect(abrufe.filter((p) => p === '/api/jobs').length).toBeGreaterThan(2), { timeout: 3000 });
  expect(text()).toContain('Auftrag wird geprüft');
  expect(waehlbar()).toEqual([]);

  server.reserved_start = null;
  server.last_job = lauf(1);
  await finde('25 %');
  expect(text()).toContain('a.wav');
  expect(Uebertragung.alle).toHaveLength(1);
});

test('meldet nach dem Neuladen eine abgebrochene Übertragung', async () => {
  await oeffne();
  starte();
  server.next_start = 2;
  await neuLaden();
  await finde('Die Übertragung wurde unterbrochen, zu dieser Datei gibt es kein Ergebnis');
  expect(schritt()).toBe('Einrichten');

  // Die Meldung gilt diesem Start, nicht jedem weiteren Neuladen.
  await neuLaden();
  expect(text()).not.toContain('unterbrochen');
});

test('übernimmt nach dem Neuladen den laufenden Auftrag ohne zweiten Start', async () => {
  await oeffne();
  nimmAn(starte('probe.wav'), 1);
  await finde('25 %');
  server.status = laufend({ sequence: 5, frames: 48000 });
  await neuLaden();
  await finde('50 %');
  expect(text()).toContain('probe.wav');
  expect(text()).toContain('L1');
  expect(Uebertragung.alle).toHaveLength(1);
});

test('kennzeichnet den Stand bei getrennter Verbindung und verbindet erneut', async () => {
  server.last_job = lauf(1);
  await oeffne();
  await finde('25 %');
  server.stattdessen.set('/api/jobs/L1', null);
  await finde('Der gezeigte Stand ist veraltet');
  expect(text()).toContain('Verbindung gestört');
  expect(text()).toContain('25 %');
  const bisher = abrufe.length;
  await new Promise((fertig) => setTimeout(fertig, 700));
  expect(abrufe).toHaveLength(bisher);

  server.stattdessen.set('/api/jobs', null);
  knopf('Erneut verbinden').click();
  await vi.waitFor(() => expect(abrufe.length).toBeGreaterThan(bisher));
  expect(text()).toContain('Verbindung wird aufgebaut');
  await finde('Erneut verbinden');
  expect(text()).toContain('Der gezeigte Stand ist veraltet');

  server.stattdessen.clear();
  server.status = beendet();
  knopf('Erneut verbinden').click();
  await finde('Messwerte');
  expect(text()).toContain('Sitzung aktiv');
});

test('übernimmt nur neuere Stände', async () => {
  server.last_job = lauf(1);
  server.status = laufend({ sequence: 4, frames: 48000 });
  await oeffne();
  await finde('50 %');
  server.status = laufend({ sequence: 3, frames: 24000 });
  const bisher = abrufe.length;
  await vi.waitFor(() => expect(abrufe.length).toBeGreaterThan(bisher + 1), { timeout: 3000 });
  expect(text()).toContain('50 %');
});

test('folgt einem ersetzten Lauf und meldet einen fehlenden', async () => {
  server.last_job = lauf(1);
  await oeffne();
  await finde('25 %');
  server.last_job = lauf(2);
  server.status = laufend({ id: 'L2', frames: 48000 });
  await finde('50 %');
  expect(text()).toContain('L2');

  server.stattdessen.set('/api/jobs/L2', () => new Response('{"message":"x"}', { status: 404 }));
  await finde('Der gezeigte Stand ist veraltet');
  expect(text()).toContain('Status 404');
}, 15_000);

test.each([
  ['incomplete', 'SPEC-014 LIMIT_REACHED', 'Limit erreicht. voll', 'Messung fehlgeschlagen'],
  ['failed', 'SPEC-012 INVALID_INPUT', 'Grund: voll', 'Messung fehlgeschlagen'],
  ['cancelled', null, 'Grund: voll', 'Messung abgebrochen'],
])('zeigt einen vorzeitig beendeten Lauf mit Teilstand: %s', async (abschluss, code, grund, lage) => {
  server.last_job = lauf(1);
  server.status = beendet({ completion_status: abschluss, frames: 24000, diagnosis: { code, module: null, message: 'voll' } });
  server.ergebnis = [messung(0), ende(abschluss)];
  await oeffne();
  await finde('Teilstand ansehen');
  expect(schritt()).toBe('Analyse');
  for (const teil of [grund, lage, '25 %', 'Unvollständig: 1 Messungen', 'Messung ausführen: nicht abgeschlossen']) {
    expect(text()).toContain(teil);
  }

  knopf('Teilstand ansehen').click();
  flushSync();
  expect(text()).toContain('Unvollständig, die Messung endete vorzeitig');
  expect(text()).toContain('0,353553');
  knopf('Analyse').click();
  flushSync();
  knopf('Neue Analyse').click();
  flushSync();
  expect(schritt()).toBe('Einrichten');
});

test.each([
  ['complete', 'Die Aufnahme enthält keine Audiodaten', 'Ergebnisse'],
  ['failed', 'Es liegen keine bestätigten Messwerte vor', 'Analyse'],
])('erklärt ein leeres Ergebnis: %s', async (abschluss, soll, ansicht) => {
  server.last_job = lauf(1);
  server.status = beendet({ completion_status: abschluss, frames: 0, expected_frames: 0 });
  server.ergebnis = [ende(abschluss)];
  await oeffne();
  await vi.waitFor(() => expect(waehlbar()).toContain('Einrichten'));
  expect(schritt()).toBe(ansicht);
  expect(text()).not.toContain('NaN');
  if (ansicht === 'Analyse') knopf('Ergebnisse').click();
  flushSync();
  expect(text()).toContain(soll);
  expect(document.querySelector('table')).toBeNull();
});

test('nennt bei unbekannter Länge die Position und warnt vor einem zu großen Ergebnis', async () => {
  server.last_job = lauf(1);
  server.status = laufend({ expected_frames: null, frames: 48000 * 61 });
  await oeffne();
  await finde('1:01 min gemessen · 2.928.000 Frames. Die Länge der Aufnahme ist nicht bekannt.');
  expect(document.querySelector('progress')).toBeNull();
  // Die Zahl wächst sichtbar, damit wirkt eine lange Messung nicht wie ein Stillstand.
  server.status = laufend({ sequence: 2, expected_frames: null, frames: 48000 * 3700, result_fit_frames: 58_036_224 });
  await finde('1:01:40 h gemessen');
  expect(text()).toContain('Die Ergebnisse passen nur bis 20:09 min in den Speicher');
});

test.each([
  ['Status ohne Abschluss', '/api/jobs/L1', { ...beendet(), completion_status: null }],
  ['fremde Kennung', '/api/jobs/L1', { ...beendet(), id: 'L7' }],
  ['unbekannte Phase', '/api/jobs/L1', laufend({ phase: 'neu' })],
  ['Abschluss vor dem Ende', '/api/jobs/L1', laufend({ completion_status: 'complete' })],
  ['Rate null', '/api/jobs/L1', laufend({ rate_hz: 0 })],
  ['Diagnose als Text', '/api/jobs/L1', laufend({ diagnosis: 'x' })],
  ['Ergebnis ohne Liste', '/api/jobs/L1/result', { kind: 'completion', completion_status: 'complete' }],
  ['Messung ohne Werte', '/api/jobs/L1/result', [messung(0, { values: null }), ende()]],
  ['Wert als Text', '/api/jobs/L1/result', [messung(0, { values: { a: { value: '1', status: 'valid' } } }), ende()]],
])('zeigt keine Werte aus einer unlesbaren Antwort: %s', async (_, pfad, inhalt) => {
  server.last_job = lauf(1);
  server.status = beendet();
  server.stattdessen.set(pfad, () => new Response(JSON.stringify(inhalt)));
  await oeffne();
  await finde('unerwartet geantwortet (Status 200)');
  expect(waehlbar()).toEqual([]);
  expect(document.querySelector('table')).toBeNull();
});

test.each(['/api/jobs/L1', '/api/jobs/L1/result'])('verweist bei verlorener Sitzung auf den Neustart: %s', async (pfad) => {
  server.last_job = lauf(1);
  server.status = beendet();
  server.stattdessen.set(pfad, () => new Response('', { status: 401 }));
  app = mount(App, { target: document.body });
  await finde('neu starten');
  expect(sessionStorage.length).toBe(0);
  expect(document.querySelector('nav')).toBeNull();
});

test('sperrt auch, wenn der Start die Sitzung verliert', async () => {
  await oeffne();
  starte().antwortet(401, { message: 'x' });
  await finde('neu starten');
  expect(sessionStorage.length).toBe(0);
});

// kopf baut eine WAV-Datei mit den genannten Angaben.
function wav(angaben: { code?: number; laenge?: number; daten?: number; davor?: number; erweitert?: boolean }): ArrayBuffer {
  const { code = 1, daten = 9600, laenge = daten, davor = 0, erweitert = false } = angaben;
  const fmt = erweitert ? 40 : 16;
  const vorspann = davor === 0 ? 0 : 8 + davor + (davor % 2);
  const puffer = new ArrayBuffer(28 + vorspann + fmt + daten);
  const sicht = new DataView(puffer);
  const schreibe = (ab: number, t: string): void => [...t].forEach((z, i) => sicht.setUint8(ab + i, z.charCodeAt(0)));
  schreibe(0, 'RIFF');
  schreibe(8, 'WAVE');
  let ab = 12;
  if (davor > 0) {
    schreibe(ab, 'LIST');
    sicht.setUint32(ab + 4, davor, true);
    ab += vorspann;
  }
  schreibe(ab, 'fmt ');
  sicht.setUint32(ab + 4, fmt, true);
  sicht.setUint16(ab + 8, erweitert ? 0xfffe : code, true);
  sicht.setUint16(ab + 10, 2, true);
  sicht.setUint32(ab + 12, 48000, true);
  sicht.setUint16(ab + 20, 4, true);
  sicht.setUint16(ab + 22, 16, true);
  if (erweitert) sicht.setUint16(ab + 32, code, true);
  ab += 8 + fmt;
  schreibe(ab, 'data');
  sicht.setUint32(ab + 4, laenge, true);
  return puffer;
}

test.each([
  ['PCM', wav({}), 'WAV, PCM 16 Bit', '0,050 s · 2.400 Frames'],
  ['weiterer Abschnitt davor', wav({ davor: 5 }), 'WAV, PCM 16 Bit', '0,050 s · 2.400 Frames'],
  ['erweiterter Kopf', wav({ code: 3, erweitert: true }), 'WAV, Float 16 Bit', '0,050 s · 2.400 Frames'],
  ['Platzhalter als Länge', wav({ laenge: 0xffffffff }), 'WAV, PCM 16 Bit', 'Noch ungeprüft'],
  ['angefangener Frame', wav({ laenge: 9598 }), 'WAV, PCM 16 Bit', 'Noch ungeprüft'],
  ['leer', wav({ daten: 0 }), 'WAV, PCM 16 Bit', '0,000 s · 0 Frames'],
  ['anderes Format', wav({ code: 85 }), 'Noch ungeprüft', 'Noch ungeprüft'],
  ['kein WAV', new TextEncoder().encode('ID3'.repeat(20)).buffer, 'Noch ungeprüft', 'Noch ungeprüft'],
  ['abgeschnitten', wav({}).slice(0, 30), 'Noch ungeprüft', 'Noch ungeprüft'],
])('zeigt die Angaben aus dem Dateikopf: %s', async (_, inhalt, format, dauer) => {
  server.grenze = 1e9;
  await oeffne();
  waehle(datei('k.wav', inhalt as ArrayBuffer));
  const angabe = (name: string): string | undefined =>
    [...document.querySelectorAll('[aria-labelledby=datei] dl div')]
      .find((d) => d.children[0]?.textContent === name)
      ?.children[1]?.textContent?.replace(/\s+/g, ' ')
      .trim();
  await vi.waitFor(() => expect([angabe('Format'), angabe('Dauer')]).toEqual([format, dauer]));
  expect(knopf('Analyse starten').getAttribute('aria-disabled')).toBe('false');
});

test('fragt nach dem Schließen der Ansicht nichts mehr ab', async () => {
  server.last_job = lauf(1);
  await oeffne();
  await finde('25 %');
  if (app !== undefined) await unmount(app);
  app = undefined;
  const bisher = abrufe.length;
  await new Promise((fertig) => setTimeout(fertig, 1200));
  expect(abrufe).toHaveLength(bisher);
});

test('ordnet die Messung eines anderen Tabs nicht der eigenen Datei zu', async () => {
  await oeffne();
  const u = starte('eigene.wav');
  // Der andere Tab hat dieselbe Nummer zuerst verwendet, der Server wiederholt dessen Auftrag mit 200.
  server.last_job = lauf(1);
  server.next_start = 2;
  u.antwortet(200, stand());
  await finde('Ein anderer Tab hat inzwischen eine Messung gestartet. Bitte erneut starten.');
  await finde('25 %');
  expect(schritt()).toBe('Analyse');
  expect(document.querySelector('main [role=alert]')?.textContent).toContain('Hier läuft eine andere Messung');
  expect(text()).not.toContain('eigene.wav');

  server.status = beendet();
  await vi.waitFor(() => expect(schritt()).toBe('Einrichten'), { timeout: 3000 });
  expect(text()).toContain('Nicht gestartet: Ein anderer Tab');
  expect(text()).toContain('eigene.wav');
  knopf('Ergebnisse').click();
  flushSync();
  expect(text()).not.toContain('eigene.wav');
  knopf('Neue Analyse').click();
  flushSync();
  // Neue Analyse verlangt eine neue Wahl, auch wenn die abgelehnte Datei noch gewählt war.
  expect(text()).not.toContain('eigene.wav');
  expect(knopf('Datei auswählen')).toBeDefined();
});

test('meldet eine Ablehnung, während der Start eines anderen Tabs belegt ist', async () => {
  server.last_job = lauf(1);
  server.next_start = 2;
  server.status = beendet();
  sessionStorage.setItem('dsp-analyser-starts', '{"1":"alt.wav"}');
  await oeffne();
  await finde('alt.wav');
  knopf('Einrichten').click();
  flushSync();
  const u = starte('eigene.wav');
  server.reserved_start = 3;
  server.next_start = 4;
  u.antwortet(409, { part: null, message: 'Ausführungsplatz ist belegt' });
  await vi.waitFor(() => expect(abrufe.filter((p) => p === '/api/jobs').length).toBeGreaterThan(2), { timeout: 3000 });
  expect(text()).toContain('Auftrag wird geprüft');
  expect(text()).not.toContain('eigene.wav');
  expect(text()).not.toContain('alt.wav');

  // Die Nummer des anderen Laufs ist höher als die eigene, die Ablehnung gilt trotzdem.
  server.reserved_start = null;
  server.last_job = lauf(3);
  server.status = beendet({ id: 'L3' });
  await vi.waitFor(() => expect(schritt()).toBe('Einrichten'), { timeout: 3000 });
  expect(text()).toContain('Nicht gestartet: Ausführungsplatz ist belegt. Bitte erneut starten.');
  expect(text()).toContain('eigene.wav');
});

test('zeigt nach dem Neuladen während der Prüfung die Analyse', async () => {
  await oeffne();
  starte('a.wav');
  server.reserved_start = 1;
  server.next_start = 2;
  await neuLaden();
  expect(schritt()).toBe('Analyse');
  expect(text()).toContain('Auftrag wird geprüft');
  expect(text()).toContain('a.wav');
});

test('verbindet je Versuch einmal, sagt jeden Fehlschlag an und behält den Fokus', async () => {
  server.last_job = lauf(1);
  await oeffne();
  await finde('25 %');
  server.stattdessen.set('/api/jobs/L1', null);
  await finde('Der gezeigte Stand ist veraltet');

  server.stattdessen.set('/api/jobs', null);
  const ansage = document.querySelector('main [role=alert]');
  const bisher = abrufe.length;
  const erneut = knopf('Erneut verbinden');
  erneut.click();
  erneut.click();
  flushSync();
  expect(ansage?.textContent).toBe('');
  await finde('Der gezeigte Stand ist veraltet');
  expect(abrufe).toHaveLength(bisher + 1);

  server.stattdessen.clear();
  knopf('Erneut verbinden').focus();
  knopf('Erneut verbinden').click();
  await vi.waitFor(() => expect(document.activeElement?.textContent).toBe('Analyse'));
  expect(text()).toContain('25 %');
});

test('lässt Antworten nach dem Schließen der Ansicht ohne Wirkung', async () => {
  server.last_job = lauf(1);
  let antworte: (antwort: Response) => void = () => undefined;
  const gewoehnlich = fetch;
  vi.stubGlobal('fetch', (pfad: string) => {
    if (pfad !== '/api/jobs/L1') return gewoehnlich(pfad);
    abrufe.push(pfad);
    return new Promise<Response>((fertig) => (antworte = fertig));
  });
  await oeffne();
  await vi.waitFor(() => expect(abrufe).toContain('/api/jobs/L1'));
  if (app !== undefined) await unmount(app);
  app = undefined;
  const bisher = abrufe.length;
  antworte(new Response(JSON.stringify(beendet())));
  await new Promise((fertig) => setTimeout(fertig, 100));
  expect(abrufe).toHaveLength(bisher);
});

test('zeigt nach einem schnellen Wechsel die Angaben der neuen Datei', async () => {
  server.grenze = 1e9;
  await oeffne();
  const alte = datei('alt.wav', wav({ code: 3 }));
  let gibFrei: () => void = () => undefined;
  const sperre = new Promise<void>((fertig) => (gibFrei = fertig));
  const schneide = alte.slice.bind(alte);
  alte.slice = (von, bis) => {
    const teil = schneide(von, bis);
    const lies = teil.arrayBuffer.bind(teil);
    teil.arrayBuffer = () => sperre.then(lies);
    return teil;
  };
  waehle(alte);
  waehle(datei('neu.wav', wav({})));
  await finde('WAV, PCM 16 Bit');
  gibFrei();
  await new Promise((fertig) => setTimeout(fertig, 200));
  expect(text()).toContain('WAV, PCM 16 Bit');
});

test.each([
  ['complete', [messung(0)], 'dem Ergebnis fehlt der Abschluss', '0,353553'],
  ['failed', [], 'die Messung endete vorzeitig', 'Es liegen keine bestätigten Messwerte vor'],
])('zeigt ein Ergebnis ohne Abschluss als unvollständig: %s', async (abschluss, inhalt, grund, werte) => {
  server.last_job = lauf(1);
  server.status = beendet({ completion_status: abschluss });
  server.ergebnis = inhalt;
  await oeffne();
  await vi.waitFor(() => expect(waehlbar()).toContain('Einrichten'));
  if (abschluss === 'failed') knopf('Ergebnisse').click();
  flushSync();
  expect(text()).toContain(grund);
  expect(text()).toContain(werte);
  expect(text()).not.toContain('Messung abgeschlossen.');
});

test('nennt den Hinweis zum Platz nur während der Messung', async () => {
  server.last_job = lauf(1);
  server.status = laufend({ result_fit_frames: 48000 });
  await oeffne();
  await finde('Voraussichtlich endet die Messung dort mit einem unvollständigen Ergebnis');
  server.status = beendet({ completion_status: 'incomplete', result_fit_frames: 48000 });
  await finde('Teilstand ansehen');
  expect(text()).not.toContain('passen nur bis');
});

test('behält die Ablehnung, bis der Auftragsstand wieder lesbar ist, auch beim Neuladen', async () => {
  await oeffne();
  const u = starte('eigene.wav');
  server.last_job = lauf(1);
  server.next_start = 2;
  server.stattdessen.set('/api/jobs', null);
  u.antwortet(200, stand());
  await finde('Keine Antwort vom Programm');
  const gemerkt = sessionStorage.getItem('dsp-analyser-starts');

  server.stattdessen.clear();
  knopf('Erneut verbinden').click();
  await finde('Nicht gestartet: Ein anderer Tab');
  await finde('25 %');
  expect(text()).not.toContain('eigene.wav');

  sessionStorage.setItem('dsp-analyser-starts', gemerkt ?? '');
  await neuLaden();
  await finde('25 %');
  expect(text()).not.toContain('eigene.wav');
});

test('meldet eine unterbrochene Übertragung, wenn inzwischen ein anderer Tab gemessen hat', async () => {
  await oeffne();
  const u = starte('eigene.wav');
  server.last_job = lauf(2);
  server.next_start = 3;
  server.status = beendet({ id: 'L2' });
  u.onerror?.();
  await vi.waitFor(() => expect(schritt()).toBe('Einrichten'), { timeout: 3000 });
  expect(text()).toContain('Die Übertragung wurde unterbrochen, zu dieser Datei gibt es kein Ergebnis');
  expect(text()).toContain('eigene.wav');
});

test('nennt beim Laden des vorigen Ergebnisses keine laufende Messung', async () => {
  server.last_job = lauf(1);
  server.status = beendet();
  sessionStorage.setItem('dsp-analyser-starts', '{"1":"alt.wav","2":"neu.wav"}');
  server.stattdessen.set('/api/jobs/L1/result', null);
  await oeffne();
  await finde('Der gezeigte Stand ist veraltet');
  expect(text()).toContain('Die Übertragung wurde unterbrochen');
  expect(text()).not.toContain('Hier läuft eine andere Messung');
});

test('öffnet ohne Startcode nach einer Ablehnung im Betrieb eine neue Sitzung', async () => {
  await oeffne();
  waehle(datei());
  server.stattdessen.set('/session', () => new Response('{"start_code_required":false,"token":"T2"}'));
  starte().antwortet(401, { message: 'x' });
  await vi.waitFor(() => expect(Object.values({ ...sessionStorage })).toContain('T2'));
  await finde('Sitzung aktiv');
  expect(schritt()).toBe('Einrichten');
  expect(text()).not.toContain('neu starten');
});
