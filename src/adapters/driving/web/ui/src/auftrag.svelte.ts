// Der eine Auftrag der Sitzung: Start, Verlauf und Ergebnis nach SPEC-067 und SPEC-068.
import {
  ladeAuftragsstand,
  ladeErgebnis,
  ladeStatus,
  sendeAuftrag,
  stoerungstext,
  type Ablehnung,
  type Auftragsstand,
  type Laufangabe,
} from './api';
import { groesse } from './anzeige';
import type { Ergebnis, Laufstatus } from './lauf';
import type { Angebot } from './module';
import { leseStarts, merkeStarts, type Starts } from './zugang';

export type Ansicht = 'einrichten' | 'analyse' | 'ergebnisse';

// frei: kein Start offen und kein Lauf aktiv. pruefung: Datei gesendet, Annahme noch offen.
export type Schritt = 'frei' | 'uebertragung' | 'pruefung' | 'lauf';

const abstandMs = 500;
// So oft liest die Ansicht den Auftragsstand neu, wenn er einen Lauf nennt, den es nicht mehr gibt.
const wiederholungen = 5;

const unterbrochen =
  'Die Übertragung wurde unterbrochen, zu dieser Datei gibt es kein Ergebnis. Bitte die Datei auswählen und erneut starten.';

export class Auftrag {
  ansicht = $state<Ansicht>('einrichten');
  schritt = $state<Schritt>('frei');
  datei = $state.raw<File | null>(null);
  gesendet = $state(0);
  // Ablehnung des letzten Starts mit dem nächsten Schritt.
  meldung = $state('');
  // Solange sie gesetzt ist, ist der gezeigte Stand veraltet.
  stoerung = $state('');
  verbindet = $state(false);
  lauf = $state.raw<Laufangabe | null>(null);
  status = $state.raw<Laufstatus | null>(null);
  ergebnis = $state.raw<Ergebnis | null>(null);

  readonly angebot: Angebot;
  readonly #token: string;
  readonly #verweigert: () => void;
  #starts = $state.raw<Starts>(leseStarts());
  #naechste = 0;
  // Nummer des offenen Starts, auch wenn ein anderer Tab ihn gesendet hat.
  #offen = $state(0);
  #fehlend = 0;
  #beendet = false;
  #uhr: ReturnType<typeof setTimeout> | undefined;

  // startname gehört zum offenen Start, laufname zum letzten angenommenen Lauf. Kennt der Tab den Namen nicht,
  // ist er leer.
  readonly startname = $derived(this.#starts.get(this.#offen) ?? '');
  readonly laufname = $derived(this.#starts.get(this.lauf?.start ?? 0) ?? '');

  // Ein Ergebnis ohne Abschluss am Ende ist unvollständig, auch wenn der Lauf als abgeschlossen gilt.
  readonly vollstaendig = $derived(
    this.status?.completion_status === 'complete' && this.ergebnis?.abgeschlossen === true,
  );

  constructor(token: string, angebot: Angebot, stand: Auftragsstand, verweigert: () => void) {
    this.#token = token;
    this.angebot = angebot;
    this.#verweigert = verweigert;
    this.#uebernimm(stand, unterbrochen);
  }

  // beende hält die Abfragen an. Antworten, die noch eintreffen, bleiben ohne Wirkung.
  beende(): void {
    this.#beendet = true;
    clearTimeout(this.#uhr);
  }

  erreichbar(ansicht: Ansicht): boolean {
    if (ansicht === 'einrichten') return this.schritt === 'frei';
    return ansicht === 'analyse' ? this.schritt !== 'frei' || this.lauf !== null : this.ergebnis !== null;
  }

  zeige(ansicht: Ansicht): void {
    if (this.erreichbar(ansicht)) this.ansicht = ansicht;
  }

  neueAnalyse(): void {
    this.datei = null;
    this.meldung = '';
    this.zeige('einrichten');
  }

  // startsperre nennt den Grund, aus dem kein Start möglich ist.
  startsperre(): string {
    if (this.angebot.module.length === 0) return 'Kein Modul verfügbar.';
    if (this.datei === null) return 'Bitte zuerst eine Datei auswählen.';
    const grenze = this.angebot.grenzen.input_file_bytes;
    if (this.datei.size > grenze) {
      return `Die Datei ist größer als ${groesse(grenze)}. Bitte eine kleinere Datei auswählen.`;
    }
    return '';
  }

  async starte(): Promise<void> {
    const datei = this.datei;
    if (this.schritt !== 'frei' || datei === null || this.startsperre() !== '') return;

    const nummer = this.#naechste;
    this.schritt = 'uebertragung';
    this.gesendet = 0;
    this.meldung = '';
    this.#offen = nummer;
    // Die Nummer ist vor dem Versand gemerkt. Nach dem Neuladen zeigt sie, ob der Start angenommen ist.
    this.#merke(new Map(this.#starts).set(nummer, datei.name));
    this.ansicht = 'analyse';

    const antwort = await sendeAuftrag(this.#token, nummer, datei, this.angebot.module, (bytes) => {
      // Die Zählung des Browsers umfasst auch das übrige Formular.
      this.gesendet = Math.min(bytes, datei.size);
      if (bytes >= datei.size) this.schritt = 'pruefung';
    });
    if (this.#beendet) return;
    if (antwort.art === 'ok') this.#uebernimm(antwort.inhalt, unterbrochen);
    else if (antwort.art === 'verweigert') this.#verweigert();
    else if (antwort.art === 'abgelehnt') {
      // Die Nummer gehört damit nicht zu dieser Datei, auch nach einem Neuladen.
      this.#merke(new Map([...this.#starts].filter(([start]) => start !== nummer)));
      await this.verbinde(ablehnungstext(antwort), true);
    } else await this.verbinde(unterbrochen, false);
  }

  // verbinde liest den Auftragsstand neu. Ist der offene Start danach nicht angenommen, gilt grund als Ursache.
  // Nach einer Ablehnung steht das schon fest, ein Lauf im Auftragsstand stammt dann aus einem anderen Start.
  async verbinde(grund = this.#grund, abgelehnt = this.#abgelehnt): Promise<void> {
    if (this.verbindet) return;
    this.verbindet = true;
    this.#grund = grund;
    this.#abgelehnt = abgelehnt;
    clearTimeout(this.#uhr);
    const antwort = await ladeAuftragsstand(this.#token);
    this.verbindet = false;
    if (this.#beendet) return;
    if (antwort.art === 'ok') this.#uebernimm(antwort.inhalt, grund, abgelehnt);
    else if (antwort.art === 'verweigert') this.#verweigert();
    else this.stoerung = stoerungstext(antwort);
  }

  #grund = unterbrochen;
  #abgelehnt = false;

  #hoechste(): number {
    return Math.max(0, ...this.#starts.keys());
  }

  #merke(starts: Starts): void {
    this.#starts = starts;
    merkeStarts(starts);
  }

  #uebernimm(stand: Auftragsstand, grund: string, abgelehnt = false): void {
    this.stoerung = '';
    this.#naechste = stand.next_start;
    if (stand.reserved_start !== null) {
      if (this.schritt === 'frei') this.ansicht = 'analyse';
      this.schritt = 'pruefung';
      this.#offen = stand.reserved_start;
      this.#plane(() => this.verbinde(grund, abgelehnt));
      return;
    }

    const letzter = stand.last_job;
    // Ein Lauf mit anderer Nummer als der eigene offene Start stammt aus einem anderen Tab.
    const fremd = this.#starts.has(this.#offen) && this.#offen !== letzter?.start;
    const gescheitert = abgelehnt || fremd || this.#hoechste() > (letzter?.start ?? 0);
    this.#grund = unterbrochen;
    this.#abgelehnt = false;
    this.#offen = 0;
    if (gescheitert) this.meldung = grund;
    this.#merke(new Map([...this.#starts].filter(([nummer]) => nummer === letzter?.start)));

    if (letzter === null) {
      this.schritt = 'frei';
      this.ansicht = 'einrichten';
      return;
    }
    if (letzter.id !== this.lauf?.id) {
      this.lauf = letzter;
      this.status = null;
      this.ergebnis = null;
      if (!gescheitert) this.datei = null;
    }
    if (this.ergebnis !== null) {
      this.#schliesse();
      return;
    }
    this.schritt = 'lauf';
    this.ansicht = 'analyse';
    void this.#verfolge(this.lauf);
  }

  async #verfolge(lauf: Laufangabe): Promise<void> {
    const antwort = await ladeStatus(this.#token, lauf);
    if (this.#beendet || this.lauf !== lauf) return;
    if (antwort.art !== 'ok') {
      this.#scheitere(antwort);
      return;
    }
    const status = antwort.inhalt;
    if (this.status === null || status.sequence > this.status.sequence) this.status = status;
    if (this.status.phase !== 'finished') {
      this.#fehlend = 0;
      this.#plane(() => this.#verfolge(lauf));
      return;
    }

    const ergebnis = await ladeErgebnis(this.#token, lauf);
    if (this.#beendet || this.lauf !== lauf) return;
    if (ergebnis.art !== 'ok') {
      this.#scheitere(ergebnis);
      return;
    }
    this.#fehlend = 0;
    this.ergebnis = ergebnis.inhalt;
    this.#schliesse();
  }

  // schliesse gibt den nächsten Start frei und wählt die Ansicht zum Endstand.
  #schliesse(): void {
    this.schritt = 'frei';
    if (this.meldung !== '') this.ansicht = 'einrichten';
    else this.ansicht = this.status?.completion_status === 'complete' ? 'ergebnisse' : 'analyse';
  }

  #scheitere(antwort: Exclude<Awaited<ReturnType<typeof ladeStatus>>, { art: 'ok' }>): void {
    if (antwort.art === 'verweigert') {
      this.#verweigert();
    } else if (antwort.art === 'unerwartet' && antwort.status === 404 && this.#fehlend < wiederholungen) {
      // Ein neuer Start ersetzt den Lauf gerade, der Auftragsstand nennt gleich den neuen.
      this.#fehlend++;
      this.#plane(() => this.verbinde());
    } else {
      this.#fehlend = 0;
      this.stoerung = stoerungstext(antwort);
    }
  }

  #plane(schritt: () => Promise<void>): void {
    clearTimeout(this.#uhr);
    this.#uhr = setTimeout(() => void schritt(), abstandMs);
  }
}

function ablehnungstext({ status, teil, grund }: Ablehnung): string {
  return `Nicht gestartet: ${grund}. ${naechsterSchritt(status, teil)}`;
}

function naechsterSchritt(status: number, teil: string | null): string {
  if (status === 413) return 'Bitte eine kleinere Datei auswählen.';
  if (status === 422 && teil === 'file') return 'Bitte eine andere Datei auswählen.';
  if (status === 503) return 'Bitte das Programm neu starten.';
  if (status === 507) return 'Bitte auf dem Datenträger Platz schaffen und erneut starten.';
  return 'Bitte erneut starten.';
}
