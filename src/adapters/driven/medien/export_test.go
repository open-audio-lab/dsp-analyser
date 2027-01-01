package medien

import (
	"io"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driven"
)

// OeffneInhalt ist Oeffne für einen Inhalt ohne Dateisystem.
func OeffneInhalt(datei interface {
	io.ReaderAt
	io.Closer
}, groesse int64,
) (driven.Audioquelle, error) {
	q, err := neueQuelle(datei, groesse)
	if err != nil {
		return nil, err
	}

	return q, nil
}
