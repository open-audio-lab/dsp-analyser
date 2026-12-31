package cli

import (
	"fmt"
	"io"
)

// Webstart verbindet den Befehl `web` mit seiner Umgebung.
type Webstart struct {
	// Terminal meldet, ob die Diagnose an ein interaktives Terminal geht.
	Terminal func() bool
	// Betreiben bindet den lokalen Zugang, ruft danach bereit einmal auf und kehrt am Ende der
	// Sitzung zurück. Ein Fehler von bereit beendet den Lauf mit diesem Fehler.
	Betreiben func(bereit func(adresse, startcode string) error) error
}

// WebBefehl liefert den Befehl `web` nach SPEC-067. Der Startcode geht nur an die Diagnose und
// nur an ein Terminal.
func WebBefehl(start Webstart) Befehl {
	return Befehl{
		Name:  "web",
		Zweck: "startet die lokale Bedienung im Browser",
		Ausfuehren: func(argumente []string, aus, diagnose io.Writer) Ausgang {
			if len(argumente) > 0 {
				return ungueltig(diagnose, fmt.Sprintf("unzulässiges Argument %q nach web", argumente[0]))
			}

			if !start.Terminal() {
				return melde(diagnose, Ungueltig, "SPEC-011 INVALID_CONFIG",
					"web braucht Standardfehler an einem interaktiven Terminal, dort erscheint der Startcode")
			}

			return betreibe(start, aus, diagnose)
		},
	}
}

func betreibe(start Webstart, aus, diagnose io.Writer) Ausgang {
	var ausgabe error

	err := start.Betreiben(func(adresse, startcode string) error {
		if _, ausgabe = fmt.Fprintln(aus, adresse); ausgabe != nil {
			return ausgabe
		}

		_, ausgabe = fmt.Fprintf(diagnose, "Startcode: %s\nBeenden mit Strg+C\n", startcode)

		return ausgabe
	})

	switch {
	case ausgabe != nil:
		return melde(diagnose, Ablauffehler, "SPEC-015 OUTPUT_FAILED", ausgabe.Error())
	case err != nil:
		return melde(diagnose, Ablauffehler, "SPEC-117 LISTEN_FAILED", err.Error())
	default:
		return Erfolg
	}
}
