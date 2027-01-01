package web_test

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"iter"
	"math"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"testing/iotest"
	"time"

	"github.com/open-audio-lab/dsp-analyser/src/adapters/driving/web"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	messung "github.com/open-audio-lab/dsp-analyser/src/hexagon/model/lauf"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
)

const (
	dateigrenze    = 100_000
	ergebnisgrenze = 5_000_000
	leeresProfil   = `{"config":{"modules":[]},"resource_ids":[],"raw_format":null}`
)

// start ist ein Aufruf von StarteQuelle. Die Datei ist zu diesem Zeitpunkt gelesen.
type start struct {
	datei  string
	inhalt string
	wunsch auftrag.Auftrag
}

// kern führt Läufe ohne Messung. Ein Lauf endet durch Abbruch oder einen Wert in fertig.
type kern struct {
	fehler error
	// betreten und freigabe halten StarteQuelle an, wenn sie gesetzt sind.
	betreten, freigabe chan struct{}
	fertig, abbruch    chan struct{}
	einmal             sync.Once
	// nachlauf ist die Zeit vom Abbruch bis zum Ende des Laufs.
	nachlauf time.Duration

	schloss  sync.Mutex
	starts   []start
	beendet  int
	verstoss error
	// plan gilt für jeden Start. Ohne stand ist jeder Lauf unbekannt, ohne saetze fehlt sein Ergebnis.
	plan   auftrag.Plan
	stand  *messung.Stand
	saetze []ergebnis.Datensatz
	// folge ersetzt beim Lesen die Folge aus saetze.
	folge iter.Seq[ergebnis.Datensatz]
}

func neuerKern() *kern {
	return &kern{fertig: make(chan struct{}, 1), abbruch: make(chan struct{})}
}

func (k *kern) StarteQuelle(verweis string, wunsch auftrag.Auftrag) (string, auftrag.Plan, error) {
	if k.betreten != nil {
		close(k.betreten)
		<-k.freigabe
	}

	inhalt, err := os.ReadFile(verweis)
	if err != nil {
		return "", auftrag.Plan{}, err
	}

	k.schloss.Lock()
	defer k.schloss.Unlock()

	k.starts = append(k.starts, start{verweis, string(inhalt), wunsch})

	return "lauf-" + strconv.Itoa(len(k.starts)), k.plan, k.fehler
}

// zeige setzt, was Beobachte und Ergebnis ab jetzt liefern.
func (k *kern) zeige(stand messung.Stand, saetze ...ergebnis.Datensatz) {
	k.schloss.Lock()
	defer k.schloss.Unlock()

	k.stand, k.saetze = &stand, append([]ergebnis.Datensatz{}, saetze...)
}

func (k *kern) Beobachte(string) (messung.Stand, bool) {
	k.schloss.Lock()
	defer k.schloss.Unlock()

	if k.stand == nil {
		return messung.Stand{}, false
	}

	return *k.stand, true
}

func (k *kern) Ergebnis(string) (ergebnis.Stand, bool) {
	k.schloss.Lock()
	defer k.schloss.Unlock()

	folge := k.folge
	if folge == nil {
		folge = slices.Values(k.saetze)
	}

	return ergebnis.Stand{Anzahl: len(k.saetze), Datensaetze: folge}, k.saetze != nil
}

// Lies hält fest, wenn die Datei vor dem Ende des Laufs fehlt.
func (k *kern) Lies(string) (messung.Stand, error) {
	select {
	case <-k.fertig:
	case <-k.abbruch:
		time.Sleep(k.nachlauf)
	}

	k.schloss.Lock()
	defer k.schloss.Unlock()

	k.beendet++

	if _, err := os.Stat(k.starts[len(k.starts)-1].datei); err != nil {
		k.verstoss = err
	}

	return messung.Stand{Phase: messung.Beendet}, nil
}

// BrichAb beendet auch jeden späteren Lauf.
func (k *kern) BrichAb(string) (messung.Stand, error) {
	k.einmal.Do(func() { close(k.abbruch) })

	return messung.Stand{}, nil
}

func (k *kern) Starte(auftrag.Plan, audio.Ort) (string, error) {
	return "", errors.New("Start ohne Quelle")
}

func (k *kern) Schliesse(string) (messung.Stand, error) {
	return messung.Stand{}, errors.New("Ende ohne Quelle")
}

func (k *kern) gestartet() []start {
	k.schloss.Lock()
	defer k.schloss.Unlock()

	return append([]start(nil), k.starts...)
}

// auftragslauf ist ein Zugang mit offener Sitzung und einem Kern ohne Messung.
type auftragslauf struct {
	lauf

	kern  *kern
	token string
}

func starteAuftraege(t *testing.T, k *kern) auftragslauf {
	t.Helper()

	// Läuft nach dem Ende des Zugangs.
	t.Cleanup(func() {
		k.schloss.Lock()
		defer k.schloss.Unlock()

		if k.verstoss != nil {
			t.Errorf("Datei vor dem Ende des Laufs: %v", k.verstoss)
		}
	})

	l := starteZugang(t, web.Zugang{
		Profile: angebot(nil), Lesebetrieb: k, Laufsteuerung: k, Laufbeobachtung: k, Ergebnisabruf: k,
		Programmversion: "v1.2.3", Ergebnisgrenze: ergebnisgrenze, Dateigrenze: dateigrenze,
	})

	return auftragslauf{l, k, l.oeffne(t)}
}

type teil struct{ name, inhalt string }

// formular verpackt die Teile in dieser Reihenfolge. Die Mediendatei hat einen Dateinamen.
func formular(t *testing.T, teile ...teil) (art, inhalt string) {
	t.Helper()

	var puffer bytes.Buffer

	schreiber := multipart.NewWriter(&puffer)

	for _, angabe := range teile {
		lege := schreiber.CreateFormField
		if angabe.name == "file" {
			lege = func(name string) (io.Writer, error) { return schreiber.CreateFormFile(name, "../../geheim.wav") }
		}

		ziel, err := lege(angabe.name)
		if err != nil {
			t.Fatal(err)
		}

		if _, err := io.WriteString(ziel, angabe.inhalt); err != nil {
			t.Fatal(err)
		}
	}

	if err := schreiber.Close(); err != nil {
		t.Fatal(err)
	}

	return schreiber.FormDataContentType(), puffer.String()
}

func (l auftragslauf) kopf(art string, nummern ...string) map[string][]string {
	return map[string][]string{
		"Authorization": {"Bearer " + l.token}, "Origin": l.herkunft(), "Content-Type": {art}, "Idempotency-Key": nummern,
	}
}

// reicheEin sendet ein Formular mit dieser Startnummer.
func (l auftragslauf) reicheEin(t *testing.T, nummer int, teile ...teil) (int, string) {
	t.Helper()

	art, inhalt := formular(t, teile...)
	antwort, text := l.sende(t, anfrage{"POST", "/api/jobs", "", l.kopf(art, strconv.Itoa(nummer)), inhalt})

	if ist := antwort.Header.Get("Content-Type"); ist != "application/json" {
		t.Errorf("Content-Type: Ist %q", ist)
	}

	if ist := antwort.ContentLength; ist != int64(len(text)) {
		t.Errorf("Content-Length: Soll %d, Ist %d", len(text), ist)
	}

	return antwort.StatusCode, text
}

func (l auftragslauf) stand(t *testing.T) string {
	t.Helper()

	_, text := l.sende(t, anfrage{"GET", "/api/jobs", "", map[string][]string{"Authorization": {"Bearer " + l.token}}, ""})

	return strings.TrimSpace(text)
}

func (l auftragslauf) verlangeStand(t *testing.T, soll string) {
	t.Helper()

	for ende := time.Now().Add(5 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		ist := l.stand(t)
		if ist == soll {
			return
		}

		if time.Now().After(ende) {
			t.Fatalf("Stand: Soll %s, Ist %s", soll, ist)
		}
	}
}

// verzeichnis ist das Verzeichnis dieses Serverlaufs.
func (l auftragslauf) verzeichnis(t *testing.T) string {
	t.Helper()

	pfade, err := filepath.Glob(filepath.Join(l.ort, "*"))
	if err != nil || len(pfade) != 1 {
		t.Fatalf("Serverläufe: Ist %v, %v", pfade, err)
	}

	return pfade[0]
}

func standtext(reserviert, letzter string, naechste int) string {
	return fmt.Sprintf(`{"reserved_start":%s,"last_job":%s,"next_start":%d}`, reserviert, letzter, naechste)
}

func lauftext(nummer, start int) string {
	return fmt.Sprintf(`{"id":"lauf-%d","start":%d,"status_url":"/api/jobs/lauf-%d"}`, nummer, start, nummer)
}

// fehlertext ist eine Ablehnung ohne Code, Modul und Angabe.
func fehlertext(teil, grund string) string {
	if teil != "" {
		teil = `"` + teil + `"`
	} else {
		teil = "null"
	}

	return `{"code":null,"part":` + teil + `,"module":null,"field":null,"message":"` + grund + `"}`
}

// TestAuftrag folgt zwei Aufträgen vom Formular bis zum freien Platz (LH-FA-156, SPEC-067).
func TestAuftrag(t *testing.T) {
	k := neuerKern()
	l := starteAuftraege(t, k)
	datei := teil{"file", strings.Repeat("RIFF", 20_000)}
	profil := teil{"profile", `{"raw_format":null,"resource_ids":[],"config":{"modules":[` +
		`{"id":"level","parameters":{"window_frames":2048,"hop_frames":0.5}},{"id":"b","parameters":{}}]}}`}

	soll := standtext("null", lauftext(1, 1), 2)

	if status, text := l.reicheEin(t, 1, datei, profil); status != http.StatusAccepted || text != soll {
		t.Fatalf("Soll 202 mit %s, Ist %d: %s", soll, status, text)
	}

	wunsch := auftrag.Auftrag{Ergebnisplatz: ergebnisgrenze, Module: []auftrag.Modulwahl{
		{Kennung: "level", Werte: map[string]float64{"window_frames": 2048, "hop_frames": 0.5}},
		{Kennung: "b", Werte: map[string]float64{}},
	}}

	starts := k.gestartet()
	if len(starts) != 1 || starts[0].inhalt != datei.inhalt || !reflect.DeepEqual(starts[0].wunsch, wunsch) {
		t.Fatalf("Starts: Ist %d mit %+v", len(starts), starts[0].wunsch)
	}

	// Während der Messung liegt die Datei im Bereich, und der Platz ist belegt.
	pruefeVerzeichnis(t, l.verzeichnis(t), "besitzmarke", filepath.Base(starts[0].datei))

	if status, text := l.reicheEin(t, 1, datei, profil); status != http.StatusOK || text != soll {
		t.Errorf("Wiederholung: Soll 200 mit %s, Ist %d: %s", soll, status, text)
	}

	if status, text := l.reicheEin(t, 2, datei, profil); status != http.StatusConflict ||
		text != fehlertext("", "Ausführungsplatz ist belegt") {
		t.Errorf("zweiter Start: Soll 409, Ist %d: %s", status, text)
	}

	l.verlangeStand(t, soll)
	k.fertig <- struct{}{}

	warteAufDateien(t, l.verzeichnis(t), 0)

	// Der Platz wird kurz nach dem Entfernen frei. Die abgelehnte Nummer ist nicht verbraucht.
	status, text := http.StatusConflict, ""
	for ende := time.Now().Add(5 * time.Second); status == http.StatusConflict && time.Now().Before(ende); {
		status, text = l.reicheEin(t, 2, profil, datei)
	}

	if soll := standtext("null", lauftext(2, 2), 3); status != http.StatusAccepted || text != soll {
		t.Fatalf("zweiter Auftrag: Soll 202 mit %s, Ist %d: %s", soll, status, text)
	}

	if starts := k.gestartet(); len(starts) != 2 || starts[1].wunsch.Ersetzt != "lauf-1" {
		t.Errorf("zweiter Start: Ist %+v", starts[1].wunsch)
	}

	if status, _ := l.reicheEin(t, 1, datei, profil); status != http.StatusConflict {
		t.Errorf("Nummer vor der letzten: Soll 409, Ist %d", status)
	}

	k.fertig <- struct{}{}

	warteAufDateien(t, l.verzeichnis(t), 0)
}

// TestGleicheStartnummer sendet dieselbe Startnummer mehrfach zugleich.
func TestGleicheStartnummer(t *testing.T) {
	k := neuerKern()
	l := starteAuftraege(t, k)

	var (
		gruppe  sync.WaitGroup
		schloss sync.Mutex
		anzahl  = map[int]int{}
	)

	for range 16 {
		gruppe.Go(func() {
			status, _ := l.reicheEin(t, 1, teil{"file", "abc"}, teil{"profile", leeresProfil})

			schloss.Lock()
			defer schloss.Unlock()

			anzahl[status]++
		})
	}

	gruppe.Wait()

	if soll := map[int]int{http.StatusAccepted: 1, http.StatusOK: 15}; !reflect.DeepEqual(anzahl, soll) {
		t.Errorf("Soll %v, Ist %v", soll, anzahl)
	}

	if ist := len(k.gestartet()); ist != 1 {
		t.Errorf("Starts: Soll 1, Ist %d", ist)
	}
}

// beginne sendet den Kopf eines Starts und den Anfang seines Formulars.
func (l auftragslauf) beginne(t *testing.T, nummer, laenge int, art, anfang string) net.Conn {
	t.Helper()

	return l.verbinde(t, fmt.Sprintf("POST /api/jobs HTTP/1.1\r\nHost: %s\r\nOrigin: http://%s\r\nAuthorization: Bearer %s\r\n"+
		"Idempotency-Key: %d\r\nContent-Type: %s\r\nContent-Length: %d\r\n\r\n%s",
		l.host, l.host, l.token, nummer, art, laenge, anfang))
}

// TestReservierung trennt die Verbindung während der Übertragung. Die Nummer ist verbraucht, der Platz frei.
func TestReservierung(t *testing.T) {
	k := neuerKern()
	l := starteAuftraege(t, k)
	art, inhalt := formular(t, teil{"file", strings.Repeat("x", 50_000)}, teil{"profile", leeresProfil})
	v := l.beginne(t, 1, len(inhalt), art, inhalt[:20_000])

	warteAufDateien(t, l.verzeichnis(t), 1)
	l.verlangeStand(t, standtext("1", "null", 2))

	if status, text := l.reicheEin(t, 1); status != http.StatusOK || text != standtext("1", "null", 2) {
		t.Errorf("Wiederholung: Soll 200 mit Reservierung, Ist %d: %s", status, text)
	}

	if status, _ := l.reicheEin(t, 2); status != http.StatusConflict {
		t.Errorf("zweiter Start: Soll 409, Ist %d", status)
	}

	if err := v.Close(); err != nil {
		t.Fatal(err)
	}

	l.verlangeStand(t, standtext("null", "null", 2))
	warteAufDateien(t, l.verzeichnis(t), 0)

	if status, _ := l.reicheEin(t, 1); status != http.StatusConflict {
		t.Errorf("verbrauchte Nummer: Soll 409, Ist %d", status)
	}

	if ist := k.gestartet(); len(ist) != 0 {
		t.Errorf("Starts: Ist %+v", ist)
	}
}

func profilfehler(feld, grund string) string {
	return `{"code":"SPEC-011 INVALID_CONFIG","part":"profile","module":null,"field":"` + feld + `","message":"` + grund + `"}`
}

// TestFormularfehler hält Status und Felddiagnose je Ablehnung. Der Kern startet dabei nicht.
func TestFormularfehler(t *testing.T) {
	const (
		module = `{"config":{"modules":[%s]},"resource_ids":[],"raw_format":null}`
		form   = "Wert hat nicht die vereinbarte Form"
		fehlt  = "Angabe fehlt"
	)

	datei, profil := teil{"file", "abc"}, teil{"profile", leeresProfil}
	mit := func(text string) []teil { return []teil{datei, {"profile", text}} }

	k := neuerKern()
	l := starteAuftraege(t, k)
	nummer := 0

	for name, fall := range map[string]struct {
		teile  []teil
		status int
		soll   string
	}{
		"ohne Datei":     {[]teil{profil}, 400, fehlertext("file", "Formularteil fehlt")},
		"ohne Profil":    {[]teil{datei}, 400, fehlertext("profile", "Formularteil fehlt")},
		"ohne Teile":     {nil, 400, fehlertext("file", "Formularteil fehlt")},
		"Datei doppelt":  {[]teil{datei, profil, datei}, 400, fehlertext("file", "Formularteil kommt mehrfach vor")},
		"Profil doppelt": {[]teil{profil, profil, datei}, 400, fehlertext("profile", "Formularteil kommt mehrfach vor")},
		"Teil ohne Name": {[]teil{datei, {"", "x"}, profil}, 400, fehlertext("", "Formularteil ohne Namen")},
		"Ressource": {[]teil{datei, {"resource.a", "x"}, profil}, 422, `{"code":"SPEC-011 INVALID_CONFIG",` +
			`"part":"resource.a","module":null,"field":null,"message":"Formularteil ist unbekannt, Ressourcen werden nicht unterstützt"}`},
		"Datei zu groß": {[]teil{{"file", strings.Repeat("x", dateigrenze+1)}, profil}, 413, fehlertext("file", "Datei ist zu groß")},

		"kein JSON": {mit("x"), 422,
			`{"code":"SPEC-011 INVALID_CONFIG","part":"profile","module":null,"field":null,"message":"Auftragsprofil ist kein gültiges JSON"}`},
		"leer": {mit(""), 422,
			`{"code":"SPEC-011 INVALID_CONFIG","part":"profile","module":null,"field":null,"message":"Auftragsprofil ist kein gültiges JSON"}`},
		"abgeschnitten":          {mit(`{"config":{"modules":[`), 422, profilfehler("/config/modules", "Auftragsprofil ist kein gültiges JSON")},
		"null":                   {mit("null"), 422, profilfehler("/config", fehlt)},
		"ohne config":            {mit(`{"resource_ids":[],"raw_format":null}`), 422, profilfehler("/config", fehlt)},
		"config null":            {mit(`{"config":null,"resource_ids":[],"raw_format":null}`), 422, profilfehler("/config", fehlt)},
		"ohne modules":           {mit(`{"config":{},"resource_ids":[],"raw_format":null}`), 422, profilfehler("/config/modules", fehlt)},
		"ohne resource_ids":      {mit(`{"config":{"modules":[]},"raw_format":null}`), 422, profilfehler("/resource_ids", fehlt)},
		"ohne raw_format":        {mit(`{"config":{"modules":[]},"resource_ids":[]}`), 422, profilfehler("/raw_format", fehlt)},
		"Ressource verlangt":     {mit(`{"config":{"modules":[]},"resource_ids":["a"],"raw_format":null}`), 422, profilfehler("/resource_ids", "Ressourcen werden nicht unterstützt")},
		"RAW":                    {mit(`{"config":{"modules":[]},"resource_ids":[],"raw_format":{}}`), 422, profilfehler("/raw_format", "PCM RAW wird nicht unterstützt")},
		"unbekannt":              {mit(`{"extra":1}`), 422, profilfehler("/extra", "Angabe ist unbekannt")},
		"andere Schreibweise":    {mit(`{"Config":{"modules":[]}}`), 422, profilfehler("/Config", "Angabe ist unbekannt")},
		"Angabe doppelt":         {mit(`{"raw_format":null,"raw_format":null}`), 422, profilfehler("/raw_format", "Angabe kommt mehrfach vor")},
		"falscher Typ":           {mit(`{"config":[]}`), 422, profilfehler("/config", form)},
		"ohne id":                {mit(fmt.Sprintf(module, `{"parameters":{}}`)), 422, profilfehler("/config/modules/0/id", fehlt)},
		"ohne parameters":        {mit(fmt.Sprintf(module, `{"id":"a","parameters":{}},{"id":"b"}`)), 422, profilfehler("/config/modules/1/parameters", fehlt)},
		"Parameter null":         {mit(fmt.Sprintf(module, `{"id":"a","parameters":{"x/y":null}}`)), 422, profilfehler("/config/modules/0/parameters/x~1y", fehlt)},
		"Parameter als Text":     {mit(fmt.Sprintf(module, `{"id":"a","parameters":{"x":"1"}}`)), 422, profilfehler("/config/modules/0/parameters/x", form)},
		"Parameter doppelt":      {mit(fmt.Sprintf(module, `{"id":"a","parameters":{"x":1,"x":2}}`)), 422, profilfehler("/config/modules/0/parameters/x", "Angabe kommt mehrfach vor")},
		"Parameter nicht finit":  {mit(fmt.Sprintf(module, `{"id":"a","parameters":{"x":1e999}}`)), 422, profilfehler("/config/modules/0/parameters/x", form)},
		"Modulangabe unbekannt":  {mit(fmt.Sprintf(module, `{"id":"a","parameters":{},"version":"1"}`)), 422, profilfehler("/config/modules/0/version", "Angabe ist unbekannt")},
		"zweites JSON dahinter":  {mit(leeresProfil + "{}"), 422, `{"code":"SPEC-011 INVALID_CONFIG","part":"profile","module":null,"field":null,"message":"Auftragsprofil ist kein gültiges JSON"}`},
		"Profil vor der Datei":   {[]teil{{"profile", "{}"}, datei}, 422, profilfehler("/config", fehlt)},
		"Fehler nach der Datei":  {[]teil{datei, {"profile", "{}"}}, 422, profilfehler("/config", fehlt)},
		"Formular zu groß":       {mit(strings.Repeat(" ", 70_000) + leeresProfil), 413, fehlertext("", "Formular ist zu groß")},
		"Formular groß im Namen": {[]teil{datei, {strings.Repeat("n", 70_000), "x"}, profil}, 413, fehlertext("", "Formular ist zu groß")},
	} {
		nummer++

		t.Run(name, func(t *testing.T) {
			if status, text := l.reicheEin(t, nummer, fall.teile...); status != fall.status || text != fall.soll {
				t.Errorf("Soll %d mit %s,\nIst %d: %s", fall.status, fall.soll, status, text)
			}

			// Ein gestarteter Lauf belegt den Platz für alle weiteren Fälle.
			if len(k.gestartet()) > 0 {
				return
			}

			l.verlangeStand(t, standtext("null", "null", nummer+1))
			pruefeVerzeichnis(t, l.verzeichnis(t), "besitzmarke")
		})

		if len(k.gestartet()) > 0 {
			t.Fatalf("%s: Kern gestartet", name)
		}
	}
}

// TestStartnummer hält den Kopf Idempotency-Key. Eine Ablehnung verbraucht keine Nummer.
func TestStartnummer(t *testing.T) {
	k := neuerKern()
	l := starteAuftraege(t, k)
	art, inhalt := formular(t, teil{"file", "abc"}, teil{"profile", leeresProfil})

	const keineZahl = "Idempotency-Key ist keine ganze Zahl ab eins"

	for name, fall := range map[string]struct {
		nummern []string
		status  int
		grund   string
	}{
		"fehlt":    {nil, 400, "Idempotency-Key muss genau einmal vorkommen"},
		"mehrfach": {[]string{"1", "1"}, 400, "Idempotency-Key muss genau einmal vorkommen"},
		"null":     {[]string{"0"}, 400, keineZahl},
		"negativ":  {[]string{"-1"}, 400, keineZahl},
		"Text":     {[]string{"eins"}, 400, keineZahl},
		"Bruch":    {[]string{"1.0"}, 400, keineZahl},
		"zu groß":  {[]string{"9223372036854775808"}, 400, keineZahl},
		"voraus":   {[]string{"2"}, 409, "Startnummer ist nicht die nächste freie"},
		"größte":   {[]string{strconv.Itoa(math.MaxInt64)}, 409, "Startnummer ist nicht die nächste freie"},
	} {
		antwort, text := l.sende(t, anfrage{"POST", "/api/jobs", "", l.kopf(art, fall.nummern...), inhalt})
		if soll := fehlertext("", fall.grund); antwort.StatusCode != fall.status || text != soll {
			t.Errorf("%s: Soll %d mit %s, Ist %d: %s", name, fall.status, soll, antwort.StatusCode, text)
		}
	}

	antwort, text := l.sende(t, anfrage{"POST", "/api/jobs", "", l.kopf("text/plain", "1"), inhalt})
	if soll := fehlertext("", "Anfrage ist kein Formular mit Teilen"); antwort.StatusCode != 400 || text != soll {
		t.Errorf("kein Formular: Soll 400 mit %s, Ist %d: %s", soll, antwort.StatusCode, text)
	}

	l.verlangeStand(t, standtext("null", "null", 2))

	if ist := k.gestartet(); len(ist) != 0 {
		t.Errorf("Starts: Ist %+v", ist)
	}
}

// TestKernfehler hält die Zuordnung der Fehler aus dem Start. Der letzte Stand bleibt jeweils der vorige.
func TestKernfehler(t *testing.T) {
	const ohneFeld = `{"code":%s,"part":%s,"module":null,"field":null,"message":"%s"}`

	for name, fall := range map[string]struct {
		fehler error
		status int
		soll   string
	}{
		"Parameter": {modul.Konfigurationsfehler{Modul: "level", Schluessel: "hop_frames", Grund: "zu groß"}, 422,
			`{"code":"SPEC-011 INVALID_CONFIG","part":"profile","module":"level","field":"hop_frames","message":"zu groß"}`},
		"Rate der Datei": {modul.Konfigurationsfehler{Modul: "level", Schluessel: "rate_hz", Grund: "zu klein"}, 422,
			`{"code":"SPEC-011 INVALID_CONFIG","part":"file","module":"level","field":"rate_hz","message":"zu klein"}`},
		"Kanäle der Datei": {modul.Konfigurationsfehler{Schluessel: "channels", Grund: "zu viele"}, 422,
			`{"code":"SPEC-011 INVALID_CONFIG","part":"file","module":null,"field":"channels","message":"zu viele"}`},
		"Größe der Datei": {modul.Konfigurationsfehler{Schluessel: "bytes", Grund: "zu groß"}, 422,
			`{"code":"SPEC-011 INVALID_CONFIG","part":"file","module":null,"field":"bytes","message":"zu groß"}`},
		"Datei": {errors.Join(audio.Eingabefehler{Kanal: audio.OhneKanal, Grund: "kein WAV"}), 422,
			fmt.Sprintf(ohneFeld, `"SPEC-012 INVALID_INPUT"`, `"file"`, "kein WAV")},
		"Modul": {messung.Modulfehler{Modul: "level", Ursache: modul.Konfigurationsfehler{Grund: "x"}}, 500,
			fmt.Sprintf(ohneFeld, `"SPEC-011 INVALID_CONFIG"`, "null",
				messung.Modulfehler{Modul: "level", Ursache: modul.Konfigurationsfehler{Grund: "x"}}.Error())},
		"Ablage": {ergebnis.Grenzfehler{Bedarf: 3, Frei: 2, Grenze: 9}, 500,
			fmt.Sprintf(ohneFeld, `"SPEC-014 LIMIT_REACHED"`, "null", ergebnis.Grenzfehler{Bedarf: 3, Frei: 2, Grenze: 9}.Error())},
		"ohne Code": {errors.New("Störung"), 500, fmt.Sprintf(ohneFeld, "null", "null", "Störung")},
	} {
		t.Run(name, func(t *testing.T) {
			k := neuerKern()
			k.fehler = fall.fehler
			l := starteAuftraege(t, k)

			status, text := l.reicheEin(t, 1, teil{"file", "abc"}, teil{"profile", leeresProfil})
			if status != fall.status || text != fall.soll {
				t.Errorf("Soll %d mit %s,\nIst %d: %s", fall.status, fall.soll, status, text)
			}

			l.verlangeStand(t, standtext("null", "null", 2))
			pruefeVerzeichnis(t, l.verzeichnis(t), "besitzmarke")
		})
	}
}

// TestFormulargrenze füllt das Profil mit Leerraum bis genau an die Grenze aus SPEC-125 und ein Byte darüber.
// Die Mediendatei zählt nicht mit, auch wenn sie größer ist als die Grenze.
func TestFormulargrenze(t *testing.T) {
	const grenze = 64 << 10

	k := neuerKern()
	l := starteAuftraege(t, k)
	nummer := 0

	for _, datei := range []string{"", "abc", strings.Repeat("x", 5000), strings.Repeat("x", dateigrenze)} {
		for _, dateiZuerst := range []bool{true, false} {
			for _, zusatz := range []int{0, 1} {
				teile := func(fuellung int) []teil {
					t := []teil{{"file", datei}, {"profile", leeresProfil + strings.Repeat(" ", fuellung)}}
					if !dateiZuerst {
						t[0], t[1] = t[1], t[0]
					}

					return t
				}

				_, leer := formular(t, teile(0)...)
				fuellung := grenze - (len(leer) - len(datei)) + zusatz
				nummer++

				soll := http.StatusAccepted
				if zusatz > 0 {
					soll = http.StatusRequestEntityTooLarge
				}

				// Der Platz wird kurz nach dem Ende des vorigen Laufs frei.
				status, text := http.StatusConflict, ""
				for ende := time.Now().Add(5 * time.Second); status == http.StatusConflict && time.Now().Before(ende); {
					status, text = l.reicheEin(t, nummer, teile(fuellung)...)
				}

				if status != soll {
					t.Errorf("Datei %d Bytes, zuerst %v, %d über der Grenze: Soll %d, Ist %d: %s",
						len(datei), dateiZuerst, zusatz, soll, status, text)
				}

				if status == http.StatusAccepted {
					k.fertig <- struct{}{}
				}
			}
		}
	}
}

// TestAbbruchAnJederStelle lässt das Lesen nach jeder möglichen Zahl von Bytes scheitern. Ohne den Zeilenwechsel
// nach der Schlussgrenze ist das Formular vollständig.
func TestAbbruchAnJederStelle(t *testing.T) {
	ort := neuerOrt(t)
	b := oeffneBereich(t, ort)
	art, inhalt := formular(t, teil{"file", "abc\r\n--"}, teil{"profile", leeresProfil})

	for name, fall := range map[string]struct {
		fehler error
		status int
	}{
		"Stillstand":    {os.ErrDeadlineExceeded, http.StatusRequestTimeout},
		"Trennung":      {io.ErrUnexpectedEOF, http.StatusBadRequest},
		"abgeschnitten": {io.EOF, http.StatusBadRequest},
	} {
		for stelle := range len(inhalt) - 2 {
			r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/",
				io.MultiReader(strings.NewReader(inhalt[:stelle]), iotest.ErrReader(fall.fehler)))
			r.Header.Set("Content-Type", art)

			if ist := b.Formularstatus(r, dateigrenze); ist != fall.status {
				t.Errorf("%s nach %d Bytes: Soll %d, Ist %d", name, stelle, fall.status, ist)
			}
		}
	}

	pruefeVerzeichnis(t, filepath.Join(ort, b.Name()), "besitzmarke")

	// Genau an der Grenze endet das Formular ohne Zeilenwechsel.
	_, leer := formular(t, teil{"file", "abc"}, teil{"profile", leeresProfil})
	art, inhalt = formular(t, teil{"file", "abc"}, teil{"profile", leeresProfil + strings.Repeat(" ", 64<<10-len(leer)+3+2)})
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/", strings.NewReader(strings.TrimSuffix(inhalt, "\r\n")))
	r.Header.Set("Content-Type", art)

	if ist := b.Formularstatus(r, dateigrenze); ist != http.StatusAccepted {
		t.Errorf("an der Grenze ohne Zeilenwechsel: Soll 202, Ist %d", ist)
	}

	if err := b.Schliesse(); err != nil {
		t.Error(err)
	}
}

// TestStillstandImFormular lässt die Übertragung im Kopf eines Teils und im Profil stocken.
func TestStillstandImFormular(t *testing.T) {
	art, inhalt := formular(t, teil{"file", "abc"}, teil{"profile", leeresProfil})

	for name, ende := range map[string]int{
		"Kopf der Datei":    20,
		"Kopf des Profils":  strings.Index(inhalt, `name="profile"`),
		"im Profil":         strings.Index(inhalt, `"resource_ids"`),
		"vor Schlussgrenze": len(inhalt) - 5,
	} {
		t.Run(name, func(t *testing.T) {
			ort := neuerOrt(t)
			b := oeffneBereich(t, ort)
			server := httptest.NewServer(b.Formular(dateigrenze, 200*time.Millisecond))

			t.Cleanup(func() {
				server.Close()

				if err := b.Schliesse(); err != nil {
					t.Error(err)
				}
			})

			v := verbindeMit(t, server.URL, fmt.Sprintf(
				"POST / HTTP/1.1\r\nHost: x\r\nConnection: close\r\nContent-Type: %s\r\nContent-Length: %d\r\n\r\n%s",
				art, len(inhalt), inhalt[:ende]))

			if ist := liesStatus(t, v); ist != http.StatusRequestTimeout {
				t.Errorf("Soll 408, Ist %d", ist)
			}

			pruefeVerzeichnis(t, filepath.Join(ort, b.Name()), "besitzmarke")
		})
	}
}

// TestLangsamerAuftrag überträgt länger als die Lesefrist des Servers von fünf Sekunden.
func TestLangsamerAuftrag(t *testing.T) {
	t.Parallel()

	k := neuerKern()
	l := starteAuftraege(t, k)
	art, inhalt := formular(t, teil{"file", strings.Repeat("x", 4000)}, teil{"profile", leeresProfil})
	v := l.beginne(t, 1, len(inhalt), art, "")

	const stuecke = 12

	for i := range stuecke {
		time.Sleep(500 * time.Millisecond)

		if _, err := io.WriteString(v, inhalt[i*len(inhalt)/stuecke:(i+1)*len(inhalt)/stuecke]); err != nil {
			t.Fatal(err)
		}
	}

	if ist := liesStatus(t, v); ist != http.StatusAccepted {
		t.Errorf("Soll 202, Ist %d", ist)
	}
}

// TestAblehnungWaehrendUebertragung sendet wie ein Browser erst den ganzen Inhalt und liest danach die Antwort.
func TestAblehnungWaehrendUebertragung(t *testing.T) {
	zugang := web.Zugang{Profile: angebot(nil), Ergebnisgrenze: ergebnisgrenze, Dateigrenze: 32 << 20}
	l := starteZugang(t, zugang)
	a := auftragslauf{l, nil, l.oeffne(t)}
	art, inhalt := formular(t, teil{"profile", "{}"}, teil{"file", strings.Repeat("x", 16<<20)})

	// Ein Programm, das während des Sendens liest, hat die Antwort sofort.
	beginn := time.Now()
	if ist := liesStatus(t, a.beginne(t, 7, len(inhalt), art, inhalt[:1000])); ist != http.StatusConflict {
		t.Errorf("halbe Übertragung: Soll 409, Ist %d", ist)
	}

	if dauer := time.Since(beginn); dauer > 2*time.Second {
		t.Errorf("halbe Übertragung: Antwort nach %v", dauer)
	}

	for nummer, soll := range map[int]int{7: http.StatusConflict, 1: http.StatusUnprocessableEntity} {
		v := a.beginne(t, nummer, len(inhalt), art, inhalt)

		antwort, err := http.ReadResponse(bufio.NewReader(v), nil)
		if err != nil {
			t.Fatalf("Startnummer %d: %v", nummer, err)
		}

		text, err := io.ReadAll(antwort.Body)
		_ = antwort.Body.Close()

		if err != nil || antwort.StatusCode != soll || !strings.HasPrefix(string(text), `{"code":`) {
			t.Errorf("Startnummer %d: Soll %d, Ist %d: %s, %v", nummer, soll, antwort.StatusCode, text, err)
		}
	}
}

// TestRestBegrenzt sendet nach einer Ablehnung weit mehr als die Dateigrenze. Der Server trennt vorher.
func TestRestBegrenzt(t *testing.T) {
	const angebot = 64 << 20

	l := starteAuftraege(t, neuerKern())
	v := l.beginne(t, 7, angebot, "multipart/form-data; boundary=x", "")

	if n, err := io.Copy(v, io.LimitReader(strings.NewReader(strings.Repeat("x", angebot)), angebot)); err == nil {
		t.Errorf("Server liest %d Bytes", n)
	} else if errors.Is(err, os.ErrDeadlineExceeded) {
		t.Errorf("Server trennt nicht: %v", err)
	}
}

// TestLoeschfehler nimmt dem Verzeichnis das Schreibrecht, damit das Löschen scheitert. Die Meldung nennt weder
// Dateinamen noch Ort.
func TestLoeschfehler(t *testing.T) {
	art, inhalt := formular(t, teil{"file", strings.Repeat("x", 50_000)}, teil{"profile", leeresProfil})

	for name, ende := range map[string]func(*testing.T, *kern, net.Conn){
		"nach dem Lauf": func(t *testing.T, k *kern, v net.Conn) {
			if _, err := io.WriteString(v, inhalt[20_000:]); err != nil {
				t.Fatal(err)
			}

			k.fertig <- struct{}{}
		},
		"nach Abbruch": func(t *testing.T, _ *kern, v net.Conn) {
			if err := v.Close(); err != nil {
				t.Fatal(err)
			}
		},
		"nach Ablehnung": func(t *testing.T, k *kern, v net.Conn) {
			if _, err := io.WriteString(v, strings.Replace(inhalt[20_000:], "config", "konfig", 1)); err != nil {
				t.Fatal(err)
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			k, meldungen := neuerKern(), make(melder, 1)
			l := starteZugang(t, web.Zugang{
				Profile: angebot(nil), Lesebetrieb: k, Laufsteuerung: k, Ergebnisgrenze: ergebnisgrenze,
				Dateigrenze: dateigrenze, Meldungen: meldungen,
			})
			a := auftragslauf{l, k, l.oeffne(t)}
			ort := a.verzeichnis(t)
			v := a.beginne(t, 1, len(inhalt), art, inhalt[:20_000])
			warteAufDateien(t, ort, 1)

			if err := os.Chmod(ort, 0o500); err != nil {
				t.Fatal(err)
			}

			// Das Aufräumen am Ende braucht das Recht wieder. Es beginnt mit dem Ende von t.Context, vor t.Cleanup.
			defer func() { _ = os.Chmod(ort, 0o700) }()

			ende(t, k, v)

			select {
			case text := <-meldungen:
				if !strings.Contains(text, "SPEC-117 LISTEN_FAILED: hochgeladene Datei nicht entfernt: ") ||
					strings.Contains(text, l.ort) || strings.Contains(text, "geheim") {
					t.Errorf("Meldung: Ist %q", text)
				}
			case <-time.After(5 * time.Second):
				t.Error("Meldung fehlt")
			}
		})
	}
}

// TestEndeWaehrendAuftrag beendet den Zugang während der Übertragung, während des Starts und während der
// Messung. Die Dateien prüft das Aufräumen von starteZugang.
func TestEndeWaehrendAuftrag(t *testing.T) {
	beende := func(t *testing.T, l auftragslauf) {
		t.Helper()

		ende := make(chan error, 1)

		go func() { ende <- l.beenden() }()

		select {
		case err := <-ende:
			if err != nil {
				t.Errorf("Ende: %v", err)
			}
		case <-time.After(8 * time.Second):
			t.Fatal("Zugang endet nicht")
		}
	}

	art, inhalt := formular(t, teil{"file", strings.Repeat("x", 50_000)}, teil{"profile", leeresProfil})

	t.Run("Übertragung", func(t *testing.T) {
		l := starteAuftraege(t, neuerKern())
		l.beginne(t, 1, len(inhalt), art, inhalt[:20_000])
		warteAufDateien(t, l.verzeichnis(t), 1)
		beende(t, l)

		if ist := l.kern.gestartet(); len(ist) != 0 {
			t.Errorf("Starts: Ist %+v", ist)
		}
	})

	// Der Listener schließt, nachdem das Ende begonnen hat.
	warteAufEnde := func(l auftragslauf) {
		for v, err := net.Dial("tcp4", l.host); err == nil; v, err = net.Dial("tcp4", l.host) {
			_ = v.Close()
		}
	}

	t.Run("Übertragung wird noch fertig", func(t *testing.T) {
		l := starteAuftraege(t, neuerKern())
		v := l.beginne(t, 1, len(inhalt), art, inhalt[:20_000])
		warteAufDateien(t, l.verzeichnis(t), 1)

		go func() { _ = l.beenden() }()

		warteAufEnde(l)

		if _, err := io.WriteString(v, inhalt[20_000:]); err != nil {
			t.Fatal(err)
		}

		if ist := liesStatus(t, v); ist != http.StatusServiceUnavailable {
			t.Errorf("Soll 503, Ist %d", ist)
		}

		beende(t, l)

		if ist := l.kern.gestartet(); len(ist) != 0 {
			t.Errorf("Starts: Ist %+v", ist)
		}
	})

	t.Run("Start", func(t *testing.T) {
		k := neuerKern()
		k.betreten, k.freigabe = make(chan struct{}), make(chan struct{})
		l := starteAuftraege(t, k)
		l.beginne(t, 1, len(inhalt), art, inhalt)
		<-k.betreten

		go func() { _ = l.beenden() }()

		warteAufEnde(l)
		close(k.freigabe)
		beende(t, l)
	})

	t.Run("Messung", func(t *testing.T) {
		k := neuerKern()
		k.nachlauf = 300 * time.Millisecond
		l := starteAuftraege(t, k)

		if status, text := l.reicheEin(t, 1, teil{"file", "abc"}, teil{"profile", leeresProfil}); status != http.StatusAccepted {
			t.Fatalf("Soll 202, Ist %d: %s", status, text)
		}

		beende(t, l)

		k.schloss.Lock()
		defer k.schloss.Unlock()

		if k.beendet != 1 {
			t.Error("Zugang endet vor der Messung")
		}
	})
}

// TestStartNachEnde sendet einen Start, nachdem das Ende begonnen hat.
func TestStartNachEnde(t *testing.T) {
	r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/api/jobs", nil)
	r.Header.Set("Idempotency-Key", "1")

	antwort := httptest.NewRecorder()
	web.NachEnde().ServeHTTP(antwort, r)

	if soll := fehlertext("", "Programm wird beendet"); antwort.Code != http.StatusServiceUnavailable || antwort.Body.String() != soll {
		t.Errorf("Soll 503 mit %s, Ist %d: %s", soll, antwort.Code, antwort.Body)
	}
}
