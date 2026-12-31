package vertrag

import (
	"errors"
	"maps"
	"math"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
)

const (
	grundAbbruch = "Vertragstest"
	dauerLuecke  = 5
)

// laenge reicht für mehrere Messintervalle und einen Rest.
func (p *pruefer) laenge() int64 { return 3*p.plan.Angaben().Latenz + 64 }

// mitte liegt innerhalb eines Messintervalls, sofern es länger als ein Frame ist.
func (p *pruefer) mitte() int64 { return p.plan.Angaben().Latenz*3/2 + 1 }

// frisch liefert die Ausgaben eines eigenen Laufs über [start,ende).
func (p *pruefer) frisch(start, ende int64, s signal) []modul.Ausgabe {
	return p.starte(start, s).bis(ende, 1024).schliesse()
}

func (p *pruefer) profil() {
	profil := p.modul.Profil()
	p.gleich("zweite Abfrage", profil, p.modul.Profil())

	if profil.Kennung == "" || profil.Version == "" {
		p.melde("Kennung oder Version fehlt")
	}

	if !profil.Samplefaehig || len(profil.Abhaengigkeiten) > 0 {
		p.melde("dieser Test kennt nur samplefähige Module ohne Abhängigkeiten")
	}

	richtungen := map[modul.Richtung]bool{}

	for _, a := range profil.Anschluesse {
		richtungen[a.Richtung] = true

		if a.Name == "" || a.Einheit == "" {
			p.melde("Anschluss ohne Name oder Einheit: %+v", a)
		}
	}

	if !richtungen[modul.Eingehend] || !richtungen[modul.Ausgehend] {
		p.melde("Anschluss für Eingang oder Ausgang fehlt")
	}

	schluessel := map[string]bool{}

	for _, parameter := range profil.Parameter {
		if parameter.Schluessel == "" || parameter.Einheit == "" || schluessel[parameter.Schluessel] {
			p.melde("Parameter ohne Einheit oder ohne eindeutigen Schlüssel: %+v", parameter)
		}

		schluessel[parameter.Schluessel] = true
	}
}

func (p *pruefer) planen() {
	plan, err := p.modul.Planen(p.probe.Eingang, p.probe.Werte)
	p.keinFehler("gültige Probe", err)

	if err != nil || plan == nil {
		return
	}

	p.plan = plan

	angaben := plan.Angaben()
	p.gleich("Eingang des Plans", p.probe.Eingang, angaben.Eingang)

	soll := map[string]float64{}
	for _, parameter := range p.modul.Profil().Parameter {
		soll[parameter.Schluessel] = parameter.Vorgabe
	}

	maps.Copy(soll, p.probe.Werte)
	p.gleich("wirksame Werte", soll, angaben.Werte)

	clear(angaben.Werte)
	p.gleich("Werte nach Änderung der Rückgabe", soll, plan.Angaben().Werte)

	if angaben.Latenz < 0 || angaben.Speicher < 0 {
		p.melde("Latenz oder Speicher negativ: %+v", angaben)
	}

	p.unzulaessig()
}

// unzulaessig leitet die Fälle aus den Grenzen des Profils ab.
func (p *pruefer) unzulaessig() {
	profil := p.modul.Profil()

	for _, rate := range []int{profil.Raten.Kleinster - 1, profil.Raten.Groesster + 1} {
		p.abgelehnt(modul.SchluesselRate, modul.Eingang{Rate: rate, Kanaele: p.probe.Eingang.Kanaele}, p.probe.Werte)
	}

	for _, kanaele := range []int{profil.Kanaele.Kleinster - 1, profil.Kanaele.Groesster + 1} {
		p.abgelehnt(modul.SchluesselKanaele, modul.Eingang{Rate: p.probe.Eingang.Rate, Kanaele: kanaele}, p.probe.Werte)
	}

	mit := func(schluessel string, wert float64) map[string]float64 {
		werte := maps.Clone(p.probe.Werte)
		if werte == nil {
			werte = map[string]float64{}
		}

		werte[schluessel] = wert

		return werte
	}

	p.abgelehnt("unbekannt", p.probe.Eingang, mit("unbekannt", 1))

	for _, parameter := range profil.Parameter {
		werte := []float64{math.NaN(), math.Inf(1), parameter.Kleinster - 1, parameter.Groesster + 1}
		if parameter.Ganzzahlig {
			werte = append(werte, parameter.Kleinster+0.5)
		}

		for _, wert := range werte {
			p.abgelehnt(parameter.Schluessel, p.probe.Eingang, mit(parameter.Schluessel, wert))
		}
	}
}

func (p *pruefer) abgelehnt(schluessel string, eingang modul.Eingang, werte map[string]float64) {
	_, err := p.modul.Planen(eingang, werte)

	var f modul.Konfigurationsfehler
	if !errors.As(err, &f) || f.Schluessel != schluessel || f.Modul != p.modul.Profil().Kennung || f.Grund == "" {
		p.melde("%+v mit %v: Soll Konfigurationsfehler zu %s, Ist %v", eingang, werte, schluessel, err)
	}
}

func (p *pruefer) falscheOrte(was string, versuch func(audio.Ort) error) {
	for _, aendere := range []func(*audio.Ort){
		func(o *audio.Ort) { o.Strom = "" },
		func(o *audio.Ort) { o.Abschnitt = "" },
		func(o *audio.Ort) { o.Start = -1 },
		func(o *audio.Ort) { o.Rate++ },
	} {
		ort := p.ort(0)
		aendere(&ort)
		p.eingabefehler(was, versuch(ort))
	}
}

func (p *pruefer) starten() {
	p.falscheOrte("ungültiger Ort", func(ort audio.Ort) error {
		_, err := p.plan.Starten(ort)

		return err
	})

	soll := p.frisch(0, p.laenge(), signalA)
	p.frisch(0, p.laenge(), signalB)
	p.gleich("zweite Instanz desselben Plans", soll, p.frisch(0, p.laenge(), signalA))

	spaeter := p.frisch(1000, 1000+p.laenge(), signalA)
	if len(spaeter) != len(soll) {
		p.melde("Start bei Frame 1000 liefert %d statt %d Ausgaben", len(spaeter), len(soll))
	}
}

func (p *pruefer) verarbeiten() {
	soll := p.frisch(0, p.laenge(), signalA)

	for _, laengen := range [][]int{{1}, {63, 961, 1}, {5, 6}, {audio.LaengsterBlock}} {
		p.gleich("andere Blocklängen", soll, p.starte(0, signalA).bis(p.laenge(), laengen...).schliesse())
	}

	// Abgelehnte Übergaben ändern den Lauf nicht.
	t := p.starte(0, signalA).bis(p.mitte(), 7)
	p.falscheBloecke(t)
	p.gleich("Lauf nach abgelehnten Blöcken", soll, t.bis(p.laenge(), 7).schliesse())
}

func (p *pruefer) falscheBloecke(t *treiber) {
	kanaele := p.probe.Eingang.Kanaele

	versuch := func(was string, ort audio.Ort, kanaele, ab int) {
		f, err := t.instanz.Verarbeiten(neuerBlock(ort, kanaele, 4, signalB), ab)
		p.eingabefehler(was, err)

		if f.Verbraucht != 0 || len(f.Ausgaben) > 0 {
			p.melde("%s: Fehler mit Verbrauch oder Ausgaben: %+v", was, f)
		}
	}

	ort := p.ort(t.position)
	versuch("Index vor dem Block", ort, kanaele, -1)
	versuch("Index hinter dem Block", ort, kanaele, 4)
	versuch("Frame doppelt", ort, kanaele, 1)
	versuch("Position übersprungen", p.ort(t.position+1), kanaele, 0)

	andere := kanaele - 1
	if andere == 0 {
		andere = 2
	}

	versuch("andere Kanalzahl", ort, andere, 0)

	fremd := ort
	fremd.Abschnitt = "1"
	versuch("anderer Abschnitt", fremd, kanaele, 0)

	fremd = ort
	fremd.Strom = "fremd"
	versuch("anderer Strom", fremd, kanaele, 0)

	fremd = ort
	if fremd.Rate++; fremd.Rate > audio.GroessteRate {
		fremd.Rate = audio.KleinsteRate
	}

	versuch("andere Rate", fremd, kanaele, 0)
}

func neueLuecke(ort audio.Ort) audio.Luecke {
	luecke, err := audio.NeueLuecke(ort, dauerLuecke)
	if err != nil {
		panic(err)
	}

	return luecke
}

func (p *pruefer) luecke() {
	beginn := p.mitte()
	ende := beginn + dauerLuecke
	t := p.starte(0, signalB).bis(beginn, 7)

	_, err := t.instanz.Luecke(neueLuecke(p.ort(beginn + 1)))
	p.eingabefehler("Lücke an falscher Position", err)

	_, err = t.instanz.Luecke(audio.Luecke{})
	p.eingabefehler("Lücke ohne Inhalt", err)

	ausgaben, err := t.instanz.Luecke(neueLuecke(p.ort(beginn)))
	p.keinFehler("gültige Lücke", err)

	markiert := 0

	for _, a := range ausgaben {
		switch {
		case a.Art == modul.ArtLuecke && a.Start == beginn && a.Ende == ende:
			markiert++
		case a.Ende > beginn:
			p.melde("Ausgabe reicht in die Lücke: %+v", a)
		}
	}

	if markiert != 1 {
		p.melde("Intervall [%d,%d) ist %d-mal statt einmal markiert", beginn, ende, markiert)
	}

	t.position = ende
	t.nimm(ausgaben)

	danach := p.fuehre(t.instanz, ende, signalA).bis(ende+p.laenge(), 1024).schliesse()
	p.gleich("Ausgaben nach der Lücke", p.frisch(ende, ende+p.laenge(), signalA), danach)
}

// beendet verlangt, dass ein beendeter Lauf nichts mehr annimmt und nichts mehr liefert.
func (p *pruefer) beendet(t *treiber) {
	f, err := t.instanz.Verarbeiten(neuerBlock(p.ort(t.position), p.probe.Eingang.Kanaele, 4, signalA), 0)
	p.zustandsfehler("Verarbeiten nach dem Ende", err)

	if f.Verbraucht != 0 {
		p.melde("Verbrauch nach dem Ende: %d", f.Verbraucht)
	}

	_, err = t.instanz.Luecke(neueLuecke(p.ort(t.position)))
	p.zustandsfehler("Lücke nach dem Ende", err)

	ausgaben, err := t.instanz.Abschliessen()
	p.ohneAusgabe("erneuter Abschluss", ausgaben, err)

	ausgaben, err = t.instanz.Abbrechen(grundAbbruch, t.position)
	p.ohneAusgabe("Abbruch nach dem Ende", ausgaben, err)
}

func (p *pruefer) abschliessen() {
	leer := p.starte(0, signalA)
	leer.schliesse()
	p.beendet(leer)

	t := p.starte(0, signalA).bis(p.mitte(), 7)
	t.schliesse()
	p.beendet(t)
}

func (p *pruefer) abbrechen() {
	t := p.starte(0, signalA).bis(p.mitte(), 7)

	_, err := t.instanz.Abbrechen("", t.position)
	p.eingabefehler("Abbruch ohne Grund", err)

	_, err = t.instanz.Abbrechen(grundAbbruch, t.position+1)
	p.eingabefehler("Abbruch an falscher Position", err)

	ausgaben, err := t.instanz.Abbrechen(grundAbbruch, t.position)
	p.keinFehler("gültiger Abbruch", err)
	t.nimm(ausgaben)

	for _, a := range ausgaben {
		if a.Vorbehalt != grundAbbruch {
			p.melde("Teilstand ohne Grund als Vorbehalt: %+v", a)
		}
	}

	p.beendet(t)
}

func (p *pruefer) zuruecksetzen() {
	soll := p.frisch(0, p.laenge(), signalA)

	for was, ende := range map[string]func(*treiber){
		"aus laufendem Auftrag": func(*treiber) {},
		"nach Abschluss":        func(t *treiber) { t.schliesse() },
		"nach Abbruch": func(t *treiber) {
			_, err := t.instanz.Abbrechen(grundAbbruch, t.position)
			p.keinFehler("Abbruch", err)
		},
	} {
		t := p.starte(500, signalB).bis(500+p.mitte(), 7)
		ende(t)
		p.keinFehler(was, t.instanz.Zuruecksetzen(p.ort(0)))
		p.gleich(was, soll, p.fuehre(t.instanz, 0, signalA).bis(p.laenge(), 1024).schliesse())
	}

	p.falscheOrte("ungültiger Ort", p.starte(0, signalA).instanz.Zuruecksetzen)
}

func (p *pruefer) gleichzeitig() {
	a, b := p.starte(0, signalA), p.starte(0, signalB)
	for i := int64(1); i <= 10; i++ {
		a.bis(p.laenge()*i/10, 7)
		b.bis(p.laenge()*i/10, 11)
	}

	p.gleich("erste Instanz", p.frisch(0, p.laenge(), signalA), a.schliesse())
	p.gleich("zweite Instanz", p.frisch(0, p.laenge(), signalB), b.schliesse())
}
