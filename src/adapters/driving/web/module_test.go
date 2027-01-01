package web_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
)

// angebot ist eine Profilabfrage mit festen Profilen.
type angebot []modul.Profil

func (a angebot) Profile() []modul.Profil { return a }

func (l lauf) module(t *testing.T) string {
	t.Helper()

	antwort, text := l.sende(t, anfrage{
		methode: "GET", pfad: "/api/modules", kopf: map[string][]string{"Authorization": {"Bearer " + l.oeffne(t)}},
	})

	if ist := antwort.Header.Get("Content-Type"); antwort.StatusCode != http.StatusOK || ist != "application/json" {
		t.Errorf("Status %d, Content-Type %q", antwort.StatusCode, ist)
	}

	return strings.TrimSpace(text)
}

// TestModule hält Feldnamen und Reihenfolge der Antwort aus SPEC-067. Das zweite Profil hat keine
// Listen und zeigt, dass sie leer statt null sind.
func TestModule(t *testing.T) {
	l := starteMit(t, angebot{
		{
			Kennung: "b", Name: "Größe <b>", Version: "1.2.3",
			Anschluesse: []modul.Anschluss{
				{Name: "audio", Richtung: modul.Eingehend, Einheit: "FS"},
				{Name: "wert", Richtung: modul.Ausgehend, Einheit: "Hz"},
			},
			Parameter: []modul.Parameter{
				{Schluessel: "p", Name: "Anzahl", Einheit: "frames", Vorgabe: 192000, Kleinster: 1, Groesster: 384000, Ganzzahlig: true},
				{Schluessel: "q", Name: "Anteil", Einheit: "1", Vorgabe: 0.25, Kleinster: -0.5, Groesster: 1},
			},
			Bedingungen:     []string{"Anzahl höchstens 3"},
			Kanaele:         modul.Bereich{Kleinster: 1, Groesster: 8},
			Raten:           modul.Bereich{Kleinster: 8000, Groesster: 192000},
			Abhaengigkeiten: []string{"a"},
		},
		{Kennung: "a", Name: "A", Version: "1"},
	})

	soll := `{"modules":[{"id":"b","name":"Größe \u003cb\u003e","version":"1.2.3",` +
		`"ports":[{"name":"audio","direction":"input","unit":"FS"},{"name":"wert","direction":"output","unit":"Hz"}],` +
		`"parameters":[{"id":"p","name":"Anzahl","unit":"frames","default":192000,"minimum":1,"maximum":384000,"integer":true},` +
		`{"id":"q","name":"Anteil","unit":"1","default":0.25,"minimum":-0.5,"maximum":1,"integer":false}],` +
		`"constraints":["Anzahl höchstens 3"],"channels":{"minimum":1,"maximum":8},` +
		`"sample_rate_hz":{"minimum":8000,"maximum":192000},"dependencies":["a"]},` +
		`{"id":"a","name":"A","version":"1","ports":[],"parameters":[],"constraints":[],` +
		`"channels":{"minimum":0,"maximum":0},"sample_rate_hz":{"minimum":0,"maximum":0},"dependencies":[]}],` +
		`"limits":{"input_file_bytes":6000000000,"result_store_bytes":5000000000}}`

	if ist := l.module(t); ist != soll {
		t.Errorf("Soll %s\nIst  %s", soll, ist)
	}
}

func TestOhneModule(t *testing.T) {
	soll := `{"modules":[],"limits":{"input_file_bytes":6000000000,"result_store_bytes":5000000000}}`
	if ist := starte(t).module(t); ist != soll {
		t.Errorf("Ist %s", ist)
	}
}
