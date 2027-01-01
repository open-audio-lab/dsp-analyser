package full_test

import (
	"errors"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/adapters/driven/speicher"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/umwandlung"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/analyse/pegel"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/planung"
)

func plane(t *testing.T, laenge, platz int64, werte map[string]float64) auftrag.Plan {
	t.Helper()

	angebot, err := planung.NeuesAngebot(pegel.Modul{})
	if err != nil {
		t.Fatal(err)
	}

	plan, err := angebot.Plane(auftrag.Auftrag{
		Quelle:        auftrag.Quellprofil{Eingang: modul.Eingang{Rate: 48_000, Kanaele: 2}, Laenge: laenge},
		Module:        []auftrag.Modulwahl{{Kennung: "level", Werte: werte}},
		Ergebnisplatz: platz,
	})
	if err != nil {
		t.Fatal(err)
	}

	return plan
}

// TestLangeAufnahme hält die Zahl aus SPEC-067: 113 352 Messungen in Stereo sind 56 676 Fenster.
func TestLangeAufnahme(t *testing.T) {
	const reicht = 56_676 * 1024

	if hinweis := plane(t, reicht, speicher.Sitzungsgrenze, nil).Hinweis; hinweis != nil {
		t.Errorf("Hinweis bis %d bei passender Länge", hinweis.Reicht)
	}

	if hinweis := plane(t, reicht+1, speicher.Sitzungsgrenze, nil).Hinweis; hinweis == nil || hinweis.Reicht != reicht {
		t.Errorf("Soll Hinweis bis %d, Ist %+v", reicht, hinweis)
	}
}

// TestHinweisStimmt misst mit Pegelmodul und Ablage: Die Länge aus dem Hinweis passt samt Abschluss, ein
// Frame mehr nicht.
func TestHinweisStimmt(t *testing.T) {
	const grenze = 20_000

	for name, werte := range map[string]map[string]float64{
		"lückenlos":   {pegel.SchluesselFenster: 8, pegel.SchluesselHop: 8},
		"Überdeckung": {pegel.SchluesselFenster: 8, pegel.SchluesselHop: 3},
		"Pausen":      {pegel.SchluesselFenster: 3, pegel.SchluesselHop: 8},
	} {
		t.Run(name, func(t *testing.T) {
			plan := plane(t, 1000, grenze, werte)
			if plan.Hinweis == nil || plan.Hinweis.Reicht < 1 {
				t.Fatalf("Ist %+v", plan.Hinweis)
			}

			if err := miss(t, plan.Module[0], int(plan.Hinweis.Reicht), grenze); err != nil {
				t.Errorf("%d Frames passen nicht: %v", plan.Hinweis.Reicht, err)
			}

			err := miss(t, plan.Module[0], int(plan.Hinweis.Reicht)+1, grenze)
			if f := new(ergebnis.Grenzfehler); !errors.As(err, f) {
				t.Errorf("%d Frames: Soll Grenzfehler, Ist %v", plan.Hinweis.Reicht+1, err)
			}
		})
	}
}

// miss führt das Modul über Stille und legt alle Ausgaben in einer leeren Ablage ab. Es liefert den
// ersten Fehler der Ablage.
func miss(t *testing.T, m auftrag.Modulplan, frames int, grenze int64) error {
	t.Helper()

	ort := audio.Ort{Strom: "s", Abschnitt: "0", Rate: 48_000}
	kopf := audio.Kopf{Ort: ort, Kanaele: []string{"L", "R"}, Quelle: audio.Zeitbezug{Quellrate: ort.Rate}}

	block, err := umwandlung.NeuerBlock(kopf, [][]float64{make([]float64, frames), make([]float64, frames)})
	if err != nil {
		t.Fatal(err)
	}

	instanz, err := m.Plan.Starten(ort)
	if err != nil {
		t.Fatal(err)
	}

	var ausgaben []modul.Ausgabe

	for ab := 0; ab < frames; {
		f, err := instanz.Verarbeiten(block, ab)
		if err != nil || f.Verbraucht < 1 {
			t.Fatalf("verbraucht %d: %v", f.Verbraucht, err)
		}

		ab += f.Verbraucht
		ausgaben = append(ausgaben, f.Ausgaben...)
	}

	rest, err := instanz.Abschliessen()
	if err != nil {
		t.Fatal(err)
	}

	ablage := speicher.NeueAblage(grenze)
	if err := ablage.Eroeffne("A", ""); err != nil {
		return err
	}

	for _, a := range append(ausgaben, rest...) {
		if err := ablage.Veroeffentliche(ergebnis.Datensatz{
			Auftrag: "A", Modul: m.Kennung, Ereignis: a.Ereignis, Art: a.Art, Abschnitt: ort.Abschnitt,
			Start: a.Start, Ende: a.Ende, Rate: ort.Rate, Kanal: a.Kanal, Ausfuehrung: ergebnis.Ausgefuehrt,
			Werte: a.Werte, Endgueltig: true,
		}); err != nil {
			return err
		}
	}

	return ablage.Veroeffentliche(ergebnis.Datensatz{Auftrag: "A", Art: ergebnis.ArtAbschluss})
}
