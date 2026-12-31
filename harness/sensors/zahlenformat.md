# Zahlenformat und Wiederholbarkeit in `make test`, `make core-check` und `make full-check`

## Vertrag

Rot heißt: Der Kern rechnet in Float32, hält Samples in Float32 außerhalb des Audioblocks,
richtet sich nach der Kernzahl, eine Go-Datei importiert ein Zufallspaket, oder ein gebautes
Programm nennt andere Bauangaben als festgelegt.

Festlegung: `SPEC-113`, `SPEC-116` und `SPEC-118` in
[`spec/specification.md`](../../spec/specification.md) §7. Gebundene Anforderung: `LH-QA-05`.

## Typprüfung in `make test`

`src/bootstrap/zahlenformat_test.go` ermittelt die Typen aller Pakete unter `src/hexagon`, je
Lauf für amd64 und arm64 mit und ohne CGO. Ein Befund in einem Lauf genügt. Float32 steht hier
für `float32` und `complex64` samt benannten Typen und Typparametern, die einen davon zulassen.

- **Kern außer `src/hexagon/model/umwandlung`:** Rechenoperation in Float32, Umwandlung dorthin,
  Verwendung von `math.Float32frombits`. Vergleiche sind zulässig.
- **Umwandlung:** kein nach außen sichtbarer Name mit Float32 im Typ. Einziges Ziel ist der Block.
- **Dienste:** kein Ausdruck, keine Variable und kein Feld mit Float32 im Typ, ausgenommen
  `audio.Block`. Der Zugriff auf seine Puffer ist ein Befund.
- **Dienste außer Auftragssteuerung und Zeitaufbereitung:** kein Feld und keine Paketvariable, die
  einen Block enthält.
- **Kern:** kein `runtime.NumCPU` und kein `runtime.GOMAXPROCS`, auch nicht als Funktionswert. Keine
  Direktive `go:linkname` oder `go:cgo_…`.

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

## Grenze — was das Grün nicht abdeckt

1. **Testdateien.** Die Typprüfung liest keine Tests, sie dürfen in Float32 rechnen.
2. **Reflexion, `unsafe` und Rechnen in der Standardbibliothek.** Ein Float32, das so entsteht,
   fällt nur in den Diensten auf, sobald es dort als Ausdruck erscheint.
3. **Konstanten.** Eine Zahl, die Go ohne Schreibweise `float32(…)` rundet, ist kein Befund, etwa
   bei einer Zuweisung oder einem Vergleich im Modell.
4. **Blöcke in lokalen Variablen, in `any` und in Funktionen, die sie einschließen.** Ob ein Dienst
   einen Block so über die Übergabe hinaus hält, prüft das Review.
5. **Adapter und Verdrahtung.** Für sie gelten nur die Importregel und die Bauangaben.
6. **Weitere Wege zur Kernzahl**, etwa über Systemaufrufe oder Dateien unter `/proc`.
7. **Gleiche Ergebnisse.** Die Regeln schließen Ursachen für Abweichungen aus. Eine Wiederholung mit
   verschiedenen Kernzahlen läuft noch in keinem Gate.

## Bindung

[ADR-0003](../../docs/plan/adr/0003-wiederholbare-berechnung.md) (`Proposed`) · `SPEC-113` · `LH-QA-05`
