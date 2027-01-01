package bootstrap_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"os/exec"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"
	"unsafe"
)

const startFull = "./src/bootstrap/full/cmd/dsp-analyser"

// TestFullProgramm bedient das gebaute Programm wie ein Nutzer am Terminal (LH-FA-156): starten,
// Startcode ablesen, Sitzung öffnen, mit Strg+C beenden.
func TestFullProgramm(t *testing.T) {
	programm := baue(t, startFull, runtime.GOARCH)
	leitung, terminal := oeffneTerminal(t)

	befehl := exec.CommandContext(t.Context(), programm, "web")
	befehl.Stdin, befehl.Stderr = terminal, terminal
	// Strg+C erreicht das Programm nur über sein steuerndes Terminal.
	befehl.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true}

	ausgabe, err := befehl.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}

	if err := befehl.Start(); err != nil {
		t.Fatal(err)
	}

	// Nur das Programm hält das Terminal offen. Sein Ende beendet damit auch das Lesen hier.
	_ = terminal.Close()

	frist := time.AfterFunc(10*time.Second, func() { _ = befehl.Process.Kill() })
	defer frist.Stop()

	aus := bufio.NewReader(ausgabe)
	adresse := strings.TrimSpace(liesZeile(t, aus))
	anzeige := bufio.NewReader(leitung)
	code, gefunden := strings.CutPrefix(strings.TrimSpace(liesZeile(t, anzeige)), "Startcode: ")

	if !gefunden || !strings.HasPrefix(adresse, "http://127.0.0.1:") {
		t.Fatalf("Adresse %q oder Startcode fehlt", adresse)
	}

	token := tausche(t, adresse, code)

	if _, err := leitung.WriteString("\x03"); err != nil {
		t.Fatal(err)
	}

	rest, err := io.ReadAll(aus)
	if err != nil {
		t.Fatal(err)
	}

	if err := befehl.Wait(); err != nil {
		t.Errorf("Ende mit Strg+C: Soll Exitcode 0, Ist %v", err)
	}

	if len(rest) > 0 {
		t.Errorf("weitere Ausgabe: %q", rest)
	}

	// Nach dem letzten Schließen endet das Lesen am Terminal mit einem Fehler.
	danach, _ := io.ReadAll(anzeige)
	if bytes.Contains(danach, []byte(code)) || bytes.Contains(danach, []byte(token)) {
		t.Error("Zugangsdaten stehen in der Diagnose")
	}

	host := strings.TrimSuffix(strings.TrimPrefix(adresse, "http://"), "/")

	if v, err := (&net.Dialer{}).DialContext(t.Context(), "tcp4", host); err == nil {
		_ = v.Close()

		t.Error("Adresse nimmt nach dem Ende Verbindungen an")
	}
}

// TestFullOhneTerminal prüft, dass `web` ohne Terminal mit Diagnose und Exitcode 2 endet.
func TestFullOhneTerminal(t *testing.T) {
	programm := baue(t, startFull, runtime.GOARCH)

	null, err := os.OpenFile(os.DevNull, os.O_WRONLY, 0)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = null.Close() }()

	_, terminal := oeffneTerminal(t)

	var puffer bytes.Buffer

	for name, fall := range map[string]struct {
		argument string
		diagnose io.Writer
		exitcode int
		aus      string
	}{
		"Pipe":        {"web", &puffer, 2, ""},
		"/dev/null":   {"web", null, 2, ""},
		"Hilfe":       {"help", null, 0, "dsp-analyser (Full)"},
		"Hilfe Web":   {"help", null, 0, "web        startet"},
		"unbekannter": {"analyse", null, 2, ""},
	} {
		t.Run(name, func(t *testing.T) {
			// Ein Server, der ohne Terminal startet, endet erst durch die Frist.
			frist, freigeben := context.WithTimeout(t.Context(), 10*time.Second)
			defer freigeben()

			befehl := exec.CommandContext(frist, programm, fall.argument)
			// Ein Terminal an der Eingabe genügt nicht, der Startcode geht an Standardfehler.
			befehl.Stdin, befehl.Stderr = terminal, fall.diagnose

			aus, err := befehl.Output()

			var ende *exec.ExitError
			if err != nil && !errors.As(err, &ende) {
				t.Fatal(err)
			}

			if ist := befehl.ProcessState.ExitCode(); ist != fall.exitcode {
				t.Errorf("Exitcode: Soll %d, Ist %d", fall.exitcode, ist)
			}

			if fall.aus == "" && len(aus) > 0 || !strings.Contains(string(aus), fall.aus) {
				t.Errorf("Ausgabe: Soll %q, Ist %q", fall.aus, aus)
			}
		})
	}

	if !strings.Contains(puffer.String(), "SPEC-011 INVALID_CONFIG: web braucht") {
		t.Errorf("Diagnose: Ist %q", puffer.String())
	}
}

func liesZeile(t *testing.T, leser *bufio.Reader) string {
	t.Helper()

	zeile, err := leser.ReadString('\n')
	if err != nil {
		t.Fatalf("Zeile fehlt: %v", err)
	}

	return zeile
}

// tausche öffnet die Sitzung und liest damit den Auftragsstand.
func tausche(t *testing.T, adresse, code string) string {
	t.Helper()

	var sitzung struct{ Token string }

	sende(t, http.MethodPost, adresse+"session", `{"code":"`+code+`"}`,
		map[string]string{"Origin": strings.TrimSuffix(adresse, "/")}, &sitzung)

	var stand struct {
		Next int `json:"next_start"`
	}

	sende(t, http.MethodGet, adresse+"api/jobs", "", map[string]string{"Authorization": "Bearer " + sitzung.Token}, &stand)

	if stand.Next != 1 {
		t.Errorf("nächste Startnummer: Soll 1, Ist %d", stand.Next)
	}

	var angebot struct {
		Modules []struct{ ID, Version string }
		Limits  struct {
			Ergebnisablage int64 `json:"result_store_bytes"`
		}
	}

	sende(t, http.MethodGet, adresse+"api/modules", "", map[string]string{"Authorization": "Bearer " + sitzung.Token}, &angebot)

	if m := angebot.Modules; len(m) != 1 || m[0].ID != "level" || m[0].Version == "" {
		t.Errorf("Module: Soll level mit Version, Ist %+v", m)
	}

	if ist := angebot.Limits.Ergebnisablage; ist != 64<<20 {
		t.Errorf("Grenze der Ergebnisablage: Soll 64 MiB, Ist %d Bytes", ist)
	}

	return sitzung.Token
}

func sende(t *testing.T, methode, ziel, inhalt string, kopf map[string]string, antwort any) {
	t.Helper()

	r, err := http.NewRequestWithContext(t.Context(), methode, ziel, strings.NewReader(inhalt))
	if err != nil {
		t.Fatal(err)
	}

	for name, wert := range kopf {
		r.Header.Set(name, wert)
	}

	a, err := (&http.Transport{DisableKeepAlives: true}).RoundTrip(r)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = a.Body.Close() }()

	if a.StatusCode != http.StatusOK {
		t.Fatalf("%s %s: Status %d", methode, r.URL.Path, a.StatusCode)
	}

	if err := json.NewDecoder(a.Body).Decode(antwort); err != nil {
		t.Fatal(err)
	}
}

// oeffneTerminal liefert beide Enden eines Pseudoterminals.
func oeffneTerminal(t *testing.T) (leitung, terminal *os.File) {
	t.Helper()

	leitung, err := os.OpenFile("/dev/ptmx", os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = leitung.Close() })

	var nummer, sperre int32

	for anfrage, wert := range map[uintptr]*int32{syscall.TIOCGPTN: &nummer, syscall.TIOCSPTLCK: &sperre} {
		if _, _, fehler := syscall.Syscall(syscall.SYS_IOCTL, leitung.Fd(), anfrage, uintptr(unsafe.Pointer(wert))); fehler != 0 {
			t.Fatal(fehler)
		}
	}

	terminal, err = os.OpenFile(fmt.Sprintf("/dev/pts/%d", nummer), os.O_RDWR|syscall.O_NOCTTY, 0)
	if err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = terminal.Close() })

	return leitung, terminal
}
