// Package auftrag enthält den Messauftrag und den daraus gebundenen Plan nach SPEC-001. Es gehört nicht
// zur öffentlichen API (ADR-0001).
//
// GRENZE: Seeds, Ressourcen und Budgets für Zeit und Arbeitsspeicher fehlen, kein Modul im Repo verwendet
// sie. Die Betriebsart der Eingabe nach SPEC-044 bindet der Start des Laufs, Ausgabeziele bindet der Plan nicht.
package auftrag

import "github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"

// Schlüssel der Angaben zum Auftrag in einem Konfigurationsfehler. Die Schlüssel zu Rate und Kanälen
// nennt das Paket modul.
const (
	SchluesselModule          = "modules"
	SchluesselAbhaengigkeiten = "dependencies"
	SchluesselLaenge          = "frame_count"
	SchluesselErgebnisplatz   = "result_store_bytes"
	SchluesselBetriebsart     = "input_mode"
)

// Besondere Angaben in Quellprofil und Auftrag.
const (
	// UnbekannteLaenge steht in Quellprofil.Laenge, wenn erst das Ende der Quelle die Länge ergibt.
	UnbekannteLaenge = -1
	// OhneGrenze steht in Auftrag.Ergebnisplatz, wenn das Ergebnisziel keine Speichergrenze hat.
	OhneGrenze = -1
)

// Quellprofil beschreibt die Quelle, soweit sie vor dem Start bekannt ist.
type Quellprofil struct {
	Eingang modul.Eingang
	// Laenge ist die Zahl der Frames einschließlich Lücken oder UnbekannteLaenge.
	Laenge int64
}

// Modulwahl nennt ein Modul und die Werte, die von seinen Vorgaben abweichen.
type Modulwahl struct {
	Kennung string
	Werte   map[string]float64
}

// Auftrag ist die Eingabe der Planung.
type Auftrag struct {
	Quelle Quellprofil
	Module []Modulwahl
	// Ergebnisplatz sind die Bytes, die der Ergebnisstand dieses Auftrags ab der Annahme belegen darf,
	// oder OhneGrenze. Ein Stand, den der Auftrag bei der Annahme ersetzt, zählt als frei (SPEC-067).
	//
	// GRENZE: Die Planung rechnet bis 2^60 Bytes ohne Überlauf.
	Ergebnisplatz int64
	// Ersetzt ist die Kennung eines beendeten Laufs, an dessen Stelle dieser Auftrag tritt, oder leer.
	Ersetzt string
}

// Plan ist ein angenommener Auftrag. Er gehört dem Aufrufer.
type Plan struct {
	Quelle Quellprofil
	// Module sind nach Kennung geordnet, unabhängig von der Reihenfolge der Auswahl.
	Module []Modulplan
	// Hinweis fehlt, wenn die Ergebnisse ganz in den Platz passen, und bei unbekannter Länge.
	Hinweis *Platzhinweis
	// Ersetzt übernimmt die Angabe des Auftrags. Ob der Lauf beendet ist, prüft erst der Start.
	Ersetzt string
}

// Modulplan ist ein Modul mit Version und geprüften Werten. Die wirksamen Werte nennt Plan.Angaben.
type Modulplan struct {
	Kennung string
	Version string
	Plan    modul.Plan
}

// Platzhinweis heißt, dass die erwarteten Ergebnisse der ganzen Quelle nicht in den Platz passen. Der
// Auftrag darf trotzdem starten und endet an der Grenze mit einem Teilstand (SPEC-067). Das gilt ab einem
// Platz von ergebnis.Abschlussreserve, darunter lehnt die Ablage den Stand ab.
type Platzhinweis struct {
	// Reicht ist die größte Zahl der Frames ab Beginn der Quelle, deren Ergebnisse nach dem Umfang der
	// Module ganz in den Platz passen. Nennt ein Modul nur eine Obergrenze, kann auch mehr passen. Bei
	// null passt kein Frame.
	Reicht int64
}
