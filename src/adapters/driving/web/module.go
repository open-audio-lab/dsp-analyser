package web

import (
	"net/http"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driving"
)

// KOPPLUNG: Die Feldnamen stehen in SPEC-067, die Oberfläche liest sie in ui/src/module.ts.
type (
	modulantwort struct {
		Modules []modulangabe `json:"modules"`
		Limits  grenzangabe   `json:"limits"`
	}

	grenzangabe struct {
		InputFileBytes   int64 `json:"input_file_bytes"`
		ResultStoreBytes int64 `json:"result_store_bytes"`
	}

	modulangabe struct {
		ID           string            `json:"id"`
		Name         string            `json:"name"`
		Version      string            `json:"version"`
		Ports        []anschlussangabe `json:"ports"`
		Parameters   []parameterangabe `json:"parameters"`
		Constraints  []string          `json:"constraints"`
		Channels     bereichsangabe    `json:"channels"`
		SampleRateHz bereichsangabe    `json:"sample_rate_hz"`
		Dependencies []string          `json:"dependencies"`
	}

	anschlussangabe struct {
		Name      string `json:"name"`
		Direction string `json:"direction"`
		Unit      string `json:"unit"`
	}

	parameterangabe struct {
		ID      string  `json:"id"`
		Name    string  `json:"name"`
		Unit    string  `json:"unit"`
		Default float64 `json:"default"`
		Minimum float64 `json:"minimum"`
		Maximum float64 `json:"maximum"`
		Integer bool    `json:"integer"`
	}

	bereichsangabe struct {
		Minimum int `json:"minimum"`
		Maximum int `json:"maximum"`
	}
)

func zeigeModule(w http.ResponseWriter, r *http.Request, abfrage driving.Profilabfrage, grenzen grenzangabe) {
	if !lesend(r) {
		falscheMethode(w, "GET, HEAD")

		return
	}

	antworte(w, modulantwort{Modules: abbilde(abfrage.Profile(), beschreibe), Limits: grenzen})
}

func beschreibe(p modul.Profil) modulangabe {
	return modulangabe{
		ID: p.Kennung, Name: p.Name, Version: p.Version,
		Ports: abbilde(p.Anschluesse, func(a modul.Anschluss) anschlussangabe {
			return anschlussangabe{Name: a.Name, Direction: string(a.Richtung), Unit: a.Einheit}
		}),
		Parameters: abbilde(p.Parameter, func(p modul.Parameter) parameterangabe {
			return parameterangabe{
				ID: p.Schluessel, Name: p.Name, Unit: p.Einheit,
				Default: p.Vorgabe, Minimum: p.Kleinster, Maximum: p.Groesster, Integer: p.Ganzzahlig,
			}
		}),
		Constraints:  liste(p.Bedingungen),
		Channels:     bereichsangabe{p.Kanaele.Kleinster, p.Kanaele.Groesster},
		SampleRateHz: bereichsangabe{p.Raten.Kleinster, p.Raten.Groesster},
		Dependencies: liste(p.Abhaengigkeiten),
	}
}

// abbilde liefert auch zu einer fehlenden Liste eine leere, im JSON steht damit nie null.
func abbilde[A, B any](werte []A, bild func(A) B) []B {
	bilder := make([]B, len(werte))
	for i, wert := range werte {
		bilder[i] = bild(wert)
	}

	return bilder
}

func liste(texte []string) []string {
	return abbilde(texte, func(text string) string { return text })
}
