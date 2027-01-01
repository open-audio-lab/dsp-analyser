package web

import (
	"context"
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"strings"
	"time"
)

// Uebertragungsfrist ist die Frist, mit der das Programm Dateien annimmt.
const Uebertragungsfrist = uebertragungsfrist

// BetreibeMit ist Betreiben mit einem anderen Bündel als dem eingebetteten.
func (z Zugang) BetreibeMit(ctx context.Context, inhalt fs.FS, bereit func(adresse, startcode string) error) error {
	return z.betreibe(ctx, inhalt, bereit)
}

// Bereich ist der Auftragsbereich eines Laufs ohne Webzugang.
type Bereich struct{ b *bereich }

// OeffneBereich räumt wie der Start des Zugangs zuerst auf.
func OeffneBereich(ort string) (Bereich, error) {
	ablage, err := oeffneAblage(ort)
	if err != nil {
		return Bereich{}, err
	}

	if err := raeumeAuf(ablage); err != nil {
		return Bereich{}, errors.Join(err, ablage.Close())
	}

	b, err := oeffneBereich(ablage)

	return Bereich{b}, err
}

// Name ist der Name des Verzeichnisses dieses Laufs.
func (b Bereich) Name() string { return b.b.name }

// Schliesse beendet den Lauf geordnet.
func (b Bereich) Schliesse() error { return b.b.schliesse() }

// StuerzeAb gibt wie das Betriebssystem beim Prozessende nur Dateinummern und Sperre frei.
func (b Bereich) StuerzeAb() error { return b.b.gibFrei() }

// LegeRohmarke legt die Marke im Verzeichnis an, wie sie vor dem Umbenennen ist.
func LegeRohmarke(verzeichnis string) (io.Closer, error) {
	wurzel, err := os.OpenRoot(verzeichnis)
	if err != nil {
		return nil, err
	}

	marke, err := legeRohmarke(wurzel)

	return marke, errors.Join(err, wurzel.Close())
}

// Empfange nimmt einen Inhalt ohne HTTP an.
func (b Bereich) Empfange(inhalt io.Reader, grenze int64) (string, error) {
	return b.b.empfange(inhalt, grenze)
}

func lehneUploadAb(w http.ResponseWriter, err error) {
	abgelehnt := uebertragungsfehler(err)
	antworteGanz(w, abgelehnt.status, abgelehnt.angabe)
}

// Formular nimmt ein ganzes Auftragsformular an und antwortet mit der Kennung der Datei.
func (b Bereich) Formular(grenze int64, frist time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mitFrist(w, r, frist)

		e, err := b.b.nimmFormular(r, grenze)
		if err != nil {
			lehneUploadAb(w, err)

			return
		}

		_, _ = io.WriteString(w, e.datei)
	})
}

// Formularstatus nimmt ein Formular ohne Server an und liefert den Status der Ablehnung, sonst 202.
func (b Bereich) Formularstatus(r *http.Request, grenze int64) int {
	if _, err := b.b.nimmFormular(r, grenze); err != nil {
		return uebertragungsfehler(err).status
	}

	return http.StatusAccepted
}

// NachEnde bedient Aufträge, nachdem das Ende des Programms begonnen hat.
func NachEnde() http.Handler {
	a := &auftraege{naechste: 1}
	a.beende()

	return http.HandlerFunc(a.bediene)
}

// Annahme nimmt den Inhalt einer Anfrage an, bei Multipart den ersten Teil, und antwortet mit der
// Kennung.
func (b Bereich) Annahme(grenze int64, frist time.Duration) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mitFrist(w, r, frist)

		inhalt := io.Reader(r.Body)

		if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/") {
			teile, err := r.MultipartReader()
			if err != nil {
				lehneUploadAb(w, err)

				return
			}

			if inhalt, err = teile.NextPart(); err != nil {
				lehneUploadAb(w, err)

				return
			}
		}

		kennung, err := b.b.empfange(inhalt, grenze)
		if err != nil {
			lehneUploadAb(w, err)

			return
		}

		_, _ = io.WriteString(w, kennung)
	})
}
