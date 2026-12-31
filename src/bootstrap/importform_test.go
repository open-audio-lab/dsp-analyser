package bootstrap_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// Zulässige ganze Zeilen nach ADR-0001. In dieser Form erkennt a-check jeden Import.
const (
	kommentar = `[ \t]*(//[^\r]*)?$`
	eintrag   = `(([A-Za-z0-9_]+|\.) )?"[^"\\]+"` + kommentar
)

var (
	paketzeile    = regexp.MustCompile(`^package [^\s/;]+` + kommentar)
	einzelimport  = regexp.MustCompile(`^import ` + eintrag)
	gruppenanfang = regexp.MustCompile(`^import \(` + kommentar)
	gruppenzeile  = regexp.MustCompile(`^[ \t]*(` + eintrag + `|` + kommentar + `)`)
	gruppenende   = regexp.MustCompile(`^\)` + kommentar)
)

// TestImportform prüft jede Go-Datei des Repos. Verzeichnisse mit führendem Punkt
// tragen Ablagen der Werkzeuge und bleiben außen vor.
func TestImportform(t *testing.T) {
	dateien := 0

	err := filepath.WalkDir("../..", func(pfad string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}

		if d.IsDir() {
			if len(d.Name()) > 2 && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}

			return nil
		}

		if filepath.Ext(pfad) != ".go" {
			return nil
		}

		dateien++

		quelle, err := os.ReadFile(pfad)
		if err != nil {
			return err
		}

		for _, befund := range importformBefunde(quelle) {
			t.Errorf("%s:%s", pfad, befund)
		}

		return nil
	})
	if err != nil {
		t.Fatal(err)
	}

	if dateien == 0 {
		t.Fatal("keine Go-Datei gefunden")
	}
}

func TestImportformZulaessig(t *testing.T) {
	for name, quelle := range map[string]string{
		"ohne Import":            "package a\n",
		"einzeln":                "package a\n\nimport \"x/y\"\n",
		"einzeln mit Alias":      "package a\n\nimport b_1 \"x/y\"\n",
		"einzeln mit Punkt":      "package a\n\nimport . \"x/y\"\n",
		"Kommentar am Ende":      "package a // k\n\nimport \"x/y\" // k\n",
		"Gruppe":                 "package a\n\nimport (\n\t\"x/y\"\n\n\t// k\n\tb \"x/z\" // k\n)\n",
		"Gruppe ohne Einrückung": "package a\n\nimport (\n\"x/y\"\n)\n",
		"zwei Anweisungen":       "package a\n\nimport \"x/y\"\nimport \"x/z\"\n",
		"Import nur als Text":    "package a\n\n// import `x/y`\n\nconst b = \"import `x/y`\"\n",
	} {
		t.Run(name, func(t *testing.T) {
			if befunde := importformBefunde([]byte(quelle)); len(befunde) > 0 {
				t.Errorf("unerwarteter Befund: %v", befunde)
			}
		})
	}
}

func TestImportformAbgewiesen(t *testing.T) {
	for name, quelle := range map[string]string{
		"Backticks":                 "package a\n\nimport `x/y`\n",
		"Backticks in Gruppe":       "package a\n\nimport (\n\t`x/y`\n)\n",
		"einzeilige Gruppe":         "package a\n\nimport (\"x/y\")\n",
		"hinter der Paketzeile":     "package a; import \"x/y\"\n",
		"zwei Importe je Zeile":     "package a\n\nimport \"x/y\"; import \"x/z\"\n",
		"zwei Einträge je Zeile":    "package a\n\nimport (\n\t\"x/y\"; \"x/z\"\n)\n",
		"Alias mit Umlaut":          "package a\n\nimport größe \"x/y\"\n",
		"kein Leerraum vor Pfad":    "package a\n\nimport\"x/y\"\n",
		"kein Leerraum nach Alias":  "package a\n\nimport b\"x/y\"\n",
		"kein Leerraum vor Klammer": "package a\n\nimport(\n\t\"x/y\"\n)\n",
		"zwei Leerzeichen":          "package a\n\nimport  \"x/y\"\n",
		"Tabulator":                 "package a\n\nimport\t\"x/y\"\n",
		"Zeilenumbruch":             "package a\n\nimport\n\"x/y\"\n",
		"eingerückt":                "package a\n\n\timport \"x/y\"\n",
		"Klammer eingerückt":        "package a\n\nimport (\n\t\"x/y\"\n\t)\n",
		"Klammer hinter Eintrag":    "package a\n\nimport (\n\t\"x/y\")\n",
		"Blockkommentar":            "package a\n\nimport /* k */ \"x/y\"\n",
		"Blockkommentar in Gruppe":  "package a\n\nimport (\n/*\n)\n*/\n\t\"x/y\"\n)\n",
		"Blockkommentar davor":      "package a\n\n/* k */ import \"x/y\"\n",
		"Escape im Pfad":            "package a\n\nimport \"x/\\x79\"\n",
		"Wagenrücklauf":             "package a\n\nimport \"x/y\"\r\n",
		"Paketname in neuer Zeile":  "package\na\n\nimport \"x/y\"\n",
		"kein gültiges Go":          "package a\n\nimport x/y\n",
		"Alias an import geklebt":   "package a\n\nimportb\"x/y\"\n",
		"nach anderer Deklaration":  "package a\n\nvar b int\n\nimport \"x/y\"\n",
	} {
		t.Run(name, func(t *testing.T) {
			if len(importformBefunde([]byte(quelle))) == 0 {
				t.Error("kein Befund")
			}
		})
	}
}

// importformBefunde liefert je unzulässiger Zeile einen Befund in der Form
// `<zeile>: <text>`. Gelesen wird die ganze Datei, weil der Parser ungültigen Text hinter
// der Paketzeile sonst nicht meldet. Eine Datei, die er ablehnt, ist ein Befund.
func importformBefunde(quelle []byte) []string {
	fset := token.NewFileSet()

	datei, err := parser.ParseFile(fset, "", quelle, parser.SkipObjectResolution)
	if err != nil {
		return []string{fmt.Sprintf("0: nicht lesbar: %v", err)}
	}

	zeilen := strings.Split(string(quelle), "\n")
	nummer := func(p token.Pos) int { return fset.PositionFor(p, false).Line }

	var befunde []string

	pruefe := func(nr int, form *regexp.Regexp) {
		if text := zeilen[nr-1]; !form.MatchString(text) {
			befunde = append(befunde, fmt.Sprintf("%d: unzulässige Importform: %q", nr, text))
		}
	}

	pruefe(nummer(datei.Package), paketzeile)

	for _, d := range datei.Decls {
		block, ok := d.(*ast.GenDecl)
		if !ok || block.Tok != token.IMPORT {
			continue
		}

		anfang, ende := nummer(block.Pos()), nummer(block.End()-1)
		if !block.Lparen.IsValid() {
			for nr := anfang; nr <= ende; nr++ {
				pruefe(nr, einzelimport)
			}

			continue
		}

		pruefe(anfang, gruppenanfang)

		for nr := anfang + 1; nr < ende; nr++ {
			pruefe(nr, gruppenzeile)
		}

		pruefe(ende, gruppenende)
	}

	return befunde
}
