package web_test

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"mime/multipart"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"testing/iotest"
	"time"

	"github.com/open-audio-lab/dsp-analyser/src/adapters/driving/web"
)

func oeffneBereich(t *testing.T, ort string) web.Bereich {
	t.Helper()

	b, err := web.OeffneBereich(ort)
	if err != nil {
		t.Fatal(err)
	}

	return b
}

// pruefeVerzeichnis verlangt genau diese Einträge im Verzeichnis.
func pruefeVerzeichnis(t *testing.T, ort string, soll ...string) {
	t.Helper()

	eintraege, err := os.ReadDir(ort)
	if err != nil {
		t.Fatal(err)
	}

	ist := map[string]bool{}
	for _, e := range eintraege {
		ist[e.Name()] = true
	}

	for _, name := range soll {
		if !ist[name] {
			t.Errorf("%s fehlt in %s", name, ort)
		}

		delete(ist, name)
	}

	for name := range ist {
		t.Errorf("%s liegt noch in %s", name, ort)
	}
}

// empfang ist eine Annahme über HTTP. Der Server hat wie der Zugang eine kurze Frist für die ganze
// Anfrage.
type empfang struct {
	bereich web.Bereich
	lauf    string
	adresse string
}

func starteEmpfang(t *testing.T, grenze int64, frist time.Duration) empfang {
	t.Helper()

	ort := neuerOrt(t)
	b := oeffneBereich(t, ort)

	server := httptest.NewUnstartedServer(b.Annahme(grenze, frist))
	server.Config.ReadTimeout = 300 * time.Millisecond
	server.Start()

	t.Cleanup(func() {
		server.Close()

		if err := b.Schliesse(); err != nil {
			t.Error(err)
		}

		pruefeVerzeichnis(t, ort)
	})

	return empfang{b, filepath.Join(ort, b.Name()), server.URL}
}

func (e empfang) sende(t *testing.T, art string, inhalt io.Reader) (int, string) {
	t.Helper()

	r, err := http.NewRequestWithContext(t.Context(), http.MethodPost, e.adresse, inhalt)
	if err != nil {
		t.Fatal(err)
	}

	r.Header.Set("Content-Type", art)

	// Wie ein Browser kündigt der Client kein Ende der Verbindung an. Mit `Connection: close` trennt
	// net/http bei ungelesenem Inhalt sofort, und die Antwort kann verloren gehen.
	transport := &http.Transport{}
	defer transport.CloseIdleConnections()

	antwort, err := transport.RoundTrip(r)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = antwort.Body.Close() }()

	text, err := io.ReadAll(antwort.Body)
	if err != nil {
		t.Fatal(err)
	}

	return antwort.StatusCode, string(text)
}

// multipartInhalt verpackt die Datei wie ein Formular im Browser.
func multipartInhalt(t *testing.T, inhalt []byte) (string, []byte) {
	t.Helper()

	var puffer bytes.Buffer

	schreiber := multipart.NewWriter(&puffer)

	teil, err := schreiber.CreateFormFile("file", "../../geheim.wav")
	if err != nil {
		t.Fatal(err)
	}

	if _, err := teil.Write(inhalt); err != nil {
		t.Fatal(err)
	}

	if err := schreiber.Close(); err != nil {
		t.Fatal(err)
	}

	return schreiber.FormDataContentType(), puffer.Bytes()
}

// TestEmpfang weist Ablage, Rechte und Bytegrenze nach (LH-FA-156, LH-QA-13).
func TestEmpfang(t *testing.T) {
	const grenze = 100_000

	muster := make([]byte, grenze+1)
	for i := range muster {
		muster[i] = byte(i * 7 >> 3)
	}

	for name, laenge := range map[string]int{"leer": 0, "ein Byte": 1, "an der Grenze": grenze, "darüber": grenze + 1} {
		for form, sende := range map[string]func(e empfang, inhalt []byte) (int, string){
			"mit Länge": func(e empfang, inhalt []byte) (int, string) {
				return e.sende(t, "audio/wav", bytes.NewReader(inhalt))
			},
			"ohne Länge": func(e empfang, inhalt []byte) (int, string) {
				return e.sende(t, "audio/wav", io.MultiReader(bytes.NewReader(inhalt)))
			},
			"Multipart": func(e empfang, inhalt []byte) (int, string) {
				art, text := multipartInhalt(t, inhalt)

				return e.sende(t, art, bytes.NewReader(text))
			},
		} {
			t.Run(name+" "+form, func(t *testing.T) {
				e := starteEmpfang(t, grenze, 5*time.Second)
				status, antwort := sende(e, muster[:laenge])

				if laenge > grenze {
					if status != http.StatusRequestEntityTooLarge {
						t.Errorf("Soll 413, Ist %d", status)
					}

					pruefeVerzeichnis(t, e.lauf, "besitzmarke")

					return
				}

				if status != http.StatusOK {
					t.Fatalf("Soll 200, Ist %d: %s", status, antwort)
				}

				pruefeVerzeichnis(t, e.lauf, "besitzmarke", antwort)

				ist, err := os.ReadFile(filepath.Join(e.lauf, antwort))
				if err != nil || !bytes.Equal(ist, muster[:laenge]) {
					t.Errorf("Inhalt weicht ab, %d Bytes, Fehler %v", len(ist), err)
				}

				pruefeRechte(t, e.lauf, fs.ModeDir|0o700)
				pruefeRechte(t, filepath.Join(e.lauf, antwort), 0o600)
			})
		}
	}
}

func pruefeRechte(t *testing.T, pfad string, soll fs.FileMode) {
	t.Helper()

	angaben, err := os.Lstat(pfad)
	if err != nil {
		t.Fatal(err)
	}

	if angaben.Mode() != soll {
		t.Errorf("Rechte von %s: Soll %v, Ist %v", pfad, soll, angaben.Mode())
	}
}

func verbindeMit(t *testing.T, adresse, text string) net.Conn {
	t.Helper()

	v, err := (&net.Dialer{}).DialContext(t.Context(), "tcp4", strings.TrimPrefix(adresse, "http://"))
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = v.Close() })

	if err := v.SetDeadline(time.Now().Add(10 * time.Second)); err != nil {
		t.Fatal(err)
	}

	if _, err := io.WriteString(v, text); err != nil {
		t.Fatal(err)
	}

	return v
}

// TestUebertragungsfrist sendet je Form einmal langsam und einmal mit Stillstand. Die langsame
// Übertragung dauert länger als beide Fristen.
func TestUebertragungsfrist(t *testing.T) {
	t.Parallel()

	if web.Uebertragungsfrist != 30*time.Second {
		t.Errorf("Frist: Soll 30 s nach SPEC-124, Ist %v", web.Uebertragungsfrist)
	}

	const (
		frist   = 800 * time.Millisecond
		pause   = 150 * time.Millisecond
		stuecke = 10
	)

	stueck := strings.Repeat("x", 100)

	for name, form := range map[string]struct{ kopf, vor, nach, ende string }{
		"mit Länge":  {kopf: fmt.Sprintf("Content-Length: %d", stuecke*len(stueck))},
		"ohne Länge": {kopf: "Transfer-Encoding: chunked", vor: "64\r\n", nach: "\r\n", ende: "0\r\n\r\n"},
	} {
		for _, stockt := range []bool{false, true} {
			t.Run(fmt.Sprintf("%s, stockt %v", name, stockt), func(t *testing.T) {
				t.Parallel()

				e := starteEmpfang(t, 1<<20, frist)
				v := verbindeMit(t, e.adresse, "POST / HTTP/1.1\r\nHost: x\r\nConnection: close\r\n"+form.kopf+"\r\n\r\n")

				anzahl, soll := stuecke, http.StatusOK
				if stockt {
					anzahl, soll = 3, http.StatusRequestTimeout
				}

				for range anzahl {
					time.Sleep(pause)

					if _, err := io.WriteString(v, form.vor+stueck+form.nach); err != nil {
						t.Fatal(err)
					}
				}

				beginn := time.Now()

				if !stockt {
					if _, err := io.WriteString(v, form.ende); err != nil {
						t.Fatal(err)
					}
				}

				antwort, err := io.ReadAll(v)
				if err != nil && len(antwort) == 0 {
					t.Fatal(err)
				}

				if !strings.HasPrefix(string(antwort), fmt.Sprintf("HTTP/1.1 %d ", soll)) ||
					stockt && !strings.HasSuffix(string(antwort), `"message":"Übertragung stockt"}`) {
					t.Errorf("Soll %d, Ist %q", soll, antwort)
				}

				if dauer := time.Since(beginn); stockt && (dauer < frist/2 || dauer > 5*time.Second) {
					t.Errorf("beendet nach %v", dauer)
				}

				if stockt {
					pruefeVerzeichnis(t, e.lauf, "besitzmarke")
				}
			})
		}
	}
}

// warteAufDateien wartet, bis der Lauf so viele Dateien neben seiner Marke führt.
func warteAufDateien(t *testing.T, lauf string, soll int) {
	t.Helper()

	for ende := time.Now().Add(5 * time.Second); ; time.Sleep(5 * time.Millisecond) {
		eintraege, err := os.ReadDir(lauf)
		if err != nil {
			t.Fatal(err)
		}

		if len(eintraege) == soll+1 {
			return
		}

		if time.Now().After(ende) {
			t.Fatalf("Soll %d Dateien, Ist %d", soll, len(eintraege)-1)
		}
	}
}

// TestVerbindungsabbruch trennt die Verbindung mitten im Inhalt.
func TestVerbindungsabbruch(t *testing.T) {
	art, text := multipartInhalt(t, bytes.Repeat([]byte("x"), 50_000))

	for name, kopf := range map[string]string{
		"mit Länge": "Content-Length: 50000\r\n\r\nabc",
		"Multipart": fmt.Sprintf("Content-Type: %s\r\nContent-Length: %d\r\n\r\n%s", art, len(text), text[:20_000]),
	} {
		t.Run(name, func(t *testing.T) {
			e := starteEmpfang(t, 1<<20, 5*time.Second)
			v := verbindeMit(t, e.adresse, "POST / HTTP/1.1\r\nHost: x\r\n"+kopf)

			warteAufDateien(t, e.lauf, 1)

			if err := v.Close(); err != nil {
				t.Fatal(err)
			}

			warteAufDateien(t, e.lauf, 0)
		})
	}
}

// TestUnvollstaendigesFormular sendet die angekündigte Länge, aber ohne Schlussgrenze.
func TestUnvollstaendigesFormular(t *testing.T) {
	art, text := multipartInhalt(t, []byte("abc"))
	e := starteEmpfang(t, 1<<20, 5*time.Second)

	status, antwort := e.sende(t, art, bytes.NewReader(text[:len(text)-10]))
	if status != http.StatusBadRequest || antwort != fehlertext("", "Übertragung ist unvollständig") {
		t.Errorf("Soll 400 mit festem Text, Ist %d: %s", status, antwort)
	}

	pruefeVerzeichnis(t, e.lauf, "besitzmarke")
}

// TestSpeicherfehler begrenzt die Dateigröße des Prozesses. Das Schreiben scheitert damit wie bei
// vollem Datenträger.
func TestSpeicherfehler(t *testing.T) {
	e := starteEmpfang(t, 1<<20, 5*time.Second)

	var grenze syscall.Rlimit
	if err := syscall.Getrlimit(syscall.RLIMIT_FSIZE, &grenze); err != nil {
		t.Fatal(err)
	}

	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &syscall.Rlimit{Cur: 1 << 16, Max: grenze.Max}); err != nil {
		t.Fatal(err)
	}

	status, text := e.sende(t, "audio/wav", bytes.NewReader(make([]byte, 1<<18)))

	if err := syscall.Setrlimit(syscall.RLIMIT_FSIZE, &grenze); err != nil {
		t.Fatal(err)
	}

	if status != http.StatusInsufficientStorage || text != fehlertext("file", "Datei lässt sich nicht speichern") {
		t.Errorf("Soll 507 mit festem Text, Ist %d: %s", status, text)
	}

	pruefeVerzeichnis(t, e.lauf, "besitzmarke")
}

// TestLesefehlerAnDerGrenze bricht ab, nachdem genau so viele Bytes wie erlaubt eingetroffen sind.
func TestLesefehlerAnDerGrenze(t *testing.T) {
	ort := neuerOrt(t)
	b := oeffneBereich(t, ort)
	abbruch := errors.New("getrennt")

	_, err := b.Empfange(io.MultiReader(strings.NewReader("abc"), iotest.ErrReader(abbruch)), 3)
	if !errors.Is(err, abbruch) {
		t.Errorf("Soll %v, Ist %v", abbruch, err)
	}

	pruefeVerzeichnis(t, filepath.Join(ort, b.Name()), "besitzmarke")

	if err := b.Schliesse(); err != nil {
		t.Error(err)
	}
}

// TestGrenzeBegrenztLesen bietet weit mehr an, als erlaubt ist. Gelesen wird nur ein Byte über der
// Grenze, mehr gelangt damit auch nicht auf den Datenträger.
func TestGrenzeBegrenztLesen(t *testing.T) {
	b := oeffneBereich(t, neuerOrt(t))
	quelle := strings.NewReader(strings.Repeat("x", 1<<20))

	if kennung, err := b.Empfange(quelle, 1000); err == nil {
		t.Errorf("Datei %s über der Grenze angenommen", kennung)
	}

	if ist := 1<<20 - quelle.Len(); ist != 1001 {
		t.Errorf("gelesen: Soll 1001 Bytes, Ist %d", ist)
	}

	if err := b.Schliesse(); err != nil {
		t.Error(err)
	}
}

// TestEndeBeiNeuenDateien schließt den Bereich, während andere laufend Dateien anlegen.
func TestEndeBeiNeuenDateien(t *testing.T) {
	ort := neuerOrt(t)

	for range 20 {
		b := oeffneBereich(t, ort)

		var gruppe sync.WaitGroup

		for range 4 {
			gruppe.Go(func() {
				for {
					if _, err := b.Empfange(strings.NewReader("abc"), 3); err != nil {
						if !errors.Is(err, fs.ErrClosed) {
							t.Error(err)
						}

						return
					}
				}
			})
		}

		time.Sleep(time.Millisecond)

		if err := b.Schliesse(); err != nil {
			t.Error(err)
		}

		gruppe.Wait()
		pruefeVerzeichnis(t, ort)
	}
}

// TestEndeWaehrendEmpfang schließt den Bereich, während eine Übertragung schreibt.
func TestEndeWaehrendEmpfang(t *testing.T) {
	ort := neuerOrt(t)
	b := oeffneBereich(t, ort)
	lesen, schreiben := io.Pipe()
	ergebnis := make(chan error, 1)

	go func() {
		_, err := b.Empfange(lesen, 1<<20)
		ergebnis <- err
	}()

	if _, err := io.WriteString(schreiben, "abc"); err != nil {
		t.Fatal(err)
	}

	if err := b.Schliesse(); err != nil {
		t.Fatal(err)
	}

	pruefeVerzeichnis(t, ort)

	abbruch := errors.New("getrennt")
	_ = schreiben.CloseWithError(abbruch)

	if err := <-ergebnis; !errors.Is(err, abbruch) {
		t.Errorf("Soll %v, Ist %v", abbruch, err)
	}

	if _, err := b.Empfange(strings.NewReader("abc"), 1<<20); !errors.Is(err, fs.ErrClosed) {
		t.Errorf("Annahme nach dem Ende: Ist %v", err)
	}

	pruefeVerzeichnis(t, ort)
}
