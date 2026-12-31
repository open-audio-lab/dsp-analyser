# Slice slice-fundament-linter: Lint-Profil als Gate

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
[ADR-0005](../../adr/0005-solid-nahes-lint-profil.md), [ADR-0004](../../adr/0004-pruefung-der-sollwerte.md),
[ADR-0007](../../adr/0007-installierter-linter.md)

**Berührte Spec-Stellen:** SPEC-112 und SPEC-115 (Spezifikation §7) ·
[Architektur §2, Hexagonale Architektur](../../../../spec/architecture.md#hexagonale-architektur)

**Verantwortlich:** Dietmar Burkard mit Claude, Zweig `main`

**Autor:** Dietmar Burkard (Entwurf mit Claude). **Datum:** 2026-12-31.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein Verstoß gegen das vereinbarte Lint-Profil oder eine Ausnahme im Quelltext färbt `make gates` rot.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Vertragstests für Ports und Module — entstehen nach [ADR-0005](../../adr/0005-solid-nahes-lint-profil.md) mit
  dem ersten Adapter eines Driven Ports und dem ersten Analysemodul.
- Andere Schwellen oder Linter — das Profil ist in [ADR-0005](../../adr/0005-solid-nahes-lint-profil.md)
  entschieden, eine höhere Schwelle für alle Dateien braucht eine Folge-ADR.
- Prüfung der Svelte- und TypeScript-Quellen — golangci-lint liest nur Go, die Prüfregeln der Oberfläche nennt
  [ADR-0006](../../adr/0006-technik-der-web-oberflaeche.md).

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [x] Das installierte golangci-lint ist nach [ADR-0007](../../adr/0007-installierter-linter.md) mit Version und
  Prüfsumme des Quellmoduls gepinnt und wird mit Prüfform `exakt` verglichen. Bei einer anderen Version oder Prüfsumme
  startet der Lauf nicht.
- [x] `.golangci.yml` entspricht [ADR-0005](../../adr/0005-solid-nahes-lint-profil.md), das Schema der gepinnten
  Version nimmt es an, das Lint-Target läuft als Gate.
- [x] Eine Textsuche meldet jede Direktive `//nolint` und die eigenen Direktiven der Linter. Die Gegenversuche aus
  [ADR-0005](../../adr/0005-solid-nahes-lint-profil.md), die ohne Port und Modul möglich sind, werden rot.

### Abnahme und Closure

- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: `AGENTS.md` §3.2, `harness/README.md` §Sensors, eine Seite unter `harness/sensors/` und die
  Werkzeugtabelle in `spec/specification.md` §7.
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
| `.golangci.yml` | neu | Profil nach [ADR-0005](../../adr/0005-solid-nahes-lint-profil.md) |
| `golangci-lint.mk` | neu | Version und Prüfsumme des Quellmoduls als Pin-Stelle neben `d-check.mk` |
| `tools/harness/lint.sh` | neu | Herkunft, Direktiven und Schema prüfen, dann den Linter starten |
| `repo.mk`, Inventar und Pin-Liste | update | Targets, Gate und Zeile mit Prüfform `exakt` |
| Testcode aus den vorigen Slices | update | Befunde des Profils beheben |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-fundament-geruest` liegt in `done/`. Läuft dieser Slice vor
`slice-fundament-importregeln`, bringt er die Ergänzung von `PATH` mit.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Herkunftsprüfung und Profil lassen sich nicht in einer Sitzung
  prüfen.
- `in-progress` → `open` (blockiert): Das installierte golangci-lint ist mit einer älteren
  Go-Sprachversion gebaut, als `go.mod` sie nennt.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Liefer-Punkte erfüllt, Gegenversuche im Review-Report, `make gates` auf `main` grün. Der Lerneintrag steht in
§7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- golangci-lint nennt die Prüfsumme seines Quellmoduls selbst. Ein absichtlich verändertes Programm fällt nicht
  auf —
  **Ausgang:** weiter offen, `BEO-GES/linter-nennt-pruefsumme-selbst`
- Ein Linter des Profils kann in der gepinnten Version umbenannt oder entfallen sein —
  **Ausgang:** entfallen, alle 29 Linter bestehen in 2.15.0, ein unbekannter Name färbt den Lauf rot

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

- **Was hat funktioniert:** Alle 29 Linter melden einen Verstoß. Mit anderer Version oder Prüfsumme startet der
  Linter nicht. Der Lauf braucht kein Netz.
- **Was ging anders als geplant:** Das neueste Archiv ist mit Go 1.27.4 gebaut. Statt des Archivs dient das
  installierte Programm nach [ADR-0007](../../adr/0007-installierter-linter.md). Eine leere Freigabeliste sperrte
  keine fremden Module. Review und Verifikation fanden Kommentare, die Befunde ohne `//nolint` unterdrücken. Erzeugter
  Go-Code ist deshalb ein Befund.
- **Steering-Loop-Eintrag:** Sensor geschärft: Zu einem neuen Gate gehört eine Probe, was es still abschaltet, nicht
  nur, was es meldet. Der Eintrag ist gezählt, nicht verkörpert.
- **Beobachtungs-Register (`../observations/`):** `BEO-GES/pruefung-laesst-umwege-offen` neu mit Belegen aus zwei
  Slices, `BEO-GES/linter-nennt-pruefsumme-selbst` neu.
- **Folge-Slices:** keine neuen. Die Einträge im Profil für Modulvertrag und Vertragstests kommen mit deren Code.
- **Risiken aus §6:** eines weiter offen im Register, eines entfallen.
- **Belege:** Reports `2026-12-31-slice-fundament-linter`, `-r2`, `-verifikation` und `-verifikation-r2` unter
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
