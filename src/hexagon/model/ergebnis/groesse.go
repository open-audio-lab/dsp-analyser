package ergebnis

import "github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"

// Zählweise der Ergebnisablage nach SPEC-067 in Bytes.
const (
	GroesseDatensatz = 256
	GroesseWert      = 112
	// FreierText ist die Länge, bis zu der ein Text in den beiden Größen enthalten ist.
	FreierText = 64
	// Abschlussreserve ist der Platz, der bis zum Abschluss eines Auftrags für diesen frei bleibt.
	Abschlussreserve = 4096
)

// Groesse liefert die Bytes, mit denen der Datensatz zählt. Sie hängt nur von seinem Inhalt ab, nicht
// vom Rechner.
func (d Datensatz) Groesse() int64 {
	summe := GroesseDatensatz + ueberhang(d.Auftrag, d.Modul, d.Ereignis, string(d.Art), d.Abschnitt,
		string(d.Ausfuehrung), string(d.Abschluss))

	for _, w := range d.Werte {
		summe += GroesseWert + ueberhang(w.Name, w.Einheit, string(w.Status), w.Grund)
	}

	return int64(summe)
}

// GroesseUmfang liefert die Bytes, mit denen die Ausgaben eines Moduls zählen, wenn kein Text länger als
// FreierText ist.
func GroesseUmfang(u modul.Umfang) int64 {
	return u.Ausgaben*GroesseDatensatz + u.Werte*GroesseWert
}

func ueberhang(texte ...string) int {
	summe := 0
	for _, text := range texte {
		summe += max(0, len(text)-FreierText)
	}

	return summe
}
