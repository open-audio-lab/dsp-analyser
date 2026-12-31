package operatoren_test

import (
	"math"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/operatoren"
)

func nah(ist, soll, grenze float64) bool { return math.Abs(ist-soll) <= grenze }

// TestPegel enthält die Rechenprobe aus LH-FA-04.a.
func TestPegel(t *testing.T) {
	for name, fall := range map[string]struct {
		werte      []float64
		rms, spitz float64
	}{
		"Rechenprobe": {[]float64{-1, 0, 1, 0}, math.Sqrt2 / 2, 1},
		"Stille":      {[]float64{0, 0, 0}, 0, 0},
		"ein Wert":    {[]float64{-0.25}, 0.25, 0.25},
		"negativ":     {[]float64{0.5, -3}, math.Sqrt(4.625), 3},
	} {
		t.Run(name, func(t *testing.T) {
			if ist := operatoren.Effektivwert(fall.werte); !nah(ist, fall.rms, 1e-15) {
				t.Errorf("Effektivwert: Soll %v, Ist %v", fall.rms, ist)
			}

			if ist := operatoren.Spitzenwert(fall.werte); ist != fall.spitz {
				t.Errorf("Spitzenwert: Soll %v, Ist %v", fall.spitz, ist)
			}
		})
	}
}

func TestLeeresIntervall(t *testing.T) {
	if ist := operatoren.Effektivwert(nil); !math.IsNaN(ist) {
		t.Errorf("Effektivwert: Ist %v", ist)
	}

	if ist := operatoren.Spitzenwert(nil); ist != 0 {
		t.Errorf("Spitzenwert: Ist %v", ist)
	}
}

func TestDezibel(t *testing.T) {
	for amplitude, soll := range map[float64]float64{1: 0, 10: 20, 0.1: -20, math.Sqrt2 / 2: -3.010299956639812} {
		if ist := operatoren.Dezibel(amplitude); !nah(ist, soll, 1e-13) {
			t.Errorf("%v: Soll %v, Ist %v", amplitude, soll, ist)
		}
	}
}
