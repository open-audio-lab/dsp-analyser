package web

import (
	"encoding/json"
	"errors"
	"net/http"
	"os"
	"strconv"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
)

// Teile des Auftragsformulars nach SPEC-067.
const (
	teilDatei  = "file"
	teilProfil = "profile"
)

// ablehnung ist die Antwort auf einen Start, der keinen Lauf ergibt.
type ablehnung struct {
	status int
	angabe fehlerangabe
}

// fehlerangabe ist der Inhalt dieser Antwort nach SPEC-067. Leere Angaben stehen als JSON-null.
type fehlerangabe struct {
	Code    *string `json:"code"`
	Part    *string `json:"part"`
	Module  *string `json:"module"`
	Field   *string `json:"field"`
	Message string  `json:"message"`
}

func (a ablehnung) Error() string { return a.angabe.Message }

func lehneAb(status int, teil, grund string) error {
	return ablehnung{status, fehlerangabe{Part: wahlweise(teil), Message: grund}}
}

// lehneProfilAb meldet eine ungültige Angabe im Auftragsprofil mit SPEC-011.
func lehneProfilAb(feld, grund string) error {
	return ablehnung{http.StatusUnprocessableEntity, fehlerangabe{
		Code: wahlweise(modul.Konfigurationsfehler{}.Code()), Part: wahlweise(teilProfil), Field: wahlweise(feld),
		Message: grund,
	}}
}

func wahlweise(text string) *string {
	if text == "" {
		return nil
	}

	return &text
}

// uebertragungsfehler ordnet den Fehler der Annahme einem Status aus SPEC-067 zu. Die Antwort nennt weder
// Pfad noch Kennung.
func uebertragungsfehler(err error) ablehnung {
	eigene := ablehnung{http.StatusBadRequest, fehlerangabe{Message: "Übertragung ist unvollständig"}}

	switch {
	case errors.As(err, &eigene):
	case errors.Is(err, errZuGross):
		eigene = ablehnung{http.StatusRequestEntityTooLarge, fehlerangabe{Message: "Datei ist zu groß"}}
		eigene.angabe.Part = wahlweise(teilDatei)
	case errors.Is(err, errFormular):
		eigene = ablehnung{http.StatusRequestEntityTooLarge, fehlerangabe{Message: "Formular ist zu groß"}}
	case errors.Is(err, errSpeicherung):
		eigene = ablehnung{http.StatusInsufficientStorage, fehlerangabe{Message: "Datei lässt sich nicht speichern"}}
		eigene.angabe.Part = wahlweise(teilDatei)
	case errors.Is(err, os.ErrDeadlineExceeded):
		eigene = ablehnung{http.StatusRequestTimeout, fehlerangabe{Message: "Übertragung stockt"}}
	}

	return eigene
}

// startfehler ordnet die Ablehnung durch den Kern dem Formular zu. Was weder Profil noch Datei betrifft,
// ist eine Störung des Programms.
func startfehler(err error) error {
	eigene := ablehnung{http.StatusInternalServerError, fehlerangabe{Code: codeZu(err), Message: err.Error()}}

	if f := new(modul.Konfigurationsfehler); errors.As(err, f) {
		eigene.status = http.StatusUnprocessableEntity
		eigene.angabe.Part, eigene.angabe.Message = wahlweise(teilZu(f.Schluessel)), f.Grund
		eigene.angabe.Module, eigene.angabe.Field = wahlweise(f.Modul), wahlweise(f.Schluessel)
	}

	if errors.As(err, new(audio.Eingabefehler)) {
		eigene.status = http.StatusUnprocessableEntity
		eigene.angabe.Part = wahlweise(teilDatei)
	}

	return eigene
}

// codeZu liefert Kennung und Namen des Fehlers aus der Spezifikation, sofern er welche hat.
func codeZu(err error) *string {
	var codiert interface{ Code() string }
	if errors.As(err, &codiert) {
		return wahlweise(codiert.Code())
	}

	return nil
}

// teilZu nennt den Teil, aus dem die Angabe stammt. Rate, Kanäle und Größe kommen aus der Mediendatei.
//
// KOPPLUNG: Den Schlüssel der Größe vergibt der Leser für WAV-Dateien.
func teilZu(schluessel string) string {
	switch schluessel {
	case modul.SchluesselRate, modul.SchluesselKanaele, "bytes":
		return teilDatei
	default:
		return teilProfil
	}
}

// antworteGanz nennt die Länge der Antwort. Die Gegenseite hat sie damit vollständig, auch wenn der Server
// danach noch den Rest der Anfrage liest.
func antworteGanz(w http.ResponseWriter, status int, inhalt any) {
	text, err := json.Marshal(inhalt)
	if err != nil {
		http.Error(w, "Antwort nicht darstellbar", http.StatusInternalServerError)

		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Content-Length", strconv.Itoa(len(text)))
	w.WriteHeader(status)

	_, _ = w.Write(text)
}
