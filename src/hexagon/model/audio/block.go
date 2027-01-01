// Package audio enthält den Audioblock und die Lücke nach SPEC-002 (ARC-001). NeuerBlock und
// NeueLuecke prüfen ihre Angaben, eine Ablehnung ist ein Eingabefehler. Die Nullwerte beider Typen
// sind ungeprüft und stehen für keinen Inhalt.
package audio

import (
	"fmt"
	"math"
	"slices"
)

// Kopf beschreibt einen Block ohne seine Samples.
type Kopf struct {
	Ort

	// Kanaele enthält die Bezeichnungen in der Reihenfolge der Kanalindizes.
	Kanaele []string
	Quelle  Zeitbezug
}

func (k Kopf) pruefe(frames int) error {
	if frames < 1 || frames > LaengsterBlock {
		return ungueltig("Blocklänge %d liegt nicht in 1 bis %d Frames", frames, LaengsterBlock)
	}

	if err := PruefeOrt(k.Ort, int64(frames)); err != nil {
		return err
	}

	if err := k.Quelle.pruefe(); err != nil {
		return err
	}

	if n := len(k.Kanaele); n < 1 || n > MeisteKanaele {
		return ungueltig("Kanalzahl %d liegt nicht in 1 bis %d", n, MeisteKanaele)
	}

	for i, name := range k.Kanaele {
		if name == "" {
			return ungueltig("Bezeichnung von Kanal %d fehlt", i)
		}

		if slices.Contains(k.Kanaele[:i], name) {
			return ungueltig("Kanalbezeichnung %q kommt mehrfach vor", name)
		}
	}

	return nil
}

// Block ist ein Abschnitt gleich langer Kanäle mit endlichen Samples. Er verweist auf die Puffer
// seines Erzeugers und gilt bis zur Rückgabe. Wer Werte länger braucht, übernimmt sie über das Paket
// umwandlung.
type Block struct {
	kopf    Kopf
	samples [][]float32
}

// NeuerBlock prüft Kopf und Samples. Der Block verwendet die übergebenen Puffer ohne Kopie, der
// Erzeuger ändert sie bis zur Rückgabe des Blocks nicht. Puffer, die sich überlappen, lehnt die
// Funktion ab, damit ein geschriebener Kanal keinen anderen ändert.
func NeuerBlock(kopf Kopf, samples [][]float32) (*Block, error) {
	if len(samples) != len(kopf.Kanaele) {
		return nil, ungueltig("%d Puffer passen nicht zu %d Kanalbezeichnungen", len(samples), len(kopf.Kanaele))
	}

	frames := 0
	if len(samples) > 0 {
		frames = len(samples[0])
	}

	if err := kopf.pruefe(frames); err != nil {
		return nil, err
	}

	for i, puffer := range samples {
		if len(puffer) != frames {
			return nil, ungueltig("Kanal %d hat %d statt %d Frames", i, len(puffer), frames)
		}

		for k, frueher := range samples[:i] {
			if ueberlappen(frueher, puffer) {
				return nil, ungueltig("Kanal %d und %d teilen sich einen Puffer", k, i)
			}
		}
	}

	for i, puffer := range samples {
		for j, wert := range puffer {
			if w := float64(wert); math.IsNaN(w) || math.IsInf(w, 0) {
				return nil, Eingabefehler{Kanal: i, Frame: kopf.Start + int64(j), Grund: "Wert ist in Float32 nicht endlich"}
			}
		}
	}

	kopf.Kanaele = slices.Clone(kopf.Kanaele)

	return &Block{kopf, slices.Clone(samples)}, nil
}

// ueberlappen vergleicht zwei gleich lange Puffer mit mindestens einem Frame. Überlappen sie sich,
// liegt der Anfang des einen im anderen.
func ueberlappen(a, b []float32) bool {
	for i := range a {
		if &a[i] == &b[0] || &b[i] == &a[0] {
			return true
		}
	}

	return false
}

// Kopf liefert die Angaben des Blocks. Änderungen am Ergebnis wirken nicht auf den Block.
func (b *Block) Kopf() Kopf {
	k := b.kopf
	k.Kanaele = slices.Clone(k.Kanaele)

	return k
}

// Ort liefert Strom, Abschnitt und Beginn des Blocks.
func (b *Block) Ort() Ort { return b.kopf.Ort }

// Kanaele liefert die Kanalzahl.
func (b *Block) Kanaele() int { return len(b.samples) }

// Frames liefert die gültige Länge je Kanal.
func (b *Block) Frames() int {
	if len(b.samples) == 0 {
		return 0
	}

	return len(b.samples[0])
}

// Kanal liefert den Puffer eines Kanals ohne Kopie. Werte schreibt nur das Paket umwandlung hinein,
// weil es sie prüft. Ein Index außerhalb von 0 bis Kanaele()−1 bricht ab wie bei einem Slice.
func (b *Block) Kanal(index int) []float32 { return slices.Clip(b.samples[index]) }

// Ausschnitt liefert frames Frames ab dem Index ab als Block mit verschobenem Beginn. Er verwendet die Puffer
// dieses Blocks und gilt nicht länger als er. Ein leerer Ausschnitt oder einer außerhalb des Blocks bricht ab
// wie ein Index außerhalb eines Slice.
func (b *Block) Ausschnitt(ab, frames int) *Block {
	if ab < 0 || frames < 1 || frames > b.Frames()-ab {
		panic(fmt.Sprintf("Ausschnitt ab %d mit %d Frames aus einem Block mit %d", ab, frames, b.Frames()))
	}

	teil := &Block{b.kopf, make([][]float32, len(b.samples))}
	teil.kopf.Start += int64(ab)

	for i, puffer := range b.samples {
		teil.samples[i] = puffer[ab : ab+frames]
	}

	return teil
}

// Luecke steht für fehlende Frames mit bekannter Dauer in der Zeitbasis des Abschnitts.
type Luecke struct {
	ort   Ort
	dauer int64
}

// NeueLuecke prüft Ort und Dauer.
func NeueLuecke(ort Ort, dauer int64) (Luecke, error) {
	if dauer < 1 {
		return Luecke{}, ungueltig("Dauer der Lücke %d ist kleiner als ein Frame", dauer)
	}

	if err := PruefeOrt(ort, dauer); err != nil {
		return Luecke{}, err
	}

	return Luecke{ort, dauer}, nil
}

// Ort liefert Strom, Abschnitt und Beginn der Lücke.
func (l Luecke) Ort() Ort { return l.ort }

// Dauer liefert die Länge in Frames der Rate des Abschnitts.
func (l Luecke) Dauer() int64 { return l.dauer }
