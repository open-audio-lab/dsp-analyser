// Package vertrag enthält den Vertragstest für die Driven Ports aus SPEC-044. Jeder Adapter ruft die
// Prüfung seines Ports aus seiner Testdatei auf, nur Testdateien importieren dieses Paket (ADR-0005).
//
// Das Paket gehört nicht zur öffentlichen API (ADR-0001).
//
// GRENZE: Jeder Auftrag erhält weniger als zehn kurze Datensätze mit Messungen, Lücke und Abschluss.
// Speichergrenzen und gleichzeitige Zugriffe prüft der Adapter selbst. Wie ein Ziel seine Ausgabe
// schreibt, sieht der Test nur über den Ergebnisleser. Die Reihenfolge der Werte in einem Datensatz ist
// frei, denn SPEC-003 führt sie nach Namen. Lücken mit Kanal oder Werten und technische Fehler außerhalb
// des Abschlusses kommen nicht vor.
package vertrag

import (
	"errors"
	"fmt"
	"iter"
	"reflect"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driven"
)

// Ergebnisaufbau ist ein Ergebnisziel mit dem Leser, der seinen Stand liefert, und den Störungen, die
// der Test auslöst.
type Ergebnisaufbau struct {
	Ziel  driven.Ergebnisziel
	Leser driven.Ergebnisleser
	// Anlage legt weitere Stände desselben Ziels an. Fehlt sie, ist Ergebnisprobe.OhneAnlage gesetzt.
	Anlage driven.Ergebnisanlage
	// Rueckstau lässt das Ziel den nächsten Datensatz einmal zurückweisen. Fehlt die Funktion, ist
	// Ergebnisprobe.OhneRueckstau gesetzt.
	Rueckstau func()
	// Ausfall lässt das Ziel für den Auftrag ab dem nächsten Datensatz ausfallen.
	Ausfall func(auftrag string)
}

// Ergebnisprobe nennt, wie ein Ziel entsteht und wovon es ausgenommen ist.
type Ergebnisprobe struct {
	// Neu liefert ein eigenes Ziel, das die genannten Aufträge annimmt und noch keinen Datensatz hat.
	Neu func(auftraege ...string) Ergebnisaufbau
	// OhneAnlage gilt für Ziele ohne eigene Ablage, die keinen Stand anlegen.
	OhneAnlage bool
	// OhneRueckstau gilt für Ziele, die nie Rückstau melden.
	OhneRueckstau bool
	// OhneStandNachAusfall gilt für Ziele, bei denen nur das Entfernen des Stands zum Ausfall führt.
	OhneStandNachAusfall bool
	// GemeinsamerAusfall gilt für Ziele, deren Aufträge einen Ausgabestrom teilen. Ein Ausfall trifft
	// dann alle Aufträge.
	GemeinsamerAusfall bool
}

// PruefeErgebnisziel meldet jeden Befund als Testfehler.
func PruefeErgebnisziel(t testing.TB, probe Ergebnisprobe) {
	t.Helper()

	for _, befund := range ErgebniszielBefunde(probe) {
		t.Error(befund)
	}
}

// ErgebniszielBefunde liefert je Verstoß eine Zeile, die mit der geprüften Zusage beginnt.
func ErgebniszielBefunde(probe Ergebnisprobe) []string {
	p := &pruefer{probe: probe}

	p.fall("Anlage", p.anlage)
	p.fall("Ersetzen", p.ersetzen)
	p.fall("Bestätigung", p.bestaetigung)
	p.fall("Abschluss", p.abschluss)
	p.fall("Rückstau", p.rueckstau)
	p.fall("Schreibfehler", p.schreibfehler)
	p.fall("Sicht", p.sicht)

	return p.befunde
}

const (
	auftragA = "a"
	auftragB = "b"
	auftragC = "c"
)

// messung liefert einen Datensatz, der sich in jedem Feld nach Auftrag oder Nummer richtet, soweit
// SPEC-003 das zulässt. Der Wert 0,1 ist mit 32 Bit nicht darstellbar.
func messung(auftrag string, nummer, revision int) ergebnis.Datensatz {
	return ergebnis.Datensatz{
		Auftrag: auftrag, Modul: "modul-" + auftrag, Ereignis: strconv.Itoa(nummer), Revision: revision,
		Art: modul.ArtMessung, Abschnitt: "abschnitt-" + auftrag,
		Start: int64(nummer) * 10, Ende: int64(nummer)*10 + 10, Rate: 48_000 + nummer, Kanal: nummer,
		Ausfuehrung: ergebnis.Ausgefuehrt, Endgueltig: revision == 2,
		Werte: []modul.Messwert{
			modul.Gueltig("wert", "FS", float64(nummer+revision)+0.1),
			modul.Undefiniert("pegel", "dBFS", "Grund "+auftrag),
			modul.Gueltig("null", "FS", 0),
		},
	}
}

// ohneWerte liefert einen Datensatz zu allen Kanälen, den eine Lücke oder ein nicht ausgeführtes Modul
// hinterlässt.
func ohneWerte(auftrag string, nummer int, art modul.Art, ausfuehrung ergebnis.Ausfuehrung) ergebnis.Datensatz {
	d := messung(auftrag, nummer, 0)
	d.Art, d.Ausfuehrung, d.Kanal, d.Werte = art, ausfuehrung, modul.OhneKanal, nil

	return d
}

func abschluss(auftrag string, art ergebnis.Abschluss) ergebnis.Datensatz {
	ausfuehrung := ergebnis.Ausgefuehrt
	if art == ergebnis.Fehlerhaft {
		ausfuehrung = ergebnis.TechnischerFehler
	}

	return ergebnis.Datensatz{
		Auftrag: auftrag, Modul: "job", Ereignis: "completion", Art: ergebnis.ArtAbschluss, Abschnitt: "0",
		Ende: 40, Rate: 48_000, Kanal: modul.OhneKanal, Ausfuehrung: ausfuehrung, Endgueltig: true,
		Werte: []modul.Messwert{modul.Gueltig("modules", "1", 1)}, Abschluss: art,
	}
}

type pruefer struct {
	probe   Ergebnisprobe
	zusage  string
	befunde []string
}

// fall prüft eine Zusage. Ein Abbruch des Ziels ist ein Befund.
func (p *pruefer) fall(zusage string, pruefung func()) {
	p.zusage = zusage

	defer func() {
		if grund := recover(); grund != nil {
			p.melde("Ziel bricht ab: %v", grund)
		}
	}()

	pruefung()
}

func (p *pruefer) melde(form string, werte ...any) {
	p.befunde = append(p.befunde, p.zusage+": "+fmt.Sprintf(form, werte...))
}

// anlage verlangt einen leeren Stand zu einem neuen Auftrag. Ein vorhandener Stand bleibt unverändert, ob leer,
// gefüllt oder abgeschlossen.
func (p *pruefer) anlage() {
	l := p.beginne(auftragA)

	switch {
	case p.probe.OhneAnlage && l.Anlage != nil:
		p.melde("Probe nennt eine Anlage und nimmt sie zugleich aus")

		return
	case p.probe.OhneAnlage:
		return
	case l.Anlage == nil:
		p.melde("Probe nennt keine")

		return
	}

	lehneAnlageAb := func(was string) {
		if err := l.Anlage.Eroeffne(auftragA, ""); !errors.As(err, new(ergebnis.Ausgabefehler)) {
			p.melde("%s Stand: Soll Ausgabefehler, Ist %v", was, err)
		}

		l.stimmt("nach erneuter Anlage")
	}

	lehneAnlageAb("leerer")
	l.uebernimm(messung(auftragA, 1, 0))
	lehneAnlageAb("gefüllter")

	if err := l.Anlage.Eroeffne(auftragB, ""); err != nil {
		p.melde("neuer Auftrag abgelehnt: %v", err)

		return
	}

	l.soll[auftragB] = nil
	l.stimmt("nach Anlage eines weiteren Auftrags")
	l.uebernimm(messung(auftragB, 1, 0))

	l.uebernimm(abschluss(auftragA, ergebnis.Vollstaendig))
	lehneAnlageAb("abgeschlossener")
}

// ersetzen verlangt, dass der neue Stand an die Stelle des genannten tritt und ein dritter unberührt bleibt.
// Nach einer Ablehnung bestehen alle Stände weiter.
func (p *pruefer) ersetzen() {
	l := p.beginne(auftragA, auftragB)
	if p.probe.OhneAnlage || l.Anlage == nil {
		return
	}

	l.uebernimm(messung(auftragA, 1, 0))
	l.uebernimm(abschluss(auftragA, ergebnis.Vollstaendig))
	l.uebernimm(messung(auftragB, 1, 0))

	for was, paar := range map[string][2]string{
		"unbekannter Auftrag": {auftragC, "unbekannt"}, "vorhandener Stand als neuer": {auftragB, auftragA},
	} {
		if err := l.Anlage.Eroeffne(paar[0], paar[1]); !errors.As(err, new(ergebnis.Ausgabefehler)) {
			p.melde("%s: Soll Ausgabefehler, Ist %v", was, err)
		}

		l.stimmt(was)
	}

	if _, vorhanden := l.Leser.Stand(auftragC); vorhanden {
		p.melde("Stand trotz Ablehnung")
	}

	alt, _ := l.Leser.Stand(auftragA)

	if err := l.Anlage.Eroeffne(auftragC, auftragA); err != nil {
		p.melde("abgelehnt: %v", err)

		return
	}

	l.gleich("frühere Sicht auf den ersetzten Stand", l.soll[auftragA], alt)
	delete(l.soll, auftragA)

	if _, vorhanden := l.Leser.Stand(auftragA); vorhanden {
		p.melde("ersetzter Stand besteht")
	}

	l.soll[auftragC] = nil
	lehneAb[ergebnis.Ausgabefehler](l, "Datensatz zum ersetzten Auftrag", messung(auftragA, 2, 0))
	l.uebernimm(messung(auftragC, 1, 0))
	l.uebernimm(messung(auftragB, 2, 0))
}

// bestaetigung mischt zwei Aufträge, mehrere Revisionen und Datensätze ohne Werte und ohne Kanal. Nach
// jeder Übernahme steht genau das Bestätigte im Stand.
func (p *pruefer) bestaetigung() {
	l := p.beginne(auftragA, auftragB)
	l.stimmt("vor dem ersten Datensatz")

	if _, vorhanden := l.Leser.Stand("unbekannt"); vorhanden {
		p.melde("Stand zu einem unbekannten Auftrag")
	}

	for _, d := range []ergebnis.Datensatz{
		messung(auftragA, 1, 0), messung(auftragB, 1, 0), messung(auftragA, 0, 0), messung(auftragA, 1, 1),
		messung(auftragB, 2, 0), messung(auftragA, 2, 0), messung(auftragA, 1, 2),
		ohneWerte(auftragA, 4, modul.ArtLuecke, ergebnis.Ausgefuehrt),
		ohneWerte(auftragA, 5, modul.ArtMessung, ergebnis.NichtAusgefuehrt),
	} {
		l.uebernimm(d)
	}

	l.uebernimm(abschluss(auftragA, ergebnis.Vollstaendig))
	l.uebernimm(messung(auftragB, 3, 0))
	l.uebernimm(abschluss(auftragB, ergebnis.Abgebrochen))
}

// abschluss verlangt, dass ein beendeter Auftrag nichts mehr annimmt, auch keinen zweiten Abschluss.
func (p *pruefer) abschluss() {
	for _, art := range []ergebnis.Abschluss{
		ergebnis.Vollstaendig, ergebnis.Unvollstaendig, ergebnis.Abgebrochen, ergebnis.Fehlerhaft,
	} {
		l := p.beginne(auftragA)
		l.uebernimm(abschluss(auftragA, art))

		for _, d := range []ergebnis.Datensatz{messung(auftragA, 1, 0), abschluss(auftragA, art)} {
			lehneAb[modul.Zustandsfehler](l, string(d.Art)+" nach "+string(art), d)
		}
	}
}

// rueckstau folgt der Vertragsprobe aus SPEC-044: Die zurückgewiesene Revision steht nach dem zweiten
// Angebot genau einmal im Stand. Das gilt auch für den Abschluss.
func (p *pruefer) rueckstau() {
	l := p.beginne(auftragA)

	switch {
	case p.probe.OhneRueckstau && l.Rueckstau != nil:
		p.melde("Probe löst Rückstau aus und nimmt ihn zugleich aus")

		return
	case p.probe.OhneRueckstau:
		return
	case l.Rueckstau == nil:
		p.melde("Probe kann ihn nicht auslösen")

		return
	}

	for _, d := range []ergebnis.Datensatz{
		messung(auftragA, 1, 0), messung(auftragA, 1, 1), abschluss(auftragA, ergebnis.Vollstaendig),
	} {
		l.Rueckstau()
		lehneAb[ergebnis.Rueckstau](l, "erstes Angebot", d)
		l.uebernimm(d)
	}
}

// schreibfehler lässt das Ziel bei einer Messung und nach der Vertragsprobe aus SPEC-044 beim Abschluss
// ausfallen.
func (p *pruefer) schreibfehler() {
	p.ausfallBei(messung(auftragA, 2, 0))
	p.ausfallBei(abschluss(auftragA, ergebnis.Vollstaendig))
}

// ausfallBei verlangt, dass ein ausgefallenes Ziel ausgefallen bleibt und das Bestätigte nicht
// verändert. Frühere Sichten bleiben unberührt. Ein anderer Auftrag läuft weiter oder fällt bei
// GemeinsamerAusfall ebenso aus.
func (p *pruefer) ausfallBei(erster ergebnis.Datensatz) {
	l := p.beginne(auftragA, auftragB)
	if l.Ausfall == nil {
		p.melde("Probe kann ihn nicht auslösen")

		return
	}

	l.uebernimm(messung(auftragA, 1, 0))
	l.uebernimm(messung(auftragB, 1, 0))

	vorher, _ := l.Leser.Stand(auftragA)
	l.Ausfall(auftragA)
	l.entfallen = p.probe.OhneStandNachAusfall

	for _, d := range []ergebnis.Datensatz{
		erster, erster, messung(auftragA, 3, 0), abschluss(auftragA, ergebnis.Fehlerhaft),
	} {
		lehneAb[ergebnis.Ausgabefehler](l, string(d.Art)+" nach dem Ausfall", d)
	}

	l.gleich("Sicht von vor dem Ausfall", l.soll[auftragA], vorher)

	for _, d := range []ergebnis.Datensatz{messung(auftragB, 2, 0), abschluss(auftragB, ergebnis.Vollstaendig)} {
		if p.probe.GemeinsamerAusfall {
			lehneAb[ergebnis.Ausgabefehler](l, "anderer Auftrag nach gemeinsamem Ausfall", d)
		} else {
			l.uebernimm(d)
		}
	}
}

// sicht ändert alles, was Aufrufer und Leser in der Hand haben. Weder der Stand noch eine frühere Sicht
// darf sich dadurch ändern.
func (p *pruefer) sicht() {
	l := p.beginne(auftragA)

	eigener := messung(auftragA, 1, 0)
	l.uebernimm(eigener)

	eigener.Werte[0].Zahl = -1
	l.stimmt("nach Änderung durch den Aufrufer")

	frueher, _ := l.Leser.Stand(auftragA)
	damals := slices.Clone(l.soll[auftragA])

	for d := range frueher.Datensaetze {
		d.Werte[0].Zahl = -2
	}

	l.stimmt("nach Änderung durch den Leser")
	l.gleich("Sicht nach Änderung durch den Leser", damals, frueher)

	l.uebernimm(messung(auftragA, 1, 1))
	l.uebernimm(messung(auftragA, 2, 0))
	l.gleich("frühere Sicht nach neuen Revisionen", damals, frueher)

	spaeter, _ := l.Leser.Stand(auftragA)

	for range spaeter.Datensaetze {
		break
	}

	l.gleich("Sicht nach abgebrochenem Durchlauf", l.soll[auftragA], spaeter)
	l.verschraenkt(l.soll[auftragA], spaeter)
}

// verschraenkt liest dieselbe Sicht in zwei Durchläufen abwechselnd.
func (l *lauf) verschraenkt(soll []ergebnis.Datensatz, ist ergebnis.Stand) {
	erster, beendeErsten := iter.Pull(ist.Datensaetze)
	defer beendeErsten()

	zweiter, beendeZweiten := iter.Pull(ist.Datensaetze)
	defer beendeZweiten()

	for i, d := range soll {
		a, _ := erster()
		b, _ := zweiter()

		if !gleicherDatensatz(d, a) || !gleicherDatensatz(d, b) {
			l.p.melde("zwei Durchläufe zugleich, Datensatz %d: Soll %+v, Ist %+v und %+v", i, d, a, b)

			return
		}
	}
}

// lauf führt ein Ziel und hält daneben, was es bestätigt hat.
type lauf struct {
	Ergebnisaufbau

	p    *pruefer
	soll map[string][]ergebnis.Datensatz
	// entfallen heißt, dass zu auftragA kein Stand mehr besteht.
	entfallen bool
}

func (p *pruefer) beginne(auftraege ...string) *lauf {
	l := &lauf{Ergebnisaufbau: p.probe.Neu(auftraege...), p: p, soll: map[string][]ergebnis.Datensatz{}}

	for _, auftrag := range auftraege {
		l.soll[auftrag] = nil
	}

	return l
}

func (l *lauf) uebernimm(d ergebnis.Datensatz) {
	if err := l.veroeffentliche(d); err != nil {
		l.p.melde("%s %s, Revision %d abgelehnt: %v", d.Art, d.Ereignis, d.Revision, err)

		return
	}

	l.soll[d.Auftrag] = append(l.soll[d.Auftrag], d.Kopie())
	l.stimmt("nach " + string(d.Art) + " " + d.Ereignis)
}

// veroeffentliche übergibt den Datensatz selbst, nicht eine Kopie. Das Ziel darf ihn nicht ändern, auch
// nicht die Reihenfolge seiner Werte.
func (l *lauf) veroeffentliche(d ergebnis.Datensatz) error {
	vorher := d.Kopie()
	err := l.Ziel.Veroeffentliche(d)

	if !reflect.DeepEqual(vorher, d) {
		l.p.melde("Datensatz des Aufrufers geändert: Soll %+v, Ist %+v", vorher, d)
	}

	return err
}

// lehneAb verlangt die Fehlerart F und einen unveränderten Stand.
func lehneAb[F error](l *lauf, was string, d ergebnis.Datensatz) {
	if err := l.veroeffentliche(d); !errors.As(err, new(F)) {
		l.p.melde("%s: Soll %T, Ist %v", was, *new(F), err)
	}

	l.stimmt(was)
}

func (l *lauf) stimmt(wann string) {
	for auftrag, soll := range l.soll {
		stand, vorhanden := l.Leser.Stand(auftrag)

		switch entfallen := l.entfallen && auftrag == auftragA; {
		case vorhanden && entfallen:
			l.p.melde("Stand zu %s besteht trotz Ausnahme %s", auftrag, wann)
		case vorhanden:
			l.gleich("Stand zu "+auftrag+" "+wann, soll, stand)
		case !entfallen:
			l.p.melde("Stand zu %s fehlt %s", auftrag, wann)
		}
	}
}

// gleich durchläuft die Sicht zweimal, jeder Durchlauf liefert dasselbe.
func (l *lauf) gleich(was string, soll []ergebnis.Datensatz, ist ergebnis.Stand) {
	if ist.Anzahl != len(soll) {
		l.p.melde("%s: %d Datensätze genannt, %d bestätigt", was, ist.Anzahl, len(soll))
	}

	for range 2 {
		if gelesen := slices.Collect(ist.Datensaetze); !slices.EqualFunc(soll, gelesen, gleicherDatensatz) {
			l.p.melde("%s: Soll %+v, Ist %+v", was, soll, gelesen)

			return
		}
	}
}

// gleicherDatensatz vergleicht Werte nach Namen. Fehlende und leere Werte sind gleich.
func gleicherDatensatz(a, b ergebnis.Datensatz) bool {
	a.Werte, b.Werte = nachNamen(a.Werte), nachNamen(b.Werte)

	return reflect.DeepEqual(a, b)
}

func nachNamen(werte []modul.Messwert) []modul.Messwert {
	return slices.SortedStableFunc(slices.Values(werte), func(a, b modul.Messwert) int {
		return strings.Compare(a.Name, b.Name)
	})
}
