package planung_test

import (
	"slices"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/planung"
)

// attrappe ist ein Modul, das nur sein Profil kennt.
type attrappe struct {
	modul.Modul

	kennung string
}

func (a attrappe) Profil() modul.Profil {
	return modul.Profil{Kennung: a.kennung, Parameter: []modul.Parameter{{Schluessel: "p", Vorgabe: 1}}}
}

func kennungen(angebot *planung.Angebot) []string {
	var k []string
	for _, profil := range angebot.Profile() {
		k = append(k, profil.Kennung)
	}

	return k
}

func TestFesteReihenfolge(t *testing.T) {
	a, b, c := attrappe{kennung: "a"}, attrappe{kennung: "b"}, attrappe{kennung: "c"}

	for _, module := range [][]modul.Modul{{a, b, c}, {c, b, a}, {b, c, a}} {
		angebot, err := planung.NeuesAngebot(module...)
		if err != nil {
			t.Fatal(err)
		}

		if ist := kennungen(angebot); !slices.Equal(ist, []string{"a", "b", "c"}) {
			t.Errorf("Ist %v", ist)
		}
	}
}

func TestRueckgabeGehoertDemAufrufer(t *testing.T) {
	angebot, err := planung.NeuesAngebot(attrappe{kennung: "a"})
	if err != nil {
		t.Fatal(err)
	}

	profile := angebot.Profile()
	profile[0].Kennung = "fremd"
	profile[0].Parameter[0].Vorgabe = 9

	if ist := angebot.Profile()[0]; ist.Kennung != "a" || ist.Parameter[0].Vorgabe != 1 {
		t.Errorf("Ist %+v", ist)
	}
}

func TestLeeresAngebot(t *testing.T) {
	angebot, err := planung.NeuesAngebot()
	if err != nil || len(angebot.Profile()) != 0 {
		t.Errorf("Ist %v, Fehler %v", angebot, err)
	}
}

func TestUngueltigeKennungen(t *testing.T) {
	for name, module := range map[string][]modul.Modul{
		"doppelt": {attrappe{kennung: "a"}, attrappe{kennung: "b"}, attrappe{kennung: "a"}},
		"leer":    {attrappe{kennung: "a"}, attrappe{}},
	} {
		if angebot, err := planung.NeuesAngebot(module...); err == nil {
			t.Errorf("%s: angenommen als %v", name, kennungen(angebot))
		}
	}
}
