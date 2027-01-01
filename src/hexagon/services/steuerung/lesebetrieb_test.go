package steuerung_test

import (
	"errors"
	"reflect"
	"slices"
	"strconv"
	"sync"
	"testing"
	"time"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/lauf"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driven"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/analyse/pegel"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/steuerung"
)

var (
	_ driven.Audioquellen = (*quelle)(nil)
	_ driven.Audioquelle  = (*quelle)(nil)
)

// quelle liefert ihre Lesungen der Reihe nach, danach das Ende oder den Fehler. Sie ist zugleich das Angebot
// mit einer einzigen Quelle.
type quelle struct {
	oeffnen  error
	lesungen []audio.Lesung
	fehler   error
	laenge   int64
	start    int64
	// vorher läuft zu Beginn jeder Leseanforderung mit deren Nummer ab null.
	vorher func(nummer int)

	anforderungen, schliessungen int
}

func (q *quelle) Oeffne(string) (driven.Audioquelle, error) {
	if q.oeffnen != nil {
		return nil, q.oeffnen
	}

	return q, nil
}

func (q *quelle) Profil() auftrag.Quellprofil {
	return auftrag.Quellprofil{Eingang: eingang(), Laenge: q.laenge}
}

func (q *quelle) Ort() audio.Ort { return ort(q.start) }

func (q *quelle) Lies() (audio.Lesung, error) {
	nummer := q.anforderungen
	q.anforderungen++

	if q.vorher != nil {
		q.vorher(nummer)
	}

	if nummer < len(q.lesungen) {
		return q.lesungen[nummer], nil
	}

	return audio.Lesung{Ende: q.fehler == nil}, q.fehler
}

func (q *quelle) Schliesse() { q.schliessungen++ }

// planer bindet feste Module an das Quellprofil.
type planer struct {
	module []auftrag.Modulplan
	fehler error
	wunsch auftrag.Auftrag
}

func (p *planer) Plane(wunsch auftrag.Auftrag) (auftrag.Plan, error) {
	p.wunsch = wunsch

	return auftrag.Plan{Quelle: wunsch.Quelle, Module: p.module}, p.fehler
}

// leseprobe ist ein Lauf im Lesebetrieb.
type leseprobe struct {
	*probe
	*steuerung.Lesebetrieb

	quelle *quelle
}

func starteQuelle(t *testing.T, z *ziel, q *quelle, module ...auftrag.Modulplan) *leseprobe {
	t.Helper()

	s := neueSteuerung(z)
	betrieb := steuerung.NeuerLesebetrieb(s, &planer{module: module}, q)

	kennung, plan, err := betrieb.StarteQuelle("da", auftrag.Auftrag{})
	if err != nil || plan.Quelle != q.Profil() {
		t.Fatalf("Plan %+v: %v", plan, err)
	}

	return &leseprobe{&probe{s, t, z, kennung}, betrieb, q}
}

func startePegelquelle(t *testing.T, z *ziel, q *quelle) *leseprobe {
	t.Helper()

	return starteQuelle(t, z, q, pegelmodul(t, "level", 1024))
}

// gelesen hält Leseanforderungen und Freigaben gegen das Soll.
func (p *leseprobe) gelesen(anforderungen, schliessungen int) {
	p.t.Helper()

	if q := p.quelle; q.anforderungen != anforderungen || q.schliessungen != schliessungen {
		p.t.Errorf("%d Anforderungen, %d Freigaben, Soll %d und %d",
			q.anforderungen, q.schliessungen, anforderungen, schliessungen)
	}
}

func bloecke(t *testing.T, start int64, laengen ...int) []audio.Lesung {
	t.Helper()

	var lesungen []audio.Lesung

	for _, n := range laengen {
		lesungen = append(lesungen, audio.Lesung{Block: block(t, start, n)})
		start += int64(n)
	}

	return lesungen
}

func fehlstelle(t *testing.T, start, dauer int64) audio.Lesung {
	t.Helper()

	l, err := audio.NeueLuecke(ort(start), dauer)
	if err != nil {
		t.Fatal(err)
	}

	return audio.Lesung{Luecke: l}
}

// TestLesebetrieb verlangt für jede Blockteilung dieselben Datensätze wie bei direkter Übergabe.
func TestLesebetrieb(t *testing.T) {
	direkt := startePegel(t, &ziel{})
	direkt.uebergibt(block(t, 0, 1025), 0, 1025, aktiv(1025), nil)
	direkt.ruft(direkt.Schliesse, beendet(1025, ergebnis.Vollstaendig, nil), nil)

	for _, laengen := range [][]int{{1024, 1}, {1025}, {1, 1024}, slices.Repeat([]int{1}, 1025)} {
		for _, laenge := range []int64{1025, auftrag.UnbekannteLaenge} {
			t.Run(strconv.Itoa(len(laengen))+" Blöcke, Länge "+strconv.FormatInt(laenge, 10), func(t *testing.T) {
				p := startePegelquelle(t, &ziel{}, &quelle{laenge: laenge, lesungen: bloecke(t, 0, laengen...)})

				for range 2 {
					p.ruft(p.Lies, beendet(1025, ergebnis.Vollstaendig, nil), nil)
				}

				p.gelesen(len(laengen)+1, 1)

				if !reflect.DeepEqual(direkt.ziel.bestaetigt, p.ziel.bestaetigt) {
					t.Errorf("Soll %+v, Ist %+v", direkt.ziel.bestaetigt, p.ziel.bestaetigt)
				}
			})
		}
	}
}

// TestLeereQuelle folgt LH-FA-01: null Samples ergeben nur den Abschluss.
func TestLeereQuelle(t *testing.T) {
	p := startePegelquelle(t, &ziel{}, &quelle{})
	p.ruft(p.Lies, beendet(0, ergebnis.Vollstaendig, nil), nil)
	p.enthaelt("analysis end [0,0)complete")
	p.gelesen(1, 1)
}

// TestQuelleMitVersatz zählt die zugesagte Länge ab dem ersten Frame der Quelle.
func TestQuelleMitVersatz(t *testing.T) {
	p := startePegelquelle(t, &ziel{}, &quelle{start: 100, laenge: 20, lesungen: bloecke(t, 100, 20)})
	p.ruft(p.Lies, beendet(120, ergebnis.Vollstaendig, nil), nil)
	p.enthaelt("level 100:0 [100,120)", "analysis end [100,120)complete")
}

// TestRueckstauBeimLesen hält, dass der Dienst bei Rückstau nichts anfordert und den Rest eines Blocks behält.
func TestRueckstauBeimLesen(t *testing.T) {
	z := &ziel{antwort: lehneAb(ergebnis.Rueckstau{}, 0, 1, 4, 5)}
	p := startePegelquelle(t, z, &quelle{laenge: 1030, lesungen: bloecke(t, 0, 1025, 5)})

	for range 2 {
		p.ruft(p.Lies, blockiert(lauf.Analyse, 1024), nil)
		p.gelesen(1, 0)
	}

	for range 2 {
		p.ruft(p.Lies, blockiert(lauf.Abschluss, 1030), nil)
		p.gelesen(3, 1)
	}

	p.ruft(p.Lies, beendet(1030, ergebnis.Vollstaendig, nil), nil)
	p.gelesen(3, 1)
	p.enthaelt(erstes, "level 1024:0 [1024,1030)", "analysis end [0,1030)complete")
}

// TestRueckstauAmBlockende hält, dass der Dienst auch ohne Rest im Block bei Rückstau nichts anfordert.
func TestRueckstauAmBlockende(t *testing.T) {
	z := &ziel{antwort: lehneAb(ergebnis.Rueckstau{}, 0, 1)}
	p := startePegelquelle(t, z, &quelle{laenge: 1025, lesungen: bloecke(t, 0, 1024, 1)})

	for range 2 {
		p.ruft(p.Lies, blockiert(lauf.Analyse, 1024), nil)
		p.gelesen(1, 0)
	}

	p.ruft(p.Lies, beendet(1025, ergebnis.Vollstaendig, nil), nil)
}

// TestAbbruchBeimLesen bricht während der zweiten Leseanforderung ab. Der Block daraus geht noch ein, eine
// dritte Anforderung folgt nicht. Die Anforderung dauert lang genug, dass der Abbruch verlangt ist.
func TestAbbruchBeimLesen(t *testing.T) {
	var (
		gruppe  sync.WaitGroup
		p       *leseprobe
		abbruch = make(chan struct{})
	)

	q := &quelle{laenge: auftrag.UnbekannteLaenge, lesungen: bloecke(t, 0, slices.Repeat([]int{1}, 100)...)}
	q.vorher = func(nummer int) {
		if nummer == 1 {
			close(abbruch)
			time.Sleep(300 * time.Millisecond)
		}
	}
	p = startePegelquelle(t, &ziel{}, q)

	gruppe.Go(func() {
		<-abbruch

		if stand, err := p.BrichAb(p.kennung); err != nil || stand.Ende != ergebnis.Abgebrochen {
			t.Errorf("Ist %+v, %v", stand, err)
		}
	})

	stand, err := p.Lies(p.kennung)
	gruppe.Wait()

	p.stimmt(beendet(2, ergebnis.Abgebrochen, nil), stand, nil, err)
	p.ruft(p.Lies, beendet(2, ergebnis.Abgebrochen, nil), nil)
	p.gelesen(2, 1)
}

// TestAbbruchVorDemLesen gibt die Quelle frei, ohne sie anzufordern.
func TestAbbruchVorDemLesen(t *testing.T) {
	p := startePegelquelle(t, &ziel{}, &quelle{laenge: 5, lesungen: bloecke(t, 0, 5)})
	p.ruft(p.BrichAb, beendet(0, ergebnis.Abgebrochen, nil), nil)
	p.ruft(p.Lies, beendet(0, ergebnis.Abgebrochen, nil), nil)
	p.gelesen(0, 1)
}

// TestBetriebsart hält nach SPEC-044 je Lauf genau eine Betriebsart. Eine Ablehnung verändert den Lauf nicht.
func TestBetriebsart(t *testing.T) {
	falsch := modul.Konfigurationsfehler{}

	p := startePegelquelle(t, &ziel{}, &quelle{laenge: 1025, lesungen: bloecke(t, 0, 1025)})
	p.uebergibt(block(t, 0, 5), 0, 0, aktiv(0), falsch)
	p.ruft(p.Schliesse, aktiv(0), falsch)
	p.gelesen(0, 0)
	p.ruft(p.Lies, beendet(1025, ergebnis.Vollstaendig, nil), nil)
	p.uebergibt(block(t, 1025, 5), 0, 0, beendet(1025, ergebnis.Vollstaendig, nil), modul.Zustandsfehler{})
	p.ruft(p.Schliesse, beendet(1025, ergebnis.Vollstaendig, nil), nil)

	direkt := startePegel(t, &ziel{})
	betrieb := steuerung.NeuerLesebetrieb(direkt.Steuerung, &planer{}, &quelle{})
	direkt.ruft(betrieb.Lies, aktiv(0), falsch)
	direkt.uebergibt(block(t, 0, 5), 0, 5, aktiv(5), nil)

	if _, err := betrieb.Lies("fehlt"); !errors.As(err, new(lauf.Unbekannt)) {
		t.Errorf("unbekannter Lauf: %v", err)
	}
}

// TestSchliesseStelltZu hält, dass nach dem Ende der Quelle auch Schliesse Ausstehendes zustellt.
func TestSchliesseStelltZu(t *testing.T) {
	p := startePegelquelle(t, &ziel{antwort: lehneAb(ergebnis.Rueckstau{}, 0)}, &quelle{})
	p.ruft(p.Lies, blockiert(lauf.Abschluss, 0), nil)
	p.ruft(p.Schliesse, beendet(0, ergebnis.Vollstaendig, nil), nil)
}

// TestLuecke folgt LH-FA-02.a und SPEC-050: Das angefangene Fenster verfällt, das nächste beginnt am Ende der
// Lücke. Zwei Module mit verschiedenen Fenstern bleiben an derselben Position.
func TestLuecke(t *testing.T) {
	lesungen := slices.Concat(
		bloecke(t, 0, 1000), []audio.Lesung{fehlstelle(t, 1000, 24)}, bloecke(t, 1024, 700, 400),
		[]audio.Lesung{fehlstelle(t, 2124, 1), fehlstelle(t, 2125, 5)},
	)
	p := starteQuelle(t, &ziel{}, &quelle{laenge: 2130, lesungen: lesungen},
		pegelmodul(t, "lang", 1024), pegelmodul(t, "kurz", 600))

	p.ruft(p.Lies, beendet(2130, ergebnis.Vollstaendig, nil), nil)
	p.enthaelt(
		"kurz 0:0 [0,600)", "lang gap:1000 [1000,1024)", "kurz gap:1000 [1000,1024)",
		"kurz 1024:0 [1024,1624)", "lang 1024:0 [1024,2048)",
		"lang gap:2124 [2124,2125)", "kurz gap:2124 [2124,2125)", "lang gap:2125 [2125,2130)", "kurz gap:2125 [2125,2130)",
		"analysis end [0,2130)complete",
	)
}

// TestBedarfNachLuecke hält, dass der erste Schritt nach einer Lücke am ersten Fenster endet, auch wenn der Hop
// länger als das Fenster ist.
func TestBedarfNachLuecke(t *testing.T) {
	plan, err := pegel.Modul{}.Planen(eingang(), map[string]float64{pegel.SchluesselFenster: 10, pegel.SchluesselHop: 100})
	if err != nil {
		t.Fatal(err)
	}

	lesungen := slices.Concat(bloecke(t, 0, 20), []audio.Lesung{fehlstelle(t, 20, 10)}, bloecke(t, 30, 70))
	p := starteQuelle(t, &ziel{antwort: lehneAb(ergebnis.Rueckstau{}, 2)}, &quelle{laenge: 100, lesungen: lesungen},
		auftrag.Modulplan{Kennung: "level", Plan: plan})

	p.ruft(p.Lies, blockiert(lauf.Analyse, 40), nil)
	p.enthaelt("level 0:0 [0,10)", "level gap:20 [20,30)")
}

// lueckenmodul scheitert an einer Lücke.
type lueckenmodul struct{ probemodul }

func (l *lueckenmodul) Starten(o audio.Ort) (modul.Instanz, error) {
	_, err := l.probemodul.Starten(o)

	return l, err
}

func (*lueckenmodul) Luecke(audio.Luecke) ([]modul.Ausgabe, error) { return nil, errors.New("Lücke") }

// sparmodul verwendet den Speicher seiner Lückenmeldung beim Abbruch erneut.
type sparmodul struct{ probemodul }

func (s *sparmodul) Starten(o audio.Ort) (modul.Instanz, error) {
	_, err := s.probemodul.Starten(o)

	return s, err
}

func (s *sparmodul) Luecke(l audio.Luecke) ([]modul.Ausgabe, error) {
	s.werte[0].Zahl = 7

	return []modul.Ausgabe{{Ereignis: "gap", Art: modul.ArtLuecke, Ende: l.Dauer(), Werte: s.werte}}, nil
}

func (s *sparmodul) Abbrechen(string, int64) ([]modul.Ausgabe, error) {
	s.werte[0].Zahl = -1

	return nil, nil
}

// TestLueckenmeldungGehoertDemLauf hält, dass eine bei Rückstau zurückgehaltene Meldung unverändert ankommt.
func TestLueckenmeldungGehoertDemLauf(t *testing.T) {
	q := &quelle{laenge: 10, lesungen: []audio.Lesung{fehlstelle(t, 0, 10)}}
	z := &ziel{antwort: lehneAb(ergebnis.Rueckstau{}, 0)}
	p := starteQuelle(t, z, q, auftrag.Modulplan{Kennung: "probe", Plan: &sparmodul{}})

	p.ruft(p.Lies, blockiert(lauf.Analyse, 10), nil)
	p.ruft(p.BrichAb, beendet(10, ergebnis.Abgebrochen, nil), nil)

	if len(z.bestaetigt) != 2 || z.bestaetigt[0].Werte[0].Zahl != 7 {
		t.Errorf("Ist %+v", z.bestaetigt)
	}
}

// TestModulfehlerAnLuecke beendet den Lauf hinter der Lücke, das andere Modul liefert seine Meldung noch.
func TestModulfehlerAnLuecke(t *testing.T) {
	q := &quelle{laenge: 30, lesungen: []audio.Lesung{fehlstelle(t, 0, 10)}}
	p := starteQuelle(t, &ziel{}, q, auftrag.Modulplan{Kennung: "probe", Plan: &lueckenmodul{}}, pegelmodul(t, "level", 1024))

	p.ruft(p.Lies, beendet(10, ergebnis.Fehlerhaft, lauf.Modulfehler{}), lauf.Modulfehler{})
	p.enthaelt("level gap:0 [0,10)", "analysis end [0,10)failed")
	p.gelesen(1, 1)
}

// TestRueckstauAnLuecke hält, dass die Meldung der Lücke bei Rückstau erhalten bleibt.
func TestRueckstauAnLuecke(t *testing.T) {
	q := &quelle{laenge: 10, lesungen: []audio.Lesung{fehlstelle(t, 0, 10)}}
	p := startePegelquelle(t, &ziel{antwort: lehneAb(ergebnis.Rueckstau{}, 0)}, q)

	p.ruft(p.Lies, blockiert(lauf.Analyse, 10), nil)
	p.gelesen(1, 0)
	p.ruft(p.Lies, beendet(10, ergebnis.Vollstaendig, nil), nil)
	p.enthaelt("level gap:0 [0,10)", "analysis end [0,10)complete")
}

// TestLesefehlerImLauf folgt SPEC-052: Angefangene Fenster sind nicht endgültig, der Abschluss ist fehlerhaft.
// Dasselbe gilt für Lesungen, die nicht zum Lauf passen.
func TestLesefehlerImLauf(t *testing.T) {
	fremd := audio.Lesung{Luecke: fehlstelle(t, 2000, 5).Luecke}

	for name, fall := range map[string]struct {
		folge  []audio.Lesung
		fehler error
		code   string
		// lesungen zählt die Anforderungen nach dem ersten Block.
		lesungen int
	}{
		"Quelle scheitert":      {nil, errors.New("Gerät fehlt"), "SPEC-012 INVALID_INPUT", 1},
		"Ursache mit Code":      {nil, ergebnis.Ausgabefehler{}, "SPEC-015 OUTPUT_FAILED", 1},
		"leerer Block":          {[]audio.Lesung{{Block: new(audio.Block)}}, nil, "SPEC-012 INVALID_INPUT", 1},
		"leere Lesung":          {[]audio.Lesung{{}}, nil, "SPEC-012 INVALID_INPUT", 1},
		"Block mit Ende":        {[]audio.Lesung{{Block: block(t, 1025, 5), Ende: true}}, nil, "SPEC-012 INVALID_INPUT", 1},
		"Block ohne Anschluss":  {bloecke(t, 1026, 5), nil, "SPEC-012 INVALID_INPUT", 1},
		"Block doppelt":         {bloecke(t, 1024, 5), nil, "SPEC-012 INVALID_INPUT", 1},
		"Lücke ohne Anschluss":  {[]audio.Lesung{fremd}, nil, "SPEC-012 INVALID_INPUT", 1},
		"Ende vor der Länge":    {nil, nil, "SPEC-012 INVALID_INPUT", 1},
		"Ende hinter der Länge": {bloecke(t, 1025, 2000), nil, "SPEC-012 INVALID_INPUT", 2},
	} {
		t.Run(name, func(t *testing.T) {
			q := &quelle{laenge: 2000, lesungen: append(bloecke(t, 0, 1025), fall.folge...), fehler: fall.fehler}
			if name == "Block mit Ende" {
				q.laenge = 1025
			}

			p := startePegelquelle(t, &ziel{}, q)

			position := int64(1025)
			if fall.lesungen == 2 {
				position = 3025
			}

			for range 2 {
				p.ruft(p.Lies, beendet(position, ergebnis.Fehlerhaft, lauf.Lesefehler{}), lauf.Lesefehler{})
			}

			p.gelesen(1+fall.lesungen, 1)

			stand, _ := p.Beobachte(p.kennung)
			if f := new(lauf.Lesefehler); !errors.As(stand.Diagnose, f) || f.Position != position || f.Code() != fall.code {
				t.Errorf("Diagnose %v, Code %s", stand.Diagnose, f.Code())
			}

			if errors.As(stand.Diagnose, new(audio.Eingabefehler)) {
				t.Error("Ursache steht in der Fehlerkette")
			}

			if fall.lesungen == 1 {
				p.enthaelt(erstes, zweites+"*", "analysis end [0,1025)failed")
			}
		})
	}
}

// TestLaengengrenze folgt SPEC-026: Überschreitet die Quelle im Lauf ihre Grenze, ist der Abschluss unvollständig.
func TestLaengengrenze(t *testing.T) {
	q := &quelle{laenge: auftrag.UnbekannteLaenge, lesungen: bloecke(t, 0, 1025), fehler: audio.Laengengrenze{Grenze: 9}}
	p := startePegelquelle(t, &ziel{}, q)

	p.ruft(p.Lies, beendet(1025, ergebnis.Unvollstaendig, lauf.Lesefehler{}), lauf.Lesefehler{})
	p.enthaelt(erstes, zweites+"*", "analysis end [0,1025)incomplete")

	stand, _ := p.Beobachte(p.kennung)
	if f := new(lauf.Lesefehler); !errors.As(stand.Diagnose, f) || f.Code() != "SPEC-014 LIMIT_REACHED" {
		t.Errorf("Diagnose %v", stand.Diagnose)
	}
}

// TestModulfehlerAnLaengengrenze hält, dass ein Modulfehler im Teilstand wie beim Abbruch den Lauf fehlerhaft
// macht.
func TestModulfehlerAnLaengengrenze(t *testing.T) {
	q := &quelle{laenge: auftrag.UnbekannteLaenge, lesungen: bloecke(t, 0, 5), fehler: audio.Laengengrenze{Grenze: 9}}
	p := starteQuelle(t, &ziel{}, q, auftrag.Modulplan{Kennung: "probe", Plan: &probemodul{ende: errors.New("x")}})

	p.ruft(p.Lies, beendet(5, ergebnis.Fehlerhaft, lauf.Modulfehler{}), lauf.Modulfehler{})
}

// TestAbbruchBeimZustellen verlangt den Abbruch, während der Lesebetrieb nach einem Rückstau zustellt. Eine
// weitere Leseanforderung folgt nicht.
func TestAbbruchBeimZustellen(t *testing.T) {
	var gruppe sync.WaitGroup

	abbruch := make(chan struct{})
	z := &ziel{antwort: func(nummer int, _ ergebnis.Datensatz) error {
		switch nummer {
		case 0:
			return ergebnis.Rueckstau{}
		case 1:
			close(abbruch)
			time.Sleep(300 * time.Millisecond)
		}

		return nil
	}}
	p := startePegelquelle(t, z, &quelle{laenge: 2048, lesungen: bloecke(t, 0, 1024, 1024)})
	p.ruft(p.Lies, blockiert(lauf.Analyse, 1024), nil)

	gruppe.Go(func() {
		<-abbruch

		if _, err := p.BrichAb(p.kennung); err != nil {
			t.Error(err)
		}
	})

	stand, err := p.Lies(p.kennung)
	gruppe.Wait()

	p.stimmt(beendet(1024, ergebnis.Abgebrochen, nil), stand, nil, err)
	p.gelesen(1, 1)
	p.enthaelt(erstes, "analysis end [0,1024)cancelled")
}

// TestAblehnungImBlock hält, dass auch ein vom Modul abgelehnter Block der Quelle den Lauf beendet.
func TestAblehnungImBlock(t *testing.T) {
	m := &probemodul{verarbeite: func(aufruf, angeboten int) (modul.Fortschritt, error) {
		if aufruf == 1 {
			return modul.Fortschritt{}, audio.Eingabefehler{Kanal: audio.OhneKanal, Grund: "Block"}
		}

		return modul.Fortschritt{Verbraucht: angeboten}, nil
	}}
	p := starteQuelle(t, &ziel{}, &quelle{laenge: 10, lesungen: bloecke(t, 0, 5, 5)}, auftrag.Modulplan{Kennung: "probe", Plan: m})

	stand, err := p.Lies(p.kennung)
	if stand.Ende != ergebnis.Fehlerhaft || err == nil {
		t.Errorf("Ist %+v, %v", stand, err)
	}

	p.gelesen(2, 1)
}

// TestZielausfallBeimLesen hält, dass ein ausgefallenes Ziel das Lesen beendet und die Quelle freigibt.
func TestZielausfallBeimLesen(t *testing.T) {
	for name, fall := range map[string]struct {
		fehler error
		ende   ergebnis.Abschluss
	}{
		"Ausfall": {ergebnis.Ausgabefehler{}, ergebnis.OhneAbschluss},
		"Grenze":  {ergebnis.Grenzfehler{}, ergebnis.Unvollstaendig},
	} {
		t.Run(name, func(t *testing.T) {
			q := &quelle{laenge: 4096, lesungen: bloecke(t, 0, 2048, 2048)}
			p := startePegelquelle(t, &ziel{antwort: lehneAb(fall.fehler, 0)}, q)

			stand, err := p.Lies(p.kennung)
			if stand.Phase != lauf.Beendet || stand.Position != 1024 || stand.Ende != fall.ende && fall.ende != "" ||
				reflect.TypeOf(err) != reflect.TypeOf(fall.fehler) {
				t.Errorf("Ist %+v, %v", stand, err)
			}

			p.gelesen(1, 1)
		})
	}
}

// TestAusfallImAbschluss folgt der zweiten Variante der Vertragsprobe aus SPEC-044: Nach dem Ende der Quelle
// scheitert das Ziel am Restfenster, der Ergebnisstrom bleibt ohne Abschluss.
func TestAusfallImAbschluss(t *testing.T) {
	z := &ziel{antwort: lehneAb(ergebnis.Ausgabefehler{}, 1, 2)}
	p := startePegelquelle(t, z, &quelle{laenge: 1025, lesungen: bloecke(t, 0, 1024, 1)})

	if _, err := p.Lies(p.kennung); !errors.As(err, new(ergebnis.Ausgabefehler)) {
		t.Errorf("Ist %v", err)
	}

	p.enthaelt(erstes)
	p.gelesen(3, 1)
}

// TestStartAusQuelleAbgelehnt hält, dass nach jeder Ablehnung kein Lauf besteht und die Quelle frei ist.
func TestStartAusQuelleAbgelehnt(t *testing.T) {
	for name, fall := range map[string]struct {
		quelle quelle
		planer planer
		anlage error
		art    error
		// schliessungen ist null, wenn keine Quelle entstanden ist.
		schliessungen int
	}{
		"Quelle": {quelle: quelle{oeffnen: audio.Eingabefehler{}}, art: audio.Eingabefehler{}},
		"Plan":   {planer: planer{fehler: modul.Konfigurationsfehler{}}, art: modul.Konfigurationsfehler{}, schliessungen: 1},
		"Modul": {
			planer: planer{module: []auftrag.Modulplan{{Kennung: "probe", Plan: &probemodul{starten: errors.New("x")}}}},
			art:    lauf.Modulfehler{}, schliessungen: 1,
		},
		"Ziel": {
			planer: planer{module: []auftrag.Modulplan{{Kennung: "probe", Plan: &probemodul{}}}},
			anlage: ergebnis.Ausgabefehler{}, art: ergebnis.Ausgabefehler{}, schliessungen: 1,
		},
	} {
		t.Run(name, func(t *testing.T) {
			s := neueSteuerung(&ziel{eroeffne: fall.anlage})

			kennung, _, err := steuerung.NeuerLesebetrieb(s, &fall.planer, &fall.quelle).StarteQuelle("da", auftrag.Auftrag{})
			if !hatArt(err, fall.art) || kennung != "" || fall.quelle.schliessungen != fall.schliessungen {
				t.Errorf("Kennung %q, %d Freigaben, %T %v", kennung, fall.quelle.schliessungen, err, err)
			}

			if _, besteht := s.Beobachte("A1"); besteht {
				t.Error("Lauf besteht")
			}
		})
	}
}

// TestQuellprofilAnPlanung hält, dass die Planung das Profil der Quelle und den übrigen Auftrag erhält.
func TestQuellprofilAnPlanung(t *testing.T) {
	p := &planer{module: []auftrag.Modulplan{pegelmodul(t, "level", 1024)}}
	wunsch := auftrag.Auftrag{Module: []auftrag.Modulwahl{{Kennung: "level"}}, Ergebnisplatz: 7}

	_, _, err := steuerung.NeuerLesebetrieb(neueSteuerung(&ziel{}), p, &quelle{laenge: 9}).StarteQuelle("da", wunsch)

	wunsch.Quelle = auftrag.Quellprofil{Eingang: eingang(), Laenge: 9}
	if err != nil || !reflect.DeepEqual(wunsch, p.wunsch) {
		t.Errorf("Soll %+v, Ist %+v, %v", wunsch, p.wunsch, err)
	}
}
