# `make core-check` — baut und testet Core ohne CGO

## Vertrag

Rot heißt: Das Startprogramm von Core lässt sich mit `CGO_ENABLED=0` für Linux
amd64 oder arm64 nicht bauen, ein gebautes Programm nennt nicht die gepinnte
Go-Version oder die Grundstufe seiner Architektur
([`zahlenformat.md`](zahlenformat.md)), oder ein Test der Pakete, die es erreicht,
schlägt ohne CGO fehl. Vorher laufen [`make environment-check`](environment-check.md) und
[`make pin-check`](pin-check.md), auch beim Einzelaufruf.

Welche Pakete Core erreichen darf, prüft `make test` mit
`src/bootstrap/coreumfang_test.go`. Erst beide Targets zusammen decken die Trennung
von Core und Full ab.

Festlegung: `SPEC-116` in [`spec/specification.md`](../../spec/specification.md) §7.
Gebundene Anforderung: `LH-RB-04`.

## Umfang von Core in `make test`

Der Test wertet `go list -deps` und die Typen der erreichten Pakete aus, je Lauf für
amd64 und arm64 mit und ohne CGO. Ein Befund in einem Lauf genügt. Er meldet:

- einen Adapter oder ein fremdes Modul ohne Zeile in
  `src/bootstrap/core/erlaubnisliste.txt` und eine Zeile, die Core nicht erreicht
- ein Paket unter `src/bootstrap` außer der Verdrahtung `src/bootstrap/core` und dem
  Startprogramm
- ein mit `replace` ersetztes Modul
- CGO-Dateien, C-Quellen und vorübersetzte Objekte außerhalb der Standardbibliothek
- `os/exec` und `plugin`, auch über die Standardbibliothek erreicht
- `os.StartProcess`, `syscall.StartProcess`, `syscall.ForkExec` und `syscall.Exec`,
  auch als Funktionswert, sowie die Direktiven `go:linkname` und `go:cgo_…`
- ein Paket, dessen Typen sich nicht vollständig bestimmen lassen

Das Startprogramm importiert nur seine Verdrahtung. Das gebaute Programm lädt für
beide Architekturen keine native Bibliothek (`src/bootstrap/coreprogramm_test.go`).

`src/bootstrap/coregegenprobe_test.go` verlangt Befunde an kleinen Modulen mit
eingebauten Verstößen. Ohne Gegenprobe sind die Suche nach C++-, Objective-C-, Fortran-
und SWIG-Quellen und die Prüfung der geladenen Bibliotheken.

**Neuer Adapter:** Er gehört zu Full, bis er eine Zeile in der Erlaubnisliste hat.

## Grenze — was das Grün nicht abdeckt

1. **Rohe Systemaufrufe, Assembler und Maschinencode im Speicher.** Einen Prozessstart
   auf diesem Weg prüft das Review bei jeder Aufnahme in die Erlaubnisliste. Pakete
   ohne eigene Zeile und spätere Änderungen gelisteter Pakete haben diesen Anlass nicht.
2. **Netz- und Gerätezugriff über die Standardbibliothek.** Er ist in keinem Paket von
   Core ein Befund, auch nicht in einem gelisteten Adapter. Ob er dort hingehört,
   prüft das Review.
3. **Tests auf arm64.** Dafür wird nur gebaut, die Tests laufen auf der Plattform des
   Hosts.
4. **Andere Zielplattformen und Build-Tags.** Geprüft werden Linux amd64 und arm64
   ohne zusätzliche Tags in der Grundstufe des Prozessors. `GOFLAGS`, `GOEXPERIMENT`,
   `GOAMD64`, `GOARM64`, `go.work` und die Go-Konfigurationsdatei des Aufrufers gelten
   in diesen Läufen nicht.
5. **Python-Laufzeit.** Eine eigene Suche nach Python findet nicht statt. Geprüft sind
   die oben genannten Wege zu Prozessen und nativen Bibliotheken.

## Ausgabe und Ausgänge

Die gebauten Programme liegen unter `bin/core/linux-<architektur>/dsp-analyser`, das
Verzeichnis ist nicht versioniert.

| Exit | Bedeutung |
|---|---|
| 0 | Core baut für beide Architekturen, seine Tests bestehen |
| ungleich 0 | Bau oder Test gescheitert, die Meldung von Go nennt die Stelle |

## Bindung

[ADR-0002](../../docs/plan/adr/0002-trennung-von-core-und-full.md) · `SPEC-116` · `LH-RB-04`
