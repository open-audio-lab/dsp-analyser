package medien_test

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"slices"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/adapters/driven/medien"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/umwandlung"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driven"
)

// Formatcodes nach SPEC-089, hier ausgeschrieben.
const (
	pcm        = 1
	gleitkomma = 3
	extensible = 0xFFFE
)

// wav baut eine Datei Byte für Byte, unabhängig vom Leser.
type wav struct {
	code, bits, rate, kanaele int
	// erweitert schreibt das Format als Extensible mit gueltig Bits und maske.
	erweitert bool
	gueltig   int
	maske     uint32
	daten     []byte
	// vor und nach sind fertige Abschnitte um den data-Abschnitt.
	vor, nach []byte
}

func (w wav) String() string {
	return fmt.Sprintf("Code %d, %d Bit, %d Hz, %d Kanäle, erweitert %t", w.code, w.bits, w.rate, w.kanaele, w.erweitert)
}

func le(werte ...any) []byte {
	var b []byte

	for _, wert := range werte {
		var err error
		if b, err = binary.Append(b, binary.LittleEndian, wert); err != nil {
			panic(err)
		}
	}

	return b
}

func abschnitt(kennung string, inhalt []byte) []byte {
	b := slices.Concat([]byte(kennung), le(uint32(len(inhalt))), inhalt)
	if len(inhalt)%2 == 1 {
		b = append(b, 0)
	}

	return b
}

func riff(abschnitte ...[]byte) []byte {
	inhalt := slices.Concat(abschnitte...)

	return slices.Concat([]byte("RIFF"), le(uint32(len(inhalt)+4)), []byte("WAVE"), inhalt)
}

func (w wav) formatabschnitt() []byte {
	code := w.code
	if w.erweitert {
		code = extensible
	}

	frame := w.kanaele * w.bits / 8
	felder := le(uint16(code), uint16(w.kanaele), uint32(w.rate), uint32(w.rate*frame), uint16(frame), uint16(w.bits))

	if w.erweitert {
		felder = slices.Concat(felder, le(uint16(22), uint16(w.gueltig), w.maske, uint16(w.code)),
			[]byte{0, 0, 0, 0, 0x10, 0, 0x80, 0, 0, 0xAA, 0, 0x38, 0x9B, 0x71})
	}

	return abschnitt("fmt ", felder)
}

func (w wav) datei() []byte {
	return riff(w.formatabschnitt(), w.vor, abschnitt("data", w.daten), w.nach)
}

// mit verschachtelt die Samples je Kanal.
func (w wav) mit(kanaele [][]float64) wav {
	w.daten = nil

	for i := range kanaele[0] {
		for _, samples := range kanaele {
			w.daten = append(w.daten, w.sample(samples[i])...)
		}
	}

	return w
}

func (w wav) sample(wert float64) []byte {
	if w.code == gleitkomma {
		return le(math.Float32bits(float32(wert)))
	}

	return le(int32(wert * math.Exp2(float64(w.bits-1))))[:w.bits/8]
}

// formate sind alle Sampleformate, jeweils schlicht und als Extensible.
func formate() []wav {
	var alle []wav

	for _, f := range []wav{{code: pcm, bits: 16}, {code: pcm, bits: 24}, {code: pcm, bits: 32}, {code: gleitkomma, bits: 32}} {
		erweitert := f
		erweitert.erweitert, erweitert.gueltig = true, f.bits
		alle = append(alle, f, erweitert)
	}

	return alle
}

// einfach ist eine Datei mit 44 Byte Kopf und vier Frames in Mono mit 16 Bit.
func einfach() wav {
	return wav{code: pcm, bits: 16, rate: 48_000, kanaele: 1, daten: []byte{1, 0, 2, 0, 3, 0, 4, 0}}
}

// speicherdatei ist ein Inhalt ohne Dateisystem.
type speicherdatei struct{ *bytes.Reader }

func (speicherdatei) Close() error { return nil }

func oeffneBytes(b []byte) (driven.Audioquelle, error) {
	return medien.OeffneInhalt(speicherdatei{bytes.NewReader(b)}, int64(len(b)))
}

func schreibe(t testing.TB, b []byte) string {
	t.Helper()

	pfad := filepath.Join(t.TempDir(), "probe.wav")
	if err := os.WriteFile(pfad, b, 0o600); err != nil {
		t.Fatal(err)
	}

	return pfad
}

// lese liefert die Samples je Kanal, die Blocklängen und die Kanalbezeichnungen bis zum Ende oder ersten Fehler.
func lese(q driven.Audioquelle) (kanaele [][]float64, laengen []int, namen []string, err error) {
	kanaele = make([][]float64, q.Profil().Eingang.Kanaele)

	for {
		lesung, fehler := q.Lies()
		if fehler != nil || lesung.Ende {
			return kanaele, laengen, namen, fehler
		}

		if fehler := lesung.Pruefe(); fehler != nil {
			return kanaele, laengen, namen, fehler
		}

		for k := range kanaele {
			kanaele[k] = umwandlung.Anhaengen(kanaele[k], lesung.Block, k, 0, lesung.Block.Frames())
		}

		laengen = append(laengen, lesung.Block.Frames())
		namen = lesung.Block.Kopf().Kanaele
	}
}

func mussOeffnen(t testing.TB, b []byte) driven.Audioquelle {
	t.Helper()

	q, err := oeffneBytes(b)
	if err != nil {
		t.Fatal(err)
	}

	return q
}
