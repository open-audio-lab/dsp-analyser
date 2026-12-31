package bootstrap_test

import (
	"maps"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
)

const probenmodul = "example.org/probe"

// TestCoreGegenproben legt je Fall ein kleines Modul mit dem Aufbau von Core an und erwartet
// den genannten Befund in mindestens einem Lauf, bei leerem Soll in keinem.
func TestCoreGegenproben(t *testing.T) {
	const (
		modell = "src/hexagon/model/m.go"
		fremd  = "vendor/example.org/fremd/f.go"
	)

	nutzt := func(importe, rumpf string) string {
		return "package model\n\n" + importe + "\n\nfunc F() {\n" + rumpf + "\n}\n"
	}
	fremdesModul := map[string]string{
		"go.mod":             "module " + probenmodul + "\n\ngo 1.27\n\nrequire example.org/fremd v1.0.0\n",
		"vendor/modules.txt": "# example.org/fremd v1.0.0\n## explicit; go 1.27\nexample.org/fremd\n",
		modell:               nutzt(`import "example.org/fremd"`, "fremd.F()"),
		fremd:                "package fremd\n\nfunc F() {}\n",
	}

	mit := func(a map[string]string, pfad, text string) map[string]string {
		b := maps.Clone(a)
		b[pfad] = text

		return b
	}

	// Je Fall liegen die Typen der Standardbibliothek für vier Läufe im Speicher.
	plaetze := make(chan struct{}, 4)

	for name, fall := range map[string]struct {
		dateien map[string]string
		erlaubt []string
		soll    string
	}{
		"sauber": {},
		"eigene Methode StartProcess": {dateien: map[string]string{
			modell: "package model\n\ntype T struct{}\n\nfunc (T) StartProcess() {}\n\nfunc F() { T{}.StartProcess() }\n",
		}},
		"os/exec": {
			dateien: map[string]string{modell: nutzt(`import "os/exec"`, `_ = exec.Command("x")`)},
			soll:    "os/exec ist erreichbar, importiert von example.org/probe/src/hexagon/model",
		},
		"os/exec über Standardpaket": {
			dateien: map[string]string{modell: nutzt(`import "net/http/cgi"`, `_ = cgi.Handler{}`)},
			soll:    "os/exec ist erreichbar, importiert von net/http/cgi",
		},
		"plugin": {
			dateien: map[string]string{modell: nutzt(`import "plugin"`, `_, _ = plugin.Open("x")`)},
			soll:    "plugin ist erreichbar",
		},
		"os.StartProcess": {
			dateien: map[string]string{modell: nutzt(`import "os"`, `_, _ = os.StartProcess("x", nil, nil)`)},
			soll:    "m.go:6:11: verwendet os.StartProcess",
		},
		"umbenannter Import": {
			dateien: map[string]string{modell: nutzt(`import o "os"`, `_, _ = o.StartProcess("x", nil, nil)`)},
			soll:    "verwendet os.StartProcess",
		},
		"Punktimport": {
			dateien: map[string]string{modell: nutzt(`import . "os"`, `_, _ = StartProcess("x", nil, nil)`)},
			soll:    "verwendet os.StartProcess",
		},
		"Funktionswert": {
			dateien: map[string]string{modell: nutzt(`import "os"`, "f := os.StartProcess\n_ = f")},
			soll:    "verwendet os.StartProcess",
		},
		"syscall.StartProcess": {
			dateien: map[string]string{modell: nutzt(`import "syscall"`, `_, _, _ = syscall.StartProcess("x", nil, nil)`)},
			soll:    "verwendet syscall.StartProcess",
		},
		"syscall.ForkExec": {
			dateien: map[string]string{modell: nutzt(`import "syscall"`, `_, _ = syscall.ForkExec("x", nil, nil)`)},
			soll:    "verwendet syscall.ForkExec",
		},
		"syscall.Exec": {
			dateien: map[string]string{modell: nutzt(`import "syscall"`, `_ = syscall.Exec("x", nil, nil)`)},
			soll:    "verwendet syscall.Exec",
		},
		"go:linkname": {
			dateien: map[string]string{modell: "package model\n\nimport _ \"unsafe\"\n\n" +
				"//go:linkname start os.StartProcess\nfunc start()\n\nfunc F() { start() }\n"},
			soll: "bindet fremden Code über //go:linkname",
		},
		"cgo-Direktive ohne CGO": {
			dateien: map[string]string{modell: "package model\n\n//go:cgo_import_dynamic _ _ \"libm.so.6\"\n\nfunc F() {}\n"},
			soll:    "bindet fremden Code über //go:cgo_import_dynamic",
		},
		"Typfehler": {
			dateien: map[string]string{modell: nutzt("", `var x int = "a"; _ = x`)},
			soll:    "Typen unvollständig",
		},
		"C-Quelle": {
			dateien: map[string]string{
				"src/hexagon/model/c.go": "package model\n\nimport \"C\"\n",
				"src/hexagon/model/x.c":  "",
			},
			soll: "enthält native Dateien: [c.go x.c]",
		},
		"weiteres Paket der Verdrahtung": {
			dateien: map[string]string{
				"src/bootstrap/core/core.go":   "package core\n\nimport \"example.org/probe/src/bootstrap/core/netz\"\n\nfunc F() { netz.F() }\n",
				"src/bootstrap/core/netz/n.go": "package netz\n\nfunc F() {}\n",
			},
			soll: "src/bootstrap/core/netz gehört nicht zur Verdrahtung von Core",
		},
		"nur arm64": {
			dateien: map[string]string{
				modell:                         "package model\n\nfunc F() {}\n",
				"src/hexagon/model/x_arm64.go": strings.Replace(nutzt(`import "syscall"`, `_ = syscall.Exec("x", nil, nil)`), "func F", "func G", 1),
			},
			soll: "verwendet syscall.Exec",
		},
		"nur mit CGO": {
			dateien: map[string]string{
				modell:                   "package model\n\nfunc F() {}\n",
				"src/hexagon/model/x.go": "//go:build cgo\n\n" + strings.Replace(nutzt(`import "syscall"`, `_ = syscall.Exec("x", nil, nil)`), "func F", "func G", 1),
			},
			soll: "verwendet syscall.Exec",
		},
		"CGO-Datei": {
			dateien: map[string]string{
				modell:                   "package model\n\nfunc F() {}\n",
				"src/hexagon/model/c.go": "package model\n\nimport \"C\"\n",
			},
			soll: "enthält native Dateien: [c.go]",
		},
		"syso-Datei": {
			dateien: map[string]string{"src/hexagon/model/x_linux_amd64.syso": ""},
			soll:    "enthält native Dateien: [x_linux_amd64.syso]",
		},
		"Adapter ohne Eintrag": {
			dateien: map[string]string{
				"src/bootstrap/core/core.go": "package core\n\nimport \"example.org/probe/src/adapters/driven/x\"\n\nfunc F() { x.F() }\n",
				"src/adapters/driven/x/x.go": "package x\n\nfunc F() {}\n",
			},
			soll: "adapter src/adapters/driven/x steht nicht in der Erlaubnisliste",
		},
		"Adapter mit Eintrag": {
			dateien: map[string]string{
				"src/bootstrap/core/core.go": "package core\n\nimport \"example.org/probe/src/adapters/driven/x\"\n\nfunc F() { x.F() }\n",
				"src/adapters/driven/x/x.go": "package x\n\nfunc F() {}\n",
			},
			erlaubt: []string{"adapter src/adapters/driven/x"},
		},
		"Adapter unter erlaubtem Adapter": {
			dateien: map[string]string{
				"src/bootstrap/core/core.go":   "package core\n\nimport \"example.org/probe/src/adapters/driven/x/y\"\n\nfunc F() { y.F() }\n",
				"src/adapters/driven/x/y/y.go": "package y\n\nfunc F() {}\n",
			},
			erlaubt: []string{"adapter src/adapters/driven/x"},
			soll:    "adapter src/adapters/driven/x/y steht nicht in der Erlaubnisliste",
		},
		"Verdrahtung von Full": {
			dateien: map[string]string{
				"src/bootstrap/core/core.go": "package core\n\nimport \"example.org/probe/src/bootstrap/full\"\n\nfunc F() { full.F() }\n",
				"src/bootstrap/full/f.go":    "package full\n\nfunc F() {}\n",
			},
			soll: "src/bootstrap/full gehört nicht zur Verdrahtung von Core",
		},
		"fremdes Modul ohne Eintrag": {
			dateien: fremdesModul,
			soll:    "modul example.org/fremd steht nicht in der Erlaubnisliste",
		},
		"fremdes Modul mit Eintrag": {
			dateien: fremdesModul,
			erlaubt: []string{"modul example.org/fremd"},
		},
		"Prozessstart im fremden Modul": {
			dateien: mit(fremdesModul, fremd, "package fremd\n\nimport \"syscall\"\n\nfunc F() { _ = syscall.Exec(\"x\", nil, nil) }\n"),
			erlaubt: []string{"modul example.org/fremd"},
			soll:    "verwendet syscall.Exec",
		},
		"ersetztes Modul": {
			dateien: map[string]string{
				"go.mod": "module " + probenmodul + "\n\ngo 1.27\n\nrequire example.org/fremd v1.0.0\n\n" +
					"replace example.org/fremd => ./fremd\n",
				"fremd/go.mod": "module example.org/fremd\n\ngo 1.27\n",
				"fremd/f.go":   "package fremd\n\nfunc F() {}\n",
				modell:         nutzt(`import "example.org/fremd"`, "fremd.F()"),
			},
			erlaubt: []string{"modul example.org/fremd"},
			soll:    "stammt aus einem ersetzten Modul",
		},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			plaetze <- struct{}{}
			defer func() { <-plaetze }()

			wurzel := t.TempDir()
			schreibeProbe(t, wurzel, fall.dateien)

			befunde := alleBefunde(t, wurzel, fall.erlaubt)
			if fall.soll == "" && len(befunde) > 0 {
				t.Errorf("unerwartete Befunde: %q", befunde)
			}

			if !strings.Contains(strings.Join(befunde, "\n"), fall.soll) {
				t.Errorf("Soll %q, Ist %q", fall.soll, befunde)
			}
		})
	}
}

func alleBefunde(t *testing.T, wurzel string, erlaubt []string) []string {
	t.Helper()

	var (
		gruppe  sync.WaitGroup
		schloss sync.Mutex
		alle    []string
	)

	for _, l := range laeufe() {
		graph := importgraph(t, wurzel, l, startCore)

		gruppe.Go(func() {
			befunde := neuePruefung(probenmodul, l).befunde(graph, erlaubt)

			schloss.Lock()
			defer schloss.Unlock()

			alle = append(alle, befunde...)
		})
	}

	gruppe.Wait()

	return alle
}

func schreibeProbe(t *testing.T, wurzel string, dateien map[string]string) {
	t.Helper()

	alle := map[string]string{
		"go.mod":                     "module " + probenmodul + "\n\ngo 1.27\n",
		"src/hexagon/model/m.go":     "package model\n\nfunc F() {}\n",
		"src/bootstrap/core/core.go": "package core\n\nimport \"example.org/probe/src/hexagon/model\"\n\nfunc F() { model.F() }\n",
		"src/bootstrap/core/cmd/dsp-analyser/main.go": "package main\n\nimport \"example.org/probe/src/bootstrap/core\"\n\n" +
			"func main() { core.F() }\n",
	}
	maps.Copy(alle, dateien)

	for pfad, text := range alle {
		ziel := filepath.Join(wurzel, pfad)
		if err := os.MkdirAll(filepath.Dir(ziel), 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(ziel, []byte(text), 0o600); err != nil {
			t.Fatal(err)
		}
	}
}

func TestUnerreicht(t *testing.T) {
	ist := unerreicht([]string{"adapter a", "adapter b"}, map[string]bool{"adapter a": true})
	if strings.Join(ist, ";") != "adapter b" {
		t.Errorf("Ist %q", ist)
	}
}

func TestErlaubnisliste(t *testing.T) {
	ist, err := erlaubnisliste("# Kommentar\n\nadapter src/adapters/x\nmodul example.org/a\n")
	if err != nil || strings.Join(ist, ";") != "adapter src/adapters/x;modul example.org/a" {
		t.Errorf("Ist %q, Fehler %v", ist, err)
	}

	for _, zeile := range []string{"adapter", "adapter ", "paket x", " adapter x", "adapter x y", "modul example.org/*", "modul x\r"} {
		if _, err := erlaubnisliste(zeile + "\n"); err == nil {
			t.Errorf("%q: kein Fehler", zeile)
		}
	}
}
