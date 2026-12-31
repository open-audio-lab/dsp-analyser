// Package umwandlung überträgt Samples zwischen Float32 im Audioblock und float64 im Kern (ADR-0003).
// Gerundet wird einmal, beim Schreiben in den Block.
package umwandlung

import (
	"fmt"
	"math"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
)

// Anhaengen hängt die Samples eines Kanals an ziel an und liefert das Ergebnis wie append. Jeder Wert
// bleibt genau erhalten.
func Anhaengen(ziel []float64, block *audio.Block, kanal int) []float64 {
	for _, wert := range block.Kanal(kanal) {
		ziel = append(ziel, float64(wert))
	}

	return ziel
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
