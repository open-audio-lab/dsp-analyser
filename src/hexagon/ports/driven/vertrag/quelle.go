package vertrag

import (
	"errors"
	"fmt"
	"slices"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/umwandlung"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driven"
)

// Quellinhalt beschreibt, was eine Quelle liefern soll. Alle Werte sind ganze Vielfache von 1/32768 in
// [−1,1) und damit auch mit 16 Bit genau darstellbar.
type Quellinhalt struct {
	Rate int
	// Kanaele enthält je Kanal gleich viele Samples. Die Frames in Lücken fehlen darin.
	Kanaele [][]float64
	// Luecken sind nach Beginn geordnet und berühren sich nicht.
	Luecken []Fehlstelle
}

// Fehlstelle ist eine Lücke. Beginn zählt ab dem ersten Frame der Quelle einschließlich früherer Lücken.
type Fehlstelle struct{ Beginn, Dauer int64 }

// Laenge ist die Zahl der Frames einschließlich Lücken.
func (i Quellinhalt) Laenge() int64 {
	laenge := int64(len(i.Kanaele[0]))
	for _, l := range i.Luecken {
		laenge += l.Dauer
	}

	return laenge
}

// Quellaufbau ist eine Quelle mit den Störungen, die der Test auslöst.
type Quellaufbau struct {
	Quellen driven.Audioquellen
	Verweis string
	// Ausfall lässt geöffnete Quellen zum Verweis scheitern, bevor sie das Ende melden. Frames, die sie schon
	// im Speicher halten, dürfen sie noch liefern. Der Inhalt umfasst dann vorausgelesenFrei Frames, eine
	// Quelle liest also höchstens so weit voraus.
	Ausfall func()
	// Offen zählt, was geöffnete Quellen zum Verweis noch halten, etwa offene Dateien. Fehlt die Funktion, ist
	// Quellprobe.OhneRessourcen gesetzt.
	Offen func() int
}

// vorausgelesenFrei ist die Länge der Quelle im Fall „Lesefehler“, mit 16 Bit sind das 2 MiB.
const vorausgelesenFrei = 1 << 20

// Quellablehnung ist ein Verweis, den das Öffnen ablehnt.
type Quellablehnung struct {
	Quellaufbau

	// Grenze heißt, dass die Quelle eine Betriebsgrenze überschreitet. Dann ist der Fehler ein
	// modul.Konfigurationsfehler, sonst ein audio.Eingabefehler.
	Grenze bool
}

// Quellprobe nennt, wie eine Quelle entsteht und wovon sie ausgenommen ist.
type Quellprobe struct {
	Neu func(inhalt Quellinhalt) Quellaufbau
	// Ungueltig liefert Verweise, die das Öffnen ablehnt, etwa auf eine fehlende oder beschädigte Quelle.
	Ungueltig func() []Quellablehnung
	// OhneLuecken gilt für Quellen, deren Format keine Lücken kennt.
	OhneLuecken bool
	// OhneRessourcen gilt für Quellen, die nur eigenen Speicher verwenden.
	OhneRessourcen bool
}

// PruefeAudioquellen meldet jeden Befund als Testfehler.
//
// GRENZE: Ganz gelesen werden höchstens 20 000 Frames, mehr als zwei Kanäle kommen nicht vor. Was eine Quelle
// hält, erfährt der Test nur über Quellaufbau.Offen. Grenzen für Größe und Format, den Zeitbezug zur
// Originalaufnahme, gleichzeitige Zugriffe und die Dauer einer Leseanforderung prüft der Adapter selbst.
func PruefeAudioquellen(t testing.TB, probe Quellprobe) {
	t.Helper()

	for _, befund := range AudioquellenBefunde(probe) {
		t.Error(befund)
	}
}

// AudioquellenBefunde liefert je Verstoß eine Zeile, die mit der geprüften Zusage beginnt.
func AudioquellenBefunde(probe Quellprobe) []string {
	p := &quellpruefer{probe: probe}

	p.fall("Inhalt", p.inhalt)
	p.fall("Lücken", p.luecken)
	p.fall("Unabhängigkeit", p.unabhaengigkeit)
	p.fall("Ablehnung", p.ablehnung)
	p.fall("Lesefehler", p.lesefehler)
	p.fall("Freigabe", p.freigabe)

	return p.befunde
}

// signal liefert je Kanal eine eigene Folge, in der sich benachbarte Frames unterscheiden.
func signal(rate, kanaele, frames int, luecken ...Fehlstelle) Quellinhalt {
	inhalt := Quellinhalt{Rate: rate, Kanaele: make([][]float64, kanaele), Luecken: luecken}

	for k := range inhalt.Kanaele {
		samples := make([]float64, frames)
		for i := range samples {
			samples[i] = float64((i*257+k*7919)%65_536-32_768) / 32_768
		}

		inhalt.Kanaele[k] = samples
	}

	return inhalt
}

// wiederholungen ist die Zahl der Aufrufe, mit denen ein bleibender Zustand geprüft wird.
const wiederholungen = 3

type quellpruefer struct {
	probe   Quellprobe
	zusage  string
	befunde []string
}

// fall prüft eine Zusage. Ein Abbruch der Quelle ist ein Befund.
func (p *quellpruefer) fall(zusage string, pruefung func()) {
	p.zusage = zusage

	defer func() {
		if grund := recover(); grund != nil {
			p.melde("Quelle bricht ab: %v", grund)
		}
	}()

	pruefung()
}

func (p *quellpruefer) melde(form string, werte ...any) {
	p.befunde = append(p.befunde, p.zusage+": "+fmt.Sprintf(form, werte...))
}

// inhalt liest Quellen ohne Lücke ganz. Dazu gehören eine leere Quelle und eine mit einem Frame.
func (p *quellpruefer) inhalt() {
	for _, inhalt := range []Quellinhalt{
		signal(48_000, 1, 0), signal(48_000, 1, 1), signal(8_000, 1, 1025), signal(44_100, 2, 20_000),
	} {
		p.lesung(inhalt)
	}
}

// luecken legt Lücken an den Anfang, in die Mitte und an das Ende.
func (p *quellpruefer) luecken() {
	if p.probe.OhneLuecken {
		return
	}

	p.lesung(signal(48_000, 1, 3000, Fehlstelle{0, 7}, Fehlstelle{1000, 1}, Fehlstelle{1500, 100_000}))
	p.lesung(signal(48_000, 2, 10, Fehlstelle{10, 5}))
	p.lesung(signal(48_000, 1, 0, Fehlstelle{0, 480}))
}

func (p *quellpruefer) lesung(inhalt Quellinhalt) {
	l := p.oeffne(p.probe.Neu(inhalt), inhalt)
	if l == nil {
		return
	}

	defer l.quelle.Schliesse()

	l.liesAlles()

	for range wiederholungen {
		l.liesEnde("erneuter Aufruf nach dem Ende")
	}

	l.pruefeAngaben("nach dem Ende")
}

// unabhaengigkeit öffnet denselben Verweis zweimal. Der erste Block der einen Quelle bleibt gültig, während die
// andere alles liest und schließt.
func (p *quellpruefer) unabhaengigkeit() {
	inhalt := signal(48_000, 2, 20_000)
	aufbau := p.probe.Neu(inhalt)

	erste, zweite := p.oeffne(aufbau, inhalt), p.oeffne(aufbau, inhalt)
	if erste == nil || zweite == nil {
		return
	}

	defer erste.quelle.Schliesse()

	block := erste.fordereAn()
	zweite.liesAlles()
	zweite.quelle.Schliesse()
	erste.pruefe(block)
	erste.liesAlles()
}

// ablehnung verlangt die Fehlerart zum Grund und keine Quelle.
func (p *quellpruefer) ablehnung() {
	var faelle []Quellablehnung
	if p.probe.Ungueltig != nil {
		faelle = p.probe.Ungueltig()
	}

	if len(faelle) == 0 {
		p.melde("Probe nennt keinen ungültigen Verweis")
	}

	for _, fall := range faelle {
		quelle, err := fall.Quellen.Oeffne(fall.Verweis)
		eingabe, grenze := errors.As(err, new(audio.Eingabefehler)), errors.As(err, new(modul.Konfigurationsfehler))

		if grenze != fall.Grenze || eingabe == fall.Grenze {
			p.melde("%q: Betriebsgrenze %t passt nicht zu %T %v", fall.Verweis, fall.Grenze, err, err)
		}

		if quelle != nil {
			p.melde("%q: Quelle trotz Ablehnung", fall.Verweis)
		}

		p.nichtsOffen(fall.Quellaufbau, "nach der Ablehnung")
	}
}

// nichtsOffen verlangt, dass alle Quellen zum Verweis freigegeben sind.
func (p *quellpruefer) nichtsOffen(aufbau Quellaufbau, wann string) {
	switch {
	case p.probe.OhneRessourcen && aufbau.Offen != nil:
		p.melde("Probe zählt Ressourcen und nimmt sie zugleich aus")
	case p.probe.OhneRessourcen:
	case aufbau.Offen == nil:
		p.melde("Probe zählt keine Ressourcen")
	default:
		if n := aufbau.Offen(); n != 0 {
			p.melde("%s sind %d Ressourcen offen", wann, n)
		}
	}
}

// lesefehler verlangt nach einem Ausfall richtige Frames bis zum Fehler und danach nur noch Fehler.
func (p *quellpruefer) lesefehler() {
	inhalt := signal(48_000, 1, vorausgelesenFrei)
	aufbau := p.probe.Neu(inhalt)

	if aufbau.Ausfall == nil {
		p.melde("Probe kann ihn nicht auslösen")

		return
	}

	l := p.oeffne(aufbau, inhalt)
	if l == nil {
		return
	}

	defer func() {
		l.quelle.Schliesse()
		p.nichtsOffen(aufbau, "nach Ausfall und Schließen")
	}()

	l.lies()
	aufbau.Ausfall()

	for !l.fertig {
		lesung, err := l.quelle.Lies()
		if err != nil {
			l.verlangeFehler("nach dem ersten Fehler")

			return
		}

		if lesung.Ende {
			p.melde("Ende statt Fehler")

			return
		}

		l.pruefe(lesung)
	}
}

// freigabe schließt mitten im Lesen und nach dem Ende, jeweils zweimal. Schon nach dem ersten Mal hält die
// Quelle nichts mehr.
func (p *quellpruefer) freigabe() {
	inhalt := signal(48_000, 1, 20_000)

	for _, ganz := range []bool{false, true} {
		aufbau := p.probe.Neu(inhalt)

		l := p.oeffne(aufbau, inhalt)
		if l == nil {
			return
		}

		if ganz {
			l.liesAlles()
		} else {
			l.lies()
		}

		l.quelle.Schliesse()
		p.nichtsOffen(aufbau, "nach dem Schließen")
		l.verlangeFehler("nach dem Schließen")
		l.quelle.Schliesse()
		l.verlangeFehler("nach erneutem Schließen")
	}
}

// leser hält die Lesungen einer Quelle gegen den Inhalt.
type leser struct {
	p      *quellpruefer
	quelle driven.Audioquelle
	inhalt Quellinhalt
	profil auftrag.Quellprofil
	beginn audio.Ort
	// position zählt ab dem ersten Frame der Quelle, gelesen ohne Lücken.
	position int64
	gelesen  int
	// namen sind die Kanalbezeichnungen des ersten Blocks.
	namen []string
	// fertig heißt, dass die Quelle am Ende ist oder ein Befund weitere Lesungen entwertet.
	fertig bool
}

// oeffne prüft Profil und Ort. Ohne Quelle ist das Ergebnis nil.
func (p *quellpruefer) oeffne(aufbau Quellaufbau, inhalt Quellinhalt) *leser {
	quelle, err := aufbau.Quellen.Oeffne(aufbau.Verweis)
	if err != nil || quelle == nil {
		p.melde("Quelle %v lässt sich nicht öffnen: %v", quelle, err)

		return nil
	}

	l := &leser{p: p, quelle: quelle, inhalt: inhalt, profil: quelle.Profil(), beginn: quelle.Ort()}

	if soll := (modul.Eingang{Rate: inhalt.Rate, Kanaele: len(inhalt.Kanaele)}); l.profil.Eingang != soll {
		p.melde("Profil: Soll %+v, Ist %+v", soll, l.profil.Eingang)
	}

	if n := l.profil.Laenge; n != auftrag.UnbekannteLaenge && n != inhalt.Laenge() {
		p.melde("Länge: Soll %d oder unbekannt, Ist %d", inhalt.Laenge(), n)
	}

	if err := audio.PruefeOrt(l.beginn, inhalt.Laenge()); err != nil || l.beginn.Rate != inhalt.Rate {
		p.melde("Ort %+v: Soll Rate %d, %v", l.beginn, inhalt.Rate, err)
	}

	return l
}

// pruefeAngaben verlangt, dass Lesen weder Profil noch Ort ändert.
func (l *leser) pruefeAngaben(wann string) {
	if profil, ort := l.quelle.Profil(), l.quelle.Ort(); profil != l.profil || ort != l.beginn {
		l.p.melde("Angaben %s: Soll %+v %+v, Ist %+v %+v", wann, l.profil, l.beginn, profil, ort)
	}
}

// liesAlles endet, weil jede gültige Lesung die Position erhöht und pruefe Überzähliges meldet.
func (l *leser) liesAlles() {
	for !l.fertig {
		l.lies()
	}
}

func (l *leser) lies() { l.pruefe(l.fordereAn()) }

// fordereAn liefert eine Lesung. Nach einem Fehler ist sie leer und der Leser fertig.
func (l *leser) fordereAn() audio.Lesung {
	lesung, err := l.quelle.Lies()
	if err != nil {
		l.brich("Lesen ab Frame %d scheitert: %v", l.position, err)
	}

	return lesung
}

func (l *leser) brich(form string, werte ...any) {
	l.p.melde(form, werte...)
	l.fertig = true
}

// liesEnde verlangt das Ende, sofern der Leser ohne Befund dort angekommen ist.
func (l *leser) liesEnde(wann string) {
	if l.position != l.inhalt.Laenge() {
		return
	}

	if lesung, err := l.quelle.Lies(); err != nil || !lesung.Ende || lesung.Pruefe() != nil {
		l.p.melde("%s: Soll Ende, Ist %+v, %v", wann, lesung, err)
	}
}

func (l *leser) verlangeFehler(wann string) {
	for range wiederholungen {
		if lesung, err := l.quelle.Lies(); err == nil {
			l.p.melde("%s: Soll Fehler, Ist %+v", wann, lesung)
		}
	}
}

func (l *leser) pruefe(lesung audio.Lesung) {
	if l.fertig {
		return
	}

	if err := lesung.Pruefe(); err != nil {
		l.brich("ab Frame %d: %v", l.position, err)

		return
	}

	switch {
	case lesung.Ende:
		if l.fertig = true; l.position != l.inhalt.Laenge() {
			l.p.melde("Ende nach %d statt %d Frames", l.position, l.inhalt.Laenge())
		}
	case lesung.Block != nil:
		l.pruefeBlock(lesung.Block)
	default:
		l.pruefeLuecke(lesung.Luecke)
	}
}

// naechste liefert die Lücke, die als nächste kommt.
func (l *leser) naechste() (Fehlstelle, bool) {
	for _, f := range l.inhalt.Luecken {
		if f.Beginn >= l.position {
			return f, true
		}
	}

	return Fehlstelle{}, false
}

func (l *leser) pruefeLuecke(ist audio.Luecke) {
	soll, vorhanden := l.naechste()
	if !vorhanden || soll.Beginn != l.position || ist.Dauer() != soll.Dauer {
		l.brich("ab Frame %d: Lücke mit %d Frames, Soll %+v", l.position, ist.Dauer(), soll)

		return
	}

	l.pruefeOrt(ist.Ort())
	l.position += ist.Dauer()
}

func (l *leser) pruefeBlock(block *audio.Block) {
	if block.Kanaele() != len(l.inhalt.Kanaele) {
		l.brich("ab Frame %d: Soll %d Kanäle, Ist %d", l.position, len(l.inhalt.Kanaele), block.Kanaele())

		return
	}

	bis := l.gelesen + block.Frames()
	folge, vorhanden := l.naechste()

	if block.Frames() < 1 || bis > len(l.inhalt.Kanaele[0]) ||
		vorhanden && l.position+int64(block.Frames()) > folge.Beginn {
		l.brich("ab Frame %d: Block mit %d Frames reicht über Lücke oder Ende", l.position, block.Frames())

		return
	}

	for k, soll := range l.inhalt.Kanaele {
		if !slices.Equal(soll[l.gelesen:bis], umwandlung.Anhaengen(nil, block, k, 0, block.Frames())) {
			l.brich("ab Frame %d: Samples in Kanal %d weichen ab", l.position, k)

			return
		}
	}

	namen := block.Kopf().Kanaele
	if l.gelesen == 0 {
		l.namen = namen
	}

	if !slices.Equal(l.namen, namen) {
		l.p.melde("ab Frame %d: Kanalbezeichnungen %q statt %q", l.position, namen, l.namen)
	}

	l.pruefeOrt(block.Ort())
	l.gelesen = bis
	l.position += int64(block.Frames())
}

// pruefeOrt verlangt Strom, Abschnitt und Rate der Quelle und den Anschluss an die letzte Lesung.
func (l *leser) pruefeOrt(ist audio.Ort) {
	soll := l.beginn
	soll.Start += l.position

	if ist != soll {
		l.brich("Ort: Soll %+v, Ist %+v", soll, ist)
	}
}
