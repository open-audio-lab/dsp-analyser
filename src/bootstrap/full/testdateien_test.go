package full_test

import (
	"crypto/sha256"
	"fmt"
	"math"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/adapters/driven/medien"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
)

// TestBestandDerTestdateien hält die Liste der Testdateien. Die Beschreibung nennt genau diese, jede einmal und mit
// ihrer Prüfsumme.
func TestBestandDerTestdateien(t *testing.T) {
	eintraege, err := os.ReadDir("testdata")
	if err != nil {
		t.Fatal(err)
	}

	var namen, summen []string

	for _, eintrag := range eintraege {
		namen = append(namen, eintrag.Name())

		if eintrag.Name() == "README.md" {
			continue
		}

		inhalt, err := os.ReadFile("testdata/" + eintrag.Name())
		if err != nil {
			t.Fatal(err)
		}

		summen = append(summen, fmt.Sprintf("`%s` `%x`", eintrag.Name(), sha256.Sum256(inhalt)))
	}

	if soll := []string{
		"README.md", "abgeschnitten.wav", "leer.wav", "referenz.wav", "sinus-stereo.wav", "stille.wav",
		"ungueltiger-wert.wav",
	}; !slices.Equal(namen, soll) {
		t.Errorf("Soll %v, Ist %v", soll, namen)
	}

	if ist := beschriebeneDateien(t); !slices.Equal(ist, summen) {
		t.Errorf("Beschreibung: Soll %v, Ist %v", summen, ist)
	}
}

// beschriebeneDateien liefert Name und Prüfsumme aus jeder Tabellenzeile unter dem Kopf, nach Namen geordnet.
func beschriebeneDateien(t *testing.T) []string {
	t.Helper()

	beschreibung, err := os.ReadFile("testdata/README.md")
	if err != nil {
		t.Fatal(err)
	}

	var zeilen []string

	for zeile := range strings.Lines(string(beschreibung)) {
		if felder := strings.Split(strings.TrimSpace(zeile), "|"); len(felder) > 1 {
			zeilen = append(zeilen, strings.TrimSpace(felder[1])+" "+strings.TrimSpace(felder[len(felder)-2]))
		}
	}

	if len(zeilen) < 2 {
		t.Fatal("Beschreibung ohne Tabelle")
	}

	zeilen = zeilen[2:]
	slices.Sort(zeilen)

	return zeilen
}

// TestWerteDerTestdateien misst die Dateien mit den Vorgaben des Moduls. Die Referenzdatei hält TestReferenzdatei.
func TestWerteDerTestdateien(t *testing.T) {
	gueltig := func(rms, spitze float64) []float64 { return []float64{rms, spitze, 20 * math.Log10(rms)} }
	links, rechts := gueltig(math.Sqrt(1.0/8), 0.5), gueltig(math.Sqrt(1.0/32), 0.25)
	still := []float64{0, 0}

	for name, fall := range map[string]struct {
		laenge int64
		ende   ergebnis.Abschluss
		werte  [][]float64
	}{
		"leer":             {0, ergebnis.Vollstaendig, nil},
		"stille":           {1024, ergebnis.Vollstaendig, [][]float64{still, still}},
		"sinus-stereo":     {98_304, ergebnis.Vollstaendig, slices.Repeat([][]float64{links, rechts}, 96)},
		"ungueltiger-wert": {8000, ergebnis.Fehlerhaft, slices.Repeat([][]float64{gueltig(0.25, 0.25)}, 4)},
	} {
		t.Run(name, func(t *testing.T) {
			stand, ist := missQuelle(t, medien.Dateien{}, "testdata/"+name+".wav", fall.laenge)
			if stand.Ende != fall.ende || len(ist) != len(fall.werte)+1 {
				t.Fatalf("Stand %+v, %d Datensätze", stand, len(ist))
			}

			if d := ist[len(ist)-1]; d.Art != ergebnis.ArtAbschluss || d.Abschluss != fall.ende || d.Start != 0 ||
				fall.ende == ergebnis.Vollstaendig && d.Ende != fall.laenge {
				t.Errorf("Abschluss %+v", d)
			}

			for i, soll := range fall.werte {
				pruefeWerte(t, ist[i], i, soll)
			}
		})
	}
}

// pruefeWerte erwartet je Fenster 1024 Frames. Ohne dritten Sollwert ist der Pegel nicht definiert.
func pruefeWerte(t *testing.T, ist ergebnis.Datensatz, i int, soll []float64) {
	t.Helper()

	if len(ist.Werte) != 3 || ist.Ende-ist.Start != 1024 || ist.Rate != 48_000 {
		t.Fatalf("Datensatz %d: %+v", i, ist)
	}

	if len(soll) == 2 && ist.Werte[2].Grund != "silence" {
		t.Errorf("Datensatz %d: Pegel %+v", i, ist.Werte[2])
	}

	for j, wert := range soll {
		if math.Abs(ist.Werte[j].Zahl-wert) > 1e-4 {
			t.Errorf("Datensatz %d, Wert %d: Soll %v, Ist %v", i, j, wert, ist.Werte[j].Zahl)
		}
	}
}

// TestAbgeschnitteneDatei hält, dass der Leser die Datei vor der Messung wegen ihrer Länge ablehnt.
func TestAbgeschnitteneDatei(t *testing.T) {
	_, err := medien.Dateien{}.Oeffne("testdata/abgeschnitten.wav")
	if err == nil || !strings.Contains(err.Error(), "bei Byte 2094, die Datei hat 1000") {
		t.Errorf("Ist %v", err)
	}
}
