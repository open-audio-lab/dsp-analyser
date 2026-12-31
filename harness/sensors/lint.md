# `make lint` — hält den Go-Code gegen das Lint-Profil

## Vertrag

Rot heißt: Der Go-Code verstößt gegen `.golangci.yml`, ein Kommentar im Quelltext
unterdrückt Befunde, das Profil passt nicht zum Schema, oder das installierte
golangci-lint stammt nicht aus dem gepinnten Quellstand. Vorher laufen
[`make environment-check`](environment-check.md) und
[`make pin-check`](pin-check.md), auch beim Einzelaufruf.

Festlegung: `SPEC-115` in [`spec/specification.md`](../../spec/specification.md) §7.
Gebundene Anforderung: `LH-QA-06`.

## Eingaben

- `golangci-lint` aus dem `PATH` des Hosts. Das Repo installiert es nicht.
  `golangci-lint.mk` nennt Version und Prüfsumme des Quellmoduls.
- `.golangci.yml` — Linter, Schwellen und Ausnahmen.
- Alle Go-Dateien des Repos außerhalb von `.git/`, `.harness/`, `.tmp/` und
  `.claude/worktrees/`, auch Testdateien und erzeugte Dateien.

**Voraussetzung am Host:** golangci-lint in der Version aus `golangci-lint.mk`, mit Go
aus dem Quellmodul `github.com/golangci/golangci-lint/v2` gebaut. Das fertige Archiv der
Veröffentlichung nennt keine Prüfsumme des Quellmoduls und wird abgewiesen. Eine höhere
Go-Sprachversion in `go.mod`, etwa 1.28, verlangt ein damit gebautes Programm. Eine neue
letzte Stelle verlangt das nicht.

## Unterdrückung im Quelltext

Verboten sind alle Direktiven, die golangci-lint oder seine Linter auswerten: `nolint`,
`revive:`, `gocyclo:`, `gocognit:`, `iface:`, `lint:`, `permit:` und `@contextcheck`,
auch mit Begründung. Eine Ausnahme steht in `.golangci.yml` unter `exclusions.rules` und
beginnt mit `# Why:`.

## Grenze — was das Grün nicht abdeckt

1. **Verändertes Programm.** golangci-lint nennt seine Prüfsumme selbst. Ein absichtlich
   verändertes Programm fällt nicht auf.
2. **Dateien, die Go beim Bauen übergeht.** Der Linter liest nur Pakete aus `./...` für
   die Plattform des Laufs. Dateien mit anderem Build-Tag und Verzeichnisse mit führendem
   Punkt oder Unterstrich sowie `testdata` prüft nur die Suche nach Direktiven.
3. **Begründung der Ausnahmen.** Ob eine Regel unter `exclusions.rules` ein `# Why:`
   trägt und ob es zutrifft, prüft das Review.
4. **Übereinstimmung mit der Entscheidung.** Eine gelockerte Schwelle in `.golangci.yml`
   meldet kein Gate.
5. **Entwurf als Ganzes.** Die Linter melden Anzeichen, etwa Größe und Verzweigung.

## Ausgabe und Ausgänge

| Exit | Bedeutung |
|---|---|
| 0 | Kein Befund |
| 1 | Befund, je Fall mit Datei, Zeile und Regel, oder abweichende Prüfsumme |
| 2 | `.golangci.yml` fehlt oder passt nicht zum Schema, oder der Pin ist fehlerhaft |
| sonst | Ausgang von golangci-lint, etwa 3 bei einer zu alten Go-Sprachversion |

`make` meldet jeden Ausgang ungleich null als eigenen Fehler.

## Bindung

[ADR-0005](../../docs/plan/adr/0005-solid-nahes-lint-profil.md) ·
[ADR-0007](../../docs/plan/adr/0007-installierter-linter.md) · `SPEC-115` · `LH-QA-06`
