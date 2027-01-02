package full_test

import (
	"os"
	"reflect"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/adapters/driven/medien"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/lauf"
)

// TestReferenzdatei folgt SPEC-050: Die fremd erzeugte Datei ergibt dasselbe wie ihre direkt übergebenen Samples,
// deren Sollwerte TestReferenzauftrag hält.
func TestReferenzdatei(t *testing.T) {
	const pfad = "testdata/referenz.wav"

	if angaben, err := os.Stat(pfad); err != nil || angaben.Size() != 2094 {
		t.Fatalf("%+v, %v", angaben, err)
	}

	stand, ist := missQuelle(t, medien.Dateien{}, pfad, 1025)
	if stand != (lauf.Stand{Phase: lauf.Beendet, Position: 1025, Ende: ergebnis.Vollstaendig}) {
		t.Errorf("Stand %+v", stand)
	}

	if soll := missReferenz(t, 1025); !reflect.DeepEqual(soll, ist) {
		t.Errorf("Soll %+v, Ist %+v", soll, ist)
	}
}
