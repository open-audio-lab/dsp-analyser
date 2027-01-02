package web_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/netip"
	"os"
	"regexp"
	"slices"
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
	ort     string
	beenden func() error
}

func starte(t *testing.T) lauf {
	t.Helper()

	return starteMit(t, nil)
}

func starteMit(t *testing.T, profile angebot) lauf {
	t.Helper()

	return starteZugang(t, web.Zugang{Profile: profile, Ergebnisgrenze: 5_000_000_000, Dateigrenze: 6_000_000_000})
}

// starteZugang ergänzt den Auftragsbereich. Ohne eigenes Ziel für Meldungen ist jede ein Fehler.
func starteZugang(t *testing.T, zugang web.Zugang) lauf {
	t.Helper()

	ctx, abbruch := context.WithCancel(t.Context())
	bereit := make(chan [2]string, 1)
	ende := make(chan error, 1)

	var meldungen bytes.Buffer

	ort := neuerOrt(t)

	zugang.Auftragsbereich = ort
	if zugang.Meldungen == nil {
		zugang.Meldungen = &meldungen
	}

	go func() {
		ende <- zugang.Betreiben(ctx, func(adresse, code string) error {
			bereit <- [2]string{adresse, code}

			return nil
		})
	}()

	beenden := sync.OnceValue(func() error {
		abbruch()

		return <-ende
	})

	t.Cleanup(func() {
		beendet := make(chan struct{})

		go func() {
			defer close(beendet)

			_ = beenden()
		}()

		select {
		case <-beendet:
		case <-time.After(15 * time.Second):
			t.Error("Zugang endet nicht")

			return
		}

		// Nach dem Ende schreibt der Zugang nicht mehr.
		if meldungen.Len() > 0 {
			t.Errorf("Meldungen im Betrieb: %q", meldungen.String())
		}

		pruefeVerzeichnis(t, ort)
	})

	select {
	case z := <-bereit:
		return lauf{strings.TrimSuffix(strings.TrimPrefix(z[0], "http://"), "/"), z[1], ort, beenden}
	case err := <-ende:
		ende <- err

		t.Fatalf("Zugang startet nicht: %v", err)

		return lauf{}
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

// pruefeKopf hält die Zusagen für jede Antwort, die der Zugang selbst erzeugt. Nicht lesbare
// Anfragen beantwortet net/http ohne diese Kopfzeilen.
func pruefeKopf(t *testing.T, antwort *http.Response) {
	t.Helper()

	if ist := antwort.Header.Get("Cache-Control"); ist != "no-store" {
		t.Errorf("Cache-Control: Ist %q", ist)
	}

	if ist := antwort.Header.Get("X-Content-Type-Options"); ist != "nosniff" {
		t.Errorf("X-Content-Type-Options: Ist %q", ist)
	}

	const regeln = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; connect-src 'self'; " +
		"base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
	if ist := antwort.Header.Values("Content-Security-Policy"); !slices.Equal(ist, []string{regeln}) {
		t.Errorf("Content-Security-Policy: Ist %q", ist)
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
		"kein JSON": "code=" + l.code,
		"zu lang":   `{"rest":"` + strings.Repeat("x", 5000) + `","code":"` + l.code + `"}`,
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
		"unbekannt ohne Token":      {anfrage{"GET", "/api/fremd", "", nil, ""}, 401},
		"Module ohne Token":         {anfrage{"GET", "/api/modules", "", nil, ""}, 401},
		"Module mit altem Token":    {anfrage{"GET", "/api/modules", "", mit("Authorization", "Bearer alt"), ""}, 401},
		"Module gültig":             {anfrage{"GET", "/api/modules", "", mit(), ""}, 200},
		"Module HEAD":               {anfrage{"HEAD", "/api/modules", "", mit(), ""}, 200},
		"Module schreiben":          {anfrage{"POST", "/api/modules", "", mit("Origin", l.herkunft()[0]), ""}, 405},
		"Module fremder Origin":     {anfrage{"GET", "/api/modules", "", mit("Origin", "http://example.org"), ""}, 403},
		"kodierter Pfad ohne Token": {anfrage{"GET", "/%61pi/jobs", "", nil, ""}, 401},
		"unbekannt mit Token":       {anfrage{"GET", "/api/modules/", "", mit(), ""}, 404},
		"fremder Origin":            {anfrage{"GET", jobs, "", mit("Origin", "http://example.org"), ""}, 403},
		"POST ohne Origin":          {anfrage{"POST", jobs, "", mit(), ""}, 403},
		"POST ohne Token":           {anfrage{"POST", jobs, "", map[string][]string{"Origin": l.herkunft()}, "x"}, 401},
		"POST ohne Startnummer":     {anfrage{"POST", jobs, "", mit("Origin", l.herkunft()[0]), ""}, 400},
		"falsche Methode":           {anfrage{"PUT", jobs, "", mit("Origin", l.herkunft()[0]), ""}, 405},
		"Vorabfrage":                {anfrage{"OPTIONS", jobs, "", mit("Origin", "http://example.org"), ""}, 403},
		"fremder Host":              {anfrage{"GET", jobs, "example.org", mit(), ""}, 403},
		"falscher Port":             {anfrage{"GET", jobs, "127.0.0.1:1", mit(), ""}, 403},
		"Host ohne Port":            {anfrage{"GET", jobs, "127.0.0.1", mit(), ""}, 403},
		"localhost":                 {anfrage{"GET", jobs, "localhost:" + port, mit(), ""}, 403},
		"Wurzel":                    {anfrage{"GET", "/", "", nil, ""}, 200},
		"Wurzel schreiben":          {anfrage{"POST", "/", "", map[string][]string{"Origin": l.herkunft()}, ""}, 405},
		"Wurzel schreiben fremd":    {anfrage{"POST", "/", "", nil, ""}, 403},
		"Datei fremder Host":        {anfrage{"GET", "/lizenzen.txt", "example.org", nil, ""}, 403},
		"Datei unbekannt":           {anfrage{"GET", "/assets/", "", nil, ""}, 404},
		"Datei oberhalb":            {anfrage{"GET", "/../web.go", "", nil, ""}, 404},
		"Wurzel fremder Host":       {anfrage{"GET", "/", "example.org", nil, ""}, 403},
		"Wurzel fremder Origin":     {anfrage{"GET", "/", "", map[string][]string{"Origin": {"null"}}, ""}, 403},
		"Sitzung lesen":             {anfrage{"GET", "/session", "", nil, ""}, 200},
		"Sitzung löschen": {
			anfrage{"DELETE", "/session", "", map[string][]string{"Origin": l.herkunft()}, ""}, 405,
		},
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

// TestAustauschAmEnde beendet den Zugang, während ein gültiger Codeaustausch noch sendet. Er
// öffnet keine Sitzung mehr. Den Entzug eines schon vergebenen Tokens belegt kein Test, weil
// net/http nach dem Ende keine neue Anfrage beantwortet.
func TestAustauschAmEnde(t *testing.T) {
	l := starte(t)
	inhalt := l.tausch(l.code).inhalt
	begonnen := l.verbinde(t, fmt.Sprintf("POST /session HTTP/1.1\r\nHost: %s\r\nOrigin: http://%s\r\nContent-Length: %d\r\n\r\n",
		l.host, l.host, len(inhalt)))

	// Der Zugang nimmt Verbindungen der Reihe nach an. Nach dieser Antwort hat er auch die begonnene.
	l.auftraege(t, "")
	time.Sleep(100 * time.Millisecond)

	go func() { _ = l.beenden() }()

	// Die Sitzung endet vor dem Listener.
	for beginn := time.Now(); ; {
		if time.Since(beginn) > 5*time.Second {
			t.Fatal("Listener bleibt offen")
		}

		v, err := (&net.Dialer{}).DialContext(t.Context(), "tcp4", l.host)
		if err != nil {
			break
		}

		_ = v.Close()
	}

	if _, err := io.WriteString(begonnen, inhalt); err != nil {
		t.Fatal(err)
	}

	if ist := liesStatus(t, begonnen); ist != http.StatusUnauthorized {
		t.Errorf("Soll 401, Ist %d", ist)
	}
}

// verbinde öffnet eine Verbindung und sendet den Anfang einer Anfrage.
func (l lauf) verbinde(t *testing.T, anfang string) net.Conn {
	t.Helper()

	v, err := (&net.Dialer{}).DialContext(t.Context(), "tcp4", l.host)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = v.Close() })

	if err := v.SetDeadline(time.Now().Add(15 * time.Second)); err != nil {
		t.Fatal(err)
	}

	if _, err := io.WriteString(v, anfang); err != nil {
		t.Fatal(err)
	}

	return v
}

func liesStatus(t *testing.T, v net.Conn) int {
	t.Helper()

	antwort, err := http.ReadResponse(bufio.NewReader(v), nil)
	if err != nil {
		t.Fatal(err)
	}

	_ = antwort.Body.Close()

	return antwort.StatusCode
}

// TestAblehnungOhneInhalt sendet nur den Kopf einer Anfrage mit angekündigtem Inhalt. Die
// Ablehnung kommt, ohne dass der Zugang auf den Inhalt wartet.
func TestAblehnungOhneInhalt(t *testing.T) {
	l := starte(t)
	lokal := "Host: " + l.host + "\r\nOrigin: http://" + l.host + "\r\n"

	for name, fall := range map[string]struct {
		kopf   string
		status int
	}{
		"ohne Token":      {"POST /api/jobs HTTP/1.1\r\n" + lokal + "Content-Length: 1\r\n", 401},
		"ohne Länge":      {"POST /api/jobs HTTP/1.1\r\n" + lokal + "Transfer-Encoding: chunked\r\n", 401},
		"fremder Host":    {"POST /session HTTP/1.1\r\nHost: example.org\r\nContent-Length: 1\r\n", 403},
		"unbekannt":       {"POST /unbekannt HTTP/1.1\r\n" + lokal + "Content-Length: 1\r\n", 404},
		"falsche Methode": {"PUT /session HTTP/1.1\r\n" + lokal + "Content-Length: 1\r\n", 405},
	} {
		beginn := time.Now()

		if ist := liesStatus(t, l.verbinde(t, fall.kopf+"\r\n")); ist != fall.status {
			t.Errorf("%s: Soll %d, Ist %d", name, fall.status, ist)
		}

		if dauer := time.Since(beginn); dauer > 2*time.Second {
			t.Errorf("%s: Antwort nach %v", name, dauer)
		}
	}

	lang := l.verbinde(t, "GET / HTTP/1.1\r\nHost: "+l.host+"\r\nX-Rest: "+strings.Repeat("x", 40<<10)+"\r\n\r\n")
	if ist := liesStatus(t, lang); ist != http.StatusRequestHeaderFieldsTooLarge {
		t.Errorf("langer Kopf: Soll 431, Ist %d", ist)
	}
}

// TestInhaltBeendetVerbindung hängt an eine Anfrage mit Inhalt eine zweite. Der Zugang
// beantwortet nur die erste.
func TestInhaltBeendetVerbindung(t *testing.T) {
	l := starte(t)
	kopf := "Host: " + l.host + "\r\nOrigin: http://" + l.host + "\r\nTransfer-Encoding: chunked\r\n"
	zweite := "GET / HTTP/1.1\r\nHost: " + l.host + "\r\n\r\n"

	for name, anfragen := range map[string]string{
		"defekter Nachsatz": "POST /session HTTP/1.1\r\n" + kopf + "\r\n2\r\n{}\r\n0\r\ndefekt\r\n\r\n" + zweite,
		"HTTP/1.0":          "POST /session HTTP/1.0\r\n" + kopf + "Connection: keep-alive\r\n\r\n" + zweite,
	} {
		// Der Server trennt mit ungelesenen Bytes, das Lesen endet dann mit einem Fehler.
		text, err := io.ReadAll(l.verbinde(t, anfragen))
		if errors.Is(err, os.ErrDeadlineExceeded) {
			t.Errorf("%s: Verbindung bleibt offen", name)
		}

		if ist := strings.Count(string(text), "HTTP/1."); ist != 1 || !strings.Contains(string(text), "Connection: close") {
			t.Errorf("%s: Soll eine Antwort mit Connection: close, Ist %q", name, text)
		}
	}
}

// TestLesefrist prüft, dass der Zugang unvollständige Anfragen nach der Lesefrist aufgibt.
func TestLesefrist(t *testing.T) {
	t.Parallel()

	l := starte(t)
	beginn := time.Now()
	kopf := l.verbinde(t, "GET / HTTP/1.1\r\n")
	inhalt := l.verbinde(t, "POST /session HTTP/1.1\r\nHost: "+l.host+"\r\nOrigin: http://"+l.host+
		"\r\nContent-Length: 50\r\n\r\n{")

	if ist := liesStatus(t, inhalt); ist != http.StatusUnauthorized {
		t.Errorf("Inhalt unvollständig: Soll 401, Ist %d", ist)
	}

	if _, err := io.ReadAll(kopf); errors.Is(err, os.ErrDeadlineExceeded) {
		t.Error("Verbindung mit unvollständigem Kopf bleibt offen")
	}

	if dauer := time.Since(beginn); dauer > 10*time.Second {
		t.Errorf("aufgegeben nach %v", dauer)
	}
}

// TestZufall verlangt für Startcode und Token an jeder Stelle wechselnde Zeichen. Bei echtem
// Zufall schlägt er seltener als einmal in einer Million Läufen fehl.
func TestZufall(t *testing.T) {
	var codes, token []string

	for range 8 {
		l := starte(t)
		codes = append(codes, strings.ReplaceAll(l.code, "-", ""))
		token = append(token, l.oeffne(t))
	}

	for name, werte := range map[string][]string{"Startcode": codes, "Sitzungstoken": token} {
		for stelle := range werte[0] {
			zeichen := map[byte]bool{}
			for _, w := range werte {
				zeichen[w[stelle]] = true
			}

			if len(zeichen) < 2 {
				t.Errorf("%s: Stelle %d ist in acht Läufen gleich", name, stelle)
			}
		}
	}
}

func TestStartfehler(t *testing.T) {
	var adresse string

	soll := errors.New("Ziel voll")

	ort := neuerOrt(t)
	zugang := web.Zugang{Profile: angebot(nil), Auftragsbereich: ort, Meldungen: io.Discard}

	err := zugang.Betreiben(t.Context(), func(a, _ string) error {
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

	pruefeVerzeichnis(t, ort)
}

// TestNurEineAdresse wählt eine andere Adresse des eigenen Rechners. Ein Listener auf allen
// Adressen nähme die Verbindung an.
func TestNurEineAdresse(t *testing.T) {
	_, port, _ := net.SplitHostPort(starte(t).host)

	if v, err := (&net.Dialer{}).DialContext(t.Context(), "tcp4", "127.0.0.2:"+port); err == nil {
		_ = v.Close()

		t.Error("Zugang antwortet auch auf 127.0.0.2")
	}
}

// melder reicht die erste Meldung weiter.
type melder chan string

func (m melder) Write(text []byte) (int, error) {
	select {
	case m <- string(text):
	default:
	}

	return len(text), nil
}

// TestBetriebsmeldung nimmt dem Prozess im Betrieb die freien Dateinummern, damit das Annehmen
// einer Verbindung scheitert.
func TestBetriebsmeldung(t *testing.T) {
	var grenze syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_NOFILE, &grenze); err != nil {
		t.Fatal(err)
	}

	gegenstelle, err := syscall.Socket(syscall.AF_INET, syscall.SOCK_STREAM|syscall.SOCK_CLOEXEC, 0)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = syscall.Close(gegenstelle) }()

	ctx, abbruch := context.WithCancel(t.Context())
	defer abbruch()

	meldungen := make(melder, 1)
	bereit := make(chan string, 1)
	ende := make(chan error, 1)

	zugang := web.Zugang{Profile: angebot(nil), Auftragsbereich: neuerOrt(t), Meldungen: meldungen}

	go func() {
		ende <- zugang.Betreiben(ctx, func(adresse, _ string) error {
			bereit <- adresse

			return nil
		})
	}()

	var adresse string

	select {
	case adresse = <-bereit:
	case err := <-ende:
		t.Fatalf("Zugang endet vor der Bereitschaft: %v", err)
	}

	ziel, err := netip.ParseAddrPort(strings.TrimSuffix(strings.TrimPrefix(adresse, "http://"), "/"))
	if err != nil {
		t.Fatal(err)
	}

	if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &syscall.Rlimit{Cur: 0, Max: grenze.Max}); err != nil {
		t.Fatal(err)
	}

	verbunden := syscall.Connect(gegenstelle, &syscall.SockaddrInet4{Port: int(ziel.Port()), Addr: ziel.Addr().As4()})

	var meldung string

	select {
	case meldung = <-meldungen:
	case <-time.After(5 * time.Second):
	}

	if err := syscall.Setrlimit(syscall.RLIMIT_NOFILE, &grenze); err != nil {
		t.Fatal(err)
	}

	if verbunden != nil || !strings.HasPrefix(meldung, "dsp-analyser: SPEC-117 LISTEN_FAILED: ") {
		t.Errorf("Meldung: Ist %q, Verbindung: %v", meldung, verbunden)
	}

	abbruch()

	if err := <-ende; err != nil {
		t.Errorf("Ende: %v", err)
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

	err := web.Zugang{Profile: angebot(nil), Meldungen: io.Discard}.Betreiben(t.Context(), func(string, string) error {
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

func (l lauf) auskunft(t *testing.T) string {
	t.Helper()

	antwort, text := l.sende(t, anfrage{methode: "GET", pfad: "/session"})
	if antwort.StatusCode != http.StatusOK {
		t.Errorf("Auskunft: Status %d", antwort.StatusCode)
	}

	return strings.TrimSpace(text)
}

// TestOhneStartcode öffnet die Sitzung ohne Code. Jeder Tab erhält Zugang, eine fremde Herkunft und ein fremder Host
// nicht, und die API verlangt weiter ein Token (LH-FA-156, LH-QA-13).
func TestOhneStartcode(t *testing.T) {
	if ist := starte(t).auskunft(t); ist != `{"start_code_required":true}` {
		t.Errorf("Auskunft mit Startcode: %s", ist)
	}

	l := starteZugang(t, web.Zugang{OhneStartcode: true})
	if ist := l.auskunft(t); l.code != "" || ist != `{"start_code_required":false}` {
		t.Errorf("Startcode %q, Auskunft %s", l.code, ist)
	}

	erstes, zweites := l.oeffne(t), l.oeffne(t)
	for name, token := range map[string]string{"erster Tab": erstes, "zweiter Tab": zweites} {
		if ist := l.auftraege(t, token); len(token) < 26 || ist != http.StatusOK {
			t.Errorf("%s: Token mit %d Zeichen, Status %d", name, len(token), ist)
		}
	}

	// Das Token eines anderen Laufs ist so ungültig wie keines.
	fremdes := starteZugang(t, web.Zugang{OhneStartcode: true}).oeffne(t)
	for _, token := range []string{"", fremdes} {
		if ist := l.auftraege(t, token); ist != http.StatusUnauthorized {
			t.Errorf("Token mit %d Zeichen: Status %d", len(token), ist)
		}
	}

	for name, aendere := range map[string]func(*anfrage){
		"fremde Herkunft": func(a *anfrage) { a.kopf = map[string][]string{"Origin": {"http://example.org"}} },
		"Herkunft null":   func(a *anfrage) { a.kopf = map[string][]string{"Origin": {"null"}} },
		"ohne Herkunft":   func(a *anfrage) { a.kopf = nil },
		"fremder Host":    func(a *anfrage) { a.host = "example.org" },
	} {
		versuch := l.tausch("")
		aendere(&versuch)

		if antwort, text := l.sende(t, versuch); antwort.StatusCode != http.StatusForbidden || strings.Contains(text, erstes) {
			t.Errorf("%s: Status %d", name, antwort.StatusCode)
		}
	}
}
