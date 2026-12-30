# ADR-0002: Trennung von Core und Full über zwei Verdrahtungen

**Status:** Accepted

**Datum:** 2026-12-30

**Autor:** Dietmar Burkard (Entwurf mit Claude)

**Bezug:** [`LH-RB-04`](../../../spec/lastenheft.md#lh-rb-04--build-varianten),
[`LH-RB-01`](../../../spec/lastenheft.md#lh-rb-01--programmiersprache),
[ADR-0001](0001-schichten-und-go-pakete.md)

**Schärft:** [`SPEC-023`](../../../spec/specification.md#spec-023--adapter-und-betriebsprofile),
[`ARC-012`](../../../spec/architecture.md#1-komponenten-übersicht)

**Regeln:** Baseline-Regelwerk `modul-04-adrs.md` §Ziel-Form: ADR (MADR).

---

## Kontext

Das Lastenheft legt fest, was Core und Full enthalten und dass Core ohne CGO und ohne Python-Laufzeit baubar
ist. Offen ist, wodurch sich die Varianten im Code unterscheiden.

Nach der Architektur verdrahtet ausschließlich ARC-012 konkrete Adapter. Go bindet nur Pakete ein, die vom
Einstiegspunkt aus erreichbar sind. Was eine Verdrahtung nicht importiert, fehlt damit auch im Programm.

## Entscheidung

Wir wählen **zwei Verdrahtungen mit je einem eigenen Startprogramm**.

- `src/bootstrap/core` ist ein importierbares Paket und verdrahtet den Kern mit den Adaptern von Core.
- `src/bootstrap/full` ist ein importierbares Paket, verwendet die Verdrahtung von Core und ergänzt die
  Adapter des Full-Umfangs.
- Die Startprogramme liegen als `package main` in `src/bootstrap/core/cmd/dsp-analyser` und
  `src/bootstrap/full/cmd/dsp-analyser`. Jedes importiert genau die Verdrahtung seiner Variante.
- Eine Erlaubnisliste nennt die Adapterpakete und Fremdmodule, die Core erreichen darf. Was dort nicht steht,
  gehört zum Full-Umfang. Ein neuer Adapter ist damit bis zur ausdrücklichen Aufnahme Full.
- Core importiert Full nicht und erreicht auch über Zwischenpakete nichts außerhalb der Erlaubnisliste.
- Beide Programme heißen `dsp-analyser`. Das Angebot an Modulen und Fähigkeiten weist die Variante aus.
- Build-Tags unterscheiden Zielplattformen, nicht die Varianten.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — Nur ein Programm mit vollem Umfang | keine doppelte Verdrahtung | verletzt `LH-RB-04`, sobald ein Adapter CGO benötigt |
| B — Build-Tags | ein Einstiegspunkt, Auswahl beim Build | Variantenwissen verteilt sich über viele Dateien, Werkzeuge sehen je Lauf nur eine Tag-Kombination |
| **C — Zwei Verdrahtungen** | der Unterschied steht an einer Stelle und ist am Importgraphen prüfbar | zwei Einstiegspunkte sind zu pflegen und zu testen |
| D — Getrennte Go-Module | auch die Fremdabhängigkeiten sind je Variante getrennt | Versionierung zwischen den Modulen, widerspricht dem einen Modul aus [ADR-0001](0001-schichten-und-go-pakete.md) |

## Konsequenzen

- Positiv: Ein neuer Adapter des Full-Umfangs ändert weder den Code noch die Importe von Core.
- Positiv: Beide Varianten lassen sich im selben Arbeitsbaum ohne Umschalten prüfen.
- Negativ: `go.mod` gilt für beide Varianten. Go wählt je Fremdmodul eine Version für den gesamten Build. Eine
  Abhängigkeit von Full kann daher die Version eines Moduls anheben, das auch Core verwendet. Bei jeder
  Änderung an `go.mod` laufen deshalb auch die Tests von Core.
- Negativ: Tests des gemeinsamen Umfangs laufen je Variante.
- Folgepflicht: Der erste Produktcode bringt die Verdrahtung von Core samt Prüfung mit. Die Verdrahtung von
  Full entsteht mit dem ersten Adapter ihres Umfangs.

## Fitness Function (falls maschinell prüfbar)

| Tooling | Regel | Make-Target |
|---|---|---|
| Go-Compiler mit `CGO_ENABLED=0` | Core baut, seine Tests bestehen. | besteht nicht, entsteht mit dem ersten Produktcode |
| Auswertung von `go list -deps` | Alle Adapterpakete und Fremdmodule, die das Startprogramm von Core erreicht, stehen in der Erlaubnisliste. Kein Paket außerhalb der Standardbibliothek enthält CGO-Dateien. | besteht nicht, entsteht mit dem ersten Produktcode |
| Auswertung von `go list -deps` und Typprüfung mit `go/types` | Kein Paket außerhalb der Standardbibliothek, das Core erreicht, importiert `os/exec` oder `plugin` oder verwendet `os.StartProcess`, `syscall.StartProcess`, `syscall.ForkExec` oder `syscall.Exec`. | besteht nicht, entsteht mit dem ersten Produktcode |

Beide Auswertungen laufen je Zielplattform mit `CGO_ENABLED=0` und mit `CGO_ENABLED=1`, ein Befund in einem Lauf
genügt. Ohne CGO entspricht der Graph dem gebauten Programm. Mit CGO werden auch Dateien sichtbar, die Go sonst
übergeht. Prozessstarts über rohe Systemaufrufe oder Assembler erfasst die Prüfung nicht, dafür bleibt das
Review bei jeder Aufnahme in die Erlaubnisliste zuständig.

## Re-Evaluierungs-Trigger

- Eine dritte Variante wird gefordert.
- Eine Fremdabhängigkeit von Full verhindert den Bau oder die Lizenzfreigabe von Core.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-30 | Proposed | — |
| 2026-12-30 | Accepted | — |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
Spätere Korrekturen oder Schärfungen entstehen als neue ADR mit
`Supersedes` (Baseline-Regelwerk `modul-04-adrs.md`
§Hard Rule für Accepted-ADRs).
