package steuerung_test

import (
	"errors"
	"reflect"
	"slices"
	"sync"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/lauf"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/umwandlung"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/steuerung"
)

// probe ist ein gestarteter Lauf.
type probe struct {
	*steuerung.Steuerung

	t       *testing.T
	ziel    *ziel
	kennung string
}

func starte(t *testing.T, z *ziel, module ...auftrag.Modulplan) *probe {
	t.Helper()

	s := neueSteuerung(z)

	kennung, err := s.Starte(plan(module...), ort(0))
	if err != nil {
		t.Fatal(err)
	}

	return &probe{s, t, z, kennung}
}

func startePegel(t *testing.T, z *ziel) *probe {
	t.Helper()

	return starte(t, z, pegelmodul(t, "level", 1024))
}

// uebergibt bietet Frames an und hält Verbrauch, Stand und Fehlerart gegen das Soll.
func (p *probe) uebergibt(b *audio.Block, ab, verbraucht int, soll lauf.Stand, fehler error) {
	p.t.Helper()

	r, err := p.Uebergib(p.kennung, b, ab)
	if r.Verbraucht != verbraucht {
		p.t.Errorf("verbraucht: Soll %d, Ist %d", verbraucht, r.Verbraucht)
	}

	p.stimmt(soll, r.Stand, fehler, err)
}

func (p *probe) ruft(aufruf func(string) (lauf.Stand, error), soll lauf.Stand, fehler error) {
	p.t.Helper()

	stand, err := aufruf(p.kennung)
	p.stimmt(soll, stand, fehler, err)
}

// stimmt vergleicht Fehler nach ihrer Art und verlangt, dass die Beobachtung denselben Stand nennt.
func (p *probe) stimmt(soll, ist lauf.Stand, fehler, err error) {
	p.t.Helper()

	if gesehen, bekannt := p.Beobachte(p.kennung); !bekannt || gesehen != ist {
		p.t.Errorf("Beobachtet %+v, zurückgegeben %+v", gesehen, ist)
	}

	if reflect.TypeOf(err) != reflect.TypeOf(fehler) {
		p.t.Errorf("Fehler: Soll %T, Ist %T %v", fehler, err, err)
	}

	if reflect.TypeOf(ist.Diagnose) != reflect.TypeOf(soll.Diagnose) {
		p.t.Errorf("Diagnose: Soll %T, Ist %v", soll.Diagnose, ist.Diagnose)
	}

	ist.Diagnose, soll.Diagnose = nil, nil
	if ist != soll {
		p.t.Errorf("Stand: Soll %+v, Ist %+v", soll, ist)
	}
}

func (p *probe) enthaelt(zeilen ...string) {
	p.t.Helper()

	if ist := p.ziel.kurz(); !slices.Equal(ist, zeilen) {
		p.t.Errorf("bestätigt:\nSoll %q\nIst  %q", zeilen, ist)
	}
}

func aktiv(position int64) lauf.Stand { return lauf.Stand{Phase: lauf.Analyse, Position: position} }

func blockiert(phase lauf.Phase, position int64) lauf.Stand {
	return lauf.Stand{Phase: phase, Blockiert: true, Position: position}
}

func beendet(position int64, ende ergebnis.Abschluss, diagnose error) lauf.Stand {
	return lauf.Stand{Phase: lauf.Beendet, Position: position, Ende: ende, Diagnose: diagnose}
}

const (
	erstes  = "level 0:0 [0,1024)"
	zweites = "level 1024:0 [1024,1025)"
)

// TestRueckstauImLauf folgt den ersten beiden Zeilen der Tabelle in SPEC-052.
func TestRueckstauImLauf(t *testing.T) {
	p := startePegel(t, &ziel{antwort: lehneAb(ergebnis.Rueckstau{}, 0, 1, 2)})
	b := block(t, 0, 1025)

	p.uebergibt(b, 0, 1024, blockiert(lauf.Analyse, 1024), nil)
	p.uebergibt(b, 1024, 0, blockiert(lauf.Analyse, 1024), nil)
	p.ruft(p.SetzeFort, blockiert(lauf.Analyse, 1024), nil)
	p.enthaelt()

	p.ruft(p.SetzeFort, aktiv(1024), nil)
	p.enthaelt(erstes)

	p.uebergibt(b, 1024, 1, aktiv(1025), nil)
	p.ruft(p.Schliesse, beendet(1025, ergebnis.Vollstaendig, nil), nil)
	p.enthaelt(erstes, zweites, "analysis end [0,1025)complete")
}

// TestAbschluss bildet das Restfenster einmal, auch wenn das Ziel Rest und Abschluss zurückweist.
func TestAbschluss(t *testing.T) {
	p := startePegel(t, &ziel{antwort: lehneAb(ergebnis.Rueckstau{}, 1, 3)})
	p.uebergibt(block(t, 0, 1025), 0, 1025, aktiv(1025), nil)

	p.ruft(p.Schliesse, blockiert(lauf.Abschluss, 1025), nil)
	p.uebergibt(block(t, 1025, 1), 0, 0, blockiert(lauf.Abschluss, 1025), modul.Zustandsfehler{})
	p.enthaelt(erstes)

	// Ein Abbruch nach dem Laufende stellt nur zu.
	p.ruft(p.BrichAb, blockiert(lauf.Abschluss, 1025), nil)
	p.enthaelt(erstes, zweites)

	for range 2 {
		p.ruft(p.Schliesse, beendet(1025, ergebnis.Vollstaendig, nil), nil)
	}

	p.ruft(p.BrichAb, beendet(1025, ergebnis.Vollstaendig, nil), nil)
	p.ruft(p.SetzeFort, beendet(1025, ergebnis.Vollstaendig, nil), nil)
	p.uebergibt(block(t, 1025, 1), 0, 0, beendet(1025, ergebnis.Vollstaendig, nil), modul.Zustandsfehler{})
	p.enthaelt(erstes, zweites, "analysis end [0,1025)complete")

	if p.ziel.angebote != 5 {
		t.Errorf("%d Angebote an das Ziel", p.ziel.angebote)
	}
}

func TestLeererLauf(t *testing.T) {
	p := startePegel(t, &ziel{})
	p.ruft(p.Schliesse, beendet(0, ergebnis.Vollstaendig, nil), nil)
	p.enthaelt("analysis end [0,0)complete")
}

func TestAbbruch(t *testing.T) {
	p := startePegel(t, &ziel{antwort: lehneAb(ergebnis.Rueckstau{}, 2)})
	p.uebergibt(block(t, 0, 1025), 0, 1025, aktiv(1025), nil)

	p.ruft(p.BrichAb, blockiert(lauf.Abbruch, 1025), nil)

	for range 2 {
		p.ruft(p.Schliesse, beendet(1025, ergebnis.Abgebrochen, nil), nil)
	}

	p.uebergibt(block(t, 1025, 1), 0, 0, beendet(1025, ergebnis.Abgebrochen, nil), modul.Zustandsfehler{})
	p.enthaelt(erstes, zweites+"*", "analysis end [0,1025)cancelled")
}

// TestAbbruchBeiRueckstau hält, dass ein Abbruch die zurückgehaltene Messung nicht verliert.
func TestAbbruchBeiRueckstau(t *testing.T) {
	p := startePegel(t, &ziel{antwort: lehneAb(ergebnis.Rueckstau{}, 0)})
	p.uebergibt(block(t, 0, 1025), 0, 1024, blockiert(lauf.Analyse, 1024), nil)
	p.ruft(p.BrichAb, beendet(1024, ergebnis.Abgebrochen, nil), nil)
	p.enthaelt(erstes, "analysis end [0,1024)cancelled")
}

func TestAusfall(t *testing.T) {
	ausfall := ergebnis.Ausgabefehler{Grund: "Platte voll"}

	t.Run("Messung", func(t *testing.T) {
		p := startePegel(t, &ziel{antwort: lehneAb(ausfall, 1)})
		ende := beendet(2048, ergebnis.Fehlerhaft, ausfall)

		p.uebergibt(block(t, 0, 3000), 0, 2048, ende, ausfall)
		p.uebergibt(block(t, 2048, 1), 0, 0, ende, modul.Zustandsfehler{})
		p.ruft(p.Schliesse, ende, ausfall)
		p.ruft(p.SetzeFort, ende, ausfall)
		p.enthaelt(erstes)

		if p.ziel.angebote != 2 {
			t.Errorf("%d Angebote, nach dem Ausfall sind keine zulässig", p.ziel.angebote)
		}
	})

	t.Run("Abschluss", func(t *testing.T) {
		p := startePegel(t, &ziel{antwort: lehneAb(ausfall, 0)})
		p.ruft(p.Schliesse, beendet(0, ergebnis.Fehlerhaft, ausfall), ausfall)
		p.enthaelt()
	})

	// Der Ausfall hat Vorrang vor einem Abbruch, dessen Abschluss noch nicht bestätigt ist.
	t.Run("nach Abbruch", func(t *testing.T) {
		p := startePegel(t, &ziel{antwort: func(nummer int, _ ergebnis.Datensatz) error {
			return []error{ergebnis.Rueckstau{}, ausfall}[nummer]
		}})
		p.ruft(p.BrichAb, blockiert(lauf.Abbruch, 0), nil)
		p.ruft(p.BrichAb, beendet(0, ergebnis.Fehlerhaft, ausfall), ausfall)
	})
}

func TestGrenze(t *testing.T) {
	grenze := ergebnis.Grenzfehler{Bedarf: 2, Frei: 1, Grenze: 3}

	t.Run("im Lauf", func(t *testing.T) {
		p := startePegel(t, &ziel{antwort: lehneAb(grenze, 1)})
		p.uebergibt(block(t, 0, 3000), 0, 2048, beendet(2048, ergebnis.Unvollstaendig, grenze), grenze)
		p.ruft(p.Schliesse, beendet(2048, ergebnis.Unvollstaendig, grenze), grenze)
		p.enthaelt(erstes, "analysis end [0,2048)incomplete")
	})

	t.Run("am Ende", func(t *testing.T) {
		p := startePegel(t, &ziel{antwort: lehneAb(grenze, 1)})
		p.uebergibt(block(t, 0, 1025), 0, 1025, aktiv(1025), nil)
		p.ruft(p.Schliesse, beendet(1025, ergebnis.Unvollstaendig, grenze), grenze)
		p.enthaelt(erstes, "analysis end [0,1025)incomplete")
	})

	t.Run("beim Abbruch", func(t *testing.T) {
		p := startePegel(t, &ziel{antwort: lehneAb(grenze, 1)})
		p.uebergibt(block(t, 0, 1025), 0, 1025, aktiv(1025), nil)
		p.ruft(p.BrichAb, beendet(1025, ergebnis.Abgebrochen, grenze), grenze)
		p.enthaelt(erstes, "analysis end [0,1025)cancelled")
	})

	// Der Modulfehler steht schon fest, als die Grenze die ausstehende Messung ablehnt.
	t.Run("nach Modulfehler", func(t *testing.T) {
		z := &ziel{antwort: lehneAb(grenze, 1)}
		p := starte(t, z, pegelmodul(t, "level", 1024), auftrag.Modulplan{
			Kennung: "probe", Plan: &probemodul{ende: errors.New("gescheitert"), stumm: true},
		})
		p.uebergibt(block(t, 0, 1025), 0, 1025, aktiv(1025), nil)
		p.ruft(p.Schliesse, beendet(1025, ergebnis.Fehlerhaft, lauf.Modulfehler{}), lauf.Modulfehler{})
		p.enthaelt(erstes, "analysis end [0,1025)failed")
	})

	t.Run("mit Rückstau beim Abschluss", func(t *testing.T) {
		p := startePegel(t, &ziel{antwort: func(nummer int, _ ergebnis.Datensatz) error {
			return []error{grenze, ergebnis.Rueckstau{}, nil}[nummer]
		}})
		offen := blockiert(lauf.Abschluss, 1024)
		offen.Diagnose = grenze

		p.uebergibt(block(t, 0, 1025), 0, 1024, offen, grenze)
		p.ruft(p.SetzeFort, beendet(1024, ergebnis.Unvollstaendig, grenze), grenze)
		p.enthaelt("analysis end [0,1024)incomplete")
	})

	// Beide Ausgaben eines Schritts stehen aus, die zweite passt nicht mehr und entfällt ohne Angebot.
	t.Run("mit weiteren Ausgaben", func(t *testing.T) {
		z := &ziel{antwort: lehneAb(grenze, 0)}
		p := starte(t, z, pegelmodul(t, "a", 1024), pegelmodul(t, "b", 1024))
		p.uebergibt(block(t, 0, 1024), 0, 1024, beendet(1024, ergebnis.Unvollstaendig, grenze), grenze)
		p.enthaelt("analysis end [0,1024)incomplete")
	})

	t.Run("auch für den Abschluss", func(t *testing.T) {
		p := startePegel(t, &ziel{antwort: lehneAb(grenze, 0, 1)})
		ende := beendet(1024, ergebnis.Fehlerhaft, ergebnis.Ausgabefehler{})
		p.uebergibt(block(t, 0, 1025), 0, 1024, ende, ergebnis.Ausgabefehler{})
		p.enthaelt()
	})
}

// TestAbgelehnterBlock verlangt, dass der Lauf nach jeder Ablehnung an derselben Stelle weiterläuft.
func TestAbgelehnterBlock(t *testing.T) {
	p := startePegel(t, &ziel{})
	p.uebergibt(block(t, 0, 10), 0, 10, aktiv(10), nil)

	fremd := func(aendere func(*audio.Kopf), kanaele int) *audio.Block {
		kopf := block(t, 10, 1).Kopf()
		aendere(&kopf)

		b, err := umwandlung.NeuerBlock(kopf, slices.Repeat([][]float64{{0}}, kanaele))
		if err != nil {
			t.Fatal(err)
		}

		return b
	}

	for name, fall := range map[string]struct {
		block *audio.Block
		ab    int
	}{
		"fehlt":                {nil, 0},
		"ohne Inhalt":          {&audio.Block{}, 0},
		"Position zu groß":     {block(t, 11, 1), 0},
		"schon verbraucht":     {block(t, 0, 10), 0},
		"Index am Ende":        {block(t, 0, 10), 10},
		"Index negativ":        {block(t, 11, 2), -1},
		"andere Rate":          {fremd(func(k *audio.Kopf) { k.Rate = 44_100 }, 1), 0},
		"anderer Abschnitt":    {fremd(func(k *audio.Kopf) { k.Abschnitt = "1" }, 1), 0},
		"anderer Strom":        {fremd(func(k *audio.Kopf) { k.Strom = "x" }, 1), 0},
		"falsche Kanalzahl":    {fremd(func(k *audio.Kopf) { k.Kanaele = []string{"L", "R"} }, 2), 0},
		"Index hinter Schluss": {block(t, 0, 10), 11},
	} {
		t.Run(name, func(t *testing.T) {
			q := *p
			q.t = t
			q.uebergibt(fall.block, fall.ab, 0, aktiv(10), audio.Eingabefehler{})
		})
	}

	p.uebergibt(block(t, 0, 1025), 10, 1015, aktiv(1025), nil)
	p.ruft(p.Schliesse, beendet(1025, ergebnis.Vollstaendig, nil), nil)
	p.enthaelt(erstes, zweites, "analysis end [0,1025)complete")
}

// TestAblehnungVorZustellung hält, dass ein unpassender Block auch Ausstehendes nicht anbietet.
func TestAblehnungVorZustellung(t *testing.T) {
	p := startePegel(t, &ziel{antwort: lehneAb(ergebnis.Rueckstau{}, 0)})
	p.uebergibt(block(t, 0, 1024), 0, 1024, blockiert(lauf.Analyse, 1024), nil)
	p.uebergibt(block(t, 0, 1024), 0, 0, blockiert(lauf.Analyse, 1024), audio.Eingabefehler{})
	p.enthaelt()
}

// TestBlockteilung verlangt dieselben Datensätze in derselben Reihenfolge. Drei Module mit verschiedenen
// Fenstern haben teils gleichzeitig, teils einzeln eine Ausgabe.
func TestBlockteilung(t *testing.T) {
	messe := func(teile ...int) []ergebnis.Datensatz {
		p := starte(t, &ziel{}, pegelmodul(t, "a", 1024), pegelmodul(t, "b", 300), pegelmodul(t, "c", 256))

		start := 0
		for _, n := range teile {
			p.uebergibt(block(t, int64(start), n), 0, n, aktiv(int64(start+n)), nil)
			start += n
		}

		p.ruft(p.Schliesse, beendet(1025, ergebnis.Vollstaendig, nil), nil)

		return p.ziel.bestaetigt
	}

	soll := messe(1025)
	if len(soll) != 2+4+5+1 {
		t.Fatalf("%d Datensätze", len(soll))
	}

	for _, teile := range [][]int{{1024, 1}, {63, 961, 1}, {299, 2, 724}, slices.Repeat([]int{1}, 1025)} {
		if ist := messe(teile...); !reflect.DeepEqual(soll, ist) {
			t.Errorf("%d Teile:\nSoll %+v\nIst  %+v", len(teile), soll, ist)
		}
	}
}

func TestDatensatz(t *testing.T) {
	z := &ziel{}
	s := neueSteuerung(z)

	kennung, err := s.Starte(plan(pegelmodul(t, "level", 1024)), ort(1024))
	if err != nil {
		t.Fatal(err)
	}

	if _, err := s.Uebergib(kennung, block(t, 1024, 1), 0); err != nil {
		t.Fatal(err)
	}

	if _, err := s.Schliesse(kennung); err != nil {
		t.Fatal(err)
	}

	soll := []ergebnis.Datensatz{
		{
			Auftrag: kennung, Modul: "level", Ereignis: "1024:0", Art: modul.ArtMessung, Abschnitt: "0",
			Start: 1024, Ende: 1025, Rate: 48_000, Kanal: 0, Ausfuehrung: ergebnis.Ausgefuehrt, Endgueltig: true,
			Werte: []modul.Messwert{
				modul.Gueltig("rms", "FS", 0), modul.Gueltig("peak", "FS", 0), modul.Undefiniert("rms_dbfs", "dBFS", "silence"),
			},
		},
		{
			Auftrag: kennung, Modul: "analysis", Ereignis: "end", Art: ergebnis.ArtAbschluss, Abschnitt: "0",
			Start: 1024, Ende: 1025, Rate: 48_000, Kanal: modul.OhneKanal, Ausfuehrung: ergebnis.Ausgefuehrt,
			Endgueltig: true, Abschluss: ergebnis.Vollstaendig,
		},
	}

	if !reflect.DeepEqual(soll, z.bestaetigt) {
		t.Errorf("\nSoll %+v\nIst  %+v", soll, z.bestaetigt)
	}
}

// TestModulfehler hält je Verstoß das Ende des Laufs. Vor und nach dem gescheiterten Modul läuft ein
// Pegelmodul. Das erste hat im zweiten Schritt eine Ausgabe, das andere ein angefangenes Fenster.
func TestModulfehler(t *testing.T) {
	gescheitert := errors.New("gescheitert")
	nimm := func(frames int, grund string) (modul.Fortschritt, error) {
		return modul.Fortschritt{Verbraucht: frames, Bedarf: modul.Bedarf{Frames: 1024, Grund: grund}}, nil
	}

	for name, fall := range map[string]struct {
		verarbeite func(aufruf, angeboten int) (modul.Fortschritt, error)
		ursache    error
		aufrufe    int
	}{
		"Fehler":      {func(int, int) (modul.Fortschritt, error) { return modul.Fortschritt{}, gescheitert }, gescheitert, 1},
		"ohne Grund":  {func(int, int) (modul.Fortschritt, error) { return nimm(0, "") }, lauf.Stillstand{}, 2},
		"zweimal mit": {func(int, int) (modul.Fortschritt, error) { return nimm(0, "x") }, lauf.Stillstand{Bedarf: "x"}, 3},
		"zu viel":     {func(_, n int) (modul.Fortschritt, error) { return nimm(n+1, "") }, nil, 2},
		"negativ":     {func(int, int) (modul.Fortschritt, error) { return nimm(-1, "") }, nil, 2},
		"mitten im Teil": {func(aufruf, _ int) (modul.Fortschritt, error) {
			if aufruf > 1 {
				return modul.Fortschritt{}, gescheitert
			}

			return nimm(1, "")
		}, gescheitert, 2},
	} {
		t.Run(name, func(t *testing.T) {
			m := &probemodul{verarbeite: func(aufruf, angeboten int) (modul.Fortschritt, error) {
				if aufruf == 0 {
					return nimm(angeboten, "")
				}

				return fall.verarbeite(aufruf, angeboten)
			}}
			p := starte(t, &ziel{}, pegelmodul(t, "level", 1024), auftrag.Modulplan{Kennung: "probe", Plan: m},
				pegelmodul(t, "lang", 4096))
			ende := beendet(2048, ergebnis.Fehlerhaft, lauf.Modulfehler{})

			p.uebergibt(block(t, 0, 3000), 0, 2048, ende, lauf.Modulfehler{})
			p.ruft(p.Schliesse, ende, lauf.Modulfehler{})
			p.enthaelt(erstes, "probe 0 [0,1024)", "level 1024:0 [1024,2048)", "lang 0:0 [0,2048)*",
				"analysis end [0,2048)failed")

			// ZUSAGE: Ein gescheitertes Modul erhält keinen weiteren Aufruf, auch keinen Abbruch.
			if m.aufrufe != fall.aufrufe || m.grund != "" {
				t.Errorf("Aufrufe: Soll %d, Ist %d, Abbruchgrund %q", fall.aufrufe, m.aufrufe, m.grund)
			}

			stand, _ := p.Beobachte(p.kennung)
			if f := new(lauf.Modulfehler); !errors.As(stand.Diagnose, f) || f.Modul != "probe" ||
				fall.ursache != nil && !errors.Is(f.Ursache, fall.ursache) {
				t.Errorf("Diagnose %+v", stand.Diagnose)
			}
		})
	}
}

// TestModulPausiert lässt ein Modul einmal mit Grund nichts verbrauchen und danach stückweise weiterlesen.
func TestModulPausiert(t *testing.T) {
	m := &probemodul{verarbeite: func(aufruf, angeboten int) (modul.Fortschritt, error) {
		if aufruf%2 == 0 {
			return modul.Fortschritt{Bedarf: modul.Bedarf{Grund: "wartet"}}, nil
		}

		return modul.Fortschritt{Verbraucht: min(angeboten, 2)}, nil
	}}
	p := starte(t, &ziel{}, auftrag.Modulplan{Kennung: "probe", Plan: m})
	p.uebergibt(block(t, 0, 5), 0, 5, aktiv(5), nil)
	p.enthaelt("probe 0 [0,2)", "probe 2 [2,4)", "probe 4 [4,5)")

	// Das Modul verwendet seine Werte erneut, die Steuerung hält eigene.
	for i, soll := range []float64{0, 2, 4} {
		if i >= len(p.ziel.bestaetigt) || p.ziel.bestaetigt[i].Werte[0].Zahl != soll {
			t.Errorf("Datensatz %d: %+v", i, p.ziel.bestaetigt)
		}
	}
}

func TestModulfehlerAmEnde(t *testing.T) {
	// Das Modul b scheitert im Schritt, a danach beim Teilstand.
	t.Run("nach Fehler im Schritt", func(t *testing.T) {
		p := starte(t, &ziel{},
			auftrag.Modulplan{Kennung: "a", Plan: &probemodul{ende: errors.New("gescheitert")}},
			auftrag.Modulplan{Kennung: "b", Plan: &probemodul{verarbeite: func(int, int) (modul.Fortschritt, error) {
				return modul.Fortschritt{}, errors.New("gescheitert")
			}}})

		_, err := p.Uebergib(p.kennung, block(t, 0, 10), 0)
		if f := new(lauf.Modulfehler); !errors.As(err, f) || f.Modul != "b" {
			t.Errorf("Diagnose %v", err)
		}
	})

	t.Run("zwei Module", func(t *testing.T) {
		p := starte(t, &ziel{},
			auftrag.Modulplan{Kennung: "a", Plan: &probemodul{ende: errors.New("gescheitert")}},
			auftrag.Modulplan{Kennung: "b", Plan: &probemodul{ende: errors.New("gescheitert")}})

		stand, _ := p.Schliesse(p.kennung)
		if f := new(lauf.Modulfehler); !errors.As(stand.Diagnose, f) || f.Modul != "a" {
			t.Errorf("Diagnose %v", stand.Diagnose)
		}
	})

	// ZUSAGE: Eine bei Rückstau zurückgehaltene Messung bleibt erhalten, wenn danach ein Modul scheitert.
	t.Run("nach Rückstau", func(t *testing.T) {
		z := &ziel{antwort: lehneAb(ergebnis.Rueckstau{}, 0)}
		p := starte(t, z, pegelmodul(t, "level", 1024), auftrag.Modulplan{
			Kennung: "probe", Plan: &probemodul{ende: errors.New("gescheitert"), stumm: true},
		})
		p.uebergibt(block(t, 0, 1024), 0, 1024, blockiert(lauf.Analyse, 1024), nil)
		p.ruft(p.Schliesse, beendet(1024, ergebnis.Fehlerhaft, lauf.Modulfehler{}), lauf.Modulfehler{})
		p.enthaelt(erstes, "analysis end [0,1024)failed")
	})

	for name, fall := range map[string]struct {
		aufruf func(*probe) func(string) (lauf.Stand, error)
		rest   string
	}{
		"Schliesse": {func(p *probe) func(string) (lauf.Stand, error) { return p.Schliesse }, "level 0:0 [0,10)"},
		"BrichAb":   {func(p *probe) func(string) (lauf.Stand, error) { return p.BrichAb }, "level 0:0 [0,10)*"},
	} {
		t.Run(name, func(t *testing.T) {
			m := &probemodul{ende: errors.New("gescheitert")}
			p := starte(t, &ziel{}, pegelmodul(t, "level", 1024), auftrag.Modulplan{Kennung: "probe", Plan: m})
			p.uebergibt(block(t, 0, 10), 0, 10, aktiv(10), nil)
			p.ruft(fall.aufruf(p), beendet(10, ergebnis.Fehlerhaft, lauf.Modulfehler{}), lauf.Modulfehler{})
			p.enthaelt("probe 0 [0,10)", fall.rest, "analysis end [0,10)failed")
		})
	}
}

func TestStartAbgelehnt(t *testing.T) {
	voll := ergebnis.Grenzfehler{Bedarf: 1}
	gut := pegelmodul(t, "level", 1024)

	for name, fall := range map[string]struct {
		ziel    *ziel
		plan    auftrag.Plan
		ort     audio.Ort
		kennung string
		soll    error
	}{
		"ohne Modul":      {&ziel{}, plan(), ort(0), "A", modul.Konfigurationsfehler{}},
		"andere Rate":     {&ziel{}, plan(gut), audio.Ort{Strom: "s", Abschnitt: "0", Rate: 44_100}, "A", audio.Eingabefehler{}},
		"ohne Abschnitt":  {&ziel{}, plan(gut), audio.Ort{Strom: "s", Rate: 48_000}, "A", audio.Eingabefehler{}},
		"Modul scheitert": {&ziel{}, plan(gut, auftrag.Modulplan{Plan: &probemodul{starten: voll}}), ort(0), "A", lauf.Modulfehler{}},
		"kein Platz":      {&ziel{eroeffne: voll}, plan(gut), ort(0), "A", voll},
		"leere Kennung":   {&ziel{}, plan(gut), ort(0), "", errors.New("")},
	} {
		t.Run(name, func(t *testing.T) {
			s := steuerung.NeueSteuerung(dienst(fall.ziel), func() string { return fall.kennung })

			kennung, err := s.Starte(fall.plan, fall.ort)
			if kennung != "" || err == nil || !hatArt(err, fall.soll) {
				t.Errorf("Soll %T, Ist %q und %v", fall.soll, kennung, err)
			}

			if stand, bekannt := s.Beobachte(fall.kennung); bekannt {
				t.Errorf("Lauf besteht: %+v", stand)
			}
		})
	}
}

// hatArt sucht die Art des Solls in der Fehlerkette.
func hatArt(err, soll error) bool {
	for ; err != nil; err = errors.Unwrap(err) {
		if reflect.TypeOf(err) == reflect.TypeOf(soll) {
			return true
		}
	}

	return false
}

func TestUnbekannt(t *testing.T) {
	p := startePegel(t, &ziel{})
	p.kennung = "fremd"

	if _, bekannt := p.Beobachte("fremd"); bekannt {
		t.Error("beobachtet")
	}

	if r, err := p.Uebergib("fremd", block(t, 0, 1), 0); err != (lauf.Unbekannt{Kennung: "fremd"}) || r != (lauf.Rueckgabe{}) {
		t.Errorf("Uebergib: %+v, %v", r, err)
	}

	for _, aufruf := range []func(string) (lauf.Stand, error){p.Schliesse, p.BrichAb, p.SetzeFort} {
		if stand, err := aufruf("fremd"); err != (lauf.Unbekannt{Kennung: "fremd"}) || stand != (lauf.Stand{}) {
			t.Errorf("%+v, %v", stand, err)
		}
	}
}

// TestZweiLaeufe verschränkt zwei Läufe an einem Ziel, einer davon endet vorzeitig.
func TestZweiLaeufe(t *testing.T) {
	p := startePegel(t, &ziel{})

	zweiter, err := p.Starte(plan(pegelmodul(t, "level", 1024)), ort(0))
	if err != nil || zweiter == p.kennung {
		t.Fatalf("Kennung %q: %v", zweiter, err)
	}

	p.uebergibt(block(t, 0, 1000), 0, 1000, aktiv(1000), nil)

	q := *p
	q.kennung = zweiter
	q.uebergibt(block(t, 0, 10), 0, 10, aktiv(10), nil)
	q.ruft(q.BrichAb, beendet(10, ergebnis.Abgebrochen, nil), nil)

	p.uebergibt(block(t, 1000, 25), 0, 25, aktiv(1025), nil)
	p.ruft(p.Schliesse, beendet(1025, ergebnis.Vollstaendig, nil), nil)
	p.enthaelt("level 0:0 [0,10)*", "analysis end [0,10)cancelled", erstes, zweites, "analysis end [0,1025)complete")
}

// TestErsetzen hält, dass nur ein beendeter Lauf weicht und jede Ablehnung ihn bestehen lässt.
func TestErsetzen(t *testing.T) {
	p := startePegel(t, &ziel{})
	neu := plan(pegelmodul(t, "level", 1024))
	neu.Ersetzt = p.kennung

	lehneAb := func(was string, soll error) {
		t.Helper()

		if kennung, err := p.Starte(neu, ort(0)); kennung != "" || !hatArt(err, soll) {
			t.Errorf("%s: Soll %T, Ist %q und %v", was, soll, kennung, err)
		}

		if _, besteht := p.Beobachte(p.kennung); !besteht {
			t.Errorf("%s: alter Lauf fehlt", was)
		}
	}

	lehneAb("aktiver Lauf", lauf.Aktiv{})

	// Auch ein Lauf mit ausstehendem Abschluss ist nicht beendet.
	p.ziel.antwort = func(int, ergebnis.Datensatz) error { return ergebnis.Rueckstau{} }
	p.ruft(p.Schliesse, blockiert(lauf.Abschluss, 0), nil)
	lehneAb("ausstehender Abschluss", lauf.Aktiv{})

	p.ziel.antwort = nil
	p.ruft(p.Schliesse, beendet(0, ergebnis.Vollstaendig, nil), nil)

	p.ziel.eroeffne = ergebnis.Grenzfehler{}
	lehneAb("kein Platz", ergebnis.Grenzfehler{})

	p.ziel.eroeffne, p.ziel.angelegt = nil, nil

	kennung, err := p.Starte(neu, ort(0))
	if err != nil {
		t.Fatal(err)
	}

	if _, besteht := p.Beobachte(p.kennung); besteht {
		t.Error("ersetzter Lauf besteht")
	}

	if stand, besteht := p.Beobachte(kennung); !besteht || stand != aktiv(0) {
		t.Errorf("neuer Lauf: %v, %+v", besteht, stand)
	}

	if soll := [][2]string{{kennung, p.kennung}}; !reflect.DeepEqual(soll, p.ziel.angelegt) {
		t.Errorf("angelegt: Soll %q, Ist %q", soll, p.ziel.angelegt)
	}

	if _, err := p.Starte(neu, ort(0)); !hatArt(err, lauf.Unbekannt{}) {
		t.Errorf("erneut ersetzt: Ist %v", err)
	}
}

// TestGleichzeitigesEnde lässt Abschluss, Abbruch und Übergabe um denselben Lauf laufen. Es gewinnt genau ein
// Ende, und alle sehen dasselbe.
func TestGleichzeitigesEnde(t *testing.T) {
	gewonnen := map[ergebnis.Abschluss]int{}

	for range 200 {
		p := startePegel(t, &ziel{})
		p.uebergibt(block(t, 0, 1000), 0, 1000, aktiv(1000), nil)

		var (
			gruppe sync.WaitGroup
			start  = make(chan struct{})
			enden  [6]lauf.Stand
		)

		rest := block(t, 1000, 25)

		for i := range enden {
			gruppe.Go(func() {
				<-start

				aufruf := p.Schliesse
				if i%2 == 0 {
					aufruf = p.BrichAb
				}

				enden[i], _ = aufruf(p.kennung)
			})
		}

		gruppe.Go(func() {
			<-start

			r, err := p.Uebergib(p.kennung, rest, 0)
			if (err != nil) != (r.Verbraucht == 0) {
				t.Errorf("verbraucht %d: %v", r.Verbraucht, err)
			}
		})

		close(start)
		gruppe.Wait()

		for _, stand := range enden {
			if stand != enden[0] || stand.Phase != lauf.Beendet {
				t.Fatalf("Enden %+v", enden)
			}
		}

		letzter := p.ziel.bestaetigt[len(p.ziel.bestaetigt)-1]

		abschluesse := 0
		for _, d := range p.ziel.bestaetigt {
			if d.Art == ergebnis.ArtAbschluss {
				abschluesse++
			}
		}

		if abschluesse != 1 || letzter.Abschluss != enden[0].Ende || letzter.Ende != enden[0].Position {
			t.Fatalf("%d Abschlüsse, zuletzt %+v, Stand %+v", abschluesse, letzter, enden[0])
		}

		gewonnen[letzter.Abschluss]++
	}

	t.Logf("Enden: %v", gewonnen)
}

// TestBeobachtenWartetNicht hält das Ziel an und beobachtet den Lauf währenddessen.
func TestBeobachtenWartetNicht(t *testing.T) {
	angeboten, weiter := make(chan struct{}), make(chan struct{})
	p := startePegel(t, &ziel{antwort: func(int, ergebnis.Datensatz) error {
		angeboten <- struct{}{}
		<-weiter

		return nil
	}})

	b := block(t, 0, 1024)
	fertig := make(chan struct{})

	go func() {
		defer close(fertig)

		if _, err := p.Uebergib(p.kennung, b, 0); err != nil {
			t.Error(err)
		}
	}()

	<-angeboten

	// Der laufende Schritt ist noch nicht im Stand.
	if stand, _ := p.Beobachte(p.kennung); stand != aktiv(0) {
		t.Errorf("Ist %+v", stand)
	}

	close(weiter)
	<-fertig

	if stand, _ := p.Beobachte(p.kennung); stand != aktiv(1024) {
		t.Errorf("Ist %+v", stand)
	}
}
