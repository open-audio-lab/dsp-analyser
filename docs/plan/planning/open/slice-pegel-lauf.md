# Slice slice-pegel-lauf: Messauftrag planen, ausführen und abrufen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [wave-pegel-im-browser](../wave-pegel-im-browser.md)

**Bezug:** [`LH-FA-03`](../../../../spec/lastenheft.md#lh-fa-03--analysemodule-auswählen-und-erweitern),
[`LH-FA-04`](../../../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen),
[`LH-QA-05`](../../../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit),
[ADR-0001](../../adr/0001-schichten-und-go-pakete.md), [ADR-0002](../../adr/0002-trennung-von-core-und-full.md),
[ADR-0003](../../adr/0003-wiederholbare-berechnung.md)

**Berührte Spec-Stellen:** [`SPEC-001`](../../../../spec/specification.md#spec-001--modulprofil-und-auftrag),
[`SPEC-003`](../../../../spec/specification.md#spec-003--ergebnisdatensatz),
[`SPEC-037`](../../../../spec/specification.md#spec-037--pcm-freigabe-und-modulzustände),
[`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
[`SPEC-052`](../../../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port),
[`SPEC-059`](../../../../spec/specification.md#spec-059--deterministische-wiederholung-und-modultests) · ARC-003,
ARC-004, ARC-005 und ARC-011 (Architektur §1 und §2)

**Verantwortlich:** —

**Autor:** Dietmar Burkard (Entwurf mit Claude). **Datum:** 2026-12-31.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein Aufrufer plant über die Driving Ports eine Pegelmessung, übergibt Samples und liest das bestätigte
Ergebnis.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Öffentliche Go-Bibliothek — den Port verwenden Tests und Verdrahtung. Eine zugesagte Schnittstelle nach
  [`SPEC-022`](../../../../spec/specification.md#spec-022--bibliothek-und-cli) ist ein anderer Vorgang.
- Lesen aus einer Datei — übernimmt `slice-pegel-wav`.
- Fortschrittsanzeige und Abbruch durch den Nutzer — geplant in `wave-auftrag-im-browser`. Der Lauf endet hier regulär
  oder mit Fehler.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [ ] Planen, Starten, PCM übergeben, Abschließen und Ergebnis lesen folgen
  [`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering). Der
  Referenzauftrag ergibt genau zwei Messungen und einen Abschluss.
- [ ] Die Planung lehnt unbekannte Module, ungültige Parameter und doppelte Modulkennungen mit Diagnose vor dem Start
  ab. Nicht endliche Samples beenden den Lauf, bestätigte Ergebnisse bleiben als unvollständig gekennzeichnet lesbar.
- [ ] Rückstau und Schreibfehler am Ergebnisziel verhalten sich wie in der Vertragsprobe aus
  [`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering).
  Wiederholungen mit `GOMAXPROCS` 1, 3 und 4 sind nach
  [`SPEC-059`](../../../../spec/specification.md#spec-059--deterministische-wiederholung-und-modultests) gleich.

### Abnahme und Closure

- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Doku-Update: Architektur nach der Entscheidung zu ARC-004, sonst keine öffentliche Schnittstelle.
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
| `src/hexagon/ports` | neu | Driving Ports für Planung, Lauf, PCM und Ergebnis, Driven Ports für Veröffentlichung und bestätigten Stand |
| `src/hexagon/services` | neu | Planung, Steuerung, Zeitaufbereitung und Ergebnisse, je Komponente ein Paket nach [ADR-0001](../../adr/0001-schichten-und-go-pakete.md) |
| `src/adapters/driven` | neu | Ergebnisziel im Speicher |
| Erlaubnisliste von Core | update | Nur falls Core das Speicherziel bindet, nach [ADR-0002](../../adr/0002-trennung-von-core-und-full.md) |
| Testdateien | neu | [`LH-FA-03`](../../../../spec/lastenheft.md#lh-fa-03--analysemodule-auswählen-und-erweitern): unbekanntes und doppeltes Modul. [`LH-FA-04`](../../../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen): Referenzauftrag. [`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering): Vertragsprobe |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-pegel-modul` liegt in `done/`. Der Auftraggeber hat entschieden, ob ARC-004
die ARC-006 direkt aufrufen darf (Architektur §2 oder §4).

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Planung, Steuerung und Ergebnisse passen nicht in eine
  Review-Sitzung. Dann wird das Verhalten bei Rückstau ein eigener Slice.
- `in-progress` → `open` (blockiert): Architektur und
  [`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering)
  widersprechen sich an einer weiteren Stelle.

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

- Der Slice führt vier Dienste zugleich ein und wird zu groß — **Ausgang:** offen bis zur Closure
- Die Dienste nehmen Verhalten späterer Module vorweg, das noch keiner braucht — **Ausgang:** offen bis zur Closure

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

**Vorgelagert — offene Beobachtungen sichten:** Register durchgegangen. `BEO-GES/architektur-abschnitte-uneinig` (1×)
ist Startbedingung. `BEO-GES/arm64-nur-gebaut` (2×) gilt auch hier.

**Modus:** alle berührten Sub-Areas GF.
