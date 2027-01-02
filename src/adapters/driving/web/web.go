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
	// Die vier folgenden Ports führen dieselben Läufe.
	Lesebetrieb     driving.Lesebetrieb
	Laufsteuerung   driving.Laufsteuerung
	Laufbeobachtung driving.Laufbeobachtung
	Ergebnisabruf   driving.Ergebnisabruf
	// Programmversion steht im Status jedes Auftrags.
	Programmversion string
	// Ergebnisgrenze ist die Grenze der Ergebnisablage in Bytes. Jeder Auftrag plant mit ihr, die Ablage
	// setzt sie durch.
	Ergebnisgrenze int64
	// Dateigrenze ist die größte Mediendatei in Bytes.
	Dateigrenze int64
	// Auftragsbereich ist das Verzeichnis, in dem jeder Serverlauf seine Dateien ablegt.
	Auftragsbereich string
	// Meldungen erhält Störungen im Betrieb.
	Meldungen io.Writer
	// OhneStartcode gibt jeder Seite der eigenen Adresse Zugang, der Startcode ist dann leer.
	OhneStartcode bool
}

// Betreiben prüft die eingebettete Oberfläche, bindet einen freien Port auf 127.0.0.1, ruft danach
// bereit mit Adresse und Startcode auf und bedient Anfragen bis zum Ende von ctx. Danach sind
// Listener, Sitzung und Messung beendet und die Dateien des Laufs entfernt, die Rückgabe ist nil. Ohne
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

	beginne := neueSitzung
	if z.OhneStartcode {
		beginne = offeneSitzung
	}

	zugang, startcode := beginne()

	if err := bereit(schema+host+"/", startcode); err != nil {
		return errors.Join(err, dateien.schliesse())
	}

	platz := &auftraege{
		betrieb: z.Lesebetrieb, steuerung: z.Laufsteuerung, beobachtung: z.Laufbeobachtung, abruf: z.Ergebnisabruf,
		version: z.Programmversion, dateien: dateien, meldungen: meldungen, naechste: 1,
		abrufe:  map[*http.ResponseController]struct{}{},
		grenzen: grenzangabe{InputFileBytes: z.Dateigrenze, ResultStoreBytes: z.Ergebnisgrenze},
	}

	err = bediene(ctx, lauscher, func() { zugang.beenden(); platz.beende() }, &http.Server{
		Handler: &annahme{host: host, zugang: zugang, oberflaeche: oberflaeche, profile: z.Profile, auftraege: platz},
		// Gilt für Kopf und Inhalt zusammen.
		ReadTimeout:    lesefrist,
		IdleTimeout:    leerlauf,
		MaxHeaderBytes: kopfgrenze,
		ErrorLog:       meldungen,
		// Auch `OPTIONS *` durchläuft damit die Prüfung der Herkunft.
		DisableGeneralOptionsHandler: true,
	})

	// Die Messung liest ihre Datei bis zum Ende des Laufs.
	platz.warte()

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

// bediene ruft beende auf, bevor der Server endet. Danach ist jede Verbindung getrennt.
func bediene(ctx context.Context, lauscher net.Listener, beende func(), server *http.Server) error {
	ende := make(chan error, 1)

	go func() { ende <- server.Serve(lauscher) }()

	select {
	case err := <-ende:
		beende()

		return errors.Join(fmt.Errorf("lokaler Zugang abgebrochen: %w", err), server.Close())
	case <-ctx.Done():
	}

	beende()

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
