# Harness

---

## Purpose

Dieser Harness verbindet bestehende Spezifikationen, ADRs,
Planning-Dokumente und Gates. Er ist **kein Ersatz** für `spec/` oder
`docs/`, sondern ein **Einstiegspunkt** für Menschen und AI-Code-Agenten.

Wenn diese Datei einer kanonischen Quelle widerspricht, **gewinnt die
kanonische Quelle**, und diese Datei wird angepasst.

Strukturregeln (Verzeichniskonvention, ID-Schemata, Modus-Deklarationen
pro Sub-Area, Zusatzklassen für Sensors-Bindung) sowie Adaptionen ggü.
der adoptierten Baseline leben in [`conventions.md`](conventions.md).
Diese Datei dupliziert sie nicht.

## Source precedence

| Rang | Datei | Charakter |
|---|---|---|
| 1 | [`spec/lastenheft.md`](../spec/lastenheft.md) | vertraglich abnahmebindend |
| 2 | [`spec/specification.md`](../spec/specification.md) | technisch fortschreibbar |
| 3 | [`spec/architecture.md`](../spec/architecture.md) | Komponenten/Sequenzen, meilensteinfrei |
| 4 | [`docs/plan/adr/`](../docs/plan/adr/) | Architekturentscheidungen |
| 5 | [`docs/plan/planning/in-progress/roadmap.md`](../docs/plan/planning/in-progress/roadmap.md) | Wellen-Sequenz |
| 6 | `docs/user/*` *(falls vorhanden)* | Operations, Quality, Releasing | <!-- d-check:ignore (Verzeichnis optional; entlinkt, da im frischen Repo selten vorhanden) -->
| 7 | [`README.md`](../README.md) (englisch), [`README.de.md`](../README.de.md) (deutsch) | Projekt-Überblick |
| 8 | [`AGENTS.md`](../AGENTS.md) | Agent-Briefing |
| 9 | diese Datei | Harness-Einstieg |

> Die Ränge 1–3 sind die **drei Spec-Straten** — Vertrag, Technik, Sicht —,
> und alle drei sind obligatorisch (Baseline-Regelwerk
> `grundlagen-referenz-richtung.md` §Spec-Straten). **Adaption ist die
> Zwei-Straten-Form, nicht die Drei-Straten-Form**: Wer Rang 2 streicht,
> deklariert das als `MR-<NNN>` in [`conventions.md`](conventions.md) und
> nummeriert neu (dann acht Ränge).

## Guides (Feedforward-Quellen)

| Quelle | Inhalt |
|---|---|
| [`spec/lastenheft.md`](../spec/lastenheft.md) | Anforderungen, IDs, Akzeptanzkriterien |
| [`spec/specification.md`](../spec/specification.md) | technische Details, Defaults |
| [`spec/architecture.md`](../spec/architecture.md) | Komponenten, Schichten, Constraints |
| [`docs/plan/adr/`](../docs/plan/adr/) | Architekturentscheidungen |
| [`docs/plan/planning/`](../docs/plan/planning/) | Slice-Pläne und Roadmap |
| [`AGENTS.md`](../AGENTS.md) | Hard Rules, Source Precedence, Workflow |
| [`conventions.md`](conventions.md) | repo-lokale Strukturregeln, Adaptions-Block (`MR-*`), Modus-Deklarationen |
| `.harness/skills/reviewer.md` | Reviewer-Skill: HIGH-Liste, Kategorien-Regeln, Negativbefund-Pflicht, Output-Schema (Modul 10) — nächste Rolle nach Schritt 8 des Minimal Agent Workflow, nicht Teil der Implementer-Eingabe |
| `.harness/baseline/<tag>/regelwerk/` (vendored; `README.md` = Index) | adoptiertes Betriebsregelwerk in Agenten-Kurzform — **präsente nachschlagbare Vertiefung**, pro Entscheidung abschnittsweise (siehe [`AGENTS.md`](../AGENTS.md) §1); derivativ, Stand/Tag siehe [`conventions.md`](conventions.md) §Baseline |
| `.harness/baseline/<tag>/templates/` (vendored, parallel) | Referenz-Form der Skelette, auf die das Regelwerk mit `../templates/…` als „Ziel-Form" verweist (netzlos, weil parallel zu `regelwerk/`); Vorlagen zum Kopieren-und-Ausfüllen |

## Sensors (Feedback-Gates)

| Target | Vertrag | Bindung |
|---|---|---|
| `make gates` | Umgebung, Baseline, Doku-Referenzen, Importregeln, Build, Tests, Core ohne CGO, Full, Lint-Profil und Web-Oberfläche samt Browsertest, danach der Gate-Nachweis | — |
| [`make pin-check`](sensors/pin-check.md) | Sollwerte der Umgebung stimmen mit Pin-Stelle und Ist überein, Protokoll mit Soll und Ist | `LH-QA-78`, [ADR-0004](../docs/plan/adr/0004-pruefung-der-sollwerte.md) |
| `make build` | Alle Go-Pakete lassen sich mit der gepinnten Go-Version übersetzen. Pakete, die nur Tests enthalten, übersetzt erst `make test` | `LH-RB-01` |
| `make test` | Alle Go-Tests bestehen, darunter Go-Version, Importe, [Umfang von Core](sensors/core-check.md), [Zahlenformat](sensors/zahlenformat.md) und [Web-Dateien](sensors/web-check.md) | `LH-RB-02`, `LH-RB-04`, `LH-QA-05`, `LH-QA-06`, `LH-FA-156`, [ADR-0006](../docs/plan/adr/0006-technik-der-web-oberflaeche.md) |
| [`make core-check`](sensors/core-check.md) | Core baut ohne CGO für Linux amd64 und arm64, seine Tests bestehen ohne CGO, die Programme nennen [Go-Version und Grundstufe](sensors/zahlenformat.md) | [ADR-0002](../docs/plan/adr/0002-trennung-von-core-und-full.md) |
| `make full-check` | Full baut für Linux amd64 und arm64, seine Tests bestehen, die Programme nennen [Go-Version und Grundstufe](sensors/zahlenformat.md) und, in einem Repo gebaut, den Commit. Auf arm64 laufen keine Tests | `LH-RB-04`, `LH-FA-156` |
| [`make race-check`](sensors/race-check.md) | Die Tests der Pakete mit gleichzeitigen Zugriffen laufen ohne Datenrennen, und jedes Paket mit `sync` ist eingeordnet | `LH-QA-05` |
| [`make arch-check`](sensors/arch-check.md) | Jeder Import im Projekt entspricht einer Kante aus Architektur §2, jede Go-Datei liegt in einer Schicht | [ADR-0001](../docs/plan/adr/0001-schichten-und-go-pakete.md) |
| [`make lint`](sensors/lint.md) | Der Go-Code hat keinen Befund nach `.golangci.yml`, kein Kommentar unterdrückt Befunde, golangci-lint stammt aus dem gepinnten Quellstand | [ADR-0005](../docs/plan/adr/0005-solid-nahes-lint-profil.md), [ADR-0007](../docs/plan/adr/0007-installierter-linter.md) |
| [`make web-check`](sensors/web-check.md) | Quellen der Web-Oberfläche ohne ausgeschlossene Namen, Typfehler und Warnungen, Komponententests bestehen | [ADR-0006](../docs/plan/adr/0006-technik-der-web-oberflaeche.md), [ADR-0008](../docs/plan/adr/0008-pnpm-als-paketmanager.md) |
| [`make web-bundle-check`](sensors/web-check.md) | Ein neuer Bau ergibt genau das eingecheckte Bündel | [ADR-0006](../docs/plan/adr/0006-technik-der-web-oberflaeche.md), [ADR-0008](../docs/plan/adr/0008-pnpm-als-paketmanager.md) |
| [`make browser-check`](sensors/browser-check.md) | Die Web-Oberfläche des gebauten Full-Programms besteht die Fallliste in Chromium und Firefox bei zwei Breiten ohne externes Netz | [ADR-0009](../docs/plan/adr/0009-automatischer-browsertest.md) |

**Werkzeuge — genannt, weil der Lauf sie braucht, aber kein Gate:**

| Target | Tut was | Bindung |
|---|---|---|
| `make docs-check` | prüft Doku-Referenzen (d-check) als Einzellauf; in den Gates läuft dieselbe Prüfung als `docs-check-host` | kein Gate |
| `make acheck-fetch` | holt a-check ohne Docker nach `.harness/state/bin/` und prüft es gegen den Digest in `a-check.mk`, braucht Netz | kein Gate |
| `make wav-fuzz` | sucht Abstürze des WAV-Lesers in zufällig veränderten Dateien, Dauer über `WAV_FUZZ_TIME` (30 s). In den Gates prüft `make test` jedes einzeln veränderte Byte kleiner Dateien | kein Gate |
| `make web-install` | installiert die Pakete der Web-Oberfläche genau nach Lockfile, braucht Netz | kein Gate |
| `make web-lock` | erzeugt das Lockfile oder passt es an `package.json` an, braucht Netz | kein Gate |
| `make browser-fetch` | holt die Browser des Browsertests und prüft sie gegen die Prüfsummen in `web.mk`, braucht Netz | kein Gate |
| `make web-bundle` | baut die Web-Oberfläche in das eingecheckte Bündel | kein Gate |

`make environment-check` ist in diesem Repo ein Gate: Das Fragment stellt es als
ersten Check in die Kette von `make gates`. Die Werkzeugtabelle führt es noch als
„kein Gate“. Gebunden ist es an `LH-QA-78`. Grenze und Ausgänge:
[`sensors/environment-check.md`](sensors/environment-check.md).

Weitere Gates und die Werkzeuge ohne Gate-Rolle stehen im Teil der
Werkzeug-Fragmente, den diese Sektion unten verlinkt.

**Aktueller Lauf-Status:** lokal `make gates`; eine CI besteht nicht.
**Rote Gates:** keine Ausnahme vereinbart, `docs/plan/carveouts/` führt keinen Eintrag.
**Nicht behauptet:** Coverage für Go-Code.

**Targets der Werkzeug-Fragmente:** [`mk/ai-harness-init.md`](mk/ai-harness-init.md)
— der Teil dieses Index, den `ai-harness-init` bei jedem Lauf neu schreibt;
was das Repo über eines dieser Targets entscheidet, steht in dieser Zeile.

## Traceability rules

- PRs/Commits **müssen** mindestens eine `LH-*`- oder `ADR-*`-ID nennen.
- Neue oder geänderte Anforderungen brauchen einen Beleg: Test, Gate, Demo oder ADR.
- Neue ADRs müssen im ADR-Index ergänzt werden.
- Änderungen an Planning-Dokumenten müssen die Lifecycle-Regeln beachten
  (open → next → in-progress → done; reine `git mv`-Commits siehe AGENTS.md §3.3).

## Safety and scope boundaries

- Der Produktcode umfasst den Rahmen der Kommandozeile und den lokalen Webzugang mit der Ansicht
  „Sitzung öffnen“ und den Ansichten „Einrichten“, „Analyse“ und „Ergebnisse“. Sie messen den Pegel einer
  WAV-Datei mit den Vorgaben des Moduls und zeigen Verlauf und Messwerte. Den Verlauf fragt die Seite
  regelmäßig ab. Parameterwahl, Ereignisstrom, Abbruch, Kurven und Export gibt es nicht. Die Datei liegt bis
  zum Ende der Messung in einem privaten Auftragsbereich im Cache-Verzeichnis des Nutzers.
  Zahlenwerte im Lastenheft sind Abnahmeziele, keine gemessenen Leistungen.
- Analyse und Ergebnisbereitstellung funktionieren ohne Netz und ohne
  Cloud-Dienst (`LH-RB-03`).
- Das Original bleibt unverändert, Bearbeitung erzeugt separate Ergebnisse.
- Unsicherheit wird ausgewiesen. Eine Hypothese gilt nicht als Messung.
- Der Prototyp unter `docs/ui/` ist kein Nachweis für ein Abnahmekriterium.
- Normbezogene Messungen sind keine externe Zertifizierung.

## Minimal agent workflow

1. Diese Datei lesen.
2. Relevante kanonische Quelle lesen.
3. Betroffene IDs identifizieren.
4. Kleinste Änderung planen.
5. Engsten nützlichen Sensor laufen lassen.
6. Repo-weiten Gate-Lauf vor Handoff (`make gates`).
7. Doku/Indizes aktualisieren, falls ein öffentlicher Vertrag berührt.
8. Ausgeführte Sensors und verbleibende Risiken berichten.

Dieser Workflow deckt ausschließlich die Implementer-Rolle ab. Schritt 8
ist der Rollenwechsel, kein Abschluss: Bericht → Handoff an Reviewer
(`.harness/skills/reviewer.md`, siehe §Guides) → Verifier. Kein
Self-Review — anderer Kontext findet andere Findings, derselbe Kontext
dieselben blinden Flecken (Baseline-Regelwerk `modul-08-agentenrollen.md`).

## Leseordnung

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-harness-dateien.md`
§harness/README.md als Einstiegspunkt — die Menschen-Hälfte des Einstiegs:
drei bis fünf **geordnete** Zeiger, was ein neuer Mensch zuerst liest und was
bei Bedarf; eine Leseordnung, die alles nennt, ist keine.

1. [`README.de.md`](../README.de.md) — Zweck und Ist-Stand.
2. [`AGENTS.md`](../AGENTS.md) §3 — harte Regeln.
3. [`spec/lastenheft.md`](../spec/lastenheft.md) §1 und §3 — Umfang und Anforderungen.
4. Bei Bedarf [`spec/specification.md`](../spec/specification.md) — Lesewege je Aufgabe am Dateianfang.
5. Bei Bedarf [`conventions.md`](conventions.md) — Kennungen und Strukturregeln.
