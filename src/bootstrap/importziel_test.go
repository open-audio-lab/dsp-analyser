package bootstrap_test

import (
	"fmt"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// ausgenommen nennt die Verzeichnisse, die der Test und a-check nicht lesen. Die Liste
// entspricht exclude in .a-check.yml, dazu kommt die Ablage von git.
var ausgenommen = []string{".git", ".harness", ".tmp", ".claude/worktrees"}

// TestImportziel hält jeden projektinternen Import unter src/. Dort liegt jede Go-Datei
// in einer Schicht, die a-check prüft.
func TestImportziel(t *testing.T) {
	gomod, err := os.ReadFile("../../go.mod")
	if err != nil {
		t.Fatal(err)
	}

	modul := modulpfad(string(gomod))
	if modul == "" {
		t.Fatal("go.mod enthält keine module-Direktive")
	}

	dateien, _ := goDateien(t, "../..")
	for _, pfad := range dateien {
		quelle, err := os.ReadFile(pfad)
		if err != nil {
			t.Fatal(err)
		}

		for _, befund := range importzielBefunde(modul, quelle) {
			t.Errorf("%s:%s", pfad, befund)
		}
	}
}

// TestKeineVerweiseUnterSrc weist symbolische Links unter src/ ab. Go folgt ihnen beim
// Import, a-check liest ihr Ziel nicht.
func TestKeineVerweiseUnterSrc(t *testing.T) {
	_, verweise := goDateien(t, "../..")
	for _, pfad := range verweise {
		t.Errorf("%s: symbolischer Link unter src/", pfad)
	}
}

func TestDateiauswahl(t *testing.T) {
	wurzel := t.TempDir()

	for _, pfad := range []string{
		"a.go",
		"src/m/b.go",
		"src/m/.xy/c.go",
		"src/m/_xy/d.go",
		"src/m/testdata/e.go",
		"src/.harness/f.go",
		".claude/g.go",
		".harness/x.go",
		".tmp/x.go",
		".claude/worktrees/x/x.go",
		"src/m/text.txt",
	} {
		ziel := filepath.Join(wurzel, pfad)
		if err := os.MkdirAll(filepath.Dir(ziel), 0o755); err != nil {
			t.Fatal(err)
		}

		if err := os.WriteFile(ziel, []byte("package x\n"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	for _, pfad := range []string{"src/link", "link"} {
		if err := os.Symlink(filepath.Join(wurzel, ".tmp"), filepath.Join(wurzel, pfad)); err != nil {
			t.Fatal(err)
		}
	}

	dateien, verweise := goDateien(t, wurzel)

	soll := []string{
		".claude/g.go", "a.go", "src/.harness/f.go", "src/m/.xy/c.go",
		"src/m/_xy/d.go", "src/m/b.go", "src/m/testdata/e.go",
	}
	if ist := relativ(t, wurzel, dateien); !slices.Equal(ist, soll) {
		t.Errorf("Dateien: Soll %v, Ist %v", soll, ist)
	}

	if ist := relativ(t, wurzel, verweise); !slices.Equal(ist, []string{"src/link"}) {
		t.Errorf("Verweise: Ist %v", ist)
	}
}

func TestImportzielBefunde(t *testing.T) {
	for pfad, befund := range map[string]bool{
		"os":                         false,
		"example.org/ab/c":           false,
		"example.org/a/src/m":        false,
		"example.org/a":              true,
		"example.org/a/src":          true,
		"example.org/a/srcx/m":       true,
		"example.org/a/.harness/lib": true,
		"example.org/a/werkzeug":     true,
		"./m":                        true,
		"../m":                       true,
	} {
		t.Run(pfad, func(t *testing.T) {
			quelle := fmt.Sprintf("package a\n\nimport %q\n", pfad)
			if ist := len(importzielBefunde("example.org/a", []byte(quelle))) > 0; ist != befund {
				t.Errorf("Befund: Soll %t, Ist %t", befund, ist)
			}
		})
	}
}

// goDateien liefert alle Go-Dateien unter wurzel außerhalb der ausgenommenen
// Verzeichnisse und alle symbolischen Links unter src/, beide in der Reihenfolge des
// Verzeichnislaufs.
func goDateien(t *testing.T, wurzel string) (dateien, verweise []string) {
	t.Helper()

	err := filepath.WalkDir(wurzel, func(pfad string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		rel, err := filepath.Rel(wurzel, pfad)
		if err != nil {
			return err
		}

		rel = filepath.ToSlash(rel)

		switch {
		case d.IsDir() && slices.Contains(ausgenommen, rel):
			return filepath.SkipDir
		case d.Type()&fs.ModeSymlink != 0:
			if rel == "src" || strings.HasPrefix(rel, "src/") {
				verweise = append(verweise, pfad)
			}
		case !d.IsDir() && filepath.Ext(rel) == ".go":
			dateien = append(dateien, pfad)
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	return dateien, verweise
}

// importzielBefunde meldet relative Importe und Importe des Moduls außerhalb von src/.
func importzielBefunde(modul string, quelle []byte) []string {
	fset := token.NewFileSet()

	datei, err := parser.ParseFile(fset, "", quelle, parser.ImportsOnly)
	if err != nil {
		return []string{fmt.Sprintf("0: nicht lesbar: %v", err)}
	}

	var befunde []string

	for _, eintrag := range datei.Imports {
		pfad, err := strconv.Unquote(eintrag.Path.Value)
		if err != nil {
			pfad = eintrag.Path.Value
		}

		intern := pfad == modul || strings.HasPrefix(pfad, modul+"/")
		if strings.HasPrefix(pfad, ".") || intern && !strings.HasPrefix(pfad, modul+"/src/") {
			zeile := fset.PositionFor(eintrag.Pos(), false).Line
			befunde = append(befunde, fmt.Sprintf("%d: Import außerhalb von src/: %s", zeile, pfad))
		}
	}

	return befunde
}

// modulpfad liefert den Pfad aus der Zeile `module <pfad>` oder eine leere Zeichenkette.
func modulpfad(gomod string) string {
	for zeile := range strings.Lines(gomod) {
		felder := strings.Fields(zeile)
		if len(felder) == 2 && felder[0] == "module" {
			return felder[1]
		}
	}

	return ""
}

func relativ(t *testing.T, wurzel string, pfade []string) []string {
	t.Helper()

	var ergebnis []string

	for _, pfad := range pfade {
		rel, err := filepath.Rel(wurzel, pfad)
		if err != nil {
			t.Fatal(err)
		}

		ergebnis = append(ergebnis, filepath.ToSlash(rel))
	}

	return ergebnis
}
