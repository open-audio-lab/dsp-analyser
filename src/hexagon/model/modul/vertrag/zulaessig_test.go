package vertrag_test

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul/vertrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/umwandlung"
)

// durchgaenge meldet jeden Durchgang durch die Schwelle nach oben im ersten Kanal. Zahl und Ort der Messungen hängen
// vom Signal ab, die Kennungen zählen über eine Lücke hinweg fort, einen Teilstand gibt es nicht.
type durchgaenge struct {
	schwelle float64
	// umfang ersetzt die Obergrenze des Moduls.
	umfang func(frames int64) int64
}

func (durchgaenge) Profil() modul.Profil {
	p := zaehler{}.Profil()
	p.Kennung = "crossings"
	p.Parameter, p.Bedingungen = nil, nil

	return p
}

func (d durchgaenge) Planen(eingang modul.Eingang, werte map[string]float64) (modul.Plan, error) {
	if _, err := d.Profil().Binde(eingang, werte); err != nil {
		return nil, err
	}

	return durchgangsplan{eingang, d.schwelle, d.umfang}, nil
}

type durchgangsplan struct {
	eingang  modul.Eingang
	schwelle float64
	umfang   func(frames int64) int64
}

func (p durchgangsplan) Angaben() modul.Angaben {
	return modul.Angaben{Eingang: p.eingang, Werte: map[string]float64{}, Latenz: 1}
}

// Umfang ist eine Obergrenze, denn die Zahl der Durchgänge ergibt erst das Signal.
func (p durchgangsplan) Umfang(frames int64) modul.Umfang {
	if p.umfang != nil {
		frames = p.umfang(frames)
	}

	return modul.Umfang{Ausgaben: frames, Werte: frames}
}

func (p durchgangsplan) Starten(ort audio.Ort) (modul.Instanz, error) {
	l := &durchgangslauf{eingang: p.eingang, schwelle: p.schwelle}
	if err := l.Zuruecksetzen(ort); err != nil {
		return nil, err
	}

	return l, nil
}

type durchgangslauf struct {
	eingang  modul.Eingang
	verlauf  modul.Verlauf
	schwelle float64
	vorher   float64
	nummer   int
}

func (l *durchgangslauf) ausgabe(art modul.Art, start, ende int64, werte ...modul.Messwert) modul.Ausgabe {
	l.nummer++

	return modul.Ausgabe{
		Ereignis: strconv.Itoa(l.nummer), Art: art, Start: start, Ende: ende, Kanal: modul.OhneKanal, Werte: werte,
	}
}

func (l *durchgangslauf) Verarbeiten(block *audio.Block, ab int) (modul.Fortschritt, error) {
	frames, err := l.verlauf.Angebot(block, ab)
	if err != nil {
		return modul.Fortschritt{}, err
	}

	var ausgaben []modul.Ausgabe

	for i, wert := range umwandlung.Anhaengen(nil, block, 0, ab, ab+frames) {
		if l.vorher < l.schwelle && wert >= l.schwelle {
			ort := l.verlauf.Position() + int64(i)
			position := modul.Gueltig("position", "frames", float64(ort))
			ausgaben = append(ausgaben, l.ausgabe(modul.ArtMessung, ort, ort+1, position))
		}

		l.vorher = wert
	}

	l.verlauf.Weiter(frames)

	return modul.Fortschritt{Verbraucht: frames, Ausgaben: ausgaben}, nil
}

func (l *durchgangslauf) Luecke(luecke audio.Luecke) ([]modul.Ausgabe, error) {
	start := l.verlauf.Position()
	if err := l.verlauf.Ueberspringe(luecke); err != nil {
		return nil, err
	}

	l.vorher = 0

	return []modul.Ausgabe{l.ausgabe(modul.ArtLuecke, start, l.verlauf.Position())}, nil
}

func (l *durchgangslauf) Abschliessen() ([]modul.Ausgabe, error) {
	l.verlauf.Beende()

	return nil, nil
}

func (l *durchgangslauf) Abbrechen(grund string, position int64) ([]modul.Ausgabe, error) {
	_, err := l.verlauf.BrichAb(grund, position)

	return nil, err
}

func (l *durchgangslauf) Zuruecksetzen(ort audio.Ort) error {
	verlauf, err := modul.NeuerVerlauf(l.eingang, ort)
	if err != nil {
		return err
	}

	l.verlauf, l.vorher, l.nummer = verlauf, 0, 0

	return nil
}

// TestDurchgaenge belegt, dass der Vertrag ein Modul zulässt, dessen Messungen vom Signal abhängen.
func TestDurchgaenge(t *testing.T) {
	p := probe()
	p.OhneTeilstand = true
	vertrag.Pruefe(t, durchgaenge{}, p)
}

// TestUmfangZuKlein verlangt einen Befund, wenn die Obergrenze nur bei einer Länge oder einem Signal
// nicht stimmt.
func TestUmfangZuKlein(t *testing.T) {
	p := probe()
	p.OhneTeilstand = true

	// Die Probe ist 4096 Frames lang.
	abweichend := func(stelle, ersatz int64) func(frames int64) int64 {
		return func(frames int64) int64 {
			if frames == stelle {
				return ersatz
			}

			return frames
		}
	}

	for name, fall := range map[string]struct {
		umfang func(frames int64) int64
		soll   string
	}{
		"endet nach der Probenlänge": {
			func(frames int64) int64 { return min(frames, 1500) }, "Umfang: bei 12288 Frames angegeben",
		},
		"reicht nur für ein Signal": {
			func(frames int64) int64 { return frames/7 + 2 }, "Umfang: bei 4096 Frames angegeben",
		},
		"fällt in der Probe":      {abweichend(3000, 2000), "Umfang: bei 3000 Frames {"},
		"fällt nach Verdopplung":  {abweichend(8193, 8000), "Umfang: bei 8193 Frames {"},
		"zu hoch vor Verdopplung": {abweichend(8191, 9000), "Umfang: bei 8192 Frames {"},
		"fällt bei großer Länge":  {abweichend(1<<39, 1<<38), "Umfang: bei 549755813888 Frames {"},
	} {
		befunde := vertrag.Befunde(durchgaenge{umfang: fall.umfang}, p)
		if !slices.ContainsFunc(befunde, func(b string) bool { return strings.HasPrefix(b, fall.soll) }) {
			t.Errorf("%s: Soll %q, Ist %q", name, fall.soll, befunde)
		}
	}
}

// TestOhneFund belegt, dass der Vertrag ein Modul zulässt, das im Testsignal nichts findet. Ohne die
// Ausnahme meldet er die fehlenden Messungen.
func TestOhneFund(t *testing.T) {
	p := probe()
	p.OhneTeilstand = true

	if befunde := vertrag.Befunde(durchgaenge{schwelle: 2}, p); len(befunde) != 2 {
		t.Errorf("Soll je Kanal einen Befund, Ist %q", befunde)
	}

	p.OhneMessung = true
	vertrag.Pruefe(t, durchgaenge{schwelle: 2}, p)
}

// TestBefundeBegrenzt hält Zahl und Länge der Befunde bei einem Fehler an jedem Frame.
func TestBefundeBegrenzt(t *testing.T) {
	befunde := vertrag.Befunde(zaehler{"misst zu spät"}, probe())
	if len(befunde) > 10*21 {
		t.Errorf("%d Befunde", len(befunde))
	}

	for _, befund := range befunde {
		if len(befund) > 1100 {
			t.Errorf("Befund mit %d Bytes", len(befund))
		}
	}
}
