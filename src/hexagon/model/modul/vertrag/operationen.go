package vertrag

import (
	"errors"
	"maps"
	"math"
	"slices"
	"strings"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
)

const (
	grundAbbruch = "Vertragstest"
	dauerLuecke  = 5
	// mindestlaenge deckt auch Module ab, die ihre Latenz zu klein angeben.
	mindestlaenge = 4096
)

// laenge reicht für mehrere Messintervalle und einen Rest.
func (p *pruefer) laenge() int64 { return max(3*p.plan.Angaben().Latenz+64, mindestlaenge) }

// mitte liegt innerhalb eines Messintervalls, sofern es länger als ein Frame ist.
func (p *pruefer) mitte() int64 { return p.plan.Angaben().Latenz*3/2 + 1 }

// frisch liefert die Ausgaben eines eigenen Laufs über [start,ende).
func (p *pruefer) frisch(start, ende int64, s signal) []modul.Ausgabe {
	return p.starte(start, s).bis(ende, 1024).schliesse()
}

// ohneKennung liefert die Ausgaben ohne Ereigniskennung. Module vergeben sie frei, auch fortlaufend
// über eine Lücke hinweg.
func ohneKennung(ausgaben []modul.Ausgabe) []modul.Ausgabe {
	kopie := make([]modul.Ausgabe, len(ausgaben))
	for i, a := range ausgaben {
		a.Ereignis = ""
		kopie[i] = a
	}

	return kopie
}

// intervalle liefert Art, Kanal und Intervall der Ausgaben, verschoben um den Versatz.
func intervalle(ausgaben []modul.Ausgabe, versatz int64) []modul.Ausgabe {
	kopie := make([]modul.Ausgabe, len(ausgaben))
	for i, a := range ausgaben {
		kopie[i] = modul.Ausgabe{Art: a.Art, Kanal: a.Kanal, Start: a.Start + versatz, Ende: a.Ende + versatz}
	}

	return kopie
}

// messungen verlangt Messungen für jeden Kanal oder für alle gemeinsam, sofern die Probe keine
// Ausnahme nennt.
func (p *pruefer) messungen(ausgaben []modul.Ausgabe) {
	if p.probe.OhneMessung {
		return
	}

	gemessen := map[int]bool{}

	for _, a := range ausgaben {
		if a.Art == modul.ArtMessung {
			gemessen[a.Kanal] = true
		}
	}

	for kanal := range p.probe.Eingang.Kanaele {
		if !gemessen[kanal] && !gemessen[modul.OhneKanal] {
			p.melde("Kanal %d ohne Messung", kanal)
		}
	}
}

func (p *pruefer) profil() {
	profil := p.modul.Profil()
	p.gleich("zweite Abfrage", profil, p.modul.Profil())

	if profil.Kennung == "" || profil.Name == "" || profil.Version == "" {
		p.melde("Kennung, Name oder Version fehlt")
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

	p.parameter(profil.Parameter)
	p.anzeige(profil)
}

// anzeige prüft, dass die Namen der Parameter eindeutig sind und jede Bedingung mindestens zwei nennt.
func (p *pruefer) anzeige(profil modul.Profil) {
	namen := map[string]bool{}

	for _, parameter := range profil.Parameter {
		if parameter.Name == "" || namen[parameter.Name] {
			p.melde("Parameter ohne eindeutigen Namen: %+v", parameter)
		}

		namen[parameter.Name] = true
	}

	delete(namen, "")

	for _, bedingung := range profil.Bedingungen {
		if genannte(bedingung, slices.Collect(maps.Keys(namen))) < 2 {
			p.melde("Bedingung nennt keine zwei Parameter mit Namen: %q", bedingung)
		}
	}
}

// genannte zählt die Namen im Text ohne Rücksicht auf Groß- und Kleinschreibung. Der längste zählt
// zuerst, ein Name innerhalb eines anderen zählt dort nicht mit.
func genannte(text string, namen []string) int {
	slices.SortFunc(namen, func(a, b string) int { return len(b) - len(a) })

	rest, anzahl := strings.ToLower(text), 0

	for _, name := range namen {
		ohne := strings.ReplaceAll(rest, strings.ToLower(name), "|")
		if ohne != rest {
			anzahl++
		}

		rest = ohne
	}

	return anzahl
}

func (p *pruefer) parameter(liste []modul.Parameter) {
	schluessel := map[string]bool{}

	for _, parameter := range liste {
		if parameter.Schluessel == "" || parameter.Einheit == "" || schluessel[parameter.Schluessel] {
			p.melde("Parameter ohne Einheit oder ohne eindeutigen Schlüssel: %+v", parameter)
		}

		// Die Verneinung weist auch NaN ab.
		if !(parameter.Vorgabe >= parameter.Kleinster && parameter.Vorgabe <= parameter.Groesster) {
			p.melde("Vorgabe außerhalb der eigenen Grenzen: %+v", parameter)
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

// umfang vergleicht die Angabe des Plans mit Läufen verschiedener Länge und verlangt, dass sie mit der
// Länge nicht kleiner wird: bis zur Probenlänge an jedem Frame, darüber um jede Verdopplung.
func (p *pruefer) umfang() {
	latenz := p.plan.Angaben().Latenz
	laengen := []int64{0, 1, 2, latenz, latenz + 1, p.mitte(), mindestlaenge, p.laenge(), 3 * p.laenge()}
	slices.Sort(laengen)

	for _, frames := range slices.Compact(laengen) {
		p.ausreichend(frames, signalA)
		p.ausreichend(frames, signalB)
	}

	var vorher modul.Umfang

	wachsend := func(frames int64) {
		u := p.plan.Umfang(frames)
		if u.Ausgaben < vorher.Ausgaben || u.Werte < vorher.Werte {
			p.melde("bei %d Frames %+v nach %+v bei weniger Frames", frames, u, vorher)
		}

		vorher = u
	}

	for frames := range p.laenge() + 1 {
		wachsend(frames)
	}

	for frames := 2 * p.laenge(); frames < 1<<40; frames *= 2 {
		wachsend(frames - 1)
		wachsend(frames)
		wachsend(frames + 1)
	}
}

// ausreichend verlangt, dass ein Lauf höchstens den angegebenen Umfang liefert.
func (p *pruefer) ausreichend(frames int64, s signal) {
	var ist modul.Umfang
	for _, a := range p.frisch(0, frames, s) {
		ist.Ausgaben++
		ist.Werte += int64(len(a.Werte))
	}

	if soll := p.plan.Umfang(frames); ist.Ausgaben > soll.Ausgaben || ist.Werte > soll.Werte {
		p.melde("bei %d Frames angegeben %+v, geliefert %+v", frames, soll, ist)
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

	// Dasselbe Signal beginnt später. Werte dürfen die Position enthalten und bleiben außen vor.
	const versatz = 1000

	t := p.starte(versatz, signalA)
	t.ursprung = versatz
	spaeter := t.bis(versatz+p.laenge(), 1024).schliesse()
	p.gleich("Intervalle bei späterem Start", intervalle(soll, versatz), intervalle(spaeter, 0))
}

func (p *pruefer) verarbeiten() {
	soll := p.frisch(0, p.laenge(), signalA)
	p.messungen(soll)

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
		f, err := t.instanz.Verarbeiten(neuerBlock(ort, kanaele, 4, signalB, 0), ab)
		p.eingabefehler(was, err)

		if f.Verbraucht != 0 || len(f.Ausgaben) > 0 {
			p.melde("%s: Fehler mit Verbrauch oder Ausgaben: %+v", was, f)
		}
	}

	ort := p.ort(t.position)
	versuch("Index vor dem Block", ort, kanaele, -1)
	versuch("Index hinter dem Block", ort, kanaele, 4)
	versuch("Frame doppelt", p.ort(t.position-1), kanaele, 0)
	versuch("Position übersprungen", p.ort(t.position+1), kanaele, 0)
	versuch("Index überspringt einen Frame", ort, kanaele, 1)

	andere := kanaele - 1
	if andere == 0 {
		andere = 2
	}

	versuch("andere Kanalzahl", ort, andere, 0)

	fremde := fremdeOrte(ort)
	for _, was := range slices.Sorted(maps.Keys(fremde)) {
		versuch(was, fremde[was], kanaele, 0)
	}
}

// fremdeOrte liefert gültige Orte an derselben Position, die nicht zum Lauf gehören.
func fremdeOrte(ort audio.Ort) map[string]audio.Ort {
	abschnitt, strom, rate := ort, ort, ort
	abschnitt.Abschnitt = "1"
	strom.Strom = "fremd"

	if rate.Rate++; rate.Rate > audio.GroessteRate {
		rate.Rate = audio.KleinsteRate
	}

	return map[string]audio.Ort{"anderer Abschnitt": abschnitt, "anderer Strom": strom, "andere Rate": rate}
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

	falsch := fremdeOrte(p.ort(beginn))
	falsch["vor der Position"] = p.ort(beginn - 1)
	falsch["hinter der Position"] = p.ort(beginn + 1)

	for _, was := range slices.Sorted(maps.Keys(falsch)) {
		_, err := t.instanz.Luecke(neueLuecke(falsch[was]))
		p.eingabefehler(was, err)
	}

	_, err := t.instanz.Luecke(audio.Luecke{})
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

	// Derselbe Treiber läuft weiter, damit Kennungen über die Lücke hinweg eindeutig bleiben.
	t.start, t.signal = ende, signalA
	vorher := len(t.ausgaben)
	danach := t.bis(ende+p.laenge(), 1024).schliesse()[vorher:]
	soll := p.frisch(ende, ende+p.laenge(), signalA)
	p.gleich("Ausgaben nach der Lücke", ohneKennung(soll), ohneKennung(danach))
}

// teilstand verlangt mitten im Messintervall Ausgaben, sofern die Probe keine Ausnahme nennt.
func (p *pruefer) teilstand(ausgaben []modul.Ausgabe) {
	if len(ausgaben) == 0 && !p.probe.OhneTeilstand {
		p.melde("kein Teilstand bei Frame %d", p.mitte())
	}
}

// beendet verlangt, dass ein beendeter Lauf nichts mehr annimmt und nichts mehr liefert.
func (p *pruefer) beendet(t *treiber) {
	f, err := t.instanz.Verarbeiten(neuerBlock(p.ort(t.position), p.probe.Eingang.Kanaele, 4, signalA, 0), 0)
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
	vorher := len(t.ausgaben)
	p.teilstand(t.schliesse()[vorher:])
	p.beendet(t)
}

func (p *pruefer) abbrechen() {
	t := p.starte(0, signalA).bis(p.mitte(), 7)

	_, err := t.instanz.Abbrechen("", t.position)
	p.eingabefehler("Abbruch ohne Grund", err)

	_, err = t.instanz.Abbrechen(grundAbbruch, t.position-1)
	p.eingabefehler("Abbruch vor der Position", err)

	_, err = t.instanz.Abbrechen(grundAbbruch, t.position+1)
	p.eingabefehler("Abbruch hinter der Position", err)

	ausgaben, err := t.instanz.Abbrechen(grundAbbruch, t.position)
	p.keinFehler("gültiger Abbruch", err)
	p.teilstand(ausgaben)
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

	t := p.starte(0, signalA).bis(p.mitte(), 7)
	p.falscheOrte("ungültiger Ort", t.instanz.Zuruecksetzen)
	p.gleich("Lauf nach abgelehntem Zurücksetzen", soll, t.bis(p.laenge(), 7).schliesse())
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
