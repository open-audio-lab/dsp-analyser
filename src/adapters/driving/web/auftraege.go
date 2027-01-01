package web

import (
	"errors"
	"io"
	"log"
	"net/http"
	"strconv"
	"sync"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driving"
)

const auftragspfad = "/api/jobs"

// KOPPLUNG: Die Feldnamen stehen in SPEC-067, die Oberfläche liest sie in ui/src/api.ts.
type (
	auftragsstand struct {
		ReservedStart *int64      `json:"reserved_start"`
		LastJob       *laufangabe `json:"last_job"`
		NextStart     int64       `json:"next_start"`
	}

	laufangabe struct {
		ID        string `json:"id"`
		Start     int64  `json:"start"`
		StatusURL string `json:"status_url"`
	}
)

// auftraege ist der eine Ausführungsplatz der Sitzung nach SPEC-067. Er ist von der Reservierung einer
// Startnummer bis zur Ablehnung oder zum Ende des Laufs belegt.
//
// KOPPLUNG: Die Ergebnisablage des Programms meldet keinen Rückstau. Lies kehrt deshalb erst mit dem Ende
// des Laufs zurück.
type auftraege struct {
	betrieb     driving.Lesebetrieb
	steuerung   driving.Laufsteuerung
	beobachtung driving.Laufbeobachtung
	abruf       driving.Ergebnisabruf
	dateien     *bereich
	grenzen     grenzangabe
	version     string
	meldungen   *log.Logger

	// arbeit zählt die Belegungen des Platzes. Nach beende kommt keine hinzu.
	arbeit sync.WaitGroup

	schloss sync.Mutex
	// naechste ist die nächste freie Startnummer, reserviert die belegte oder null.
	naechste   int64
	reserviert int64
	// letzter ist der letzte angenommene Lauf, aktiv dessen Kennung, solange er den Platz belegt.
	letzter *laufangabe
	verlauf verlauf
	aktiv   string
	// abrufe sind die Verbindungen, über die gerade das Ergebnis von letzter hinausgeht.
	abrufe map[*http.ResponseController]struct{}
	endet  bool
}

func (a *auftraege) bediene(w http.ResponseWriter, r *http.Request) {
	if lesend(r) {
		antworte(w, a.stand())

		return
	}

	if r.Method != http.MethodPost {
		falscheMethode(w, "GET, HEAD, POST")

		return
	}

	mitFrist(w, r, uebertragungsfrist)

	rest := r.Body
	stand, status, err := a.reicheEin(r)

	if err != nil {
		abgelehnt := uebertragungsfehler(err)
		antworteGanz(w, abgelehnt.status, abgelehnt.angabe)
	} else {
		antworteGanz(w, status, stand)
	}

	verwirfRest(w, rest, a.grenzen.InputFileBytes)
}

// verwirfRest sendet die Antwort und liest danach weiter. Ein Browser liest die Antwort erst, wenn er seinen
// Inhalt gesendet hat.
func verwirfRest(w http.ResponseWriter, rest io.Reader, grenze int64) {
	if http.NewResponseController(w).Flush() != nil {
		return
	}

	_, _ = io.Copy(io.Discard, io.LimitReader(rest, grenze))
}

// reicheEin nimmt das Formular an und startet den Lauf. Der Status unterscheidet den neuen Lauf von der
// Wiederholung eines früheren Starts.
func (a *auftraege) reicheEin(r *http.Request) (auftragsstand, int, error) {
	nummer, err := startnummer(r.Header)
	if err != nil {
		return auftragsstand{}, 0, err
	}

	stand, neu, err := a.reserviere(nummer)
	if err != nil || !neu {
		return stand, http.StatusOK, err
	}

	angenommen := false

	defer func() {
		if !angenommen {
			a.gibFrei()
		}
	}()

	stand, err = a.starte(r, nummer)
	angenommen = err == nil

	return stand, http.StatusAccepted, err
}

// startnummer liest den Idempotency-Key.
func startnummer(kopf http.Header) (int64, error) {
	werte := kopf.Values("Idempotency-Key")
	if len(werte) != 1 {
		return 0, lehneAb(http.StatusBadRequest, "", "Idempotency-Key muss genau einmal vorkommen")
	}

	nummer, err := strconv.ParseInt(werte[0], 10, 64)
	if err != nil || nummer < 1 {
		return 0, lehneAb(http.StatusBadRequest, "", "Idempotency-Key ist keine ganze Zahl ab eins")
	}

	return nummer, nil
}

// reserviere belegt den Platz mit der nächsten freien Nummer. Bei einer Wiederholung ist der zweite Wert
// falsch, und der Stand ist der vorhandene.
func (a *auftraege) reserviere(nummer int64) (auftragsstand, bool, error) {
	a.schloss.Lock()
	defer a.schloss.Unlock()

	switch {
	case a.endet:
		return auftragsstand{}, false, lehneNachEndeAb()
	case nummer == a.reserviert || a.letzter != nil && nummer == a.letzter.Start:
		return a.lies(), false, nil
	case nummer != a.naechste:
		return auftragsstand{}, false, lehneAb(http.StatusConflict, "", "Startnummer ist nicht die nächste freie")
	case a.reserviert != 0 || a.aktiv != "":
		return auftragsstand{}, false, lehneAb(http.StatusConflict, "", "Ausführungsplatz ist belegt")
	}

	a.reserviert = nummer
	a.naechste++
	a.arbeit.Add(1)

	return a.lies(), true, nil
}

func lehneNachEndeAb() error {
	return lehneAb(http.StatusServiceUnavailable, "", "Programm wird beendet")
}

// gibFrei hebt die Reservierung auf. Ihre Nummer ist verbraucht.
func (a *auftraege) gibFrei() {
	a.schloss.Lock()
	defer a.schloss.Unlock()

	a.reserviert = 0
	a.arbeit.Done()
}

// starte übergibt dem Kern die vollständig empfangene Datei. Nach einem Fehler ist sie entfernt, oder der
// Löschfehler ist gemeldet.
func (a *auftraege) starte(r *http.Request, nummer int64) (auftragsstand, error) {
	eingang, err := a.dateien.nimmFormular(r, a.grenzen.InputFileBytes)
	if err != nil {
		a.meldeLoeschfehler(err)

		return auftragsstand{}, err
	}

	// Das Ende des Programms kann während der Übertragung begonnen haben.
	if a.amEnde() {
		a.entferne(eingang.datei)

		return auftragsstand{}, lehneNachEndeAb()
	}

	wunsch := auftrag.Auftrag{Module: eingang.module, Ergebnisplatz: a.grenzen.ResultStoreBytes}
	if letzter := a.stand().LastJob; letzter != nil {
		wunsch.Ersetzt = letzter.ID
	}

	kennung, plan, err := a.betrieb.StarteQuelle(a.dateien.pfad(eingang.datei), wunsch)
	if err != nil {
		a.entferne(eingang.datei)

		return auftragsstand{}, startfehler(err)
	}

	stand := a.nimmAn(kennung, nummer, plan)

	go a.fuehreAus(kennung, eingang.datei)

	return stand, nil
}

// nimmAn macht aus der Reservierung den laufenden Auftrag. Der Platz bleibt dabei belegt.
func (a *auftraege) nimmAn(kennung string, nummer int64, plan auftrag.Plan) auftragsstand {
	a.schloss.Lock()
	defer a.schloss.Unlock()

	a.reserviert, a.aktiv = 0, kennung
	a.letzter = &laufangabe{ID: kennung, Start: nummer, StatusURL: auftragspfad + "/" + kennung}
	a.verlauf = verlauf{plan: plan}
	a.brichAbrufeAb()

	return a.lies()
}

// fuehreAus misst bis zum Ende des Laufs, entfernt die Datei und gibt danach den Platz frei. Warum ein Lauf
// scheitert, steht in seinem Stand.
func (a *auftraege) fuehreAus(kennung, datei string) {
	defer a.arbeit.Done()

	// Das Ende des Programms kann während des Starts begonnen haben.
	if a.amEnde() {
		_, _ = a.steuerung.BrichAb(kennung)
	}

	_, _ = a.betrieb.Lies(kennung)
	a.entferne(datei)

	a.schloss.Lock()
	defer a.schloss.Unlock()

	a.aktiv = ""
}

func (a *auftraege) entferne(datei string) {
	a.meldeLoeschfehler(a.dateien.entferne(datei))
}

func (a *auftraege) meldeLoeschfehler(err error) {
	if f := new(loeschfehler); errors.As(err, f) {
		a.meldungen.Printf("hochgeladene Datei nicht entfernt: %v", *f)
	}
}

func (a *auftraege) stand() auftragsstand {
	a.schloss.Lock()
	defer a.schloss.Unlock()

	return a.lies()
}

// lies setzt das Schloss voraus.
func (a *auftraege) lies() auftragsstand {
	stand := auftragsstand{LastJob: a.letzter, NextStart: a.naechste}

	if nummer := a.reserviert; nummer != 0 {
		stand.ReservedStart = &nummer
	}

	return stand
}

func (a *auftraege) amEnde() bool {
	a.schloss.Lock()
	defer a.schloss.Unlock()

	return a.endet
}

// beende sperrt neue Starts und bricht den laufenden Auftrag ab. Eine Übertragung endet erst mit ihrer
// Verbindung.
func (a *auftraege) beende() {
	a.schloss.Lock()
	a.endet = true
	aktiv := a.aktiv
	a.schloss.Unlock()

	if aktiv != "" {
		_, _ = a.steuerung.BrichAb(aktiv)
	}
}

// warte kehrt zurück, sobald der Platz nach beende frei ist.
func (a *auftraege) warte() { a.arbeit.Wait() }
