// Package zeit ordnet Eingabeblöcke der Zeitachse eines Laufs zu (ARC-005). Es gehört nicht zur
// öffentlichen API (ADR-0001).
//
// GRENZE: Mehrere Abschnitte und ein festes Raster für blockgebundene Module fehlen. Kein Modul und
// kein Aufrufer im Repo verwendet sie.
package zeit

import (
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
)

// Achse hält die Position eines Laufs in seinem Abschnitt.
type Achse struct {
	verlauf modul.Verlauf
}

// NeueAchse beginnt am Ort mit Rate und Kanälen des Eingangs.
func NeueAchse(eingang modul.Eingang, ort audio.Ort) (*Achse, error) {
	verlauf, err := modul.NeuerVerlauf(eingang, ort)
	if err != nil {
		return nil, err
	}

	return &Achse{verlauf}, nil
}

// Position ist der erste nicht verbrauchte Frame.
func (a *Achse) Position() int64 { return a.verlauf.Position() }

// Teile prüft den Block ab dem Index und liefert daraus den nächsten Ausschnitt mit höchstens so vielen
// Frames. Ohne positive Grenze reicht er bis zum Blockende. Die Position ändert sich nicht.
func (a *Achse) Teile(block *audio.Block, ab int, hoechstens int64) (*audio.Block, error) {
	if block == nil {
		return nil, audio.Eingabefehler{Kanal: audio.OhneKanal, Grund: "Block fehlt"}
	}

	frames, err := a.verlauf.Angebot(block, ab)
	if err != nil {
		return nil, err
	}

	if hoechstens > 0 {
		frames = int(min(int64(frames), hoechstens))
	}

	return block.Ausschnitt(ab, frames), nil
}

// Ueberspringe prüft eine Lücke und setzt die Position hinter sie. Bei einem Fehler bleibt die Position.
func (a *Achse) Ueberspringe(luecke audio.Luecke) error { return a.verlauf.Ueberspringe(luecke) }

// Weiter rückt die Position hinter den Ausschnitt.
func (a *Achse) Weiter(teil *audio.Block) { a.verlauf.Weiter(teil.Frames()) }
