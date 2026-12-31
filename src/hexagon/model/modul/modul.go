// Package modul enthält den Vertrag eines Analysemoduls nach SPEC-033 mit Profil, Plan und Ausgaben.
//
// KOPPLUNG: Jedes Modul besteht den Vertragstest im Paket vertrag darunter (ADR-0005).
//
// GRENZE: Ereignisse beim Verarbeiten und ein Seed beim Starten fehlen im Vertrag. Beide kommen mit
// dem ersten Modul, das sie verwendet.
package modul

import "github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"

// Modul ist ein registrierbares Analysemodul ohne eigenen Zustand.
type Modul interface {
	Profil() Profil
	// Planen bindet Eingang und Werte. Eine Ablehnung ist ein Konfigurationsfehler.
	Planen(eingang Eingang, werte map[string]float64) (Plan, error)
}

// Plan ist ein geprüfter, unveränderlicher Plan. Aus ihm entstehen beliebig viele Instanzen.
type Plan interface {
	Angaben() Angaben
	// Starten liefert eine Instanz mit leerer Historie, deren erster Frame am Ort liegt.
	Starten(ort audio.Ort) (Instanz, error)
}

// Angaben sind die wirksamen Werte und der Bedarf eines Plans.
type Angaben struct {
	Eingang Eingang
	Werte   map[string]float64
	// Latenz ist die Zahl der Frames vom Beginn eines Messintervalls bis zu seiner Ausgabe.
	Latenz int64
	// Speicher ist der Bedarf einer Instanz für Samples in Bytes.
	Speicher int64
}

// Instanz ist ein Lauf mit eigener Historie. Nach Abschliessen oder Abbrechen ist er beendet, bis
// Zuruecksetzen ihn neu beginnt.
type Instanz interface {
	// Verarbeiten liest den Block ab dem Frame mit dem Index ab. Es darf weniger verbrauchen als
	// angeboten. Den Rest bietet der Aufrufer mit größerem Index erneut an. Bei einem Fehler ist
	// nichts verbraucht. Der Block gilt nur bis zur Rückkehr.
	Verarbeiten(block *audio.Block, ab int) (Fortschritt, error)
	// Luecke trennt die Historie und liefert das markierte Intervall.
	Luecke(luecke audio.Luecke) ([]Ausgabe, error)
	// Abschliessen liefert die verbleibenden Ausgaben. Ist der Lauf beendet, liefert es keine.
	Abschliessen() ([]Ausgabe, error)
	// Abbrechen liefert den Teilstand mit dem Grund als Vorbehalt. Position ist der erste nicht
	// verbrauchte Frame. Ist der Lauf beendet, liefert es keine Ausgaben.
	Abbrechen(grund string, position int64) ([]Ausgabe, error)
	// Zuruecksetzen beginnt am Ort einen unabhängigen Lauf desselben Plans. Dessen Auftragskennung
	// vergibt die Auftragssteuerung.
	Zuruecksetzen(ort audio.Ort) error
}

// Fortschritt ist das Ergebnis einer Verarbeitung.
type Fortschritt struct {
	Verbraucht int
	Ausgaben   []Ausgabe
	Bedarf     Bedarf
}

// Bedarf nennt, was das Modul bis zur nächsten Ausgabe braucht. Bei null verbrauchten Frames ist
// der Grund gesetzt.
type Bedarf struct {
	Frames int64
	Grund  string
}
