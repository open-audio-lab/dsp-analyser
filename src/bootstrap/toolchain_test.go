package bootstrap_test

import (
	"os"
	"runtime"
	"strings"
	"testing"
)

// TestGoVersionEntsprichtPin hält die Go-Version, mit der dieser Test gebaut ist,
// gegen die Pin-Stelle in go.mod (LH-RB-02).
func TestGoVersionEntsprichtPin(t *testing.T) {
	inhalt, err := os.ReadFile("../../go.mod")
	if err != nil {
		t.Fatalf("Pin-Stelle nicht lesbar: %v", err)
	}

	pin := goDirektive(string(inhalt))
	if pin == "" {
		t.Fatal("go.mod enthält keine go-Direktive")
	}

	if ist := runtime.Version(); ist != "go"+pin {
		t.Errorf("Go-Version: Soll go%s, Ist %s", pin, ist)
	}
}

// goDirektive liefert die Version aus der Zeile `go <version>` oder eine leere
// Zeichenkette.
func goDirektive(gomod string) string {
	for zeile := range strings.Lines(gomod) {
		felder := strings.Fields(zeile)
		if len(felder) == 2 && felder[0] == "go" {
			return felder[1]
		}
	}

	return ""
}
