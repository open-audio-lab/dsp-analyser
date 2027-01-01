package medien_test

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
)

// TestKontrollfall01 folgt der Tabelle in LH-FA-01.a mit 16-Bit-Stereo.
func TestKontrollfall01(t *testing.T) {
	for _, fall := range []struct {
		bytes, frames int
		fehler        string
	}{
		{0, 0, ""},
		{4096, 1024, ""},
		{4099, 0, "RIFF/WAVE, Byte 4140: nach 1024 ganzen Frames bleiben 3 verwaiste Bytes"},
		{4100, 1025, ""},
	} {
		w := wav{code: pcm, bits: 16, rate: 48_000, kanaele: 2, daten: make([]byte, fall.bytes)}

		q, err := oeffneBytes(w.datei())
		if fall.fehler != "" {
			if err == nil || err.Error() != fall.fehler {
				t.Errorf("%d Bytes: Soll %q, Ist %v", fall.bytes, fall.fehler, err)
			}

			continue
		}

		if err != nil {
			t.Errorf("%d Bytes: %v", fall.bytes, err)

			continue
		}

		if ist, _, _, err := lese(q); err != nil || len(ist[1]) != fall.frames || q.Profil().Laenge != int64(fall.frames) {
			t.Errorf("%d Bytes: Soll %d Frames, Ist %d, %v", fall.bytes, fall.frames, len(ist[1]), err)
		}
	}
}

// ersetze überschreibt Bytes ab einer Stelle der einfachen Datei.
func ersetze(ab int, werte ...any) []byte {
	b := einfach().datei()
	copy(b[ab:], le(werte...))

	return b
}

// platzhalter ersetzt die Länge eines Abschnitts durch die unbekannte.
func platzhalter(abschnitt []byte) []byte {
	b := slices.Clone(abschnitt)
	copy(b[4:], le(uint32(0xFFFFFFFF)))

	return b
}

// offen ist ein Container unbekannter Länge.
func offen(abschnitte ...[]byte) []byte { return platzhalter(riff(abschnitte...)) }

// TestZulaessigeContainer hält, dass jede Variante dieselben vier Frames ergibt.
func TestZulaessigeContainer(t *testing.T) {
	w := einfach()
	form, daten := w.formatabschnitt(), abschnitt("data", w.daten)
	liste, ungerade := abschnitt("LIST", []byte("INFO")), abschnitt("bext", []byte("abc"))

	achtzehn := slices.Concat(form, le(uint16(0)))
	copy(achtzehn[4:], le(uint32(18)))

	ohneFuellbyte := riff(form, daten, ungerade)
	kurz := slices.Clone(ohneFuellbyte[:len(ohneFuellbyte)-1])
	ohneZaehlung := slices.Clone(ohneFuellbyte)
	copy(ohneZaehlung[4:], le(uint32(len(ohneFuellbyte)-9)))

	beides := slices.Clone(kurz)
	copy(beides[4:], le(uint32(len(kurz)-8)))

	viele := slices.Repeat(abschnitt("junk", nil), 1022)

	for name, b := range map[string][]byte{
		"einfach":                     riff(form, daten),
		"Zusatz vor fmt":              riff(ungerade, form, daten),
		"Zusatz vor data":             riff(form, liste, ungerade, daten),
		"Zusatz nach data":            riff(form, daten, liste, ungerade),
		"fmt mit 18 Bytes":            riff(achtzehn, daten),
		"Füllbyte fehlt":              kurz,
		"Füllbyte nicht gezählt":      ohneZaehlung,
		"Füllbyte fehlt ungezählt":    beides,
		"ID3 nach dem Container":      append(riff(form, daten), "ID3\x04\x00"...),
		"TAG nach dem Container":      append(riff(form, daten), "TAG"...),
		"APETAGEX nach dem Container": append(riff(form, daten), "APETAGEX und mehr"...),
		"Anhang nach Füllbyte":        append(slices.Clone(ohneZaehlung), "TAG"...),
		"1024 Abschnitte":             riff(form, daten, viele),
		"leerer Zusatz am Dateiende":  riff(form, daten, abschnitt("junk", nil)),
		"Länge unbekannt":             offen(form, platzhalter(daten)),
		"Zusatz vor unbekannter":      offen(liste, form, ungerade, platzhalter(daten)),
		"nur Container unbekannt":     offen(form, daten, liste),
	} {
		q, err := oeffneBytes(b)
		if err != nil {
			t.Errorf("%s: %v", name, err)

			continue
		}

		soll := [][]float64{{1.0 / 32768, 2.0 / 32768, 3.0 / 32768, 4.0 / 32768}}
		if ist, _, _, err := lese(q); err != nil || !reflect.DeepEqual(soll, ist) {
			t.Errorf("%s: %v, %v", name, ist, err)
		}
	}
}

// TestKennungZwischenSamples hält, dass nur die Stelle mit festem Abstand zum Dateiende zählt.
func TestKennungZwischenSamples(t *testing.T) {
	w := einfach()
	w.daten = append([]byte("TAG3DI"), make([]byte, 300)...)
	copy(w.daten[200:], "APETAGEX")

	q := mussOeffnen(t, offen(w.formatabschnitt(), platzhalter(abschnitt("data", w.daten))))
	if n := q.Profil().Laenge; n != 153 {
		t.Errorf("%d Frames", n)
	}
}

// TestLinksbuendig liest 24 gültige von 32 Bit.
func TestLinksbuendig(t *testing.T) {
	w := wav{
		code: pcm, bits: 32, rate: 48_000, kanaele: 1, erweitert: true, gueltig: 24, daten: le(int32(0x40000000), int32(-256)),
	}

	ist, _, _, err := lese(mussOeffnen(t, w.datei()))
	if err != nil || !slices.Equal(ist[0], []float64{0.5, -1.0 / (1 << 23)}) {
		t.Errorf("%v, %v", ist, err)
	}
}

func TestAblehnung(t *testing.T) {
	w := einfach()
	form, daten := w.formatabschnitt(), abschnitt("data", w.daten)
	leer := einfach()
	leer.daten = nil

	erweitert := func(aendere func(w *wav)) []byte {
		x := einfach()
		x.erweitert, x.gueltig = true, 16
		aendere(&x)

		return x.datei()
	}
	fremd := erweitert(func(*wav) {})
	fremd[47] = 1
	kurz := erweitert(func(*wav) {})
	copy(kurz[36:], le(uint16(20)))

	ganz := w.datei()

	mitEnde := func(kennung string, bytes int) []byte {
		anhang := make([]byte, bytes)
		copy(anhang, kennung)

		return append(offen(form, platzhalter(daten)), anhang...)
	}

	// Das Füllbyte hinter „abc“ zählt der Container nicht, das Byte danach gehört zu nichts.
	leerUngezaehlt := append(riff(form, abschnitt("data", nil), abschnitt("bext", []byte("abc"))), 1)
	copy(leerUngezaehlt[4:], le(uint32(len(leerUngezaehlt)-10)))

	for name, fall := range map[string]struct {
		datei  []byte
		fehler string
	}{
		"leere Datei":             {nil, "Byte 0: 0 Bytes sind kürzer"},
		"nur Kennung":             {ganz[:11], "Byte 0: 11 Bytes sind kürzer"},
		"RIFX":                    {append([]byte("RIFX"), ganz[4:]...), `Byte 0: Kennung "RIFX"`},
		"RF64":                    {append([]byte("RF64"), ganz[4:]...), `Byte 0: Kennung "RF64"`},
		"kein WAVE":               {ersetze(8, [4]byte{'A', 'V', 'I', ' '}), `Byte 8: Kennung "AVI "`},
		"Container zu groß":       {ersetze(4, uint32(46)), "Byte 4: Container endet laut Kopf bei Byte 54"},
		"nur data unbekannt":      {riff(form, platzhalter(daten)), `Byte 36: Abschnitt "data" nennt 4294967295 Bytes`},
		"Zusatz unbekannt":        {offen(form, daten, platzhalter(abschnitt("LIST", nil))), `Byte 52: Abschnitt "LIST" nennt`},
		"unbekannt, angefangen":   {append(offen(form, platzhalter(daten)), 1), "Byte 52: nach 4 ganzen Frames bleiben 1"},
		"unbekannt mit ID3v1":     {mitEnde("TAG", 128), `Byte 52: Anhang "TAG" bei unbekannter`},
		"unbekannt mit APE":       {mitEnde("APETAGEX", 32), `Byte 52: Anhang "APETAGEX" bei unbekannter`},
		"unbekannt mit ID3v2":     {mitEnde("3DI", 10), `Byte 52: Anhang "3DI" bei unbekannter`},
		"Kennung im Anhang":       {append(ganz[:52:52], "xxTAGxxx"...), "Byte 52: nach dem Container folgen 8"},
		"halbe Kennung":           {append(ganz[:52:52], "APETAG"...), "Byte 52: nach dem Container folgen 6"},
		"Kennung mit 0x1F":        {riff(form, abschnitt("abc\x1f", nil), daten), `Byte 36: Kennung "abc\x1f" gehört`},
		"Kennung mit 0x01":        {riff(form, abschnitt("\x01abc", nil), daten), `Byte 36: Kennung "\x01abc" gehört`},
		"unbekannt, data fehlt":   {offen(form), "Byte 36: data-Abschnitt fehlt"},
		"veraltete Länge":         {append(ganz[:52:52], 5, 0, 6, 0), "Byte 52: nach dem Container folgen 4 Bytes ohne"},
		"Stille nach Container":   {append(ganz[:52:52], make([]byte, 16)...), "Byte 52: nach dem Container folgen 16"},
		"Stille im Container":     {riff(form, daten, make([]byte, 16)), `Byte 52: Kennung "\x00\x00\x00\x00" gehört`},
		"leer vor Stille":         {riff(form, abschnitt("data", nil), make([]byte, 16)), `Byte 44: Kennung "\x00\x00\x00\x00" gehört`},
		"Kennung mit Umlaut":      {riff(form, abschnitt("b\xe4rt", nil), daten), `Byte 36: Kennung "b\xe4rt" gehört`},
		"Kennung mit DEL":         {riff(form, abschnitt("abc\x7f", nil), daten), `Byte 36: Kennung "abc\x7f" gehört`},
		"leer, Füllbyte am Ende":  {leerUngezaehlt, "Byte 56: nach dem Container folgen 1 Bytes"},
		"Container zu klein":      {ersetze(4, uint32(3)), "Byte 4: Container endet"},
		"ein Byte über das Ende":  {ersetze(4, uint32(45)), "Byte 52: 0 Bytes sind kein"},
		"letztes Byte fehlt":      {ganz[:len(ganz)-1], `Byte 36: Abschnitt "data" nennt 8 Bytes, vorhanden sind 7`},
		"Daten über Container":    {append(ersetze(4, uint32(40)), 0, 0), `Byte 36: Abschnitt "data" nennt 8 Bytes, vorhanden sind 4`},
		"Abschnitt angefangen":    {append(ersetze(4, uint32(47)), 1, 2, 3), "Byte 52: 3 Bytes sind kein"},
		"data fehlt":              {riff(form), "Byte 36: data-Abschnitt fehlt"},
		"ohne Abschnitte":         {riff(), "Byte 12: data-Abschnitt fehlt"},
		"data vor fmt":            {riff(daten, form), "Byte 20: data-Abschnitt ohne"},
		"zwei data":               {riff(form, daten, daten), "Byte 60: zweiter data"},
		"zwei fmt":                {riff(form, form, daten), "Byte 44: zweiter fmt"},
		"1025 Abschnitte":         {riff(form, daten, slices.Repeat(abschnitt("junk", nil), 1023)), "mehr als 1024"},
		"fmt zu kurz":             {riff(abschnitt("fmt ", make([]byte, 14)), daten), "Byte 20: fmt-Abschnitt hat 14"},
		"Code 2":                  {ersetze(20, uint16(2)), "Code 2 und 16 Bit"},
		"Float mit 16 Bit":        {ersetze(20, uint16(3)), "Code 3 und 16 Bit"},
		"8 Bit":                   {ersetze(34, uint16(8)), "Code 1 und 8 Bit"},
		"kein Kanal":              {ersetze(22, uint16(0)), "Byte 22: 0 Kanäle"},
		"drei Kanäle":             {ersetze(22, uint16(3)), "Byte 22: 3 Kanäle"},
		"acht Kanäle":             {ersetze(22, uint16(8)), "Byte 22: 8 Kanäle"},
		"7999 Hz":                 {ersetze(24, uint32(7999)), "Byte 24: Abtastrate 7999"},
		"Datenrate falsch":        {ersetze(28, uint32(95_999)), "Byte 28: Datenrate 95999 statt 96000"},
		"Framegröße falsch":       {ersetze(32, uint16(4)), "Byte 32: Framegröße 4 statt 2"},
		"leer mit Rest":           {append(leer.datei(), 1, 0), "Byte 44: nach dem Container folgen 2 Bytes ohne"},
		"Extensible ohne Felder":  {ersetze(20, uint16(extensible)), "Byte 20: Extensible hat 16"},
		"Extensible zu kurz":      {kurz, "Byte 36: Extensible nennt nur 20"},
		"Extensible Unterformat":  {fremd, "Byte 44: Format mit Code 65534, 16 Bit und Unterformat"},
		"Extensible Code 2":       {erweitert(func(w *wav) { w.code = 2 }), "Code 2 und 16 Bit"},
		"Extensible als Codefeld": {erweitert(func(w *wav) { w.code = extensible }), "Code 65534"},
		"keine gültigen Bits":     {erweitert(func(w *wav) { w.gueltig = 0 }), "Byte 38: 0 gültige von 16"},
		"20 gültige Bits":         {erweitert(func(w *wav) { w.gueltig, w.bits = 20, 24; w.daten = nil }), "Byte 38: 20 gültige von 24"},
		"mehr gültige Bits":       {erweitert(func(w *wav) { w.gueltig = 24 }), "Byte 38: 24 gültige von 16"},
		"Float mit 24 gültigen": {
			erweitert(func(w *wav) { w.code, w.gueltig, w.bits = gleitkomma, 24, 32 }), "Byte 38: 24 gültige von 32",
		},
	} {
		q, err := oeffneBytes(fall.datei)
		if q != nil || !errors.As(err, new(audio.Eingabefehler)) ||
			!strings.HasPrefix(err.Error(), "RIFF/WAVE, Byte ") || !strings.Contains(err.Error(), fall.fehler) {
			t.Errorf("%s: Soll %q, Ist %v", name, fall.fehler, err)
		}
	}

	neunUndZuGross := ersetze(22, uint16(9))
	copy(neunUndZuGross[4:], le(uint32(1000)))

	for name, fall := range map[string]struct {
		datei      []byte
		schluessel string
	}{
		// SPEC-064: Das Format entscheidet vor den Größen.
		"neun Kanäle, Container zu groß": {neunUndZuGross, modul.SchluesselKanaele},

		"neun Kanäle": {ersetze(22, uint16(9)), modul.SchluesselKanaele},
		"192001 Hz":   {ersetze(24, uint32(192_001)), modul.SchluesselRate},
		"größte Rate": {ersetze(24, uint32(1<<32-1)), modul.SchluesselRate},
	} {
		var fehler modul.Konfigurationsfehler
		if _, err := oeffneBytes(fall.datei); !errors.As(err, &fehler) || fehler.Schluessel != fall.schluessel {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// pruefeBeliebig verlangt für jeden Inhalt eine Ablehnung mit Code oder genau so viele Frames wie angekündigt.
func pruefeBeliebig(t *testing.T, b []byte) {
	t.Helper()

	q, err := oeffneBytes(b)
	if err != nil {
		if q != nil || !errors.As(err, new(audio.Eingabefehler)) && !errors.As(err, new(modul.Konfigurationsfehler)) {
			t.Errorf("%x: %T %v", b, err, err)
		}

		return
	}

	profil := q.Profil()
	if bytes := profil.Laenge * int64(profil.Eingang.Kanaele) * 2; profil.Laenge < 0 || bytes > int64(len(b)) {
		t.Errorf("%x: %d Frames passen nicht in %d Bytes", b, profil.Laenge, len(b))
	}

	ist, _, _, err := lese(q)
	if err == nil && int64(len(ist[0])) != profil.Laenge || err != nil && !errors.As(err, new(audio.Eingabefehler)) {
		t.Errorf("%x: %d von %d Frames, %v", b, len(ist[0]), profil.Laenge, err)
	}
}

// saat sind kleine Dateien, von denen veränderte Header ausgehen.
func saat() [][]byte {
	var alle [][]byte

	for _, w := range formate() {
		w.rate, w.kanaele = 44_100, 2
		w.nach = abschnitt("bext", []byte("abc"))
		alle = append(alle, w.mit([][]float64{{0.5, -1}, {0.25, 0}}).datei())
	}

	w := einfach()
	alle = append(alle, offen(w.formatabschnitt(), platzhalter(abschnitt("data", w.daten))))

	return alle
}

// TestVeraenderteHeader setzt jedes Byte auf jeden Wert und kürzt auf jede Länge.
func TestVeraenderteHeader(t *testing.T) {
	for _, b := range saat() {
		for i := range b {
			pruefeBeliebig(t, b[:i])

			alt := b[i]
			for wert := range 256 {
				b[i] = byte(wert)
				pruefeBeliebig(t, b)
			}

			b[i] = alt
		}
	}
}

// FuzzWAV sucht Abstürze in beliebigen Dateien. make test prüft nur die Saat, make wav-fuzz sucht weiter.
func FuzzWAV(f *testing.F) {
	for _, b := range saat() {
		f.Add(b)
	}

	f.Fuzz(pruefeBeliebig)
}
