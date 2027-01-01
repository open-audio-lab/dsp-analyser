package web_test

import (
	"bufio"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/open-audio-lab/dsp-analyser/src/adapters/driving/web"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	messung "github.com/open-audio-lab/dsp-analyser/src/hexagon/model/lauf"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
)

// hole liest eine Adresse der Sitzung.
func (l auftragslauf) hole(t *testing.T, pfad string) (int, string) {
	t.Helper()

	antwort, text := l.sende(t, anfrage{"GET", pfad, "", map[string][]string{"Authorization": {"Bearer " + l.token}}, ""})

	if ist := antwort.Header.Get("Content-Type"); ist != "application/json" {
		t.Errorf("%s: Content-Type: Ist %q", pfad, ist)
	}

	return antwort.StatusCode, text
}

func (l auftragslauf) verlange(t *testing.T, pfad string, status int, soll string) {
	t.Helper()

	if ist, text := l.hole(t, pfad); ist != status || text != soll {
		t.Errorf("%s: Soll %d mit\n%s, Ist %d mit\n%s", pfad, status, soll, ist, text)
	}
}

// beginneLauf nimmt einen Auftrag ohne Messung an.
func (l auftragslauf) beginneLauf(t *testing.T, nummer int) {
	t.Helper()

	if status, text := l.reicheEin(t, nummer, teil{"file", "x"}, teil{"profile", leeresProfil}); status != http.StatusAccepted {
		t.Fatalf("Soll 202, Ist %d: %s", status, text)
	}
}

// beendeLauf wartet, bis der Platz frei ist.
func (l auftragslauf) beendeLauf(t *testing.T, pfad string) {
	t.Helper()

	l.kern.fertig <- struct{}{}

	for ende := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) {
		if _, text := l.hole(t, pfad); strings.Contains(text, `"phase":"finished"`) {
			return
		}

		if time.Now().After(ende) {
			t.Fatal("Lauf endet nicht")
		}
	}
}

func langerPlan() auftrag.Plan {
	return auftrag.Plan{
		Quelle:  auftrag.Quellprofil{Eingang: modul.Eingang{Rate: 48_000, Kanaele: 2}, Laenge: 100_000},
		Module:  []auftrag.Modulplan{{Kennung: "level", Version: "1.0"}, {Kennung: "b", Version: "2.1"}},
		Hinweis: &auftrag.Platzhinweis{Reicht: 90_000},
	}
}

const (
	laeuft      = `{"code":null,"part":null,"module":null,"field":null,"message":"Auftrag läuft"}`
	unbekannt   = `{"code":null,"part":null,"module":null,"field":null,"message":"Auftrag ist unbekannt oder ersetzt"}`
	lauf1       = "/api/jobs/lauf-1"
	versionen   = `"build_version":"v1.2.3","module_versions":{"b":"2.1","level":"1.0"},"seeds":{}}`
	ohneAngaben = `"rate_hz":0,"frames":0,"expected_frames":0,"revision":0,"result_fit_frames":null,` +
		`"build_version":"v1.2.3","module_versions":{},"seeds":{}}`
)

// TestStatus folgt einem Lauf durch alle Phasen bis zum Ersetzen (LH-FA-156, SPEC-067).
func TestStatus(t *testing.T) {
	k := neuerKern()
	k.plan = langerPlan()
	l := starteAuftraege(t, k)

	status := func(nummer int, phase, ende string, frames, revision int) string {
		return fmt.Sprintf(`{"id":"lauf-1","sequence":%d,"phase":"%s","completion_status":%s,"diagnosis":null,`+
			`"rate_hz":48000,"frames":%d,"expected_frames":100000,"revision":%d,"result_fit_frames":90000,`,
			nummer, phase, ende, frames, revision) + versionen
	}

	l.verlange(t, lauf1, http.StatusNotFound, unbekannt)
	l.beginneLauf(t, 1)

	k.zeige(messung.Stand{Phase: messung.Analyse})
	l.verlange(t, lauf1, http.StatusOK, status(1, "analysis", "null", 0, 0))
	l.verlange(t, lauf1, http.StatusOK, status(1, "analysis", "null", 0, 0))
	l.verlange(t, lauf1+"/result", http.StatusConflict, laeuft)

	satz := ergebnis.Datensatz{Auftrag: "lauf-1"}

	k.zeige(messung.Stand{Phase: messung.Analyse, Position: 4096}, satz)
	l.verlange(t, lauf1, http.StatusOK, status(2, "analysis", "null", 4096, 1))

	// Auch ein neuer Datensatz oder eine Diagnose allein ist ein neuer Status.
	k.zeige(messung.Stand{Phase: messung.Analyse, Position: 4096}, satz, satz)
	l.verlange(t, lauf1, http.StatusOK, status(3, "analysis", "null", 4096, 2))

	k.zeige(messung.Stand{Phase: messung.Analyse, Position: 4096, Diagnose: errors.New("defekt")}, satz, satz)

	if _, text := l.hole(t, lauf1); !strings.HasPrefix(text, `{"id":"lauf-1","sequence":4,`) {
		t.Errorf("mit Diagnose: Ist %s", text)
	}

	k.zeige(messung.Stand{Phase: messung.Abbruch, Position: 4096}, satz)
	l.verlange(t, lauf1, http.StatusOK, status(5, "cancelling", "null", 4096, 1))

	// Der Kern ist fertig, die Datei belegt den Platz noch.
	k.zeige(messung.Stand{Phase: messung.Beendet, Ende: ergebnis.Abgebrochen, Position: 4096}, satz)
	l.verlange(t, lauf1, http.StatusOK, status(5, "cancelling", "null", 4096, 1))

	k.zeige(messung.Stand{Phase: messung.Beendet, Ende: ergebnis.Vollstaendig, Position: 100_000}, satz, satz)
	l.verlange(t, lauf1, http.StatusOK, status(6, "completing", "null", 100_000, 2))
	l.verlange(t, lauf1+"/result", http.StatusConflict, laeuft)

	l.beendeLauf(t, lauf1)
	l.verlange(t, lauf1, http.StatusOK, status(7, "finished", `"complete"`, 100_000, 2))

	// Nach dem gemeldeten Ende ist der Platz frei.
	l.beginneLauf(t, 2)
	l.verlange(t, lauf1, http.StatusNotFound, unbekannt)
	l.verlange(t, lauf1+"/result", http.StatusNotFound, unbekannt)

	// Die Statusnummer beginnt je Auftrag bei eins.
	if _, text := l.hole(t, "/api/jobs/lauf-2"); !strings.HasPrefix(text, `{"id":"lauf-2","sequence":1,`) {
		t.Errorf("zweiter Auftrag: Ist %s", text)
	}

	k.fertig <- struct{}{}
}

// TestUnbekannteLaenge hält JSON-null für Länge und Hinweis.
func TestUnbekannteLaenge(t *testing.T) {
	k := neuerKern()
	k.plan.Quelle.Laenge = auftrag.UnbekannteLaenge
	l := starteAuftraege(t, k)
	l.beginneLauf(t, 1)
	k.zeige(messung.Stand{Phase: messung.Analyse})

	if _, text := l.hole(t, lauf1); !strings.Contains(text, `"expected_frames":null,"revision":0,"result_fit_frames":null,`) {
		t.Errorf("Ist %s", text)
	}
}

// TestDiagnose prüft Code und Modul jeder Ursache, aus der ein Lauf vorzeitig endet.
func TestDiagnose(t *testing.T) {
	for name, fall := range map[string]struct {
		fehler error
		ende   ergebnis.Abschluss
		soll   string
	}{
		"Ablage voll": {ergebnis.Grenzfehler{Bedarf: 592, Frei: 10, Grenze: 5000}, ergebnis.Unvollstaendig,
			`{"code":"SPEC-014 LIMIT_REACHED","module":null,"message":"Ergebnisablage voll: 592 Bytes nötig, 10 von 5000 frei"}`},
		"Decoder": {messung.Lesefehler{Position: 7, Ursache: audio.Eingabefehler{Kanal: audio.OhneKanal, Grund: "defekt"}},
			ergebnis.Fehlerhaft, `{"code":"SPEC-012 INVALID_INPUT","module":null,"message":"Quelle ab Frame 7: defekt"}`},
		"Modul": {messung.Modulfehler{Modul: "level", Ursache: errors.New("defekt")}, ergebnis.Fehlerhaft,
			`{"code":"SPEC-122 MODULE_FAILED","module":"level","message":"Modul level: defekt"}`},
		"ohne Code": {errors.New("defekt"), ergebnis.Fehlerhaft, `{"code":null,"module":null,"message":"defekt"}`},
	} {
		t.Run(name, func(t *testing.T) {
			k := neuerKern()
			l := starteAuftraege(t, k)
			l.beginneLauf(t, 1)
			k.zeige(messung.Stand{Phase: messung.Beendet, Ende: fall.ende, Diagnose: fall.fehler})
			l.beendeLauf(t, lauf1)

			_, text := l.hole(t, lauf1)
			if soll := fmt.Sprintf(`"completion_status":%q,"diagnosis":%s,`, fall.ende, fall.soll) + ohneAngaben; !strings.HasSuffix(text, soll) {
				t.Errorf("Soll %s\nIst %s", soll, text)
			}

			// Ohne bestätigte Daten ist das Ergebnis eine leere Liste.
			l.verlange(t, lauf1+"/result", http.StatusOK, "[]")
		})
	}
}

// TestErgebnisform hält jedes Feld aus Schema 1.0 (SPEC-003).
func TestErgebnisform(t *testing.T) {
	k := neuerKern()
	l := starteAuftraege(t, k)
	l.beginneLauf(t, 1)

	k.zeige(messung.Stand{Phase: messung.Beendet, Ende: ergebnis.Abgebrochen},
		ergebnis.Datensatz{
			Auftrag: "lauf-1", Modul: "level", Ereignis: "0:1", Art: modul.ArtMessung, Abschnitt: "0", Start: 1024, Ende: 2048,
			Rate: 48_000, Kanal: 1, Ausfuehrung: ergebnis.Ausgefuehrt, Werte: []modul.Messwert{
				modul.Gueltig("rms", "FS", 0), modul.Undefiniert("rms_level", "dBFS", "silence"), modul.Gueltig("n", "", 1e-7),
			},
		},
		ergebnis.Datensatz{
			Auftrag: "lauf-1", Modul: "analysis", Ereignis: "end", Revision: 2, Art: ergebnis.ArtAbschluss, Abschnitt: "0",
			Ende: 2048, Rate: 48_000, Kanal: modul.OhneKanal, Ausfuehrung: ergebnis.TechnischerFehler, Endgueltig: true,
			Abschluss: ergebnis.Abgebrochen,
		},
	)
	l.beendeLauf(t, lauf1)

	l.verlange(t, lauf1+"/result", http.StatusOK,
		`[{"schema_version":"1.0","analysis_id":"lauf-1","module_id":"level","event_id":"0:1","revision":0,`+
			`"kind":"measurement","section_id":"0","channel":1,"start_frame":1024,"end_frame":2048,"rate_hz":48000,`+
			`"execution":"executed","detection":null,"confidence":null,"final":false,"model":null,"values":{`+
			`"n":{"value":1e-7,"unit":null,"status":"valid","reason":null},`+
			`"rms":{"value":0,"unit":"FS","status":"valid","reason":null},`+
			`"rms_level":{"value":null,"unit":"dBFS","status":"undefined","reason":"silence"}},"completion_status":null},`+
			`{"schema_version":"1.0","analysis_id":"lauf-1","module_id":"analysis","event_id":"end","revision":2,`+
			`"kind":"completion","section_id":"0","channel":null,"start_frame":0,"end_frame":2048,"rate_hz":48000,`+
			`"execution":"technical_error","detection":null,"confidence":null,"final":true,"model":null,"values":{},`+
			`"completion_status":"cancelled"}]`)
}

// TestLaufadressen prüft Adressen und Methoden neben den beiden gültigen Abrufen.
func TestLaufadressen(t *testing.T) {
	k := neuerKern()
	l := starteAuftraege(t, k)
	l.beginneLauf(t, 1)

	// Beim Ersetzen fehlt zuerst das Ergebnis des alten Laufs, danach der Lauf selbst.
	stand := messung.Stand{Phase: messung.Analyse}

	for _, teil := range []*kern{{stand: &stand}, {saetze: []ergebnis.Datensatz{{}}}} {
		k.schloss.Lock()
		k.stand, k.saetze = teil.stand, teil.saetze
		k.schloss.Unlock()
		l.verlange(t, lauf1, http.StatusNotFound, unbekannt)
	}

	k.zeige(stand)

	token := []string{"Bearer " + l.token}

	for name, fall := range map[string]struct {
		anfrage
		status int
	}{
		"Status HEAD":         {anfrage{"HEAD", lauf1, "", map[string][]string{"Authorization": token}, ""}, 200},
		"Ergebnis HEAD":       {anfrage{"HEAD", lauf1 + "/result", "", map[string][]string{"Authorization": token}, ""}, 409},
		"Status ohne Token":   {anfrage{"GET", lauf1, "", nil, ""}, 401},
		"Ergebnis ohne Token": {anfrage{"GET", lauf1 + "/result", "", nil, ""}, 401},
		"fremder Origin": {anfrage{"GET", lauf1 + "/result", "",
			map[string][]string{"Authorization": token, "Origin": {"http://example.org"}}, ""}, 403},
		"Status schreiben":   {anfrage{"POST", lauf1, "", map[string][]string{"Authorization": token, "Origin": l.herkunft()}, ""}, 405},
		"Ergebnis schreiben": {anfrage{"DELETE", lauf1 + "/result", "", map[string][]string{"Authorization": token, "Origin": l.herkunft()}, ""}, 405},
		"ohne Kennung":       {anfrage{"GET", "/api/jobs/", "", map[string][]string{"Authorization": token}, ""}, 404},
		"nur Ergebnis":       {anfrage{"GET", "/api/jobs//result", "", map[string][]string{"Authorization": token}, ""}, 404},
		"andere Kennung":     {anfrage{"GET", "/api/jobs/lauf-2", "", map[string][]string{"Authorization": token}, ""}, 404},
		"Schrägstrich":       {anfrage{"GET", lauf1 + "/", "", map[string][]string{"Authorization": token}, ""}, 404},
		"doppeltes Ergebnis": {anfrage{"GET", lauf1 + "/result/result", "", map[string][]string{"Authorization": token}, ""}, 404},
		"Abbruch":            {anfrage{"POST", lauf1 + "/cancel", "", map[string][]string{"Authorization": token, "Origin": l.herkunft()}, ""}, 404},
		"Ereignisse":         {anfrage{"GET", lauf1 + "/events", "", map[string][]string{"Authorization": token}, ""}, 404},
	} {
		t.Run(name, func(t *testing.T) {
			if antwort, text := l.sende(t, fall.anfrage); antwort.StatusCode != fall.status {
				t.Errorf("Soll %d, Ist %d: %s", fall.status, antwort.StatusCode, text)
			}
		})
	}
}

// TestLangsamerAbruf liest ein großes Ergebnis erst, nachdem die Lesefrist des Servers vorbei ist.
func TestLangsamerAbruf(t *testing.T) {
	t.Parallel()

	const anzahl = 60_000

	k := neuerKern()
	l := starteAuftraege(t, k)
	l.beginneLauf(t, 1)

	saetze := make([]ergebnis.Datensatz, anzahl)
	for i := range saetze {
		saetze[i] = ergebnis.Datensatz{Auftrag: "lauf-1", Modul: "level", Start: int64(i), Art: modul.ArtMessung}
	}

	k.zeige(messung.Stand{Phase: messung.Beendet, Ende: ergebnis.Vollstaendig}, saetze...)
	l.beendeLauf(t, lauf1)

	r, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://"+l.host+lauf1+"/result", nil)
	if err != nil {
		t.Fatal(err)
	}

	r.Header.Set("Authorization", "Bearer "+l.token)

	transport := &http.Transport{}
	defer transport.CloseIdleConnections()

	antwort, err := transport.RoundTrip(r)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = antwort.Body.Close() }()

	time.Sleep(6 * time.Second)

	var gelesen []struct {
		Start int `json:"start_frame"`
	}

	text, err := io.ReadAll(antwort.Body)
	if err == nil {
		err = json.Unmarshal(text, &gelesen)
	}

	if err != nil || len(gelesen) != anzahl || gelesen[anzahl-1].Start != anzahl-1 {
		t.Errorf("Ist %d Datensätze in %d Bytes, %v", len(gelesen), len(text), err)
	}
}

// TestStockenderAbruf holt ein großes Ergebnis, ohne es zu lesen. Der Server hält davon nur einen kleinen Teil
// bereit, und der nächste Auftrag beendet den Abruf.
func TestStockenderAbruf(t *testing.T) {
	// Zusammen rund 100 MB. Die Puffer der Verbindung fassen wenige MB.
	const anzahl = 250_000

	k := neuerKern()
	l := starteAuftraege(t, k)
	l.beginneLauf(t, 1)

	var gesendet atomic.Int64

	beendet := make(chan struct{})
	k.folge = func(weiter func(ergebnis.Datensatz) bool) {
		defer close(beendet)

		for gesendet.Load() < anzahl && weiter(ergebnis.Datensatz{Auftrag: "lauf-1", Modul: "level", Art: modul.ArtMessung}) {
			gesendet.Add(1)
		}
	}

	k.zeige(messung.Stand{Phase: messung.Beendet, Ende: ergebnis.Vollstaendig}, ergebnis.Datensatz{})
	l.beendeLauf(t, lauf1)

	v := l.verbinde(t, "GET "+lauf1+"/result HTTP/1.1\r\nHost: "+l.host+"\r\nAuthorization: Bearer "+l.token+"\r\n\r\n")

	// Der Abruf stockt, sobald sich die Zahl nicht mehr ändert.
	for vorher := int64(-1); vorher != gesendet.Load() || vorher == 0; time.Sleep(200 * time.Millisecond) {
		vorher = gesendet.Load()
	}

	if ist := gesendet.Load(); ist > anzahl/2 {
		t.Errorf("Server hat %d von %d Datensätzen übernommen", ist, anzahl)
	}

	l.beginneLauf(t, 2)

	select {
	case <-beendet:
	case <-time.After(5 * time.Second):
		t.Error("Abruf hält das ersetzte Ergebnis")
	}

	if text, _ := io.ReadAll(v); strings.HasSuffix(strings.TrimSpace(string(text)), "]\r\n0") {
		t.Error("abgebrochener Abruf sieht vollständig aus")
	}

	k.fertig <- struct{}{}
}

// haltendesZiel hält jede Meldung an, bis frei geschlossen ist.
type haltendesZiel struct{ betreten, frei chan struct{} }

func (z haltendesZiel) Write(text []byte) (int, error) {
	z.betreten <- struct{}{}
	<-z.frei

	return len(text), nil
}

// TestEndeNachFreigabe hält das Löschen der Datei an. Bis es vorbei ist, gilt der Lauf nicht als beendet.
func TestEndeNachFreigabe(t *testing.T) {
	k := neuerKern()
	ziel := haltendesZiel{make(chan struct{}, 1), make(chan struct{})}
	l := starteZugang(t, web.Zugang{
		Profile: angebot(nil), Lesebetrieb: k, Laufsteuerung: k, Laufbeobachtung: k, Ergebnisabruf: k,
		Ergebnisgrenze: ergebnisgrenze, Dateigrenze: dateigrenze, Meldungen: ziel,
	})
	a := auftragslauf{l, k, l.oeffne(t)}
	a.beginneLauf(t, 1)
	k.zeige(messung.Stand{Phase: messung.Beendet, Ende: ergebnis.Vollstaendig})

	// Ohne Schreibrecht scheitert das Löschen, und die Meldung darüber hält es an.
	ort := a.verzeichnis(t)
	if err := os.Chmod(ort, 0o500); err != nil {
		t.Fatal(err)
	}

	defer func() { _ = os.Chmod(ort, 0o700) }()

	k.fertig <- struct{}{}

	<-ziel.betreten

	if _, text := a.hole(t, lauf1); !strings.Contains(text, `"phase":"completing","completion_status":null`) {
		t.Errorf("vor der Freigabe: Ist %s", text)
	}

	close(ziel.frei)

	for ende := time.Now().Add(5 * time.Second); ; time.Sleep(time.Millisecond) {
		if _, text := a.hole(t, lauf1); strings.Contains(text, `"phase":"finished"`) {
			break
		}

		if time.Now().After(ende) {
			t.Fatal("Lauf endet nicht")
		}
	}
}

// TestVerbindungNachAbruf holt mehrere Antworten über eine Verbindung. Das Ersetzen eines Laufs trifft nur Abrufe,
// die noch senden, keine spätere Antwort.
func TestVerbindungNachAbruf(t *testing.T) {
	k := neuerKern()
	l := starteAuftraege(t, k)
	v := l.verbinde(t, "")
	leser := bufio.NewReader(v)

	hole := func(pfad string, soll int) {
		t.Helper()

		if _, err := io.WriteString(v, "GET "+pfad+" HTTP/1.1\r\nHost: "+l.host+"\r\nAuthorization: Bearer "+l.token+"\r\n\r\n"); err != nil {
			t.Fatal(err)
		}

		antwort, err := http.ReadResponse(leser, nil)
		if err != nil {
			t.Fatalf("%s: %v", pfad, err)
		}

		defer func() { _ = antwort.Body.Close() }()

		if text, err := io.ReadAll(antwort.Body); err != nil || antwort.StatusCode != soll || !json.Valid(text) {
			t.Fatalf("%s: Soll %d, Ist %d: %s, %v", pfad, soll, antwort.StatusCode, text, err)
		}
	}

	l.beginneLauf(t, 1)
	k.zeige(messung.Stand{Phase: messung.Beendet, Ende: ergebnis.Vollstaendig}, ergebnis.Datensatz{})
	l.beendeLauf(t, lauf1)

	// Der Abruf ist vor dem Ersetzen fertig.
	hole(lauf1+"/result", http.StatusOK)
	l.beginneLauf(t, 2)
	hole(lauf1, http.StatusNotFound)
	l.beendeLauf(t, "/api/jobs/lauf-2")

	// Das Ersetzen kommt, bevor das erste Byte hinausgeht. Die kleine Antwort ist danach trotzdem vollständig.
	k.schloss.Lock()
	k.folge = func(weiter func(ergebnis.Datensatz) bool) {
		weiter(ergebnis.Datensatz{})
		l.beginneLauf(t, 3)
	}
	k.schloss.Unlock()

	hole("/api/jobs/lauf-2/result", http.StatusOK)
	hole("/api/jobs/lauf-2", http.StatusNotFound)

	k.fertig <- struct{}{}
}
