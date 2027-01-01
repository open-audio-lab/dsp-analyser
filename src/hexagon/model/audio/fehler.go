package audio

import "fmt"

// OhneKanal steht in Eingabefehler.Kanal, wenn der Fehler keinen einzelnen Samplewert betrifft.
const OhneKanal = -1

// Eingabefehler ist eine Ablehnung nach SPEC-012. Kanal zählt ab null, Frame ist die Position im
// Abschnitt. Beide gelten nur, wenn Kanal nicht OhneKanal ist.
type Eingabefehler struct {
	Kanal int
	Frame int64
	Grund string
}

// Code liefert Kennung und Namen des Fehlers aus der Spezifikation.
func (Eingabefehler) Code() string { return "SPEC-012 INVALID_INPUT" }

func (f Eingabefehler) Error() string {
	if f.Kanal == OhneKanal {
		return f.Grund
	}

	return fmt.Sprintf("Kanal %d, Frame %d: %s", f.Kanal, f.Frame, f.Grund)
}

// Laengengrenze heißt nach SPEC-026, dass eine Quelle unbekannter Länge im Lauf ihre Grenze in Bytes erreicht.
type Laengengrenze struct{ Grenze int64 }

// Code liefert Kennung und Namen des Fehlers aus der Spezifikation.
func (Laengengrenze) Code() string { return "SPEC-014 LIMIT_REACHED" }

func (g Laengengrenze) Error() string { return fmt.Sprintf("mehr als %d Bytes", g.Grenze) }

func ungueltig(form string, werte ...any) error {
	return Eingabefehler{Kanal: OhneKanal, Grund: fmt.Sprintf(form, werte...)}
}
