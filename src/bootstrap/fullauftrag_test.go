package bootstrap_test

import (
	"bytes"
	"debug/buildinfo"
	"encoding/binary"
	"encoding/json"
	"io"
	"math"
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
	// Go trägt den Quellstand ein, wenn ein Repo vorhanden ist, sonst (devel).
	p := starteWeb(t, baue(t, startFull, runtime.GOARCH, "GOFLAGS=-buildvcs=auto"), "XDG_CACHE_HOME="+ablage)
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

	p.pruefeReferenz(t)
	// Ein zweiter Abruf entspricht dem Neuladen der Seite.
	p.pruefeReferenz(t)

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

// laufstatus ist die Antwort auf GET /api/jobs/{id}, soweit die Proben sie lesen.
type laufstatus struct {
	Phase    string
	Ende     *string `json:"completion_status"`
	Diagnose *struct {
		Code, Message string
	} `json:"diagnosis"`
	Rate      int `json:"rate_hz"`
	Frames    int
	Erwartet  int `json:"expected_frames"`
	Revision  int
	Reicht    *int              `json:"result_fit_frames"`
	Version   string            `json:"build_version"`
	Versionen map[string]string `json:"module_versions"`
}

// messsatz ist ein Datensatz des Ergebnisses, soweit die Proben ihn lesen.
type messsatz struct {
	Modul  string `json:"module_id"`
	Art    string `json:"kind"`
	Kanal  *int   `json:"channel"`
	Start  int    `json:"start_frame"`
	Ende   int    `json:"end_frame"`
	Letzte bool   `json:"final"`
	Werte  map[string]struct {
		Zahl   *float64 `json:"value"`
		Status string
		Grund  *string `json:"reason"`
	} `json:"values"`
	Abschluss *string `json:"completion_status"`
}

func (p auftragsprogramm) hole(t *testing.T, pfad string, antwort any) {
	t.Helper()

	sende(t, http.MethodGet, strings.TrimSuffix(p.adresse, "/")+pfad, "",
		map[string]string{"Authorization": "Bearer " + p.token}, antwort)
}

// warteAufEnde liest Status und Ergebnis des letzten Laufs, sobald er beendet ist.
func (p auftragsprogramm) warteAufEnde(t *testing.T) (laufstatus, []messsatz) {
	t.Helper()

	pfad := p.stand(t).Letzter.Pfad

	for ende := time.Now().Add(8 * time.Second); time.Now().Before(ende); time.Sleep(5 * time.Millisecond) {
		var status laufstatus

		p.hole(t, pfad, &status)

		if status.Phase != "finished" {
			continue
		}

		if ist := p.dateien(t); ist != 0 {
			t.Errorf("Dateien nach dem gemeldeten Ende: Ist %d", ist)
		}

		var saetze []messsatz

		p.hole(t, pfad+"/result", &saetze)

		if status.Ende == nil || status.Revision != len(saetze) {
			t.Fatalf("Status %+v passt nicht zu %d Datensätzen", status, len(saetze))
		}

		if letzter := saetze[len(saetze)-1]; letzter.Art != "completion" || letzter.Abschluss == nil ||
			*letzter.Abschluss != *status.Ende || letzter.Ende != status.Frames {
			t.Errorf("Abschluss: Ist %+v bei Ende %q nach %d Frames", letzter, *status.Ende, status.Frames)
		}

		return status, saetze
	}

	t.Fatal("Lauf endet nicht")

	return laufstatus{}, nil
}

// pruefeReferenz hält die Sollwerte aus SPEC-050 und die Angaben im Status.
func (p auftragsprogramm) pruefeReferenz(t *testing.T) {
	t.Helper()

	status, saetze := p.warteAufEnde(t)

	angaben, err := buildinfo.ReadFile(p.befehl.Path)
	if err != nil {
		t.Fatal(err)
	}

	if *status.Ende != "complete" || status.Diagnose != nil || status.Rate != 48_000 || status.Frames != 1025 ||
		status.Erwartet != 1025 || status.Reicht != nil || status.Versionen["level"] == "" ||
		status.Version == "" || status.Version != angaben.Main.Version {
		t.Errorf("Status: Ist %+v, gebaut als %q", status, angaben.Main.Version)
	}

	if len(saetze) != 3 {
		t.Fatalf("Soll 3 Datensätze, Ist %+v", saetze)
	}

	for i, soll := range []struct {
		start, ende int
		rms, spitze float64
	}{{0, 1024, math.Sqrt(0.125), 0.5}, {1024, 1025, 0, 0}} {
		ist := saetze[i]
		if ist.Modul != "level" || ist.Art != "measurement" || ist.Kanal == nil || *ist.Kanal != 0 || !ist.Letzte ||
			ist.Start != soll.start || ist.Ende != soll.ende || ist.Abschluss != nil {
			t.Errorf("Messung %d: Ist %+v", i, ist)
		}

		for name, zahl := range map[string]float64{"rms": soll.rms, "peak": soll.spitze} {
			if wert := ist.Werte[name]; wert.Zahl == nil || math.Abs(*wert.Zahl-zahl) > 1e-6 {
				t.Errorf("Messung %d, %s: Soll %v, Ist %+v", i, name, zahl, wert)
			}
		}
	}

	if laut := saetze[0].Werte["rms_dbfs"]; laut.Zahl == nil || math.Abs(*laut.Zahl+9.030899869919436) > 1e-5 {
		t.Errorf("Pegel: Ist %+v", laut)
	}

	if still := saetze[1].Werte["rms_dbfs"]; still.Zahl != nil || still.Status != "undefined" ||
		still.Grund == nil || *still.Grund != "silence" {
		t.Errorf("Stille: Ist %+v", still)
	}
}

// stilleDatei ist die Referenzdatei mit so vielen Nullsamples.
func stilleDatei(t *testing.T, frames int) io.Reader {
	t.Helper()

	kopf, err := os.ReadFile(filepath.Join("full", "testdata", "referenz.wav"))
	if err != nil {
		t.Fatal(err)
	}

	// Der Kopf hat 44 Bytes und nennt zwei Längen.
	kopf = kopf[:44]
	binary.LittleEndian.PutUint32(kopf[4:], uint32(36+2*frames))
	binary.LittleEndian.PutUint32(kopf[40:], uint32(2*frames))

	return io.MultiReader(bytes.NewReader(kopf), io.LimitReader(nullen{}, int64(2*frames)))
}

// TestFullAblagegrenze misst jeden Frame einzeln, bis die Ablage nach SPEC-070 voll ist.
func TestFullAblagegrenze(t *testing.T) {
	t.Parallel()

	const passend = 113_352

	p := starteAuftragsprogramm(t)

	profil := strings.Replace(pegelprofil, `{}`, `{"window_frames":1,"hop_frames":1}`, 1)
	if status, text := p.reicheEin(t, 1, stilleDatei(t, 120_000), profil); status != http.StatusAccepted {
		t.Fatalf("Soll 202, Ist %d: %s", status, text)
	}

	status, saetze := p.warteAufEnde(t)
	if *status.Ende != "incomplete" || status.Diagnose == nil || status.Diagnose.Code != "SPEC-014 LIMIT_REACHED" ||
		status.Reicht == nil || *status.Reicht != passend || status.Erwartet != 120_000 {
		t.Errorf("Status: Ist %+v mit Diagnose %+v", status, status.Diagnose)
	}

	if len(saetze) != passend+1 {
		t.Errorf("Soll %d Messungen und einen Abschluss, Ist %d Datensätze", passend, len(saetze))
	}

	p.beende(t)
}

// TestFullLesefehler kürzt die Datei, während das Programm sie misst.
func TestFullLesefehler(t *testing.T) {
	t.Parallel()

	p := starteAuftragsprogramm(t)

	if status, text := p.reicheEin(t, 1, stilleDatei(t, 100_000_000), pegelprofil); status != http.StatusAccepted {
		t.Fatalf("Soll 202, Ist %d: %s", status, text)
	}

	pfade, err := filepath.Glob(filepath.Join(serverlaeufe(t, p.ablage)[0], "*"))
	if err != nil {
		t.Fatal(err)
	}

	for _, pfad := range pfade {
		if filepath.Base(pfad) != "besitzmarke" {
			if err := os.Truncate(pfad, 1000); err != nil {
				t.Fatal(err)
			}
		}
	}

	status, _ := p.warteAufEnde(t)
	if *status.Ende != "failed" || status.Diagnose == nil || status.Diagnose.Code != "SPEC-012 INVALID_INPUT" ||
		strings.Contains(status.Diagnose.Message, p.ablage) || status.Frames >= status.Erwartet {
		t.Errorf("Status: Ist %+v mit Diagnose %+v", status, status.Diagnose)
	}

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

	p := starteAuftragsprogramm(t)

	status, text := p.reicheEin(t, 1, stilleDatei(t, 100_000_000), pegelprofil)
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
