package full_test

import (
	"errors"
	"math"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/adapters/driven/speicher"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/lauf"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/analyse/pegel"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/ergebnisse"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/planung"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/steuerung"
)

// messplatz verbindet Planung, Steuerung und Ergebnisse mit der Ablage.
type messplatz struct {
	t        *testing.T
	dienst   *ergebnisse.Dienst
	laeufe   *steuerung.Steuerung
	kennung  string
	position int64
}

// beginne startet den Referenzauftrag aus SPEC-050 mit unbekannter Länge.
func beginne(t *testing.T, grenze int64) *messplatz {
	t.Helper()

	angebot, err := planung.NeuesAngebot(pegel.Modul{})
	if err != nil {
		t.Fatal(err)
	}

	plan, err := angebot.Plane(auftrag.Auftrag{
		Quelle:        auftrag.Quellprofil{Eingang: modul.Eingang{Rate: 48_000, Kanaele: 1}, Laenge: auftrag.UnbekannteLaenge},
		Module:        []auftrag.Modulwahl{{Kennung: "level"}},
		Ergebnisplatz: grenze,
	})
	if err != nil {
		t.Fatal(err)
	}

	ablage := speicher.NeueAblage(grenze)
	dienst := ergebnisse.NeuerDienst(ablage, ablage, ablage)
	laeufe := steuerung.NeueSteuerung(dienst, func() string { return "A" })

	kennung, err := laeufe.Starte(plan, audio.Ort{Strom: "s", Abschnitt: "0", Rate: 48_000})
	if err != nil {
		t.Fatal(err)
	}

	return &messplatz{t: t, dienst: dienst, laeufe: laeufe, kennung: kennung}
}

// referenz liefert die Samples aus SPEC-050 als 16-Bit-Codes durch 32768.
func referenz() []float32 {
	samples := slices.Repeat([]float32{-16384.0 / 32768, 0, 16384.0 / 32768, 0}, 256)

	return append(samples, 0)
}

func (m *messplatz) uebergib(samples []float32) (lauf.Rueckgabe, error) {
	m.t.Helper()

	block, err := audio.NeuerBlock(audio.Kopf{
		Ort:     audio.Ort{Strom: "s", Abschnitt: "0", Start: m.position, Rate: 48_000},
		Kanaele: []string{"M"}, Quelle: audio.Zeitbezug{Quellrate: 48_000},
	}, [][]float32{samples})
	if err != nil {
		return lauf.Rueckgabe{}, err
	}

	r, err := m.laeufe.Uebergib(m.kennung, block, 0)
	m.position += int64(r.Verbraucht)

	return r, err
}

func (m *messplatz) ergebnis() []ergebnis.Datensatz {
	m.t.Helper()

	stand, vorhanden := m.dienst.Ergebnis(m.kennung)
	if !vorhanden {
		m.t.Fatal("kein Ergebnis")
	}

	return slices.Collect(stand.Datensaetze)
}

// missReferenz übergibt die Referenz in den Teilen und liefert das vollständige Ergebnis.
func missReferenz(t *testing.T, teile ...int) []ergebnis.Datensatz {
	t.Helper()

	m := beginne(t, speicher.Sitzungsgrenze)
	rest := referenz()

	for _, n := range teile {
		if r, err := m.uebergib(rest[:n]); err != nil || r.Verbraucht != n {
			t.Fatalf("verbraucht %d von %d: %v", r.Verbraucht, n, err)
		}

		rest = rest[n:]
	}

	stand, err := m.laeufe.Schliesse(m.kennung)
	if err != nil || len(rest) > 0 || stand.Ende != ergebnis.Vollstaendig || stand.Position != 1025 {
		t.Fatalf("%d Frames übrig, Stand %+v: %v", len(rest), stand, err)
	}

	return m.ergebnis()
}

// TestReferenzauftrag hält die Sollwerte aus SPEC-050 und SPEC-051.
func TestReferenzauftrag(t *testing.T) {
	ist := missReferenz(t, 1024, 1)
	if len(ist) != 3 {
		t.Fatalf("%d Datensätze: %+v", len(ist), ist)
	}

	for i, soll := range []struct {
		modul, ereignis string
		art             modul.Art
		start, ende     int64
		kanal           int
		abschluss       ergebnis.Abschluss
	}{
		{"level", "0:0", modul.ArtMessung, 0, 1024, 0, ergebnis.OhneAbschluss},
		{"level", "1024:0", modul.ArtMessung, 1024, 1025, 0, ergebnis.OhneAbschluss},
		{"analysis", "end", ergebnis.ArtAbschluss, 0, 1025, modul.OhneKanal, ergebnis.Vollstaendig},
	} {
		d := ist[i]
		if d.Auftrag != "A" || d.Modul != soll.modul || d.Ereignis != soll.ereignis || d.Revision != 0 || d.Art != soll.art ||
			d.Abschnitt != "0" || d.Start != soll.start || d.Ende != soll.ende || d.Rate != 48_000 || d.Kanal != soll.kanal ||
			d.Ausfuehrung != ergebnis.Ausgefuehrt || !d.Endgueltig || d.Abschluss != soll.abschluss {
			t.Errorf("Datensatz %d: Soll %+v, Ist %+v", i, soll, d)
		}
	}

	w := ist[0].Werte
	if len(w) != 3 || math.Abs(w[0].Zahl-math.Sqrt(1.0/8)) > 1e-6 || math.Abs(w[1].Zahl-0.5) > 1e-6 ||
		math.Abs(w[2].Zahl+9.030899869919436) > 1e-5 {
		t.Errorf("erstes Fenster: %+v", w)
	}

	stille := []modul.Messwert{
		modul.Gueltig("rms", "FS", 0), modul.Gueltig("peak", "FS", 0), modul.Undefiniert("rms_dbfs", "dBFS", "silence"),
	}
	if !reflect.DeepEqual(ist[1].Werte, stille) || len(ist[2].Werte) != 0 {
		t.Errorf("zweites Fenster %+v, Abschluss %+v", ist[1].Werte, ist[2].Werte)
	}
}

// TestWiederholung verlangt nach SPEC-059 gleiche Daten für jede Blockteilung und Kernzahl.
func TestWiederholung(t *testing.T) {
	soll := missReferenz(t, 1025)

	defer runtime.GOMAXPROCS(runtime.GOMAXPROCS(0))

	for _, kerne := range []int{1, 3, 4} {
		runtime.GOMAXPROCS(kerne)

		for _, teile := range [][]int{{1025}, {1024, 1}, {63, 961, 1}, slices.Repeat([]int{1}, 1025)} {
			t.Run(strconv.Itoa(kerne)+" Kerne, "+strconv.Itoa(len(teile))+" Teile", func(t *testing.T) {
				if ist := missReferenz(t, teile...); !reflect.DeepEqual(soll, ist) {
					t.Errorf("Soll %+v, Ist %+v", soll, ist)
				}
			})
		}
	}
}

// TestNichtEndlich hält, dass der ungültige Block den Lauf nicht erreicht und der Lauf danach vollständig
// enden kann.
func TestNichtEndlich(t *testing.T) {
	m := beginne(t, speicher.Sitzungsgrenze)
	samples := referenz()

	if _, err := m.uebergib(samples[:1000]); err != nil {
		t.Fatal(err)
	}

	for _, wert := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		defekt := slices.Clone(samples[1000:])
		defekt[3] = float32(wert)

		r, err := m.uebergib(defekt)
		if f := new(audio.Eingabefehler); !errors.As(err, f) || f.Kanal != 0 || f.Frame != 1003 || r.Verbraucht != 0 {
			t.Errorf("%v: verbraucht %d, %v", wert, r.Verbraucht, err)
		}

		if stand, _ := m.laeufe.Beobachte(m.kennung); stand != (lauf.Stand{Phase: lauf.Analyse, Position: 1000}) {
			t.Errorf("%v: Stand %+v", wert, stand)
		}
	}

	if _, err := m.uebergib(samples[1000:]); err != nil {
		t.Fatal(err)
	}

	if _, err := m.laeufe.Schliesse(m.kennung); err != nil {
		t.Fatal(err)
	}

	if soll, ist := missReferenz(t, 1025), m.ergebnis(); !reflect.DeepEqual(soll, ist) {
		t.Errorf("Soll %+v, Ist %+v", soll, ist)
	}
}

// TestVolleAblage füllt die Ablage mit zwei Messungen. Der Teilstand bleibt lesbar und trägt den Abschluss
// „unvollständig“, ein Abbruch trägt „abgebrochen“.
func TestVolleAblage(t *testing.T) {
	const zweiMessungen = 2 * (256 + 3*112)

	m := beginne(t, ergebnis.Abschlussreserve+zweiMessungen)

	r, err := m.uebergib(make([]float32, 8192))
	if f := new(ergebnis.Grenzfehler); !errors.As(err, f) || r.Verbraucht != 3*1024 || r.Stand.Ende != ergebnis.Unvollstaendig {
		t.Fatalf("Ist %+v, %v", r, err)
	}

	m.prueft(3, ergebnis.Unvollstaendig)

	abgebrochen := beginne(t, speicher.Sitzungsgrenze)
	if _, err := abgebrochen.uebergib(make([]float32, 1500)); err != nil {
		t.Fatal(err)
	}

	if _, err := abgebrochen.laeufe.BrichAb(abgebrochen.kennung); err != nil {
		t.Fatal(err)
	}

	abgebrochen.prueft(3, ergebnis.Abgebrochen)
}

func (m *messplatz) prueft(anzahl int, ende ergebnis.Abschluss) {
	m.t.Helper()

	if ist := m.ergebnis(); len(ist) != anzahl || ist[len(ist)-1].Abschluss != ende {
		m.t.Errorf("Soll %d Datensätze mit Ende %s, Ist %+v", anzahl, ende, ist)
	}
}
