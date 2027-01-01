package vertrag_test

import (
	"maps"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul/vertrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/umwandlung"
)

// zaehler zählt Frames nach SPEC-059. Fehler nennt den eingebauten Verstoß, leer heißt keiner.
type zaehler struct{ fehler string }

func (z zaehler) Profil() modul.Profil {
	p := modul.Profil{
		Kennung: "counter", Name: "Zähler", Version: "1",
		Anschluesse: []modul.Anschluss{
			{Name: "audio", Richtung: modul.Eingehend, Einheit: "FS"},
			{Name: "count", Richtung: modul.Ausgehend, Einheit: "frames"},
		},
		Parameter: []modul.Parameter{
			{Schluessel: "scale", Name: "Faktor", Einheit: "1", Vorgabe: 1, Kleinster: 1, Groesster: 4},
			{Schluessel: "offset", Name: "Oberer Faktor", Einheit: "1", Vorgabe: 4, Kleinster: 1, Groesster: 4},
		},
		Bedingungen:  []string{"Faktor höchstens so groß wie oberer Faktor"},
		Kanaele:      modul.Bereich{Kleinster: 1, Groesster: 8},
		Raten:        modul.Bereich{Kleinster: 8_000, Groesster: 192_000},
		Samplefaehig: true,
	}

	if z.fehler == "ohne Version" {
		p.Version = ""
	}

	if z.fehler == "Vorgabe außerhalb" {
		p.Parameter[0].Vorgabe = 9
	}

	if z.fehler == "ohne Anzeigename" {
		p.Name = ""
	}

	if z.fehler == "Parameter namenlos" {
		p.Parameter[0].Name = ""
	}

	if z.fehler == "Name doppelt" {
		p.Parameter[1].Name = p.Parameter[0].Name
		p.Bedingungen = nil
	}

	if z.fehler == "Bedingung ohne Namen" {
		p.Bedingungen = []string{"scale höchstens Oberer Faktor"}
	}

	if z.fehler == "ohne Einheit" {
		p.Parameter[0].Einheit = ""
	}

	return p
}

func (z zaehler) Planen(eingang modul.Eingang, werte map[string]float64) (modul.Plan, error) {
	wirksam, err := z.Profil().Binde(eingang, werte)
	if err != nil && z.fehler != "plant alles" {
		return nil, err
	}

	return &plan{z.fehler, eingang, wirksam, &lauf{}}, nil
}

type plan struct {
	fehler  string
	eingang modul.Eingang
	werte   map[string]float64
	geteilt *lauf
}

func (p *plan) Angaben() modul.Angaben {
	werte := maps.Clone(p.werte)
	if p.fehler == "Werte offen" {
		werte = p.werte
	}

	return modul.Angaben{Eingang: p.eingang, Werte: werte}
}

// Umfang ist die eine Messung am Ende, auch nach null Frames.
func (p *plan) Umfang(frames int64) modul.Umfang {
	switch {
	case p.fehler == "Umfang ohne Ausgaben":
		return modul.Umfang{Werte: 1}
	case p.fehler == "Umfang ohne Werte":
		return modul.Umfang{Ausgaben: 1}
	case p.fehler == "leerer Lauf fehlt" && frames == 0:
		return modul.Umfang{}
	case p.fehler == "Umfang schrumpft":
		return modul.Umfang{Ausgaben: 1 << 50, Werte: 1<<50 - frames}
	case p.fehler == "Umfang läuft über" && frames > 1<<31:
		return modul.Umfang{Ausgaben: -1, Werte: -1}
	default:
		return modul.Umfang{Ausgaben: 1, Werte: 1}
	}
}

func (p *plan) Starten(ort audio.Ort) (modul.Instanz, error) {
	l := &lauf{fehler: p.fehler, eingang: p.eingang}
	if p.fehler == "geteilte Instanz" {
		l = p.geteilt
		l.eingang = p.eingang
	}

	if err := l.Zuruecksetzen(ort); err != nil && p.fehler != "startet überall" {
		return nil, err
	}

	return l, nil
}

type lauf struct {
	fehler   string
	eingang  modul.Eingang
	verlauf  modul.Verlauf
	start    int64
	frames   int64
	pausiert bool
	block    *audio.Block
}

func (l *lauf) Verarbeiten(block *audio.Block, ab int) (modul.Fortschritt, error) {
	frei, err := l.verlauf.Angebot(block, ab)

	switch {
	case err != nil && l.fehler == "nimmt frühere Frames" && block.Ort().Start < l.verlauf.Position():
		return modul.Fortschritt{Verbraucht: 1}, nil
	case err != nil && l.fehler == "nimmt jeden Block":
		return modul.Fortschritt{Verbraucht: 1}, nil
	case err != nil:
		return modul.Fortschritt{}, err
	case l.fehler == "Abbruch des Programms":
		panic("Fehler im Modul")
	case l.fehler == "ohne Fortschritt":
		return modul.Fortschritt{}, nil
	case l.fehler == "wartet immer":
		return modul.Fortschritt{Bedarf: modul.Bedarf{Grund: "Eingang fehlt"}}, nil
	case l.fehler == "wartet einmal" && !l.pausiert:
		l.pausiert = true

		return modul.Fortschritt{Bedarf: modul.Bedarf{Grund: "Ausgabe blockiert"}}, nil
	case l.fehler == "verbraucht zu viel":
		return modul.Fortschritt{Verbraucht: frei + 1}, nil
	case l.fehler == "zählt Blöcke":
		l.frames++
	case l.fehler == "ändert Samples":
		block.Kanal(0)[ab] = 0.125
	}

	l.pausiert = false

	// Weniger als angeboten, damit der Rest erneut kommt.
	frames := min(frei, 100)
	l.verlauf.Weiter(frames)
	l.frames += int64(frames)

	switch l.fehler {
	case "behält Blöcke":
		l.block = block
	case "negativer Bedarf":
		return modul.Fortschritt{Verbraucht: frames, Bedarf: modul.Bedarf{Frames: -7}}, nil
	case "misst zu spät":
		a := l.stand("")
		a.Ereignis += ":" + strconv.FormatInt(a.Ende, 10)

		return modul.Fortschritt{Verbraucht: frames, Ausgaben: []modul.Ausgabe{a}}, nil
	}

	return modul.Fortschritt{Verbraucht: frames}, nil
}

func (l *lauf) stand(vorbehalt string) modul.Ausgabe {
	ende := l.verlauf.Position()
	if l.fehler == "Intervall zu lang" {
		ende++
	}

	kennung, kanal, zahl := strconv.FormatInt(l.start, 10), modul.OhneKanal, float64(l.frames)

	switch {
	case l.fehler == "wiederholt Kennung":
		kennung = "0"
	case l.fehler == "Kanal fehlt":
		kanal = 0
	case l.block != nil:
		n := l.block.Frames()
		zahl = umwandlung.Anhaengen(nil, l.block, 0, n-1, n)[0]
	}

	return modul.Ausgabe{
		Ereignis: kennung, Art: modul.ArtMessung,
		Start: l.start, Ende: ende, Kanal: kanal,
		Werte: []modul.Messwert{modul.Gueltig("frames", "frames", zahl)}, Vorbehalt: vorbehalt,
	}
}

func (l *lauf) Luecke(luecke audio.Luecke) ([]modul.Ausgabe, error) {
	ort := luecke.Ort()
	if l.fehler == "Lücke woanders" && ort.Abschnitt == "1" ||
		l.fehler == "Lücke in fremdem Strom" && ort.Strom == "fremd" ||
		l.fehler == "Lücke mit fremder Rate" && ort.Rate != l.eingang.Rate ||
		l.fehler == "Lücke zu früh" && ort.Start < l.verlauf.Position() {
		return nil, nil
	}

	vorher := l.stand("")

	start := l.verlauf.Position()
	if err := l.verlauf.Ueberspringe(luecke); err != nil {
		return nil, err
	}

	if l.fehler == "zählt über die Lücke" {
		vorher.Werte = nil
	} else {
		l.frames = 0
	}

	l.start = l.verlauf.Position()

	if l.fehler == "Lücke nicht markiert" {
		return []modul.Ausgabe{vorher}, nil
	}

	return []modul.Ausgabe{vorher, {
		Ereignis: "gap", Art: modul.ArtLuecke, Start: start, Ende: l.start, Kanal: modul.OhneKanal,
	}}, nil
}

func (l *lauf) Abschliessen() ([]modul.Ausgabe, error) {
	if !l.verlauf.Beende() && l.fehler != "schließt mehrfach" {
		return nil, nil
	}

	if l.fehler == "Abschluss ohne Rest" {
		return nil, nil
	}

	if l.fehler == "Abschluss vorläufig" {
		return []modul.Ausgabe{l.stand("vorläufig")}, nil
	}

	return []modul.Ausgabe{l.stand("")}, nil
}

func (l *lauf) Abbrechen(grund string, position int64) ([]modul.Ausgabe, error) {
	if l.fehler == "bricht zu spät ab" && position > l.verlauf.Position() ||
		l.fehler == "bricht zu früh ab" && position < l.verlauf.Position() {
		position = l.verlauf.Position()
	}

	aktiv, err := l.verlauf.BrichAb(grund, position)
	if err != nil || !aktiv {
		return nil, err
	}

	if l.fehler == "Abbruch ohne Teilstand" {
		return nil, nil
	}

	if l.fehler == "Abbruch ohne Vorbehalt" {
		grund = ""
	}

	return []modul.Ausgabe{l.stand(grund)}, nil
}

func (l *lauf) Zuruecksetzen(ort audio.Ort) error {
	verlauf, err := modul.NeuerVerlauf(l.eingang, ort)
	if err != nil {
		if l.fehler == "Reset verliert Lauf" {
			l.frames = 0
		}

		return err
	}

	if l.fehler != "Rest nach Reset" {
		l.frames = 0
	}

	l.block = nil

	l.verlauf, l.start = verlauf, ort.Start

	return nil
}

func probe() vertrag.Probe { return vertrag.Probe{Eingang: modul.Eingang{Rate: 48_000, Kanaele: 2}} }

// TestZaehler belegt, dass der Vertrag auch zu einem Modul passt, das nur am Ende misst.
func TestZaehler(t *testing.T) {
	vertrag.Pruefe(t, zaehler{}, probe())
	vertrag.Pruefe(t, zaehler{"wartet einmal"}, probe())
}

// TestVerstoesse verlangt je eingebautem Verstoß einen Befund zur genannten Operation.
func TestVerstoesse(t *testing.T) {
	for fehler, soll := range map[string]string{
		"ohne Version":           "Profil: Kennung, Name oder Version fehlt",
		"ohne Anzeigename":       "Profil: Kennung, Name oder Version fehlt",
		"Parameter namenlos":     "Profil: Parameter ohne eindeutigen Namen",
		"Name doppelt":           "Profil: Parameter ohne eindeutigen Namen",
		"Bedingung ohne Namen":   `Profil: Bedingung nennt keine zwei Parameter mit Namen: "scale höchstens Oberer Faktor"`,
		"ohne Einheit":           "Profil: Parameter ohne Einheit",
		"plant alles":            "Planen: ",
		"Werte offen":            "Planen: Werte nach Änderung der Rückgabe",
		"Umfang ohne Ausgaben":   "Umfang: bei 0 Frames angegeben",
		"Umfang ohne Werte":      "Umfang: bei 0 Frames angegeben",
		"leerer Lauf fehlt":      "Umfang: bei 0 Frames angegeben",
		"Umfang schrumpft":       "Umfang: bei 1 Frames {",
		"Umfang läuft über":      "Umfang: bei ",
		"startet überall":        "Starten: ungültiger Ort",
		"geteilte Instanz":       "Gleichzeitig: ",
		"Abbruch des Programms":  "Verarbeiten: Modul bricht ab",
		"ohne Fortschritt":       "Verarbeiten: null Fortschritt ohne Grund",
		"wartet immer":           "Verarbeiten: zweimal null Fortschritt",
		"verbraucht zu viel":     "Verarbeiten: verbraucht ",
		"zählt Blöcke":           "Verarbeiten: andere Blocklängen",
		"ändert Samples":         "Verarbeiten: Samples des Blocks",
		"nimmt jeden Block":      "Verarbeiten: Position übersprungen",
		"zählt über die Lücke":   "Lücke: Ausgaben nach der Lücke",
		"Lücke nicht markiert":   "Lücke: Intervall ",
		"schließt mehrfach":      "Abschließen: erneuter Abschluss",
		"Abschluss vorläufig":    "Abschließen: Abschluss mit Vorbehalt",
		"Intervall zu lang":      "Abschließen: Intervall liegt nicht",
		"Abbruch ohne Vorbehalt": "Abbrechen: Teilstand ohne Grund",
		"bricht zu spät ab":      "Abbrechen: Abbruch hinter der Position",
		"bricht zu früh ab":      "Abbrechen: Abbruch vor der Position",
		"Rest nach Reset":        "Zurücksetzen: ",
		"Vorgabe außerhalb":      "Profil: Vorgabe außerhalb",
		"nimmt frühere Frames":   "Verarbeiten: Frame doppelt",
		"behält Blöcke":          "Verarbeiten: andere Blocklängen",
		"negativer Bedarf":       "Verarbeiten: negativer Bedarf",
		"misst zu spät":          "Verarbeiten: Messung kommt später",
		"Kanal fehlt":            "Verarbeiten: Kanal 1 ohne Messung",
		"wiederholt Kennung":     "Lücke: Ereigniskennung",
		"Lücke woanders":         "Lücke: anderer Abschnitt",
		"Lücke in fremdem Strom": "Lücke: anderer Strom",
		"Lücke mit fremder Rate": "Lücke: andere Rate",
		"Lücke zu früh":          "Lücke: vor der Position",
		"Abschluss ohne Rest":    "Abschließen: kein Teilstand",
		"Abbruch ohne Teilstand": "Abbrechen: kein Teilstand",
		"Reset verliert Lauf":    "Zurücksetzen: Lauf nach abgelehntem",
	} {
		t.Run(fehler, func(t *testing.T) {
			befunde := vertrag.Befunde(zaehler{fehler}, probe())
			if !slices.ContainsFunc(befunde, func(b string) bool { return strings.HasPrefix(b, soll) }) {
				t.Errorf("Soll %q, Ist %q", soll, befunde)
			}
		})
	}
}
