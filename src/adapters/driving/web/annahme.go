package web

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driving"
)

// annahme prüft jede Anfrage in der Reihenfolge Host, Origin, Sitzung und verteilt sie danach.
// Anfragen, die net/http nicht lesen kann, erreichen sie nicht.
type annahme struct {
	host        string
	zugang      *sitzung
	oberflaeche seite
	profile     driving.Profilabfrage
	auftraege   *auftraege
}

func (a *annahme) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Security-Policy", inhaltsregeln)

	// Damit geht eine Antwort hinaus, ohne dass net/http vorher den Inhalt der Anfrage liest, und
	// ein ungelesener Rest gelangt nicht in die nächste Anfrage. Bei HTTP/1.0 übergeht net/http
	// Transfer-Encoding, die Länge ist dort nicht verlässlich.
	if r.ContentLength != 0 || !r.ProtoAtLeast(1, 1) {
		w.Header().Set("Connection", "close")
	}

	switch pfad := r.URL.Path; {
	case !a.lokal(r):
		http.Error(w, "Zugriff nur über die ausgegebene Adresse", http.StatusForbidden)
	case pfad == "/session":
		a.bedieneSitzung(w, r)
	case pfad != "/api" && !strings.HasPrefix(pfad, "/api/"):
		a.oberflaeche.liefere(w, r)
	case !a.zugang.gueltig(token(r)):
		verweigere(w, "Sitzung fehlt oder ist abgelaufen")
	case pfad == auftragspfad:
		a.auftraege.bediene(w, r)
	case strings.HasPrefix(pfad, auftragspfad+"/"):
		a.auftraege.bedieneLauf(w, r, strings.TrimPrefix(pfad, auftragspfad+"/"))
	case pfad == "/api/modules":
		zeigeModule(w, r, a.profile, a.auftraege.grenzen)
	default:
		http.Error(w, "nicht vorhanden", http.StatusNotFound)
	}
}

// lokal verlangt den gebundenen Host samt Port und die lokale Herkunft. Ohne Origin sind nur
// lesende Anfragen zulässig.
func (a *annahme) lokal(r *http.Request) bool {
	if r.Host != a.host {
		return false
	}

	herkunft := r.Header.Values("Origin")
	if len(herkunft) == 0 {
		return lesend(r)
	}

	return len(herkunft) == 1 && herkunft[0] == schema+a.host
}

func lesend(r *http.Request) bool { return r.Method == http.MethodGet || r.Method == http.MethodHead }

// token liefert das Bearer-Token der Anfrage, bei fehlender oder mehrfacher Angabe einen leeren
// Text.
func token(r *http.Request) string {
	angaben := r.Header.Values("Authorization")
	if len(angaben) != 1 {
		return ""
	}

	art, wert, _ := strings.Cut(angaben[0], " ")
	if !strings.EqualFold(art, "Bearer") {
		return ""
	}

	return wert
}

// bedieneSitzung nennt lesend, ob die Sitzung einen Startcode verlangt, und öffnet sie mit POST.
func (a *annahme) bedieneSitzung(w http.ResponseWriter, r *http.Request) {
	switch {
	case lesend(r):
		antworte(w, struct {
			Verlangt bool `json:"start_code_required"`
		}{!a.zugang.offen})
	case r.Method == http.MethodPost:
		a.oeffneSitzung(w, r)
	default:
		falscheMethode(w, "GET, HEAD, POST")
	}
}

func (a *annahme) oeffneSitzung(w http.ResponseWriter, r *http.Request) {
	var eingabe struct {
		Code string `json:"code"`
	}

	// Ein unlesbarer Inhalt zählt als fehlender Code.
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, codegrenze)).Decode(&eingabe) != nil {
		verweigere(w, "Startcode fehlt")

		return
	}

	wert, ok := a.zugang.oeffnen(strings.TrimSpace(eingabe.Code))
	if !ok {
		verweigere(w, "Startcode ungültig oder verbraucht")

		return
	}

	antworte(w, struct {
		Token string `json:"token"`
	}{wert})
}

func antworte(w http.ResponseWriter, inhalt any) {
	w.Header().Set("Content-Type", "application/json")

	// Ein Schreibfehler heißt, dass die Gegenseite die Verbindung getrennt hat.
	_ = json.NewEncoder(w).Encode(inhalt)
}

func verweigere(w http.ResponseWriter, grund string) {
	w.Header().Set("WWW-Authenticate", "Bearer")
	http.Error(w, grund, http.StatusUnauthorized)
}

func falscheMethode(w http.ResponseWriter, erlaubt string) {
	w.Header().Set("Allow", erlaubt)
	http.Error(w, "Methode nicht zulässig", http.StatusMethodNotAllowed)
}
