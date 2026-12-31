// Package cli übersetzt Kommandozeilenargumente in Befehle (ARC-002). Es gehört nicht zur
// öffentlichen API.
package cli

import (
	"fmt"
	"io"
	"strings"
)

// Ausgang ist der Exitcode eines Befehls nach SPEC-052.
type Ausgang int

// Die Ausgänge der Kommandozeile.
const (
	// Erfolg meldet einen vollständig bestätigten Abschluss.
	Erfolg Ausgang = 0
	// Ablauffehler meldet einen technischen Ein-, Ausgabe- oder Ablauffehler.
	Ablauffehler Ausgang = 1
	// Ungueltig meldet ungültige Argumente, Konfiguration oder Ressourcen.
	Ungueltig Ausgang = 2
)

// Befehl ist ein Unterbefehl des Programms. Ausfuehren schreibt Ergebnisse nach aus und
// Diagnosen nach diagnose.
type Befehl struct {
	Name       string
	Zweck      string
	Ausfuehren func(argumente []string, aus, diagnose io.Writer) Ausgang
}

// Angebot nennt die Variante des Programms und die Befehle, die ihre Verdrahtung bereitstellt.
type Angebot struct {
	Variante string
	Befehle  []Befehl
}

// Ausfuehren wählt den Befehl nach dem ersten Argument und übergibt ihm die übrigen. `help`,
// `-h` und `--help` zeigen das Angebot. Ein fehlender oder unbekannter Befehl endet mit
// Diagnose und Ungueltig.
func Ausfuehren(angebot Angebot, argumente []string, aus, diagnose io.Writer) Ausgang {
	if len(argumente) == 0 {
		return ungueltig(diagnose, "Befehl fehlt")
	}

	name, rest := argumente[0], argumente[1:]

	switch name {
	case "help", "-h", "--help":
		if len(rest) > 0 {
			return ungueltig(diagnose, fmt.Sprintf("unzulässiges Argument %q nach %s", rest[0], name))
		}

		return hilfe(angebot, aus, diagnose)
	}

	for _, befehl := range angebot.Befehle {
		if befehl.Name == name {
			return befehl.Ausfuehren(rest, aus, diagnose)
		}
	}

	return ungueltig(diagnose, fmt.Sprintf("unbekannter Befehl %q", name))
}

func hilfe(angebot Angebot, aus, diagnose io.Writer) Ausgang {
	var text strings.Builder

	fmt.Fprintf(&text, "dsp-analyser (%s)\n\nAufruf: dsp-analyser <Befehl> [Argumente]\n\nBefehle:\n", angebot.Variante)

	for _, befehl := range angebot.Befehle {
		fmt.Fprintf(&text, "  %-10s %s\n", befehl.Name, befehl.Zweck)
	}

	fmt.Fprintf(&text, "  %-10s %s\n", "help", "zeigt diese Übersicht")

	if _, err := io.WriteString(aus, text.String()); err != nil {
		return melde(diagnose, Ablauffehler, "SPEC-015 OUTPUT_FAILED", err.Error())
	}

	return Erfolg
}

func ungueltig(diagnose io.Writer, grund string) Ausgang {
	return melde(diagnose, Ungueltig, "SPEC-011 INVALID_CONFIG", grund+", Übersicht mit dsp-analyser help")
}

// melde schreibt eine Diagnose mit Fehlercode nach SPEC-017. Der Ausgang bleibt auch dann
// gleich, wenn sich die Diagnose nicht schreiben lässt.
func melde(diagnose io.Writer, ausgang Ausgang, code, grund string) Ausgang {
	_, _ = fmt.Fprintf(diagnose, "dsp-analyser: %s: %s\n", code, grund)

	return ausgang
}
