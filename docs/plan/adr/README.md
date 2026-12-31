# ADR-Index — Modularer DSP-Analyser

Quelle der Wahrheit sind die ADR-Dateien. Dieser Index ist eine abgeleitete Übersicht.

| ID | Titel | Status | Bezug |
|---|---|---|---|
| [0001](0001-schichten-und-go-pakete.md) | Schichten als Go-Pakete in einem Modul | Accepted (2026-12-30) | `LH-RB-01`, `LH-FA-08`, `LH-QA-06` |
| [0002](0002-trennung-von-core-und-full.md) | Trennung von Core und Full über zwei Verdrahtungen | Accepted (2026-12-30) | `LH-RB-04`, `LH-RB-01` |
| [0003](0003-wiederholbare-berechnung.md) | Wiederholbare Berechnung bei paralleler Ausführung | Accepted (2026-12-31) | `LH-QA-05`, `LH-QA-30`, `LH-RB-02` |
| [0004](0004-pruefung-der-sollwerte.md) | Eigenes Gate für die Sollwerte der Umgebung | Accepted (2026-12-30) | `LH-RB-02`, `LH-QA-11` |
| [0005](0005-solid-nahes-lint-profil.md) | SOLID-nahes Lint-Profil für den Go-Code | Accepted (2026-12-30) | `LH-QA-06`, `LH-FA-03`, `LH-RB-01`, `LH-RB-02` |
| [0006](0006-technik-der-web-oberflaeche.md) | Web-Oberfläche mit Svelte, TypeScript und Vite | Accepted | `LH-FA-156`, `LH-FA-157`, `LH-QA-13`, `LH-RB-02`, `LH-RB-03` |
| [0007](0007-installierter-linter.md) | golangci-lint als installiertes Werkzeug des Hosts | Accepted (2026-12-31) | `LH-RB-02`, `LH-QA-06` |
| [0008](0008-pnpm-als-paketmanager.md) | pnpm als Paketmanager der Web-Oberfläche | Accepted (2026-12-31) | `LH-RB-02`, `LH-FA-156` |
| [0009](0009-automatischer-browsertest.md) | Automatischer Browsertest mit Playwright | Accepted (2026-12-31) | `LH-FA-156`, `LH-QA-13`, `LH-QA-75`, `LH-RB-02` |

## Konventionen

- ADRs sind nach `Accepted` **immutable** (siehe Baseline-Regelwerk `modul-04-adrs.md`).
- Schärfungen entstehen als neue ADR mit `Supersedes` und der Kennung der Vorgängerin.
- Bei `Accepted`: diesen Index aktualisieren (Status, Datum).
- Jede ADR deklariert im `**Schärft:**`-Feld *aufwärts*, welche Spec-Stelle
  sie verbindlich macht (Baseline-Regelwerk `grundlagen-referenz-richtung.md` §Referenz-Richtung (SDP)) —
  als Kennung (`SPEC-*`, `ARC-*`, `LH-FA-*.<Buchstabe>`), ersatzweise als
  Abschnitt, wo die Sektion keine Kennungen vergibt.
  Prozess-ADRs ohne Spec-Stratum tragen `—`; die ADR eines Gates, dessen
  Werkzeug festlegt, was es prüft, schärft dessen Spec-Stelle.
