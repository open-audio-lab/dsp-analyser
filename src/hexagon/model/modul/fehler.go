package modul

import "fmt"

// Konfigurationsfehler ist eine Ablehnung der Planung nach SPEC-011. Schluessel nennt den Parameter
// oder die Angabe des Eingangs oder Auftrags. Modul ist leer, wenn die Angabe kein Modul betrifft.
type Konfigurationsfehler struct {
	Modul      string
	Schluessel string
	Grund      string
}

// Code liefert Kennung und Namen des Fehlers aus der Spezifikation.
func (Konfigurationsfehler) Code() string { return "SPEC-011 INVALID_CONFIG" }

func (f Konfigurationsfehler) Error() string {
	if f.Modul == "" {
		return f.Schluessel + ": " + f.Grund
	}

	return fmt.Sprintf("Modul %s, %s: %s", f.Modul, f.Schluessel, f.Grund)
}

// Zustandsfehler ist ein Aufruf nach dem Ende des Laufs (SPEC-086). Er verbraucht nichts.
type Zustandsfehler struct {
	Aufruf string
}

// Code liefert Kennung und Namen des Fehlers aus der Spezifikation.
func (Zustandsfehler) Code() string { return "SPEC-086 INVALID_STATE" }

func (f Zustandsfehler) Error() string { return f.Aufruf + " nach dem Ende des Laufs" }
