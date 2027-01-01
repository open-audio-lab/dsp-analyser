package web

import (
	"encoding/json/jsontext"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
)

// KOPPLUNG: Die Feldnamen stehen in SPEC-067. Ein Zeiger oder eine fehlende Liste unterscheidet JSON-null
// und ein fehlendes Feld von einem Wert.
type (
	profilform struct {
		Config      *konfigurationsform `json:"config"`
		ResourceIDs []string            `json:"resource_ids"`
		RawFormat   jsontext.Value      `json:"raw_format"`
	}

	konfigurationsform struct {
		Modules []modulform `json:"modules"`
	}

	modulform struct {
		ID         *string             `json:"id"`
		Parameters map[string]*float64 `json:"parameters"`
	}
)

// liesProfil prüft den Aufbau des Auftragsprofils. Module und Werte prüft die Planung.
func liesProfil(teil io.Reader) ([]auftrag.Modulwahl, error) {
	text, err := io.ReadAll(teil)
	if err != nil {
		return nil, err
	}

	var profil profilform
	if err := json.Unmarshal(text, &profil, json.RejectUnknownMembers(true)); err != nil {
		return nil, formfehler(err)
	}

	if err := profil.pruefe(); err != nil {
		return nil, err
	}

	wahl := make([]auftrag.Modulwahl, len(profil.Config.Modules))

	for i, m := range profil.Config.Modules {
		if wahl[i], err = m.waehle(jsontext.Pointer(fmt.Sprintf("/config/modules/%d", i))); err != nil {
			return nil, err
		}
	}

	return wahl, nil
}

// pruefe verlangt alle Pflichtfelder.
//
// GRENZE: Angaben zu PCM RAW und Ressourcen lehnt der Zugang ab, kein Adapter im Repo verwendet sie.
func (p profilform) pruefe() error {
	switch {
	case p.Config == nil:
		return fehlt("/config")
	case p.Config.Modules == nil:
		return fehlt("/config/modules")
	case p.ResourceIDs == nil:
		return fehlt("/resource_ids")
	case p.RawFormat == nil:
		return fehlt("/raw_format")
	case len(p.ResourceIDs) > 0:
		return lehneProfilAb("/resource_ids", "Ressourcen werden nicht unterstützt")
	case p.RawFormat.Kind() != jsontext.KindNull:
		return lehneProfilAb("/raw_format", "PCM RAW wird nicht unterstützt")
	}

	return nil
}

func (m modulform) waehle(ort jsontext.Pointer) (auftrag.Modulwahl, error) {
	if m.ID == nil {
		return auftrag.Modulwahl{}, fehlt(ort + "/id")
	}

	if m.Parameters == nil {
		return auftrag.Modulwahl{}, fehlt(ort + "/parameters")
	}

	werte := make(map[string]float64, len(m.Parameters))

	for schluessel, wert := range m.Parameters {
		if wert == nil {
			return auftrag.Modulwahl{}, fehlt((ort + "/parameters").AppendToken(schluessel))
		}

		werte[schluessel] = *wert
	}

	return auftrag.Modulwahl{Kennung: *m.ID, Werte: werte}, nil
}

func fehlt(ort jsontext.Pointer) error { return lehneProfilAb(string(ort), "Angabe fehlt") }

// formfehler nennt die Stelle, an der das Profil kein gültiges JSON ist oder von der Form abweicht.
func formfehler(err error) error {
	var (
		syntax *jsontext.SyntacticError
		inhalt *json.SemanticError
	)

	switch {
	case errors.Is(err, jsontext.ErrDuplicateName) && errors.As(err, &syntax):
		return lehneProfilAb(string(syntax.JSONPointer), "Angabe kommt mehrfach vor")
	case errors.Is(err, json.ErrUnknownName) && errors.As(err, &inhalt):
		return lehneProfilAb(string(inhalt.JSONPointer), "Angabe ist unbekannt")
	case errors.As(err, &inhalt):
		return lehneProfilAb(string(inhalt.JSONPointer), "Wert hat nicht die vereinbarte Form")
	case errors.As(err, &syntax):
		return lehneProfilAb(string(syntax.JSONPointer), "Auftragsprofil ist kein gültiges JSON")
	default:
		return lehneProfilAb("", "Auftragsprofil ist kein gültiges JSON")
	}
}
