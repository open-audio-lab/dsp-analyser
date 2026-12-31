package pegel_test

import (
	"errors"
	"fmt"
	"math"
	"reflect"
	"runtime"
	"slices"
	"sync"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul/vertrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/umwandlung"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/analyse/pegel"
)

const rate = 48_000

func werte(fenster, hop int) map[string]float64 {
	return map[string]float64{pegel.SchluesselFenster: float64(fenster), pegel.SchluesselHop: float64(hop)}
}

func TestVertrag(t *testing.T) {
	for name, probe := range map[string]vertrag.Probe{
		"Vorgaben":       {Eingang: modul.Eingang{Rate: rate, Kanaele: 2}},
		"Überdeckung":    {Eingang: modul.Eingang{Rate: rate, Kanaele: 3}, Werte: werte(8, 3)},
		"Hop mit Pausen": {Eingang: modul.Eingang{Rate: 8_000, Kanaele: 1}, Werte: werte(5, 9)},
		"ein Frame":      {Eingang: modul.Eingang{Rate: 192_000, Kanaele: 8}, Werte: werte(1, 1)},
	} {
		t.Run(name, func(t *testing.T) { vertrag.Pruefe(t, pegel.Modul{}, probe) })
	}
}

func ort(start int64) audio.Ort {
	return audio.Ort{Strom: "s", Abschnitt: "0", Start: start, Rate: rate}
}

func starte(t *testing.T, kanaele int, w map[string]float64) modul.Instanz {
	t.Helper()

	plan, err := pegel.Modul{}.Planen(modul.Eingang{Rate: rate, Kanaele: kanaele}, w)
	if err != nil {
		t.Fatal(err)
	}

	instanz, err := plan.Starten(ort(0))
	if err != nil {
		t.Fatal(err)
	}

	return instanz
}

// speise übergibt Blöcke der genannten Längen ab der Position start.
func speise(t *testing.T, instanz modul.Instanz, start int64, signal [][]float64, laengen ...int) []modul.Ausgabe {
	t.Helper()

	var ausgaben []modul.Ausgabe

	von := 0
	for _, laenge := range laengen {
		kopf := audio.Kopf{Ort: ort(start + int64(von)), Quelle: audio.Zeitbezug{Quellrate: rate}}

		var teile [][]float64
		for i, kanal := range signal {
			kopf.Kanaele = append(kopf.Kanaele, fmt.Sprint(i))
			teile = append(teile, kanal[von:von+laenge])
		}

		block, err := umwandlung.NeuerBlock(kopf, teile)
		if err != nil {
			t.Fatal(err)
		}

		for ab := 0; ab < laenge; {
			f, err := instanz.Verarbeiten(block, ab)
			if err != nil || f.Verbraucht < 1 {
				t.Fatalf("Verbraucht %d, Fehler %v", f.Verbraucht, err)
			}

			ab += f.Verbraucht
			ausgaben = append(ausgaben, f.Ausgaben...)
		}

		von += laenge
	}

	return ausgaben
}

func schliesse(t *testing.T, instanz modul.Instanz) []modul.Ausgabe {
	t.Helper()

	ausgaben, err := instanz.Abschliessen()
	if err != nil {
		t.Fatal(err)
	}

	return ausgaben
}

// referenz liefert die Integercodes aus SPEC-050.
func referenz() []int {
	return append(slices.Repeat([]int{-16384, 0, 16384, 0}, 256), 0)
}

func normiert(codes []int) []float64 {
	w := make([]float64, len(codes))
	for i, code := range codes {
		w[i] = float64(code) / 32768
	}

	return w
}

// TestReferenzauftrag hält die Sollwerte aus SPEC-050. Die Quadratsumme entsteht unabhängig aus den
// Integercodes.
func TestReferenzauftrag(t *testing.T) {
	codes := referenz()

	quadrate := 0
	for _, code := range codes[:1024] {
		quadrate += code * code
	}

	if quadrate != 128*32768*32768 {
		t.Fatalf("Quadratsumme %d", quadrate)
	}

	rms := math.Sqrt(float64(quadrate) / (32768 * 32768) / 1024)
	soll := []modul.Ausgabe{
		{Ereignis: "0:0", Art: "measurement", Start: 0, Ende: 1024, Werte: []modul.Messwert{
			{Name: "rms", Einheit: "FS", Zahl: rms, Status: "valid"},
			{Name: "peak", Einheit: "FS", Zahl: 0.5, Status: "valid"},
			{Name: "rms_dbfs", Einheit: "dBFS", Zahl: -9.030899869919436, Status: "valid"},
		}},
		{Ereignis: "1024:0", Art: "measurement", Start: 1024, Ende: 1025, Werte: []modul.Messwert{
			{Name: "rms", Einheit: "FS", Zahl: 0, Status: "valid"},
			{Name: "peak", Einheit: "FS", Zahl: 0, Status: "valid"},
			{Name: "rms_dbfs", Einheit: "dBFS", Status: "undefined", Grund: "silence"},
		}},
	}

	for name, laengen := range map[string][]int{
		"ein Block mit Rest": {1024, 1},
		"63, 961 und 1":      {63, 961, 1},
		"alles in einem":     {1025},
		"einzelne Frames":    slices.Repeat([]int{1}, 1025),
	} {
		t.Run(name, func(t *testing.T) {
			instanz := starte(t, 1, nil)
			ist := append(speise(t, instanz, 0, [][]float64{normiert(codes)}, laengen...), schliesse(t, instanz)...)
			vergleiche(t, soll, ist)
		})
	}
}

// vergleiche verlangt exakte Felder und bei Zahlen die Fehlergrenzen aus SPEC-050.
func vergleiche(t *testing.T, soll, ist []modul.Ausgabe) {
	t.Helper()

	if len(ist) != len(soll) {
		t.Fatalf("Soll %d Ausgaben, Ist %+v", len(soll), ist)
	}

	for i := range soll {
		a := ist[i]
		a.Werte = slices.Clone(a.Werte)

		for j := range min(len(a.Werte), len(soll[i].Werte)) {
			grenze := map[string]float64{"FS": 1e-6, "dBFS": 1e-5}[a.Werte[j].Einheit]
			if math.Abs(a.Werte[j].Zahl-soll[i].Werte[j].Zahl) <= grenze {
				a.Werte[j].Zahl = soll[i].Werte[j].Zahl
			}
		}

		if !reflect.DeepEqual(a, soll[i]) {
			t.Errorf("Ausgabe %d:\nSoll %+v\nIst  %+v", i, soll[i], ist[i])
		}
	}
}

func intervalle(ausgaben []modul.Ausgabe) [][2]int64 {
	var i [][2]int64
	for _, a := range ausgaben {
		i = append(i, [2]int64{a.Start, a.Ende})
	}

	return i
}

func gleich(t *testing.T, was string, ist []modul.Ausgabe, soll ...[2]int64) {
	t.Helper()

	if i := intervalle(ist); !slices.Equal(i, soll) {
		t.Errorf("%s: Soll %v, Ist %v", was, soll, i)
	}
}

// TestFensterfolge enthält die Beispiele aus LH-FA-02.a und Fenster mit Pausen.
func TestFensterfolge(t *testing.T) {
	still := [][]float64{make([]float64, 1280)}

	l := starte(t, 1, werte(8, 3))
	gleich(t, "Fenster 8, Hop 3", speise(t, l, 0, still, 5, 6), [2]int64{0, 8}, [2]int64{3, 11})
	gleich(t, "Rest", schliesse(t, l), [2]int64{6, 11}, [2]int64{9, 11})

	l = starte(t, 1, werte(1024, 256))
	gleich(t, "Kontrollfall 02", speise(t, l, 0, still, 511, 513, 255, 1), [2]int64{0, 1024}, [2]int64{256, 1280})

	l = starte(t, 1, werte(5, 9))
	gleich(t, "Hop über Fensterlänge", speise(t, l, 0, still, 7, 9), [2]int64{0, 5}, [2]int64{9, 14})
	gleich(t, "Rest in der Pause", schliesse(t, l))

	l = starte(t, 1, nil)
	gleich(t, "leere Eingabe", schliesse(t, l))
}

// TestLuecke setzt Kontrollfall 02 mit der Lücke [1280,1408) fort. Vor der Lücke liegt Vollpegel,
// danach Stille.
func TestLuecke(t *testing.T) {
	l := starte(t, 1, werte(1024, 256))
	speise(t, l, 0, [][]float64{slices.Repeat([]float64{1}, 1280)}, 1280)

	luecke, err := audio.NeueLuecke(ort(1280), 128)
	if err != nil {
		t.Fatal(err)
	}

	ausgaben, err := l.Luecke(luecke)
	if err != nil {
		t.Fatal(err)
	}

	gleich(t, "Lücke", ausgaben, [2]int64{1280, 1408})

	ausgaben = speise(t, l, 1408, [][]float64{make([]float64, 1024)}, 1024)
	gleich(t, "nach der Lücke", ausgaben, [2]int64{1408, 2432})

	if spitze := ausgaben[0].Werte[1]; spitze.Zahl != 0 {
		t.Errorf("Samples vor der Lücke wirken nach: %+v", spitze)
	}
}

// TestSinus hält LH-FA-04 an den Rändern von Frequenz und Pegel gegen die tatsächlichen Samples.
func TestSinus(t *testing.T) {
	const fenster = 4800

	for _, frequenz := range []float64{100, 997, 10_000} {
		for _, dbfs := range []float64{-40, -20, -3} {
			amplitude := math.Pow(10, dbfs/20)
			signal, summe, spitze := make([]float64, fenster), 0.0, 0.0

			for n := range signal {
				w := amplitude * math.Sin(2*math.Pi*frequenz*float64(n)/rate)
				signal[n] = w
				summe += w * w / fenster
				spitze = math.Max(spitze, math.Abs(w))
			}

			l := starte(t, 1, werte(fenster, fenster))
			w := speise(t, l, 0, [][]float64{signal}, fenster)[0].Werte

			for i, soll := range []float64{10 * math.Log10(summe), 20 * math.Log10(spitze)} {
				if ist := 20 * math.Log10(w[i].Zahl); math.Abs(ist-soll) > 0.2 {
					t.Errorf("%v Hz, %v dBFS, %s: Soll %v, Ist %v", frequenz, dbfs, w[i].Name, soll, ist)
				}
			}
		}
	}
}

// TestKanaele gibt jedem Kanal einen anderen Pegel.
func TestKanaele(t *testing.T) {
	l := starte(t, 2, werte(2, 2))

	for i, a := range speise(t, l, 0, [][]float64{{0.5, 0.5}, {0, -0.25}}, 2) {
		if soll := []float64{0.5, 0.25}[i]; a.Kanal != i || a.Werte[1].Zahl != soll {
			t.Errorf("Kanal %d: Soll Spitze %v, Ist %+v", i, soll, a)
		}
	}
}

// TestGleichBeiJederKernzahl vergleicht nach ADR-0003 gleichzeitige Läufe bei GOMAXPROCS 1, 3 und 4.
// Die Werte sind bitgleich, eine Fehlergrenze gibt es nicht.
func TestGleichBeiJederKernzahl(t *testing.T) {
	const laeufe = 8

	signal := make([]float64, 5000)
	for n := range signal {
		signal[n] = math.Sin(float64(n) * 0.37)
	}

	var soll []modul.Ausgabe

	for _, kerne := range []int{1, 3, 4} {
		vorher := runtime.GOMAXPROCS(kerne)

		var (
			gruppe sync.WaitGroup
			ist    [laeufe][]modul.Ausgabe
		)

		for i := range laeufe {
			l := starte(t, 1, werte(64, 16))

			gruppe.Go(func() { ist[i] = speise(t, l, 0, [][]float64{signal}, 1000, 1000, 3000) })
		}

		gruppe.Wait()
		runtime.GOMAXPROCS(vorher)

		if soll == nil {
			soll = ist[0]
		}

		for i := range ist {
			if len(ist[i]) == 0 || !reflect.DeepEqual(ist[i], soll) {
				t.Errorf("GOMAXPROCS %d, Lauf %d weicht ab", kerne, i)
			}
		}
	}
}

func TestNichtEndlich(t *testing.T) {
	_, err := umwandlung.NeuerBlock(audio.Kopf{
		Ort: ort(0), Kanaele: []string{"M"}, Quelle: audio.Zeitbezug{Quellrate: rate},
	}, [][]float64{{0, math.NaN()}})

	var f audio.Eingabefehler
	if !errors.As(err, &f) || f.Kanal != 0 || f.Frame != 1 {
		t.Errorf("Ist %v", err)
	}
}

func TestUeberdeckungBegrenzt(t *testing.T) {
	eingang := modul.Eingang{Rate: rate, Kanaele: 1}

	if _, err := (pegel.Modul{}).Planen(eingang, werte(64, 1)); err != nil {
		t.Error(err)
	}

	_, err := pegel.Modul{}.Planen(eingang, werte(65, 1))

	var f modul.Konfigurationsfehler
	if !errors.As(err, &f) || f.Schluessel != pegel.SchluesselHop || f.Code() != "SPEC-011 INVALID_CONFIG" {
		t.Errorf("Ist %v", err)
	}
}
