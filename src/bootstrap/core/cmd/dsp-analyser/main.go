// Das Programm dsp-analyser in der Variante Core.
package main

import (
	"os"

	"github.com/open-audio-lab/dsp-analyser/src/bootstrap/core"
)

func main() {
	os.Exit(core.Ausfuehren(os.Args[1:]))
}
