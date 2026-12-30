# ADR-0002: Trennung von Core und Full über zwei Verdrahtungen

**Status:** Proposed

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

Wir wählen **zwei Verdrahtungen mit je einem eigenen Einstiegspunkt**.

- `src/bootstrap/core` verdrahtet den Kern mit den Adaptern, die Core benötigt.
- `src/bootstrap/full` verwendet die Verdrahtung von Core und ergänzt die Adapter des Full-Umfangs.
- Core importiert Full nicht und erreicht auch über Zwischenpakete keinen Adapter des Full-Umfangs.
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

- Positiv: Ein neuer Adapter des Full-Umfangs ändert Core nicht.
- Positiv: Beide Varianten lassen sich im selben Arbeitsbaum ohne Umschalten prüfen.
- Negativ: `go.mod` führt die Fremdabhängigkeiten beider Varianten. Core bindet die von Full nicht ein, sie
  erscheinen aber in der gemeinsamen Liste.
- Negativ: Tests des gemeinsamen Umfangs laufen je Variante.
- Folgepflicht: Der erste Produktcode bringt die Verdrahtung von Core samt Prüfung mit. Die Verdrahtung von
  Full entsteht mit dem ersten Adapter ihres Umfangs.

## Fitness Function (falls maschinell prüfbar)

| Tooling | Regel | Make-Target |
|---|---|---|
| Go-Compiler mit `CGO_ENABLED=0` | Core baut, seine Tests bestehen. | besteht nicht, entsteht mit dem ersten Produktcode |
| Auswertung von `go list -deps` mit `CGO_ENABLED=1` | Die Abhängigkeiten von Core enthalten außerhalb der Standardbibliothek kein Paket mit CGO-Dateien und kein Paket des Full-Umfangs. | besteht nicht, entsteht mit dem ersten Produktcode |

Die zweite Prüfung läuft mit eingeschaltetem CGO, weil Go Dateien mit CGO sonst übergeht und die Abhängigkeit
unbemerkt bliebe.

## Re-Evaluierungs-Trigger

- Eine dritte Variante wird gefordert.
- Eine Fremdabhängigkeit von Full verhindert den Bau oder die Lizenzfreigabe von Core.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-30 | Proposed | — |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
Spätere Korrekturen oder Schärfungen entstehen als neue ADR mit
`Supersedes` (Baseline-Regelwerk `modul-04-adrs.md`
§Hard Rule für Accepted-ADRs).
