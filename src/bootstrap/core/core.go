// Package core verdrahtet den Umfang von Core (ARC-012). Welche Adapter und fremden Module es
// erreichen darf, nennt erlaubnisliste.txt.
package core

import (
	"os"

	"github.com/open-audio-lab/dsp-analyser/src/adapters/driving/cli"
)

// Ausfuehren startet die Kommandozeile von Core mit Standardausgabe und Standardfehler und
// liefert den Exitcode.
func Ausfuehren(argumente []string) int {
	return int(cli.Ausfuehren(cli.Angebot{Variante: "Core"}, argumente, os.Stdout, os.Stderr))
}
