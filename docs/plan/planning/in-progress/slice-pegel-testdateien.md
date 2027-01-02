# Slice slice-pegel-testdateien: WAV-Testdateien im Repo

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [wave-pegel-im-browser](../wave-pegel-im-browser.md)

**Bezug:** [`LH-FA-156`](../../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
[ADR-0009](../../adr/0009-automatischer-browsertest.md)

**Berührte Spec-Stellen:**
[`SPEC-050`](../../../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl) · ARC-019
(Architektur §1)

**Verantwortlich:** Dietmar Burkard, Zweig `main`

**Autor:** Dietmar Burkard (Entwurf mit Claude). **Datum:** 2027-01-02.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Browsertest und Handprobe verwenden dieselben WAV-Dateien, die mit Herkunft und Prüfsumme im Repo liegen.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Lange Aufnahmen — bleiben außerhalb des Repos, weil sie viele Megabyte belegen. Die Messung mit zehn Minuten gehört
  zur Closure der Welle.
- Fremde Musik- und Sprachaufnahmen — brauchen eine Lizenz zur Weitergabe und eine Entscheidung des Auftraggebers.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [x] Die Dateien zu Referenz, Stille, leerem Datenbereich, abgeschnittener Datei, ungültigem Wert und einem hörbaren
  Stereosignal liegen im Repo. Eine Beschreibung nennt je Datei Inhalt, erwartetes Ergebnis und Herstellung.
- [x] Der Browsertest misst genau diese Dateien. Ein Test hält Prüfsummen und Liste, eine geänderte, fehlende oder
  nicht beschriebene Datei ist ein Befund.

### Abnahme und Closure

- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: `README.md`, `README.de.md` und Sensor-Seite des Browsertests nennen die Dateien.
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
| WAV-Dateien mit Beschreibung | neu | Wiederholbare Eingaben |
| `src/adapters/driving/web/ui/browsertest` | update | Dateien statt erzeugter Bytes |
| Test der Dateien | neu | Prüfsumme, Liste, erwartete Werte |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-pegel-start-ohne-code` liegt in `done/`.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Die Dateien brauchen ein eigenes Werkzeug zur Erzeugung.
- `in-progress` → `open` (blockiert): Eine Datei darf nicht im Repo liegen.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Liefer-Punkte erfüllt, Review und Verifikation ohne blockierenden Befund, `make gates` auf `main` grün. Der Lerneintrag
steht in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Binärdateien lassen das Repo wachsen — **Ausgang:** entfallen. Alle sechs Dateien belegen zusammen rund 430 KB, das
  Skript in ihrer Beschreibung erzeugt sie bytegleich neu. Lange Aufnahmen bleiben außerhalb.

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

- **Was hat funktioniert:** Browsertest, Go-Test und Handprobe messen dieselben Dateien. Die Frequenzen des
  Stereosignals passen genau in ein Fenster, deshalb hat jedes der 96 Fenster denselben bekannten Pegel. Review und
  Verifikation rechneten alle Werte unabhängig nach.
- **Was ging anders als geplant:** Die Beschreibung nannte für das Stereosignal die Werte eines idealen Sinus. Die Seite
  zeigt in der letzten Stelle die der gerundeten Samples. Die Beschreibung nennt jetzt diese.
- **Steering-Loop-Eintrag:** Neuer Sensor: `make test` hält Liste, Prüfsummen und Messwerte der Testdateien. Lehre: Ein
  Sollwert, den ein Mensch mit der Anzeige vergleicht, stammt aus der Datei und nicht aus der Formel dahinter.
- **Beobachtungs-Register (`../observations/`):** Einen weiteren Beleg hat `BEO-GES/pruefung-laesst-umwege-offen` (21×,
  verkörpert).
- **Folge-Slices:** keine neuen.
- **Risiken aus §6:** entfallen, mit dem dort genannten Grund.
- **Bewusst offen:** Eine echte Musik- oder Sprachaufnahme fehlt, sie braucht eine Lizenz zur Weitergabe. Den Text der
  Spalte „Erwartetes Ergebnis“ vergleicht kein Test mit den Sollwerten im Go-Test.
- **Nicht geprüft:** Anhören des Stereosignals, Erzeugung mit einer anderen Python-Version, arm64, unverändertes
  Firefox. Die Korrekturen nach dem Review hat kein zweiter Kontext geprüft, drei Gegenproben dazu waren rot.
- **Belege:** Reports `2027-01-02-slice-pegel-testdateien` und `-verifikation` unter `docs/reviews/`.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Vorgelagert — Sub-Area-Wahl prüfen:** `harness/conventions.md` führt genau eine Sub-Area, den Default für das
gesamte Repo. Dieser Slice legt keine weitere an.

**Vorgelagert — offene Beobachtungen sichten:** Register durchgegangen. `BEO-GES/wav-varianten-abgelehnt`
(1×) betrifft Dateien fremder Programme. Die Testdateien ändern daran nichts.

**Modus:** alle berührten Sub-Areas GF.
