// Package ergebnisse bildet aus Modulausgaben Datensätze, stellt sie dem Ergebnisziel zu und liest das
// Bestätigte (ARC-011). Es gehört nicht zur öffentlichen API (ADR-0001).
//
// GRENZE: Jedes Ereignis erhält genau eine Revision mit der Nummer null. Kein Modul im Repo liefert mehrere.
package ergebnisse

import (
	"errors"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driven"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driving"
)

// Modul- und Ereigniskennung des Abschlusses nach SPEC-051.
const (
	abschlussmodul    = "analysis"
	abschlussereignis = "end"
)

var _ driving.Ergebnisabruf = (*Dienst)(nil)

// Dienst verbindet Läufe mit einem Ergebnisziel.
type Dienst struct {
	anlage driven.Ergebnisanlage
	ziel   driven.Ergebnisziel
	leser  driven.Ergebnisleser
}

// NeuerDienst bindet die drei Ports einer Ergebnisablage.
func NeuerDienst(anlage driven.Ergebnisanlage, ziel driven.Ergebnisziel, leser driven.Ergebnisleser) *Dienst {
	return &Dienst{anlage, ziel, leser}
}

// Ergebnis liefert die bestätigten Datensätze eines Auftrags.
func (d *Dienst) Ergebnis(kennung string) (ergebnis.Stand, bool) { return d.leser.Stand(kennung) }

// Beginne legt den Ergebnisstand eines Auftrags an, dessen Eingabe am Ort beginnt. Ein genannter ersetzter
// Auftrag verliert dabei seinen Stand.
func (d *Dienst) Beginne(kennung, ersetzt string, ort audio.Ort) (*Strom, error) {
	if err := d.anlage.Eroeffne(kennung, ersetzt); err != nil {
		return nil, err
	}

	return &Strom{ziel: d.ziel, kennung: kennung, ort: ort}, nil
}

// Strom hält die Datensätze eines Auftrags, die das Ziel noch nicht bestätigt hat. Er ist nicht für
// gleichzeitige Aufrufe gedacht.
type Strom struct {
	ziel       driven.Ergebnisziel
	kennung    string
	ort        audio.Ort
	ausstehend []ergebnis.Datensatz
}

// Uebernimm reiht die Ausgaben eines Moduls ein. Ihre Werte gehören danach dem Strom.
func (s *Strom) Uebernimm(kennung string, ausgaben []modul.Ausgabe) {
	for _, a := range ausgaben {
		d := s.datensatz(kennung, a.Ereignis, a.Art)
		d.Start, d.Ende, d.Kanal = a.Start, a.Ende, a.Kanal
		d.Werte = a.Werte
		d.Endgueltig = a.Vorbehalt == ""

		s.ausstehend = append(s.ausstehend, d)
	}
}

// Schliesse reiht den Abschluss ein. Er umfasst die Eingabe vom Beginn bis zur Position.
func (s *Strom) Schliesse(art ergebnis.Abschluss, position int64) {
	d := s.datensatz(abschlussmodul, abschlussereignis, ergebnis.ArtAbschluss)
	d.Start, d.Ende, d.Kanal = s.ort.Start, position, modul.OhneKanal
	d.Endgueltig, d.Abschluss = true, art

	if art == ergebnis.Fehlerhaft {
		d.Ausfuehrung = ergebnis.TechnischerFehler
	}

	s.ausstehend = append(s.ausstehend, d)
}

// Verwirf entfernt alle ausstehenden Datensätze.
func (s *Strom) Verwirf() { s.ausstehend = nil }

// StelleZu bietet die ausstehenden Datensätze der Reihe nach an und endet beim ersten Fehler des Ziels. Der
// abgelehnte Datensatz bleibt ausstehend. Ein Grenzfehler betrifft nie den Abschluss: Lehnt das Ziel auch ihn
// ab, ist das ein ergebnis.Ausgabefehler.
func (s *Strom) StelleZu() error {
	for len(s.ausstehend) > 0 {
		d := s.ausstehend[0]

		err := s.ziel.Veroeffentliche(d)
		if f := new(ergebnis.Grenzfehler); d.Art == ergebnis.ArtAbschluss && errors.As(err, f) {
			return ergebnis.Ausgabefehler{Grund: "Abschluss abgelehnt: " + f.Error()}
		}

		if err != nil {
			return err
		}

		s.ausstehend = s.ausstehend[1:]
	}

	// Ein geleerter Strom hält den Speicher der zugestellten Datensätze nicht fest.
	s.ausstehend = nil

	return nil
}

func (s *Strom) datensatz(kennung, ereignis string, art modul.Art) ergebnis.Datensatz {
	return ergebnis.Datensatz{
		Auftrag: s.kennung, Modul: kennung, Ereignis: ereignis, Art: art,
		Abschnitt: s.ort.Abschnitt, Rate: s.ort.Rate, Ausfuehrung: ergebnis.Ausgefuehrt,
	}
}
