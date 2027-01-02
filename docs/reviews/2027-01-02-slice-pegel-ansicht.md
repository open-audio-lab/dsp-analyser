# Review-Report: slice-pegel-ansicht — 2027-01-02

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** Commit `24dfbb2` (Diff `7b78c88..24dfbb2`), `dist/` nur als erzeugtes Bündel

**Skill:** `.harness/skills/reviewer.md` @ `cf010e7` ·
**Modell:** claude-opus-5-6 · **Datum:** 2027-01-02

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis; die `<Platzhalter>` darin sind Formbeispiele)*. Dieser
> Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link
> (`v<X.Y.Z>` · `regelwerk/<datei>.md` §<Abschnitt>). Der vendored Baum trägt
> genau einen Tag; der Sprung löscht den alten, und ein Link darauf färbt beim
> nächsten Bump ein Artefakt rot, das niemand mehr anfassen darf. Ein `pfad`-Feld
> auf den **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den
> Stand des Laufs und darf ihn festhalten (`v<X.Y.Z>` ·
> `regelwerk/grundlagen-harness-dateien.md` §harness/README.md als
> Einstiegspunkt — diese Zeile ist selbst ein Beispiel der Form).

**Eingangs-Kontext** (die Verträge, gegen die geprüft wurde — ohne
diese Liste ist der Lauf nicht reproduzierbar):

- Slice-Plan `slice-pegel-ansicht`
- [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md),
  [ADR-0009](../plan/adr/0009-automatischer-browsertest.md)
- [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse)
- [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
  [SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui),
  [SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl),
  [SPEC-003](../../spec/specification.md#spec-003--ergebnisdatensatz)
- `AGENTS.md` §3
- Serverseite unter `src/adapters/driving/web/*.go`
- Report zu `slice-pegel-abruf` vom 2027-01-01

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Die Ansicht zeigt Messwerte einer Datei unter dem Namen einer anderen. Auslöser: Der Nutzer dupliziert den Tab und misst im zweiten Tab eine Datei. Danach startet er im ersten Tab eine andere, ohne neu zu laden. Der erste Tab sendet die schon vergebene Startnummer, der Server antwortet 200 mit dem vorhandenen Lauf, und die Ansicht behandelt das wie 202. Seine Datei wird nie gemessen, es erscheint keine Meldung. Im Browser stand für eine stille Datei ein RMS von 0,25 FS (P-1). | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156), Abschnitt „Wiederholung eines Starts“ („Eine neue Auswahl benötigt die nächste freie Nummer“) | `src/adapters/driving/web/ui/src/auftrag.svelte.ts` · „if (antwort.art === 'ok') this.#uebernimm(antwort.inhalt, unterbrochen);“ (Z. 114), `src/adapters/driving/web/ui/src/api.ts` · „deute(status, responseText, liesAuftragsstand)“ | ja, mit einem Fall in `make browser-check` | Ergebnis falscher Datei zugeordnet |
| F-2 | MEDIUM | Während einer Übertragung ist „Neue Analyse“ in der Ergebnisansicht bedienbar, wirkt aber falsch. Auslöser: Ergebnis vorhanden, neue Datei startet, der Nutzer geht zu „Ergebnisse“ und drückt „Neue Analyse“. Die Ansicht wechselt nicht, verwirft aber die gewählte Datei. In „Analyse“ fehlen danach Balken und gesendete Bytes. Lehnt der Server den Start ab, ist die Datei neu zu wählen (P-2). | [SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui) („Nur erreichbare Ziele sind bedienbar“), [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156), Abschnitt „Zustände und Fortschritt“ | `src/adapters/driving/web/ui/src/auftrag.svelte.ts` · „neueAnalyse(): void {“ (Z. 79), `src/adapters/driving/web/ui/src/Ergebnisse.svelte` · „auftrag.neueAnalyse()“ (Z. 57) | ja, in `make web-check` | Aktion ändert Zustand trotz gesperrtem Ziel |
| F-3 | MEDIUM | Nach „Erneut verbinden“ verliert die Seite den Tastaturfokus, wenn die Messung noch läuft. Der Knopf verschwindet mit der Störung, der Fokus fällt auf `body`. Ein Vorleseprogramm verliert die Stelle. Der Effekt für den Fokus greift nur bei einem Wechsel der Ansicht. Der vorhandene Browserfall endet in „Ergebnisse“ und zeigt den Verlust deshalb nicht (P-3). | [SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui), Abschnitt „Bedienung mit Tastatur und schmalem Fenster“ („Der Fokus bleibt sichtbar“) | `src/adapters/driving/web/ui/src/Analyse.svelte` · „onclick={() => auftrag.verbinde()}“ (Z. 64), `src/adapters/driving/web/ui/src/App.svelte` · „void auftrag?.ansicht;“ (Z. 45) | ja, in `make browser-check` | Fokus geht mit dem Bedienelement verloren |
| F-4 | MEDIUM | Sieben Zusagen hält kein Komponententest, sieben einzelne Verstöße blieben grün (P-4). Betroffen: Neuladen während der Prüfung öffnet „Analyse“. Während eines neuen Starts erscheint kein Stand des vorigen Laufs. Ein hängendes Programm gilt nach 10 s als nicht erreichbar. Die Spaltenköpfe „Einheit“ und „Status“ passen zu ihren Werten, das prüft auch der Browsertest nicht. Die übrigen drei nennt P-4. Das Muster war im Review zu `slice-pegel-abruf` schon MEDIUM. | `AGENTS.md` §3.8 | `src/adapters/driving/web/ui/src/Auftrag.test.ts` · „klärt einen Start mit unterbrochener Antwort“ (Z. 419), `src/adapters/driving/web/ui/browsertest/messung.pw.ts` · „seite.locator('tbody tr')“ (Z. 8) | ja, durch Gegenprobe in `make web-check` | Test hält neue Zusage nur zum Teil |
| F-5 | INFO | Ein beendeter Lauf, dessen Ergebnis keinen Abschluss trägt, führt in eine Sackgasse: „unerwartet geantwortet (Status 200)“, kein Teilstand, „Einrichten“ bleibt gesperrt, auch nach dem Neuladen. Die Spezifikation nennt ein solches Ergebnis unvollständig. Der Kern sieht den Fall bei ausgefallenem Ergebnisziel vor. Mit der heutigen Ablage fand sich kein Auslöser. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156), Abschnitt „Ergebnisabruf“ | `src/adapters/driving/web/ui/src/lauf.ts` · „Ohne Abschluss am Ende ist das Ergebnis unvollständig und damit nicht lesbar“ (Z. 80) | ja, in `make web-check` | Zwei Auslegungen derselben Antwort |
| F-6 | INFO | Scheitert „Erneut verbinden“ mit derselben Ursache, bleibt der Text im Bereich mit `role="alert"` unverändert. Ein Vorleseprogramm hat damit keinen Anlass, den neuen Fehlschlag zu melden. „Sitzung öffnen“ leert die Meldung für diesen Fall vorher. | [SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui), assistive Technik | `src/adapters/driving/web/ui/src/auftrag.svelte.ts` · „else this.stoerung = stoerungstext(antwort);“ (Z. 130) | nein — kein Gate prüft Vorleseprogramme | Gleiche Meldung ohne neue Ansage |
| F-7 | INFO | Der Satz „bei Stereo ist 0 links und 1 rechts“ steht unter jedem Ergebnis. Nennt die Kanalmaske andere Positionen, tragen beide Kanäle laut Spezifikation nur ihre Nummer. Der Auftragsstatus liefert die Positionen nicht, die Ansicht kann den Fall nicht erkennen. | [LH-FA-26.a](../../spec/specification.md#lh-fa-26a--audio-dateiformate), Abschnitt „WAV-Container“ | `src/adapters/driving/web/ui/src/Ergebnisse.svelte` · „bei Stereo ist 0 links und 1 rechts“ (Z. 82) | nein | Feste Angabe ohne Kenntnis der Quelle |

## Geprüfte Abläufe ohne Befund

- **Nachrichten:** Feldnamen, Schreibweisen und leere Angaben in `api.ts`, `lauf.ts` und `module.ts` stimmen mit
  `status.go`, `datensatz.go`, `auftraege.go`, `ablehnung.go` und `module.go` überein, außer F-1 und F-5.
- **Neuladen und Abbruch der Verbindung:** Eine noch belegte Nummer wird weiter abgefragt, eine verbrauchte ergibt die
  Meldung zur unterbrochenen Übertragung. Ein zweiter Start entsteht nicht.
- **404 und 401:** Ein ersetzter Lauf führt zum neuen, nach fünf Versuchen erscheint eine Störung. 401 löscht Token und
  Startnummern auf jedem Weg.
- **Werte:** Rundung und Einheiten halten die Fehlergrenzen aus
  [SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl). Ein Wert ungleich
  null erscheint nie als null, Stille ohne Zahl und mit Grund.
- **Ablehnungen:** Die Gründe des Servers zu Rate, Kanälen, Größe und Aufbau der Datei sind ohne das Feld `field`
  verständlich.
- **Hard Rules:** Keine Unterdrückung von Befunden, keine ausgeschlossenen Namen nach
  [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md), kein Kommentar über Verworfenes.
- **Doku:** Laufzeit und Speicher des Browsertests stimmen mit der Messung überein (P-5).

## Belege

Die Proben liefen in einer Kopie von `24dfbb2` über `make` mit eigenem Cache-Verzeichnis. Die Kopie ist gelöscht.

- **P-1, duplizierter Tab.** Echtes Programm. Ein mit `window.open` geöffneter Tab übernimmt den Speicher des ersten
  und misst `fremd.wav` mit ±0,25 FS. Der erste Tab startet danach `meine-stille.wav` mit 4096 Frames Stille und zeigt
  „meine-stille.wav · Messung abgeschlossen. 0,021 s gemessen“, RMS 0,250000 FS, Status „Gültig“.
- **P-2, „Neue Analyse“ bei laufender Übertragung.** Die Anfrage war im Browser angehalten. Vor dem Klick „Übertragen:
  0 Bytes von 781,3 KiB“, danach fehlt die Zeile, die Überschrift blieb „Ergebnisse“. Nach einer Ablehnung mit 507 im
  Komponententest steht „Bitte zuerst eine Datei auswählen“.
- **P-3, Fokus.** Status zurückversetzt auf eine laufende Messung, API unterbrochen und wieder freigegeben, „Erneut
  verbinden“ mit Enter. Danach ist `document.activeElement` das Element `body`.

  P-1 bis P-3 traten in Chromium mit 1280 und 360 und in Firefox mit 1280 CSS-Pixeln auf. Den Lauf in Firefox mit 360
  beendete die Zeitgrenze des Aufrufs.
- **P-4, Verstöße im Code.** 12 Änderungen einzeln, geprüft mit allen Fällen aus `Auftrag.test.ts`.

  | Ergebnis | Änderung |
  |---|---|
  | rot | Ältere Stände gelten, Datei bleibt nach der Annahme gewählt, Ablehnung verschwindet bei vorhandenem Ergebnis, Ablehnung führt nicht zu „Einrichten“ |
  | grün (F-4) | Neuladen während der Prüfung bleibt in „Einrichten“, Stand des vorigen Laufs beim neuen Start, Aufruf ohne Frist, Spaltenköpfe „Einheit“ und „Status“ vertauscht |
  | grün (F-4) | „Erneut verbinden“ sendet je Klick, späte Antworten wirken nach `beende`, Dateikopf der vorigen Wahl überschreibt den neuen |
  | grün, ohne Gewicht | Prüfung auf gewechselten Lauf in `#verfolge`, ein Ablauf dafür fand sich nicht |

- **P-5, Sensoren in der Kopie.** `make web-check` ohne Proben im Code: alle 79 Komponententests bestanden.
  `make browser-check`: 52 Läufe bestanden, Playwright 45 s, mit Bau 63 s, Speicherspitze 1,8 GB bei hoher Last des
  Rechners. `make web-bundle` ergibt genau das eingecheckte Bündel.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driving/web/ui/src` | geprüft, ohne weiteren Befund als F-1 bis F-7 |
| `src/adapters/driving/web/ui/browsertest` | geprüft, ohne weiteren Befund als F-3 und F-4 |
| `src/adapters/driving/web/dist` | geprüft, ohne Befund: gleich einem neuen Bau |
| `README.md`, `README.de.md`, `harness/README.md` | geprüft, ohne Befund: Der beschriebene Stand trifft zu |
| `harness/sensors/browser-check.md` | geprüft, ohne Befund |

Der Rollbereich der Tabelle hat keinen Namen. Das führt `BEO-GES/rollbereich-ohne-namen` schon.

**Nicht geprüft:** `make gates` als Ganzes, ein echtes Vorleseprogramm, unverändertes Firefox, ein sichtbares Fenster,
arm64, eine echte lange Aufnahme mit voller Ergebnisablage, ein Programm, das die Verbindung hält und nicht antwortet,
F-1 bis F-3 in Firefox mit 360 CSS-Pixeln und die Erfüllung der DoD. F-5 zeigte nur der nachgestellte Server, F-6 und
F-7 folgen aus dem Lesen.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 4 |
| LOW | 0 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Ergebnis falscher Datei zugeordnet · Aktion ändert Zustand trotz gesperrtem Ziel ·
Fokus geht mit dem Bedienelement verloren · Test hält neue Zusage nur zum Teil · Zwei Auslegungen derselben Antwort ·
Gleiche Meldung ohne neue Ansage · Feste Angabe ohne Kenntnis der Quelle

„Test hält neue Zusage nur zum Teil“ gehört zu `BEO-GES/pruefung-laesst-umwege-offen`.

## Verdikt

**Merge-blockierend:** ja, wegen F-1 bis F-4. In einem einzelnen Tab waren die gezeigten Werte in allen Proben richtig.

**Übergabe:** F-1 bis F-4 gehen an den Implementer, F-5 bis F-7 zur Kenntnis ebenso. Die Finding-Klassen gehen in die
Slice-Closure §7. Der Report ersetzt keine Verifikation gegen die DoD.
