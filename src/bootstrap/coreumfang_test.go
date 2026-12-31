package bootstrap_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
)

const startCore = "./src/bootstrap/core/cmd/dsp-analyser"

// lauf ist eine Auswertung des Importgraphen. Mit CGO werden Dateien sichtbar, die Go sonst
// übergeht.
type lauf struct {
	arch string
	cgo  string
}

func laeufe() []lauf {
	return []lauf{{"amd64", "0"}, {"amd64", "1"}, {"arm64", "0"}, {"arm64", "1"}}
}

// paket enthält die verwendeten Felder von `go list -json`.
type paket struct {
	ImportPath string
	Dir        string
	Standard   bool
	Imports    []string
	ImportMap  map[string]string
	GoFiles    []string
	Module     *struct {
		Path    string
		Replace *struct{ Path string }
	}

	CgoFiles, CFiles, CXXFiles, MFiles, FFiles, SwigFiles, SwigCXXFiles, SysoFiles []string

	// SFiles enthält Assembler. Die Prüfung von Core wertet ihn nicht, die des Kerns schon.
	SFiles []string
}

func (p paket) nativ() []string {
	return slices.Concat(p.CgoFiles, p.CFiles, p.CXXFiles, p.MFiles, p.FFiles, p.SwigFiles, p.SwigCXXFiles, p.SysoFiles)
}

// TestCoreUmfang hält das Startprogramm von Core gegen die Erlaubnisliste und die verbotenen
// Prozessstarts (LH-RB-04, ADR-0002). Ein Eintrag, den Core nicht erreicht, ist ein Befund.
func TestCoreUmfang(t *testing.T) {
	gomod, err := os.ReadFile("../../go.mod")
	if err != nil {
		t.Fatal(err)
	}

	text, err := os.ReadFile("core/erlaubnisliste.txt")
	if err != nil {
		t.Fatal(err)
	}

	erlaubt, err := erlaubnisliste(string(text))
	if err != nil {
		t.Fatal(err)
	}

	var (
		schloss  sync.Mutex
		erreicht = map[string]bool{}
	)

	t.Run("Laeufe", func(t *testing.T) {
		for _, l := range laeufe() {
			t.Run(l.arch+" CGO "+l.cgo, func(t *testing.T) {
				t.Parallel()

				p := neuePruefung(modulpfad(string(gomod)), l)
				graph := importgraph(t, "../..", l, startCore)

				for _, befund := range p.befunde(graph, erlaubt) {
					t.Error(befund)
				}

				schloss.Lock()
				defer schloss.Unlock()

				for _, k := range p.kennungen(graph) {
					erreicht[k] = true
				}
			})
		}
	})

	for _, eintrag := range unerreicht(erlaubt, erreicht) {
		t.Errorf("Erlaubnisliste: %q erreicht Core nicht", eintrag)
	}
}

func unerreicht(erlaubt []string, erreicht map[string]bool) []string {
	return slices.DeleteFunc(slices.Clone(erlaubt), func(e string) bool { return erreicht[e] })
}

// TestStartprogrammCore verlangt, dass das Startprogramm nur seine Verdrahtung importiert.
func TestStartprogrammCore(t *testing.T) {
	for _, l := range laeufe() {
		graph := importgraph(t, "../..", l, startCore)
		start := graph[len(graph)-1]
		standard := map[string]bool{}

		for _, p := range graph {
			standard[p.ImportPath] = p.Standard
		}

		eigene := slices.DeleteFunc(slices.Clone(start.Imports), func(i string) bool { return standard[i] })
		soll := []string{start.Module.Path + "/src/bootstrap/core"}

		if !slices.Equal(eigene, soll) {
			t.Errorf("%s CGO %s: Importe von %s: Soll %v, Ist %v", l.arch, l.cgo, start.ImportPath, soll, eigene)
		}
	}
}

// goUmgebung setzt Schalter, Arbeitsbereich und Prozessorstufen fest, unabhängig von den Werten
// des Aufrufers. Dieselben Werte setzt tools/harness/core-check.sh.
func goUmgebung(werte ...string) []string {
	return slices.Concat(os.Environ(), []string{
		"GOENV=off", "GOFLAGS=-buildvcs=false", "GOWORK=off", "GOEXPERIMENT=", "GOAMD64=v1", "GOARM64=v8.0",
	}, werte)
}

// importgraph liefert alle Pakete, die ziel unter wurzel erreicht. Jedes Paket steht hinter seinen
// Importen, ein einzelnes Ziel am Ende.
func importgraph(t *testing.T, wurzel string, l lauf, ziel string) []paket {
	t.Helper()

	befehl := exec.CommandContext(t.Context(), "go", "list", "-deps", "-json", ziel)
	befehl.Dir = wurzel
	befehl.Env = goUmgebung("GOOS=linux", "GOARCH="+l.arch, "CGO_ENABLED="+l.cgo)

	var diagnose bytes.Buffer

	befehl.Stderr = &diagnose

	ausgabe, err := befehl.Output()
	if err != nil {
		t.Fatalf("Importgraph nicht lesbar: %v\n%s", err, diagnose.String())
	}

	var graph []paket

	for leser := json.NewDecoder(bytes.NewReader(ausgabe)); ; {
		var p paket

		err := leser.Decode(&p)
		if errors.Is(err, io.EOF) {
			break
		}

		if err != nil {
			t.Fatal(err)
		}

		graph = append(graph, p)
	}

	if len(graph) == 0 {
		t.Fatal("Importgraph ist leer")
	}

	return graph
}

// erlaubnisliste liest die Zeilen `adapter <Verzeichnis>` und `modul <Pfad>`.
func erlaubnisliste(text string) ([]string, error) {
	var eintraege []string

	for zeile := range strings.Lines(text) {
		zeile = strings.TrimSuffix(zeile, "\n")
		if zeile == "" || strings.HasPrefix(zeile, "#") {
			continue
		}

		art, ziel, _ := strings.Cut(zeile, " ")
		if art != "adapter" && art != "modul" || ziel == "" || strings.ContainsAny(ziel, " \t\r*") {
			return nil, fmt.Errorf("Erlaubnisliste: unzulässige Zeile %q", zeile)
		}

		eintraege = append(eintraege, zeile)
	}

	return eintraege, nil
}

// pruefung wertet Graphen eines Laufs aus. Typen der Standardbibliothek bleiben zwischen
// zwei Graphen erhalten.
type pruefung struct {
	modul    string
	groessen types.Sizes
	dateien  *token.FileSet
	standard map[string]*types.Package
}

func neuePruefung(modul string, l lauf) *pruefung {
	return &pruefung{modul, types.SizesFor("gc", l.arch), token.NewFileSet(), map[string]*types.Package{}}
}

// kennungen nennt Adapter und fremde Module des Graphen in der Form der Erlaubnisliste.
func (p *pruefung) kennungen(graph []paket) []string {
	var liste []string

	for _, q := range graph {
		if k := p.kennung(q); k != "" && !slices.Contains(liste, k) {
			liste = append(liste, k)
		}
	}

	return liste
}

func (p *pruefung) kennung(q paket) string {
	switch pfad, eigen := p.verzeichnis(q); {
	case q.Standard:
		return ""
	case q.Module == nil:
		return "modul unbekannt"
	case !eigen:
		return "modul " + q.Module.Path
	case strings.HasPrefix(pfad+"/", "src/adapters/"):
		return "adapter " + pfad
	default:
		return ""
	}
}

// verzeichnis liefert das Verzeichnis eines Pakets im Repo und ob es zum eigenen Modul gehört.
func (p *pruefung) verzeichnis(q paket) (string, bool) {
	if q.Module == nil || q.Module.Path != p.modul {
		return "", false
	}

	return strings.TrimPrefix(q.ImportPath, p.modul+"/"), true
}

func (p *pruefung) befunde(graph []paket, erlaubt []string) []string {
	var befunde []string

	for _, k := range p.kennungen(graph) {
		if !slices.Contains(erlaubt, k) {
			befunde = append(befunde, k+" steht nicht in der Erlaubnisliste")
		}
	}

	for _, q := range graph {
		if prozesspaket(q.ImportPath) {
			befunde = append(befunde, q.ImportPath+" ist erreichbar, importiert von "+strings.Join(importeure(graph, q), ", "))
		}

		if q.Standard {
			continue
		}

		if pfad, eigen := p.verzeichnis(q); eigen && strings.HasPrefix(pfad+"/", "src/bootstrap/") &&
			pfad != "src/bootstrap/core" && "./"+pfad != startCore {
			befunde = append(befunde, pfad+" gehört nicht zur Verdrahtung von Core")
		}

		if q.Module != nil && q.Module.Replace != nil {
			befunde = append(befunde, q.ImportPath+" stammt aus einem ersetzten Modul")
		}

		if n := q.nativ(); len(n) > 0 {
			befunde = append(befunde, fmt.Sprintf("%s enthält native Dateien: %v", q.ImportPath, n))
		}
	}

	return append(befunde, p.typbefunde(graph, fremdcode)...)
}

func importeure(graph []paket, ziel paket) []string {
	var liste []string

	for _, q := range graph {
		if slices.Contains(q.Imports, ziel.ImportPath) {
			liste = append(liste, q.ImportPath)
		}
	}

	return liste
}

func prozesspaket(pfad string) bool { return pfad == "os/exec" || pfad == "plugin" }

func prozessstart(o types.Object) bool {
	if o.Pkg() == nil || o.Parent() != o.Pkg().Scope() {
		return false
	}

	return slices.Contains([]string{
		"os.StartProcess", "syscall.StartProcess", "syscall.ForkExec", "syscall.Exec",
	}, o.Pkg().Path()+"."+o.Name())
}

// quelltext ist ein Paket mit seinen Typen.
type quelltext struct {
	verzeichnis string
	dateien     []*ast.File
	info        *types.Info
}

// melder nimmt einen Befund mit seinem Ort entgegen.
type melder func(ort token.Pos, text string)

// typbefunde ermittelt die Typen jedes Pakets und wendet regel auf die Pakete außerhalb der
// Standardbibliothek an. Ein Paket, dessen Typen sich nicht vollständig bestimmen lassen, ist ein
// Befund.
func (p *pruefung) typbefunde(graph []paket, regel func(quelltext, melder)) []string {
	var befunde []string

	bekannt := map[string]*types.Package{}

	for _, q := range graph {
		if fertig := p.standard[q.ImportPath]; q.Standard && fertig != nil {
			bekannt[q.ImportPath] = fertig

			continue
		}

		ergebnis, neue := p.pruefePaket(q, bekannt, regel)
		bekannt[q.ImportPath] = ergebnis
		befunde = append(befunde, neue...)

		if q.Standard {
			p.standard[q.ImportPath] = ergebnis
		}
	}

	return befunde
}

func (p *pruefung) pruefePaket(
	q paket, bekannt map[string]*types.Package, regel func(quelltext, melder),
) (*types.Package, []string) {
	if q.ImportPath == "unsafe" {
		return types.Unsafe, nil
	}

	var (
		befunde []string
		dateien []*ast.File
	)

	melde := func(ort token.Pos, text string) {
		befunde = append(befunde, fmt.Sprintf("%s: %s", p.dateien.Position(ort), text))
	}

	for _, name := range slices.Concat(q.GoFiles, q.CgoFiles) {
		datei, err := parser.ParseFile(p.dateien, filepath.Join(q.Dir, name), nil, parser.ParseComments|parser.SkipObjectResolution)
		if err != nil {
			return nil, []string{fmt.Sprintf("%s nicht lesbar: %v", q.ImportPath, err)}
		}

		dateien = append(dateien, datei)
	}

	info := &types.Info{}
	if !q.Standard {
		info = &types.Info{
			Uses: map[*ast.Ident]types.Object{}, Defs: map[*ast.Ident]types.Object{},
			Implicits: map[ast.Node]types.Object{}, Instances: map[*ast.Ident]types.Instance{},
			Types: map[ast.Expr]types.TypeAndValue{},
		}
	}

	einstellung := types.Config{
		Importer:         importe{q.ImportMap, bekannt},
		Sizes:            p.groessen,
		FakeImportC:      true,
		IgnoreFuncBodies: q.Standard,
		Error:            func(err error) { befunde = append(befunde, "Typen unvollständig: "+err.Error()) },
	}

	// Jeden Fehler meldet die Funktion Error oben.
	ergebnis, _ := einstellung.Check(q.ImportPath, p.dateien, dateien, info)

	if q.Standard {
		return ergebnis, befunde
	}

	verzeichnis, _ := p.verzeichnis(q)
	regel(quelltext{verzeichnis, dateien, info}, melde)

	return ergebnis, befunde
}

// fremdcode meldet Prozessstarts und Direktiven, die fremden Code binden.
func fremdcode(q quelltext, melde melder) {
	for name, objekt := range q.info.Uses {
		if prozessstart(objekt) {
			melde(name.Pos(), "verwendet "+objekt.Pkg().Path()+"."+objekt.Name())
		}
	}

	for _, datei := range q.dateien {
		for _, gruppe := range datei.Comments {
			for _, k := range gruppe.List {
				if strings.HasPrefix(k.Text, "//go:linkname") || strings.HasPrefix(k.Text, "//go:cgo_") {
					melde(k.Pos(), "bindet fremden Code über "+k.Text)
				}
			}
		}
	}
}

// importe löst Importpfade gegen die schon geprüften Pakete auf.
type importe struct {
	umleitung map[string]string
	bekannt   map[string]*types.Package
}

func (i importe) Import(pfad string) (*types.Package, error) {
	if ziel, ok := i.umleitung[pfad]; ok {
		pfad = ziel
	}

	if p := i.bekannt[pfad]; p != nil {
		return p, nil
	}

	return nil, fmt.Errorf("%s fehlt im Importgraphen", pfad)
}
