// Package web stellt den lokalen HTTP-Zugang nach SPEC-067 bereit (ARC-019). Es gehört nicht
// zur öffentlichen API.
package web

import (
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"time"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driving"
)

const (
	lesefrist  = 5 * time.Second
	leerlauf   = 2 * time.Minute
	endfrist   = 2 * time.Second
	kopfgrenze = 16 << 10
	bindeziel  = "127.0.0.1:0"
	schema     = "http://"
	bindenetz  = "tcp4"
	codegrenze = 4 << 10
)

// Zugang verbindet den lokalen Zugang mit dem Kern und seiner Umgebung.
type Zugang struct {
	// Profile liefert die Module, die der Zugang anbietet.
	Profile driving.Profilabfrage
	// Ergebnisgrenze ist die Grenze der Ergebnisablage in Bytes. Der Zugang nennt sie nur, die Ablage
	// setzt sie durch.
	Ergebnisgrenze int64
	// Dateigrenze ist die größte Mediendatei in Bytes.
	Dateigrenze int64
	// Auftragsbereich ist das Verzeichnis, in dem jeder Serverlauf seine Dateien ablegt.
	Auftragsbereich string
	// Meldungen erhält Störungen im Betrieb.
	Meldungen io.Writer
}

// Betreiben prüft die eingebettete Oberfläche, bindet einen freien Port auf 127.0.0.1, ruft danach
// bereit mit Adresse und Startcode auf und bedient Anfragen bis zum Ende von ctx. Danach sind
// Listener und Sitzung beendet und die Dateien des Laufs entfernt, die Rückgabe ist nil. Ohne
// vollständige Oberfläche, ohne Auftragsbereich oder bei einem Fehler von bereit endet der Zugang mit
// diesem Fehler.
func (z Zugang) Betreiben(ctx context.Context, bereit func(adresse, startcode string) error) error {
	inhalt, err := fs.Sub(buendel, "dist")
	if err != nil {
		return fmt.Errorf("eingebettete Oberfläche nicht lesbar: %w", err)
	}

	return z.betreibe(ctx, inhalt, bereit)
}

func (z Zugang) betreibe(ctx context.Context, inhalt fs.FS, bereit func(adresse, startcode string) error) error {
	oberflaeche, err := ladeSeite(inhalt)
	if err != nil {
		return err
	}

	var binder net.ListenConfig

	lauscher, err := binder.Listen(ctx, bindenetz, bindeziel)
	if err != nil {
		return fmt.Errorf("lokaler Zugang nicht gebunden: %w", err)
	}

	defer func() { _ = lauscher.Close() }()

	meldungen := log.New(z.Meldungen, "dsp-analyser: SPEC-117 LISTEN_FAILED: ", 0)

	dateien, err := z.richteBereichEin(meldungen)
	if err != nil {
		return err
	}

	host := lauscher.Addr().String()
	zugang, startcode := neueSitzung()

	if err := bereit(schema+host+"/", startcode); err != nil {
		return errors.Join(err, dateien.schliesse())
	}

	err = bediene(ctx, lauscher, zugang, &http.Server{
		Handler: &annahme{
			host: host, zugang: zugang, oberflaeche: oberflaeche, profile: z.Profile,
			grenzen: grenzangabe{InputFileBytes: z.Dateigrenze, ResultStoreBytes: z.Ergebnisgrenze},
		},
		// Gilt für Kopf und Inhalt zusammen.
		ReadTimeout:    lesefrist,
		IdleTimeout:    leerlauf,
		MaxHeaderBytes: kopfgrenze,
		ErrorLog:       meldungen,
		// Auch `OPTIONS *` durchläuft damit die Prüfung der Herkunft.
		DisableGeneralOptionsHandler: true,
	})

	return errors.Join(err, dateien.schliesse())
}

// richteBereichEin räumt zuerst die Dateien abgestürzter Läufe auf. Gelingt das nicht, startet der
// Zugang mit einer Meldung.
func (z Zugang) richteBereichEin(meldungen *log.Logger) (*bereich, error) {
	ablage, err := oeffneAblage(z.Auftragsbereich)
	if err != nil {
		return nil, err
	}

	if err := raeumeAuf(ablage); err != nil {
		meldungen.Print(err)
	}

	return oeffneBereich(ablage)
}

func bediene(ctx context.Context, lauscher net.Listener, zugang *sitzung, server *http.Server) error {
	ende := make(chan error, 1)

	go func() { ende <- server.Serve(lauscher) }()

	select {
	case err := <-ende:
		zugang.beenden()

		return fmt.Errorf("lokaler Zugang abgebrochen: %w", err)
	case <-ctx.Done():
	}

	zugang.beenden()

	frist, freigeben := context.WithTimeout(context.WithoutCancel(ctx), endfrist)
	defer freigeben()

	// Verbindungen, die die Frist überschreiten, trennt Close.
	if server.Shutdown(frist) != nil {
		_ = server.Close()
	}

	if err := <-ende; !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("lokaler Zugang abgebrochen: %w", err)
	}

	return nil
}
