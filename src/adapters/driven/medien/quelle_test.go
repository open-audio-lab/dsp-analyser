package medien_test

import (
	"bytes"
	"errors"
	"io/fs"
	"math"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/open-audio-lab/dsp-analyser/src/adapters/driven/medien"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driven/vertrag"
)

// offene zählt die Dateideskriptoren dieses Prozesses auf den Pfad.
func offene(t *testing.T, pfad string) int {
	t.Helper()

	eintraege, err := os.ReadDir("/proc/self/fd")
	if err != nil {
		t.Fatal(err)
	}

	n := 0

	for _, e := range eintraege {
		if ziel, err := os.Readlink(filepath.Join("/proc/self/fd", e.Name())); err == nil && ziel == pfad {
			n++
		}
	}

	return n
}

func TestVertrag(t *testing.T) {
	for _, form := range formate() {
		t.Run(form.String(), func(t *testing.T) {
			aufbau := func(pfad string) vertrag.Quellaufbau {
				return vertrag.Quellaufbau{
					Quellen: medien.Dateien{}, Verweis: pfad,
					Ausfall: func() {
						if err := os.Truncate(pfad, 200); err != nil {
							t.Fatal(err)
						}
					},
					Offen: func() int { return offene(t, pfad) },
				}
			}

			vertrag.PruefeAudioquellen(t, vertrag.Quellprobe{
				Neu: func(inhalt vertrag.Quellinhalt) vertrag.Quellaufbau {
					w := form
					w.rate, w.kanaele = inhalt.Rate, len(inhalt.Kanaele)

					return aufbau(schreibe(t, w.mit(inhalt.Kanaele).datei()))
				},
				Ungueltig: func() []vertrag.Quellablehnung {
					zuSchnell := form
					zuSchnell.rate, zuSchnell.kanaele = 384_000, 1

					return []vertrag.Quellablehnung{
						{Quellaufbau: aufbau(filepath.Join(t.TempDir(), "fehlt.wav"))},
						{Quellaufbau: aufbau(t.TempDir())},
						{Quellaufbau: aufbau(schreibe(t, []byte("kein Audio, aber lang genug")))},
						{Quellaufbau: aufbau(schreibe(t, zuSchnell.datei())), Grenze: true},
					}
				},
				OhneLuecken: true,
			})
		})
	}
}

// TestRatenUndKanaele deckt den Mindestumfang aus LH-FA-26 ab.
func TestRatenUndKanaele(t *testing.T) {
	for _, form := range formate() {
		for _, rate := range []int{8_000, 16_000, 44_100, 48_000, 96_000, 192_000} {
			for _, soll := range [][][]float64{{{-1, 0.5, 0}}, {{-1, 0.5, 0}, {0.25, -0.5, 32767.0 / 32768}}} {
				w := form
				w.rate, w.kanaele = rate, len(soll)
				w = w.mit(soll)

				q := mussOeffnen(t, w.datei())
				if p := q.Profil(); p.Eingang != (modul.Eingang{Rate: rate, Kanaele: len(soll)}) || p.Laenge != 3 {
					t.Errorf("%v: Profil %+v", w, p)
				}

				if ist, _, _, err := lese(q); err != nil || !reflect.DeepEqual(soll, ist) {
					t.Errorf("%v: Soll %v, Ist %v, %v", w, soll, ist, err)
				}
			}
		}
	}
}

// TestFremdeDateien liest Dateien aus ffmpeg, Herkunft in testdata/README.md. Sie enthalten dieselben Samples.
func TestFremdeDateien(t *testing.T) {
	soll := make([][]float64, 2)
	for k := range soll {
		for i := range 301 {
			soll[k] = append(soll[k], float64((i*257+k*7919)%65_536-32_768)/32_768)
		}
	}

	for _, name := range []string{"s16le", "s24le", "s32le", "f32le", "pipe-s24le"} {
		q, err := medien.Dateien{}.Oeffne(filepath.Join("testdata", "ffmpeg-"+name+".wav"))
		if err != nil {
			t.Error(err)

			continue
		}

		ist, _, namen, err := lese(q)
		q.Schliesse()

		if err != nil || !reflect.DeepEqual(soll, ist) || !slices.Equal(namen, []string{"L", "R"}) {
			t.Errorf("%s: %q weicht ab, %v", name, namen, err)
		}
	}
}

// TestCodegrenzen hält die Skalierung aus LH-FA-27.a an den Rändern. PCM32 rundet einmal auf Float32.
func TestCodegrenzen(t *testing.T) {
	for _, fall := range []struct {
		code, bits int
		daten      []byte
		soll       []float64
	}{
		{pcm, 16, le(int16(-32768), int16(32767), int16(-1)), []float64{-1, 32767.0 / 32768, -1.0 / 32768}},
		{
			pcm, 24, []byte{0xFF, 0xFF, 0xFF, 0, 0, 0x80, 0xFF, 0xFF, 0x7F},
			[]float64{-1.0 / (1 << 23), -1, 1 - 1.0/(1<<23)},
		},
		{
			pcm, 32, le(int32(math.MinInt32), int32(1_073_741_824), int32(1_073_741_888), int32(-1), int32(math.MaxInt32)),
			[]float64{-1, 0.5, 0.5, -1.0 / (1 << 31), 1},
		},
		{
			gleitkomma, 32, le(float32(1.5), float32(-3), float32(math.SmallestNonzeroFloat32), float32(math.MaxFloat32)),
			[]float64{1.5, -3, math.SmallestNonzeroFloat32, math.MaxFloat32},
		},
	} {
		w := wav{code: fall.code, bits: fall.bits, rate: 48_000, kanaele: 1, daten: fall.daten}
		if ist, _, _, err := lese(mussOeffnen(t, w.datei())); err != nil || !slices.Equal(ist[0], fall.soll) {
			t.Errorf("%v: Soll %v, Ist %v, %v", w, fall.soll, ist, err)
		}
	}
}

func TestBlocklaengen(t *testing.T) {
	w := einfach()
	w.daten = make([]byte, 2*2049)

	if _, laengen, _, err := lese(mussOeffnen(t, w.datei())); err != nil || !slices.Equal(laengen, []int{1024, 1024, 1}) {
		t.Errorf("%v, %v", laengen, err)
	}
}

func TestKanalbezeichnungen(t *testing.T) {
	for _, fall := range []struct {
		kanaele int
		maske   uint32
		soll    []string
	}{
		{1, 0x4, []string{"M"}},
		{1, 0, []string{"M"}},
		{2, 0, []string{"L", "R"}},
		{2, 0x3, []string{"L", "R"}},
		{2, 0x7, []string{"L", "R"}},
		{2, 0x600, []string{"1", "2"}},
		{2, 0x1, []string{"1", "2"}},
	} {
		w := wav{
			code: pcm, bits: 16, rate: 48_000, kanaele: fall.kanaele, erweitert: true, gueltig: 16, maske: fall.maske,
			daten: make([]byte, 4),
		}

		if _, _, ist, err := lese(mussOeffnen(t, w.datei())); err != nil || !slices.Equal(ist, fall.soll) {
			t.Errorf("%d Kanäle, Maske %x: Soll %q, Ist %q, %v", fall.kanaele, fall.maske, fall.soll, ist, err)
		}
	}
}

// TestNichtEndlich nennt Kanal und Frame ab Dateibeginn, auch hinter dem ersten Block.
func TestNichtEndlich(t *testing.T) {
	for _, wert := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		w := wav{code: gleitkomma, bits: 32, rate: 48_000, kanaele: 2}
		rechts := make([]float64, 2000)
		rechts[1500] = wert

		q := mussOeffnen(t, w.mit([][]float64{make([]float64, 2000), rechts}).datei())
		ist, _, _, err := lese(q)

		var fehler audio.Eingabefehler
		if !errors.As(err, &fehler) || fehler.Kanal != 1 || fehler.Frame != 1500 || !strings.HasPrefix(err.Error(), "RIFF/WAVE") {
			t.Errorf("%v: %v", wert, err)
		}

		if len(ist[0]) != 1024 {
			t.Errorf("%v: %d Frames vor dem Fehler", wert, len(ist[0]))
		}
	}
}

// TestKuerzerWaehrendDesLesens kürzt die Datei auf drei Bytes des zweiten Frames im zweiten Block.
func TestKuerzerWaehrendDesLesens(t *testing.T) {
	w := wav{code: pcm, bits: 16, rate: 48_000, kanaele: 2, daten: make([]byte, 4*3000)}
	pfad := schreibe(t, w.datei())

	q, err := medien.Dateien{}.Oeffne(pfad)
	if err != nil {
		t.Fatal(err)
	}

	defer q.Schliesse()

	if _, err := q.Lies(); err != nil {
		t.Fatal(err)
	}

	if err := os.Truncate(pfad, 44+4*1025+3); err != nil {
		t.Fatal(err)
	}

	ist, laengen, _, err := lese(q)
	if len(ist[0]) != 1 || !slices.Equal(laengen, []int{1}) || err == nil || !strings.Contains(err.Error(), "RIFF/WAVE, Byte 4147: Lesen scheitert: vorzeitiges Dateiende") {
		t.Errorf("Blöcke %v, %v", laengen, err)
	}

	if err := os.Truncate(pfad, int64(len(w.datei()))); err != nil {
		t.Fatal(err)
	}

	if _, err := q.Lies(); err == nil {
		t.Error("Lesen gelingt nach einem Fehler wieder")
	}
}

// defekt scheitert bei jedem Zugriff ab einer Stelle mit einem Fehler, der den Pfad nennt.
type defekt struct {
	speicherdatei

	ab int64
}

func (d defekt) ReadAt(ziel []byte, ab int64) (int, error) {
	if ab >= d.ab {
		return 0, &fs.PathError{Op: "read", Path: "/privat/upload", Err: syscall.EIO}
	}

	return d.speicherdatei.ReadAt(ziel, ab)
}

// TestDatentraegerfehler hält, dass kein Lesefehler den Pfad nennt, weder beim Öffnen noch im Lauf.
func TestDatentraegerfehler(t *testing.T) {
	b := einfach().datei()

	for _, ab := range []int64{0, 12, 20, 36, 44} {
		q, err := medien.OeffneInhalt(defekt{speicherdatei{bytes.NewReader(b)}, ab}, int64(len(b)))
		if (err == nil) != (ab == 44) {
			t.Errorf("ab Byte %d: %v", ab, err)
		}

		if err == nil {
			_, err = q.Lies()
		}

		if err == nil || strings.Contains(err.Error(), "privat") || !strings.Contains(err.Error(), syscall.EIO.Error()) {
			t.Errorf("ab Byte %d: %v", ab, err)
		}
	}
}

// TestZeitbezug hält Ort und Quellrate der Blöcke. Nach LH-FA-26.a liegt der Ursprung beim ersten Frame.
func TestZeitbezug(t *testing.T) {
	w := einfach()
	w.rate = 44_100

	lesung, err := mussOeffnen(t, w.datei()).Lies()
	if err != nil {
		t.Fatal(err)
	}

	if k := lesung.Block.Kopf(); k.Rate != 44_100 || k.Start != 0 || k.Quelle != (audio.Zeitbezug{Quellrate: 44_100}) {
		t.Errorf("%+v", k)
	}
}

// TestBesondereDateien öffnet, was keine reguläre Datei ist. Eine Pipe ohne Gegenseite hält das Öffnen nicht auf.
func TestBesondereDateien(t *testing.T) {
	pipe := filepath.Join(t.TempDir(), "pipe")
	if err := syscall.Mkfifo(pipe, 0o600); err != nil {
		t.Fatal(err)
	}

	const besonders = "keine reguläre Datei"

	for pfad, grund := range map[string]string{
		pipe: besonders, "/dev/zero": besonders, t.TempDir(): besonders, filepath.Join(t.TempDir(), "fehlt"): "", "": "",
	} {
		ergebnis := make(chan error, 1)

		go func() {
			q, err := medien.Dateien{}.Oeffne(pfad)
			if q != nil {
				err = errors.New("Quelle trotz Ablehnung")
			}

			ergebnis <- err
		}()

		select {
		case err := <-ergebnis:
			if !errors.As(err, new(audio.Eingabefehler)) || errors.As(err, new(*fs.PathError)) ||
				pfad != "" && strings.Contains(err.Error(), pfad) || !strings.Contains(err.Error(), grund) {
				t.Errorf("%q: %v", pfad, err)
			}
		case <-time.After(5 * time.Second):
			t.Fatalf("%q: Öffnen hält an", pfad)
		}
	}
}

// belegung liefert die Bytes, die ein Aufruf anfordert.
func belegung(aufruf func()) uint64 {
	var vorher, nachher runtime.MemStats

	runtime.ReadMemStats(&vorher)
	aufruf()
	runtime.ReadMemStats(&nachher)

	return nachher.TotalAlloc - vorher.TotalAlloc
}

func mussEingabefehler(t *testing.T, err error) {
	t.Helper()

	if !errors.As(err, new(audio.Eingabefehler)) {
		t.Errorf("%T %v", err, err)
	}
}

// TestSpeicherbedarf öffnet und liest dünn belegte Dateien an der Grenze von 4 GiB.
func TestSpeicherbedarf(t *testing.T) {
	w := einfach()
	kopf := w.datei()[:44]
	copy(kopf[4:], le(uint32(4<<30-8)))
	copy(kopf[40:], le(uint32(4<<30-44)))

	pfad := schreibe(t, kopf)
	if err := os.Truncate(pfad, 4<<30); err != nil {
		t.Fatal(err)
	}

	n := belegung(func() {
		q, err := (medien.Dateien{}).Oeffne(pfad)
		if err != nil {
			t.Fatal(err)
		}

		defer q.Schliesse()

		if _, err := q.Lies(); err != nil {
			t.Fatal(err)
		}
	})
	if n == 0 || n > 64<<10 {
		t.Errorf("%d Bytes für Öffnen und einen Block", n)
	}

	langesFormat := einfach().datei()[:20]
	copy(langesFormat[4:], le(uint32(1<<30-8)))
	copy(langesFormat[16:], le(uint32(1<<30-20)))

	formatpfad := schreibe(t, langesFormat)
	if err := os.Truncate(formatpfad, 1<<30); err != nil {
		t.Fatal(err)
	}

	if n := belegung(func() { _, err := (medien.Dateien{}).Oeffne(formatpfad); mussEingabefehler(t, err) }); n > 64<<10 {
		t.Errorf("%d Bytes für einen fmt-Abschnitt mit 1 GiB", n)
	}

	if err := os.Truncate(pfad, 4<<30+1); err != nil {
		t.Fatal(err)
	}

	if _, err := (medien.Dateien{}).Oeffne(pfad); !errors.As(err, new(modul.Konfigurationsfehler)) {
		t.Errorf("über 4 GiB: %v", err)
	}
}
