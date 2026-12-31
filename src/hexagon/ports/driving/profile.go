// Package driving enthält die Ports, über die Adapter den Kern aufrufen (SPEC-044). Es gehört nicht
// zur öffentlichen API (ADR-0001).
package driving

import "github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"

// Profilabfrage ist die Operation „Profile abfragen“.
type Profilabfrage interface {
	// Profile liefert die verfügbaren Module, geordnet nach Kennung. Die Rückgabe gehört dem Aufrufer.
	Profile() []modul.Profil
}
