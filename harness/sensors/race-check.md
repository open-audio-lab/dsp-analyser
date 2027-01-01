# `make race-check` — sucht Datenrennen in Paketen mit gleichzeitigen Zugriffen

## Vertrag

Rot heißt: Der Race Detector von Go meldet beim Testlauf ein Datenrennen, ein Test schlägt fehl, oder die Liste in
`tools/harness/race-check.sh` passt nicht zum Code. Vorher laufen
[`make environment-check`](environment-check.md) und [`make pin-check`](pin-check.md), auch beim Einzelaufruf.

Festlegung: `SPEC-123` in [`spec/specification.md`](../../spec/specification.md) §7.
Gebundene Anforderung: `LH-QA-05`.

## Umfang

Geprüft werden die Tests von `src/hexagon/services/steuerung`, `src/adapters/driven/speicher` und
`src/adapters/driving/web`.

Ein Befund ist auch:

- ein Paket unter `src/`, dessen Code `sync` oder `sync/atomic` importiert und das nicht in der Liste steht
- eine Datei mit solchem Import, die der Lauf übergeht, etwa wegen `//go:build !race`, `!cgo` oder einer Endung wie
  `_arm64.go`
- eine Zeile zu einem Paket, das beides nicht importiert
- ein geprüftes Paket ohne Testfunktion oder mit einer anderen Go-Datei, die der Lauf übergeht

**Voraussetzung am Host:** `gcc`, weil der Race Detector CGO braucht. Die gebauten Programme entstehen weiter ohne CGO.

## Grenze — was das Grün nicht abdeckt

1. **Nicht ausgeführte Wege.** Der Race Detector sieht nur Zugriffe, die im Testlauf vorkommen. Ein Rennen, das kein
   Test auslöst, bleibt ohne Befund.
2. **Gleichzeitigkeit ohne `sync`.** Ein Paket, das nur Kanäle oder die `go`-Anweisung verwendet oder ein fremdes
   Paket für Sperren nutzt, meldet das Skript nicht. Die Aufnahme in die Liste prüft das Review.
3. **Übersprungene Tests.** Ein Test, der sich im Lauf selbst überspringt, ist kein Befund.
4. **Richtige Reihenfolge.** Zugriffe mit Sperre in falscher Reihenfolge sind kein Datenrennen. Das prüfen eigene
   Tests.
5. **arm64.** Die Tests laufen auf der Plattform des Hosts. Eine Datei mit `sync` nur für arm64 oder nur ohne CGO
   bleibt deshalb rot, auch in einem eingetragenen Paket: Der Lauf kann sie nicht prüfen. Wer eine solche Datei braucht,
   erweitert zuerst die Prüfung.
6. **Textsuche.** Dateien, die der Lauf übergeht, liest das Skript nur als Text. Rot ist dort auch die bloße
   Zeichenkette `"sync"`, unbemerkt bleibt ein Importpfad mit Escape-Zeichen.

## Ausgabe und Ausgänge

| Exit | Bedeutung |
|---|---|
| 0 | Kein Datenrennen, alle Tests bestehen, die Liste passt |
| ungleich 0 | Datenrennen, fehlgeschlagener Test oder Befund zur Liste, je Fall mit Meldung |

## Bindung

`SPEC-123` · `LH-QA-05` · seit slice-pegel-lauf
