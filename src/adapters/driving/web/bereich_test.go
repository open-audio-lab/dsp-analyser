package web_test

import (
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/adapters/driving/web"
)

const marke = "dsp-analyser Auftragsbereich 1\n"

// neuerOrt ist ein Auftragsbereich, den erst der Zugang anlegt. TempDir selbst ist je nach umask für
// die Gruppe beschreibbar.
func neuerOrt(t *testing.T) string {
	t.Helper()

	return filepath.Join(t.TempDir(), "dsp-analyser")
}

// kennung liefert eine Kennung in der Form des Programms.
func kennung(zeichen string) string { return strings.Repeat(zeichen, 26) }

// lege legt Dateien mit ihren Verzeichnissen an.
func lege(t *testing.T, ort string, dateien map[string]string) {
	t.Helper()

	for name, inhalt := range dateien {
		pfad := filepath.Join(ort, name)

		if err := os.MkdirAll(filepath.Dir(pfad), 0o700); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(pfad, []byte(inhalt), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func verknuepfe(t *testing.T, ziel, pfad string) {
	t.Helper()

	if err := os.Symlink(ziel, pfad); err != nil {
		t.Fatal(err)
	}
}

// TestAufraeumen startet neben einem laufenden und einem abgestürzten Programm. Nur die Dateien des
// abgestürzten verschwinden (LH-QA-13).
func TestAufraeumen(t *testing.T) {
	ort := neuerOrt(t)
	laufend, abgestuerzt := oeffneBereich(t, ort), oeffneBereich(t, ort)

	var dateien []string

	for _, b := range []web.Bereich{laufend, abgestuerzt} {
		datei, err := b.Empfange(strings.NewReader("Aufnahme"), 100)
		if err != nil {
			t.Fatal(err)
		}

		dateien = append(dateien, datei)
	}

	if err := abgestuerzt.StuerzeAb(); err != nil {
		t.Fatal(err)
	}

	neu := oeffneBereich(t, ort)

	pruefeVerzeichnis(t, ort, laufend.Name(), neu.Name())
	pruefeVerzeichnis(t, filepath.Join(ort, laufend.Name()), "besitzmarke", dateien[0])

	for _, b := range []web.Bereich{laufend, neu} {
		if err := b.Schliesse(); err != nil {
			t.Error(err)
		}
	}

	pruefeVerzeichnis(t, ort)
}

// TestFremdesBleibt legt Einträge an, denen je ein Merkmal aus SPEC-024 fehlt.
func TestFremdesBleibt(t *testing.T) {
	ort, aussen := neuerOrt(t), t.TempDir()
	datei := kennung("A")
	lauf := func(zeichen string) string { return "sitzung-" + kennung(zeichen) }

	lege(t, aussen, map[string]string{"besitzmarke": marke, datei: "fremd", "ziel": "fremd"})
	lege(t, ort, map[string]string{
		datei:                       "ohne Verzeichnis",
		lauf("H"):                   "Datei statt Verzeichnis",
		"notizen/besitzmarke":       marke,
		"notizen/" + datei:          "anderer Name",
		"sitzung-alt/besitzmarke":   marke,
		"sitzung-alt/" + datei:      "kurzer Name",
		lauf("B") + "/" + datei:     "ohne Marke",
		lauf("C") + "/besitzmarke":  marke + "x",
		lauf("C") + "/" + datei:     "andere Marke",
		lauf("D") + "/besitzmarke":  marke,
		lauf("D") + "/notiz.txt":    "anderer Dateiname",
		lauf("E") + "/besitzmarke":  marke,
		lauf("F") + "/" + datei:     "Marke ist Link",
		lauf("I") + "/besitzmarke":  "",
		lauf("I") + "/" + datei:     "leere Marke",
		lauf("K") + "/besitzmarke":  marke,
		lauf("K") + "/" + datei:     "wird entfernt",
		lauf("L") + "/besitzmarke":  marke,
		lauf("L") + "/" + datei:     "wird entfernt",
		lauf("L") + "/ab/notiz.txt": "bleibt",
	})
	verknuepfe(t, filepath.Join(aussen, "ziel"), filepath.Join(ort, lauf("E"), datei))
	verknuepfe(t, filepath.Join(aussen, "besitzmarke"), filepath.Join(ort, lauf("F"), "besitzmarke"))
	verknuepfe(t, aussen, filepath.Join(ort, lauf("G")))

	// Ein Link innerhalb des Bereichs führt auf ein Verzeichnis mit gültiger Marke.
	verknuepfe(t, "notizen", filepath.Join(ort, lauf("M")))

	b := oeffneBereich(t, ort)

	pruefeVerzeichnis(t, ort, b.Name(), datei, "notizen", "sitzung-alt", lauf("B"), lauf("C"), lauf("D"), lauf("E"),
		lauf("F"), lauf("G"), lauf("H"), lauf("I"), lauf("L"), lauf("M"))
	pruefeVerzeichnis(t, aussen, "besitzmarke", datei, "ziel")

	for name, inhalt := range map[string][]string{
		"notizen": {"besitzmarke", datei}, "sitzung-alt": {"besitzmarke", datei},
		lauf("B"): {datei}, lauf("C"): {"besitzmarke", datei}, lauf("D"): {"besitzmarke", "notiz.txt"},
		lauf("E"): {"besitzmarke", datei}, lauf("F"): {"besitzmarke", datei},
		lauf("I"): {"besitzmarke", datei}, lauf("L"): {"besitzmarke", "ab"},
	} {
		pruefeVerzeichnis(t, filepath.Join(ort, name), inhalt...)
	}

	if err := b.Schliesse(); err != nil {
		t.Error(err)
	}
}

// TestGleichzeitigeStarts lässt viele Läufe zugleich aufräumen, anlegen, abstürzen und enden. Kein
// Lauf verliert dabei seine Datei.
func TestGleichzeitigeStarts(t *testing.T) {
	ort := neuerOrt(t)

	var gruppe sync.WaitGroup

	for nummer := range 32 {
		gruppe.Go(func() {
			b, err := web.OeffneBereich(ort)
			if err != nil {
				t.Error(err)

				return
			}

			datei, err := b.Empfange(strings.NewReader("Aufnahme"), 100)
			if err != nil {
				t.Error(err)
			}

			if _, err := os.Stat(filepath.Join(ort, b.Name(), datei)); err != nil {
				t.Errorf("Datei eines laufenden Programms fehlt: %v", err)
			}

			ende := b.Schliesse
			if nummer%2 == 0 {
				ende = b.StuerzeAb
			}

			if err := ende(); err != nil {
				t.Error(err)
			}
		})
	}

	gruppe.Wait()

	if err := oeffneBereich(t, ort).Schliesse(); err != nil {
		t.Error(err)
	}

	pruefeVerzeichnis(t, ort)
}

// TestUngeeigneterOrt prüft, dass der Zugang ohne sicheren Auftragsbereich nicht startet.
func TestUngeeigneterOrt(t *testing.T) {
	mitRechten := func(rechte os.FileMode) string {
		ort := neuerOrt(t)
		if err := errors.Join(os.Mkdir(ort, 0o700), os.Chmod(ort, rechte)); err != nil {
			t.Fatal(err)
		}

		return ort
	}

	gruppe, andere := mitRechten(0o720), mitRechten(0o702)

	datei := filepath.Join(t.TempDir(), "datei")
	lege(t, filepath.Dir(datei), map[string]string{"datei": ""})

	const fremd = "gehört einem anderen Nutzer oder ist für andere beschreibbar"

	for name, fall := range map[string]struct{ ort, grund string }{
		"für die Gruppe beschreibbar": {gruppe, fremd},
		"für andere beschreibbar":     {andere, fremd},
		"fremder Besitzer":            {"/usr", fremd},
		"nicht beschreibbar":          {mitRechten(0o500), "nicht angelegt"},
		"Datei":                       {datei, "nicht angelegt"},
		"ohne Angabe":                 {"", "nicht angelegt"},
	} {
		zugang := web.Zugang{Profile: angebot(nil), Auftragsbereich: fall.ort, Meldungen: io.Discard}

		err := zugang.Betreiben(t.Context(), func(string, string) error {
			return errors.New("bereit aufgerufen")
		})
		if err == nil || !strings.HasPrefix(err.Error(), "lokaler Auftragsbereich ") ||
			!strings.Contains(err.Error(), fall.grund) {
			t.Errorf("%s: Ist %v", name, err)
		}
	}

	pruefeVerzeichnis(t, gruppe)
	pruefeVerzeichnis(t, andere)
}

// TestAufraeumenScheitert nimmt dem verwaisten Verzeichnis die Schreibrechte. Der Zugang meldet das
// und startet.
func TestAufraeumenScheitert(t *testing.T) {
	ort := neuerOrt(t)
	lauf := "sitzung-" + kennung("A")
	verwaist := filepath.Join(ort, lauf)
	lege(t, verwaist, map[string]string{"besitzmarke": marke, kennung("B"): "Aufnahme"})

	if err := os.Chmod(verwaist, 0o500); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = os.Chmod(verwaist, 0o700) })

	var meldungen strings.Builder

	gestartet := errors.New("gestartet")
	zugang := web.Zugang{Profile: angebot(nil), Auftragsbereich: ort, Meldungen: &meldungen}

	if err := zugang.Betreiben(t.Context(), func(string, string) error { return gestartet }); !errors.Is(err, gestartet) {
		t.Errorf("Soll %v, Ist %v", gestartet, err)
	}

	if ist := meldungen.String(); !strings.HasPrefix(ist, "dsp-analyser: SPEC-117 LISTEN_FAILED: verwaistes Verzeichnis "+lauf) {
		t.Errorf("Meldung: Ist %q", ist)
	}

	pruefeVerzeichnis(t, ort, lauf)
}
