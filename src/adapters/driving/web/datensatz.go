package web

import (
	"bufio"
	"encoding/json"
	"iter"
	"net/http"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
)

// KOPPLUNG: Feldnamen und Pflichtfelder folgen Schema 1.0 in SPEC-003.
//
// GRENZE: detection, confidence und model sind immer JSON-null. Kein Modul im Repo liefert sie.
type (
	datensatz struct {
		SchemaVersion    string          `json:"schema_version"`
		AnalysisID       string          `json:"analysis_id"`
		ModuleID         string          `json:"module_id"`
		EventID          string          `json:"event_id"`
		Revision         int             `json:"revision"`
		Kind             string          `json:"kind"`
		SectionID        string          `json:"section_id"`
		Channel          *int            `json:"channel"`
		StartFrame       int64           `json:"start_frame"`
		EndFrame         int64           `json:"end_frame"`
		RateHz           int             `json:"rate_hz"`
		Execution        string          `json:"execution"`
		Detection        *string         `json:"detection"`
		Confidence       *float64        `json:"confidence"`
		Final            bool            `json:"final"`
		Model            *struct{}       `json:"model"`
		Values           map[string]wert `json:"values"`
		CompletionStatus *string         `json:"completion_status"`
	}

	wert struct {
		Value  *float64 `json:"value"`
		Unit   *string  `json:"unit"`
		Status string   `json:"status"`
		Reason *string  `json:"reason"`
	}
)

func bildeAb(d ergebnis.Datensatz) datensatz {
	bild := datensatz{
		SchemaVersion: "1.0", AnalysisID: d.Auftrag, ModuleID: d.Modul, EventID: d.Ereignis, Revision: d.Revision,
		Kind: string(d.Art), SectionID: d.Abschnitt, StartFrame: d.Start, EndFrame: d.Ende, RateHz: d.Rate,
		Execution: string(d.Ausfuehrung), Final: d.Endgueltig, Values: make(map[string]wert, len(d.Werte)),
		CompletionStatus: wahlweise(string(d.Abschluss)),
	}

	if d.Kanal != modul.OhneKanal {
		bild.Channel = &d.Kanal
	}

	for _, w := range d.Werte {
		angabe := wert{Unit: wahlweise(w.Einheit), Status: string(w.Status), Reason: wahlweise(w.Grund)}
		if w.Status == modul.StatusGueltig {
			angabe.Value = &w.Zahl
		}

		bild.Values[w.Name] = angabe
	}

	return bild
}

// sendeDatensaetze schreibt das Array fortlaufend, im Speicher liegt davon höchstens ein Puffer und ein
// Datensatz. Endet es vorzeitig, fehlt die schließende Klammer, und der Empfänger erkennt ungültiges JSON.
func sendeDatensaetze(w http.ResponseWriter, saetze iter.Seq[ergebnis.Datensatz]) {
	w.Header().Set("Content-Type", "application/json")

	const puffergroesse = 32 << 10

	ziel := bufio.NewWriterSize(w, puffergroesse)
	// Ein Schreibfehler heißt, dass die Gegenseite die Verbindung getrennt hat.
	defer func() { _ = ziel.Flush() }()

	_ = ziel.WriteByte('[')
	erster := true

	for d := range saetze {
		text, err := json.Marshal(bildeAb(d))
		if err != nil {
			return
		}

		if !erster {
			_ = ziel.WriteByte(',')
		}

		erster = false

		if _, err := ziel.Write(text); err != nil {
			return
		}
	}

	_ = ziel.WriteByte(']')
}
