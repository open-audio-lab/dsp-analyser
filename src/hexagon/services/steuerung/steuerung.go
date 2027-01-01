// Package steuerung führt geplante Aufträge aus (ARC-004). Es gehört nicht zur öffentlichen API (ADR-0001).
package steuerung

import (
	"errors"
	"fmt"
	"sync"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/lauf"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driven"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driving"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/ergebnisse"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/zeit"
)

var (
	_ driving.Laufsteuerung   = (*Steuerung)(nil)
	_ driving.Pcmuebergabe    = (*Steuerung)(nil)
	_ driving.Laufbeobachtung = (*Steuerung)(nil)
)

// Steuerung hält die Läufe. Alle Aufrufe dürfen gleichzeitig kommen. Aufrufe zum selben Lauf arbeiten
// nacheinander, Beobachte wartet auf keinen davon.
//
// GRENZE: Ein beendeter Lauf bleibt mit seinem letzten Stand im Speicher, ohne seine Modulinstanzen, bis ein
// neuer ihn ersetzt. Die Zahl gleichzeitiger Läufe begrenzt der Aufrufer.
type Steuerung struct {
	ergebnisse *ergebnisse.Dienst
	kennung    func() string

	sperre sync.RWMutex
	laeufe map[string]*ausfuehrung
}

// NeueSteuerung verwendet für jeden Lauf eine Kennung aus der Funktion. Sie liefert jede nur einmal und darf
// gleichzeitig aufgerufen werden.
func NeueSteuerung(dienst *ergebnisse.Dienst, kennung func() string) *Steuerung {
	return &Steuerung{ergebnisse: dienst, kennung: kennung, laeufe: map[string]*ausfuehrung{}}
}

// Starte beginnt einen Lauf mit direkter Übergabe.
func (s *Steuerung) Starte(plan auftrag.Plan, ort audio.Ort) (string, error) {
	return s.beginne(plan, ort, nil)
}

// beginne legt alle Modulinstanzen und danach den Ergebnisstand an. Ohne Quelle übergibt der Aufrufer die
// Frames. Bei einem Fehler gehört die Quelle weiter dem Aufrufer.
func (s *Steuerung) beginne(plan auftrag.Plan, ort audio.Ort, quelle driven.Audioquelle) (string, error) {
	if len(plan.Module) == 0 {
		return "", modul.Konfigurationsfehler{Schluessel: auftrag.SchluesselModule, Grund: "kein Modul gewählt"}
	}

	achse, err := zeit.NeueAchse(plan.Quelle.Eingang, ort)
	if err != nil {
		return "", err
	}

	a := &ausfuehrung{achse: achse, stand: lauf.Stand{Phase: lauf.Analyse, Position: ort.Start}}
	if quelle != nil {
		a.eingabe = neueEingabe(quelle, plan.Quelle.Laenge, ort.Start)
	}

	for _, m := range plan.Module {
		gestartet, err := starteMessung(m, ort)
		if err != nil {
			return "", lauf.Modulfehler{Modul: m.Kennung, Ursache: err}
		}

		a.messungen = append(a.messungen, gestartet)
	}

	kennung := s.kennung()
	if kennung == "" {
		return "", errors.New("leere Auftragskennung")
	}

	if err := s.pruefeErsetzen(plan.Ersetzt); err != nil {
		return "", err
	}

	// Ersetzen zwei Starts denselben Lauf, lehnt das Ziel den zweiten ab.
	if a.strom, err = s.ergebnisse.Beginne(kennung, plan.Ersetzt, ort); err != nil {
		return "", fmt.Errorf("kein Ergebnisstand zum Auftrag: %w", err)
	}

	a.zeige()

	s.sperre.Lock()
	defer s.sperre.Unlock()

	delete(s.laeufe, plan.Ersetzt)
	s.laeufe[kennung] = a

	return kennung, nil
}

// pruefeErsetzen verlangt einen beendeten Lauf. Sein Ende ist endgültig, das Ergebnis der Prüfung gilt damit
// auch danach. Ohne Kennung ersetzt der Plan nichts.
func (s *Steuerung) pruefeErsetzen(kennung string) error {
	if kennung == "" {
		return nil
	}

	a, err := s.suche(kennung)
	if err != nil {
		return err
	}

	if a.sicht.Load().Phase != lauf.Beendet {
		return lauf.Aktiv{Kennung: kennung}
	}

	return nil
}

// Uebergib verarbeitet Frames eines Blocks.
func (s *Steuerung) Uebergib(kennung string, block *audio.Block, ab int) (lauf.Rueckgabe, error) {
	a, err := s.suche(kennung)
	if err != nil {
		return lauf.Rueckgabe{}, err
	}

	return a.uebergib(block, ab)
}

// SetzeFort stellt ausstehende Ausgaben zu.
func (s *Steuerung) SetzeFort(kennung string) (lauf.Stand, error) {
	return s.rufe(kennung, (*ausfuehrung).setzeFort)
}

// Schliesse meldet das Ende der Eingabe.
func (s *Steuerung) Schliesse(kennung string) (lauf.Stand, error) {
	return s.rufe(kennung, (*ausfuehrung).schliesse)
}

// BrichAb beendet den Lauf mit einem Teilstand.
func (s *Steuerung) BrichAb(kennung string) (lauf.Stand, error) {
	return s.rufe(kennung, (*ausfuehrung).brichAb)
}

// Beobachte liefert den letzten Stand.
func (s *Steuerung) Beobachte(kennung string) (lauf.Stand, bool) {
	a, err := s.suche(kennung)
	if err != nil {
		return lauf.Stand{}, false
	}

	return *a.sicht.Load(), true
}

func (s *Steuerung) rufe(kennung string, aufruf func(*ausfuehrung) (lauf.Stand, error)) (lauf.Stand, error) {
	a, err := s.suche(kennung)
	if err != nil {
		return lauf.Stand{}, err
	}

	return aufruf(a)
}

func (s *Steuerung) suche(kennung string) (*ausfuehrung, error) {
	s.sperre.RLock()
	defer s.sperre.RUnlock()

	if a, vorhanden := s.laeufe[kennung]; vorhanden {
		return a, nil
	}

	return nil, lauf.Unbekannt{Kennung: kennung}
}
