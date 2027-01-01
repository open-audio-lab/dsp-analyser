# Slice slice-pegel-lesebetrieb: Messung aus einer Quelle lesen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [wave-pegel-im-browser](../wave-pegel-im-browser.md)

**Bezug:** [`LH-FA-01`](../../../../spec/lastenheft.md#lh-fa-01--audiodateien-analysieren),
[`LH-QA-05`](../../../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit),
[ADR-0001](../../adr/0001-schichten-und-go-pakete.md), [ADR-0005](../../adr/0005-solid-nahes-lint-profil.md)

**Berührte Spec-Stellen:** [`SPEC-013`](../../../../spec/specification.md#4-fehler-codes-und-logging-felder),
[`SPEC-025`](../../../../spec/specification.md#spec-025--prüfaufträge-und-ergebnisvergleich),
[`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
[`SPEC-052`](../../../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port) · ARC-004 und
ARC-005 (Architektur §1)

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

**Ziel:** Die Auftragssteuerung holt Samples selbst aus einer Quelle und liefert dieselben Pegel wie bei direkter
Übergabe.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- WAV-Dateien — übernimmt `slice-pegel-wav` als erster Adapter dieses Ports. Hier dient eine Speicherquelle als
  Attrappe.
- Prüfsumme und Größe der ganzen Datei am Ende — gehören zur Projektdatei nach
  [`SPEC-110`](../../../../spec/specification.md#spec-110--projektdatei). Kein Auftrag dieser Welle bindet eine
  Prüfsumme.
- Livequelle mit Warteschlange und Verlust unbekannter Dauer — kein Adapter dieser Welle liest ein Gerät. Ein Abbruch
  wartet hier auf die laufende Leseanforderung.
- Wechsel von Abschnitt oder Format innerhalb einer Quelle — der Dienst beendet den Lauf mit einem Lesefehler. Eine
  WAV-Datei hat genau einen Abschnitt.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [ ] Öffnen liefert das Quellprofil mit Rate, Kanälen und Länge, falls bekannt. ARC-004 übergibt es der Planung. Der
  Driven Port „Audio lesen“ liefert gültige Frames, Lücke, reguläres Ende oder technischen Fehler nach
  [`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering). Die
  Vertragsprobe mit 1024 und 1 Frames ergibt dieselben Werte wie die direkte Übergabe.
- [ ] Je Spur gilt genau eine Betriebsart. Eine gleichzeitige Übergabe wird abgelehnt. Bei Rückstau und nach einem
  Abbruch liest der Dienst nicht weiter.
- [ ] Ein wiederverwendbarer Vertragstest prüft jede Quelle. Je Zusage wird eine absichtlich fehlerhafte Quelle
  gemeldet.

### Abnahme und Closure

- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Doku-Update: keine öffentliche Schnittstelle berührt.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine
  weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung
  angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier
  geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/hexagon/ports/driven` | update | Port „Audio lesen“ mit Vertragstest nach [ADR-0005](../../adr/0005-solid-nahes-lint-profil.md) in einem Paket darunter |
| `src/hexagon/services/steuerung` und `src/hexagon/services/zeit` | update | Lesebetrieb, Lücken auf der Zeitachse, Ende nach einem Lesefehler |
| `src/hexagon/ports/driving` und `src/hexagon/model/lauf` | update | Operation „Lauf steuern“ für den Lesebetrieb, Diagnose eines Lesefehlers |
| `src/hexagon/model/audio` und `src/hexagon/model/auftrag` | update | Lesung, Längengrenze und Schlüssel der Betriebsart |
| `tools/harness/race-check.sh` und `harness/sensors/race-check.md` | update | Befunde des Reviews zum Gate für Datenrennen, das diesem Slice voranging |
| `src/bootstrap/full` | update | Vertragsprobe mit Planung, Pegelmodul und Ablage, weil `make arch-check` auch Testdateien wertet |
| Testdateien | neu | [`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering): Vertragsprobe. [`LH-FA-01`](../../../../spec/lastenheft.md#lh-fa-01--audiodateien-analysieren): Lücke, leere Quelle, Fehler mitten im Lesen |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-pegel-lauf` liegt in `done/`.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Port und Lesebetrieb passen nicht in eine Review-Sitzung.
  Dann entsteht der Port mit seinem Vertragstest zuerst.
- `in-progress` → `open` (blockiert): Der Port passt nicht zu
  [`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering), und die
  Spezifikation ist zuerst zu klären.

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

- Der Port ist auf WAV zugeschnitten und passt nicht zu Formaten ohne bekannte Länge — **Ausgang:** offen bis zur
  Closure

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

Wird bei der Closure gefüllt.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Vorgelagert — Sub-Area-Wahl prüfen:** `harness/conventions.md` führt genau eine Sub-Area, den Default für das
gesamte Repo. Dieser Slice legt keine weitere an.

**Vorgelagert — offene Beobachtungen sichten:** Register durchgegangen. Der Vertragstest für
Quellen fällt unter `BEO-GES/pruefung-laesst-umwege-offen` und `BEO-GES/pruefung-sperrt-zulaessigen-code`, er besteht
deshalb auch mit zulässigen Quellen anderer Bauart. `BEO-GES/mehrere-module-nur-mit-attrappen` gilt auch für Lücken.

**Modus:** alle berührten Sub-Areas GF.
