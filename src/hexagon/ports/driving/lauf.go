package driving

import (
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/lauf"
)

// Laufsteuerung ist die Operation „Lauf steuern“. Zu einer fremden Kennung ist der Fehler lauf.Unbekannt,
// sonst die Diagnose aus dem Stand.
//
// ABGRENZUNG: Ein Reset fehlt, ein neuer Auftrag beginnt einen neuen Lauf.
type Laufsteuerung interface {
	// Starte beginnt einen Lauf am Ort und liefert seine neue Auftragskennung. Ersetzt der Plan einen
	// Lauf, ist dessen Kennung danach unbekannt und sein Ergebnis entfernt. Ist er nicht beendet, ist der
	// Fehler lauf.Aktiv. Bei jedem Fehler besteht kein neuer Lauf, und der genannte bleibt erhalten.
	Starte(plan auftrag.Plan, ort audio.Ort) (string, error)
	// Schliesse meldet das reguläre Ende der Eingabe. Solange der Stand blockiert ist, stellt ein erneuter
	// Aufruf die ausstehenden Ausgaben zu. Ein beendeter Lauf bleibt unverändert. Im Lesebetrieb ist der
	// Aufruf vor dem Ende der Quelle ein modul.Konfigurationsfehler, der Lauf ist dann unverändert.
	Schliesse(kennung string) (lauf.Stand, error)
	// BrichAb beendet den Lauf mit einem Teilstand. Hat er schon ein Ende, wirkt es wie Schliesse.
	BrichAb(kennung string) (lauf.Stand, error)
}

// Pcmuebergabe ist die Operation „PCM übergeben“.
type Pcmuebergabe interface {
	// Uebergib liest den Block ab dem Frame mit dem Index ab. Der Aufruf endet, wenn der Block verbraucht
	// ist, das Ziel Rückstau meldet oder der Lauf endet. Der Block gilt nur bis zur Rückkehr. Fehler sind:
	//   - audio.Eingabefehler: Der Block passt nicht zum Lauf, der Lauf ist unverändert.
	//   - modul.Zustandsfehler: Der Lauf nimmt keine Frames mehr an.
	//   - modul.Konfigurationsfehler: Der Lauf liest noch aus einer Quelle, er ist unverändert.
	//   - lauf.Unbekannt: Zu der Kennung gibt es keinen Lauf.
	//   - sonst die Diagnose, mit der dieser Aufruf den Lauf beendet hat.
	//
	// GRENZE: Ereignisse zum Block nach SPEC-044 fehlen. Kein Modul im Repo verarbeitet welche.
	Uebergib(kennung string, block *audio.Block, ab int) (lauf.Rueckgabe, error)
	// SetzeFort stellt ausstehende Ausgaben zu, ohne Frames zu übergeben. Der Fehler folgt Laufsteuerung.
	SetzeFort(kennung string) (lauf.Stand, error)
}

// Lesebetrieb ist die Operation „Lauf steuern“ für Läufe, deren Frames aus einer Quelle kommen.
type Lesebetrieb interface {
	// StarteQuelle öffnet die Quelle, plant den Auftrag mit ihrem Profil und beginnt den Lauf. Das Feld
	// Quelle des Auftrags setzt der Dienst. Fehler sind ein audio.Eingabefehler oder bei überschrittener
	// Betriebsgrenze ein modul.Konfigurationsfehler zur Quelle, dazu die Fehler von Auftragsplanung und
	// Laufsteuerung.Starte. Danach besteht kein Lauf, und die Quelle ist freigegeben.
	StarteQuelle(verweis string, auftrag auftrag.Auftrag) (string, auftrag.Plan, error)
	// Lies verarbeitet Frames der Quelle, bis der Lauf endet oder das Ziel Rückstau meldet. Solange der
	// Stand blockiert ist, stellt ein erneuter Aufruf Ausstehendes zu und liest danach weiter. Scheitert die
	// Quelle, ist die Diagnose ein lauf.Lesefehler. Bei einem Lauf mit direkter Übergabe ist der Fehler ein
	// modul.Konfigurationsfehler.
	Lies(kennung string) (lauf.Stand, error)
}

// Laufbeobachtung ist die Operation „Lauf beobachten“.
type Laufbeobachtung interface {
	// Beobachte liefert den letzten Stand, ohne auf einen laufenden Aufruf zu warten. Ohne Lauf zu dieser
	// Kennung ist der zweite Wert falsch.
	Beobachte(kennung string) (lauf.Stand, bool)
}

// Ergebnisabruf ist die Operation „Ergebnis lesen“.
type Ergebnisabruf interface {
	// Ergebnis liefert die bestätigten Datensätze eines Auftrags, auch während des Laufs. Vollständig ist
	// das Ergebnis nur mit einem Abschluss ergebnis.Vollstaendig als letztem Datensatz. Ohne Stand zu
	// diesem Auftrag ist der zweite Wert falsch.
	Ergebnis(kennung string) (ergebnis.Stand, bool)
}
