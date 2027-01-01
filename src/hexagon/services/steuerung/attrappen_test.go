package steuerung_test

import (
	"fmt"
	"slices"
	"strconv"
	"sync"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/umwandlung"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/analyse/pegel"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/ergebnisse"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/steuerung"
)

// ziel nimmt Datensätze an, solange antwort sie nicht ablehnt.
type ziel struct {
	eroeffne error
	// antwort entscheidet über das Angebot mit der fortlaufenden Nummer ab null.
	antwort func(nummer int, d ergebnis.Datensatz) error

	sperre     sync.Mutex
	angebote   int
	bestaetigt []ergebnis.Datensatz
	// angelegt nennt je Anlage den neuen und den ersetzten Auftrag.
	angelegt [][2]string
}

func (z *ziel) Eroeffne(auftrag, ersetzt string) error {
	z.sperre.Lock()
	defer z.sperre.Unlock()

	z.angelegt = append(z.angelegt, [2]string{auftrag, ersetzt})

	return z.eroeffne
}

func (z *ziel) Veroeffentliche(d ergebnis.Datensatz) error {
	z.sperre.Lock()
	nummer := z.angebote
	z.angebote++
	z.sperre.Unlock()

	if z.antwort != nil {
		if err := z.antwort(nummer, d); err != nil {
			return err
		}
	}

	z.sperre.Lock()
	defer z.sperre.Unlock()

	z.bestaetigt = append(z.bestaetigt, d.Kopie())

	return nil
}

func (z *ziel) Stand(kennung string) (ergebnis.Stand, bool) {
	var eigene []ergebnis.Datensatz

	for _, d := range z.bestaetigt {
		if d.Auftrag == kennung {
			eigene = append(eigene, d)
		}
	}

	return ergebnis.Stand{Anzahl: len(eigene), Datensaetze: slices.Values(eigene)}, len(eigene) > 0
}

// kurz nennt je Datensatz Modul, Ereignis, Intervall und Ende. Ein Stern steht für nicht endgültig.
func (z *ziel) kurz() []string {
	zeilen := make([]string, 0, len(z.bestaetigt))

	for _, d := range z.bestaetigt {
		zeile := fmt.Sprintf("%s %s [%d,%d)%s", d.Modul, d.Ereignis, d.Start, d.Ende, d.Abschluss)
		if !d.Endgueltig {
			zeile += "*"
		}

		zeilen = append(zeilen, zeile)
	}

	return zeilen
}

// lehneAb lehnt die Angebote mit den Nummern ab.
func lehneAb(err error, nummern ...int) func(int, ergebnis.Datensatz) error {
	return func(nummer int, _ ergebnis.Datensatz) error {
		if slices.Contains(nummern, nummer) {
			return err
		}

		return nil
	}
}

func dienst(z *ziel) *ergebnisse.Dienst { return ergebnisse.NeuerDienst(z, z, z) }

func neueSteuerung(z *ziel) *steuerung.Steuerung {
	var (
		sperre sync.Mutex
		anzahl int
	)

	return steuerung.NeueSteuerung(dienst(z), func() string {
		sperre.Lock()
		defer sperre.Unlock()

		anzahl++

		return "A" + strconv.Itoa(anzahl)
	})
}

func eingang() modul.Eingang { return modul.Eingang{Rate: 48_000, Kanaele: 1} }

func ort(start int64) audio.Ort {
	return audio.Ort{Strom: "s", Abschnitt: "0", Start: start, Rate: eingang().Rate}
}

// pegelmodul plant das Pegelmodul unter einer eigenen Kennung mit gleichem Fenster und Hop.
func pegelmodul(t testing.TB, kennung string, fenster int) auftrag.Modulplan {
	t.Helper()

	plan, err := pegel.Modul{}.Planen(eingang(), map[string]float64{
		pegel.SchluesselFenster: float64(fenster), pegel.SchluesselHop: float64(fenster),
	})
	if err != nil {
		t.Fatal(err)
	}

	return auftrag.Modulplan{Kennung: kennung, Plan: plan}
}

func plan(module ...auftrag.Modulplan) auftrag.Plan {
	return auftrag.Plan{Quelle: auftrag.Quellprofil{Eingang: eingang(), Laenge: auftrag.UnbekannteLaenge}, Module: module}
}

// block liefert die Frames [start,start+frames) des Signals aus SPEC-050.
func block(t testing.TB, start int64, frames int) *audio.Block {
	t.Helper()

	werte := make([]float64, frames)
	for i := range werte {
		if n := start + int64(i); n < 1024 {
			werte[i] = [...]float64{-0.5, 0, 0.5, 0}[n%4]
		}
	}

	b, err := umwandlung.NeuerBlock(audio.Kopf{
		Ort: ort(start), Kanaele: []string{"M"}, Quelle: audio.Zeitbezug{Quellrate: eingang().Rate},
	}, [][]float64{werte})
	if err != nil {
		t.Fatal(err)
	}

	return b
}

// probemodul liefert nach jedem verbrauchten Ausschnitt eine Ausgabe, soweit verarbeite nichts anderes sagt.
type probemodul struct {
	modul.Plan
	modul.Instanz

	latenz     int64
	starten    error
	verarbeite func(aufruf, angeboten int) (modul.Fortschritt, error)
	ende       error
	// stumm unterdrückt die Ausgaben.
	stumm bool

	// aufrufe zählt Aufrufe von Verarbeiten ohne Fehler.
	aufrufe int
	// grund ist der Abbruchgrund, den die Steuerung genannt hat.
	grund    string
	position int64
	// werte verwendet das Modul für jede Ausgabe erneut.
	werte []modul.Messwert
}

func (p *probemodul) Angaben() modul.Angaben {
	return modul.Angaben{Eingang: eingang(), Latenz: p.latenz}
}

func (p *probemodul) Starten(o audio.Ort) (modul.Instanz, error) {
	p.position = o.Start
	p.werte = []modul.Messwert{modul.Gueltig("position", "frames", 0)}

	return p, p.starten
}

func (p *probemodul) Verarbeiten(b *audio.Block, ab int) (modul.Fortschritt, error) {
	f := modul.Fortschritt{Verbraucht: b.Frames() - ab}

	if p.verarbeite != nil {
		var err error
		if f, err = p.verarbeite(p.aufrufe, b.Frames()-ab); err != nil {
			return f, err
		}
	}

	p.aufrufe++
	start := p.position
	p.position += int64(f.Verbraucht)

	if f.Verbraucht > 0 && !p.stumm {
		p.werte[0].Zahl = float64(start)
		f.Ausgaben = []modul.Ausgabe{{
			Ereignis: strconv.FormatInt(start, 10), Art: modul.ArtMessung, Start: start, Ende: p.position, Werte: p.werte,
		}}
	}

	return f, nil
}

func (p *probemodul) Abschliessen() ([]modul.Ausgabe, error) { return nil, p.ende }

func (p *probemodul) Abbrechen(grund string, _ int64) ([]modul.Ausgabe, error) {
	p.grund = grund

	return nil, p.ende
}
