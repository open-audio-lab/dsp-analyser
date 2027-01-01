package medien

import (
	"encoding/binary"
	"fmt"
	"io"
	"strings"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
)

// GroessteDatei ist die Grenze aus SPEC-026 in Bytes.
const GroessteDatei int64 = 4 << 30

const (
	// meisteAbschnitte begrenzt den Durchgang durch eine Datei aus lauter leeren Abschnitten.
	meisteAbschnitte = 1024

	laengeRIFFKopf      = 12
	laengeAbschnittKopf = 8
	// laengeKennungAnhang reicht für die längste Kennung eines Anhangs.
	laengeKennungAnhang = 8

	// platzhalter steht für eine Größe, die beim Schreiben des Kopfes unbekannt war.
	platzhalter = 0xFFFFFFFF
)

// container ist der geprüfte Aufbau einer Datei. Der data-Abschnitt beginnt bei Byte daten und enthält laenge Frames.
type container struct {
	format format
	daten  int64
	laenge int64
}

// liesContainer prüft die Regeln zum WAV-Container aus LH-FA-26.a vor dem ersten Sample.
func liesContainer(datei io.ReaderAt, groesse int64) (container, error) {
	d := &durchgang{datei: datei, groesse: groesse}
	if err := d.liesKopf(); err != nil {
		return container{}, err
	}

	for n := 0; d.position < d.schluss(); n++ {
		if n == meisteAbschnitte {
			return container{}, formatfehler(d.position, "mehr als %d Abschnitte", meisteAbschnitte)
		}

		if err := d.liesAbschnitt(); err != nil {
			return container{}, err
		}
	}

	return d.container, d.pruefeAnhang()
}

// durchgang ist die Leseposition zwischen zwei Abschnitten.
type durchgang struct {
	datei    io.ReaderAt
	groesse  int64
	position int64
	// ende ist das Ende des Containers laut Kopf, mit dem Platzhalter das Dateiende.
	ende int64
	// offen heißt, dass der Container den Platzhalter nennt.
	offen     bool
	container container
	hatFormat bool
	hatDaten  bool
}

// schluss begrenzt den Durchgang. Die Größe des Containers zählt nach SPEC-064 erst nach dem Format.
func (d *durchgang) schluss() int64 {
	if !d.hatFormat {
		return d.groesse
	}

	return d.ende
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
	d.ende = d.groesse

	if laenge := binary.LittleEndian.Uint32(kopf[4:]); laenge == platzhalter {
		d.offen = true
	} else {
		d.ende = laengeAbschnittKopf + int64(laenge)
	}

	return nil
}

// pruefeGroessen folgt auf das Format. Ein Byte über das Dateiende hinaus kann das fehlende Füllbyte sein. Ist es
// das nicht, scheitert der letzte Abschnitt.
func (d *durchgang) pruefeGroessen() error {
	if d.groesse > GroessteDatei {
		return ueberGrenze("bytes", "%d Bytes sind mehr als %d", d.groesse, GroessteDatei)
	}

	if d.ende < d.position || d.ende > d.groesse+1 {
		return formatfehler(4, "Container endet laut Kopf bei Byte %d, die Datei hat %d", d.ende, d.groesse)
	}

	return nil
}

func (d *durchgang) liesAbschnitt() error {
	var kopf [laengeAbschnittKopf]byte

	grenze := min(d.schluss(), d.groesse)
	if grenze-d.position < int64(len(kopf)) {
		return formatfehler(d.position, "%d Bytes sind kein vollständiger Abschnitt", grenze-d.position)
	}

	if err := d.lies(kopf[:], d.position); err != nil {
		return err
	}

	kennung := string(kopf[:4])
	if strings.ContainsFunc(kennung, func(r rune) bool { return r < ' ' || r > '~' }) {
		return formatfehler(d.position, "Kennung %q gehört zu keinem Abschnitt", kennung)
	}

	beginn := d.position + laengeAbschnittKopf
	laenge := int64(binary.LittleEndian.Uint32(kopf[4:]))

	if d.offen && kennung == "data" && laenge == platzhalter {
		if err := d.pruefeDateiende(beginn); err != nil {
			return err
		}

		laenge = grenze - beginn
	}

	if laenge > grenze-beginn {
		return formatfehler(d.position, "Abschnitt %q nennt %d Bytes, vorhanden sind %d", kennung, laenge, grenze-beginn)
	}

	d.position = beginn + laenge + laenge%2

	switch kennung {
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
	if d.container.format, err = liesFormat(felder, beginn); err != nil {
		return err
	}

	return d.pruefeGroessen()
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

// pruefeDateiende weist bei unbekannter Länge einen Anhang ab, der sonst als Samples zählt. ID3v1, APE und ID3v2
// haben am Dateiende eine Kennung mit festem Abstand.
func (d *durchgang) pruefeDateiende(beginn int64) error {
	for _, anhang := range []struct {
		kennung string
		abstand int64
	}{{"TAG", 128}, {"APETAGEX", 32}, {"3DI", 10}} {
		ab := d.groesse - anhang.abstand
		if ab < beginn {
			continue
		}

		ist := make([]byte, len(anhang.kennung))
		if err := d.lies(ist, ab); err != nil {
			return err
		}

		if string(ist) == anhang.kennung {
			return formatfehler(ab, "Anhang %q bei unbekannter Länge des data-Abschnitts", ist)
		}
	}

	return nil
}

// pruefeAnhang lässt nach dem Container nur bekannte Anhänge zu. Andere Bytes können Samples einer Aufnahme sein,
// deren Kopf nicht abgeschlossen ist.
func (d *durchgang) pruefeAnhang() error {
	if !d.hatDaten {
		return formatfehler(d.position, "data-Abschnitt fehlt")
	}

	// Ein nicht mitgezähltes Füllbyte liegt hinter dem Ende laut Kopf.
	ab := max(d.position, d.ende)
	if ab >= d.groesse {
		return nil
	}

	anfang := make([]byte, min(laengeKennungAnhang, d.groesse-ab))
	if err := d.lies(anfang, ab); err != nil {
		return err
	}

	for _, kennung := range []string{"ID3", "TAG", "APETAGEX"} {
		if strings.HasPrefix(string(anfang), kennung) {
			return nil
		}
	}

	return formatfehler(ab, "nach dem Container folgen %d Bytes ohne bekannte Kennung", d.groesse-ab)
}

func (d *durchgang) lies(ziel []byte, ab int64) error {
	if n, err := d.datei.ReadAt(ziel, ab); n < len(ziel) {
		return formatfehler(ab+int64(n), "Datei ist nicht lesbar: %v", ursache(err))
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
