package driving

import "github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"

// Auftragsplanung ist die Operation „Auftrag planen“.
type Auftragsplanung interface {
	// Plane prüft den Auftrag und bindet seine Module. Eine Ablehnung ist ein
	// modul.Konfigurationsfehler, derselbe Auftrag ergibt immer dieselbe. Der Auftrag bleibt beim
	// Aufrufer.
	Plane(auftrag auftrag.Auftrag) (auftrag.Plan, error)
}
