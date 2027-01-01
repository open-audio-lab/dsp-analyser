package medien

import (
	"encoding/binary"
	"fmt"
	"io"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
)

const (
	// groessteDatei ist die Grenze aus SPEC-026 in Bytes.
	groessteDatei = 4 << 30
	// meisteAbschnitte begrenzt den Durchgang durch eine Datei aus lauter leeren Abschnitten.
	meisteAbschnitte = 1024

	laengeRIFFKopf      = 12
	laengeAbschnittKopf = 8
)

// container ist der geprüfte Aufbau einer Datei. Der data-Abschnitt beginnt bei Byte daten und enthält laenge Frames.
type container struct {
	format format
	daten  int64
	laenge int64
}

// liesContainer prüft die Regeln zum WAV-Container aus LH-FA-26.a vor dem ersten Sample.
func liesContainer(datei io.ReaderAt, groesse int64) (container, error) {
	if groesse > groessteDatei {
		return container{}, ueberGrenze("bytes", "%d Bytes sind mehr als %d", groesse, int64(groessteDatei))
	}

	d := &durchgang{datei: datei, groesse: groesse}
	if err := d.liesKopf(); err != nil {
		return container{}, err
	}

	for n := 0; d.position < d.ende; n++ {
		if n == meisteAbschnitte {
			return container{}, formatfehler(d.position, "mehr als %d Abschnitte", meisteAbschnitte)
		}

		if err := d.liesAbschnitt(); err != nil {
			return container{}, err
		}
	}

	return d.container, d.pruefeSchluss()
}

// durchgang ist die Leseposition zwischen zwei Abschnitten.
type durchgang struct {
	datei     io.ReaderAt
	groesse   int64
	position  int64
	ende      int64
	container container
	hatFormat bool
	hatDaten  bool
}

func (d *durchgang) liesKopf() error {
	var kopf [laengeRIFFKopf]byte
	if d.groesse < int64(len(kopf)) {
		return formatfehler(0, "%d Bytes sind kürzer als der Kopf", d.groesse)
	}

	if err := d.lies(kopf[:], 0); err != nil {
		return err
	}

	if string(kopf[:4]) != "RIFF" {
		return formatfehler(0, "Kennung %q statt %q", kopf[:4], "RIFF")
	}

	if string(kopf[8:]) != "WAVE" {
		return formatfehler(8, "Kennung %q statt %q", kopf[8:], "WAVE")
	}

	d.position = laengeRIFFKopf
	d.ende = laengeAbschnittKopf + int64(binary.LittleEndian.Uint32(kopf[4:]))

	// Ein Byte über das Dateiende hinaus kann das fehlende Füllbyte sein. Ist es das nicht, scheitert der letzte
	// Abschnitt.
	if d.ende < laengeRIFFKopf || d.ende > d.groesse+1 {
		return formatfehler(4, "Container endet laut Kopf bei Byte %d, die Datei hat %d", d.ende, d.groesse)
	}

	return nil
}

func (d *durchgang) liesAbschnitt() error {
	var kopf [laengeAbschnittKopf]byte

	grenze := min(d.ende, d.groesse)
	if grenze-d.position < int64(len(kopf)) {
		return formatfehler(d.position, "%d Bytes sind kein vollständiger Abschnitt", grenze-d.position)
	}

	if err := d.lies(kopf[:], d.position); err != nil {
		return err
	}

	beginn := d.position + laengeAbschnittKopf
	laenge := int64(binary.LittleEndian.Uint32(kopf[4:]))

	if laenge > grenze-beginn {
		return formatfehler(d.position, "Abschnitt %q nennt %d Bytes, vorhanden sind %d", kopf[:4], laenge, grenze-beginn)
	}

	d.position = beginn + laenge + laenge%2

	switch string(kopf[:4]) {
	case "fmt ":
		return d.uebernimmFormat(beginn, laenge)
	case "data":
		return d.uebernimmDaten(beginn, laenge)
	default:
		return nil
	}
}

func (d *durchgang) uebernimmFormat(beginn, laenge int64) error {
	if d.hatFormat {
		return formatfehler(beginn, "zweiter fmt-Abschnitt")
	}

	d.hatFormat = true

	felder := make([]byte, min(laenge, laengeExtensible))
	if err := d.lies(felder, beginn); err != nil {
		return err
	}

	var err error

	d.container.format, err = liesFormat(felder, beginn)

	return err
}

func (d *durchgang) uebernimmDaten(beginn, laenge int64) error {
	if !d.hatFormat {
		return formatfehler(beginn, "data-Abschnitt ohne vorherigen fmt-Abschnitt")
	}

	if d.hatDaten {
		return formatfehler(beginn, "zweiter data-Abschnitt")
	}

	frame := int64(d.container.format.framebytes())
	if rest := laenge % frame; rest != 0 {
		return formatfehler(beginn+laenge-rest, "nach %d ganzen Frames bleiben %d verwaiste Bytes", laenge/frame, rest)
	}

	d.hatDaten = true
	d.container.daten = beginn
	d.container.laenge = laenge / frame

	return nil
}

func (d *durchgang) pruefeSchluss() error {
	if !d.hatDaten {
		return formatfehler(d.position, "data-Abschnitt fehlt")
	}

	if schluss := max(d.position, d.ende); d.container.laenge == 0 && schluss < d.groesse {
		return formatfehler(schluss, "data-Abschnitt ist leer, nach dem Container folgen %d Bytes", d.groesse-schluss)
	}

	return nil
}

func (d *durchgang) lies(ziel []byte, ab int64) error {
	if n, err := d.datei.ReadAt(ziel, ab); n < len(ziel) {
		return formatfehler(ab+int64(n), "Datei ist nicht lesbar: %v", ohnePfad(err))
	}

	return nil
}

// formatfehler nennt Container und Byteposition ab Dateibeginn.
func formatfehler(position int64, form string, werte ...any) error {
	return audio.Eingabefehler{
		Kanal: audio.OhneKanal, Grund: fmt.Sprintf("RIFF/WAVE, Byte %d: ", position) + fmt.Sprintf(form, werte...),
	}
}

func ueberGrenze(schluessel, form string, werte ...any) error {
	return modul.Konfigurationsfehler{Schluessel: schluessel, Grund: fmt.Sprintf(form, werte...)}
}
