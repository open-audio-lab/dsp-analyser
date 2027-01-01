package steuerung

import (
	"errors"
	"fmt"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/lauf"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driven"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driving"
)

var _ driving.Lesebetrieb = (*Lesebetrieb)(nil)

// Lesebetrieb startet Läufe, deren Frames aus einer Quelle kommen. Beobachten, Fortsetzen und Abbrechen
// übernimmt die Steuerung. Alle Aufrufe dürfen gleichzeitig kommen.
type Lesebetrieb struct {
	steuerung *Steuerung
	planung   driving.Auftragsplanung
	quellen   driven.Audioquellen
}

// NeuerLesebetrieb führt seine Läufe in der Steuerung.
func NeuerLesebetrieb(s *Steuerung, planung driving.Auftragsplanung, quellen driven.Audioquellen) *Lesebetrieb {
	return &Lesebetrieb{s, planung, quellen}
}

// StarteQuelle öffnet die Quelle, plant mit ihrem Profil und beginnt den Lauf an ihrem ersten Frame.
func (l *Lesebetrieb) StarteQuelle(verweis string, wunsch auftrag.Auftrag) (string, auftrag.Plan, error) {
	quelle, err := l.quellen.Oeffne(verweis)
	if err != nil {
		return "", auftrag.Plan{}, err
	}

	wunsch.Quelle = quelle.Profil()

	plan, err := l.planung.Plane(wunsch)
	if err != nil {
		quelle.Schliesse()

		return "", auftrag.Plan{}, err
	}

	kennung, err := l.steuerung.beginne(plan, quelle.Ort(), quelle)
	if err != nil {
		quelle.Schliesse()

		return "", auftrag.Plan{}, err
	}

	return kennung, plan, nil
}

// Lies verarbeitet Blöcke der Quelle, bis der Lauf endet oder das Ziel Rückstau meldet.
func (l *Lesebetrieb) Lies(kennung string) (lauf.Stand, error) {
	a, err := l.steuerung.suche(kennung)
	if err != nil {
		return lauf.Stand{}, err
	}

	for {
		if stand, weiter, err := a.lies(); !weiter {
			return stand, err
		}
	}
}

// eingabe ist die Quelle eines Laufs mit dem Block, den er noch nicht ganz verbraucht hat.
type eingabe struct {
	quelle driven.Audioquelle
	// laenge ist die zugesagte Zahl der Frames ab beginn oder auftrag.UnbekannteLaenge.
	laenge int64
	beginn int64

	block *audio.Block
	ab    int
}

func neueEingabe(quelle driven.Audioquelle, laenge, beginn int64) *eingabe {
	return &eingabe{quelle: quelle, laenge: laenge, beginn: beginn}
}

// gibFrei schließt die Quelle genau einmal. Ihr Block gilt danach nicht mehr.
func (e *eingabe) gibFrei() {
	if e.quelle == nil {
		return
	}

	e.quelle.Schliesse()
	e.quelle, e.block = nil, nil
}

// pruefeEnde hält die Position am Ende gegen die zugesagte Länge.
func (e *eingabe) pruefeEnde(position int64) error {
	if gelesen := position - e.beginn; e.laenge != auftrag.UnbekannteLaenge && gelesen != e.laenge {
		return fmt.Errorf("nach %d von %d Frames zu Ende", gelesen, e.laenge)
	}

	return nil
}

// lies verarbeitet höchstens eine Lesung. Ein verlangter Abbruch geht der nächsten Leseanforderung vor. Der
// zweite Wert sagt, ob weiter zu lesen ist.
func (a *ausfuehrung) lies() (lauf.Stand, bool, error) {
	a.sperre.Lock()
	defer a.sperre.Unlock()

	if a.eingabe == nil {
		return a.stand, false, falscheBetriebsart("Frames kommen vom Aufrufer")
	}

	a.stelleZu()

	// Der Abbruch kann während der Zustellung eingegangen sein.
	if a.stand.Phase == lauf.Analyse && a.abbruch.Load() {
		a.fuehreAbbruchAus()
	}

	if a.offen() && a.eingabe.block == nil {
		if err := a.fordereAn(); err != nil {
			a.beendeLesen(err)
		}
	}

	if block := a.eingabe.block; block != nil && a.offen() {
		a.verbraucheLesung(block)
	}

	return a.stand, a.offen(), a.stand.Diagnose
}

// beendeLesen endet unvollständig, wenn die Quelle ihre Längengrenze erreicht hat, sonst fehlerhaft.
func (a *ausfuehrung) beendeLesen(ursache error) {
	ende := ergebnis.Fehlerhaft
	if errors.As(ursache, new(audio.Laengengrenze)) {
		ende = ergebnis.Unvollstaendig
	}

	a.beendeVorzeitig(lauf.Lesefehler{Position: a.achse.Position(), Ursache: ursache}, ende)
}

// verbraucheLesung verarbeitet den Rest des gelesenen Blocks. Bei Rückstau bleibt der Rest für den nächsten
// Aufruf liegen. Ein Block, der nicht zum Lauf passt, ist ein Lesefehler.
func (a *ausfuehrung) verbraucheLesung(block *audio.Block) {
	e := a.eingabe

	frames, err := a.verbrauche(block, e.ab)
	if err != nil {
		a.beendeLesen(err)

		return
	}

	if e.ab += frames; e.ab == block.Frames() {
		e.block = nil
	}
}

// fordereAn holt eine Lesung. Ein Fehler steht für eine gescheiterte Quelle, eine ungültige Lesung oder ein Ende
// oder eine Lücke, die nicht zum Lauf passen. Ein Block ist noch ungeprüft.
func (a *ausfuehrung) fordereAn() error {
	lesung, err := a.eingabe.quelle.Lies()
	if err != nil {
		return err
	}

	if err := lesung.Pruefe(); err != nil {
		return err
	}

	switch {
	case lesung.Ende:
		if err := a.eingabe.pruefeEnde(a.achse.Position()); err != nil {
			return err
		}

		a.endeMit(lauf.Abschluss, ergebnis.Vollstaendig, abschliessen)
	case lesung.Block != nil:
		a.eingabe.block, a.eingabe.ab = lesung.Block, 0
	default:
		return a.ueberspringe(lesung.Luecke)
	}

	return nil
}

// ueberspringe trennt die Historie aller Module. Die Lücke ist ein eigener Schritt.
func (a *ausfuehrung) ueberspringe(luecke audio.Luecke) error {
	if err := a.achse.Ueberspringe(luecke); err != nil {
		return err
	}

	a.beendeSchritt(a.sammle(func(m *messung) ([]modul.Ausgabe, error) { return m.ueberspringe(luecke) }))

	return nil
}

func falscheBetriebsart(grund string) error {
	return modul.Konfigurationsfehler{Schluessel: auftrag.SchluesselBetriebsart, Grund: grund}
}
