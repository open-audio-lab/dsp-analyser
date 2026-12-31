import { flushSync, mount, unmount } from 'svelte';
import { afterEach, beforeEach, expect, test, vi } from 'vitest';

import App from './App.svelte';

const schluessel = 'dsp-analyser-token';
const leererStand = { reserved_start: null, last_job: null, next_start: 1 };
const fetchProbe = vi.fn<typeof fetch>();
let app: Record<string, unknown> | undefined;

const json = (inhalt: unknown): Response => new Response(JSON.stringify(inhalt));
const abgelehnt = (): Response => new Response('', { status: 401 });
const text = (): string => document.body.textContent ?? '';
const feld = (): HTMLInputElement | null => document.querySelector('input');

function zeige(): void {
  app = mount(App, { target: document.body });
  flushSync();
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
  vi.stubGlobal('fetch', fetchProbe);
});

afterEach(async () => {
  if (app !== undefined) await unmount(app);
  app = undefined;
  vi.restoreAllMocks();
});

test('zeigt ohne Zugang das beschriftete Feld mit Fokus', () => {
  zeige();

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

test('tauscht den Code gegen das Token und lädt den Auftragsstand', async () => {
  fetchProbe.mockResolvedValueOnce(json({ token: 'T1' })).mockResolvedValueOnce(json(leererStand));
  zeige();
  sende(' abc ');
  await finde('Diese Fassung enthält noch keine Analyse');

  const [[adresse, tausch], [stand, abruf]] = fetchProbe.mock.calls as [[string, RequestInit], [string, RequestInit]];
  expect([adresse, tausch.method, tausch.body]).toEqual(['/session', 'POST', '{"code":"abc"}']);
  expect(tausch.signal).toBeInstanceOf(AbortSignal);
  expect([stand, abruf.headers]).toEqual(['/api/jobs', { Authorization: 'Bearer T1' }]);
  expect(sessionStorage.getItem(schluessel)).toBe('T1');
  expect(feld()).toBeNull();
  expect(text()).toContain('Sitzung aktiv');
  await vi.waitFor(() => expect(document.activeElement?.textContent).toBe('Sitzung geöffnet'));
});

test('meldet einen falschen Code am Feld und lässt die Korrektur zu', async () => {
  fetchProbe.mockResolvedValueOnce(abgelehnt());
  zeige();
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
  zeige();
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
  zeige();
  expect(feld()).toBeNull();
  await finde('Sitzung aktiv');
});

test('nennt bei ungültigem Token den Neustart', async () => {
  sessionStorage.setItem(schluessel, 'alt');
  fetchProbe.mockResolvedValueOnce(abgelehnt());
  zeige();
  await finde('neu starten');

  expect(sessionStorage.length).toBe(0);
  expect(document.activeElement).toBe(feld());
  expect(feld()?.getAttribute('aria-describedby')).toContain('neustart');
  expect(document.getElementById('neustart')?.textContent).toContain('neu ausgegebene Adresse');
});

test('behält das Token bei gestörter Verbindung und verbindet erneut', async () => {
  sessionStorage.setItem(schluessel, 'T1');
  fetchProbe.mockRejectedValueOnce(new TypeError('getrennt'));
  zeige();
  await finde('Keine Antwort vom Programm');
  expect(sessionStorage.getItem(schluessel)).toBe('T1');

  let antworte: (antwort: Response) => void = () => undefined;
  fetchProbe.mockReturnValueOnce(new Promise((fertig) => (antworte = fertig)));
  const knopf = document.querySelector<HTMLButtonElement>('button');
  knopf?.click();
  knopf?.click();
  await finde('Sitzung wird geprüft …');
  expect(fetchProbe).toHaveBeenCalledTimes(2);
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
  zeige();
  if (token === null) sende('abc');
  await vi.waitFor(() => expect(fetchProbe).toHaveBeenCalledTimes(1));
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
  zeige();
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
  zeige();
  sende('abc');
  await finde('Sitzung aktiv');
});
