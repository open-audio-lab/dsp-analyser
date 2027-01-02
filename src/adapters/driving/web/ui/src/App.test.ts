import { flushSync, mount, unmount } from 'svelte';
import { afterEach, beforeEach, expect, test, vi } from 'vitest';

import App from './App.svelte';

const schluessel = 'dsp-analyser-token';
const leererStand = { reserved_start: null, last_job: null, next_start: 1 };
const pegel = {
  id: 'level',
  name: 'Pegel <b>',
  version: '1.0.0',
  ports: [],
  parameters: [
    { id: 'w', name: 'Fensterlänge', unit: 'frames', default: 1024, minimum: 1, maximum: 192000, integer: true },
    { id: 'a', name: 'Anteil', unit: '1', default: 0.25, minimum: -0.5, maximum: 1, integer: false },
  ],
  constraints: ['Anteil höchstens 1', 'Anteil unter Fensterlänge'],
  channels: { minimum: 1, maximum: 8 },
  sample_rate_hz: { minimum: 48000, maximum: 48000 },
  dependencies: ['spectrum', 'onset'],
};
const grenzen = { input_file_bytes: 4 * 1024 ** 3, result_store_bytes: 64 * 1024 ** 2 };
const fetchProbe = vi.fn<typeof fetch>();
const verlangt = (): Promise<Response> => Promise.resolve(json({ start_code_required: true }));
// Auskunft des Programms, ob es einen Startcode verlangt.
let auskunft = verlangt;
let app: Record<string, unknown> | undefined;

const json = (inhalt: unknown): Response => new Response(JSON.stringify(inhalt));
const abgelehnt = (): Response => new Response('', { status: 401 });
const text = (): string => document.body.textContent ?? '';
const feld = (): HTMLInputElement | null => document.querySelector('input[type=text]');

async function zeige(): Promise<void> {
  const gemerkt = merktToken();
  app = mount(App, { target: document.body });
  flushSync();
  // Ohne Token fragt die Seite zuerst nach dem Startcode.
  if (!gemerkt && auskunft === verlangt) await vi.waitFor(() => expect(feld()).not.toBeNull());
}

function merktToken(): boolean {
  try {
    return sessionStorage.getItem(schluessel) !== null;
  } catch {
    return false;
  }
}

function sende(code: string): void {
  const eingabe = feld();
  if (eingabe === null) throw new Error('Feld fehlt');
  eingabe.value = code;
  eingabe.dispatchEvent(new Event('input', { bubbles: true }));
  document.querySelector<HTMLButtonElement>('button[type=submit]')?.click();
}

const finde = (teil: string): Promise<void> => vi.waitFor(() => expect(text()).toContain(teil));

beforeEach(() => {
  sessionStorage.clear();
  fetchProbe.mockReset();
  // Antworten, die ein Test selbst festlegt, gehen vor, in der Reihenfolge Sitzung, Auftragsstand,
  // Module. Ohne eigene Antwort für die Module gilt diese.
  fetchProbe.mockImplementation((pfad) =>
    pfad === '/api/modules'
      ? Promise.resolve(json({ modules: [pegel], limits: grenzen }))
      : Promise.reject(new Error(`Antwort fehlt: ${String(pfad)}`)),
  );
  auskunft = verlangt;
  vi.stubGlobal('fetch', (pfad: string, anfrage?: RequestInit) =>
    pfad === '/session' && anfrage?.method === undefined ? auskunft() : fetchProbe(pfad, anfrage),
  );
});

afterEach(async () => {
  if (app !== undefined) await unmount(app);
  app = undefined;
  vi.restoreAllMocks();
});

test('zeigt ohne Zugang das beschriftete Feld mit Fokus', async () => {
  await zeige();

  expect(feld()?.labels?.[0]?.textContent).toBe('Startcode');
  expect(document.activeElement).toBe(feld());
  expect(text()).toContain('Der Startcode steht im Terminal');
  expect(text()).toContain('Keine Sitzung');
  expect(fetchProbe).not.toHaveBeenCalled();

  // Enter im Feld sendet, weil Feld und Knopf zum selben Formular gehören.
  const knopf = document.querySelector<HTMLButtonElement>('button[type=submit]');
  expect(knopf?.form).toBeInstanceOf(HTMLFormElement);
  expect(feld()?.form).toBe(knopf?.form);
  expect(document.querySelector('header [role=status]')?.textContent).toContain('Lokaler Betrieb');
  expect(document.getElementById('startcode-meldung')?.getAttribute('role')).toBe('alert');
});

test('tauscht den Code gegen das Token und lädt Auftragsstand und Module', async () => {
  fetchProbe.mockResolvedValueOnce(json({ token: 'T1' })).mockResolvedValueOnce(json(leererStand));
  await zeige();
  sende(' abc ');
  await finde('Messung mit diesen Vorgaben');

  const [[adresse, tausch], [stand, abruf], [module, modulabruf]] = fetchProbe.mock.calls as [
    [string, RequestInit],
    [string, RequestInit],
    [string, RequestInit],
  ];
  expect([adresse, tausch.method, tausch.body]).toEqual(['/session', 'POST', '{"code":"abc"}']);
  expect(tausch.signal).toBeInstanceOf(AbortSignal);
  expect([stand, abruf.headers]).toEqual(['/api/jobs', { Authorization: 'Bearer T1' }]);
  expect([module, modulabruf.headers]).toEqual(['/api/modules', { Authorization: 'Bearer T1' }]);
  expect(sessionStorage.getItem(schluessel)).toBe('T1');
  expect(feld()).toBeNull();
  expect(text()).toContain('Sitzung aktiv');
  await vi.waitFor(() => expect(document.activeElement?.textContent).toBe('Einrichten'));
});

test.each([
  ['nur eine Kennung', 'a', 'unerwartet geantwortet'],
  ['ein Lauf ohne Adresse', { id: 'a', start: 1 }, 'unerwartet geantwortet'],
  ['ein Lauf ohne Startnummer', { id: 'a', status_url: '/api/jobs/a' }, 'unerwartet geantwortet'],
  ['ein Lauf ohne Kennung', { start: 1, status_url: '/api/jobs/a' }, 'unerwartet geantwortet'],
])('prüft die Form des letzten Laufs: %s', async (_, letzter, soll) => {
  sessionStorage.setItem(schluessel, 'T1');
  fetchProbe.mockResolvedValueOnce(json({ reserved_start: null, last_job: letzter, next_start: 2 }));
  await zeige();
  await finde(soll);
});

test('zeigt Vorgaben und Grenzen der Module als Text', async () => {
  sessionStorage.setItem(schluessel, 'T1');
  fetchProbe.mockResolvedValueOnce(json(leererStand));
  await zeige();
  await finde('Pegel <b>');

  const zeilen = [...document.querySelectorAll('tbody tr')].map((z) => [...z.children].map((f) => f.textContent));
  expect(zeilen).toEqual([
    ['Fensterlänge', '1.024 Frames', '1 bis 192.000 Frames'],
    ['Anteil', '0,25', '-0,5 bis 1'],
  ]);
  const angaben = [...document.querySelectorAll('[aria-labelledby=modul-level] dl div')].map((z) =>
    [...z.children].map((f) => f.textContent),
  );
  expect(angaben).toEqual([
    ['Bedingung', 'Anteil höchstens 1, Anteil unter Fensterlänge'],
    ['Kanäle', '1 bis 8'],
    ['Abtastrate', '48.000 Hz'],
    ['Benötigt', 'spectrum, onset'],
  ]);
  expect(text()).toContain('Version 1.0.0');
  expect(document.querySelector('nav [aria-current=step]')?.textContent).toBe('Einrichten');
  expect(text()).toContain('Größte Datei4 GiB');
  expect(text()).toContain('Platz für Ergebnisse64 MiB');
});

test('nennt ein leeres Angebot', async () => {
  sessionStorage.setItem(schluessel, 'T1');
  fetchProbe.mockResolvedValueOnce(json(leererStand)).mockResolvedValueOnce(json({ modules: [], limits: grenzen }));
  await zeige();
  await finde('Keine Module verfügbar');
});

test('sperrt, wenn nur der Modulabruf die Sitzung ablehnt', async () => {
  sessionStorage.setItem(schluessel, 'T1');
  fetchProbe.mockResolvedValueOnce(json(leererStand)).mockResolvedValueOnce(abgelehnt());
  await zeige();
  await finde('neu starten');
  expect(sessionStorage.length).toBe(0);
});

test.each([
  ['ohne Liste', {}],
  ['Eintrag null', { limits: grenzen, modules: [null] }],
  ['ohne Version', { limits: grenzen, modules: [{ ...pegel, version: undefined }] }],
  ['Parameter ohne Einheit', { limits: grenzen, modules: [{ ...pegel, parameters: [{ ...pegel.parameters[0], unit: '' }] }] }],
  ['Vorgabe als Text', { limits: grenzen, modules: [{ ...pegel, parameters: [{ ...pegel.parameters[0], default: '1024' }] }] }],
  ['Grenze fehlt', { limits: grenzen, modules: [{ ...pegel, channels: { minimum: 1 } }] }],
  ['ohne Abhängigkeiten', { limits: grenzen, modules: [{ ...pegel, dependencies: undefined }] }],
  ['Bedingung ist Zahl', { limits: grenzen, modules: [{ ...pegel, constraints: [1] }] }],
  ['ohne Grenzen', { modules: [pegel] }],
  ['Grenze als Text', { modules: [pegel], limits: { ...grenzen, input_file_bytes: '1' } }],
])('meldet ein unlesbares Angebot und behält das Token: %s', async (_, angebot) => {
  sessionStorage.setItem(schluessel, 'T1');
  fetchProbe.mockResolvedValueOnce(json(leererStand)).mockResolvedValueOnce(json(angebot));
  await zeige();
  await finde('Status 200');
  expect(text()).toContain('Verbindung gestört');
  expect(sessionStorage.getItem(schluessel)).toBe('T1');
});

test('meldet einen falschen Code am Feld und lässt die Korrektur zu', async () => {
  fetchProbe.mockResolvedValueOnce(abgelehnt());
  await zeige();
  sende('falsch');
  document.querySelector<HTMLButtonElement>('button')?.focus();
  await finde('Startcode ungültig oder verbraucht');

  expect(document.activeElement).toBe(feld());
  expect(feld()?.getAttribute('aria-invalid')).toBe('true');
  const beschreibung = document.getElementById(feld()?.getAttribute('aria-describedby') ?? '');
  expect(beschreibung?.textContent).toContain('neu starten');
  expect(sessionStorage.length).toBe(0);

  fetchProbe.mockResolvedValueOnce(json({ token: 'T1' })).mockResolvedValueOnce(json(leererStand));
  sende('abc');
  await finde('Sitzung aktiv');
});

test('sendet weder leere Eingaben noch denselben Code doppelt', async () => {
  let antworte: (antwort: Response) => void = () => undefined;
  await zeige();
  sende('  ');
  await finde('Bitte den Startcode eingeben');
  expect(document.activeElement).toBe(feld());

  const aenderung = vi.fn();
  const beobachter = new MutationObserver(aenderung);
  const meldung = document.getElementById('startcode-meldung');
  if (meldung === null) throw new Error('Meldung fehlt');
  beobachter.observe(meldung, { characterData: true, childList: true, subtree: true });
  sende('  ');
  await vi.waitFor(() => expect(aenderung).toHaveBeenCalled());
  await finde('Bitte den Startcode eingeben');
  beobachter.disconnect();
  expect(fetchProbe).not.toHaveBeenCalled();

  fetchProbe.mockReturnValueOnce(new Promise((fertig) => (antworte = fertig)));
  sende('abc');
  sende('abc');
  expect(fetchProbe).toHaveBeenCalledTimes(1);
  await vi.waitFor(() => expect(document.querySelector('button')?.getAttribute('aria-disabled')).toBe('true'));

  fetchProbe.mockResolvedValueOnce(json(leererStand));
  antworte(json({ token: 'T1' }));
  await finde('Sitzung aktiv');
});

test('bleibt nach dem Neuladen im selben Tab entsperrt', async () => {
  sessionStorage.setItem(schluessel, 'T1');
  fetchProbe.mockResolvedValueOnce(json(leererStand));
  await zeige();
  expect(feld()).toBeNull();
  await finde('Sitzung aktiv');
});

test('nennt bei ungültigem Token den Neustart', async () => {
  sessionStorage.setItem(schluessel, 'alt');
  fetchProbe.mockResolvedValueOnce(abgelehnt());
  await zeige();
  await finde('neu starten');

  expect(sessionStorage.length).toBe(0);
  expect(document.activeElement).toBe(feld());
  expect(feld()?.getAttribute('aria-describedby')).toContain('neustart');
  expect(document.getElementById('neustart')?.textContent).toContain('neu ausgegebene Adresse');
});

test('behält das Token bei gestörter Verbindung und verbindet erneut', async () => {
  sessionStorage.setItem(schluessel, 'T1');
  fetchProbe.mockRejectedValueOnce(new TypeError('getrennt'));
  await zeige();
  await finde('Keine Antwort vom Programm');
  expect(sessionStorage.getItem(schluessel)).toBe('T1');

  let antworte: (antwort: Response) => void = () => undefined;
  fetchProbe.mockReturnValueOnce(new Promise((fertig) => (antworte = fertig)));
  const knopf = document.querySelector<HTMLButtonElement>('button');
  knopf?.click();
  knopf?.click();
  await finde('Sitzung wird geprüft …');
  // Je Versuch ein Abruf für Auftragsstand und Module.
  expect(fetchProbe).toHaveBeenCalledTimes(4);
  expect(document.querySelector('button')).toBeNull();

  antworte(json(leererStand));
  await finde('Sitzung aktiv');
});

test.each([
  ['beim Neuladen', 'T1', 'Verbindung gestört'],
  ['beim Austausch', null, 'ist er verbraucht'],
])('meldet eine ausbleibende Antwort nach zehn Sekunden: %s', async (_, token, soll) => {
  const frist = new AbortController();
  const timeout = vi.spyOn(AbortSignal, 'timeout').mockReturnValue(frist.signal);
  fetchProbe.mockImplementationOnce(
    (_pfad, anfrage) =>
      new Promise((_fertig, scheitere) => {
        anfrage?.signal?.addEventListener('abort', () => scheitere(new DOMException('Frist', 'TimeoutError')));
      }),
  );
  if (token !== null) sessionStorage.setItem(schluessel, token);
  await zeige();
  if (token === null) sende('abc');
  await vi.waitFor(() => expect(fetchProbe).toHaveBeenCalledTimes(token === null ? 1 : 2));
  expect(timeout).toHaveBeenCalledWith(10_000);
  expect(text()).not.toContain('Keine Antwort vom Programm');

  frist.abort();
  await finde('Keine Antwort vom Programm');
  expect(text()).toContain(soll);
  expect(sessionStorage.getItem(schluessel)).toBe(token);
});

test.each([
  ['Serverfehler', (): Response => new Response('', { status: 500 }), 'Status 500'],
  ['kein JSON', (): Response => new Response('x'), 'Status 200'],
  ['ohne Token', (): Response => json({}), 'Status 200'],
  ['leeres Token', (): Response => json({ token: '' }), 'Status 200'],
  ['JSON null', (): Response => json(null), 'Status 200'],
])('meldet eine unerwartete Antwort: %s', async (_, antwort, soll) => {
  fetchProbe.mockResolvedValueOnce(antwort());
  await zeige();
  sende('abc');
  await finde(soll);

  expect(feld()?.value).toBe('abc');
  expect(feld()?.getAttribute('aria-invalid')).toBe('false');
  expect(sessionStorage.length).toBe(0);
});

test('öffnet auch bei gesperrtem Tabspeicher', async () => {
  const gesperrt = (): never => {
    throw new DOMException('gesperrt', 'SecurityError');
  };
  vi.spyOn(Storage.prototype, 'getItem').mockImplementation(gesperrt);
  vi.spyOn(Storage.prototype, 'setItem').mockImplementation(gesperrt);
  fetchProbe.mockResolvedValueOnce(json({ token: 'T1' })).mockResolvedValueOnce(json(leererStand));
  await zeige();
  sende('abc');
  await finde('Sitzung aktiv');
});

test('öffnet die Sitzung ohne Eingabe, wenn das Programm keinen Startcode verlangt', async () => {
  auskunft = () => Promise.resolve(json({ start_code_required: false }));
  fetchProbe.mockResolvedValueOnce(json({ token: 'T9' })).mockResolvedValueOnce(json(leererStand));
  await zeige();
  await finde('Messung mit diesen Vorgaben');
  expect(fetchProbe.mock.calls[0]).toMatchObject(['/session', { method: 'POST', body: '{"code":""}' }]);
  expect(sessionStorage.getItem(schluessel)).toBe('T9');
  expect(feld()).toBeNull();
  await vi.waitFor(() => expect(document.activeElement?.textContent).toBe('Einrichten'));
});

test.each([
  ['keine Antwort', () => Promise.reject(new TypeError('getrennt')), 'Keine Antwort vom Programm'],
  ['ohne Angabe', () => Promise.resolve(json({})), 'unerwartet geantwortet (Status 200)'],
  ['als Text', () => Promise.resolve(json({ start_code_required: 'false' })), 'unerwartet geantwortet (Status 200)'],
])('öffnet nach einer unlesbaren Auskunft nichts und verbindet erneut: %s', async (_, antwort, soll) => {
  auskunft = antwort;
  await zeige();
  await finde(soll);
  expect(feld()).toBeNull();
  expect(fetchProbe).not.toHaveBeenCalled();

  auskunft = verlangt;
  document.querySelector<HTMLButtonElement>('main button')?.click();
  await vi.waitFor(() => expect(document.activeElement).toBe(feld()));
});

test('verbindet erneut, wenn das Öffnen ohne Startcode scheitert', async () => {
  auskunft = () => Promise.resolve(json({ start_code_required: false }));
  fetchProbe.mockRejectedValueOnce(new TypeError('getrennt'));
  await zeige();
  await finde('Keine Antwort vom Programm');

  fetchProbe.mockResolvedValueOnce(json({ token: 'T9' })).mockResolvedValueOnce(json(leererStand));
  document.querySelector<HTMLButtonElement>('main button')?.click();
  await finde('Messung mit diesen Vorgaben');
});

test('verbindet nach dem Codeaustausch erneut, ohne den Code noch einmal zu verlangen', async () => {
  fetchProbe.mockResolvedValueOnce(json({ token: 'T1' })).mockRejectedValueOnce(new TypeError('getrennt'));
  await zeige();
  sende('abc');
  await finde('Keine Antwort vom Programm');

  fetchProbe.mockResolvedValueOnce(json(leererStand));
  document.querySelector<HTMLButtonElement>('main button')?.click();
  await finde('Messung mit diesen Vorgaben');
  expect(fetchProbe.mock.lastCall?.[1]?.headers).toEqual({ Authorization: 'Bearer T1' });
});

test('ersetzt ein veraltetes Token, wenn das Programm keinen Startcode verlangt', async () => {
  sessionStorage.setItem(schluessel, 'alt');
  auskunft = () => Promise.resolve(json({ start_code_required: false }));
  fetchProbe.mockImplementation((pfad, anfrage) => {
    if (pfad === '/session') return Promise.resolve(json({ token: 'T9' }));
    const ausweis = (anfrage?.headers as Record<string, string>)['Authorization'];
    if (ausweis !== 'Bearer T9') return Promise.resolve(abgelehnt());
    return Promise.resolve(json(pfad === '/api/jobs' ? leererStand : { modules: [pegel], limits: grenzen }));
  });
  await zeige();
  await finde('Messung mit diesen Vorgaben');
  expect(sessionStorage.getItem(schluessel)).toBe('T9');
  expect(feld()).toBeNull();
});

test.each([
  ['beim Öffnen', () => [abgelehnt()]],
  ['mit jedem neuen Token', () => [json({ token: 'T8' }), abgelehnt(), abgelehnt(), json({ token: 'T9' }), abgelehnt()]],
])('nennt ohne Startcode nach einer Ablehnung den Neustart: %s', async (_, antworten) => {
  auskunft = () => Promise.resolve(json({ start_code_required: false }));
  for (const antwort of antworten()) fetchProbe.mockResolvedValueOnce(antwort);
  await zeige();
  await finde('neu starten');
  expect(feld()?.getAttribute('aria-describedby')).toContain('neustart');
  expect(sessionStorage.length).toBe(0);
});

test('nennt den Neustart, wenn nach der Ablehnung keine Auskunft kommt', async () => {
  sessionStorage.setItem(schluessel, 'alt');
  auskunft = () => Promise.reject(new TypeError('getrennt'));
  fetchProbe.mockResolvedValueOnce(abgelehnt());
  await zeige();
  await finde('neu starten');
  expect(feld()).not.toBeNull();
});
