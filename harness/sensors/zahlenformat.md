# Zahlenformat und Wiederholbarkeit in `make test`, `make core-check` und `make full-check`

## Vertrag

Rot heißt: Der Kern rechnet in Float32, speichert Float32 in Feldern oder Paketvariablen außerhalb
des Audioblocks, enthält Assembler, native Dateien oder eine Datei, die kein Lauf prüft, richtet
sich nach der Kernzahl, eine Go-Datei importiert ein Zufallspaket, oder ein gebautes Programm nennt
andere Bauangaben als festgelegt.

Festlegung: `SPEC-113`, `SPEC-116` und `SPEC-118` in
[`spec/specification.md`](../../spec/specification.md) §7. Gebundene Anforderung: `LH-QA-05`.

## Typprüfung in `make test`

`src/bootstrap/zahlenformat_test.go` ermittelt die Typen aller Pakete unter `src/hexagon`, je
Lauf für amd64 und arm64 mit und ohne CGO. Ein Befund in einem Lauf genügt. Float32 steht hier
für `float32` und `complex64` samt benannten Typen und Typparametern, die einen davon zulassen.

- **Kern außer `src/hexagon/model/umwandlung`:** Rechenoperation in Float32, Umwandlung dorthin,
  Verwendung von `math.Float32frombits`. Vergleiche sind zulässig.
- **Umwandlung:** Nach außen sichtbar sind genau die Namen und Signaturen, die `angebot` im Test
  führt. Einziges Ziel in Float32 ist der Block.
- **Kern außer `src/hexagon/model/audio`:** kein Feld und keine Paketvariable mit Float32,
  ausgenommen `audio.Block`.
- **Dienste:** kein Ausdruck und keine Variable mit Float32 im Typ, ausgenommen `audio.Block`. Der
  Zugriff auf seine Puffer ist ein Befund. Einen neuen Block legt ein Dienst über die Umwandlung an.
- **Kern außer Auftragssteuerung, Zeitaufbereitung und `src/hexagon/model/audio`:** kein Feld und
  keine Paketvariable, die einen Block enthält. In Ports sind Felder zulässig, Paketvariablen nicht.
  Hält ein Dienst einen Porttyp mit Block im Feld, ist das ein Befund im Dienst.
- **Kern:** kein `runtime.NumCPU` und kein `runtime.GOMAXPROCS`, auch nicht als Funktionswert. Keine
  Direktive `go:linkname` oder `go:cgo_…`, kein Import von `os/exec` oder `plugin`, kein Prozessstart
  über `os` oder `syscall`, kein Assembler, keine nativen Dateien.
- **Vollständigkeit:** Jede Go-Datei unter `src/hexagon` außer Tests gehört zu einem Paket, das
  mindestens ein Lauf prüft. Pakete unter `testdata` und Dateien für andere Systeme sind Befunde.

Derselbe Test weist `math/rand` und `math/rand/v2` in jeder Go-Datei des Repos ab, auch in Tests.

`src/bootstrap/zahlenprobe_test.go` verlangt Befunde an kleinen Modulen mit eingebauten Verstößen
und keinen Befund an zulässigem Code.

**Neues Paket mit Ausnahme:** Seed-Ableitung und Zerlegung nach
[ADR-0003](../../docs/plan/adr/0003-wiederholbare-berechnung.md) bekommen ihre Ausnahme im Test
zusammen mit dem Paket.

## Bauangaben in `make core-check` und `make full-check`

`tools/harness/programm-check.sh` liest aus jedem gebauten Programm Go-Version, Betriebssystem,
Architektur und Grundstufe, `GOAMD64=v1` oder `GOARM64=v8.0`. Es wertet die Datei unter `bin/`
aus, nicht die Umgebung des Baus.

`make full-check` verlangt zusätzlich in jedem Full-Programm den Commit, auf dem das Repo steht
(`SPEC-118`).

## Grenze — was das Grün nicht abdeckt

1. **Testdateien.** Die Typprüfung liest keine Tests, sie dürfen in Float32 rechnen.
2. **Reflexion, `unsafe` und Rechnen in der Standardbibliothek oder fremden Modulen.** Ein Float32,
   das so entsteht, fällt nur in den Diensten auf, sobald es dort als Ausdruck erscheint. Fremde
   Module lässt nur die Liste in [`make lint`](lint.md) zu.
3. **Konstanten.** Eine Zahl, die Go ohne Schreibweise `float32(…)` rundet, ist kein Befund, etwa
   bei einer Zuweisung oder einem Vergleich im Modell.
4. **Blöcke und Float32 in lokalen Variablen, hinter Schnittstellen wie `any` und in Funktionen, die
   sie einschließen.** Ob ein Dienst einen Block so über die Übergabe hinaus hält oder das Modell
   Float32 so aufbewahrt, prüft das Review.
5. **Adapter und Verdrahtung.** Für sie gelten nur die Importregel und die Bauangaben.
6. **Weitere Wege zur Kernzahl**, etwa über Systemaufrufe oder Dateien unter `/proc`.
7. **Rechnen innerhalb der Umwandlung.** Das Paket darf in Float32 rechnen, geprüft ist nur sein
   Angebot. Zwischenschritte prüft das Review.
8. **Uhrzeit, `crypto/rand` und `hash/maphash` als Zufallsquelle.** Die Importregel kennt nur
   `math/rand` und `math/rand/v2`.
9. **Zusammengesetzte Typbedingungen in Diensten.** Schließt erst eine zweite Zeile der Bedingung
   Float32 aus, meldet die Prüfung den Typparameter trotzdem. Eine engere Bedingung vermeidet das.
   `cmp.Ordered` lässt Float32 zu und ist deshalb in Feldern und beim Rechnen ein Befund, in Diensten
   schon als Bedingung eines eigenen Typparameters.
10. **Aufruf von `programm-check.sh`.** Entfällt er in `full-check.sh` oder `core-check.sh`, meldet
    das kein Gate.
11. **Prozessstart über rohe Systemaufrufe und über andere Pakete der Standardbibliothek**, etwa
    `net/http/cgi`.
12. **Gleiche Ergebnisse eines Auftrags.** Die Regeln schließen Ursachen für Abweichungen aus. Den
    Vergleich bei `GOMAXPROCS` 1, 3 und 4 gibt es für das Pegelmodul und für den Referenzauftrag mit
    diesem einen Modul, nicht für Aufträge mit paralleler Berechnung.
13. **Commit im Full-Programm.** Ohne git-Repo, in einem Repo ohne Commit und ohne das Programm
    `git` entfällt die Prüfung ohne Meldung, der Lauf bleibt grün. Für Core gibt es sie nicht.

## Bindung

[ADR-0003](../../docs/plan/adr/0003-wiederholbare-berechnung.md) · `SPEC-113` · `LH-QA-05`
