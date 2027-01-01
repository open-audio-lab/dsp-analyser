package bootstrap_test

import (
	"bytes"
	"encoding/binary"
	"encoding/json"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"testing"
	"time"
)

// auftragsstand ist die Antwort auf GET und POST /api/jobs.
type auftragsstand struct {
	Reserviert *int `json:"reserved_start"`
	Letzter    *struct {
		ID    string
		Start int
		Pfad  string `json:"status_url"`
	} `json:"last_job"`
	Naechste int `json:"next_start"`
}

// auftragsprogramm ist ein laufendes Full-Programm mit offener Sitzung.
type auftragsprogramm struct {
	webprogramm

	ablage, token, code string
}

func starteAuftragsprogramm(t *testing.T) auftragsprogramm {
	t.Helper()

	ablage := t.TempDir()
	p := starteWeb(t, baue(t, startFull, runtime.GOARCH), "XDG_CACHE_HOME="+ablage)
	code := strings.TrimPrefix(strings.TrimSpace(liesZeile(t, p.anzeige)), "Startcode: ")

	return auftragsprogramm{p, ablage, tausche(t, p.adresse, code), code}
}

// dateien zählt die Dateien des Serverlaufs ohne seine Besitzmarke.
func (p auftragsprogramm) dateien(t *testing.T) int {
	t.Helper()

	laeufe := serverlaeufe(t, p.ablage)
	if len(laeufe) != 1 {
		t.Fatalf("Serverläufe: Ist %v", laeufe)
	}

	eintraege, err := os.ReadDir(laeufe[0])
	if err != nil {
		t.Fatal(err)
	}

	return len(eintraege) - 1
}

func (p auftragsprogramm) warteAufDateien(t *testing.T, soll int) {
	t.Helper()

	for ende := time.Now().Add(5 * time.Second); p.dateien(t) != soll; time.Sleep(2 * time.Millisecond) {
		if time.Now().After(ende) {
			t.Fatalf("Soll %d Dateien, Ist %d", soll, p.dateien(t))
		}
	}
}

// reicheEin sendet eine Datei mit den Vorgaben des Pegelmoduls und liefert Status und Antwort.
func (p auftragsprogramm) reicheEin(t *testing.T, nummer int, datei io.Reader, profil string) (int, string) {
	t.Helper()

	var rahmen bytes.Buffer

	schreiber := multipart.NewWriter(&rahmen)

	if err := schreiber.WriteField("profile", profil); err != nil {
		t.Fatal(err)
	}

	if _, err := schreiber.CreateFormFile("file", "geheimer-name.wav"); err != nil {
		t.Fatal(err)
	}

	grenze := rahmen.Len()

	if err := schreiber.Close(); err != nil {
		t.Fatal(err)
	}

	r, err := http.NewRequestWithContext(t.Context(), http.MethodPost, p.adresse+"api/jobs",
		io.MultiReader(bytes.NewReader(rahmen.Bytes()[:grenze]), datei, bytes.NewReader(rahmen.Bytes()[grenze:])))
	if err != nil {
		t.Fatal(err)
	}

	r.Header.Set("Authorization", "Bearer "+p.token)
	r.Header.Set("Origin", strings.TrimSuffix(p.adresse, "/"))
	r.Header.Set("Content-Type", schreiber.FormDataContentType())
	r.Header.Set("Idempotency-Key", strconv.Itoa(nummer))

	transport := &http.Transport{}
	defer transport.CloseIdleConnections()

	antwort, err := transport.RoundTrip(r)
	if err != nil {
		// Beim Ende des Programms während der Übertragung ist die Verbindung getrennt.
		return 0, err.Error()
	}

	defer func() { _ = antwort.Body.Close() }()

	text, err := io.ReadAll(antwort.Body)
	if err != nil {
		t.Fatal(err)
	}

	return antwort.StatusCode, string(text)
}

// beende sendet Strg+C. Danach sind alle Dateien entfernt, und keine Ausgabe nennt Code, Token oder Dateinamen.
func (p auftragsprogramm) beende(t *testing.T) {
	t.Helper()

	if _, err := p.leitung.WriteString("\x03"); err != nil {
		t.Fatal(err)
	}

	aus, err := io.ReadAll(p.aus)
	if err != nil {
		t.Fatal(err)
	}

	if err := p.befehl.Wait(); err != nil {
		t.Errorf("Ende mit Strg+C: Soll Exitcode 0, Ist %v", err)
	}

	// Nach dem letzten Schließen endet das Lesen am Terminal mit einem Fehler.
	diagnose, _ := io.ReadAll(p.anzeige)

	for _, text := range []string{p.code, p.token, "geheimer-name", "SPEC-", p.ablage} {
		if bytes.Contains(append(aus, diagnose...), []byte(text)) {
			t.Errorf("Ausgabe nennt %q: %q, %q", text, aus, diagnose)
		}
	}

	if ist := serverlaeufe(t, p.ablage); len(ist) != 0 {
		t.Errorf("Verzeichnisse nach dem Ende: Ist %v", ist)
	}
}

const pegelprofil = `{"config":{"modules":[{"id":"level","parameters":{}}]},"resource_ids":[],"raw_format":null}`

// TestFullAuftrag startet den Referenzauftrag aus SPEC-050 im gebauten Programm (LH-FA-156).
func TestFullAuftrag(t *testing.T) {
	t.Parallel()

	inhalt, err := os.ReadFile(filepath.Join("full", "testdata", "referenz.wav"))
	if err != nil {
		t.Fatal(err)
	}

	p := starteAuftragsprogramm(t)

	// Dieselbe Startnummer kommt zweimal zugleich an. Höchstens eine der Antworten ist 202.
	type antwort struct {
		status int
		text   string
	}

	antworten := make(chan antwort, 2)

	for range 2 {
		go func() {
			status, text := p.reicheEin(t, 1, bytes.NewReader(inhalt), pegelprofil)
			antworten <- antwort{status, text}
		}()
	}

	erste, zweite := <-antworten, <-antworten
	if erste.status+zweite.status != http.StatusAccepted+http.StatusOK {
		t.Fatalf("Soll 202 und 200, Ist %+v und %+v", erste, zweite)
	}

	p.warteAufDateien(t, 0)

	stand := p.stand(t)
	if stand.Reserviert != nil || stand.Naechste != 2 || stand.Letzter == nil || stand.Letzter.Start != 1 ||
		stand.Letzter.ID == "" || stand.Letzter.Pfad != "/api/jobs/"+stand.Letzter.ID {
		t.Fatalf("Stand: Ist %+v, letzter %+v", stand, stand.Letzter)
	}

	// Eine ungültige Einstellung nennt Modul und Angabe, der letzte Stand bleibt.
	status, text := p.reicheEin(t, 2, bytes.NewReader(inhalt),
		strings.Replace(pegelprofil, `"parameters":{}`, `"parameters":{"window_frames":0}`, 1))
	if status != http.StatusUnprocessableEntity ||
		!strings.HasPrefix(text, `{"code":"SPEC-011 INVALID_CONFIG","part":"profile","module":"level","field":"window_frames",`) {
		t.Errorf("ungültige Einstellung: Ist %d: %s", status, text)
	}

	status, text = p.reicheEin(t, 3, strings.NewReader("kein WAV"), pegelprofil)
	if status != http.StatusUnprocessableEntity || !strings.HasPrefix(text, `{"code":"SPEC-012 INVALID_INPUT","part":"file",`) {
		t.Errorf("ungültige Datei: Ist %d: %s", status, text)
	}

	if ist := p.stand(t); *ist.Letzter != *stand.Letzter || ist.Naechste != 4 {
		t.Errorf("Stand nach Ablehnungen: Ist %+v", ist)
	}

	if status, text := p.reicheEin(t, 4, bytes.NewReader(inhalt), pegelprofil); status != http.StatusAccepted {
		t.Errorf("zweiter Auftrag: Soll 202, Ist %d: %s", status, text)
	}

	if ist := p.stand(t); ist.Letzter.ID == stand.Letzter.ID || ist.Letzter.Start != 4 {
		t.Errorf("Stand nach dem zweiten Auftrag: Ist %+v", ist.Letzter)
	}

	p.warteAufDateien(t, 0)
	p.beende(t)
}

func (p auftragsprogramm) stand(t *testing.T) auftragsstand {
	t.Helper()

	var stand auftragsstand

	sende(t, http.MethodGet, p.adresse+"api/jobs", "", map[string]string{"Authorization": "Bearer " + p.token}, &stand)

	return stand
}

// TestFullEndeWaehrendUebertragung beendet das Programm, während eine Datei ankommt.
func TestFullEndeWaehrendUebertragung(t *testing.T) {
	t.Parallel()

	p := starteAuftragsprogramm(t)
	lesen, schreiben := io.Pipe()
	ende := make(chan struct{})

	go func() {
		defer close(ende)

		if status, text := p.reicheEin(t, 1, lesen, pegelprofil); status == http.StatusAccepted {
			t.Errorf("unvollständige Datei angenommen: %s", text)
		}
	}()

	if _, err := schreiben.Write(make([]byte, 100_000)); err != nil {
		t.Fatal(err)
	}

	p.warteAufDateien(t, 1)
	p.beende(t)

	_ = schreiben.Close()

	<-ende
}

// TestFullEndeWaehrendMessung beendet das Programm, während es 200 MB misst.
func TestFullEndeWaehrendMessung(t *testing.T) {
	t.Parallel()

	const bytes16 = 200_000_000

	kopf, err := os.ReadFile(filepath.Join("full", "testdata", "referenz.wav"))
	if err != nil {
		t.Fatal(err)
	}

	// Die Referenzdatei hat einen Kopf von 44 Bytes. Ihre beiden Längen gelten hier für Nullsamples.
	kopf = kopf[:44]
	binary.LittleEndian.PutUint32(kopf[4:], 36+bytes16)
	binary.LittleEndian.PutUint32(kopf[40:], bytes16)

	p := starteAuftragsprogramm(t)

	status, text := p.reicheEin(t, 1, io.MultiReader(bytes.NewReader(kopf), io.LimitReader(nullen{}, bytes16)), pegelprofil)
	if status != http.StatusAccepted {
		t.Fatalf("Soll 202, Ist %d: %s", status, text)
	}

	if !json.Valid([]byte(text)) {
		t.Errorf("Antwort: Ist %q", text)
	}

	if ist := p.dateien(t); ist != 1 {
		t.Errorf("Dateien während der Messung: Soll 1, Ist %d", ist)
	}

	p.beende(t)
}

type nullen struct{}

func (nullen) Read(puffer []byte) (int, error) {
	clear(puffer)

	return len(puffer), nil
}
