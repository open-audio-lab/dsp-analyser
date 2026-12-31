# Slice slice-fundament-geruest: Go-Gerüst mit gepinntem Go

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [wave-fundament](../wave-fundament.md)

**Bezug:** [`LH-RB-01`](../../../../spec/lastenheft.md#lh-rb-01--programmiersprache),
[`LH-RB-02`](../../../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build),
[ADR-0001](../../adr/0001-schichten-und-go-pakete.md), [ADR-0004](../../adr/0004-pruefung-der-sollwerte.md)

**Berührte Spec-Stellen:** SPEC-112 und SPEC-113 (Spezifikation §7)

**Verantwortlich:** Dietmar Burkard mit Claude, Zweig `slice-fundament-geruest`

**Autor:** Dietmar Burkard (Entwurf mit Claude). **Datum:** 2026-12-31.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein Entwickler baut und testet das Go-Modul über `make` mit genau der gepinnten Go-Version.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Produktcode — die angenommenen ADRs verlangen Importregeln, Lint-Profil und Core-Prüfung mit dem ersten
  Produktcode. Dieser Slice enthält deshalb nur Testcode.
- Importregeln und Linter — übernehmen `slice-fundament-importregeln` und `slice-fundament-linter`.
- Pins nativer Bibliotheken — kommen nach [ADR-0004](../../adr/0004-pruefung-der-sollwerte.md) mit dem Adapter,
  der sie verwendet.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [x] Go ist nach [ADR-0004](../../adr/0004-pruefung-der-sollwerte.md) gepinnt: Version in `go.mod`, Zeile im
  Inventar mit Prüfform `exakt`, Zeile in der Pin-Liste.
- [x] Eine Erprobung an der echten Installation belegt, dass Go nicht umschaltet: Nennt `go.mod` eine andere
  Version, bleibt es bei der installierten, lädt nichts nach, und `make pin-check` wird rot.
- [x] Targets für Build und Tests laufen in `make gates`. Ein Go-Test vergleicht die laufende Go-Version mit
  `go.mod`. Ein absichtlich fehlschlagender Test färbt den Lauf rot.

### Abnahme und Closure

- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: `AGENTS.md` §3.1, `harness/README.md` (§Sensors und die Aussagen zum Stand der
  Implementierung), `harness/sensors/environment-check.md`, `harness/sensors/pin-check.md`, `README.md`,
  `README.de.md` und die Werkzeugtabelle in `spec/specification.md` §7.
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
| `go.mod` | neu | Ein Modul im Wurzelverzeichnis nach [ADR-0001](../../adr/0001-schichten-und-go-pakete.md), Modulpfad gleich der Adresse des Repos, Go-Version als Pin-Stelle |
| `tools/harness/environment-inventory.txt`, `tools/harness/pin-sources.txt` | update | Go-Zeile nach [ADR-0004](../../adr/0004-pruefung-der-sollwerte.md) |
| `repo.mk` | update | Targets für Build und Tests, Aufnahme in `GATE_CHECKS` |
| Testdatei unter `src/bootstrap` | neu | Laufende Go-Version gegen `go.mod`, Nachweis zu [`LH-RB-02`](../../../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build) |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): Die Startbedingung der Welle ist erfüllt.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Die Erprobung verlangt Änderungen an mehr als Pin,
  Targets und Test.
- `in-progress` → `open` (blockiert): `make environment-check` oder `make pin-check` kann Go nicht vergleichen,
  ohne dass ein generiertes Skript geändert wird.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Liefer-Punkte erfüllt, Erprobung im Review-Report, `make gates` auf `main` grün. Der Lerneintrag steht in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Go stammt auf dem Entwicklungsrechner aus einem Paketmanager. Dessen Aktualisierung hebt Go an und färbt die
  Gates rot, bis Pin oder Installation nachgezogen ist —
  **Ausgang:** weiter offen, `BEO-GES/paketmanager-hebt-werkzeug-an`
- Ein erneuter Lauf des Bootstraps schreibt den Basissatz des Inventars neu und kann die Go-Zeile verlieren —
  **Ausgang:** weiter offen, `BEO-GES/bootstrap-verwirft-repo-anpassungen`
- Ein Modul, das nur Testcode enthält, kann beim Bauen eine Warnung oder einen Fehler liefern. Das Build-Target
  muss damit umgehen —
  **Ausgang:** entfallen, der Build läuft ohne Meldung und endet mit 0
- Das Beobachtungs-Register verlangt ein Sub-Area-Kürzel, `harness/conventions.md` führt keines. Vor der ersten
  Beobachtung ist es festzulegen —
  **Ausgang:** entfallen, `harness/conventions.md` führt das Kürzel `GES`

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

- **Was hat funktioniert:** Pin, Inventar und Test decken sich. Go schaltete in keinem Fall um und lud nichts nach.
- **Was ging anders als geplant:** `make build` allein lief zuerst auch mit einer falschen Go-Version durch. Das
  Review fand es. Build und Tests hängen seitdem von beiden Umgebungsprüfungen ab.
- **Steering-Loop-Eintrag:** Sensor geschärft: Ein Target, das ein gepinntes Werkzeug ausführt, startet erst nach
  `make environment-check` und `make pin-check`, auch beim Einzelaufruf. Der Eintrag ist gezählt, nicht verkörpert.
- **Beobachtungs-Register (`../observations/`):** `BEO-GES/bootstrap-verwirft-repo-anpassungen` und
  `BEO-GES/paketmanager-hebt-werkzeug-an` neu angelegt, Beleg je `evidence/slice-fundament-geruest.md`.
- **Folge-Slices:** keine neuen. Der Build mit `CGO_ENABLED=0` gehört zu `slice-fundament-core`.
- **Risiken aus §6:** zwei weiter offen im Register, zwei entfallen.
- **Belege:** Reports `2026-12-31-slice-fundament-geruest`, `-r2` und `-verifikation` unter `docs/reviews/`.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Vorgelagert — Sub-Area-Wahl prüfen:** `harness/conventions.md` führt genau eine Sub-Area, den Default für das
gesamte Repo. Dieser Slice legt keine weitere an.

**Vorgelagert — offene Beobachtungen sichten:** Register durchgegangen, keine Treffer. Die Ablage trägt nur ihre
`README.md`.

**Modus:** alle berührten Sub-Areas GF.
