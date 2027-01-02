package web

import (
	"crypto/rand"
	"crypto/subtle"
	"fmt"
	"sync"
)

// sitzung hält Startcode und Sitzungstoken eines Serverlaufs. Ein leerer Wert ist verbraucht
// oder noch nicht vergeben und passt zu keiner Angabe.
type sitzung struct {
	// offen heißt, dass die Sitzung keinen Startcode verlangt.
	offen   bool
	schloss sync.Mutex
	code    string
	token   string
}

// neueSitzung liefert die Sitzung und ihren Startcode mit 128 Bit Entropie, in vier Gruppen zum
// Abschreiben.
func neueSitzung() (*sitzung, string) {
	var zufall [16]byte

	// Read liefert laut Zusage des Pakets nie einen Fehler.
	_, _ = rand.Read(zufall[:])

	code := fmt.Sprintf("%x-%x-%x-%x", zufall[:4], zufall[4:8], zufall[8:12], zufall[12:])

	return &sitzung{code: code}, code
}

// offeneSitzung liefert eine Sitzung und statt des Startcodes einen leeren Wert. Alle Tabs erhalten dasselbe Token, damit keiner den
// anderen aussperrt.
func offeneSitzung() (*sitzung, string) { return &sitzung{offen: true, token: rand.Text()}, "" }

// oeffnen verbraucht den Startcode und liefert das Sitzungstoken. Bei falschem oder verbrauchtem
// Code bleibt der Stand unverändert. Eine offene Sitzung liefert ihr Token bis zum Ende.
func (s *sitzung) oeffnen(code string) (string, bool) {
	s.schloss.Lock()
	defer s.schloss.Unlock()

	if s.offen {
		return s.token, s.token != ""
	}

	if !gleich(s.code, code) {
		return "", false
	}

	s.code = ""
	// Text liefert mindestens 128 Bit Entropie.
	s.token = rand.Text()

	return s.token, true
}

func (s *sitzung) gueltig(token string) bool {
	s.schloss.Lock()
	defer s.schloss.Unlock()

	return gleich(s.token, token)
}

// beenden entzieht Startcode und Token die Gültigkeit.
func (s *sitzung) beenden() {
	s.schloss.Lock()
	defer s.schloss.Unlock()

	s.code, s.token = "", ""
}

func gleich(soll, ist string) bool {
	return soll != "" && subtle.ConstantTimeCompare([]byte(soll), []byte(ist)) == 1
}
