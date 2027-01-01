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

// ausfuehrung ist ein Lauf. Die Sperre gilt für alle Felder außer sicht und abbruch.
type ausfuehrung struct {
	sperre sync.Mutex
	achse  *zeit.Achse
	strom  *ergebnisse.Strom
	// messungen folgen der Reihenfolge des Plans. Nach jedem Schritt stehen alle an derselben Position. Nach
	// dem Laufende sind sie leer.
	messungen []*messung
	// eingabe fehlt bei direkter Übergabe. Damit steht die Betriebsart für den ganzen Lauf fest.
	eingabe *eingabe
	stand   lauf.Stand
	// ende ist die Art des Abschlusses, sobald die Phase lauf.Analyse vorbei ist. Im Stand steht sie erst
	// nach der Bestätigung.
	ende ergebnis.Abschluss

	sicht atomic.Pointer[lauf.Stand]
	// abbruch heißt, dass ein Abbruch verlangt ist.
	abbruch atomic.Bool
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

	if a.eingabe != nil {
		return lauf.Rueckgabe{Stand: a.stand}, falscheBetriebsart("Frames kommen aus einer Quelle")
	}

	if _, err := a.achse.Teile(block, ab, 0); err != nil {
		return lauf.Rueckgabe{Stand: a.stand}, err
	}

	a.stelleZu()

	verbraucht, err := a.verbrauche(block, ab)
	if err == nil {
		err = a.stand.Diagnose
	}

	return lauf.Rueckgabe{Verbraucht: verbraucht, Stand: a.stand}, err
}

// offen heißt, dass der Lauf weitere Frames verarbeiten kann.
func (a *ausfuehrung) offen() bool { return a.stand.Phase == lauf.Analyse && !a.stand.Blockiert }

// verbrauche verarbeitet den Block ab dem Index, solange der Lauf offen ist. Ein Fehler betrifft nur den Block.
func (a *ausfuehrung) verbrauche(block *audio.Block, ab int) (int, error) {
	verbraucht := 0
	for ab+verbraucht < block.Frames() && a.offen() {
		frames, err := a.schritt(block, ab+verbraucht)
		if err != nil {
			return verbraucht, err
		}

		verbraucht += frames
	}

	return verbraucht, nil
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
	a.beendeSchritt(err)

	return teil.Frames(), nil
}

// beendeSchritt übernimmt die neue Position und stellt die Ausgaben des Schritts zu. Nach einem Modulfehler
// endet der Lauf.
func (a *ausfuehrung) beendeSchritt(err error) {
	a.stand.Position = a.achse.Position()

	if err != nil {
		a.beendeVorzeitig(err, ergebnis.Fehlerhaft)
	} else {
		a.stelleZu()
	}
}

// beendeVorzeitig beendet den Lauf mit dem Teilstand der verbliebenen Module. Scheitert dabei ein Modul, ist das
// Ende fehlerhaft. Die Diagnose nennt dieses Modul, sofern das Ende nicht schon vorher fehlerhaft war.
func (a *ausfuehrung) beendeVorzeitig(diagnose error, ende ergebnis.Abschluss) {
	if err := a.sammle(a.teilstand); err != nil && ende != ergebnis.Fehlerhaft {
		diagnose, ende = err, ergebnis.Fehlerhaft
	}

	a.stand.Diagnose = diagnose
	a.beende(lauf.Abschluss, ende)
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

func (a *ausfuehrung) setzeFort() (lauf.Stand, error) {
	a.sperre.Lock()
	defer a.sperre.Unlock()

	a.stelleZu()

	return a.stand, a.stand.Diagnose
}

// schliesse gilt bei direkter Übergabe. Im Lesebetrieb meldet nur die Quelle das Ende, danach stellt auch
// dieser Aufruf Ausstehendes zu.
func (a *ausfuehrung) schliesse() (lauf.Stand, error) {
	a.sperre.Lock()
	defer a.sperre.Unlock()

	if a.eingabe != nil && a.stand.Phase == lauf.Analyse {
		return a.stand, falscheBetriebsart("das Ende meldet die Quelle")
	}

	a.endeMit(lauf.Abschluss, ergebnis.Vollstaendig, abschliessen)

	return a.stand, a.stand.Diagnose
}

func abschliessen(m *messung) ([]modul.Ausgabe, error) { return m.instanz.Abschliessen() }

// brichAb meldet den Abbruch an, bevor es auf die Sperre wartet. Der Lesebetrieb führt ihn dann selbst aus,
// statt weiter zu lesen.
func (a *ausfuehrung) brichAb() (lauf.Stand, error) {
	a.abbruch.Store(true)

	a.sperre.Lock()
	defer a.sperre.Unlock()

	a.fuehreAbbruchAus()

	return a.stand, a.stand.Diagnose
}

func (a *ausfuehrung) fuehreAbbruchAus() {
	a.endeMit(lauf.Abbruch, ergebnis.Abgebrochen, a.teilstand)
}

// endeMit bildet die letzten Ausgaben genau einmal. Hat der Lauf schon ein Ende, stellt es nur Ausstehendes
// zu. Von zwei gleichzeitigen Aufrufen bestimmt damit der erste das Ende.
func (a *ausfuehrung) endeMit(phase lauf.Phase, ende ergebnis.Abschluss,
	letzte func(*messung) ([]modul.Ausgabe, error),
) {
	if a.stand.Phase != lauf.Analyse {
		a.stelleZu()

		return
	}

	if err := a.sammle(letzte); err != nil {
		a.stand.Diagnose = err
		phase, ende = lauf.Abschluss, ergebnis.Fehlerhaft
	}

	a.beende(phase, ende)
}

// gibFrei gibt Modulinstanzen und Quelle frei. Ein Lauf mit feststehenden Ausgaben braucht beide nicht mehr.
func (a *ausfuehrung) gibFrei() {
	a.messungen = nil

	if a.eingabe != nil {
		a.eingabe.gibFrei()
	}
}

// beende reiht den Abschluss hinter die ausstehenden Ausgaben und stellt beides zu. Die Phase ist schon während
// der Zustellung zu beobachten.
func (a *ausfuehrung) beende(phase lauf.Phase, ende ergebnis.Abschluss) {
	a.gibFrei()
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
		// Der Ausfall gilt auch dann, wenn schon ein anderes Ende anstand.
		a.strom.Verwirf()
		a.gibFrei()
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
