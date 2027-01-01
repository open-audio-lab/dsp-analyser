// Package pegel enthält das Modul level, das RMS- und Spitzenpegel je Kanal und Fenster misst
// (LH-FA-04, ARC-007). Fensterfolge, Namen der Werte und Kennungen folgen SPEC-050 und SPEC-051.
// Es gehört nicht zur öffentlichen API (ADR-0001).
package pegel

import (
	"fmt"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
)

// Schlüssel der Parameter.
const (
	SchluesselFenster = "window_frames"
	SchluesselHop     = "hop_frames"
)

// Vorgabe und Grenzen nach SPEC-121.
const (
	vorgabe            = 1024
	laengstesFenster   = 192_000
	meisteUeberdeckung = 64
)

const (
	bytesJeSample = 8
	// KOPPLUNG: So viele Werte liefert messwerte.
	werteJeMessung          = 3
	einheitFrames           = "frames"
	einheitVollaussteuerung = "FS"
)

// Modul ist das Pegelmodul. Der Nullwert ist verwendbar.
type Modul struct{}

// Profil beschreibt das Modul nach SPEC-001.
func (Modul) Profil() modul.Profil {
	const nameFenster, nameHop = "Fensterlänge", "Schrittweite"

	frames := func(schluessel, name string) modul.Parameter {
		return modul.Parameter{
			Schluessel: schluessel, Name: name, Einheit: einheitFrames,
			Vorgabe: vorgabe, Kleinster: 1, Groesster: laengstesFenster, Ganzzahlig: true,
		}
	}

	return modul.Profil{
		Kennung: "level",
		Name:    "Pegel",
		Version: "1.0.0",
		Anschluesse: []modul.Anschluss{
			{Name: "audio", Richtung: modul.Eingehend, Einheit: einheitVollaussteuerung},
			{Name: "level", Richtung: modul.Ausgehend, Einheit: einheitVollaussteuerung},
		},
		Parameter:    []modul.Parameter{frames(SchluesselFenster, nameFenster), frames(SchluesselHop, nameHop)},
		Bedingungen:  []string{fmt.Sprintf("%s höchstens das %d-Fache der %s", nameFenster, meisteUeberdeckung, nameHop)},
		Kanaele:      modul.Bereich{Kleinster: 1, Groesster: audio.MeisteKanaele},
		Raten:        modul.Bereich{Kleinster: audio.KleinsteRate, Groesster: audio.GroessteRate},
		Samplefaehig: true,
	}
}

// Planen bindet Fenster und Hop.
func (m Modul) Planen(eingang modul.Eingang, werte map[string]float64) (modul.Plan, error) {
	profil := m.Profil()

	wirksam, err := profil.Binde(eingang, werte)
	if err != nil {
		return nil, err
	}

	p := plan{eingang, int(wirksam[SchluesselFenster]), int(wirksam[SchluesselHop])}
	if p.fenster > meisteUeberdeckung*p.hop {
		return nil, modul.Konfigurationsfehler{
			Modul: profil.Kennung, Schluessel: SchluesselHop,
			Grund: fmt.Sprintf("Fenster mit %d Frames überdecken sich bei Hop %d mehr als %d-fach",
				p.fenster, p.hop, meisteUeberdeckung),
		}
	}

	return p, nil
}

type plan struct {
	eingang      modul.Eingang
	fenster, hop int
}

func (p plan) Angaben() modul.Angaben {
	return modul.Angaben{
		Eingang:  p.eingang,
		Werte:    map[string]float64{SchluesselFenster: float64(p.fenster), SchluesselHop: float64(p.hop)},
		Latenz:   int64(p.fenster),
		Speicher: int64(p.fenster) * int64(p.eingang.Kanaele) * bytesJeSample,
	}
}

// Umfang zählt jedes Fenster, das vor dem Ende beginnt, auch die Restfenster.
func (p plan) Umfang(frames int64) modul.Umfang {
	fenster := frames / int64(p.hop)
	if frames%int64(p.hop) > 0 {
		fenster++
	}

	messungen := fenster * int64(p.eingang.Kanaele)

	return modul.Umfang{Ausgaben: messungen, Werte: messungen * werteJeMessung}
}

func (p plan) Starten(ort audio.Ort) (modul.Instanz, error) {
	l := &lauf{plan: p}
	if err := l.Zuruecksetzen(ort); err != nil {
		return nil, err
	}

	return l, nil
}
