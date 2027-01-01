// Package driven enthält die Ports, über die der Kern Adapter aufruft (SPEC-044). Es gehört nicht zur
// öffentlichen API (ADR-0001).
//
// KOPPLUNG: Jeder Adapter besteht den Vertragstest im Paket vertrag darunter (ADR-0005).
package driven

import "github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"

// Ergebnisziel ist die Operation „Ergebnis veröffentlichen“.
type Ergebnisziel interface {
	// Veroeffentliche übernimmt den Datensatz ganz oder gar nicht. Ohne Fehler ist die Übernahme
	// bestätigt. Der Datensatz bleibt beim Aufrufer. Ablehnungen sind:
	//   - ergebnis.Rueckstau: Derselbe Datensatz ist erneut anzubieten.
	//   - ergebnis.Grenzfehler: Von diesem Auftrag passt nur noch der Abschluss.
	//   - ergebnis.Ausgabefehler: Das Ziel ist für diesen Auftrag ausgefallen.
	//   - modul.Zustandsfehler: Der Auftrag ist abgeschlossen.
	//
	// GRENZE: Revisionen vergibt der Dienst. Das Ziel prüft nicht, ob eine fehlt oder erneut kommt.
	Veroeffentliche(datensatz ergebnis.Datensatz) error
}

// Ergebnisanlage ist die Operation „Ergebnisstand anlegen“ eines Ziels mit eigener Ablage.
type Ergebnisanlage interface {
	// Eroeffne legt vor dem ersten Datensatz einen leeren Stand an. Fehlt der Platz dafür, ist die
	// Ablehnung ein ergebnis.Grenzfehler. Besteht schon ein Stand, ist sie ein ergebnis.Ausgabefehler.
	//
	// Nennt ersetzt einen Auftrag, entfällt dessen Stand im selben Schritt, und sein Platz zählt als frei.
	// Besteht dieser Stand nicht, ist die Ablehnung ein ergebnis.Ausgabefehler. Nach jeder Ablehnung sind
	// alle Stände unverändert.
	Eroeffne(auftrag, ersetzt string) error
}

// Ergebnisleser ist die Operation „Ergebnisstand lesen“.
type Ergebnisleser interface {
	// Stand liefert das Bestätigte zu einem Auftrag. Ohne Stand zu diesem Auftrag ist der zweite Wert
	// falsch.
	Stand(auftrag string) (ergebnis.Stand, bool)
}
