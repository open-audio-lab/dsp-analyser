package medien

import (
	"bytes"
	"encoding/binary"
	"math"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
)

// Formatcodes und Feldlängen nach SPEC-089.
const (
	codePCM        = 1
	codeFloat      = 3
	codeExtensible = 0xFFFE

	laengeFormat     = 16
	laengeExtensible = 40

	// maskeStereo nennt vorn links und vorn rechts.
	maskeStereo = 0x3
)

// unterformat folgt in der GUID eines Extensible-Formats auf den zwei Bytes langen Formatcode.
const unterformat = "\x00\x00\x00\x00\x10\x00\x80\x00\x00\xAA\x00\x38\x9B\x71"

// format beschreibt verschachtelte Samples in Little Endian.
type format struct {
	rate int
	// kanaele enthält die Bezeichnungen in Dateireihenfolge.
	kanaele    []string
	bits       int
	gleitkomma bool
}

func (f format) samplebytes() int { return f.bits / 8 }

func (f format) framebytes() int { return f.samplebytes() * len(f.kanaele) }

// liesFormat prüft einen fmt-Abschnitt, der bei Byte beginn anfängt. Felder ab laengeExtensible fehlen.
func liesFormat(felder []byte, beginn int64) (format, error) {
	if len(felder) < laengeFormat {
		return format{}, formatfehler(beginn, "fmt-Abschnitt hat %d statt mindestens %d Bytes", len(felder), laengeFormat)
	}

	code := binary.LittleEndian.Uint16(felder)
	kanaele := int(binary.LittleEndian.Uint16(felder[2:]))
	rate := int64(binary.LittleEndian.Uint32(felder[4:]))
	bits := int(binary.LittleEndian.Uint16(felder[14:]))

	var erweitert erweiterung

	if code == codeExtensible {
		var err error
		if erweitert, err = liesErweiterung(felder, beginn); err != nil {
			return format{}, err
		}

		code = erweitert.code
	}

	f := format{rate: int(rate), bits: bits, gleitkomma: code == codeFloat}

	if !unterstuetzt(code, bits) {
		return format{}, formatfehler(beginn, "Format mit Code %d und %d Bit ist nicht unterstützt", code, bits)
	}

	if erweitert.vorhanden && !erweitert.passtZu(f) {
		return format{}, formatfehler(beginn+18, "%d gültige von %d Bit sind nicht unterstützt", erweitert.gueltig, bits)
	}

	if err := pruefeUmfang(kanaele, rate, beginn); err != nil {
		return format{}, err
	}

	f.kanaele = bezeichnungen(kanaele, erweitert.maske)

	if ist := int(binary.LittleEndian.Uint16(felder[12:])); ist != f.framebytes() {
		return format{}, formatfehler(beginn+12, "Framegröße %d statt %d Bytes", ist, f.framebytes())
	}

	soll := rate * int64(f.framebytes())
	if ist := int64(binary.LittleEndian.Uint32(felder[8:])); ist != soll {
		return format{}, formatfehler(beginn+8, "Datenrate %d statt %d Bytes/s", ist, soll)
	}

	return f, nil
}

func unterstuetzt(code uint16, bits int) bool {
	switch code {
	case codePCM:
		return bits == 16 || bits == 24 || bits == 32
	case codeFloat:
		return bits == 32
	default:
		return false
	}
}

// erweiterung enthält die Felder, die Extensible zum Format ergänzt.
type erweiterung struct {
	vorhanden bool
	code      uint16
	gueltig   int
	maske     uint32
}

func liesErweiterung(felder []byte, beginn int64) (erweiterung, error) {
	if len(felder) < laengeExtensible {
		return erweiterung{}, formatfehler(beginn, "Extensible hat %d statt mindestens %d Bytes", len(felder), laengeExtensible)
	}

	if n := binary.LittleEndian.Uint16(felder[16:]); n < laengeExtensible-laengeFormat-2 {
		return erweiterung{}, formatfehler(beginn+16, "Extensible nennt nur %d zusätzliche Bytes", n)
	}

	if !bytes.Equal(felder[26:laengeExtensible], []byte(unterformat)) {
		return erweiterung{}, formatfehler(beginn+24, "Format mit Code %d, %d Bit und Unterformat %x ist nicht unterstützt",
			codeExtensible, binary.LittleEndian.Uint16(felder[14:]), felder[24:laengeExtensible])
	}

	return erweiterung{
		vorhanden: true,
		code:      binary.LittleEndian.Uint16(felder[24:]),
		gueltig:   int(binary.LittleEndian.Uint16(felder[18:])),
		maske:     binary.LittleEndian.Uint32(felder[20:]),
	}, nil
}

// passtZu vergleicht die gültigen mit den gespeicherten Bits.
func (e erweiterung) passtZu(f format) bool {
	if f.gleitkomma {
		return e.gueltig == f.bits
	}

	return e.gueltig <= f.bits && unterstuetzt(codePCM, e.gueltig)
}

// pruefeUmfang trennt die Grenzen aus SPEC-026 von ungültigen und nicht gelieferten Angaben.
func pruefeUmfang(kanaele int, rate, beginn int64) error {
	switch {
	case kanaele > audio.MeisteKanaele:
		return ueberGrenze(modul.SchluesselKanaele, "%d Kanäle sind mehr als %d", kanaele, audio.MeisteKanaele)
	case rate > audio.GroessteRate:
		return ueberGrenze(modul.SchluesselRate, "%d Hz sind mehr als %d", rate, audio.GroessteRate)
	case kanaele < 1 || kanaele > 2:
		return formatfehler(beginn+2, "%d Kanäle sind nicht unterstützt, nur Mono und Stereo", kanaele)
	case rate < audio.KleinsteRate:
		return formatfehler(beginn+4, "Abtastrate %d Hz liegt unter %d Hz", rate, audio.KleinsteRate)
	default:
		return nil
	}
}

// bezeichnungen benennt einen oder zwei Kanäle. Maske null heißt, dass die Datei keine Positionen nennt.
func bezeichnungen(kanaele int, maske uint32) []string {
	switch {
	case kanaele == 1:
		return []string{"M"}
	case maske == 0 || maske&maskeStereo == maskeStereo:
		return []string{"L", "R"}
	default:
		return []string{"1", "2"}
	}
}

// entschluessle schreibt die Samples eines Kanals. Jeder Integerwert wird linksbündig in 32 Bit gelesen, der Teiler
// 2³¹ gilt damit für jede Breite. Gerundet wird nur bei 32 Bit, und zwar einmal.
func (f format) entschluessle(ziel []float32, roh []byte, kanal int) {
	for i := range ziel {
		b := roh[i*f.framebytes()+kanal*f.samplebytes():]

		switch {
		case f.gleitkomma:
			ziel[i] = math.Float32frombits(binary.LittleEndian.Uint32(b))
		case f.bits == 16:
			ziel[i] = anteil(uint32(binary.LittleEndian.Uint16(b)) << 16)
		case f.bits == 24:
			ziel[i] = anteil(uint32(binary.LittleEndian.Uint16(b))<<8 | uint32(b[2])<<24)
		default:
			ziel[i] = anteil(binary.LittleEndian.Uint32(b))
		}
	}
}

func anteil(wort uint32) float32 { return float32(int32(wort)) / (1 << 31) }
