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
  `.claude/worktrees/`, auch Testdateien.

**Voraussetzung am Host:** golangci-lint in der Version aus `golangci-lint.mk`, mit Go
aus dem Quellmodul `github.com/golangci/golangci-lint/v2` gebaut. Das fertige Archiv der
Veröffentlichung nennt keine Prüfsumme des Quellmoduls und wird abgewiesen. Eine höhere
Go-Sprachversion in `go.mod`, etwa 1.28, verlangt ein damit gebautes Programm. Eine neue
letzte Stelle verlangt das nicht.

## Unterdrückung im Quelltext

Verboten sind alle Direktiven, die golangci-lint oder seine Linter auswerten: `nolint`,
`revive:disable`, `gocyclo:ignore`, `gocognit:ignore`, `iface:ignore`, `lint:ignore`,
`permit:` und `@contextcheck`, auch mit Begründung. Verboten ist auch `//line`, weil es
den Dateinamen für die Ausnahmen umschreibt. Eine Ausnahme steht in `.golangci.yml`
unter `exclusions.rules` und beginnt mit `# Why:`.

**Erzeugter Go-Code** mit der Kennzeichnung `Code generated … DO NOT EDIT.` oder
`Created by cgo - DO NOT EDIT` ist ein Befund, weil mehrere Linter solche Dateien
übergehen, etwa `revive`, `unused` und `staticcheck`. Das Repo enthält keinen.

Die Suche liest Text. Dieselben Zeichen in einer Zeichenkette sind ebenfalls ein Befund.

## Grenze — was das Grün nicht abdeckt

1. **Verändertes Programm.** golangci-lint nennt seine Prüfsumme selbst. Ein absichtlich
   verändertes Programm fällt nicht auf.
2. **Dateien, die Go beim Bauen übergeht.** Der Linter liest nur Pakete aus `./...` für
   die Plattform des Laufs. Dateien mit anderem Build-Tag und Verzeichnisse mit führendem
   Punkt oder Unterstrich sowie `testdata` prüft nur die Suche nach Direktiven.
   Dasselbe gilt für Pakete, die eine `ignore`-Zeile in `go.mod` ausnimmt.
3. **Dateien mit `import "C"` oder `//go:linkname`.** `unused` meldet darin nicht jede
   ungenutzte Funktion.
4. **Begründung der Ausnahmen.** Ob eine Regel unter `exclusions.rules` ein `# Why:`
   trägt und ob es zutrifft, prüft das Review.
5. **Übereinstimmung mit der Entscheidung.** Eine gelockerte Schwelle in `.golangci.yml`
   meldet kein Gate.
6. **Umwege zur Ausgabe.** Verboten sind die genannten Namen aus `fmt` und `os`, auch bei
   umbenanntem Import. Andere Wege zu denselben Strömen, etwa `os.NewFile`, prüft das Review.
   Beispielfunktionen in Testdateien dürfen `fmt.Println` verwenden.
7. **Entwurf als Ganzes.** Die Linter melden Anzeichen, etwa Größe und Verzweigung.

## Ausgabe und Ausgänge

| Exit | Bedeutung |
|---|---|
| 0 | Kein Befund |
| 1 | Befund, je Fall mit Datei, Zeile und Regel, oder abweichende Prüfsumme |
| 2 | `.golangci.yml` fehlt oder passt nicht zum Schema, der Pin ist fehlerhaft, eine Go-Datei ist unlesbar oder golangci-lint ist mit einer zu alten Go-Sprachversion gebaut |
| sonst | Ausgang von golangci-lint |

`make` meldet jeden Ausgang ungleich null als eigenen Fehler.

## Bindung

[ADR-0005](../../docs/plan/adr/0005-solid-nahes-lint-profil.md) ·
[ADR-0007](../../docs/plan/adr/0007-installierter-linter.md) · `SPEC-115` · `LH-QA-06`
