package audio_test

import (
	"errors"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
)

func kopf() audio.Kopf {
	return audio.Kopf{
		Ort:     audio.Ort{Strom: "s", Abschnitt: "0", Start: 100, Rate: 48_000},
		Kanaele: []string{"L", "R"},
		Quelle:  audio.Zeitbezug{Quellrate: 48_000},
	}
}

func puffer(kanaele, frames int) [][]float32 {
	p := make([][]float32, kanaele)
	for i := range p {
		p[i] = make([]float32, frames)
	}

	return p
}

func namen(anzahl int) []string {
	return strings.Split("abcdefghijk"[:anzahl], "")
}

// TestAusschnitt hält Beginn, Länge und gemeinsame Puffer. Die übrigen Angaben bleiben gleich.
func TestAusschnitt(t *testing.T) {
	p := puffer(2, 10)
	p[1][3] = 0.5

	b, err := audio.NeuerBlock(kopf(), p)
	if err != nil {
		t.Fatal(err)
	}

	teil := b.Ausschnitt(3, 4)

	soll := kopf()
	soll.Start = 103

	if k := teil.Kopf(); !reflect.DeepEqual(k, soll) || teil.Frames() != 4 || teil.Kanaele() != 2 {
		t.Errorf("Ist %+v mit %d Frames", k, teil.Frames())
	}

	if &teil.Kanal(1)[0] != &p[1][3] || cap(teil.Kanal(1)) != 4 {
		t.Error("anderer Puffer oder Zugriff über das Ende hinaus")
	}

	if b.Ort().Start != 100 || b.Frames() != 10 {
		t.Errorf("Block geändert: %+v", b.Kopf())
	}

	for _, grenzen := range [][2]int{{-1, 2}, {0, 0}, {0, 11}, {9, 2}, {10, 1}} {
		func() {
			defer func() {
				if recover() == nil {
					t.Errorf("Ausschnitt %v angenommen", grenzen)
				}
			}()

			b.Ausschnitt(grenzen[0], grenzen[1])
		}()
	}
}

// TestNeuerBlockZulaessig enthält die Grenzen aus LH-FA-27 und den Restblock aus SPEC-046.
func TestNeuerBlockZulaessig(t *testing.T) {
	for name, fall := range map[string]struct {
		aendere         func(*audio.Kopf)
		kanaele, frames int
	}{
		"Standard":         {func(*audio.Kopf) {}, 2, 1024},
		"ein Frame":        {func(*audio.Kopf) {}, 2, 1},
		"längster Block":   {func(*audio.Kopf) {}, 2, 8192},
		"8 kHz":            {func(k *audio.Kopf) { k.Rate = 8_000 }, 2, 128},
		"192 kHz":          {func(k *audio.Kopf) { k.Rate = 192_000 }, 2, 128},
		"Mono":             {func(k *audio.Kopf) { k.Kanaele = namen(1) }, 1, 128},
		"acht Kanäle":      {func(k *audio.Kopf) { k.Kanaele = namen(8) }, 8, 128},
		"letzte Position":  {func(k *audio.Kopf) { k.Start = 1<<56 - 128 }, 2, 128},
		"andere Quellrate": {func(k *audio.Kopf) { k.Quelle = audio.Zeitbezug{Ursprung: 7, Quellrate: 44_100, Laufzeit: 3} }, 2, 128},
	} {
		t.Run(name, func(t *testing.T) {
			k := kopf()
			fall.aendere(&k)

			b, err := audio.NeuerBlock(k, puffer(fall.kanaele, fall.frames))
			if err != nil {
				t.Fatal(err)
			}

			if b.Kanaele() != fall.kanaele || b.Frames() != fall.frames {
				t.Errorf("Ist %d Kanäle mit %d Frames", b.Kanaele(), b.Frames())
			}

			ist := b.Kopf()
			if ist.Ort != k.Ort || ist.Quelle != k.Quelle || !slices.Equal(ist.Kanaele, k.Kanaele) {
				t.Errorf("Kopf: Soll %+v, Ist %+v", k, ist)
			}
		})
	}
}

func TestNeuerBlockAbgelehnt(t *testing.T) {
	ohne := func(*audio.Kopf) {}
	rest := func(wert float64) func(*audio.Kopf) {
		return func(k *audio.Kopf) { k.Quelle.Laufzeitrest = wert }
	}
	speicher := make([]float32, 9)

	for name, fall := range map[string]struct {
		aendere func(*audio.Kopf)
		samples [][]float32
		soll    string
	}{
		"ohne Puffer":            {func(k *audio.Kopf) { k.Kanaele = nil }, nil, "Blocklänge 0"},
		"leerer Block":           {ohne, puffer(2, 0), "Blocklänge 0"},
		"zu langer Block":        {ohne, puffer(2, 8193), "Blocklänge 8193"},
		"ungleich lange Kanäle":  {ohne, [][]float32{{1, 2}, {1}}, "Kanal 1 hat 1 statt 2"},
		"zweiter Kanal länger":   {ohne, [][]float32{{1}, {1, 2}}, "Kanal 1 hat 2 statt 1"},
		"Puffer ohne Namen":      {ohne, puffer(3, 4), "3 Puffer passen nicht zu 2"},
		"neun Kanäle":            {func(k *audio.Kopf) { k.Kanaele = namen(9) }, puffer(9, 4), "Kanalzahl 9"},
		"leere Bezeichnung":      {func(k *audio.Kopf) { k.Kanaele[1] = "" }, puffer(2, 4), "Bezeichnung von Kanal 1 fehlt"},
		"doppelte Bezeichnung":   {func(k *audio.Kopf) { k.Kanaele[1] = "L" }, puffer(2, 4), `"L" kommt mehrfach`},
		"Rate zu klein":          {func(k *audio.Kopf) { k.Rate = 7_999 }, puffer(2, 4), "Rate 7999"},
		"Rate zu groß":           {func(k *audio.Kopf) { k.Rate = 192_001 }, puffer(2, 4), "Rate 192001"},
		"Rate negativ":           {func(k *audio.Kopf) { k.Rate = -48_000 }, puffer(2, 4), "Rate -48000"},
		"Quellrate fehlt":        {func(k *audio.Kopf) { k.Quelle.Quellrate = 0 }, puffer(2, 4), "Quellrate 0"},
		"Ursprung negativ":       {func(k *audio.Kopf) { k.Quelle.Ursprung = -1 }, puffer(2, 4), "Ursprung -1"},
		"Laufzeit negativ":       {func(k *audio.Kopf) { k.Quelle.Laufzeit = -1 }, puffer(2, 4), "Laufzeit -1"},
		"Laufzeit zu groß":       {func(k *audio.Kopf) { k.Quelle.Laufzeit = math.MaxInt64 }, puffer(2, 4), "Laufzeit 9223372036854775807"},
		"Laufzeitrest negativ":   {rest(-0.1), puffer(2, 4), "Laufzeitrest -0.1"},
		"Laufzeitrest eins":      {rest(1), puffer(2, 4), "Laufzeitrest 1"},
		"Laufzeitrest NaN":       {rest(math.NaN()), puffer(2, 4), "Laufzeitrest NaN"},
		"derselbe Puffer":        {ohne, [][]float32{speicher[:4], speicher[:4]}, "Kanal 0 und 1 teilen"},
		"Puffer überlappt":       {ohne, [][]float32{speicher[:5], speicher[4:]}, "Kanal 0 und 1 teilen"},
		"überlappt rückwärts":    {ohne, [][]float32{speicher[4:], speicher[:5]}, "Kanal 0 und 1 teilen"},
		"Start negativ":          {func(k *audio.Kopf) { k.Start = -1 }, puffer(2, 4), "Position -1"},
		"Ende hinter der Grenze": {func(k *audio.Kopf) { k.Start = 1<<56 - 3 }, puffer(2, 4), "Position"},
		"Start läuft über":       {func(k *audio.Kopf) { k.Start = math.MaxInt64 }, puffer(2, 4), "Position"},
		"Strom fehlt":            {func(k *audio.Kopf) { k.Strom = "" }, puffer(2, 4), "Stromkennung"},
		"Abschnitt fehlt":        {func(k *audio.Kopf) { k.Abschnitt = "" }, puffer(2, 4), "Abschnittskennung"},
	} {
		t.Run(name, func(t *testing.T) {
			k := kopf()
			fall.aendere(&k)

			b, err := audio.NeuerBlock(k, fall.samples)
			if b != nil {
				t.Error("Block trotz Ablehnung")
			}

			f := eingabefehler(t, err)
			if f.Kanal != audio.OhneKanal || !strings.Contains(f.Error(), fall.soll) {
				t.Errorf("Soll %q, Ist %+v", fall.soll, f)
			}
		})
	}
}

func TestNichtEndlicheSamples(t *testing.T) {
	for _, wert := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		samples := puffer(2, 8)
		samples[1][5] = float32(wert)

		_, err := audio.NeuerBlock(kopf(), samples)

		soll := audio.Eingabefehler{Kanal: 1, Frame: 105, Grund: "Wert ist in Float32 nicht endlich"}
		if ist := eingabefehler(t, err); ist != soll {
			t.Errorf("%v: Soll %+v, Ist %+v", wert, soll, ist)
		}
	}
}

// TestBlockBleibtUnveraendert ändert alles, was Aufrufer außer den Samples in der Hand haben.
func TestBlockBleibtUnveraendert(t *testing.T) {
	k, samples := kopf(), [][]float32{{1.5, -2}, {3, 4}}

	b, err := audio.NeuerBlock(k, samples)
	if err != nil {
		t.Fatal(err)
	}

	k.Kanaele[0] = "x"
	b.Kopf().Kanaele[1] = "y"
	samples[0] = nil
	_ = append(b.Kanal(1), 9)

	if ist := b.Kopf().Kanaele; !slices.Equal(ist, []string{"L", "R"}) {
		t.Errorf("Kanäle: %v", ist)
	}

	if ist := b.Kanal(0); !slices.Equal(ist, []float32{1.5, -2}) {
		t.Errorf("Kanal 0: %v", ist)
	}
}

// TestAngrenzendePuffer legt beide Kanäle ohne Abstand in denselben Speicher.
func TestAngrenzendePuffer(t *testing.T) {
	speicher := make([]float32, 8)
	if _, err := audio.NeuerBlock(kopf(), [][]float32{speicher[:4], speicher[4:]}); err != nil {
		t.Error(err)
	}
}

func TestNullwertOhneInhalt(t *testing.T) {
	b := new(audio.Block)
	if b.Frames() != 0 || b.Kanaele() != 0 {
		t.Errorf("Ist %d Kanäle mit %d Frames", b.Kanaele(), b.Frames())
	}
}

func TestQuellframe(t *testing.T) {
	for name, fall := range map[string]struct {
		z      audio.Zeitbezug
		frame  int64
		rate   int
		ganz   int64
		anteil float64
	}{
		"gleiche Rate":           {audio.Zeitbezug{Quellrate: 48_000}, 1025, 48_000, 1025, 0},
		"Ursprung":               {audio.Zeitbezug{Ursprung: 10, Quellrate: 48_000}, 5, 48_000, 15, 0},
		"Laufzeit":               {audio.Zeitbezug{Ursprung: 10, Quellrate: 48_000, Laufzeit: 4}, 5, 48_000, 11, 0},
		"vor der Laufzeit":       {audio.Zeitbezug{Ursprung: 10, Quellrate: 48_000, Laufzeit: 4}, 1, 48_000, 7, 0},
		"halbe Rate":             {audio.Zeitbezug{Quellrate: 24_000}, 3, 48_000, 1, 0.5},
		"halbe Rate, davor":      {audio.Zeitbezug{Quellrate: 24_000, Laufzeit: 4}, 1, 48_000, -2, 0.5},
		"44,1 auf 48 kHz":        {audio.Zeitbezug{Quellrate: 44_100}, 48_000, 48_000, 44_100, 0},
		"größte Werte":           {audio.Zeitbezug{Ursprung: 1 << 56, Quellrate: 192_000}, 1 << 56, 8_000, 25 << 56, 0},
		"größte Laufzeit":        {audio.Zeitbezug{Quellrate: 192_000, Laufzeit: 1 << 56}, 0, 8_000, -24 << 56, 0},
		"lange Aufnahme, 44 kHz": {audio.Zeitbezug{Quellrate: 44_100}, 1<<40 + 1, 48_000, 1010176308020, 0.11875},
		"Laufzeit 3,25":          {audio.Zeitbezug{Quellrate: 48_000, Laufzeit: 3, Laufzeitrest: 0.25}, 5, 48_000, 1, 0.75},
		"Rest, halbe Rate":       {audio.Zeitbezug{Quellrate: 24_000, Laufzeitrest: 0.5}, 3, 48_000, 1, 0.25},
		"Rest, größte Raten":     {audio.Zeitbezug{Quellrate: 192_000, Laufzeitrest: 0.75}, 0, 8_000, -18, 0},
		"Rest vor dem Ursprung":  {audio.Zeitbezug{Quellrate: 48_000, Laufzeit: 3, Laufzeitrest: 0.25}, 3, 48_000, -1, 0.75},
		"kleinster Rest":         {audio.Zeitbezug{Quellrate: 48_000, Laufzeitrest: 1e-30}, 7, 48_000, 7, 0},
	} {
		t.Run(name, func(t *testing.T) {
			ganz, anteil := fall.z.Quellframe(fall.frame, fall.rate)
			if ganz != fall.ganz || anteil != fall.anteil {
				t.Errorf("Soll %d + %v, Ist %d + %v", fall.ganz, fall.anteil, ganz, anteil)
			}
		})
	}
}

func TestLuecke(t *testing.T) {
	ort := kopf().Ort

	l, err := audio.NeueLuecke(ort, 1<<56-100)
	if err != nil {
		t.Fatal(err)
	}

	if l.Ort() != ort || l.Dauer() != 1<<56-100 {
		t.Errorf("Ist %+v", l)
	}

	for name, fall := range map[string]struct {
		ort   audio.Ort
		dauer int64
		soll  string
	}{
		"ohne Dauer":     {ort, 0, "Dauer der Lücke 0"},
		"negative Dauer": {ort, -1, "Dauer der Lücke -1"},
		"zu lang":        {ort, 1<<56 - 99, "Position 100"},
		"ohne Ort":       {audio.Ort{}, 1, "Stromkennung"},
	} {
		t.Run(name, func(t *testing.T) {
			_, err := audio.NeueLuecke(fall.ort, fall.dauer)
			if f := eingabefehler(t, err); !strings.Contains(f.Error(), fall.soll) {
				t.Errorf("Soll %q, Ist %q", fall.soll, f)
			}
		})
	}
}

// TestLesung verlangt genau eine Angabe.
func TestLesung(t *testing.T) {
	block, err := audio.NeuerBlock(kopf(), [][]float32{{0}, {0}})
	if err != nil {
		t.Fatal(err)
	}

	luecke, err := audio.NeueLuecke(kopf().Ort, 1)
	if err != nil {
		t.Fatal(err)
	}

	for _, lesung := range []audio.Lesung{{Block: block}, {Luecke: luecke}, {Ende: true}} {
		if err := lesung.Pruefe(); err != nil {
			t.Errorf("%+v: %v", lesung, err)
		}
	}

	for soll, lesung := range map[string]audio.Lesung{
		"nennt 0":      {},
		"nennt 2":      {Block: block, Ende: true},
		"nennt 3":      {Block: block, Luecke: luecke, Ende: true},
		"leerem Block": {Block: new(audio.Block)},
	} {
		if f := eingabefehler(t, lesung.Pruefe()); !strings.Contains(f.Error(), soll) {
			t.Errorf("Soll %q, Ist %q", soll, f)
		}
	}
}

func eingabefehler(t *testing.T, err error) audio.Eingabefehler {
	t.Helper()

	var f audio.Eingabefehler
	if !errors.As(err, &f) {
		t.Fatalf("kein Eingabefehler: %v", err)
	}

	if f.Code() != "SPEC-012 INVALID_INPUT" {
		t.Errorf("Code %q", f.Code())
	}

	return f
}
