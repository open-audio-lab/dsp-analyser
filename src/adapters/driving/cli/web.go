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
	// Sitzung zurück. Ein Fehler von bereit beendet den Lauf mit diesem Fehler. Mit ohneStartcode
	// ist der Startcode leer, und jeder Aufruf der Adresse erhält Zugang.
	Betreiben func(ohneStartcode bool, bereit func(adresse, startcode string) error) error
}

const (
	optionOhneStartcode  = "--ohne-startcode"
	hinweisOhneStartcode = "Ohne Startcode: Jedes Programm und jeder Nutzer auf diesem Rechner kann Aufträge starten und " +
		"Ergebnisse lesen."
)

// WebBefehl liefert den Befehl `web` nach SPEC-067. Der Startcode geht nur an die Diagnose und
// nur an ein Terminal. Ohne Startcode ist kein Terminal nötig.
func WebBefehl(start Webstart) Befehl {
	return Befehl{
		Name:  "web",
		Zweck: "startet die lokale Bedienung im Browser, mit " + optionOhneStartcode + " ohne Zugangscode",
		Ausfuehren: func(argumente []string, aus, diagnose io.Writer) Ausgang {
			ohneStartcode := len(argumente) > 0 && argumente[0] == optionOhneStartcode
			if ohneStartcode {
				argumente = argumente[1:]
			}

			if len(argumente) > 0 {
				return ungueltig(diagnose, fmt.Sprintf("unzulässiges Argument %q nach web", argumente[0]))
			}

			if ohneStartcode {
				return betreibe(start.Betreiben, ohneStartcode, aus, diagnose)
			}

			if !start.Terminal() {
				return melde(diagnose, Ungueltig, "SPEC-011 INVALID_CONFIG",
					"web braucht Standardfehler an einem interaktiven Terminal, dort erscheint der Startcode")
			}

			return betreibe(start.Betreiben, ohneStartcode, aus, diagnose)
		},
	}
}

func betreibe(
	betreiben func(bool, func(string, string) error) error, ohneStartcode bool, aus, diagnose io.Writer,
) Ausgang {
	var ausgabe error

	err := betreiben(ohneStartcode, func(adresse, startcode string) error {
		if _, ausgabe = fmt.Fprintln(aus, adresse); ausgabe != nil {
			return ausgabe
		}

		zugang := "Startcode: " + startcode
		if startcode == "" {
			zugang = hinweisOhneStartcode
		}

		_, ausgabe = fmt.Fprintf(diagnose, "%s\nBeenden mit Strg+C\n", zugang)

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
