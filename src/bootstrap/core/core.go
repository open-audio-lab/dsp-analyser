// Package core verdrahtet den Umfang von Core (ARC-012). Welche Adapter und fremden Module es
// erreichen darf, nennt erlaubnisliste.txt.
package core

import (
	"os"

	"github.com/open-audio-lab/dsp-analyser/src/adapters/driving/cli"
)

// Befehle liefert die Befehle, die Core anbietet und Full übernimmt.
func Befehle() []cli.Befehl { return nil }

// Ausfuehren startet die Kommandozeile von Core mit Standardausgabe und Standardfehler und
// liefert den Exitcode.
func Ausfuehren(argumente []string) int {
	return int(cli.Ausfuehren(cli.Angebot{Variante: "Core", Befehle: Befehle()}, argumente, os.Stdout, os.Stderr))
}
