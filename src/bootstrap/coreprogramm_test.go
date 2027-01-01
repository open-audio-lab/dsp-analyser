package bootstrap_test

import (
	"bytes"
	"debug/buildinfo"
	"debug/elf"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// TestCoreProgramm baut Core ohne CGO und prüft Ströme und Exitcodes des Programms nach
// SPEC-052 (LH-RB-04).
func TestCoreProgramm(t *testing.T) {
	programm := baue(t, startCore, runtime.GOARCH)
	pruefeOhneCgo(t, programm)

	for _, arch := range []string{"amd64", "arm64"} {
		pruefeOhneBibliotheken(t, baue(t, startCore, arch))
	}

	leser, abgebrochen, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = abgebrochen.Close() }()

	if err := leser.Close(); err != nil {
		t.Fatal(err)
	}

	voll, err := os.OpenFile("/dev/full", os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = voll.Close() }()

	for name, fall := range map[string]struct {
		argumente []string
		ziel      *os.File
		exitcode  int
		aus       string
		diagnose  string
	}{
		"Hilfe":              {[]string{"help"}, nil, 0, "dsp-analyser (Core)", ""},
		"unbekannter Befehl": {[]string{"analyse"}, nil, 2, "", "SPEC-011 INVALID_CONFIG"},
		"Befehl von Full":    {[]string{"web"}, nil, 2, "", `unbekannter Befehl "web"`},
		"kein Befehl":        {nil, nil, 2, "", "Befehl fehlt"},
		"volles Ausgabeziel": {[]string{"help"}, voll, 1, "", "SPEC-015 OUTPUT_FAILED"},
		"abgebrochene Pipe":  {[]string{"help"}, abgebrochen, 1, "", "SPEC-015 OUTPUT_FAILED"},
	} {
		t.Run(name, func(t *testing.T) {
			var aus, diagnose bytes.Buffer

			befehl := exec.CommandContext(t.Context(), programm, fall.argumente...)
			befehl.Stdout, befehl.Stderr = &aus, &diagnose

			if fall.ziel != nil {
				befehl.Stdout = fall.ziel
			}

			var ende *exec.ExitError
			if err := befehl.Run(); err != nil && !errors.As(err, &ende) {
				t.Fatal(err)
			}

			if ist := befehl.ProcessState.ExitCode(); ist != fall.exitcode {
				t.Errorf("Exitcode: Soll %d, Ist %d", fall.exitcode, ist)
			}

			for _, s := range []struct{ name, soll, ist string }{
				{"Ausgabe", fall.aus, aus.String()},
				{"Diagnose", fall.diagnose, diagnose.String()},
			} {
				if s.soll == "" && s.ist != "" || !strings.Contains(s.ist, s.soll) {
					t.Errorf("%s: Soll %q, Ist %q", s.name, s.soll, s.ist)
				}
			}
		})
	}
}

func baue(t *testing.T, start, arch string, umgebung ...string) string {
	t.Helper()

	programm := filepath.Join(t.TempDir(), "dsp-analyser")
	bau := exec.CommandContext(t.Context(), "go", "build", "-o", programm, start)
	bau.Dir = "../.."
	bau.Env = append(goUmgebung("CGO_ENABLED=0", "GOOS=linux", "GOARCH="+arch), umgebung...)

	if text, err := bau.CombinedOutput(); err != nil {
		t.Fatalf("Bau für %s gescheitert: %v\n%s", arch, err, text)
	}

	return programm
}

// pruefeOhneBibliotheken verlangt ein Programm ohne dynamisch geladene Bibliotheken.
func pruefeOhneBibliotheken(t *testing.T, programm string) {
	t.Helper()

	datei, err := elf.Open(programm)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = datei.Close() }()

	namen, err := datei.ImportedLibraries()
	if err != nil {
		t.Fatal(err)
	}

	if len(namen) > 0 {
		t.Errorf("%s lädt native Bibliotheken: %v", datei.Machine, namen)
	}
}

func pruefeOhneCgo(t *testing.T, programm string) {
	t.Helper()

	angaben, err := buildinfo.ReadFile(programm)
	if err != nil {
		t.Fatal(err)
	}

	for _, e := range angaben.Settings {
		if e.Key == "CGO_ENABLED" && e.Value == "0" {
			return
		}
	}

	t.Error("Programm ist nicht mit CGO_ENABLED=0 gebaut")
}
