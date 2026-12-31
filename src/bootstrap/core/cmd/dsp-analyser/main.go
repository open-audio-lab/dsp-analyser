// Das Programm dsp-analyser in der Variante Core.
package main

import (
	"os"
	"os/signal"
	"syscall"

	"github.com/open-audio-lab/dsp-analyser/src/bootstrap/core"
)

func main() {
	// Eine abgebrochene Pipe erreicht die Kommandozeile damit als Schreibfehler.
	signal.Ignore(syscall.SIGPIPE)
	os.Exit(core.Ausfuehren(os.Args[1:]))
}
