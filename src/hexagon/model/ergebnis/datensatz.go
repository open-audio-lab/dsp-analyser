// Package ergebnis enthält den Ergebnisdatensatz nach SPEC-003 mit Abschluss, Zählweise und den
// Ablehnungen eines Ergebnisziels. Es gehört nicht zur öffentlichen API (ADR-0001).
//
// GRENZE: Die Felder detection, confidence und model aus SPEC-003 fehlen. Kein Modul im Repo liefert
// sie.
package ergebnis

import (
	"iter"
	"slices"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
)

// ArtAbschluss ist die Art des Datensatzes, der einen Auftrag beendet. Die übrigen Arten nennt das
// Paket modul.
const ArtAbschluss modul.Art = "completion"

// Ausfuehrung nennt in der Schreibweise von SPEC-003, ob das Modul gearbeitet hat.
type Ausfuehrung string

// Zustände der Ausführung.
const (
	Ausgefuehrt       Ausfuehrung = "executed"
	NichtAusgefuehrt  Ausfuehrung = "not_executed"
	TechnischerFehler Ausfuehrung = "technical_error"
)

// Abschluss ist das Ende eines Auftrags in der Schreibweise von SPEC-003.
type Abschluss string

// Arten des Abschlusses. Ohne Abschluss ist jeder Datensatz außer dem letzten.
const (
	OhneAbschluss  Abschluss = ""
	Vollstaendig   Abschluss = "complete"
	Unvollstaendig Abschluss = "incomplete"
	Abgebrochen    Abschluss = "cancelled"
	Fehlerhaft     Abschluss = "failed"
)

// Datensatz ist eine Revision eines Ereignisses im Intervall [Start,Ende) in Frames des Abschnitts.
type Datensatz struct {
	Auftrag string
	Modul   string
	// Ereignis ist innerhalb des Moduls eindeutig.
	Ereignis  string
	Revision  int
	Art       modul.Art
	Abschnitt string
	Start     int64
	Ende      int64
	Rate      int
	// Kanal zählt ab null, modul.OhneKanal steht für ein kanalübergreifendes Ergebnis.
	Kanal       int
	Ausfuehrung Ausfuehrung
	Werte       []modul.Messwert
	// Endgueltig kennzeichnet die letzte Revision des Ereignisses.
	Endgueltig bool
	Abschluss  Abschluss
}

// Kopie liefert einen Datensatz mit eigenen Werten.
func (d Datensatz) Kopie() Datensatz {
	d.Werte = slices.Clone(d.Werte)

	return d
}

// Stand ist eine Sicht auf die bestätigten Revisionen eines Auftrags. Spätere Revisionen ändern sie
// nicht.
//
// ABGRENZUNG: Die Sicht enthält auch überholte Revisionen. Welche je Ereignis gilt, bestimmt der
// Empfänger nach LH-FA-08.a.
type Stand struct {
	Anzahl int
	// Datensaetze liefert alle bestätigten Revisionen in der Reihenfolge ihrer Bestätigung, bei jedem
	// Durchlauf dieselben. Durchläufe dürfen sich überschneiden. Jeder Datensatz gehört dem Aufrufer.
	Datensaetze iter.Seq[Datensatz]
}
