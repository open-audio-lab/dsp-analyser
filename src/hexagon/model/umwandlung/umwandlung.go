// Package umwandlung überträgt Samples zwischen Float32 im Audioblock und float64 im Kern (ADR-0003).
// Gerundet wird einmal, beim Schreiben in den Block. Ein Kanalindex folgt audio.Block.Kanal.
// Es gehört nicht zur öffentlichen API (ADR-0001).
//
// KOPPLUNG: Jeden nach außen sichtbaren Namen führt angebot in src/bootstrap/zahlenformat_test.go.
package umwandlung

import (
	"fmt"
	"math"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
)

// Anhaengen hängt die Samples eines Kanals mit den Indizes [von,bis) an ziel an und liefert das
// Ergebnis wie append. Jeder Wert bleibt genau erhalten. Indizes gelten wie bei einem Slice.
func Anhaengen(ziel []float64, block *audio.Block, kanal, von, bis int) []float64 {
	for _, wert := range block.Kanal(kanal)[von:bis] {
		ziel = append(ziel, float64(wert))
	}

	return ziel
}

// NeuerBlock legt einen Block mit eigenem Speicher an und rundet die Werte je Kanal auf Float32. Es
// gelten die Prüfungen von audio.NeuerBlock, auch für Werte, die gerundet nicht endlich sind.
func NeuerBlock(kopf audio.Kopf, werte [][]float64) (*audio.Block, error) {
	samples := make([][]float32, len(werte))
	for i, kanal := range werte {
		samples[i] = make([]float32, len(kanal))
		for j, wert := range kanal {
			samples[i][j] = float32(wert)
		}
	}

	return audio.NeuerBlock(kopf, samples)
}

// Schreiben rundet die Werte auf Float32 und ersetzt damit einen Kanal des Blocks. Bei falscher Länge
// oder einem Wert, der gerundet nicht endlich ist, bleibt der Block unverändert, und der Fehler ist ein
// audio.Eingabefehler.
func Schreiben(block *audio.Block, kanal int, werte []float64) error {
	puffer := block.Kanal(kanal)
	if len(werte) != len(puffer) {
		return audio.Eingabefehler{
			Kanal: audio.OhneKanal,
			Grund: fmt.Sprintf("%d Werte passen nicht zu %d Frames", len(werte), len(puffer)),
		}
	}

	for i, wert := range werte {
		if w := float64(float32(wert)); math.IsNaN(w) || math.IsInf(w, 0) {
			return audio.Eingabefehler{
				Kanal: kanal, Frame: block.Kopf().Start + int64(i), Grund: "Wert ist in Float32 nicht endlich",
			}
		}
	}

	for i, wert := range werte {
		puffer[i] = float32(wert)
	}

	return nil
}
