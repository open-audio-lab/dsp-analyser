package modul

import (
	"fmt"
	"maps"
	"math"
	"slices"
)

// Schlüssel der Angaben zum Eingang in einem Konfigurationsfehler.
const (
	SchluesselRate    = "rate_hz"
	SchluesselKanaele = "channels"
)

// Richtung nennt, ob ein Anschluss Daten aufnimmt oder abgibt.
type Richtung string

// Richtungen eines Anschlusses.
const (
	Eingehend Richtung = "input"
	Ausgehend Richtung = "output"
)

// Anschluss beschreibt einen Signalanschluss eines Moduls.
type Anschluss struct {
	Name     string
	Richtung Richtung
	Einheit  string
}

// Parameter beschreibt einen einstellbaren Wert. Kleinster und Groesster sind eingeschlossen.
type Parameter struct {
	Schluessel string
	// Name ist der deutsche Anzeigename.
	Name       string
	Einheit    string
	Vorgabe    float64
	Kleinster  float64
	Groesster  float64
	Ganzzahlig bool
}

func (p Parameter) pruefe(wert float64) string {
	switch {
	// Die Verneinung weist auch NaN ab.
	case !(wert >= p.Kleinster && wert <= p.Groesster):
		return fmt.Sprintf("%v liegt nicht in %v bis %v %s", wert, p.Kleinster, p.Groesster, p.Einheit)
	case p.Ganzzahlig && wert != math.Trunc(wert):
		return fmt.Sprintf("%v ist keine ganze Zahl", wert)
	default:
		return ""
	}
}

// Bereich ist ein Zahlenbereich mit eingeschlossenen Grenzen.
type Bereich struct {
	Kleinster int
	Groesster int
}

func (b Bereich) enthaelt(wert int) bool { return wert >= b.Kleinster && wert <= b.Groesster }

// Profil beschreibt ein Modul nach SPEC-001, unabhängig von einem Auftrag.
type Profil struct {
	Kennung string
	// Name ist der deutsche Anzeigename.
	Name        string
	Version     string
	Anschluesse []Anschluss
	Parameter   []Parameter
	// Bedingungen nennt Regeln, die mehrere Parameter verbinden, als Anzeigetext mit deren Namen.
	Bedingungen []string
	Kanaele     Bereich
	Raten       Bereich
	// Samplefaehig sagt, dass das Modul einzelne Frames annimmt. Sonst braucht es ein festes Raster.
	Samplefaehig bool
	// Abhaengigkeiten sind Kennungen der Module, deren Ergebnisse dieses Modul braucht.
	Abhaengigkeiten []string
}

// Eingang beschreibt den Strom, für den ein Modul geplant wird.
type Eingang struct {
	Rate    int
	Kanaele int
}

// Binde prüft Eingang und Werte gegen das Profil und ergänzt fehlende Werte um die Vorgaben. Jede
// Ablehnung ist ein Konfigurationsfehler. Bedingungen prüft das Modul selbst.
func (p Profil) Binde(eingang Eingang, werte map[string]float64) (map[string]float64, error) {
	if !p.Raten.enthaelt(eingang.Rate) {
		return nil, p.fehler(SchluesselRate, "%d Hz liegt nicht in %d bis %d Hz",
			eingang.Rate, p.Raten.Kleinster, p.Raten.Groesster)
	}

	if !p.Kanaele.enthaelt(eingang.Kanaele) {
		return nil, p.fehler(SchluesselKanaele, "%d liegt nicht in %d bis %d",
			eingang.Kanaele, p.Kanaele.Kleinster, p.Kanaele.Groesster)
	}

	wirksam := map[string]float64{}

	for _, parameter := range p.Parameter {
		wert, gesetzt := werte[parameter.Schluessel]
		if !gesetzt {
			wert = parameter.Vorgabe
		}

		if grund := parameter.pruefe(wert); grund != "" {
			return nil, p.fehler(parameter.Schluessel, "%s", grund)
		}

		wirksam[parameter.Schluessel] = wert
	}

	// Sortiert, damit bei mehreren unbekannten Schlüsseln immer derselbe gemeldet wird.
	for _, schluessel := range slices.Sorted(maps.Keys(werte)) {
		if _, bekannt := wirksam[schluessel]; !bekannt {
			return nil, p.fehler(schluessel, "unbekannter Parameter")
		}
	}

	return wirksam, nil
}

func (p Profil) fehler(schluessel, form string, werte ...any) error {
	return Konfigurationsfehler{Modul: p.Kennung, Schluessel: schluessel, Grund: fmt.Sprintf(form, werte...)}
}
