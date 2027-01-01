// Package speicher hält Ergebnisse im Arbeitsspeicher. Es gehört nicht zur öffentlichen API.
package speicher

import (
	"sync"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
)

// Sitzungsgrenze ist die Grenze einer Websitzung in Bytes nach SPEC-070.
const Sitzungsgrenze = 64 << 20

// Ablage ist Ergebnisziel und Ergebnisleser für mehrere Aufträge mit einer gemeinsamen Grenze. Sie
// darf gleichzeitig beschrieben und gelesen werden.
//
// GRENZE: Gezählt wird nach SPEC-067, nicht der belegte Arbeitsspeicher. Bei Pegelmessungen liegt er
// darunter, bei vielen eigenen Texten je Datensatz darüber. Eine ausgelieferte Sicht hält ihre
// Datensätze auch nach Entferne fest.
type Ablage struct {
	grenze int64

	sperre  sync.Mutex
	belegt  int64
	staende map[string]*stand
}

// NeueAblage liefert eine leere Ablage mit der Grenze in Bytes.
func NeueAblage(grenze int64) *Ablage {
	return &Ablage{grenze: grenze, staende: map[string]*stand{}}
}

// Eroeffne legt einen leeren Stand an und hält den Platz für seinen Abschluss frei. Passt schon der
// nicht, ist die Ablehnung ein Grenzfehler. Ein vorhandener Stand bleibt unverändert, der Aufruf
// liefert dann einen Ausgabefehler. Ein ersetzter Stand weicht erst, wenn der neue angenommen ist.
func (a *Ablage) Eroeffne(auftrag, ersetzt string) error {
	a.sperre.Lock()
	defer a.sperre.Unlock()

	if _, vorhanden := a.staende[auftrag]; vorhanden {
		return ergebnis.Ausgabefehler{Grund: "Ergebnisstand besteht schon: " + auftrag}
	}

	alt := &stand{}

	if ersetzt != "" {
		if alt = a.staende[ersetzt]; alt == nil {
			return ergebnis.Ausgabefehler{Grund: "kein Ergebnisstand zu Auftrag " + ersetzt}
		}
	}

	if frei := a.grenze - a.belegt + alt.belegt; frei < ergebnis.Abschlussreserve {
		return ergebnis.Grenzfehler{Bedarf: ergebnis.Abschlussreserve, Frei: frei, Grenze: a.grenze}
	}

	a.verwirf(ersetzt)

	a.staende[auftrag] = &stand{}
	a.belege(a.staende[auftrag], ergebnis.Abschlussreserve)

	return nil
}

// Entferne verwirft den Stand und gibt seinen Platz frei. Weitere Datensätze dieses Auftrags enden mit
// einem Ausgabefehler.
func (a *Ablage) Entferne(auftrag string) {
	a.sperre.Lock()
	defer a.sperre.Unlock()

	a.verwirf(auftrag)
}

func (a *Ablage) verwirf(auftrag string) {
	if s, vorhanden := a.staende[auftrag]; vorhanden {
		a.belegt -= s.belegt
		delete(a.staende, auftrag)
	}
}

// Veroeffentliche bestätigt einen Datensatz. Rückstau meldet die Ablage nie.
func (a *Ablage) Veroeffentliche(d ergebnis.Datensatz) error {
	a.sperre.Lock()
	defer a.sperre.Unlock()

	s, vorhanden := a.staende[d.Auftrag]
	if !vorhanden {
		return ergebnis.Ausgabefehler{Grund: "kein Ergebnisstand zu Auftrag " + d.Auftrag}
	}

	if s.beendet {
		return modul.Zustandsfehler{Aufruf: "Veröffentlichen"}
	}

	abschluss := d.Art == ergebnis.ArtAbschluss
	bedarf := d.Groesse()

	// Der Abschluss löst die Reserve ab. Ist er kleiner, wird der Rest frei.
	if abschluss {
		bedarf -= ergebnis.Abschlussreserve
	}

	// Nach der ersten Ablehnung folgt nur noch der Abschluss. Der Stand ist damit bis dorthin lückenlos.
	err := a.pruefe(bedarf)
	if s.voll && !abschluss {
		err = a.grenzfehler(bedarf)
	}

	if err != nil {
		s.voll = true

		return err
	}

	s.haengeAn(d.Kopie())
	s.beendet = abschluss
	a.belege(s, bedarf)

	return nil
}

// Stand liefert die Sicht auf das Bestätigte.
func (a *Ablage) Stand(auftrag string) (ergebnis.Stand, bool) {
	a.sperre.Lock()
	defer a.sperre.Unlock()

	s, vorhanden := a.staende[auftrag]
	if !vorhanden {
		return ergebnis.Stand{}, false
	}

	return s.sicht(), true
}

func (a *Ablage) pruefe(bedarf int64) error {
	if bedarf > a.grenze-a.belegt {
		return a.grenzfehler(bedarf)
	}

	return nil
}

func (a *Ablage) grenzfehler(bedarf int64) error {
	return ergebnis.Grenzfehler{Bedarf: bedarf, Frei: a.grenze - a.belegt, Grenze: a.grenze}
}

func (a *Ablage) belege(s *stand, bedarf int64) {
	s.belegt += bedarf
	a.belegt += bedarf
}
