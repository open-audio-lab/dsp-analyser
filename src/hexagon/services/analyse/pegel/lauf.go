package pegel

import (
	"fmt"
	"slices"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/umwandlung"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/operatoren"
)

// lauf ist eine Instanz des Moduls.
type lauf struct {
	plan    plan
	verlauf modul.Verlauf
	// beginn ist der erste Frame des offenen Fensters. Bei einem Hop über der Fensterlänge liegt er
	// zeitweise hinter der Position.
	beginn int64
	// kanaele enthält je Kanal die Samples ab beginn.
	kanaele [][]float64
}

// Verarbeiten verbraucht höchstens bis zum Ende des offenen Fensters. Ein Aufruf liefert damit
// höchstens eine Messung je Kanal.
func (l *lauf) Verarbeiten(block *audio.Block, ab int) (modul.Fortschritt, error) {
	frei, err := l.verlauf.Angebot(block, ab)
	if err != nil {
		return modul.Fortschritt{}, err
	}

	position := l.verlauf.Position()
	frames := int(min(int64(frei), l.fensterende()-position))
	uebersprungen := int(min(int64(frames), max(0, l.beginn-position)))

	for i := range l.kanaele {
		l.kanaele[i] = umwandlung.Anhaengen(l.kanaele[i], block, i, ab+uebersprungen, ab+frames)
	}

	l.verlauf.Weiter(frames)

	var ausgaben []modul.Ausgabe
	if l.verlauf.Position() == l.fensterende() {
		ausgaben = l.miss("")
		l.naechstesFenster()
	}

	return modul.Fortschritt{
		Verbraucht: frames,
		Ausgaben:   ausgaben,
		Bedarf:     modul.Bedarf{Frames: l.fensterende() - l.verlauf.Position()},
	}, nil
}

// Luecke verwirft offene Fenster. Restfenster entstehen nach SPEC-050 nur am Ende der Eingabe.
func (l *lauf) Luecke(luecke audio.Luecke) ([]modul.Ausgabe, error) {
	start := l.verlauf.Position()
	if err := l.verlauf.Ueberspringe(luecke); err != nil {
		return nil, err
	}

	l.beginne()

	return []modul.Ausgabe{{
		Ereignis: fmt.Sprintf("gap:%d", start), Art: modul.ArtLuecke,
		Start: start, Ende: l.verlauf.Position(), Kanal: modul.OhneKanal,
	}}, nil
}

func (l *lauf) Abschliessen() ([]modul.Ausgabe, error) {
	if !l.verlauf.Beende() {
		return nil, nil
	}

	return l.rest(""), nil
}

func (l *lauf) Abbrechen(grund string, position int64) ([]modul.Ausgabe, error) {
	aktiv, err := l.verlauf.BrichAb(grund, position)
	if err != nil || !aktiv {
		return nil, err
	}

	return l.rest(grund), nil
}

func (l *lauf) Zuruecksetzen(ort audio.Ort) error {
	verlauf, err := modul.NeuerVerlauf(l.plan.eingang, ort)
	if err != nil {
		return err
	}

	l.verlauf = verlauf
	l.beginne()

	return nil
}

func (l *lauf) fensterende() int64 { return l.beginn + int64(l.plan.fenster) }

// beginne öffnet das erste Fenster einer leeren Historie an der Position. Jeder Puffer fasst genau ein
// Fenster und wächst nicht, das ist der Speicher in den Angaben des Plans.
func (l *lauf) beginne() {
	l.beginn = l.verlauf.Position()

	if l.kanaele == nil {
		l.kanaele = make([][]float64, l.plan.eingang.Kanaele)
		for i := range l.kanaele {
			l.kanaele[i] = make([]float64, 0, l.plan.fenster)
		}
	}

	for i := range l.kanaele {
		l.kanaele[i] = l.kanaele[i][:0]
	}
}

func (l *lauf) naechstesFenster() {
	l.beginn += int64(l.plan.hop)

	for i, werte := range l.kanaele {
		l.kanaele[i] = slices.Delete(werte, 0, min(l.plan.hop, len(werte)))
	}
}

// rest misst jedes offene Fenster mit mindestens einem Frame, geordnet nach Beginn und Kanal.
func (l *lauf) rest(vorbehalt string) []modul.Ausgabe {
	var ausgaben []modul.Ausgabe

	for l.beginn < l.verlauf.Position() {
		ausgaben = append(ausgaben, l.miss(vorbehalt)...)
		l.naechstesFenster()
	}

	return ausgaben
}

// miss misst das offene Fenster über seine vorhandenen Frames, mindestens einen.
func (l *lauf) miss(vorbehalt string) []modul.Ausgabe {
	ausgaben := make([]modul.Ausgabe, 0, len(l.kanaele))

	for i, werte := range l.kanaele {
		ausgaben = append(ausgaben, modul.Ausgabe{
			Ereignis: fmt.Sprintf("%d:%d", l.beginn, i), Art: modul.ArtMessung,
			Start: l.beginn, Ende: l.beginn + int64(len(werte)), Kanal: i,
			Werte: messwerte(werte), Vorbehalt: vorbehalt,
		})
	}

	return ausgaben
}

func messwerte(werte []float64) []modul.Messwert {
	const name, einheit = "rms_dbfs", "dBFS"

	rms := operatoren.Effektivwert(werte)

	pegel := modul.Undefiniert(name, einheit, "silence")
	if rms > 0 {
		pegel = modul.Gueltig(name, einheit, operatoren.Dezibel(rms))
	}

	return []modul.Messwert{
		modul.Gueltig("rms", einheitVollaussteuerung, rms),
		modul.Gueltig("peak", einheitVollaussteuerung, operatoren.Spitzenwert(werte)),
		pegel,
	}
}
