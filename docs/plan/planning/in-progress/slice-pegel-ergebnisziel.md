# Slice slice-pegel-ergebnisziel: Messwerte bestätigt ablegen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [wave-pegel-im-browser](../wave-pegel-im-browser.md)

**Bezug:** [`LH-FA-08`](../../../../spec/lastenheft.md#lh-fa-08--ergebnisse-bereitstellen),
[`LH-QA-13`](../../../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz),
[ADR-0001](../../adr/0001-schichten-und-go-pakete.md), [ADR-0002](../../adr/0002-trennung-von-core-und-full.md),
[ADR-0005](../../adr/0005-solid-nahes-lint-profil.md)

**Berührte Spec-Stellen:** [`SPEC-003`](../../../../spec/specification.md#spec-003--ergebnisdatensatz),
[`SPEC-022`](../../../../spec/specification.md#spec-022--bibliothek-und-cli),
[`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
[`SPEC-052`](../../../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port),
[`SPEC-070`](../../../../spec/specification.md#3-defaults-und-konstanten) · ARC-011 (Architektur §1 und §3)

**Verantwortlich:** Dietmar Burkard, Zweig `main`

**Autor:** Dietmar Burkard (Entwurf mit Claude). **Datum:** 2026-12-31.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein lokales Ergebnisziel übernimmt Messwerte genau einmal, begrenzt seinen Speicher und gibt den bestätigten
Stand unverändert zurück.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Versand durch den Dienst — übernimmt `slice-pegel-lauf`. Hier ruft der Vertragstest das Ziel direkt auf.
- Anlegen und Entfernen eines Stands über einen Port — braucht erst der Dienst, der Aufträge annimmt
  (`slice-pegel-lauf` und `slice-pegel-auftrag`). Hier sind es Methoden des Adapters.
- Anzeige der Grenze in der Oberfläche — übernimmt `slice-pegel-ansicht` mit der Dateiwahl. Hier nennt sie der
  Modulabruf.
- Ausgabe als JSON, JSONL oder CSV — geplant in `wave-auftrag-im-browser`. Jedes weitere Ziel besteht denselben
  Vertragstest.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [x] Die Driven Ports „Ergebnis veröffentlichen“ und „Ergebnisstand lesen“ folgen
  [`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering). Das
  Ziel im Speicher bestätigt eine Revision oder meldet einen Schreibfehler. Rückstau vor der Übernahme belegt eine
  Attrappe, die ihn einmal auslöst.
- [x] Die Grenze aus [`SPEC-070`](../../../../spec/specification.md#3-defaults-und-konstanten) gilt für laufenden und
  letzten Stand zusammen. Wie die Bytes zählen, steht in der Spezifikation. Der Platz für den Abschluss ist
  reserviert. Eine Überschreitung wird gemeldet, der bestätigte Stand bleibt lesbar.
- [x] Ein wiederverwendbarer Vertragstest prüft Bestätigung, Rückstau, Schreibfehler und unveränderliche Sicht. Je
  Zusage wird ein absichtlich fehlerhaftes Ziel gemeldet.

### Abnahme und Closure

- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: Zählweise zu [`SPEC-070`](../../../../spec/specification.md#3-defaults-und-konstanten) in der
  Spezifikation.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine
  weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung
  angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier
  geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/model` | update | Ergebnisdatensatz und Revision nach [`SPEC-003`](../../../../spec/specification.md#spec-003--ergebnisdatensatz) |
| `src/hexagon/ports/driven` | neu | Beide Ports, der Vertragstest nach [ADR-0005](../../adr/0005-solid-nahes-lint-profil.md) in einem Paket darunter |
| `src/adapters/driven` | neu | Ergebnisziel im Speicher |
| `src/adapters/driving/web` | update | Der Modulabruf nennt die Grenze der Ergebnisablage, ihr Feld kommt in die Tabelle zum Modulabruf der Spezifikation |
| `src/bootstrap/full` | update | Gibt die Grenze an den Webzugang |
| `.golangci.yml` | update | Eintrag für das Paket des Vertragstests, nur falls das Profil ihn braucht |
| `spec/specification.md` | update | Zählweise der Ergebnisablage |
| Testdateien | neu | [`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering): Vertragsprobe mit Rückstau und Schreibfehler. [`SPEC-070`](../../../../spec/specification.md#3-defaults-und-konstanten): Stand genau an und über der Grenze |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-pegel-modulauswahl` liegt in `done/`. Zählweise und Umgang mit langen
Aufnahmen sind mit dem Auftraggeber entschieden (2027-01-01): Jeder Messwert zählt mit einer festen Bytezahl. Die
Grenze bleibt bei 64 MiB, darüber endet der Auftrag als unvollständig mit lesbarem Teilstand.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Ports und Speichergrenze passen nicht in eine
  Review-Sitzung. Dann wird die Grenze ein eigener Slice.
- `in-progress` → `open` (blockiert):
  [`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering) regelt
  einen Fall des Ergebnisziels nicht eindeutig.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Liefer-Punkte erfüllt, Gegenproben im Review-Report, `make gates` auf `main` grün. Der Lerneintrag steht in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Die Zählung weicht vom tatsächlichen Speicherbedarf ab — **Ausgang:** weiter offen. Bei Pegelmessungen belegt eine
  volle Ablage 49 MB statt der gezählten 67 MB, mit vielen eigenen Texten je Datensatz etwa das Doppelte der Zählung.
  Register: `BEO-GES/zaehlung-unter-speicherbedarf`
- Bei Stereo mit 48 kHz ist die Grenze nach grober Rechnung in rund 20 Minuten erreicht — **Ausgang:** entfallen, der
  Auftraggeber hat die Grenze am 2027-01-01 so bestätigt

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register (vorhandene `BEO-<KUERZEL>/<slug>` **zitieren** statt neu
formulieren — sonst zählt das Register zwei Namen getrennt) ·
`grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln (das
Feld `liegt in` steht **nur**, wenn mit diesem Slice wirklich etwas verkörpert
wurde; Feld und Zielort auf **einer** Zeile, Sektionsangabe innerhalb der
Backticks). Ging der Gegenstand an einen anderen Slice oder entfiel er, trägt
diese Sektion die Zeile `Gegenstand:` mit Kennung oder Grund und jedes Risiko
aus §6 seinen Ausgang; die Liefer-Punkte der DoD bleiben leer
(`modul-05-planning-harness.md` §Ein Slice, dessen Gegenstand ein anderer
übernimmt).

- **Was hat funktioniert:** Ablage, Zählweise und Grenze hielten allen Gegenproben stand. Ablegen in Seiten macht
  Sichten billig und unveränderlich, ohne Datensätze umzukopieren.
- **Was ging anders als geplant:** Für den Abschluss sind 4096 Byte reserviert, weil er den Stand je Modul tragen kann.
  Der Vertragstest brauchte nach dem ersten Review Lücken, Datensätze ohne Kanal und zulässige Ziele mit gemeinsamem
  Ausgabestrom.
- **Steering-Loop-Eintrag:** Regel geschärft: Ein Vertragstest wird gegen die Bauart geprüft, die als Nächstes kommt,
  hier ein Ziel für JSONL. Der Eintrag ist gezählt, nicht verkörpert. Neuer Sensor: Vertragstest für Ergebnisziele in
  `make test`.
- **Beobachtungs-Register (`../observations/`):** Neu sind `BEO-GES/datenrennen-ungeprueft` und
  `BEO-GES/zaehlung-unter-speicherbedarf`. Weitere Belege haben `BEO-GES/pruefung-laesst-umwege-offen` (11×) und
  `BEO-GES/pruefung-sperrt-zulaessigen-code` (4×). Der zweite verlangt bei der Closure der Welle einen Ausgang.
- **Folge-Slices:** keine neuen. `slice-pegel-auftrag` führt als Risiko, dass der alte Stand dem neuen Lauf kaum Platz
  lässt.
- **Risiken aus §6:** eines weiter offen im Register, eines entfallen.
- **Offene fachliche Frage:** Bei bekannter Länge lehnt die Spezifikation eine zu lange Aufnahme vor dem Start ab. Ob
  sie stattdessen einen Teilstand liefert, entscheidet der Auftraggeber vor `slice-pegel-planung`.
- **Nicht geprüft:** Ausführung auf arm64 und der Arbeitsspeicher des ganzen Programms. Die Korrekturen zu N-1 bis N-3
  der Nachprüfung decken die Gates, ein weiteres Review gab es dazu nicht.
- **Belege:** Reports `2027-01-01-slice-pegel-ergebnisziel`, `-verifikation` und `-r2` unter `docs/reviews/`.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Vorgelagert — Sub-Area-Wahl prüfen:** `harness/conventions.md` führt genau eine Sub-Area, den Default für das
gesamte Repo. Dieser Slice legt keine weitere an.

**Vorgelagert — offene Beobachtungen sichten:** Register durchgegangen. Der neue Vertragstest fällt
unter `BEO-GES/pruefung-laesst-umwege-offen` und `BEO-GES/pruefung-sperrt-zulaessigen-code`. Er besteht deshalb neben
fehlerhaften Zielen auch zulässige Ziele anderer Bauart.

**Modus:** alle berührten Sub-Areas GF.
