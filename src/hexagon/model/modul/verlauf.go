package modul

import (
	"fmt"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
)

// Verlauf hält die Position eines Laufs und prüft, dass Blöcke und Lücken lückenlos anschließen.
// Ein Modul verwendet ihn als Teil seiner Instanz.
type Verlauf struct {
	ort      audio.Ort
	kanaele  int
	position int64
	beendet  bool
}

// NeuerVerlauf beginnt am Ort. Die Rate des Orts ist die geplante.
func NeuerVerlauf(eingang Eingang, ort audio.Ort) (Verlauf, error) {
	if err := audio.PruefeOrt(ort, 0); err != nil {
		return Verlauf{}, err
	}

	if ort.Rate != eingang.Rate {
		return Verlauf{}, abgelehnt("Rate %d Hz weicht vom Plan mit %d Hz ab", ort.Rate, eingang.Rate)
	}

	return Verlauf{ort: ort, kanaele: eingang.Kanaele, position: ort.Start}, nil
}

// Position ist der nächste erwartete Frame.
func (v *Verlauf) Position() int64 { return v.position }

// Angebot prüft den Block ab dem Index und liefert die Zahl der angebotenen Frames, mindestens einen.
func (v *Verlauf) Angebot(block *audio.Block, ab int) (int, error) {
	if v.beendet {
		return 0, Zustandsfehler{Aufruf: "Verarbeiten"}
	}

	if ab < 0 || ab >= block.Frames() {
		return 0, abgelehnt("Index %d liegt nicht im Block mit %d Frames", ab, block.Frames())
	}

	if block.Kanaele() != v.kanaele {
		return 0, abgelehnt("Kanalzahl %d weicht vom Plan mit %d ab", block.Kanaele(), v.kanaele)
	}

	if err := v.anschluss(block.Ort(), int64(ab)); err != nil {
		return 0, err
	}

	return block.Frames() - ab, nil
}

// Weiter rückt die Position um verbrauchte Frames vor.
func (v *Verlauf) Weiter(frames int) { v.position += int64(frames) }

// Ueberspringe prüft eine Lücke und setzt die Position hinter sie.
func (v *Verlauf) Ueberspringe(luecke audio.Luecke) error {
	if v.beendet {
		return Zustandsfehler{Aufruf: "Luecke"}
	}

	if luecke.Dauer() < 1 {
		return abgelehnt("Lücke ohne Dauer")
	}

	if err := v.anschluss(luecke.Ort(), 0); err != nil {
		return err
	}

	v.position += luecke.Dauer()

	return nil
}

// Beende beendet den Lauf und meldet, ob er bis dahin aktiv war.
func (v *Verlauf) Beende() bool {
	aktiv := !v.beendet
	v.beendet = true

	return aktiv
}

// BrichAb prüft Grund und Position und beendet den Lauf. Der Rückgabewert meldet, ob er bis dahin
// aktiv war.
func (v *Verlauf) BrichAb(grund string, position int64) (bool, error) {
	switch {
	case v.beendet:
		return false, nil
	case grund == "":
		return false, abgelehnt("Grund des Abbruchs fehlt")
	case position != v.position:
		return false, abgelehnt("Abbruch bei Frame %d, verbraucht ist bis %d", position, v.position)
	default:
		return v.Beende(), nil
	}
}

func (v *Verlauf) anschluss(ort audio.Ort, versatz int64) error {
	soll := v.ort
	soll.Start = ort.Start

	if ort != soll {
		return abgelehnt("Strom %q, Abschnitt %q mit %d Hz passt nicht zum Lauf in Strom %q, Abschnitt %q mit %d Hz",
			ort.Strom, ort.Abschnitt, ort.Rate, v.ort.Strom, v.ort.Abschnitt, v.ort.Rate)
	}

	if ist := ort.Start + versatz; ist != v.position {
		return abgelehnt("Position %d statt %d", ist, v.position)
	}

	return nil
}

func abgelehnt(form string, werte ...any) error {
	return audio.Eingabefehler{Kanal: audio.OhneKanal, Grund: fmt.Sprintf(form, werte...)}
}
