// Package operatoren enthält Messgrößen und Signaloperatoren (ARC-006). Gerechnet wird in float64.
// Es gehört nicht zur öffentlichen API (ADR-0001).
package operatoren

import "math"

// Effektivwert liefert den ungewichteten RMS-Wert nach LH-FA-04.a. Für ein leeres Intervall gibt es
// keinen, das Ergebnis ist dann NaN.
func Effektivwert(werte []float64) float64 {
	summe := 0.0
	for _, wert := range werte {
		summe += wert * wert
	}

	return math.Sqrt(summe / float64(len(werte)))
}

// Spitzenwert liefert den größten Betrag, für ein leeres Intervall null.
func Spitzenwert(werte []float64) float64 {
	spitze := 0.0
	for _, wert := range werte {
		spitze = max(spitze, math.Abs(wert))
	}

	return spitze
}

// Dezibel liefert den Pegel einer Amplitude zum Bezug 1. Die Amplitude ist größer als null.
func Dezibel(amplitude float64) float64 { return 20 * math.Log10(amplitude) }
