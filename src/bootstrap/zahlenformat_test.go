package bootstrap_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// Verzeichnisse, an denen die Regeln aus ADR-0003 unterscheiden.
const (
	verzeichnisKern       = "src/hexagon/"
	verzeichnisDienste    = "src/hexagon/services/"
	verzeichnisUmwandlung = "src/hexagon/model/umwandlung"
	blocktyp              = "src/hexagon/model/audio.Block"
)

// blockhalter sind die Dienste, die Blöcke puffern dürfen: ARC-004 und ARC-005.
func blockhalter() []string {
	return []string{"src/hexagon/services/steuerung", "src/hexagon/services/zeit"}
}

// TestZahlenformat hält alle Pakete unter src/hexagon gegen ADR-0003.
func TestZahlenformat(t *testing.T) {
	gomod, err := os.ReadFile("../../go.mod")
	if err != nil {
		t.Fatal(err)
	}

	modul := modulpfad(string(gomod))

	for _, l := range laeufe() {
		t.Run(l.arch+" CGO "+l.cgo, func(t *testing.T) {
			t.Parallel()

			graph := importgraph(t, "../..", l, "./src/hexagon/...")

			for _, pflicht := range []string{verzeichnisUmwandlung, strings.TrimSuffix(blocktyp, ".Block")} {
				if !slices.ContainsFunc(graph, func(q paket) bool { return q.ImportPath == modul+"/"+pflicht }) {
					t.Errorf("%s fehlt im Importgraphen", pflicht)
				}
			}

			for _, befund := range neuePruefung(modul, l).typbefunde(graph, zahlenregeln(modul)) {
				t.Error(befund)
			}
		})
	}
}

// TestZufallsimport weist beide Zufallspakete in jeder Go-Datei ab, auch in Tests. Ein Paket der
// Seed-Ableitung, das math/rand/v2 verwenden darf, besteht nicht.
func TestZufallsimport(t *testing.T) {
	dateien, _ := goDateien(t, "../..")
	for _, pfad := range dateien {
		quelle, err := os.ReadFile(pfad)
		if err != nil {
			t.Fatal(err)
		}

		for _, befund := range zufallsimporte(quelle) {
			t.Errorf("%s: %s", pfad, befund)
		}
	}
}

func zufallsimporte(quelle []byte) []string {
	datei, err := parser.ParseFile(token.NewFileSet(), "", quelle, parser.ImportsOnly)
	if err != nil {
		return []string{"nicht lesbar: " + err.Error()}
	}

	var befunde []string

	for _, eintrag := range datei.Imports {
		pfad, err := strconv.Unquote(eintrag.Path.Value)
		if err != nil || strings.HasPrefix(pfad+"/", "math/rand/") {
			befunde = append(befunde, "importiert "+eintrag.Path.Value)
		}
	}

	return befunde
}

// zahlenregeln liefert die Regeln für Pakete des Moduls. Pakete außerhalb von src/hexagon bleiben
// ohne Befund.
func zahlenregeln(modul string) func(quelltext, melder) {
	return func(q quelltext, melde melder) {
		if !strings.HasPrefix(q.verzeichnis+"/", verzeichnisKern) {
			return
		}

		z := zahlen{modul, q, melde}

		fremdcode(q, melde)
		// Ein Paket der Zerlegung, das die Kernzahl lesen darf, besteht nicht.
		z.verwendungen("runtime", "NumCPU", "GOMAXPROCS")

		if q.verzeichnis == verzeichnisUmwandlung {
			z.zieleDerUmwandlung()
		} else {
			z.rechnungen()
			// Die Funktion liefert Float32 ohne Umwandlung im Quelltext.
			z.verwendungen("math", "Float32frombits")
		}

		if strings.HasPrefix(q.verzeichnis+"/", verzeichnisDienste) {
			z.ausdruecke()

			if !slices.Contains(blockhalter(), q.verzeichnis) {
				z.blockspeicher()
			}
		}
	}
}

type zahlen struct {
	modul string
	quelltext
	melde melder
}

// verwendungen meldet jede Verwendung der genannten Objekte eines Pakets, auch als Funktionswert.
func (z zahlen) verwendungen(paket string, namen ...string) {
	for name, objekt := range z.info.Uses {
		if objekt.Pkg() != nil && objekt.Pkg().Path() == paket && slices.Contains(namen, objekt.Name()) {
			z.melde(name.Pos(), "verwendet "+paket+"."+objekt.Name())
		}
	}
}

// zieleDerUmwandlung hält Float32 aus den Signaturen der Umwandlung heraus. Einziges Ziel in
// Float32 ist der Block.
func (z zahlen) zieleDerUmwandlung() {
	for name, objekt := range z.info.Defs {
		if objekt != nil && objekt.Exported() && z.schmal(objekt.Type()) {
			z.melde(name.Pos(), fmt.Sprintf("Umwandlung bietet %s in Float32 an", name.Name))
		}
	}
}

// rechnungen meldet Rechenoperationen in Float32 und Umwandlungen dorthin.
func (z zahlen) rechnungen() {
	pruefe := func(ort token.Pos, operanden ...ast.Expr) {
		for _, o := range operanden {
			if typ := z.info.TypeOf(o); typ != nil && schmaleZahl(typ) {
				z.melde(ort, "rechnet in "+typ.String())

				return
			}
		}
	}

	for _, datei := range z.dateien {
		ast.Inspect(datei, func(n ast.Node) bool {
			switch n := n.(type) {
			case *ast.BinaryExpr:
				if !vergleicht(n.Op) {
					pruefe(n.OpPos, n.X, n.Y)
				}
			case *ast.UnaryExpr:
				if n.Op == token.ADD || n.Op == token.SUB {
					pruefe(n.OpPos, n.X)
				}
			case *ast.IncDecStmt:
				pruefe(n.TokPos, n.X)
			case *ast.AssignStmt:
				if n.Tok != token.ASSIGN && n.Tok != token.DEFINE {
					pruefe(n.TokPos, n.Lhs...)
				}
			case *ast.CallExpr:
				z.aufruf(n, pruefe)
			}

			return true
		})
	}
}

func vergleicht(op token.Token) bool {
	return slices.Contains([]token.Token{token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ}, op)
}

// aufruf prüft Umwandlungen und die eingebauten Funktionen für komplexe Zahlen.
func (z zahlen) aufruf(n *ast.CallExpr, pruefe func(token.Pos, ...ast.Expr)) {
	switch f := z.info.Types[n.Fun]; {
	case f.IsType() && schmaleZahl(f.Type):
		z.melde(n.Pos(), "wandelt in "+f.Type.String()+" um")
	case f.IsBuiltin():
		if name, ok := ast.Unparen(n.Fun).(*ast.Ident); ok && slices.Contains([]string{"complex", "real", "imag"}, name.Name) {
			pruefe(n.Pos(), n.Args...)
		}
	}
}

// ausdruecke meldet in Diensten jeden Ausdruck, jede Variable und jedes Feld, deren Typ Float32
// enthält. Der Blocktyp selbst ist zulässig, der Zugriff auf seine Puffer nicht.
func (z zahlen) ausdruecke() {
	for ausdruck, wert := range z.info.Types {
		if wert.Type != nil && z.schmal(wert.Type) {
			z.melde(ausdruck.Pos(), "Ausdruck enthält Float32: "+wert.Type.String())
		}
	}

	for name, objekt := range z.info.Defs {
		if objekt != nil && z.schmal(objekt.Type()) {
			z.melde(name.Pos(), name.Name+" enthält Float32: "+objekt.Type().String())
		}
	}

	for knoten, objekt := range z.info.Implicits {
		if _, ok := objekt.(*types.Var); ok && z.schmal(objekt.Type()) {
			z.melde(knoten.Pos(), objekt.Name()+" enthält Float32: "+objekt.Type().String())
		}
	}

	for name, instanz := range z.info.Instances {
		for typ := range instanz.TypeArgs.Types() {
			if z.schmal(typ) {
				z.melde(name.Pos(), name.Name+" mit Typargument "+typ.String())
			}
		}
	}
}

// blockspeicher meldet Felder und Paketvariablen, deren Typ einen Block enthält.
func (z zahlen) blockspeicher() {
	for name, objekt := range z.info.Defs {
		v, ok := objekt.(*types.Var)
		if !ok || !v.IsField() && v.Parent() != v.Pkg().Scope() {
			continue
		}

		if enthaelt(v.Type(), z.istBlock, func(types.Type) bool { return false }, false) {
			z.melde(name.Pos(), name.Name+" speichert einen Block")
		}
	}
}

func (z zahlen) istBlock(typ types.Type) bool {
	n, ok := typ.(*types.Named)

	return ok && n.Obj().Pkg() != nil && n.Obj().Pkg().Path()+"."+n.Obj().Name() == z.modul+"/"+blocktyp
}

func (z zahlen) schmal(typ types.Type) bool { return enthaelt(typ, schmaleZahl, z.istBlock, true) }

// schmaleZahl erkennt float32 und complex64, davon abgeleitete Typen und Typparameter, die einen
// davon zulassen.
func schmaleZahl(typ types.Type) bool {
	switch typ := typ.(type) {
	case *types.TypeParam:
		return laesstZu(typ.Constraint())
	default:
		b, ok := typ.Underlying().(*types.Basic)

		return ok && (b.Kind() == types.Float32 || b.Kind() == types.Complex64)
	}
}

// laesstZu sucht float32 und complex64 in den Typmengen einer Schnittstelle.
func laesstZu(bedingung types.Type) bool {
	schnittstelle, ok := bedingung.Underlying().(*types.Interface)
	if !ok {
		return schmaleZahl(bedingung)
	}

	for e := range schnittstelle.EmbeddedTypes() {
		u, ok := e.(*types.Union)
		if !ok {
			u = types.NewUnion([]*types.Term{types.NewTerm(false, e)})
		}

		if enthaeltEiner(u.Len(), func(i int) bool { return laesstZu(u.Term(i).Type()) }) {
			return true
		}
	}

	return false
}

// enthaelt sucht in den Bestandteilen eines Typs. In Typen, die undurchsichtig erfüllen, und in Typen
// der Standardbibliothek sucht es nicht weiter, wertet bei diesen aber die Typargumente. Signaturen
// wertet es nur mit aufrufe.
func enthaelt(typ types.Type, gesucht, undurchsichtig func(types.Type) bool, aufrufe bool) bool {
	s := suche{gesucht, undurchsichtig, aufrufe, map[types.Type]bool{}}

	return s.in(typ)
}

type suche struct {
	gesucht, undurchsichtig func(types.Type) bool
	aufrufe                 bool
	besucht                 map[types.Type]bool
}

func (s suche) in(typ types.Type) bool {
	typ = types.Unalias(typ)

	switch {
	case typ == nil || s.besucht[typ] || s.undurchsichtig(typ):
		return false
	case s.gesucht(typ):
		return true
	}

	s.besucht[typ] = true

	switch typ := typ.(type) {
	case *types.Named:
		return s.benannt(typ)
	case *types.Map:
		return s.in(typ.Key()) || s.in(typ.Elem())
	case interface{ Elem() types.Type }:
		return s.in(typ.Elem())
	case *types.Struct:
		return enthaeltEiner(typ.NumFields(), func(i int) bool { return s.in(typ.Field(i).Type()) })
	case *types.Tuple:
		return enthaeltEiner(typ.Len(), func(i int) bool { return s.in(typ.At(i).Type()) })
	case *types.Signature:
		return s.aufrufe && (s.in(typ.Params()) || s.in(typ.Results()))
	case *types.Interface:
		return s.aufrufe && enthaeltEiner(typ.NumMethods(), func(i int) bool { return s.in(typ.Method(i).Type()) })
	default:
		return false
	}
}

func (s suche) benannt(typ *types.Named) bool {
	for argument := range typ.TypeArgs().Types() {
		if s.in(argument) {
			return true
		}
	}

	paket := typ.Obj().Pkg()
	if paket == nil || !strings.Contains(strings.Split(paket.Path(), "/")[0], ".") {
		return false
	}

	return s.in(typ.Underlying())
}

func enthaeltEiner(anzahl int, trifft func(int) bool) bool {
	for i := range anzahl {
		if trifft(i) {
			return true
		}
	}

	return false
}
