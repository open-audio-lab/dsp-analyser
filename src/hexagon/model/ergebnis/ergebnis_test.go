package ergebnis_test

import (
	"strings"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
)

// TestGroesse hält die Zählweise aus SPEC-067 mit ausgeschriebenen Zahlen.
func TestGroesse(t *testing.T) {
	text := func(laenge int) string { return strings.Repeat("x", laenge) }
	messung := func(grund string) ergebnis.Datensatz {
		return ergebnis.Datensatz{Auftrag: "A", Modul: "level", Ereignis: "0:0", Werte: []modul.Messwert{
			modul.Gueltig("rms", "FS", 0.5),
			modul.Gueltig("peak", "FS", 0.5),
			modul.Undefiniert("rms_level", "dBFS", grund),
		}}
	}

	faelle := map[string]struct {
		datensatz ergebnis.Datensatz
		soll      int64
	}{
		"Abschluss ohne Werte":     {ergebnis.Datensatz{Art: ergebnis.ArtAbschluss, Abschluss: ergebnis.Unvollstaendig}, 256},
		"Pegelmessung":             {messung("silence"), 592},
		"Grund mit 64 Byte":        {messung(text(64)), 592},
		"Grund mit 65 Byte":        {messung(text(65)), 593},
		"Umlaute zählen als Bytes": {messung(strings.Repeat("ä", 33)), 594},
		"lange Texte im Datensatz": {ergebnis.Datensatz{
			Auftrag: text(65), Modul: text(66), Ereignis: text(68), Art: modul.Art(text(72)), Abschnitt: text(80),
			Ausfuehrung: ergebnis.Ausfuehrung(text(96)), Abschluss: ergebnis.Abschluss(text(128)),
		}, 256 + 127},
		"lange Texte im Wert": {ergebnis.Datensatz{Werte: []modul.Messwert{
			{Name: text(65), Einheit: text(66), Status: modul.Status(text(68)), Grund: text(72)},
		}}, 256 + 112 + 15},
	}

	for name, fall := range faelle {
		t.Run(name, func(t *testing.T) {
			if ist := fall.datensatz.Groesse(); ist != fall.soll {
				t.Errorf("Soll %d, Ist %d", fall.soll, ist)
			}
		})
	}
}

func TestFehlercodes(t *testing.T) {
	faelle := map[string]interface{ Code() string }{
		"SPEC-014 LIMIT_REACHED": ergebnis.Grenzfehler{},
		"SPEC-015 OUTPUT_FAILED": ergebnis.Ausgabefehler{},
	}

	for soll, fehler := range faelle {
		if ist := fehler.Code(); ist != soll {
			t.Errorf("Soll %q, Ist %q", soll, ist)
		}
	}
}
