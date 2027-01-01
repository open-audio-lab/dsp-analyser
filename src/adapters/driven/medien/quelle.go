// Package medien liest lokale Audiodateien (ARC-013). Es kennt RIFF/WAVE nach LH-FA-26.a.
package medien

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"syscall"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driven"
)

// blocklaenge ist die Vorgabe aus LH-FA-27 in Frames.
const blocklaenge = 1024

// Dateien öffnet reguläre Dateien. Der Verweis ist ihr Pfad. Fehler nennen ihn nicht, weil er zu einer privaten
// Ablage gehören kann.
//
// GRENZE: Ändert ein anderer Vorgang die Samples während des Lesens, bleibt das unbemerkt. Originalcodes für einen
// Integerexport nach LH-FA-27.a hält der Leser nicht.
type Dateien struct{}

// Oeffne liefert die Quelle nach vollständiger Prüfung des Containers.
func (Dateien) Oeffne(verweis string) (driven.Audioquelle, error) {
	// Ohne O_NONBLOCK wartet das Öffnen einer Pipe auf deren Gegenseite. Bei regulären Dateien wirkt es nicht.
	datei, err := os.OpenFile(verweis, os.O_RDONLY|syscall.O_NONBLOCK, 0)
	if err != nil {
		return nil, unlesbar(err)
	}

	angaben, err := datei.Stat()
	if err == nil && !angaben.Mode().IsRegular() {
		err = errors.New("keine reguläre Datei")
	}

	if err != nil {
		return nil, errors.Join(unlesbar(err), datei.Close())
	}

	quelle, err := neueQuelle(datei, angaben.Size())
	if err != nil {
		return nil, errors.Join(err, datei.Close())
	}

	return quelle, nil
}

func unlesbar(err error) error {
	return audio.Eingabefehler{Kanal: audio.OhneKanal, Grund: fmt.Sprintf("Datei ist nicht lesbar: %v", ursache(err))}
}

// ursache nennt den Grund ohne Pfad. Ein Dateiende an dieser Stelle heißt, dass die Datei kürzer geworden ist.
func ursache(err error) error {
	if errors.Is(err, io.EOF) {
		return errors.New("vorzeitiges Dateiende")
	}

	if pfadfehler := (*fs.PathError)(nil); errors.As(err, &pfadfehler) {
		return pfadfehler.Err
	}

	return err
}

// inhalt ist der Zugriff auf eine geöffnete Datei.
type inhalt interface {
	io.ReaderAt
	io.Closer
}

// quelle liest die Frames eines Containers. Die Puffer gehören ihr und werden je Block wiederverwendet.
type quelle struct {
	datei     inhalt
	container container
	position  int64
	roh       []byte
	samples   [][]float32
	// fehler ist der Grund, aus dem jede weitere Leseanforderung scheitert.
	fehler error
}

func neueQuelle(datei inhalt, groesse int64) (*quelle, error) {
	c, err := liesContainer(datei, groesse)
	if err != nil {
		return nil, err
	}

	q := &quelle{datei: datei, container: c, roh: make([]byte, blocklaenge*c.format.framebytes())}
	for range c.format.kanaele {
		q.samples = append(q.samples, make([]float32, blocklaenge))
	}

	return q, nil
}

func (q *quelle) Profil() auftrag.Quellprofil {
	f := q.container.format

	return auftrag.Quellprofil{
		Eingang: modul.Eingang{Rate: f.rate, Kanaele: len(f.kanaele)}, Laenge: q.container.laenge,
	}
}

func (q *quelle) Ort() audio.Ort {
	return audio.Ort{Strom: "datei", Abschnitt: "0", Rate: q.container.format.rate}
}

// Lies liefert nach einem Lesefehler zuerst die Frames, die noch vollständig angekommen sind.
func (q *quelle) Lies() (audio.Lesung, error) {
	if q.fehler != nil {
		return audio.Lesung{}, q.fehler
	}

	frames := int(min(blocklaenge, q.container.laenge-q.position))
	if frames == 0 {
		return audio.Lesung{Ende: true}, nil
	}

	framebytes := q.container.format.framebytes()
	roh := q.roh[:frames*framebytes]
	ab := q.container.daten + q.position*int64(framebytes)

	if n, err := q.datei.ReadAt(roh, ab); n < len(roh) {
		q.fehler = formatfehler(ab+int64(n), "Lesen scheitert: %v", ursache(err))

		if frames = n / framebytes; frames == 0 {
			return audio.Lesung{}, q.fehler
		}
	}

	block, err := q.block(roh, frames)
	if err != nil {
		q.fehler = fmt.Errorf("RIFF/WAVE: %w", err)

		return audio.Lesung{}, q.fehler
	}

	q.position += int64(frames)

	return audio.Lesung{Block: block}, nil
}

func (q *quelle) block(roh []byte, frames int) (*audio.Block, error) {
	f := q.container.format

	samples := make([][]float32, len(q.samples))
	for k, puffer := range q.samples {
		samples[k] = puffer[:frames]
		f.entschluessle(samples[k], roh, k)
	}

	ort := q.Ort()
	ort.Start = q.position

	return audio.NeuerBlock(audio.Kopf{Ort: ort, Kanaele: f.kanaele, Quelle: audio.Zeitbezug{Quellrate: f.rate}}, samples)
}

// Schliesse verwirft den Fehler des Schließens, weil die Datei nur gelesen wurde.
func (q *quelle) Schliesse() {
	if q.datei == nil {
		return
	}

	_ = q.datei.Close()
	q.datei = nil
	q.fehler = errors.New("geschlossene Quelle")
}
