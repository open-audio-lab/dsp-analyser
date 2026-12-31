# Slice slice-fundament-core: Startprogramm von Core mit geprüftem Umfang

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
[`LH-RB-04`](../../../../spec/lastenheft.md#lh-rb-04--build-varianten),
[ADR-0001](../../adr/0001-schichten-und-go-pakete.md), [ADR-0002](../../adr/0002-trennung-von-core-und-full.md)

**Berührte Spec-Stellen:** [`SPEC-022`](../../../../spec/specification.md#spec-022--bibliothek-und-cli) ·
[`SPEC-023`](../../../../spec/specification.md#spec-023--adapter-und-betriebsprofile) ·
[`SPEC-052`](../../../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port) ·
ARC-002 und ARC-012 (Architektur §1) ·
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

**Ziel:** Core lässt sich als eigenes Programm bauen und erreicht nachweislich nur erlaubte Pakete.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Startprogramm von Full — entsteht nach [ADR-0002](../../adr/0002-trennung-von-core-und-full.md) mit dem ersten
  Adapter seines Umfangs, also in `slice-fundament-web-sitzung`.
- Dateianalyse über die CLI — braucht Dienste und Ports, die erst mit dem ersten Analysemodul entstehen.
- Prozessstarts über rohe Systemaufrufe — erfasst die Prüfung nach
  [ADR-0002](../../adr/0002-trennung-von-core-und-full.md) nicht, sie bleiben Aufgabe des Reviews.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [x] Das Startprogramm liegt am Ort aus [ADR-0002](../../adr/0002-trennung-von-core-und-full.md) und ruft nur
  Verdrahtung und CLI-Adapter auf. Bau und Tests von Core laufen mit `CGO_ENABLED=0`. Ein unbekannter Befehl
  endet mit Diagnose auf Standardfehler und Exitcode 2 nach
  [`SPEC-052`](../../../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port).
- [x] Eine Auswertung von `go list -deps` hält Core gegen die Erlaubnisliste, je Zielplattform mit und ohne CGO.
  Ein nicht gelisteter Adapter, ein nicht gelistetes Fremdmodul und ein Paket mit CGO-Datei werden gemeldet.
- [x] Die Typprüfung aus [ADR-0002](../../adr/0002-trennung-von-core-und-full.md) meldet Prozessstarts und
  Plugins im Umfang von Core. Je verbotener Verwendung gibt es eine Gegenprobe.

### Abnahme und Closure

- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: `README.md`, `README.de.md`, `harness/README.md` §Sensors, eine Seite unter
  `harness/sensors/` und die Werkzeugtabelle in `spec/specification.md` §7.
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
| `src/adapters/driving/cli` | neu | Wertet Befehle und Argumente aus (ARC-002). Die Verdrahtung übergibt die verfügbaren Befehle, damit Full weitere ergänzen kann |
| `src/bootstrap/core` | neu | Verdrahtung nach [ADR-0002](../../adr/0002-trennung-von-core-und-full.md), reicht Standardausgabe und Standardfehler an den Adapter |
| `src/bootstrap/core/cmd/dsp-analyser` | neu | Startprogramm ohne Auswertung und Fachlogik |
| Erlaubnisliste und Testdateien unter `src/bootstrap` | neu | Fitness Functions aus [ADR-0002](../../adr/0002-trennung-von-core-und-full.md). Außerhalb der Schichten würde `a-check` den Prüfcode als Paket ohne Schicht melden |
| Testdateien des Adapters | neu | Bekannter und unbekannter Befehl, Exitcodes nach [`SPEC-052`](../../../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port), Nachweis zu [`LH-RB-04`](../../../../spec/lastenheft.md#lh-rb-04--build-varianten) |
| `repo.mk` | update | Bau, Tests und Prüfung von Core |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-fundament-importregeln` und `slice-fundament-linter` liegen in
`done/`.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Abhängigkeitsprüfung und Typprüfung passen nicht in
  eine Review-Sitzung. Dann entsteht die Typprüfung als eigener Slice vor diesem, mit Beispielcode als Prüfling.
- `in-progress` → `open` (blockiert): Die Typprüfung braucht ein Fremdmodul. Dafür wäre zuerst eine ADR nötig.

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

- Core bietet noch keinen fachlichen Befehl an. Die Prüfungen müssen trotzdem an echten Paketen greifen —
  **Ausgang:** entfallen, Verstöße im CLI-Adapter und in der Verdrahtung färben die Gates rot
- Die Läufe je Zielplattform verlängern `make gates` —
  **Ausgang:** entfallen, der Lauf bleibt mit etwa 10 s kurz genug für jeden Commit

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

- **Was hat funktioniert:** Core baut ohne CGO für beide Architekturen. Nicht gelistete Adapter und Module, native
  Dateien, Prozessstarts und Plugins werden gemeldet, auch wenn sie nur für arm64 oder nur mit CGO sichtbar sind.
- **Was ging anders als geplant:** Zum Bau kam das eigene Target `make core-check`. Review und Verifikation fanden
  Umgehungen, darunter eine Direktive, die ohne CGO eine native Bibliothek einbindet. Die Prüfung meldet deshalb auch
  Direktiven und untersucht das gebaute Programm. SPEC-022 regelt jetzt die Befehlswahl.
- **Steering-Loop-Eintrag:** Sensor geschärft: Eine Zusage über ein Programm wird auch am gebauten Programm geprüft,
  nicht nur am Quelltext. Der Eintrag ist gezählt, nicht verkörpert.
- **Beobachtungs-Register (`../observations/`):** `BEO-GES/pruefung-laesst-umwege-offen` hat den dritten Beleg und
  geht in die Closure der Welle. `BEO-GES/geschlossene-ausgabe-meldet-erfolg` ist neu.
- **Folge-Slices:** keine neuen. Das Startprogramm von Full entsteht in `slice-fundament-web-sitzung`.
- **Risiken aus §6:** beide entfallen.
- **Belege:** Reports `2026-12-31-slice-fundament-core`, `-r2`, `-verifikation` und `-verifikation-r2` unter
  `docs/reviews/`. Die letzten Änderungen nach dem zweiten Review betreffen S-1 bis S-3 und F-5, geprüft durch
  `make gates` und eigene Gegenproben.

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
