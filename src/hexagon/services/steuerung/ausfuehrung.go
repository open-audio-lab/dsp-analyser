package steuerung

import (
	"errors"
	"sync"
	"sync/atomic"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/lauf"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/ergebnisse"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/zeit"
)

// abbruchgrund ist der Vorbehalt der Messungen, die ein Abbruch vorzeitig beendet.
const abbruchgrund = "cancelled"

// ausfuehrung ist ein Lauf. Die Sperre gilt für alle Felder außer sicht.
type ausfuehrung struct {
	sperre sync.Mutex
	achse  *zeit.Achse
	strom  *ergebnisse.Strom
	// messungen folgen der Reihenfolge des Plans. Nach jedem Schritt stehen alle an derselben Position. Nach
	// dem Laufende sind sie leer.
	messungen []*messung
	stand     lauf.Stand
	// ende ist die Art des Abschlusses, sobald die Phase lauf.Analyse vorbei ist. Im Stand steht sie erst
	// nach der Bestätigung.
	ende ergebnis.Abschluss

	sicht atomic.Pointer[lauf.Stand]
}

// zeige gibt den Stand zur Beobachtung frei.
func (a *ausfuehrung) zeige() {
	stand := a.stand
	a.sicht.Store(&stand)
}

// uebergib prüft den Block vor jeder Wirkung. Ausstehendes geht vor neuen Frames an das Ziel.
func (a *ausfuehrung) uebergib(block *audio.Block, ab int) (lauf.Rueckgabe, error) {
	a.sperre.Lock()
	defer a.sperre.Unlock()

	if a.stand.Phase != lauf.Analyse {
		return lauf.Rueckgabe{Stand: a.stand}, modul.Zustandsfehler{Aufruf: "PCM übergeben"}
	}

	if _, err := a.achse.Teile(block, ab, 0); err != nil {
		return lauf.Rueckgabe{Stand: a.stand}, err
	}

	a.stelleZu()

	verbraucht := 0
	for ab+verbraucht < block.Frames() && a.stand.Phase == lauf.Analyse && !a.stand.Blockiert {
		frames, err := a.schritt(block, ab+verbraucht)
		if err != nil {
			return lauf.Rueckgabe{Verbraucht: verbraucht, Stand: a.stand}, err
		}

		verbraucht += frames
	}

	return lauf.Rueckgabe{Verbraucht: verbraucht, Stand: a.stand}, a.stand.Diagnose
}

// schritt verarbeitet Frames bis zur nächsten fälligen Ausgabe eines Moduls. So bleibt bei Rückstau höchstens
// die Ausgabe eines Schritts zurück. Nennt jedes Modul seinen Bedarf, hängt die Folge der Datensätze nicht von
// der Blockteilung ab. Scheitert ein Modul, endet der Lauf, und die übrigen liefern ihren Teilstand.
func (a *ausfuehrung) schritt(block *audio.Block, ab int) (int, error) {
	teil, err := a.achse.Teile(block, ab, a.bedarf())
	if err != nil {
		return 0, err
	}

	err = a.sammle(func(m *messung) ([]modul.Ausgabe, error) { return m.verarbeite(teil) })

	a.achse.Weiter(teil)
	a.stand.Position = a.achse.Position()

	if err != nil {
		a.stand.Diagnose = err
		// Der erste Modulfehler bleibt die Diagnose.
		_ = a.sammle(a.teilstand)
		a.beende(lauf.Abschluss, ergebnis.Fehlerhaft)
	} else {
		a.stelleZu()
	}

	return teil.Frames(), nil
}

// bedarf ist die kleinste Zahl der Frames bis zu einer Ausgabe oder null, wenn kein Modul eine nennt.
func (a *ausfuehrung) bedarf() int64 {
	var kleinster int64

	for _, m := range a.messungen {
		if m.bedarf > 0 && (kleinster == 0 || m.bedarf < kleinster) {
			kleinster = m.bedarf
		}
	}

	return kleinster
}

// sammle ruft alle Module auf und reiht ihre Ausgaben ein. Ein gescheitertes Modul liefert nichts und scheidet
// aus. Der Rückgabewert ist der erste Modulfehler.
func (a *ausfuehrung) sammle(aufruf func(*messung) ([]modul.Ausgabe, error)) error {
	var (
		erster error
		heil   []*messung
	)

	for _, m := range a.messungen {
		ausgaben, err := aufruf(m)
		if err == nil {
			a.strom.Uebernimm(m.kennung, ausgaben)
			heil = append(heil, m)
		} else if erster == nil {
			erster = lauf.Modulfehler{Modul: m.kennung, Ursache: err}
		}
	}

	a.messungen = heil

	return erster
}

// teilstand beendet ein Modul vorzeitig und liefert seine angefangenen Messungen als nicht endgültig.
func (a *ausfuehrung) teilstand(m *messung) ([]modul.Ausgabe, error) {
	return m.instanz.Abbrechen(abbruchgrund, a.achse.Position())
}

func (a *ausfuehrung) setzeFort() lauf.Stand {
	a.sperre.Lock()
	defer a.sperre.Unlock()

	a.stelleZu()

	return a.stand
}

func (a *ausfuehrung) schliesse() lauf.Stand {
	return a.endeMit(lauf.Abschluss, ergebnis.Vollstaendig, func(m *messung) ([]modul.Ausgabe, error) {
		return m.instanz.Abschliessen()
	})
}

func (a *ausfuehrung) brichAb() lauf.Stand {
	return a.endeMit(lauf.Abbruch, ergebnis.Abgebrochen, a.teilstand)
}

// endeMit bildet die letzten Ausgaben genau einmal. Hat der Lauf schon ein Ende, stellt es nur Ausstehendes
// zu. Von zwei gleichzeitigen Aufrufen bestimmt damit der erste das Ende.
func (a *ausfuehrung) endeMit(phase lauf.Phase, ende ergebnis.Abschluss,
	letzte func(*messung) ([]modul.Ausgabe, error),
) lauf.Stand {
	a.sperre.Lock()
	defer a.sperre.Unlock()

	if a.stand.Phase != lauf.Analyse {
		a.stelleZu()

		return a.stand
	}

	if err := a.sammle(letzte); err != nil {
		a.stand.Diagnose = err
		phase, ende = lauf.Abschluss, ergebnis.Fehlerhaft
	}

	a.beende(phase, ende)

	return a.stand
}

// beende reiht den Abschluss hinter die ausstehenden Ausgaben und stellt beides zu. Die Modulinstanzen gibt es
// frei, und die Phase ist schon während der Zustellung zu beobachten.
func (a *ausfuehrung) beende(phase lauf.Phase, ende ergebnis.Abschluss) {
	a.messungen = nil
	a.stand.Phase, a.ende = phase, ende
	a.zeige()
	a.strom.Schliesse(ende, a.achse.Position())
	a.stelleZu()
}

// stelleZu bietet Ausstehendes an und führt den Stand nach. In einem beendeten Lauf steht nichts mehr aus.
func (a *ausfuehrung) stelleZu() {
	defer a.zeige()

	if a.stand.Phase == lauf.Beendet {
		return
	}

	err := a.strom.StelleZu()
	a.stand.Blockiert = errors.As(err, new(ergebnis.Rueckstau))

	switch {
	case a.stand.Blockiert:
	case errors.As(err, new(ergebnis.Grenzfehler)):
		a.begrenze(err)
	case err != nil:
		// Der Ausfall gilt auch dann, wenn schon ein anderes Ende anstand. Ausstehendes und Modulinstanzen
		// braucht ein beendeter Lauf nicht mehr.
		a.strom.Verwirf()
		a.messungen = nil
		a.stand.Phase, a.stand.Ende, a.stand.Diagnose = lauf.Beendet, ergebnis.Fehlerhaft, err
	case a.stand.Phase != lauf.Analyse:
		a.stand.Phase, a.stand.Ende = lauf.Beendet, a.ende
	}
}

// begrenze ersetzt alles Ausstehende durch den Abschluss. Ein Abbruch oder ein Modulfehler bleibt das Ende,
// wenn er schon anstand. Die Grenze ist die Diagnose, sofern es keine frühere gibt. Den Abschluss selbst lehnt
// der Strom nie mit einem Grenzfehler ab, der Aufruf von beende endet deshalb nicht wieder hier.
func (a *ausfuehrung) begrenze(err error) {
	a.strom.Verwirf()

	if a.stand.Phase == lauf.Analyse || a.ende == ergebnis.Vollstaendig {
		a.stand.Phase, a.ende = lauf.Abschluss, ergebnis.Unvollstaendig
	}

	if a.stand.Diagnose == nil {
		a.stand.Diagnose = err
	}

	a.beende(a.stand.Phase, a.ende)
}
