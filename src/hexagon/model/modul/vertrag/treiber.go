package vertrag

import (
	"fmt"
	"math"
	"slices"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/umwandlung"
)

// Signale unterscheiden Läufe, die einander nicht beeinflussen dürfen.
type signal int

const (
	signalA signal = 1
	signalB signal = 2
)

// wert hängt nur von Signal, Kanal und Position ab, nicht von Block oder Lauf.
func (s signal) wert(kanal int, position int64) float64 {
	return math.Sin(float64(position)*float64(s)*0.7+float64(kanal)) / float64(kanal+int(s))
}

func (p *pruefer) ort(start int64) audio.Ort {
	return audio.Ort{Strom: "vertrag", Abschnitt: "0", Start: start, Rate: p.probe.Eingang.Rate}
}

// neuerBlock legt einen gültigen Block an. Das Signal zählt seine Position ab dem Ursprung. Ein
// Fehler dabei liegt an der Probe.
func neuerBlock(ort audio.Ort, kanaele, laenge int, s signal, ursprung int64) *audio.Block {
	kopf := audio.Kopf{Ort: ort, Quelle: audio.Zeitbezug{Quellrate: ort.Rate}}
	werte := make([][]float64, kanaele)

	for i := range werte {
		kopf.Kanaele = append(kopf.Kanaele, fmt.Sprint(i))
		werte[i] = make([]float64, laenge)

		for j := range werte[i] {
			werte[i][j] = s.wert(i, ort.Start-ursprung+int64(j))
		}
	}

	block, err := umwandlung.NeuerBlock(kopf, werte)
	if err != nil {
		panic(fmt.Sprintf("Probe ohne gültigen Block: %v", err))
	}

	return block
}

func samples(block *audio.Block) [][]float64 {
	werte := make([][]float64, block.Kanaele())
	for i := range werte {
		werte[i] = umwandlung.Anhaengen(nil, block, i, 0, block.Frames())
	}

	return werte
}

// treiber führt eine Instanz wie die Auftragssteuerung und prüft jede Rückgabe.
type treiber struct {
	p          *pruefer
	instanz    modul.Instanz
	signal     signal
	ursprung   int64
	start      int64
	position   int64
	ausgaben   []modul.Ausgabe
	ereignisse map[string]bool
	steht      bool
}

func (p *pruefer) starte(start int64, s signal) *treiber {
	instanz, err := p.plan.Starten(p.ort(start))
	if err != nil {
		panic(fmt.Sprintf("Start abgelehnt: %v", err))
	}

	return p.fuehre(instanz, start, s)
}

func (p *pruefer) fuehre(instanz modul.Instanz, start int64, s signal) *treiber {
	return &treiber{p: p, instanz: instanz, signal: s, start: start, position: start, ereignisse: map[string]bool{}}
}

// bis übergibt Frames bis zum Ende. Die Blocklängen wiederholen sich der Reihe nach.
func (t *treiber) bis(ende int64, laengen ...int) *treiber {
	for i := 0; t.position < ende && !t.steht; i++ {
		laenge := int(min(int64(laengen[i%len(laengen)]), ende-t.position))
		t.uebergib(neuerBlock(t.p.ort(t.position), t.p.probe.Eingang.Kanaele, laenge, t.signal, t.ursprung))
	}

	return t
}

// uebergib bietet den Rest erneut an, bis der Block verbraucht ist. Zweimal hintereinander null
// verbrauchte Frames beenden den Lauf mit einem Befund. Danach überschreibt es den Block, denn er
// gilt nur bis zur Rückkehr.
func (t *treiber) uebergib(block *audio.Block) {
	vorher := samples(block)
	pausen := 0

	for ab := 0; ab < block.Frames() && !t.steht; {
		f, err := t.instanz.Verarbeiten(block, ab)
		t.p.keinFehler("gültiger Block", err)

		switch {
		case f.Verbraucht < 0 || f.Verbraucht > block.Frames()-ab:
			t.p.melde("verbraucht %d von %d Frames", f.Verbraucht, block.Frames()-ab)

			t.steht = true
		case f.Verbraucht == 0:
			pausen++

			if f.Bedarf.Grund == "" {
				t.p.melde("null Fortschritt ohne Grund")
			}

			t.steht = pausen > 1 || f.Bedarf.Grund == ""
			if pausen > 1 {
				t.p.melde("zweimal null Fortschritt für denselben Rest: %s", f.Bedarf.Grund)
			}
		default:
			pausen = 0
		}

		if f.Bedarf.Frames < 0 {
			t.p.melde("negativer Bedarf: %d", f.Bedarf.Frames)
		}

		if err != nil || t.steht {
			t.steht = true

			return
		}

		t.puenktlich(f.Ausgaben)

		ab += f.Verbraucht
		t.position += int64(f.Verbraucht)
		t.nimm(f.Ausgaben)
	}

	t.p.gleich("Samples des Blocks", vorher, samples(block))
	ueberschreibe(block)
}

// puenktlich hält Messungen gegen die Latenz des Plans. Die Position ist noch die vor dem Aufruf, der
// sie lieferte: War die Latenz dort schon erreicht, kommt die Messung zu spät.
func (t *treiber) puenktlich(ausgaben []modul.Ausgabe) {
	latenz := t.p.plan.Angaben().Latenz

	for _, a := range ausgaben {
		if a.Art == modul.ArtMessung && a.Start+latenz <= t.position {
			t.p.melde("Messung kommt später als die Latenz %d: %+v", latenz, a)
		}
	}
}

// ueberschreibe füllt den Block mit einem Wert, der von seiner Länge abhängt. Ein Modul, das ihn
// behält, liefert damit bei anderen Blocklängen andere Ergebnisse.
func ueberschreibe(block *audio.Block) {
	werte := slices.Repeat([]float64{1 / float64(block.Frames())}, block.Frames())

	for i := range block.Kanaele() {
		if err := umwandlung.Schreiben(block, i, werte); err != nil {
			panic(err)
		}
	}
}

// schliesse beendet den Lauf und liefert alle Ausgaben.
func (t *treiber) schliesse() []modul.Ausgabe {
	ausgaben, err := t.instanz.Abschliessen()
	t.p.keinFehler("Abschluss", err)
	t.nimm(ausgaben)

	for _, a := range ausgaben {
		if a.Vorbehalt != "" {
			t.p.melde("Abschluss mit Vorbehalt: %+v", a)
		}
	}

	return t.ausgaben
}

func (t *treiber) nimm(ausgaben []modul.Ausgabe) {
	for _, a := range ausgaben {
		if grund := t.mangel(a); grund != "" {
			t.p.melde("%s: %+v", grund, a)
		}

		t.ereignisse[a.Ereignis] = true
	}

	t.ausgaben = append(t.ausgaben, ausgaben...)
}

func (t *treiber) mangel(a modul.Ausgabe) string {
	switch {
	case a.Ereignis == "" || t.ereignisse[a.Ereignis]:
		return "Ereigniskennung fehlt oder kommt mehrfach vor"
	case a.Art != modul.ArtMessung && a.Art != modul.ArtLuecke:
		return "unbekannte Art"
	case a.Start < t.start || a.Ende < a.Start || a.Ende > t.position:
		return fmt.Sprintf("Intervall liegt nicht in [%d,%d)", t.start, t.position)
	case a.Kanal != modul.OhneKanal && (a.Kanal < 0 || a.Kanal >= t.p.probe.Eingang.Kanaele):
		return "Kanal besteht nicht"
	case slices.ContainsFunc(a.Werte, fehlerhaft):
		return "Messwert ohne Name, nicht endlich oder Status passt nicht zum Grund"
	default:
		return ""
	}
}

func fehlerhaft(w modul.Messwert) bool {
	if w.Name == "" || math.IsNaN(w.Zahl) || math.IsInf(w.Zahl, 0) {
		return true
	}

	if w.Status == modul.StatusGueltig {
		return w.Grund != ""
	}

	return w.Status != modul.StatusUndefiniert || w.Grund == "" || w.Zahl != 0
}
