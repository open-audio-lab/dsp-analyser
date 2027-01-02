// Package full verdrahtet den Umfang von Full (ARC-012). Es übernimmt die Befehle von Core und
// ergänzt die lokale Bedienung im Browser.
package full

import (
	"context"
	"crypto/rand"
	"fmt"
	"os"
	"os/signal"
	"path/filepath"
	"runtime/debug"
	"syscall"

	"github.com/open-audio-lab/dsp-analyser/src/adapters/driven/medien"
	"github.com/open-audio-lab/dsp-analyser/src/adapters/driven/speicher"
	"github.com/open-audio-lab/dsp-analyser/src/adapters/driving/cli"
	"github.com/open-audio-lab/dsp-analyser/src/adapters/driving/web"
	"github.com/open-audio-lab/dsp-analyser/src/bootstrap/core"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/analyse/pegel"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/ergebnisse"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/planung"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/steuerung"
)

// Ausfuehren startet die Kommandozeile von Full mit Standardausgabe und Standardfehler und
// liefert den Exitcode.
func Ausfuehren(argumente []string) int {
	webBefehl := cli.WebBefehl(cli.Webstart{
		Terminal:  func() bool { return istTerminal(os.Stderr) },
		Betreiben: betreibeWeb,
	})
	angebot := cli.Angebot{Variante: "Full", Befehle: append(core.Befehle(), webBefehl)}

	return int(cli.Ausfuehren(angebot, argumente, os.Stdout, os.Stderr))
}

// betreibeWeb beendet den lokalen Zugang bei Strg+C, SIGTERM und dem Schließen des Terminals geordnet.
func betreibeWeb(ohneStartcode bool, bereit func(adresse, startcode string) error) error {
	angebot, err := planung.NeuesAngebot(pegel.Modul{})
	if err != nil {
		return fmt.Errorf("ungültiges Modulangebot: %w", err)
	}

	ablage, err := os.UserCacheDir()
	if err != nil {
		return fmt.Errorf("lokaler Auftragsbereich ohne Ort: %w", err)
	}

	ctx, freigeben := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	defer freigeben()

	ergebnisablage := speicher.NeueAblage(speicher.Sitzungsgrenze)
	dienst := ergebnisse.NeuerDienst(ergebnisablage, ergebnisablage, ergebnisablage)
	laeufe := steuerung.NeueSteuerung(dienst, rand.Text)

	zugang := web.Zugang{
		Profile: angebot, Lesebetrieb: steuerung.NeuerLesebetrieb(laeufe, angebot, medien.Dateien{}),
		Laufsteuerung: laeufe, Laufbeobachtung: laeufe, Ergebnisabruf: dienst, Programmversion: programmversion(),
		Ergebnisgrenze: speicher.Sitzungsgrenze, Dateigrenze: medien.GroessteDatei,
		Auftragsbereich: filepath.Join(ablage, "dsp-analyser"), Meldungen: os.Stderr,
		OhneStartcode: ohneStartcode,
	}

	return zugang.Betreiben(ctx, bereit)
}

// programmversion liest die Version, die Go beim Bau aus dem Quellstand einträgt. Ohne Angabe ist sie wie bei Go
// selbst (devel).
func programmversion() string {
	if angaben, vorhanden := debug.ReadBuildInfo(); vorhanden && angaben.Main.Version != "" {
		return angaben.Main.Version
	}

	return "(devel)"
}
