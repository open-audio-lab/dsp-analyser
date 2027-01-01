// Package lauf enthält den Zustand einer laufenden Messung nach SPEC-052 und ihre Fehler. Es gehört nicht
// zur öffentlichen API (ADR-0001).
package lauf

import (
	"fmt"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
)

// Phase ist der Abschnitt, in dem sich ein Lauf befindet.
type Phase string

// Phasen in der Reihenfolge eines Laufs. Auf Analyse folgt Abschluss oder Abbruch, danach Beendet.
const (
	// Analyse nimmt Frames an.
	Analyse Phase = "analysis"
	// Abschluss und Abbruch stellen die letzten Ausgaben zu und nehmen keine Frames mehr an.
	Abschluss Phase = "completing"
	Abbruch   Phase = "cancelling"
	// Beendet ändert sich nicht mehr.
	Beendet Phase = "finished"
)

// Stand ist der Zustand eines Laufs nach einem Aufruf.
type Stand struct {
	Phase Phase
	// Blockiert heißt, dass das Ergebnisziel Rückstau gemeldet hat und Ausgaben ausstehen.
	Blockiert bool
	// Position ist der erste Frame des Abschnitts, den der Lauf noch nicht verbraucht hat.
	Position int64
	// Ende ist gesetzt, sobald der Lauf beendet ist. Bei ausgefallenem Ziel ist es ergebnis.Fehlerhaft,
	// ohne dass ein Abschluss im Ergebnis steht.
	Ende ergebnis.Abschluss
	// Diagnose nennt, warum ein Lauf nicht vollständig endet. Bei einem Abbruch fehlt sie.
	Diagnose error
}

// Rueckgabe ist die Antwort auf eine Übergabe von Frames.
type Rueckgabe struct {
	// Verbraucht zählt Frames ab dem Index der Übergabe. Den Rest bietet der Aufrufer erneut an.
	Verbraucht int
	Stand      Stand
}

// Modulfehler beendet einen Lauf, weil ein Modul gescheitert ist.
type Modulfehler struct {
	Modul   string
	Ursache error
}

func (f Modulfehler) Error() string { return fmt.Sprintf("Modul %s: %v", f.Modul, f.Ursache) }

// Unwrap liefert die Ursache.
func (f Modulfehler) Unwrap() error { return f.Ursache }

// Stillstand heißt, dass ein Modul angebotene Frames nicht verbraucht (SPEC-088).
type Stillstand struct {
	// Bedarf ist der Grund, den das Modul nennt, oder leer.
	Bedarf string
}

// Code liefert Kennung und Namen des Fehlers aus der Spezifikation.
func (Stillstand) Code() string { return "SPEC-088 NO_PROGRESS" }

func (f Stillstand) Error() string {
	if f.Bedarf == "" {
		return "verbraucht keine Frames und nennt keinen Grund"
	}

	return "verbraucht wiederholt keine Frames: " + f.Bedarf
}

// Unbekannt ist ein Aufruf mit einer Auftragskennung, zu der es keinen Lauf gibt (SPEC-086).
type Unbekannt struct {
	Kennung string
}

// Code liefert Kennung und Namen des Fehlers aus der Spezifikation.
func (Unbekannt) Code() string { return "SPEC-086 INVALID_STATE" }

func (f Unbekannt) Error() string { return fmt.Sprintf("kein Lauf zu Auftrag %q", f.Kennung) }
