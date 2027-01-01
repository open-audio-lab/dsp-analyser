package full_test

import (
	"os"
	"path/filepath"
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

// TestLeereDatei folgt SPEC-050: Ein leerer Datenbereich ergibt nur den Abschluss [0,0).
func TestLeereDatei(t *testing.T) {
	inhalt, err := os.ReadFile("testdata/referenz.wav")
	if err != nil {
		t.Fatal(err)
	}

	leer := inhalt[:44]
	copy(leer[4:], []byte{36, 0, 0, 0})
	copy(leer[40:], []byte{0, 0, 0, 0})

	pfad := filepath.Join(t.TempDir(), "leer.wav")
	if err := os.WriteFile(pfad, leer, 0o600); err != nil {
		t.Fatal(err)
	}

	stand, ist := missQuelle(t, medien.Dateien{}, pfad, 0)
	if stand.Ende != ergebnis.Vollstaendig || len(ist) != 1 || ist[0].Art != ergebnis.ArtAbschluss ||
		ist[0].Start != 0 || ist[0].Ende != 0 || ist[0].Abschluss != ergebnis.Vollstaendig {
		t.Errorf("Stand %+v, %+v", stand, ist)
	}
}
