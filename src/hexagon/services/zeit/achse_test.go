package zeit_test

import (
	"errors"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/umwandlung"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/zeit"
)

// TestTeile hält Länge und Beginn der Ausschnitte. Prüfen allein verschiebt die Position nicht.
func TestTeile(t *testing.T) {
	ort := audio.Ort{Strom: "s", Abschnitt: "0", Start: 100, Rate: 48_000}

	achse, err := zeit.NeueAchse(modul.Eingang{Rate: 48_000, Kanaele: 1}, ort)
	if err != nil {
		t.Fatal(err)
	}

	block, err := umwandlung.NeuerBlock(
		audio.Kopf{Ort: ort, Kanaele: []string{"M"}, Quelle: audio.Zeitbezug{Quellrate: 48_000}},
		[][]float64{{0, 1, 2, 3, 4, 5, 6, 7, 8, 9}},
	)
	if err != nil {
		t.Fatal(err)
	}

	for _, fall := range []struct {
		ab, frames int
		hoechstens int64
	}{{0, 4, 4}, {4, 1, 1}, {5, 5, 6}} {
		for range 2 {
			if offen, err := achse.Teile(block, fall.ab, 0); err != nil || offen.Frames() != 10-fall.ab {
				t.Fatalf("ohne Grenze ab %d: %v", fall.ab, err)
			}
		}

		teil, err := achse.Teile(block, fall.ab, fall.hoechstens)
		if err != nil {
			t.Fatal(err)
		}

		if teil.Frames() != fall.frames || teil.Ort().Start != 100+int64(fall.ab) || teil.Kanal(0)[0] != float32(fall.ab) {
			t.Errorf("ab %d: %d Frames ab %d mit %v", fall.ab, teil.Frames(), teil.Ort().Start, teil.Kanal(0))
		}

		achse.Weiter(teil)
	}

	if achse.Position() != 110 {
		t.Errorf("Position %d", achse.Position())
	}

	if _, err := achse.Teile(block, 0, 0); !errors.As(err, new(audio.Eingabefehler)) {
		t.Errorf("verbrauchter Block: %v", err)
	}
}

// TestUeberspringe setzt die Position hinter eine anschließende Lücke. Jede andere lässt sie stehen.
func TestUeberspringe(t *testing.T) {
	ort := audio.Ort{Strom: "s", Abschnitt: "0", Start: 100, Rate: 48_000}

	achse, err := zeit.NeueAchse(modul.Eingang{Rate: 48_000, Kanaele: 1}, ort)
	if err != nil {
		t.Fatal(err)
	}

	anschliessend, err := audio.NeueLuecke(ort, 20)
	if err != nil {
		t.Fatal(err)
	}

	if err := achse.Ueberspringe(anschliessend); err != nil || achse.Position() != 120 {
		t.Errorf("Position %d, %v", achse.Position(), err)
	}

	for _, luecke := range []audio.Luecke{anschliessend, {}} {
		if err := achse.Ueberspringe(luecke); !errors.As(err, new(audio.Eingabefehler)) || achse.Position() != 120 {
			t.Errorf("%+v: Position %d, %v", luecke, achse.Position(), err)
		}
	}
}
