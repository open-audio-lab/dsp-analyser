# ADR-0007: golangci-lint als installiertes Werkzeug des Hosts

**Status:** Accepted

**Datum:** 2026-12-31

**Autor:** Dietmar Burkard (Entwurf mit Claude)

**Supersedes:** [ADR-0005](0005-solid-nahes-lint-profil.md), nur den Absatz „Ausführung“ und die Bedingung zur
Go-Version unter „Konsequenzen“. Profil, Schwellen, Ausnahmen und Vertragstests gelten unverändert weiter.

**Bezug:** [`LH-RB-02`](../../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build),
[`LH-QA-06`](../../../spec/lastenheft.md#lh-qa-06--wartbarkeit),
[ADR-0004](0004-pruefung-der-sollwerte.md), [ADR-0005](0005-solid-nahes-lint-profil.md)

**Schärft:** [`LH-RB-02`](../../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build)

**Regeln:** Baseline-Regelwerk `modul-04-adrs.md` §Ziel-Form: ADR (MADR).

---

## Kontext

[ADR-0005](0005-solid-nahes-lint-profil.md) lässt golangci-lint aus dem Archiv der Veröffentlichung holen und
verlangt, dass es mindestens mit der Go-Version aus `go.mod` gebaut ist. Das Repo pinnt Go 1.27.5. Das neueste Archiv
(2.16.0) ist mit Go 1.27.4 gebaut und erfüllt diesen Wortlaut nicht. golangci-lint selbst vergleicht nur die
Sprachversion, also 1.27. Eine neue letzte Stelle von Go verlangt deshalb keinen neuen Bau.

Auf dem Entwicklungsrechner ist golangci-lint 2.15.0 installiert, aus dem Quellmodul mit Go 1.27.5 gebaut. Go selbst
ist dort ebenfalls installiert und wird nur verglichen.

## Entscheidung

Wir wählen **das am Host installierte golangci-lint und prüfen vor jedem Lauf seine Herkunft**.

- golangci-lint gehört wie Go zu den Voraussetzungen des Hosts. Das Repo installiert es nicht und findet es über
  `PATH`.
- Die Version steht mit der Prüfform `exakt` im Umgebungsinventar und in der Liste der Pin-Stellen nach
  [ADR-0004](0004-pruefung-der-sollwerte.md). Version und Prüfsumme des Quellmoduls stehen in einer eigenen Datei neben
  `d-check.mk`.
- Das Lint-Target vergleicht zusätzlich die Prüfsumme des Quellmoduls, die das Programm ausgibt, mit dem Pin. Eine
  Abweichung ist ein Befund, der Lauf startet dann nicht.
- golangci-lint ist mit derselben oder einer neueren Go-Sprachversion gebaut, als `go.mod` sie nennt. Das prüft das
  Programm selbst und bricht sonst ab.
- Die erste Version ist 2.15.0.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — Archiv 2.16.0, gleiche Sprachversion genügt | Prüfsumme über die ausgeführte Datei, Bezug über ein Target | eigenes Bezugsskript mit Prüfsumme je Architektur, zweites golangci-lint neben dem installierten |
| B — Auf ein passendes Archiv warten | [ADR-0005](0005-solid-nahes-lint-profil.md) bleibt vollständig gültig | Termin unbekannt, Go-Code bleibt bis dahin ohne Linter |
| **C — Installiertes Programm mit geprüfter Herkunft** | ist vorhanden, kein Bezugsskript, gleicher Weg wie bei Go | jeder Rechner braucht ein aus dem Quellmodul gebautes Programm, die Prüfung stützt sich auf Angaben des Programms |

## Konsequenzen

- Positiv: Eine neue letzte Stelle von Go lässt golangci-lint unverändert.
- Positiv: Jede Architektur kommt mit derselben Prüfsumme aus, weil sie für den Quellstand gilt.
- Negativ: Das Programm nennt seine Prüfsumme selbst. Die Prüfung erkennt eine andere Version oder einen anderen
  Quellstand, aber kein absichtlich verändertes Programm.
- Negativ: Das Archiv der Veröffentlichung nennt keine Prüfsumme des Quellmoduls und wird deshalb abgewiesen.
- Negativ: Eine höhere Go-Sprachversion in `go.mod`, etwa 1.28, verlangt ein damit gebautes golangci-lint.
- Folgepflicht: README und `AGENTS.md` nennen golangci-lint als Voraussetzung des Hosts.

## Fitness Function (falls maschinell prüfbar)

| Tooling | Regel | Make-Target |
|---|---|---|
| `make pin-check` | Die installierte Version entspricht Inventar und Pin-Stelle. | besteht, Zeile für golangci-lint entsteht mit dem Lint-Target |
| Lint-Target | Die Prüfsumme des Quellmoduls entspricht dem Pin. | besteht nicht, entsteht mit dem Lint-Profil |

**Erprobung** vom 2026-12-31 in einer Kopie des Repos mit einem verkürzten Profil:

| Fall | Ergebnis |
|---|---|
| Installiertes 2.15.0, gebaut mit Go 1.27.5 | läuft, meldet Befunde |
| Seine Prüfsumme `h1:w94zf8HAYI7hm3164kwKsvZRuqXvY+YxeFoTbu1OLg8=` gegen `sum.golang.org` | stimmt überein |
| Archiv 2.16.0, gebaut mit Go 1.27.4 | läuft ebenfalls, bricht erst bei `go 1.28.0` in `go.mod` ab |

## Re-Evaluierungs-Trigger

- Eine CI oder ein zweiter Entwicklungsrechner braucht golangci-lint ohne eigenen Bau.
- golangci-lint gibt die Prüfsumme des Quellmoduls nicht mehr aus.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-31 | Proposed | — |
| 2026-12-31 | Accepted | — |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
Spätere Korrekturen oder Schärfungen entstehen als neue ADR mit
`Supersedes` (Baseline-Regelwerk `modul-04-adrs.md`
§Hard Rule für Accepted-ADRs).
