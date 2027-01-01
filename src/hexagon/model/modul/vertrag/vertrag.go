// Package vertrag enthält den Vertragstest für Analysemodule zu den Operationen aus SPEC-033. Jedes
// Modul ruft Pruefe aus seiner Testdatei auf, nur Testdateien importieren dieses Paket (ADR-0005).
//
// Das Paket gehört nicht zur öffentlichen API (ADR-0001).
//
// GRENZE: Der Test kennt nur samplefähige Module ohne Abhängigkeiten sowie die Arten und Status, die
// Paket modul führt. Eine zu kleine Latenz fällt nur auf, wenn das Modul in den geprüften Frames
// misst, eine zu große gar nicht. Den Umfang vergleicht er mit Läufen über höchstens das Dreifache der
// Probenlänge und mit zwei Signalen. Ob er bei langen Aufnahmen oder für jedes Signal reicht, prüft das
// Modul selbst, ein zu großer fällt nicht auf. Dass der Umfang wächst, prüft er über der Probenlänge nur
// um jede Verdopplung. Texte über ergebnis.FreierText meldet er nicht.
//
// Bedarf.Frames und Angaben.Speicher prüft er nur auf negative Werte.
// Ob Messwerte stimmen und ob Messungen fehlen, prüft das Modul selbst: Hier genügt je Kanal eine im
// ganzen Lauf. Gleichzeitige Instanzen laufen abwechselnd in einer Goroutine, ein Wettlauf fällt nicht
// auf.
package vertrag

import (
	"errors"
	"fmt"
	"reflect"
	"strings"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
)

// Probe nennt den Eingang und die Werte, mit denen das Modul geprüft wird. Fehlende Werte ergänzt
// das Modul um seine Vorgaben.
type Probe struct {
	Eingang modul.Eingang
	Werte   map[string]float64
	// OhneTeilstand nimmt die Probe davon aus, nach dem Anderthalbfachen der Latenz und einem Frame
	// beim Abschließen und Abbrechen Ausgaben zu liefern.
	OhneTeilstand bool
	// OhneMessung nimmt die Probe davon aus, je Kanal mindestens eine Messung zu liefern. Das gilt für
	// Module, die im Testsignal mit Beträgen bis 1 nichts finden.
	OhneMessung bool
}

// Pruefe meldet jeden Befund als Testfehler.
func Pruefe(t testing.TB, m modul.Modul, probe Probe) {
	t.Helper()

	for _, befund := range Befunde(m, probe) {
		t.Error(befund)
	}
}

// Befunde liefert je Verstoß eine Zeile, die mit der Operation beginnt.
func Befunde(m modul.Modul, probe Probe) []string {
	p := &pruefer{modul: m, probe: probe}

	p.fall("Profil", p.profil)
	p.fall("Planen", p.planen)

	if p.plan == nil {
		return append(p.befunde, "Planen: kein Plan, die übrigen Operationen sind nicht geprüft")
	}

	p.fall("Umfang", p.umfang)
	p.fall("Starten", p.starten)
	p.fall("Verarbeiten", p.verarbeiten)
	p.fall("Lücke", p.luecke)
	p.fall("Abschließen", p.abschliessen)
	p.fall("Abbrechen", p.abbrechen)
	p.fall("Zurücksetzen", p.zuruecksetzen)
	p.fall("Gleichzeitig", p.gleichzeitig)

	return p.befunde
}

type pruefer struct {
	modul     modul.Modul
	probe     Probe
	plan      modul.Plan
	operation string
	befunde   []string
	// gemeldet zählt die Befunde der laufenden Operation, auch die nicht aufgeführten.
	gemeldet int
}

// fall führt eine Prüfung aus. Ein Abbruch des Moduls ist ein Befund.
func (p *pruefer) fall(operation string, pruefung func()) {
	p.operation, p.gemeldet = operation, 0

	defer func() {
		if grund := recover(); grund != nil {
			p.melde("Modul bricht ab: %v", grund)
		}
	}()

	pruefung()
}

// melde hält Zahl und Länge der Befunde je Operation begrenzt. Ein Modul, das an jedem Frame einen
// Fehler macht, füllt damit nicht den Speicher.
func (p *pruefer) melde(form string, werte ...any) {
	const (
		meiste   = 20
		laengste = 1000
	)

	p.gemeldet++

	switch {
	case p.gemeldet == meiste+1:
		p.befunde = append(p.befunde, p.operation+": weitere Befunde sind nicht aufgeführt")
	case p.gemeldet <= meiste:
		befund := p.operation + ": " + fmt.Sprintf(form, werte...)
		if len(befund) > laengste {
			befund = strings.ToValidUTF8(befund[:laengste], "") + " … (gekürzt)"
		}

		p.befunde = append(p.befunde, befund)
	}
}

func (p *pruefer) gleich(was string, soll, ist any) {
	if !reflect.DeepEqual(soll, ist) {
		p.melde("%s: Soll %+v, Ist %+v", was, soll, ist)
	}
}

// eingabefehler, zustandsfehler und keinFehler verlangen die Fehlerart eines Aufrufs.
func (p *pruefer) eingabefehler(was string, err error) {
	if f := new(audio.Eingabefehler); !errors.As(err, f) {
		p.melde("%s: Soll Eingabefehler, Ist %v", was, err)
	}
}

func (p *pruefer) zustandsfehler(was string, err error) {
	if f := new(modul.Zustandsfehler); !errors.As(err, f) {
		p.melde("%s: Soll Zustandsfehler, Ist %v", was, err)
	}
}

func (p *pruefer) keinFehler(was string, err error) {
	if err != nil {
		p.melde("%s: %v", was, err)
	}
}

func (p *pruefer) ohneAusgabe(was string, ausgaben []modul.Ausgabe, err error) {
	p.keinFehler(was, err)

	if len(ausgaben) > 0 {
		p.melde("%s liefert Ausgaben: %+v", was, ausgaben)
	}
}
