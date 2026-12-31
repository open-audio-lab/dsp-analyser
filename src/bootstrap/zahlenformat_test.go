package bootstrap_test

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
)

// Verzeichnisse, an denen die Regeln aus ADR-0003 unterscheiden.
const (
	verzeichnisKern       = "src/hexagon/"
	verzeichnisDienste    = "src/hexagon/services/"
	verzeichnisPorts      = "src/hexagon/ports/"
	verzeichnisUmwandlung = "src/hexagon/model/umwandlung"
	verzeichnisAudio      = "src/hexagon/model/audio"
	blocktyp              = verzeichnisAudio + ".Block"
)

// blockhalter sind die Pakete, die Blöcke puffern dürfen: ARC-004, ARC-005 und das Paket des Blocks.
func blockhalter() []string {
	return []string{"src/hexagon/services/steuerung", "src/hexagon/services/zeit", verzeichnisAudio}
}

// angebot nennt jeden Namen, den die Umwandlung nach außen anbietet, mit seiner Signatur.
func angebot() map[string]string {
	return map[string]string{
		"Anhaengen":  "func(ziel []float64, block *audio.Block, kanal int, von int, bis int) []float64",
		"Schreiben":  "func(block *audio.Block, kanal int, werte []float64) error",
		"NeuerBlock": "func(kopf audio.Kopf, werte [][]float64) (*audio.Block, error)",
	}
}

// TestZahlenformat hält alle Pakete unter src/hexagon gegen ADR-0003.
func TestZahlenformat(t *testing.T) {
	gomod, err := os.ReadFile("../../go.mod")
	if err != nil {
		t.Fatal(err)
	}

	for _, pflicht := range []string{verzeichnisUmwandlung, verzeichnisAudio} {
		if _, err := os.Stat(filepath.Join("../..", pflicht)); err != nil {
			t.Error(err)
		}
	}

	for _, befund := range kernbefunde(t, "../..", modulpfad(string(gomod)), laeufe()) {
		t.Error(befund)
	}
}

// kernbefunde prüft die Pakete unter src/hexagon in jedem Lauf. Eine Go-Datei, die kein Lauf erreicht,
// ist ein Befund, ausgenommen Tests.
func kernbefunde(t *testing.T, wurzel, modul string, alle []lauf) []string {
	t.Helper()

	var (
		gruppe   sync.WaitGroup
		schloss  sync.Mutex
		befunde  []string
		geprueft = map[string]bool{}
	)

	for _, l := range alle {
		graph := importgraph(t, wurzel, l, "./"+verzeichnisKern+"...")
		p := neuePruefung(modul, l)

		var direkt []string

		for _, q := range graph {
			pfad, _ := p.verzeichnis(q)
			if !strings.HasPrefix(pfad+"/", verzeichnisKern) {
				continue
			}

			for _, name := range slices.Concat(q.GoFiles, q.CgoFiles) {
				geprueft[filepath.Join(q.Dir, name)] = true
			}

			if n := slices.Concat(q.nativ(), q.SFiles); len(n) > 0 {
				direkt = append(direkt, fmt.Sprintf("%s enthält Assembler oder native Dateien: %v", pfad, n))
			}

			for _, ziel := range q.Imports {
				if prozesspaket(ziel) {
					direkt = append(direkt, fmt.Sprintf("%s importiert %s", pfad, ziel))
				}
			}
		}

		gruppe.Go(func() {
			neue := slices.Concat(direkt, p.typbefunde(graph, zahlenregeln(modul)))

			schloss.Lock()
			defer schloss.Unlock()

			befunde = append(befunde, neue...)
		})
	}

	gruppe.Wait()

	dateien, _ := goDateien(t, wurzel)
	for i, pfad := range relativ(t, wurzel, dateien) {
		if !strings.HasPrefix(pfad, verzeichnisKern) || strings.HasSuffix(pfad, "_test.go") {
			continue
		}

		absolut, err := filepath.Abs(dateien[i])
		if err != nil {
			t.Fatal(err)
		}

		if !geprueft[absolut] {
			befunde = append(befunde, pfad+" wird in keinem Lauf geprüft")
		}
	}

	return befunde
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
		}

		nie := func(types.Type) bool { return false }

		switch {
		case slices.Contains(blockhalter(), q.verzeichnis):
		case strings.HasPrefix(q.verzeichnis+"/", verzeichnisPorts):
			// Ein Porttyp darf einen Block übergeben. Hält ihn ein Dienst im Feld, fällt es dort auf.
			z.speicher("speichert einen Block", paketvariable, z.istBlock, nie)
		default:
			z.speicher("speichert einen Block", dauerhaft, z.istBlock, nie)
		}

		if q.verzeichnis != verzeichnisAudio {
			z.speicher("speichert Float32", dauerhaft, schmaleZahl, z.istBlock)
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

// zieleDerUmwandlung hält jeden nach außen sichtbaren Namen der Umwandlung gegen das Angebot.
// Einziges Ziel in Float32 ist damit der Block.
func (z zahlen) zieleDerUmwandlung() {
	kurz := func(p *types.Package) string { return p.Name() }

	for name, objekt := range z.info.Defs {
		if objekt == nil || !objekt.Exported() {
			continue
		}

		// Typparameter und lokale Namen sind außerhalb des Pakets nicht erreichbar.
		v, _ := objekt.(*types.Var)
		if _, funktion := objekt.(*types.Func); !funktion && objekt.Parent() != objekt.Pkg().Scope() && (v == nil || !v.IsField()) {
			continue
		}

		if ist := types.TypeString(objekt.Type(), kurz); ist != angebot()[name.Name] {
			z.melde(name.Pos(), fmt.Sprintf("Umwandlung bietet %s als %s an", name.Name, ist))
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
				// Das | einer Typbedingung verbindet Typen und rechnet nicht.
				if !vergleicht(n.Op) && !z.info.Types[n].IsType() {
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
// enthält. Der Blocktyp selbst ist zulässig, der Zugriff auf seine Puffer nicht. Bei einer generischen
// Funktion zählen die eingesetzten Typargumente, nicht ihre allgemeine Signatur.
func (z zahlen) ausdruecke() {
	for ausdruck, wert := range z.info.Types {
		if s, ok := wert.Type.(*types.Signature); ok && s.TypeParams().Len() > 0 {
			continue
		}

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

func paketvariable(v *types.Var) bool { return !v.IsField() && v.Parent() == v.Pkg().Scope() }

func dauerhaft(v *types.Var) bool { return v.IsField() || paketvariable(v) }

// speicher meldet die Variablen und Felder aus auswahl, deren Typ etwas Gesuchtes enthält.
func (z zahlen) speicher(text string, auswahl func(*types.Var) bool, gesucht, undurchsichtig func(types.Type) bool) {
	for name, objekt := range z.info.Defs {
		v, ok := objekt.(*types.Var)
		if !ok || !auswahl(v) {
			continue
		}

		if enthaelt(v.Type(), gesucht, undurchsichtig, false) {
			z.melde(name.Pos(), name.Name+" "+text)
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
	switch typ := types.Unalias(typ).(type) {
	case *types.TypeParam:
		zulaessig, begrenzt := laesstZu(typ.Constraint())

		return zulaessig && begrenzt
	default:
		b, ok := typ.Underlying().(*types.Basic)

		return ok && (b.Kind() == types.Float32 || b.Kind() == types.Complex64)
	}
}

// laesstZu nennt, ob eine Typbedingung float32 oder complex64 zulässt und ob sie die Typen überhaupt
// begrenzt. Mehrere Zeilen einer Schnittstelle gelten zugleich, die Teile einer Vereinigung wahlweise.
func laesstZu(bedingung types.Type) (zulaessig, begrenzt bool) {
	schnittstelle, ok := bedingung.Underlying().(*types.Interface)
	if !ok {
		return schmaleZahl(bedingung), true
	}

	zulaessig = true

	for e := range schnittstelle.EmbeddedTypes() {
		u, ok := types.Unalias(e).(*types.Union)
		if !ok {
			u = types.NewUnion([]*types.Term{types.NewTerm(false, e)})
		}

		eines, frei := false, false

		for term := range u.Terms() {
			z, b := laesstZu(term.Type())
			eines, frei = eines || z, frei || !b
		}

		if !frei {
			zulaessig, begrenzt = zulaessig && eines, true
		}
	}

	return zulaessig, begrenzt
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
	case *types.TypeParam:
		return s.in(typ.Constraint())
	case *types.Union:
		return enthaeltEiner(typ.Len(), func(i int) bool { return s.in(typ.Term(i).Type()) })
	case *types.Interface:
		return enthaeltEiner(typ.NumEmbeddeds(), func(i int) bool { return s.in(typ.EmbeddedType(i)) }) ||
			s.aufrufe && enthaeltEiner(typ.NumMethods(), func(i int) bool { return s.in(typ.Method(i).Type()) })
	default:
		return false
	}
}

func (s suche) benannt(typ *types.Named) bool {
	if _, funktion := typ.Underlying().(*types.Signature); funktion && !s.aufrufe {
		return false
	}

	paket := typ.Obj().Pkg()
	if paket != nil && strings.Contains(strings.Split(paket.Path(), "/")[0], ".") {
		return s.in(typ.Underlying())
	}

	for argument := range typ.TypeArgs().Types() {
		if s.in(argument) {
			return true
		}
	}

	return false
}

func enthaeltEiner(anzahl int, trifft func(int) bool) bool {
	for i := range anzahl {
		if trifft(i) {
			return true
		}
	}

	return false
}
