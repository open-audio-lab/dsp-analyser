package web

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"
)

// uebertragungsfrist ist SPEC-124.
const uebertragungsfrist = 30 * time.Second

var (
	errZuGross     = errors.New("hochgeladene Datei überschreitet die Bytegrenze")
	errSpeicherung = errors.New("hochgeladene Datei lässt sich nicht speichern")
)

// fristleser beginnt vor jedem Lesen die Frist neu. Sie ersetzt auf dieser Verbindung die Lesefrist
// des Servers, die für die ganze Anfrage gilt.
type fristleser struct {
	io.ReadCloser

	steuerung *http.ResponseController
	frist     time.Duration
}

func (f fristleser) Read(puffer []byte) (int, error) {
	if err := f.steuerung.SetReadDeadline(time.Now().Add(f.frist)); err != nil {
		return 0, err
	}

	return f.ReadCloser.Read(puffer)
}

// mitFrist stellt den Inhalt der Anfrage auf die Frist der Übertragung um.
func mitFrist(w http.ResponseWriter, r *http.Request, frist time.Duration) {
	r.Body = fristleser{r.Body, http.NewResponseController(w), frist}
}

// speicherziel kennzeichnet Schreibfehler, damit sie von Lesefehlern unterscheidbar sind.
type speicherziel struct{ datei *os.File }

func (s speicherziel) Write(inhalt []byte) (int, error) {
	n, err := s.datei.Write(inhalt)
	if err != nil {
		err = errors.Join(errSpeicherung, err)
	}

	return n, err
}

// empfange schreibt den Inhalt bis zu seinem Ende in eine neue Datei und liefert ihre Kennung. Ohne
// vollständigen Inhalt oder über der Grenze ist die Datei wieder entfernt.
func (b *bereich) empfange(inhalt io.Reader, grenze int64) (string, error) {
	datei, kennung, err := b.neueDatei()
	if err != nil {
		return "", errors.Join(errSpeicherung, err)
	}

	err = uebertrage(datei, inhalt, grenze)

	if ende := datei.Close(); ende != nil {
		err = errors.Join(err, errSpeicherung, ende)
	}

	if err != nil {
		// Nach schliesse ist die Datei schon entfernt, das meldet hier fs.ErrClosed.
		return "", errors.Join(err, entferneDatei(b.wurzel, kennung))
	}

	return kennung, nil
}

func uebertrage(datei *os.File, inhalt io.Reader, grenze int64) error {
	if _, err := io.Copy(speicherziel{datei}, io.LimitReader(inhalt, grenze)); err != nil {
		return err
	}

	// Ein Byte über der Grenze zeigt die zu große Datei, ohne es zu speichern.
	_, err := io.ReadFull(inhalt, make([]byte, 1))

	switch {
	case err == nil:
		return fmt.Errorf("%w: mehr als %d Bytes", errZuGross, grenze)
	case errors.Is(err, io.EOF):
		return nil
	default:
		return err
	}
}

// lehneUploadAb ordnet den Fehler der Annahme einem Status aus SPEC-067 zu. Die Antwort nennt weder
// Pfad noch Kennung.
func lehneUploadAb(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errZuGross):
		http.Error(w, "Datei ist zu groß", http.StatusRequestEntityTooLarge)
	case errors.Is(err, errSpeicherung):
		http.Error(w, "Datei lässt sich nicht speichern", http.StatusInsufficientStorage)
	case errors.Is(err, os.ErrDeadlineExceeded):
		http.Error(w, "Übertragung stockt", http.StatusRequestTimeout)
	default:
		http.Error(w, "Übertragung ist unvollständig", http.StatusBadRequest)
	}
}
