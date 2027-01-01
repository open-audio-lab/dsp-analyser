package steuerung

import (
	"fmt"
	"slices"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/lauf"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
)

// messung ist ein Modul in einem Lauf.
type messung struct {
	kennung string
	instanz modul.Instanz
	// bedarf ist die Zahl der Frames bis zur nächsten Ausgabe. Null heißt, dass keine bekannt ist.
	bedarf int64
}

func starteMessung(m auftrag.Modulplan, ort audio.Ort) (*messung, error) {
	instanz, err := m.Plan.Starten(ort)
	if err != nil {
		return nil, err
	}

	return &messung{kennung: m.Kennung, instanz: instanz, bedarf: m.Plan.Angaben().Latenz}, nil
}

// verarbeite lässt das Modul den ganzen Ausschnitt verbrauchen und sammelt seine Ausgaben. Nach einem Fehler
// ist die Instanz nicht mehr verwendbar.
func (m *messung) verarbeite(teil *audio.Block) ([]modul.Ausgabe, error) {
	var ausgaben []modul.Ausgabe

	stand := false

	for ab := 0; ab < teil.Frames(); {
		f, err := m.instanz.Verarbeiten(teil, ab)
		if err != nil {
			return nil, err
		}

		if rest := teil.Frames() - ab; f.Verbraucht < 0 || f.Verbraucht > rest {
			return nil, fmt.Errorf("%d von %d angebotenen Frames verbraucht", f.Verbraucht, rest)
		}

		if f.Verbraucht == 0 && (stand || f.Bedarf.Grund == "") {
			return nil, lauf.Stillstand{Bedarf: f.Bedarf.Grund}
		}

		stand = f.Verbraucht == 0
		ab += f.Verbraucht
		m.bedarf = f.Bedarf.Frames

		// Das Modul darf den Speicher seiner Ausgaben beim nächsten Aufruf erneut verwenden.
		for _, a := range f.Ausgaben {
			a.Werte = slices.Clone(a.Werte)
			ausgaben = append(ausgaben, a)
		}
	}

	return ausgaben, nil
}
