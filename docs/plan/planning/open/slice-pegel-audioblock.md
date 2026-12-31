# Slice slice-pegel-audioblock: Audioblock mit geprüftem Zahlenformat

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [wave-pegel-im-browser](../wave-pegel-im-browser.md)

**Bezug:** [`LH-FA-27`](../../../../spec/lastenheft.md#lh-fa-27--einheitlicher-audio-datenvertrag),
[`LH-QA-05`](../../../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit),
[`LH-QA-06`](../../../../spec/lastenheft.md#lh-qa-06--wartbarkeit),
[ADR-0001](../../adr/0001-schichten-und-go-pakete.md), [ADR-0003](../../adr/0003-wiederholbare-berechnung.md)
(`Proposed`, wird hier erprobt)

**Berührte Spec-Stellen:** [`SPEC-002`](../../../../spec/specification.md#spec-002--audioblock) · ARC-001 (Architektur
§1)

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

**Ziel:** Analysemodule erhalten einen geprüften Audioblock, und ein Gate hält Rechnungen in Float32 vom Kern fern.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Wiederholung mit verschiedenen Werten von `GOMAXPROCS` — braucht einen Lauf, übernimmt `slice-pegel-lauf`.
- Seed-Ableitung — das Pegelmodul verwendet keinen Zufall. Sie entsteht mit dem ersten Verfahren, das ihn braucht.
- Zerlegung in parallele Teilaufgaben — die Pegelmessung rechnet in einer festen Reihenfolge. Ein Bedarf ist nicht
  belegt.
- Annahme von [ADR-0003](../../adr/0003-wiederholbare-berechnung.md) — entscheidet der Auftraggeber anhand des
  Ergebnisses dieses Slice.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [ ] Der Audioblock trägt alle Felder aus [`SPEC-002`](../../../../spec/specification.md#spec-002--audioblock).
  Ungleich lange Kanäle, ungültige Rate oder Kanalzahl und nicht endliche Werte werden nach
  [`LH-FA-27`](../../../../spec/lastenheft.md#lh-fa-27--einheitlicher-audio-datenvertrag) abgelehnt.
- [ ] Ein Paket im Modell wandelt zwischen Float32 im Block und float64 im Kern um. Werte außerhalb von −1 bis +1
  bleiben erhalten.
- [ ] Die Prüfungen aus der Fitness Function von [ADR-0003](../../adr/0003-wiederholbare-berechnung.md) laufen in
  `make gates`, ausgenommen Zufallsfolge und Wiederholung mit `GOMAXPROCS`: Zahlenformat, Import von `math/rand`,
  `runtime.NumCPU` und `runtime.GOMAXPROCS`, `GOAMD64=v1` im gebauten Programm. Die dort genannten Gegenversuche
  werden gemeldet.

### Abnahme und Closure

- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Doku-Update: `harness/README.md` §Sensors mit Seite unter `harness/sensors/`, falls ein eigenes Target entsteht.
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
| `src/hexagon/model` | neu | Audioblock, Zeitbezug und Umwandlung (ARC-001) |
| `src/bootstrap` | neu | Typprüfung neben den vorhandenen Prüfungen, weil `a-check` Prüfcode innerhalb der Schichten als Produktcode wertet |
| Testdateien des Modells | neu | Gültiger Block, leerer Block, Ablehnungen nach [`LH-FA-27`](../../../../spec/lastenheft.md#lh-fa-27--einheitlicher-audio-datenvertrag), Hin- und Rückwandlung bitgenau |
| Prüflinge der Typprüfung | neu | Je Zusage ein Verstoß und ein Umweg, dazu ein zulässiges Beispiel |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-pegel-browsertest` liegt in `done/`.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Audioblock und Typprüfung passen nicht in eine
  Review-Sitzung. Dann wird die Typprüfung ein eigener Slice.
- `in-progress` → `open` (blockiert): Die Typprüfung braucht ein Fremdmodul. Dafür wäre zuerst eine ADR nötig.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Liefer-Punkte erfüllt, das Ergebnis der Erprobung liegt dem Auftraggeber zur Entscheidung über
[ADR-0003](../../adr/0003-wiederholbare-berechnung.md) vor, `make gates` auf `main` grün. Der Lerneintrag steht in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Die Erprobung zeigt, dass eine Regel aus [ADR-0003](../../adr/0003-wiederholbare-berechnung.md) so nicht prüfbar
  ist. Der Entwurf ist dann vor der Annahme zu ändern — **Ausgang:** offen bis zur Closure
- Feste Typregeln sperren zulässigen Code und laden zu Ausnahmen ein — **Ausgang:** offen bis zur Closure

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

**Vorgelagert — offene Beobachtungen sichten:** Register durchgegangen. `BEO-GES/arm64-nur-gebaut` (2×) betrifft
Rechencode ab `slice-pegel-modul`. Die übrigen Einträge betreffen diesen Slice nicht.

**Modus:** alle berührten Sub-Areas GF.
