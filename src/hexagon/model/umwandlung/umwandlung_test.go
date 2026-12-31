package umwandlung_test

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/umwandlung"
)

func block(t *testing.T, samples ...[]float32) *audio.Block {
	t.Helper()

	b, err := audio.NeuerBlock(audio.Kopf{
		Ort:     audio.Ort{Strom: "s", Abschnitt: "0", Start: 100, Rate: 48_000},
		Kanaele: []string{"L", "R"}[:len(samples)],
		Quelle:  audio.Zeitbezug{Quellrate: 48_000},
	}, samples)
	if err != nil {
		t.Fatal(err)
	}

	return b
}

// TestHinUndZurueck vergleicht Bitmuster, damit das Vorzeichen der Null und Werte außerhalb von
// −1 bis +1 zählen.
func TestHinUndZurueck(t *testing.T) {
	werte := []float32{
		0, float32(math.Copysign(0, -1)), 1, -1, 1.5, -20, 1.0 / 3,
		math.MaxFloat32, -math.MaxFloat32, math.SmallestNonzeroFloat32,
	}

	quelle := block(t, make([]float32, len(werte)), werte)

	kern := umwandlung.Anhaengen([]float64{7}, quelle, 1, 0, 4)
	kern = umwandlung.Anhaengen(kern, quelle, 1, 4, len(werte))

	if len(kern) != len(werte)+1 || kern[0] != 7 {
		t.Fatalf("Ist %v", kern)
	}

	ziel := block(t, make([]float32, len(werte)), make([]float32, len(werte)))
	if err := umwandlung.Schreiben(ziel, 1, kern[1:]); err != nil {
		t.Fatal(err)
	}

	for i, ist := range ziel.Kanal(1) {
		if math.Float32bits(ist) != math.Float32bits(werte[i]) {
			t.Errorf("Wert %d: Soll %v, Ist %v", i, werte[i], ist)
		}
	}

	if slices.ContainsFunc(ziel.Kanal(0), func(w float32) bool { return w != 0 }) {
		t.Errorf("Kanal 0 verändert: %v", ziel.Kanal(0))
	}
}

// TestNeuerBlock gibt beiden Kanälen dieselben Eingangswerte. Der Block hat trotzdem je Kanal
// eigenen Speicher.
func TestNeuerBlock(t *testing.T) {
	k := block(t, make([]float32, 1), make([]float32, 1)).Kopf()
	werte := []float64{1 + 0x1p-24, -20}

	b, err := umwandlung.NeuerBlock(k, [][]float64{werte, werte})
	if err != nil {
		t.Fatal(err)
	}

	if err := umwandlung.Schreiben(b, 0, []float64{7, 8}); err != nil {
		t.Fatal(err)
	}

	if ist, soll := b.Kanal(1), []float32{1, -20}; !slices.Equal(ist, soll) {
		t.Errorf("Soll %v, Ist %v", soll, ist)
	}

	_, err = umwandlung.NeuerBlock(k, [][]float64{{1, 2}, {3, 1e39}})

	var ist audio.Eingabefehler
	if !errors.As(err, &ist) || ist.Kanal != 1 || ist.Frame != 101 {
		t.Errorf("Überlauf: Ist %v", err)
	}
}

func TestSchreibenRundet(t *testing.T) {
	b := block(t, make([]float32, 2))

	// Der erste Wert liegt genau zwischen zwei Float32-Werten, der zweite knapp darüber.
	if err := umwandlung.Schreiben(b, 0, []float64{1 + 0x1p-24, 1 + 0x1p-24 + 0x1p-50}); err != nil {
		t.Fatal(err)
	}

	if ist, soll := b.Kanal(0), []float32{1, 1 + 0x1p-23}; !slices.Equal(ist, soll) {
		t.Errorf("Soll %v, Ist %v", soll, ist)
	}
}

func TestSchreibenAbgelehnt(t *testing.T) {
	for name, fall := range map[string]struct {
		werte []float64
		soll  audio.Eingabefehler
	}{
		"NaN":       {[]float64{5, math.NaN()}, audio.Eingabefehler{Kanal: 1, Frame: 101, Grund: "Wert ist in Float32 nicht endlich"}},
		"unendlich": {[]float64{math.Inf(-1), 5}, audio.Eingabefehler{Kanal: 1, Frame: 100, Grund: "Wert ist in Float32 nicht endlich"}},
		"zu groß":   {[]float64{5, 1e39}, audio.Eingabefehler{Kanal: 1, Frame: 101, Grund: "Wert ist in Float32 nicht endlich"}},
		"zu kurz":   {[]float64{5}, audio.Eingabefehler{Kanal: audio.OhneKanal, Grund: "1 Werte passen nicht zu 2 Frames"}},
		"zu lang":   {[]float64{5, 6, 7}, audio.Eingabefehler{Kanal: audio.OhneKanal, Grund: "3 Werte passen nicht zu 2 Frames"}},
	} {
		t.Run(name, func(t *testing.T) {
			b := block(t, []float32{1, 2}, []float32{3, 4})

			var ist audio.Eingabefehler
			if err := umwandlung.Schreiben(b, 1, fall.werte); !errors.As(err, &ist) || ist != fall.soll {
				t.Errorf("Soll %+v, Ist %v", fall.soll, err)
			}

			if !slices.Equal(b.Kanal(1), []float32{3, 4}) {
				t.Errorf("Block verändert: %v", b.Kanal(1))
			}
		})
	}
}
