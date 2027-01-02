package cli_test

import (
	"errors"
	"io"
	"strings"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/adapters/driving/cli"
)

// TestWebBefehl weist Ströme und Exitcodes des Befehls `web` nach SPEC-067 nach (LH-FA-156).
func TestWebBefehl(t *testing.T) {
	const adresse, code = "http://127.0.0.1:4711/", "geheimer-code"

	bereitUndEnde := func(ohne bool, bereit func(string, string) error) error {
		if ohne {
			return bereit(adresse, "")
		}

		return bereit(adresse, code)
	}

	for name, fall := range map[string]struct {
		argumente  []string
		keinTerm   bool
		betreiben  func(bool, func(string, string) error) error
		ziel       io.Writer
		ausgang    cli.Ausgang
		aus        string
		diagnose   string
		ohneAufruf bool
	}{
		"Start und Ende": {betreiben: bereitUndEnde, ausgang: 0, aus: adresse + "\n", diagnose: "Startcode: " + code + "\n"},
		"kein Terminal":  {keinTerm: true, ausgang: 2, diagnose: "SPEC-011 INVALID_CONFIG: web braucht", ohneAufruf: true},
		"Argument":       {argumente: []string{"--port"}, ausgang: 2, diagnose: `unzulässiges Argument "--port"`, ohneAufruf: true},
		"ohne Startcode": {
			argumente: []string{"--ohne-startcode"}, keinTerm: true, betreiben: bereitUndEnde, ausgang: 0, aus: adresse + "\n",
			diagnose: "Ohne Startcode: Jedes Programm und jeder Nutzer auf diesem Rechner kann Aufträge starten und " +
				"Ergebnisse lesen.\nBeenden mit Strg+C\n",
		},
		"Option doppelt": {
			argumente: []string{"--ohne-startcode", "--ohne-startcode"}, ausgang: 2,
			diagnose: `unzulässiges Argument "--ohne-startcode"`, ohneAufruf: true,
		},
		"Option mit Wert": {
			argumente: []string{"--ohne-startcode=true"}, ausgang: 2,
			diagnose: `unzulässiges Argument "--ohne-startcode=true"`, ohneAufruf: true,
		},
		"Option abgekürzt": {
			argumente: []string{"--ohne"}, ausgang: 2, diagnose: `unzulässiges Argument "--ohne"`, ohneAufruf: true,
		},
		"Option mit einem Strich": {
			argumente: []string{"-ohne-startcode"}, ausgang: 2,
			diagnose: `unzulässiges Argument "-ohne-startcode"`, ohneAufruf: true,
		},
		"Option nach Argument": {
			argumente: []string{"x", "--ohne-startcode"}, ausgang: 2, diagnose: `unzulässiges Argument "x"`, ohneAufruf: true,
		},
		"Bindefehler": {
			betreiben: func(bool, func(string, string) error) error { return errors.New("Adresse belegt") },
			ausgang:   1, diagnose: "SPEC-117 LISTEN_FAILED: Adresse belegt",
		},
		"Ausgabe scheitert": {betreiben: bereitUndEnde, ziel: defekt{}, ausgang: 1, diagnose: "SPEC-015 OUTPUT_FAILED: Ziel voll"},
	} {
		t.Run(name, func(t *testing.T) {
			var (
				aus, diagnose strings.Builder
				aufrufe       int
			)

			befehl := cli.WebBefehl(cli.Webstart{
				Terminal: func() bool { return !fall.keinTerm },
				Betreiben: func(ohne bool, bereit func(string, string) error) error {
					aufrufe++

					return fall.betreiben(ohne, bereit)
				},
			})

			ziel := fall.ziel
			if ziel == nil {
				ziel = &aus
			}

			angebot := cli.Angebot{Variante: "Probe", Befehle: []cli.Befehl{befehl}}
			if ist := cli.Ausfuehren(angebot, append([]string{"web"}, fall.argumente...), ziel, &diagnose); ist != fall.ausgang {
				t.Errorf("Ausgang: Soll %d, Ist %d", fall.ausgang, ist)
			}

			pruefeStrom(t, "Ausgabe", aus.String(), fall.aus)
			pruefeStrom(t, "Diagnose", diagnose.String(), fall.diagnose)

			if strings.Contains(aus.String(), code) {
				t.Error("Startcode steht in der Ausgabe")
			}

			if fall.ziel != nil && strings.Contains(diagnose.String(), code) {
				t.Error("Startcode erscheint trotz gescheiterter Ausgabe")
			}

			if fall.ohneAufruf && aufrufe > 0 {
				t.Error("Zugang wurde gestartet")
			}
		})
	}
}
