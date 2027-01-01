package web

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/lauf"
)

// ergebnisziel ist das Ende der Adresse, unter der das Ergebnis eines Laufs steht.
const ergebnisziel = "/result"

// KOPPLUNG: Die Feldnamen stehen in SPEC-067.
type (
	laufstatus struct {
		ID               string            `json:"id"`
		Sequence         int64             `json:"sequence"`
		Phase            string            `json:"phase"`
		CompletionStatus *string           `json:"completion_status"`
		Diagnosis        *diagnoseangabe   `json:"diagnosis"`
		RateHz           int               `json:"rate_hz"`
		Frames           int64             `json:"frames"`
		ExpectedFrames   *int64            `json:"expected_frames"`
		Revision         int               `json:"revision"`
		ResultFitFrames  *int64            `json:"result_fit_frames"`
		BuildVersion     string            `json:"build_version"`
		ModuleVersions   map[string]string `json:"module_versions"`
		Seeds            map[string]string `json:"seeds"`
	}

	diagnoseangabe struct {
		Code    *string `json:"code"`
		Module  *string `json:"module"`
		Message string  `json:"message"`
	}
)

// verlauf gehört zum letzten angenommenen Lauf.
type verlauf struct {
	plan auftrag.Plan
	// nummer zählt die verschiedenen Zwischenstände, die Antworten genannt haben. Der letzte ist gezeigt.
	nummer  int64
	gezeigt zwischenstand
}

// zwischenstand ist der veränderliche Teil des Status.
type zwischenstand struct {
	phase    lauf.Phase
	ende     ergebnis.Abschluss
	position int64
	revision int
	diagnose string
}

// bedieneLauf beantwortet Anfragen zu einem Lauf. Der Pfad beginnt hinter dem Schrägstrich nach auftragspfad.
func (a *auftraege) bedieneLauf(w http.ResponseWriter, r *http.Request, pfad string) {
	kennung, mitErgebnis := strings.CutSuffix(pfad, ergebnisziel)

	if strings.Contains(kennung, "/") {
		http.Error(w, "nicht vorhanden", http.StatusNotFound)

		return
	}

	if !lesend(r) {
		falscheMethode(w, "GET, HEAD")

		return
	}

	var abruf *http.ResponseController

	if mitErgebnis {
		abruf = http.NewResponseController(w)
		defer a.beendeAbruf(abruf)
	}

	status, bestaetigt, vorhanden := a.beobachte(kennung, abruf)

	switch {
	case !vorhanden:
		antworteGanz(w, http.StatusNotFound, fehlerangabe{Message: "Auftrag ist unbekannt oder ersetzt"})
	case !mitErgebnis:
		antworteGanz(w, http.StatusOK, status)
	case status.Phase != string(lauf.Beendet):
		antworteGanz(w, http.StatusConflict, fehlerangabe{Message: "Auftrag läuft"})
	default:
		sendeDatensaetze(w, bestaetigt.Datensaetze)
	}
}

// beendeAbruf hebt auch die Frist eines Abbruchs auf, damit sie keine spätere Antwort dieser Verbindung trifft.
func (a *auftraege) beendeAbruf(abruf *http.ResponseController) {
	a.schloss.Lock()
	defer a.schloss.Unlock()

	delete(a.abrufe, abruf)

	_ = abruf.SetWriteDeadline(time.Time{})
}

// brichAbrufeAb beendet alle laufenden Abrufe. Ein Abruf hält sein Ergebnis sonst im Speicher, solange die
// Gegenseite nicht liest. Das Schloss ist vorausgesetzt.
func (a *auftraege) brichAbrufeAb() {
	for abruf := range a.abrufe {
		_ = abruf.SetWriteDeadline(time.Now())
	}
}

// beobachte liefert Status und bestätigte Datensätze des letzten angenommenen Laufs. Zu jeder anderen Kennung
// und während der Kern den Lauf ersetzt, ist der dritte Wert falsch.
// Ist der Lauf beendet, bricht sein Ersetzen den genannten Abruf ab, bis beendeAbruf folgt.
func (a *auftraege) beobachte(kennung string, abruf *http.ResponseController) (laufstatus, ergebnis.Stand, bool) {
	// Das Schloss hält die Reihenfolge der Statusnummern. Beide Abfragen warten auf keine Messung.
	a.schloss.Lock()
	defer a.schloss.Unlock()

	if a.letzter == nil || a.letzter.ID != kennung {
		return laufstatus{}, ergebnis.Stand{}, false
	}

	stand, bekannt := a.beobachtung.Beobachte(kennung)
	bestaetigt, belegt := a.abruf.Ergebnis(kennung)

	if !bekannt || !belegt {
		return laufstatus{}, ergebnis.Stand{}, false
	}

	if a.aktiv == kennung {
		stand = vorEnde(stand)
	}

	if abruf != nil && stand.Phase == lauf.Beendet {
		a.abrufe[abruf] = struct{}{}
	}

	return a.beschreibe(stand, bestaetigt.Anzahl), bestaetigt, true
}

// vorEnde zeigt einen beendeten Lauf in der Phase davor, solange er den Ausführungsplatz belegt.
func vorEnde(stand lauf.Stand) lauf.Stand {
	if stand.Phase != lauf.Beendet {
		return stand
	}

	stand.Phase = lauf.Abschluss
	if stand.Ende == ergebnis.Abgebrochen {
		stand.Phase = lauf.Abbruch
	}

	stand.Ende = ergebnis.OhneAbschluss

	return stand
}

// beschreibe setzt das Schloss voraus.
//
// KOPPLUNG: Eine Aufnahme beginnt bei Frame null. Die Position ist damit die Zahl der übernommenen Frames.
func (a *auftraege) beschreibe(stand lauf.Stand, revision int) laufstatus {
	neu := zwischenstand{phase: stand.Phase, ende: stand.Ende, position: stand.Position, revision: revision}
	if stand.Diagnose != nil {
		neu.diagnose = stand.Diagnose.Error()
	}

	v := &a.verlauf
	if v.nummer == 0 || neu != v.gezeigt {
		v.nummer++
		v.gezeigt = neu
	}

	status := laufstatus{
		ID: a.letzter.ID, Sequence: v.nummer, Phase: string(stand.Phase),
		CompletionStatus: wahlweise(string(stand.Ende)), Diagnosis: diagnose(stand.Diagnose),
		RateHz: v.plan.Quelle.Eingang.Rate, Frames: stand.Position, Revision: revision,
		BuildVersion: a.version, ModuleVersions: map[string]string{},
		// GRENZE: Kein Modul im Repo verwendet Seeds.
		Seeds: map[string]string{},
	}

	if laenge := v.plan.Quelle.Laenge; laenge != auftrag.UnbekannteLaenge {
		status.ExpectedFrames = &laenge
	}

	if hinweis := v.plan.Hinweis; hinweis != nil {
		status.ResultFitFrames = &hinweis.Reicht
	}

	for _, m := range v.plan.Module {
		status.ModuleVersions[m.Kennung] = m.Version
	}

	return status
}

func diagnose(err error) *diagnoseangabe {
	if err == nil {
		return nil
	}

	angabe := &diagnoseangabe{Code: codeZu(err), Message: err.Error()}
	if f := new(lauf.Modulfehler); errors.As(err, f) {
		angabe.Module = wahlweise(f.Modul)
	}

	return angabe
}
