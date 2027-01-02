package full_test

import (
	"errors"
	"reflect"
	"slices"
	"strconv"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/adapters/driven/speicher"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/lauf"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/umwandlung"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driven"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driven/vertrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/analyse/pegel"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/ergebnisse"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/planung"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/steuerung"
)

// speicherquellen öffnet unter dem Verweis „da“ Samples aus dem Speicher.
type speicherquellen struct {
	inhalt      vertrag.Quellinhalt
	blocklaenge int
	ausgefallen bool
}

func (s *speicherquellen) Oeffne(verweis string) (driven.Audioquelle, error) {
	if verweis != "da" {
		return nil, audio.Eingabefehler{Kanal: audio.OhneKanal, Grund: "Quelle fehlt"}
	}

	return &speicherquelle{speicherquellen: s, luecken: s.inhalt.Luecken}, nil
}

type speicherquelle struct {
	*speicherquellen

	position int64
	gelesen  int
	luecken  []vertrag.Fehlstelle
	zu       bool
}

func (q *speicherquelle) Profil() auftrag.Quellprofil {
	return auftrag.Quellprofil{
		Eingang: modul.Eingang{Rate: q.inhalt.Rate, Kanaele: len(q.inhalt.Kanaele)}, Laenge: q.inhalt.Laenge(),
	}
}

func (q *speicherquelle) Ort() audio.Ort {
	return audio.Ort{Strom: "s", Abschnitt: "0", Rate: q.inhalt.Rate}
}

func (q *speicherquelle) Schliesse() { q.zu = true }

func (q *speicherquelle) Lies() (audio.Lesung, error) {
	if q.zu || q.ausgefallen {
		return audio.Lesung{}, errors.New("Quelle fehlt")
	}

	hier := q.Ort()
	hier.Start = q.position
	frames := min(q.blocklaenge, len(q.inhalt.Kanaele[0])-q.gelesen)

	if len(q.luecken) > 0 {
		if q.luecken[0].Beginn == q.position {
			luecke, err := audio.NeueLuecke(hier, q.luecken[0].Dauer)
			q.position += q.luecken[0].Dauer
			q.luecken = q.luecken[1:]

			return audio.Lesung{Luecke: luecke}, err
		}

		frames = min(frames, int(q.luecken[0].Beginn-q.position))
	}

	if frames == 0 {
		return audio.Lesung{Ende: true}, nil
	}

	werte := make([][]float64, len(q.inhalt.Kanaele))
	for k, samples := range q.inhalt.Kanaele {
		werte[k] = samples[q.gelesen : q.gelesen+frames]
	}

	block, err := umwandlung.NeuerBlock(audio.Kopf{
		Ort: hier, Kanaele: []string{"L", "R"}[:len(werte)], Quelle: audio.Zeitbezug{Quellrate: q.inhalt.Rate},
	}, werte)
	q.position += int64(frames)
	q.gelesen += frames

	return audio.Lesung{Block: block}, err
}

// TestSpeicherquelle hält, dass die Quelle der Vertragsprobe selbst den Vertrag erfüllt.
func TestSpeicherquelle(t *testing.T) {
	vertrag.PruefeAudioquellen(t, vertrag.Quellprobe{
		Neu: func(inhalt vertrag.Quellinhalt) vertrag.Quellaufbau {
			s := &speicherquellen{inhalt: inhalt, blocklaenge: 1024}

			return vertrag.Quellaufbau{Quellen: s, Verweis: "da", Ausfall: func() { s.ausgefallen = true }}
		},
		Ungueltig: func() []vertrag.Quellablehnung {
			return []vertrag.Quellablehnung{
				{Quellaufbau: vertrag.Quellaufbau{Quellen: &speicherquellen{}, Verweis: "fehlt"}},
			}
		},
		OhneRessourcen: true,
	})
}

// liesReferenz misst die Referenz aus SPEC-050 im Lesebetrieb mit Planung, Pegelmodul und Ablage.
func liesReferenz(t *testing.T, blocklaenge int, luecken ...vertrag.Fehlstelle) (lauf.Stand, []ergebnis.Datensatz) {
	t.Helper()

	samples := make([]float64, 0, 1025)
	for _, wert := range referenz() {
		samples = append(samples, float64(wert))
	}

	quellen := &speicherquellen{
		inhalt:      vertrag.Quellinhalt{Rate: 48_000, Kanaele: [][]float64{samples}, Luecken: luecken},
		blocklaenge: blocklaenge,
	}

	return missQuelle(t, quellen, "da", quellen.inhalt.Laenge())
}

// missQuelle misst eine Quelle mit bekannter Länge.
func missQuelle(
	t *testing.T, quellen driven.Audioquellen, verweis string, laenge int64,
) (lauf.Stand, []ergebnis.Datensatz) {
	t.Helper()

	angebot, err := planung.NeuesAngebot(pegel.Modul{})
	if err != nil {
		t.Fatal(err)
	}

	ablage := speicher.NeueAblage(speicher.Sitzungsgrenze)
	dienst := ergebnisse.NeuerDienst(ablage, ablage, ablage)
	laeufe := steuerung.NeueSteuerung(dienst, func() string { return "A" })
	betrieb := steuerung.NeuerLesebetrieb(laeufe, angebot, quellen)

	kennung, plan, err := betrieb.StarteQuelle(verweis, auftrag.Auftrag{
		Module: []auftrag.Modulwahl{{Kennung: "level"}}, Ergebnisplatz: speicher.Sitzungsgrenze,
	})
	if err != nil || plan.Quelle.Laenge != laenge {
		t.Fatalf("Plan %+v: %v", plan, err)
	}

	stand, err := betrieb.Lies(kennung)
	if (err != nil) != (stand.Ende == ergebnis.Fehlerhaft) {
		t.Fatalf("Stand %+v: %v", stand, err)
	}

	sicht, _ := dienst.Ergebnis(kennung)

	return stand, slices.Collect(sicht.Datensaetze)
}

// TestVertragsprobe folgt SPEC-044: Die Quelle liefert dieselben Ergebnisse wie die direkte Übergabe.
func TestVertragsprobe(t *testing.T) {
	soll := missReferenz(t, 1025)

	for _, blocklaenge := range []int{1024, 1, 1025} {
		t.Run(strconv.Itoa(blocklaenge), func(t *testing.T) {
			stand, ist := liesReferenz(t, blocklaenge)
			if stand != (lauf.Stand{Phase: lauf.Beendet, Position: 1025, Ende: ergebnis.Vollstaendig}) {
				t.Errorf("Stand %+v", stand)
			}

			if !reflect.DeepEqual(soll, ist) {
				t.Errorf("Soll %+v, Ist %+v", soll, ist)
			}
		})
	}
}

// TestLueckeInDerAblage hält Art und Intervall der Lücke im veröffentlichten Ergebnis.
func TestLueckeInDerAblage(t *testing.T) {
	stand, ist := liesReferenz(t, 1024, vertrag.Fehlstelle{Beginn: 1024, Dauer: 480})
	if stand.Ende != ergebnis.Vollstaendig || stand.Position != 1505 || len(ist) != 4 {
		t.Fatalf("Stand %+v, %+v", stand, ist)
	}

	if d := ist[1]; d.Art != modul.ArtLuecke || d.Start != 1024 || d.Ende != 1504 || d.Kanal != modul.OhneKanal {
		t.Errorf("Lücke %+v", d)
	}

	if d := ist[2]; d.Start != 1504 || d.Ende != 1505 || !d.Endgueltig {
		t.Errorf("Restfenster %+v", d)
	}
}
