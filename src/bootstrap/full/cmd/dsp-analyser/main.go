// Das Programm dsp-analyser in der Variante Full.
package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/open-audio-lab/dsp-analyser/src/bootstrap/full"
)

func main() {
	// Eine abgebrochene Pipe erreicht die Kommandozeile damit als Schreibfehler.
	signal.Ignore(syscall.SIGPIPE)
	os.Exit(full.Ausfuehren(os.Args[1:]))
}
