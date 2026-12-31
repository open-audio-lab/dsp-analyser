package cli_test

import (
	"errors"
	"io"
	"slices"
	"strings"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/adapters/driving/cli"
)

// TestAusfuehren weist Befehlswahl, Ströme und Exitcodes nach SPEC-052 nach (LH-RB-04).
func TestAusfuehren(t *testing.T) {
	echo := cli.Befehl{
		Name:  "echo",
		Zweck: "gibt die Argumente aus",
		Ausfuehren: func(argumente []string, aus, diagnose io.Writer) cli.Ausgang {
			_, _ = io.WriteString(aus, strings.Join(argumente, "|"))
			_, _ = io.WriteString(diagnose, "Hinweis")

			return cli.Ablauffehler
		},
	}
	angebot := cli.Angebot{Variante: "Probe", Befehle: []cli.Befehl{echo}}

	for name, fall := range map[string]struct {
		argumente []string
		ausgang   cli.Ausgang
		aus       string
		diagnose  string
	}{
		"bekannter Befehl":       {[]string{"echo", "a", "b c"}, 1, "a|b c", "Hinweis"},
		"Befehl ohne Argumente":  {[]string{"echo"}, 1, "", "Hinweis"},
		"Hilfe hinter Befehl":    {[]string{"echo", "--help"}, 1, "--help", "Hinweis"},
		"kein Befehl":            {nil, 2, "", "SPEC-011 INVALID_CONFIG: Befehl fehlt"},
		"unbekannter Befehl":     {[]string{"analyse"}, 2, "", `SPEC-011 INVALID_CONFIG: unbekannter Befehl "analyse"`},
		"leerer Befehl":          {[]string{""}, 2, "", `unbekannter Befehl ""`},
		"andere Schreibweise":    {[]string{"Echo"}, 2, "", `unbekannter Befehl "Echo"`},
		"unbekannte Option":      {[]string{"--echo"}, 2, "", `unbekannter Befehl "--echo"`},
		"Steuerzeichen maskiert": {[]string{"a\x1b[2J\nb"}, 2, "", `unbekannter Befehl "a\x1b[2J\nb"`},
		"Hilfe":                  {[]string{"help"}, 0, "dsp-analyser (Probe)", ""},
		"Hilfe nennt Befehle":    {[]string{"--help"}, 0, "echo       gibt die Argumente aus", ""},
		"Hilfe kurz":             {[]string{"-h"}, 0, "Aufruf: dsp-analyser <Befehl>", ""},
		"Hilfe mit Argument":     {[]string{"help", "echo"}, 2, "", `unzulässiges Argument "echo"`},
	} {
		t.Run(name, func(t *testing.T) {
			var aus, diagnose strings.Builder

			if ist := cli.Ausfuehren(angebot, fall.argumente, &aus, &diagnose); ist != fall.ausgang {
				t.Errorf("Ausgang: Soll %d, Ist %d", fall.ausgang, ist)
			}

			pruefeStrom(t, "Ausgabe", aus.String(), fall.aus)
			pruefeStrom(t, "Diagnose", diagnose.String(), fall.diagnose)
		})
	}
}

func TestAusgabeziel(t *testing.T) {
	var diagnose strings.Builder

	if ist := cli.Ausfuehren(cli.Angebot{}, []string{"help"}, defekt{}, &diagnose); ist != cli.Ablauffehler {
		t.Errorf("Ausgang: Soll %d, Ist %d", cli.Ablauffehler, ist)
	}

	pruefeStrom(t, "Diagnose", diagnose.String(), "SPEC-015 OUTPUT_FAILED: Ziel voll")

	if ist := cli.Ausfuehren(cli.Angebot{}, slices.Repeat([]string{"x"}, 2), io.Discard, defekt{}); ist != cli.Ungueltig {
		t.Errorf("Ausgang ohne Diagnoseziel: Soll %d, Ist %d", cli.Ungueltig, ist)
	}
}

// pruefeStrom verlangt teil im Text. Ein leerer teil verlangt einen leeren Text.
func pruefeStrom(t *testing.T, name, ist, teil string) {
	t.Helper()

	if teil == "" && ist != "" || !strings.Contains(ist, teil) {
		t.Errorf("%s: Soll %q, Ist %q", name, teil, ist)
	}
}

type defekt struct{}

func (defekt) Write([]byte) (int, error) { return 0, errors.New("Ziel voll") }
