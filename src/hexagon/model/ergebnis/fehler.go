package ergebnis

import "fmt"

// Rueckstau heißt, dass das Ziel nichts übernommen hat und denselben Datensatz später annimmt.
type Rueckstau struct{}

func (Rueckstau) Error() string { return "Ergebnisziel nimmt gerade nichts an" }

// Grenzfehler ist eine Ablehnung nach SPEC-014. Das Ziel hat nichts übernommen und nimmt von diesem
// Auftrag nur noch den Abschluss an.
type Grenzfehler struct {
	// Bedarf ist der nötige freie Platz in Bytes, beim Abschluss nur der Teil über der Abschlussreserve.
	// Frei ist der verbliebene Platz.
	Bedarf int64
	Frei   int64
	Grenze int64
}

// Code liefert Kennung und Namen des Fehlers aus der Spezifikation.
func (Grenzfehler) Code() string { return "SPEC-014 LIMIT_REACHED" }

func (f Grenzfehler) Error() string {
	return fmt.Sprintf("Ergebnisablage voll: %d Bytes nötig, %d von %d frei", f.Bedarf, f.Frei, f.Grenze)
}

// Ausgabefehler ist der Ausfall des Ziels nach SPEC-015. Es nimmt von diesem Auftrag nichts mehr an.
type Ausgabefehler struct {
	Grund string
}

// Code liefert Kennung und Namen des Fehlers aus der Spezifikation.
func (Ausgabefehler) Code() string { return "SPEC-015 OUTPUT_FAILED" }

func (f Ausgabefehler) Error() string { return f.Grund }
