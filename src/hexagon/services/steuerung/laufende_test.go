package steuerung_test

import (
	"errors"
	"fmt"
	"runtime"
	"sync"
	"testing"
	"time"
	"weak"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/lauf"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
)

// TestFehlercode hält die Codes der Modulfehler. Die Ursache ist nicht in der Fehlerkette, damit ein
// Aufrufer sie nicht für die Ablehnung eines Blocks hält.
func TestFehlercode(t *testing.T) {
	for soll, ursache := range map[string]error{
		"SPEC-088 NO_PROGRESS":    lauf.Stillstand{},
		"SPEC-122 MODULE_FAILED":  errors.New("gescheitert"),
		"SPEC-011 INVALID_CONFIG": modul.Konfigurationsfehler{},
		"SPEC-014 LIMIT_REACHED":  fmt.Errorf("im Modul: %w", ergebnis.Grenzfehler{}),
		"SPEC-012 INVALID_INPUT":  audio.Eingabefehler{},
	} {
		f := lauf.Modulfehler{Modul: "probe", Ursache: ursache}
		if f.Code() != soll {
			t.Errorf("Soll %s, Ist %s", soll, f.Code())
		}

		if errors.As(f, new(audio.Eingabefehler)) {
			t.Error("Ursache steht in der Fehlerkette")
		}
	}
}

// laufende ist ein Weg, auf dem ein Lauf mit einem Probemodul endet.
type laufende struct {
	antwort func(int, ergebnis.Datensatz) error
	modul   error
	abbruch bool
	// offen heißt, dass der Abschluss am Ende noch aussteht.
	offen bool
}

// fuehreAus startet den Lauf, übergibt zehn Frames und beendet ihn. Das Probemodul hält danach nur noch der
// Lauf oder der Aufrufer.
func (l laufende) fuehreAus(t *testing.T, m *probemodul) *probe {
	t.Helper()

	m.ende = l.modul
	p := starte(t, &ziel{antwort: l.antwort}, auftrag.Modulplan{Kennung: "probe", Plan: m})
	_, _ = p.Uebergib(p.kennung, block(t, 0, 10), 0)

	aufruf := p.Schliesse
	if l.abbruch {
		aufruf = p.BrichAb
	}

	if stand, _ := aufruf(p.kennung); stand.Phase == lauf.Analyse || stand.Blockiert != l.offen {
		t.Fatalf("Ist %+v", stand)
	}

	return p
}

// TestAusfuehrungsstatus hält je Ende den Status des Abschlusses, beim Abbruch auch den genannten Grund.
func TestAusfuehrungsstatus(t *testing.T) {
	for name, fall := range map[string]struct {
		laufende
		art    ergebnis.Abschluss
		status ergebnis.Ausfuehrung
		grund  string
	}{
		"Abschluss":   {laufende{}, ergebnis.Vollstaendig, ergebnis.Ausgefuehrt, ""},
		"Abbruch":     {laufende{abbruch: true}, ergebnis.Abgebrochen, ergebnis.Ausgefuehrt, "cancelled"},
		"Modulfehler": {laufende{modul: errors.New("x")}, ergebnis.Fehlerhaft, ergebnis.TechnischerFehler, ""},
		"Grenze": {
			laufende{antwort: lehneAb(ergebnis.Grenzfehler{}, 0)}, ergebnis.Unvollstaendig, ergebnis.Ausgefuehrt, "",
		},
	} {
		t.Run(name, func(t *testing.T) {
			m := &probemodul{}
			p := fall.fuehreAus(t, m)

			d := p.ziel.bestaetigt[len(p.ziel.bestaetigt)-1]
			if d.Abschluss != fall.art || d.Ausfuehrung != fall.status || m.grund != fall.grund {
				t.Errorf("Ist %s, %s, Grund %q", d.Abschluss, d.Ausfuehrung, m.grund)
			}
		})
	}
}

// TestFreigabe hält, dass ein beendeter Lauf seine Modulinstanzen nicht mehr hält.
func TestFreigabe(t *testing.T) {
	for name, fall := range map[string]laufende{
		"Abschluss":   {},
		"Abbruch":     {abbruch: true},
		"Modulfehler": {modul: errors.New("x")},
		"Grenze":      {antwort: lehneAb(ergebnis.Grenzfehler{}, 0)},
		"Ausfall":     {antwort: lehneAb(ergebnis.Ausgabefehler{}, 0)},
		"Rückstau":    {antwort: lehneAb(ergebnis.Rueckstau{}, 1), offen: true},
	} {
		t.Run(name, func(t *testing.T) {
			m := &probemodul{}
			instanz := weak.Make(m)
			p := fall.fuehreAus(t, m)

			runtime.GC()

			if instanz.Value() != nil {
				t.Error("Instanz ist noch erreichbar")
			}

			runtime.KeepAlive(p)
		})
	}
}

// TestGleichzeitigerStart legt Läufe gleichzeitig an und verlangt jeden davon.
func TestGleichzeitigerStart(t *testing.T) {
	s := neueSteuerung(&ziel{})
	gut := plan(pegelmodul(t, "level", 16))

	var gruppe sync.WaitGroup

	for range 8 {
		gruppe.Go(func() {
			for range 500 {
				kennung, err := s.Starte(gut, ort(0))
				if _, bekannt := s.Beobachte(kennung); err != nil || !bekannt {
					t.Errorf("Lauf %q fehlt: %v", kennung, err)
				}
			}
		})
	}

	gruppe.Wait()
}

// TestAufrufeNacheinander hält das Ziel an und ruft denselben Lauf erneut auf. Das zweite Angebot kommt erst
// nach der Antwort auf das erste.
func TestAufrufeNacheinander(t *testing.T) {
	for name, aufruf := range map[string]func(*probe) (lauf.Stand, error){
		"SetzeFort": func(p *probe) (lauf.Stand, error) { return p.SetzeFort(p.kennung) },
		"Schliesse": func(p *probe) (lauf.Stand, error) { return p.Schliesse(p.kennung) },
		"BrichAb":   func(p *probe) (lauf.Stand, error) { return p.BrichAb(p.kennung) },
	} {
		t.Run(name, func(t *testing.T) {
			angeboten, weiter := make(chan struct{}, 8), make(chan struct{})
			p := startePegel(t, &ziel{antwort: func(int, ergebnis.Datensatz) error {
				angeboten <- struct{}{}
				<-weiter

				return nil
			}})
			b := block(t, 0, 1024)

			var gruppe sync.WaitGroup

			gruppe.Go(func() { _, _ = p.Uebergib(p.kennung, b, 0) })
			<-angeboten
			gruppe.Go(func() { _, _ = aufruf(p) })

			select {
			case <-angeboten:
				t.Error("zweites Angebot während des ersten")
			case <-time.After(50 * time.Millisecond):
			}

			close(weiter)
			gruppe.Wait()
		})
	}
}

// TestPhaseWaehrendZustellung hält das Ziel beim Abschluss an. Die Phase ist dann schon zu beobachten.
func TestPhaseWaehrendZustellung(t *testing.T) {
	angeboten, weiter := make(chan struct{}), make(chan struct{})
	p := startePegel(t, &ziel{antwort: func(int, ergebnis.Datensatz) error {
		angeboten <- struct{}{}
		<-weiter

		return nil
	}})

	var gruppe sync.WaitGroup

	gruppe.Go(func() { _, _ = p.Schliesse(p.kennung) })
	<-angeboten

	if stand, _ := p.Beobachte(p.kennung); stand != (lauf.Stand{Phase: lauf.Abschluss}) {
		t.Errorf("Ist %+v", stand)
	}

	close(weiter)
	gruppe.Wait()
}
