package bootstrap_test

import (
	"maps"
	"strings"
	"testing"
)

// TestZahlenformatGegenproben legt je Fall ein kleines Modul mit Block und Umwandlung an und erwartet
// den genannten Befund, bei leerem Soll keinen.
func TestZahlenformatGegenproben(t *testing.T) {
	const (
		modell     = "src/hexagon/model/m.go"
		dienst     = "src/hexagon/services/analyse/a.go"
		steuerung  = "src/hexagon/services/steuerung/s.go"
		port       = "src/hexagon/ports/driven/p.go"
		wandler    = "src/hexagon/model/umwandlung/v.go"
		neben      = "src/hexagon/model/umwandlung/neben/n.go"
		audio      = `import "example.org/probe/src/hexagon/model/audio"`
		umwandlung = `import "example.org/probe/src/hexagon/model/umwandlung"`
	)

	grund := map[string]string{
		// Den Aufbau von Core braucht diese Probe nicht.
		"src/bootstrap/core/core.go": "package core\n\nfunc F() {}\n",
		modell:                       "package model\n\ntype P struct{ W []float64 }\n",
		"src/hexagon/model/audio/b.go": "package audio\n\ntype Block struct{ s Puffer }\n\ntype Puffer [][]float32\n\n" +
			"type Kopf struct{}\n\nfunc NeuerBlock(k Kopf, s [][]float32) (*Block, error) { return &Block{s}, nil }\n\n" +
			"func (b *Block) Kanal(i int) []float32 { return b.s[i] }\n",
		"src/hexagon/model/umwandlung/u.go": "package umwandlung\n\n" + audio + "\n\n" +
			"func Anhaengen(ziel []float64, block *audio.Block, kanal, von, bis int) []float64 {\n" +
			"for _, w := range block.Kanal(kanal)[von:bis] {\nziel = append(ziel, float64(w))\n}\nreturn ziel\n}\n\n" +
			"func Schreiben(block *audio.Block, kanal int, werte []float64) error {\n" +
			"for i := range werte {\nblock.Kanal(kanal)[i] = float32(werte[i])\n}\nreturn nil\n}\n\n" +
			"func NeuerBlock(kopf audio.Kopf, werte [][]float64) (*audio.Block, error) {\n" +
			"return audio.NeuerBlock(kopf, make([][]float32, len(werte)))\n}\n",
		"src/hexagon/ports/driven/e.go": "package driven\n\n" + audio + "\n\ntype E struct{ B *audio.Block }\n",
	}

	for name, fall := range map[string]struct{ pfad, text, soll string }{
		"nur Block und Umwandlung": {},
		"Dienst über die Umwandlung": {dienst, audio + "\n" + umwandlung + "\nimport \"slices\"\n\ntype T struct{ zustand []float64 }\n\n" +
			"func (t *T) F(b *audio.Block) error {\nt.zustand = umwandlung.Anhaengen(t.zustand, b, 0, 0, 1)\n" +
			"t.zustand[0] = slices.Max(t.zustand) * 0.5\nreturn umwandlung.Schreiben(b, 0, t.zustand)\n}", ""},
		"Dienst legt Block an": {dienst, audio + "\n" + umwandlung + "\n\nfunc F(k audio.Kopf, w [][]float64) (*audio.Block, error) {\n" +
			"return umwandlung.NeuerBlock(k, w)\n}", ""},
		"Port mit Block oder Lücke": {port, audio + "\n\ntype O struct {\nB *audio.Block\nL int\n}\n\ntype P interface{ Lies() (O, error) }", ""},
		"Feld mit Iterator":         {dienst, "import \"iter\"\n" + audio + "\n\ntype T struct{ f iter.Seq[*audio.Block] }", ""},
		"Vergleich generisch":       {modell, "func F[Z float32 | float64 | int](a Z) bool { return a > 0 }", ""},
		"generisch mit float64": {dienst, "import (\n\"cmp\"\n\"slices\"\n)\n\nfunc F(s []float64) float64 {\n" +
			"slices.SortFunc(s, cmp.Compare[float64])\nreturn slices.Max[[]float64](s)\n}", ""},
		"generischer Port": {dienst, audio + "\n\ntype Q[T any] interface{ Lies() (T, error) }\n\ntype A[T any] struct{ f func(T) }\n\n" +
			"type E struct {\nq Q[*audio.Block]\na A[*audio.Block]\n}", ""},
		"Umwandlung mit Typparameter": {wandler, "func letztes[S any](w []S) S {\nN := len(w)\nreturn w[N-1]\n}", ""},
		"Typparameter eng":         {modell, "import \"cmp\"\n\nfunc F[Z interface{ cmp.Ordered; ~float64 }](a Z) Z { return a + a }", ""},
		"Vergleich im Modell":    {modell, "func F(a float32) bool { return a > 0 }", ""},
		"float64 aus Float32":    {modell, "func F(a float32) float64 { return float64(a) * 2 }", ""},
		"Block in der Steuerung": {steuerung, audio + "\n\ntype T struct{ b []*audio.Block }", ""},
		"Port mit Block":         {port, audio + "\n\ntype P interface{ Lies() (*audio.Block, error) }", ""},
		"Feld mit Port": {dienst, audio + "\n\ntype P interface{ Lies() (*audio.Block, error) }\n\n" +
			"type T struct {\np P\nf func(*audio.Block)\n}", ""},

		"Produkt":              {modell, "func F(a, b float32) float32 { return a * b }", "rechnet in float32"},
		"Produkt mit Zahl":     {modell, "func F(a float32) float32 { return 2 * a }", "rechnet in float32"},
		"Zuweisung mit Summe":  {modell, "func F(a []float32) { a[0] += 1 }", "rechnet in float32"},
		"Inkrement":            {modell, "func F(a *float32) { *a++ }", "rechnet in float32"},
		"Vorzeichen":           {modell, "func F(a float32) float32 { return -a }", "rechnet in float32"},
		"komplex":              {modell, "func F(a complex64) complex64 { return a * a }", "rechnet in complex64"},
		"eingebautes complex":  {modell, "func F(a float32) complex64 { return complex(a, a) }", "rechnet in float32"},
		"benannter Typ":        {modell, "type S float32\n\nfunc F(a S) S { return a + a }", "rechnet in example.org/probe/src/hexagon/model.S"},
		"Alias":                {modell, "type S = float32\n\nfunc F(a S) S { return a + a }", "rechnet in"},
		"Typparameter":         {modell, "func F[Z float32 | float64](a Z) Z { return a + a }", "rechnet in Z"},
		"Typparameter benannt": {modell, "type G interface{ ~float32 }\n\ntype H interface{ G }\n\nfunc F[Z H](a Z) Z { return a + a }", "rechnet in Z"},
		"Typparameter cmp":     {modell, "import \"cmp\"\n\nfunc F[Z cmp.Ordered](a Z) Z { return a + a }", "rechnet in Z"},
		"Umwandlung":           {modell, "func F(a float64) float32 { return float32(a) }", "wandelt in float32 um"},
		"Umwandlung in Namen":  {modell, "type S float32\n\nfunc F(a float64) S { return (S)(a) }", "wandelt in"},
		"Umwandlung generisch": {modell, "func F[Z ~float32 | ~float64](a float64) Z { return Z(a) }", "wandelt in Z um"},
		"aus Bits":             {modell, "import \"math\"\n\nvar F = math.Float32frombits", "verwendet math.Float32frombits"},
		"im Port":              {port, "func F(a float32) float32 { return a + a }", "rechnet in float32"},
		"neben der Umwandlung": {neben, "func F(a float64) float32 { return float32(a) }", "wandelt in float32 um"},
		"Umwandlung mit freiem Ziel": {wandler, "func Runden(a float64) float32 { return float32(a) }",
			"Umwandlung bietet Runden als"},
		"Umwandlung mit freiem Puffer": {wandler, "type P struct{ W []float32 }", "Umwandlung bietet P als"},
		"Umwandlung generisches Ziel":  {wandler, "func Runden[S ~[]float32](ziel S, werte []float64) {}", "Umwandlung bietet Runden als"},
		"Umwandlung mit any":           {wandler, "func Runden(a float64) any { return float32(a) }", "Umwandlung bietet Runden als"},
		"nur arm64":                    {"src/hexagon/model/m_arm64.go", "func G(a float32) float32 { return a * a }", "rechnet in float32"},
		"lokaler Alias": {modell, "func F[Z float32 | float64](a, b Z) Z {\ntype s = Z\nvar x s = a\nreturn x * s(b)\n}",
			"wandelt in"},
		"Assembler": {"src/hexagon/model/m.s", "", "src/hexagon/model enthält Assembler"},
		"CGO": {"src/hexagon/model/c.go", "import \"C\"\n\nfunc G(a, b float32) float32 { return float32(C.float(a) * C.float(b)) }",
			"src/hexagon/model/c.go wird in keinem Lauf geprüft"},
		"unter testdata":      {"src/hexagon/testdata/x/x.go", "func G(a float32) float32 { return a * a }", "x.go wird in keinem Lauf geprüft"},
		"nur Windows":         {"src/hexagon/model/m_windows.go", "func G(a float32) float32 { return a * a }", "m_windows.go wird in keinem Lauf geprüft"},
		"Verlauf im Modell":   {modell, "type V struct{ w []float32 }", "w speichert Float32"},
		"Variable im Modell":  {modell, "var V []float32", "V speichert Float32"},
		"Verlauf im Port":     {port, "type V struct{ W []float32 }", "W speichert Float32"},
		"Variable im Port":    {port, audio + "\n\nvar Alt []*audio.Block", "Alt speichert einen Block"},
		"Block im Ring":       {dienst, audio + "\n\ntype Ring[T any] struct{ w []T }\n\ntype E struct{ r Ring[*audio.Block] }", "r speichert einen Block"},
		"Block in atomic":     {dienst, "import \"sync/atomic\"\n" + audio + "\n\ntype E struct{ r atomic.Pointer[audio.Block] }", "r speichert einen Block"},
		"Prozessstart":        {dienst, "import x \"os/exec\"\n\nvar F = x.Command", "src/hexagon/services/analyse importiert os/exec"},
		"Plugin":              {modell, "import _ \"plugin\"", "src/hexagon/model importiert plugin"},
		"Methode an Umwandlung": {wandler, "type p struct{}\n\nfunc (p) Roh() []float32 { return nil }",
			"Umwandlung bietet Roh als"},
		"Block im Modell":    {modell, audio + "\n\ntype V struct{ b *audio.Block }", "b speichert einen Block"},
		"Block aus dem Port":  {dienst, "import \"example.org/probe/src/hexagon/ports/driven\"\n\ntype T struct{ e driven.E }", "e speichert einen Block"},
		"Block als Parameter": {dienst, audio + "\n\ntype E[B interface{ *audio.Block }] struct{ alt B }", "alt speichert einen Block"},

		"Filterzustand aus Block": {dienst, audio + "\n\nfunc F(b *audio.Block) {\nz := b.Kanal(0)[0]\n_ = z\n}", "z enthält Float32"},
		"Echo mit Verlauf":        {dienst, "type Echo struct{ verlauf []float32 }", "verlauf enthält Float32"},
		"Verlauf als any":         {dienst, audio + "\n\nfunc F(b *audio.Block) any { return b.Kanal(0) }", "Ausdruck enthält Float32"},
		"Ring mit Typargument":    {dienst, "type Ring[T any] struct{ w []T }\n\ntype E struct{ r Ring[float32] }", "r enthält Float32"},
		"generische Funktion": {dienst, audio + "\n\nfunc H[T any](w T) T { return w }\n\nfunc F(b *audio.Block) {\n_ = H(b.Kanal(0))\n}",
			"H mit Typargument"},
		"Puffer aus dem Modell": {dienst, audio + "\n\ntype E struct{ p audio.Puffer }", "p enthält Float32"},
		"Kanal von Samples":     {dienst, "type E struct{ k map[int]chan float32 }", "k enthält Float32"},
		"Block im Feld":         {dienst, audio + "\n\ntype E struct{ alt map[int]*audio.Block }", "alt speichert einen Block"},
		"Block eingebettet":     {dienst, audio + "\n\ntype E struct{ *audio.Block }", "Block speichert einen Block"},
		"Block im Paket":        {dienst, audio + "\n\nvar alt []audio.Block", "alt speichert einen Block"},
		"Block unter Steuerung": {"src/hexagon/services/steuerung/x/x.go", audio + "\n\nvar alt audio.Block", "alt speichert einen Block"},

		"Kernzahl":           {dienst, "import \"runtime\"\n\nfunc F() int { return runtime.NumCPU() }", "verwendet runtime.NumCPU"},
		"Kernzahl als Wert":  {dienst, "import r \"runtime\"\n\nvar f = r.GOMAXPROCS", "verwendet runtime.GOMAXPROCS"},
		"Kernzahl mit Punkt": {modell, "import . \"runtime\"\n\nvar F = NumCPU()", "verwendet runtime.NumCPU"},
		"Kernzahl gebunden": {modell, "import _ \"unsafe\"\n\n//go:linkname kerne runtime.NumCPU\nfunc kerne() int\n\nfunc F() int { return kerne() }",
			"bindet fremden Code"},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			dateien := maps.Clone(grund)
			if fall.pfad != "" {
				dateien[fall.pfad] = "package " + paketname(fall.pfad) + "\n\n" + fall.text + "\n"
			}

			wurzel := t.TempDir()
			schreibeProbe(t, wurzel, dateien)

			befunde := kernbefunde(t, wurzel, probenmodul, []lauf{{"amd64", "0"}, {"arm64", "0"}})

			if fall.soll == "" && len(befunde) > 0 {
				t.Errorf("unerwartete Befunde: %q", befunde)
			}

			if !strings.Contains(strings.Join(befunde, "\n"), fall.soll) {
				t.Errorf("Soll %q, Ist %q", fall.soll, befunde)
			}
		})
	}
}

// paketname liefert den Namen des Verzeichnisses, in dem die Datei liegt.
func paketname(pfad string) string {
	teile := strings.Split(pfad, "/")

	return teile[len(teile)-2]
}

func TestZufallsimporte(t *testing.T) {
	for quelle, befund := range map[string]bool{
		"package a\n\nimport \"math\"\n":              false,
		"package a\n\nimport \"crypto/rand\"\n":       false,
		"package a\n\n// import \"math/rand\"\n":      false,
		"package a\n\nimport \"math/rand\"\n":         true,
		"package a\n\nimport z \"math/rand/v2\"\n":    true,
		"package a\n\nimport _ \"math\\x2frand\"\n":   true,
		"package a\n\nimport (\n\t. `math/rand`\n)\n": true,
		"kein Code": true,
	} {
		if ist := len(zufallsimporte([]byte(quelle))) > 0; ist != befund {
			t.Errorf("%q: Soll %v, Ist %v", quelle, befund, ist)
		}
	}
}
