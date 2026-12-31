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

// Betreiben prüft die eingebettete Oberfläche, bindet einen freien Port auf 127.0.0.1, ruft danach
// bereit mit Adresse und Startcode auf und bedient Anfragen bis zum Ende von ctx. Danach sind
// Listener und Sitzung beendet, die Rückgabe ist nil. Ohne vollständige Oberfläche oder bei einem
// Fehler von bereit endet der Zugang mit diesem Fehler. Störungen im Betrieb stehen in meldungen.
func Betreiben(ctx context.Context, meldungen io.Writer, bereit func(adresse, startcode string) error) error {
	inhalt, err := fs.Sub(buendel, "dist")
	if err != nil {
		return fmt.Errorf("eingebettete Oberfläche nicht lesbar: %w", err)
	}

	return betreibe(ctx, meldungen, inhalt, bereit)
}

func betreibe(ctx context.Context, meldungen io.Writer, inhalt fs.FS, bereit func(adresse, startcode string) error) error {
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

	host := lauscher.Addr().String()
	zugang, startcode := neueSitzung()

	if err := bereit(schema+host+"/", startcode); err != nil {
		return err
	}

	return bediene(ctx, lauscher, zugang, &http.Server{
		Handler: &annahme{host: host, zugang: zugang, oberflaeche: oberflaeche},
		// Gilt für Kopf und Inhalt zusammen.
		ReadTimeout:    lesefrist,
		IdleTimeout:    leerlauf,
		MaxHeaderBytes: kopfgrenze,
		ErrorLog:       log.New(meldungen, "dsp-analyser: SPEC-117 LISTEN_FAILED: ", 0),
		// Auch `OPTIONS *` durchläuft damit die Prüfung der Herkunft.
		DisableGeneralOptionsHandler: true,
	})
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
