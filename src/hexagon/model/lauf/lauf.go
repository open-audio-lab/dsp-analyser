// Package lauf enthält den Zustand einer laufenden Messung nach SPEC-052 und ihre Fehler. Es gehört nicht
// zur öffentlichen API (ADR-0001).
package lauf

import (
	"errors"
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
	// Diagnose nennt, warum ein Lauf nicht vollständig endet. Ein Abbruch hat nur dann eine, wenn dabei
	// Ausgaben an der Grenze des Ziels entfallen sind.
	Diagnose error
}

// Rueckgabe ist die Antwort auf eine Übergabe von Frames.
type Rueckgabe struct {
	// Verbraucht zählt Frames ab dem Index der Übergabe. Den Rest bietet der Aufrufer erneut an.
	Verbraucht int
	Stand      Stand
}

// Modulfehler heißt, dass ein Modul beim Start oder im Lauf gescheitert ist. Die Ursache steht nicht in der
// Fehlerkette, damit errors.As sie nicht mit der Ablehnung eines Blocks verwechselt.
type Modulfehler struct {
	Modul   string
	Ursache error
}

// Code liefert Kennung und Namen des Fehlers aus der Spezifikation. Hat die Ursache einen Code, gilt dieser.
func (f Modulfehler) Code() string { return code(f.Ursache, "SPEC-122 MODULE_FAILED") }

func (f Modulfehler) Error() string { return fmt.Sprintf("Modul %s: %v", f.Modul, f.Ursache) }

// Lesefehler beendet einen Lauf im Lesebetrieb. Position ist der erste nicht gelesene Frame. Die Ursache
// steht wie bei Modulfehler nicht in der Fehlerkette.
type Lesefehler struct {
	Position int64
	Ursache  error
}

// Code liefert Kennung und Namen des Fehlers aus der Spezifikation. Hat die Ursache einen Code, gilt dieser.
func (f Lesefehler) Code() string { return code(f.Ursache, "SPEC-012 INVALID_INPUT") }

func (f Lesefehler) Error() string {
	return fmt.Sprintf("Quelle ab Frame %d: %v", f.Position, f.Ursache)
}

func code(ursache error, sonst string) string {
	var eigener interface{ Code() string }
	if errors.As(ursache, &eigener) {
		return eigener.Code()
	}

	return sonst
}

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

// Aktiv ist der Versuch, einen Lauf ohne Ende zu ersetzen (SPEC-086).
type Aktiv struct {
	Kennung string
}

// Code liefert Kennung und Namen des Fehlers aus der Spezifikation.
func (Aktiv) Code() string { return "SPEC-086 INVALID_STATE" }

func (f Aktiv) Error() string { return fmt.Sprintf("Lauf zu Auftrag %q ist nicht beendet", f.Kennung) }
