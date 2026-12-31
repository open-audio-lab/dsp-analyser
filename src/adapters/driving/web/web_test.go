package web_test

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"github.com/open-audio-lab/dsp-analyser/src/adapters/driving/web"
)

// lauf ist ein Zugang in Betrieb. beenden entspricht Strg+C und wartet auf das Ende.
type lauf struct {
	host    string
	code    string
	beenden func() error
}

func starte(t *testing.T) lauf {
	t.Helper()

	ctx, abbruch := context.WithCancel(t.Context())
	bereit := make(chan [2]string, 1)
	ende := make(chan error, 1)

	go func() {
		ende <- web.Betreiben(ctx, func(adresse, code string) error {
			bereit <- [2]string{adresse, code}

			return nil
		})
	}()

	beenden := sync.OnceValue(func() error {
		abbruch()

		return <-ende
	})

	t.Cleanup(func() { _ = beenden() })

	select {
	case z := <-bereit:
		return lauf{strings.TrimSuffix(strings.TrimPrefix(z[0], "http://"), "/"), z[1], beenden}
	case <-time.After(10 * time.Second):
		t.Fatal("Zugang meldet sich nicht")

		return lauf{}
	}
}

// anfrage beschreibt eine Anfrage. Ein leerer host steht für den gebundenen.
type anfrage struct {
	methode, pfad, host string
	kopf                map[string][]string
	inhalt              string
}

func (l lauf) sende(t *testing.T, a anfrage) (*http.Response, string) {
	t.Helper()

	r, err := http.NewRequestWithContext(t.Context(), a.methode, "http://"+l.host+a.pfad, strings.NewReader(a.inhalt))
	if err != nil {
		t.Fatal(err)
	}

	if a.host != "" {
		r.Host = a.host
	}

	for name, werte := range a.kopf {
		r.Header[name] = werte
	}

	transport := &http.Transport{DisableKeepAlives: true}
	defer transport.CloseIdleConnections()

	antwort, err := transport.RoundTrip(r)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = antwort.Body.Close() }()

	text, err := io.ReadAll(antwort.Body)
	if err != nil {
		t.Fatal(err)
	}

	pruefeKopf(t, antwort)

	return antwort, string(text)
}

// pruefeKopf hält die Zusagen, die für jede Antwort gelten.
func pruefeKopf(t *testing.T, antwort *http.Response) {
	t.Helper()

	if ist := antwort.Header.Get("Cache-Control"); ist != "no-store" {
		t.Errorf("Cache-Control: Ist %q", ist)
	}

	for name := range antwort.Header {
		if strings.HasPrefix(name, "Access-Control-") {
			t.Errorf("CORS-Freigabe: %s", name)
		}
	}
}

func (l lauf) herkunft() []string { return []string{"http://" + l.host} }

func (l lauf) tausch(code string) anfrage {
	return anfrage{
		methode: "POST", pfad: "/session", inhalt: `{"code":"` + code + `"}`,
		kopf: map[string][]string{"Origin": l.herkunft()},
	}
}

func (l lauf) oeffne(t *testing.T) string {
	t.Helper()

	antwort, text := l.sende(t, l.tausch(l.code))

	var inhalt struct{ Token string }
	if err := json.Unmarshal([]byte(text), &inhalt); err != nil || antwort.StatusCode != http.StatusOK {
		t.Fatalf("Codeaustausch: Status %d, Fehler %v", antwort.StatusCode, err)
	}

	return inhalt.Token
}

func (l lauf) auftraege(t *testing.T, token string) int {
	t.Helper()

	antwort, _ := l.sende(t, anfrage{
		methode: "GET", pfad: "/api/jobs", kopf: map[string][]string{"Authorization": {"Bearer " + token}},
	})

	return antwort.StatusCode
}

// TestCodeaustausch weist den Austausch nach SPEC-067 nach (LH-FA-156, LH-QA-13).
func TestCodeaustausch(t *testing.T) {
	l := starte(t)

	if !regexp.MustCompile(`^127\.0\.0\.1:[1-9][0-9]*$`).MatchString(l.host) {
		t.Errorf("Adresse: Ist %q", l.host)
	}

	if !regexp.MustCompile(`^[0-9a-f]{8}(-[0-9a-f]{8}){3}$`).MatchString(l.code) {
		t.Error("Startcode hat nicht die Form von 128 Bit in vier Gruppen")
	}

	abgelehnt := l.tausch("falsch")

	for name, inhalt := range map[string]string{
		"falsch": abgelehnt.inhalt, "leer": "", "leerer Code": `{"code":""}`, "ohne Feld": "{}",
		"kein JSON": "code=" + l.code, "zu lang": `{"code":"` + strings.Repeat("x", 5000) + `"}`,
	} {
		abgelehnt.inhalt = inhalt
		if antwort, _ := l.sende(t, abgelehnt); antwort.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s: Soll 401, Ist %d", name, antwort.StatusCode)
		}
	}

	if ist := l.auftraege(t, ""); ist != http.StatusUnauthorized {
		t.Errorf("leeres Token vor dem Austausch: Soll 401, Ist %d", ist)
	}

	token := l.oeffne(t)
	if len(token) < 26 || token == l.code {
		t.Error("Sitzungstoken ist zu kurz oder gleich dem Startcode")
	}

	for name, code := range map[string]string{"wiederholt": l.code, "falsch": "falsch", "leer": ""} {
		if antwort, _ := l.sende(t, l.tausch(code)); antwort.StatusCode != http.StatusUnauthorized {
			t.Errorf("%s nach Austausch: Soll 401, Ist %d", name, antwort.StatusCode)
		}

		if ist := l.auftraege(t, token); ist != http.StatusOK {
			t.Errorf("Sitzung nach %s: Soll 200, Ist %d", name, ist)
		}
	}
}

// TestGleichzeitigerAustausch erkennt einen Code, der mehrfach gilt. Das Schloss der Sitzung
// belegt er nicht: Ohne Schloss ist das Zeitfenster für einen zweiten Treffer sehr klein.
func TestGleichzeitigerAustausch(t *testing.T) {
	l := starte(t)

	var (
		gruppe  sync.WaitGroup
		schloss sync.Mutex
		anzahl  = map[int]int{}
	)

	for range 16 {
		gruppe.Go(func() {
			antwort, _ := l.sende(t, l.tausch(l.code))

			schloss.Lock()
			defer schloss.Unlock()

			anzahl[antwort.StatusCode]++
		})
	}

	gruppe.Wait()

	if anzahl[http.StatusOK] != 1 || anzahl[http.StatusUnauthorized] != 15 {
		t.Errorf("Soll einmal 200 und 15-mal 401, Ist %v", anzahl)
	}
}

// TestSchutzDerRouten prüft Host, Origin und Sitzung je Route nach SPEC-067.
func TestSchutzDerRouten(t *testing.T) {
	l := starte(t)
	_, port, _ := net.SplitHostPort(l.host)

	// Die Herkunft wird vor dem Code geprüft. Der Code bleibt dabei unverbraucht.
	for name, herkunft := range map[string][]string{
		"ohne": nil, "leer": {""}, "null": {"null"}, "fremd": {"http://example.org"},
		"anderer Port": {"http://127.0.0.1:1"}, "https": {"https://" + l.host}, "localhost": {"http://localhost:" + port},
		"Schrägstrich": {"http://" + l.host + "/"}, "doppelt": {"http://" + l.host, "http://example.org"},
	} {
		a := l.tausch(l.code)
		a.kopf = map[string][]string{"Origin": herkunft}

		if antwort, _ := l.sende(t, a); antwort.StatusCode != http.StatusForbidden {
			t.Errorf("POST /session mit Origin %s: Soll 403, Ist %d", name, antwort.StatusCode)
		}
	}

	token := l.oeffne(t)
	mit := func(paare ...string) map[string][]string {
		kopf := map[string][]string{"Authorization": {"Bearer " + token}}
		for i := 0; i < len(paare); i += 2 {
			kopf[paare[i]] = []string{paare[i+1]}
		}

		return kopf
	}

	const jobs = "/api/jobs"

	for name, fall := range map[string]struct {
		anfrage
		status int
	}{
		"gültig":                    {anfrage{"GET", jobs, "", mit(), ""}, 200},
		"gültig mit Origin":         {anfrage{"GET", jobs, "", mit("Origin", l.herkunft()[0]), ""}, 200},
		"HEAD":                      {anfrage{"HEAD", jobs, "", mit(), ""}, 200},
		"Schema klein":              {anfrage{"GET", jobs, "", mit("Authorization", "bearer "+token), ""}, 200},
		"ohne Token":                {anfrage{"GET", jobs, "", nil, ""}, 401},
		"altes Token":               {anfrage{"GET", jobs, "", mit("Authorization", "Bearer alt"), ""}, 401},
		"Startcode als Token":       {anfrage{"GET", jobs, "", mit("Authorization", "Bearer "+l.code), ""}, 401},
		"Token ohne Schema":         {anfrage{"GET", jobs, "", mit("Authorization", token), ""}, 401},
		"Token doppelt":             {anfrage{"GET", jobs, "", map[string][]string{"Authorization": {"Bearer " + token, "Bearer x"}}, ""}, 401},
		"Token in Adresse":          {anfrage{"GET", jobs + "?token=" + token, "", nil, ""}, 401},
		"API-Wurzel ohne Token":     {anfrage{"GET", "/api", "", nil, ""}, 401},
		"unbekannt ohne Token":      {anfrage{"GET", "/api/modules", "", nil, ""}, 401},
		"kodierter Pfad ohne Token": {anfrage{"GET", "/%61pi/jobs", "", nil, ""}, 401},
		"unbekannt mit Token":       {anfrage{"GET", "/api/modules", "", mit(), ""}, 404},
		"fremder Origin":            {anfrage{"GET", jobs, "", mit("Origin", "http://example.org"), ""}, 403},
		"POST ohne Origin":          {anfrage{"POST", jobs, "", mit(), ""}, 403},
		"POST ohne Token":           {anfrage{"POST", jobs, "", map[string][]string{"Origin": l.herkunft()}, "x"}, 401},
		"POST noch ohne Aufträge":   {anfrage{"POST", jobs, "", mit("Origin", l.herkunft()[0]), ""}, 405},
		"Vorabfrage":                {anfrage{"OPTIONS", jobs, "", mit("Origin", "http://example.org"), ""}, 403},
		"fremder Host":              {anfrage{"GET", jobs, "example.org", mit(), ""}, 403},
		"falscher Port":             {anfrage{"GET", jobs, "127.0.0.1:1", mit(), ""}, 403},
		"Host ohne Port":            {anfrage{"GET", jobs, "127.0.0.1", mit(), ""}, 403},
		"localhost":                 {anfrage{"GET", jobs, "localhost:" + port, mit(), ""}, 403},
		"Wurzel":                    {anfrage{"GET", "/", "", nil, ""}, 404},
		"Wurzel fremder Host":       {anfrage{"GET", "/", "example.org", nil, ""}, 403},
		"Wurzel fremder Origin":     {anfrage{"GET", "/", "", map[string][]string{"Origin": {"null"}}, ""}, 403},
		"Sitzung lesen":             {anfrage{"GET", "/session", "", nil, ""}, 405},
		"Sitzung fremder Host":      {anfrage{"GET", "/session", "example.org", nil, ""}, 403},
	} {
		t.Run(name, func(t *testing.T) {
			antwort, text := l.sende(t, fall.anfrage)
			if antwort.StatusCode != fall.status {
				t.Errorf("Soll %d, Ist %d", fall.status, antwort.StatusCode)
			}

			if strings.Contains(text, token) || strings.Contains(text, l.code) {
				t.Error("Antwort enthält Zugangsdaten")
			}
		})
	}
}

func TestLeererStand(t *testing.T) {
	l := starte(t)

	antwort, text := l.sende(t, anfrage{
		methode: "GET", pfad: "/api/jobs", kopf: map[string][]string{"Authorization": {"Bearer " + l.oeffne(t)}},
	})

	if soll := `{"reserved_start":null,"last_job":null,"next_start":1}`; strings.TrimSpace(text) != soll {
		t.Errorf("Soll %s, Ist %s", soll, text)
	}

	if ist := antwort.Header.Get("Content-Type"); ist != "application/json" {
		t.Errorf("Content-Type: Ist %q", ist)
	}
}

// TestRoheAnfragen sendet Zeilen, die ein Go-Client nicht erzeugt.
func TestRoheAnfragen(t *testing.T) {
	l := starte(t)

	for name, fall := range map[string]struct {
		zeilen string
		status int
	}{
		"OPTIONS * fremd":        {"OPTIONS * HTTP/1.1\r\nHost: example.org\r\n", 403},
		"absolute Adresse fremd": {"GET http://example.org/ HTTP/1.1\r\nHost: " + l.host + "\r\n", 403},
		"HTTP/1.0 ohne Host":     {"GET / HTTP/1.0\r\n", 403},
		"doppelter Schrägstrich": {"GET //api/jobs HTTP/1.1\r\nHost: " + l.host + "\r\n", 404},
	} {
		t.Run(name, func(t *testing.T) {
			var waehler net.Dialer

			v, err := waehler.DialContext(t.Context(), "tcp4", l.host)
			if err != nil {
				t.Fatal(err)
			}

			defer func() { _ = v.Close() }()

			if _, err := io.WriteString(v, fall.zeilen+"Connection: close\r\n\r\n"); err != nil {
				t.Fatal(err)
			}

			antwort, err := http.ReadResponse(bufio.NewReader(v), nil)
			if err != nil {
				t.Fatal(err)
			}

			defer func() { _ = antwort.Body.Close() }()

			pruefeKopf(t, antwort)

			if antwort.StatusCode != fall.status {
				t.Errorf("Soll %d, Ist %d", fall.status, antwort.StatusCode)
			}
		})
	}
}

// TestEnde prüft Serverende und Neustart: Die alte Adresse antwortet nicht, das alte Token gilt
// am neuen Port nicht.
func TestEnde(t *testing.T) {
	alt := starte(t)
	token := alt.oeffne(t)

	// Eine offene Verbindung ohne Anfrage hält das Ende nicht auf.
	var waehler net.Dialer

	offen, err := waehler.DialContext(t.Context(), "tcp4", alt.host)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = offen.Close() }()

	beginn := time.Now()

	if err := alt.beenden(); err != nil {
		t.Errorf("Ende: %v", err)
	}

	if dauer := time.Since(beginn); dauer > 5*time.Second {
		t.Errorf("Ende dauert %v", dauer)
	}

	if err := offen.SetReadDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}

	if _, err := offen.Read(make([]byte, 1)); err == nil || errors.Is(err, os.ErrDeadlineExceeded) {
		t.Errorf("offene Verbindung ist nach dem Ende nicht getrennt: %v", err)
	}

	if v, err := waehler.DialContext(t.Context(), "tcp4", alt.host); err == nil {
		_ = v.Close()

		t.Error("alte Adresse nimmt Verbindungen an")
	}

	if ist := starte(t).auftraege(t, token); ist != http.StatusUnauthorized {
		t.Errorf("altes Token nach Neustart: Soll 401, Ist %d", ist)
	}
}

func TestStartfehler(t *testing.T) {
	var adresse string

	soll := errors.New("Ziel voll")

	err := web.Betreiben(t.Context(), func(a, _ string) error {
		adresse = a

		return soll
	})
	if !errors.Is(err, soll) {
		t.Errorf("Soll %v, Ist %v", soll, err)
	}

	var waehler net.Dialer

	host := strings.TrimSuffix(strings.TrimPrefix(adresse, "http://"), "/")
	if v, err := waehler.DialContext(t.Context(), "tcp4", host); err == nil {
		_ = v.Close()

		t.Error("Listener ist nach gescheiterter Ausgabe offen")
	}

}

// TestBindefehler nimmt dem Prozess die freien Dateinummern, damit das Binden scheitert.
func TestBindefehler(t *testing.T) {
	var grenze syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &grenze); err != nil {
		t.Fatal(err)
	}

	if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &syscall.Rlimit{Cur: 0, Max: grenze.Max}); err != nil {
		t.Fatal(err)
	}

	err := web.Betreiben(t.Context(), func(string, string) error {
		t.Error("bereit ohne Bindung aufgerufen")

		return errors.New("Ende")
	})

	if zurueck := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &grenze); zurueck != nil {
		t.Fatal(zurueck)
	}

	if !errors.Is(err, syscall.EMFILE) {
		t.Errorf("Soll %v, Ist %v", syscall.EMFILE, err)
	}
}
