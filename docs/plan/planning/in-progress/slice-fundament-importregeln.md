# Slice slice-fundament-importregeln: Importregeln als Gate

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [wave-fundament](../wave-fundament.md)

**Bezug:** [`LH-QA-06`](../../../../spec/lastenheft.md#lh-qa-06--wartbarkeit),
[`LH-RB-02`](../../../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build),
[ADR-0001](../../adr/0001-schichten-und-go-pakete.md), [ADR-0004](../../adr/0004-pruefung-der-sollwerte.md)

**Berührte Spec-Stellen:**
[Architektur §2, Hexagonale Architektur](../../../../spec/architecture.md#hexagonale-architektur) · SPEC-112
bis SPEC-114 (Spezifikation §7)

**Verantwortlich:** Dietmar Burkard mit Claude, Zweig `slice-fundament-importregeln`

**Autor:** Dietmar Burkard (Entwurf mit Claude). **Datum:** 2026-12-31.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein Import gegen die Schichten der Architektur und ein Paket ohne Schicht färben `make gates` rot.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Linter-Regeln — übernimmt `slice-fundament-linter`.
- Abhängigkeiten von Core über Zwischenpakete — übernimmt `slice-fundament-core`.
- Schichten ohne Code — die Regeldatei nennt sie bereits, im Repo greifen sie mit ihrem ersten Paket.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [x] `a-check` v0.27.0 ist nach [ADR-0001](../../adr/0001-schichten-und-go-pakete.md) mit Version und Digest
  gepinnt, wird ohne Docker geholt und in `make pin-check` verglichen. Ein falscher Digest legt nichts ab, eine
  andere Version ist ein Befund.
- [x] Die Regeldatei bildet die Kanten aus Architektur §2 ab, setzt `coverage: fail` und läuft als Gate.
  Gegenproben außerhalb des Arbeitsbaums werden mit Exitcode 1 gemeldet: eine verbotene Kante je Zeile beider
  Tabellen, für die es eine gibt, dazu ein Paket ohne Schicht.
- [x] Der Go-Test zur Importform weist jede Schreibweise ab, die
  [ADR-0001](../../adr/0001-schichten-und-go-pakete.md) als nicht gemeldet führt.

### Abnahme und Closure

- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: `harness/README.md` §Sensors, eine Seite unter `harness/sensors/` und die Werkzeugtabelle in
  `spec/specification.md` §7.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/`
  oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine
  Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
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
| `a-check.mk` | neu | Version und Digest als Pin-Stelle neben `d-check.mk` |
| `tools/harness/acheck-fetch.sh` | neu | Bezug nach dem Muster von `dcheck-fetch.sh` |
| `.a-check.yml` | neu | Schichten und Kanten aus Architektur §2. Ohne `coverage: fail` ist ein Paket ohne Schicht nur ein Hinweis mit Exitcode 0 |
| `repo.mk` | update | Targets zum Holen und Prüfen, `.harness/state/bin` am Anfang von `PATH` nach [ADR-0005](../../adr/0005-solid-nahes-lint-profil.md) |
| `spec/architecture.md` §2 | update | Portgruppen je Dienst eindeutig nennen, Klärung zu Befund R-4 des Reviews |
| Inventar und Pin-Liste | update | Zeile für `a-check` mit Prüfform `Anwesenheit`, weil es seine Version nur über `--version` ausgibt |
| Testdateien unter `src/bootstrap` | neu | Importform und Ziel der Importe nach [ADR-0001](../../adr/0001-schichten-und-go-pakete.md), Nachweis zu [`LH-QA-06`](../../../../spec/lastenheft.md#lh-qa-06--wartbarkeit) |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-fundament-geruest` liegt in `done/`.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Regeldatei und Go-Test lassen sich nicht in einer
  Sitzung prüfen.
- `in-progress` → `open` (blockiert): `a-check` lässt sich nicht mehr ohne Docker beziehen
  (Re-Evaluierungs-Trigger von [ADR-0001](../../adr/0001-schichten-und-go-pakete.md)).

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

- Der Name `a-check.mk` ist auch im Generator der Harness vergeben. Ein erneuter Lauf mit Architektur-Gate
  könnte die Datei überschreiben —
  **Ausgang:** weiter offen, `BEO-GES/bootstrap-verwirft-repo-anpassungen`
- Ein frischer Klon braucht vor `make gates` einen Lauf mit Netz zum Holen der Werkzeuge —
  **Ausgang:** entfallen, ein einmaliger Lauf von `make dcheck-fetch acheck-fetch` genügt und steht in beiden README.
  Danach laufen die Gates ohne Netz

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

- **Was hat funktioniert:** Die Gegenproben meldeten jede verbotene Kante und keine erlaubte. Der Bezug ohne Docker
  legte bei keiner Abweichung etwas ab.
- **Was ging anders als geplant:** Die Reviews fanden Wege an der Prüfung vorbei: Verzeichnisse mit führendem Punkt,
  Importe in ausgenommene Ablagen und ein anders geschriebener Modulpfad. Ein zweiter Go-Test zum Ziel der Importe
  kam hinzu. Architektur §2 nannte die Ports der Dienste nicht eindeutig. Der Architect klärte die Zuordnung ohne
  neue ADR, die Kanten der Regeldatei blieben gleich.
- **Steering-Loop-Eintrag:** Sensor geschärft: Was eine Prüfung ausnimmt, darf kein Ziel aus dem geprüften Bereich
  sein, und eine Eingabe in unerwarteter Form ist ein Fehler. Der Eintrag ist gezählt, nicht verkörpert.
- **Beobachtungs-Register (`../observations/`):** `BEO-GES/bootstrap-verwirft-repo-anpassungen` mit weiterem Beleg,
  `BEO-GES/architektur-abschnitte-uneinig` neu angelegt, Beleg je `evidence/slice-fundament-importregeln.md`.
- **Folge-Slices:** keine neuen. Vor dem ersten Code von ARC-004 ist zu klären, ob der Dienst ARC-006 direkt aufruft.
- **Risiken aus §6:** eines weiter offen im Register, eines entfallen.
- **Belege:** Reports `2026-12-31-slice-fundament-importregeln`, `-r2`, `-r3` und `-verifikation` unter
  `docs/reviews/`.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Vorgelagert — Sub-Area-Wahl prüfen:** `harness/conventions.md` führt genau eine Sub-Area, den Default für das
gesamte Repo. Dieser Slice legt keine weitere an.

**Vorgelagert — offene Beobachtungen sichten:** Register durchgegangen. Die Einträge
`BEO-GES/bootstrap-verwirft-repo-anpassungen` und `BEO-GES/paketmanager-hebt-werkzeug-an` betreffen jeden Slice,
der das Inventar oder die Pin-Liste ändert.

**Modus:** alle berührten Sub-Areas GF.
