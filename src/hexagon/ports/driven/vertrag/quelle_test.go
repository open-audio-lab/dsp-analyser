package vertrag_test

import (
	"errors"
	"slices"
	"strconv"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driven"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driven/vertrag"
)

// quellbau öffnet Attrappen desselben Inhalts. Fehler nennt den eingebauten Verstoß, leer heißt keiner.
type quellbau struct {
	fehler string
	inhalt vertrag.Quellinhalt
	// blocklaenge ist die größte Länge eines Blocks.
	blocklaenge int
	start       int64
	unbekannt   bool
	ausgefallen bool
	// voraus ist die Zahl der Frames, die eine Quelle trotz Ausfall noch liefert.
	voraus int64
	// offen zählt geöffnete, noch nicht geschlossene Quellen.
	offen int
	// letzte ist die zuletzt geöffnete Quelle, puffer gehört beim Verstoß „teilt Puffer“ allen gemeinsam.
	letzte *quellattrappe
	puffer []float32
}

// quellattrappe liest aus dem Speicher und verwendet ihren Puffer für jeden Block erneut.
type quellattrappe struct {
	*quellbau

	position, gelesen int64
	zu, beendet       bool
	eigener           []float32
	meldungen         int
	enden             int
}

func quellprobe(bau quellbau) vertrag.Quellprobe {
	return vertrag.Quellprobe{
		Neu: func(inhalt vertrag.Quellinhalt) vertrag.Quellaufbau {
			b := bau
			b.inhalt = inhalt
			b.puffer = make([]float32, 2*b.blocklaenge)

			return vertrag.Quellaufbau{
				Quellen: &b, Verweis: "da", Ausfall: func() { b.ausgefallen = true }, Offen: func() int { return b.offen },
			}
		},
		Ungueltig: func() []vertrag.Quellablehnung {
			offen := func() int { return bau.offen }

			return []vertrag.Quellablehnung{
				{Quellaufbau: vertrag.Quellaufbau{Quellen: &bau, Verweis: "fehlt", Offen: offen}},
				{Quellaufbau: vertrag.Quellaufbau{Quellen: &bau, Verweis: "zu groß", Offen: offen}, Grenze: true},
			}
		},
	}
}

func (b *quellbau) Oeffne(verweis string) (driven.Audioquelle, error) {
	neu := &quellattrappe{quellbau: b, eigener: make([]float32, 2*b.blocklaenge)}

	if verweis != "da" {
		switch b.fehler {
		case "nimmt jeden Verweis":
			return nil, nil
		case "falscher Fehler beim Öffnen":
			return nil, errors.New("fehlt")
		case "Quelle trotz Ablehnung":
			return neu, audio.Eingabefehler{}
		case "bleibt nach Ablehnung offen":
			b.offen++
		}

		if grenze := verweis == "zu groß"; grenze != (b.fehler == "vertauscht die Ablehnungen") {
			return nil, modul.Konfigurationsfehler{Schluessel: "input", Grund: "mehr als 4 GiB"}
		}

		return nil, audio.Eingabefehler{Kanal: audio.OhneKanal, Grund: "Quelle fehlt"}
	}

	if b.fehler == "öffnet nicht" {
		return nil, audio.Eingabefehler{}
	}

	if b.fehler == "teilt Position" && b.letzte != nil {
		return b.letzte, nil
	}

	b.letzte = neu
	b.offen++

	return neu, nil
}

func (q *quellattrappe) Profil() auftrag.Quellprofil {
	profil := auftrag.Quellprofil{
		Eingang: modul.Eingang{Rate: q.inhalt.Rate, Kanaele: len(q.inhalt.Kanaele)}, Laenge: q.inhalt.Laenge(),
	}

	switch q.fehler {
	case "falsche Rate im Profil":
		profil.Eingang.Rate++
	case "falsche Kanalzahl im Profil":
		profil.Eingang.Kanaele++
	case "Länge ohne Lücken":
		profil.Laenge = int64(len(q.inhalt.Kanaele[0]))
	case "Länge ändert sich":
		if q.beendet {
			profil.Laenge = auftrag.UnbekannteLaenge
		}
	}

	if q.unbekannt {
		profil.Laenge = auftrag.UnbekannteLaenge
	}

	return profil
}

func (q *quellattrappe) Ort() audio.Ort {
	o := audio.Ort{Strom: "s", Abschnitt: "0", Start: q.start, Rate: q.inhalt.Rate}

	switch {
	case q.fehler == "Ort ohne Strom":
		o.Strom = ""
	case q.fehler == "Rate des Orts weicht ab":
		o.Rate = 96_000
	case q.fehler == "Ort wandert" && q.beendet:
		o.Start += q.position
	}

	return o
}

func (q *quellattrappe) Schliesse() {
	if q.zu && q.fehler == "zweites Schließen bricht ab" {
		panic("schon geschlossen")
	}

	bleibtOffen := q.fehler == "gibt nichts frei" || q.fehler == "bleibt nach Ausfall offen" && q.ausgefallen
	if !q.zu && !bleibtOffen {
		q.offen--
	}

	q.zu = !q.zu || q.fehler != "zweites Schließen öffnet"
}

func (q *quellattrappe) Lies() (audio.Lesung, error) {
	liestTrotzdem := q.fehler == "liest nach dem Schließen" || q.beendet && q.fehler == "Ende nach dem Schließen"
	if q.zu && !liestTrotzdem {
		return audio.Lesung{}, errors.New("geschlossen")
	}

	if q.ausgefallen && q.gelesen >= q.voraus {
		q.meldungen++

		switch {
		case q.fehler == "Ende statt Lesefehler":
			return audio.Lesung{Ende: true}, nil
		case q.fehler == "Ende nach zwei Lesefehlern" && q.meldungen > 2:
			return audio.Lesung{Ende: true}, nil
		case q.fehler == "liest nach Lesefehler weiter" && q.meldungen > 1, q.fehler == "übergeht den Ausfall":
		default:
			return audio.Lesung{}, errors.New("Gerät fehlt")
		}
	}

	if q.fehler == "scheitert im Lesen" && q.position > 0 {
		return audio.Lesung{}, errors.New("geht nicht")
	}

	if l, da := q.luecke(); da {
		return l, nil
	}

	return q.block()
}

func (q *quellattrappe) luecke() (audio.Lesung, bool) {
	for _, f := range q.inhalt.Luecken {
		if f.Beginn != q.position || q.fehler == "verschweigt Lücken" {
			continue
		}

		o := q.Ort()
		o.Start += q.position
		dauer := f.Dauer

		switch q.fehler {
		case "Lücke zu kurz":
			dauer = max(1, dauer-1)
		case "Lücke am falschen Ort":
			o.Start++
		case "Lücke in anderem Abschnitt":
			o.Abschnitt = "1"
		}

		l, err := audio.NeueLuecke(o, dauer)
		if err != nil {
			panic(err)
		}

		q.position += f.Dauer

		return audio.Lesung{Luecke: l, Ende: q.fehler == "Lücke und Ende zugleich"}, true
	}

	return audio.Lesung{}, false
}

// frames liefert die Länge des nächsten Blocks.
func (q *quellattrappe) frames() int64 {
	n := min(int64(q.blocklaenge), int64(len(q.inhalt.Kanaele[0]))-q.gelesen)

	for _, f := range q.inhalt.Luecken {
		if f.Beginn > q.position && q.fehler != "verschweigt Lücken" {
			n = min(n, f.Beginn-q.position)
		}
	}

	if q.fehler == "verliert den letzten Frame" && q.gelesen+n == int64(len(q.inhalt.Kanaele[0])) {
		n--
	}

	return n
}

func (q *quellattrappe) block() (audio.Lesung, error) {
	n := q.frames()
	if n < 1 {
		return q.amEnde()
	}

	puffer := q.eigener
	if q.fehler == "teilt Puffer" {
		puffer = q.puffer
	}

	kanaele := make([][]float32, len(q.inhalt.Kanaele))
	for k, samples := range q.inhalt.Kanaele {
		kanaele[k] = puffer[k*q.blocklaenge:][:n]

		for i := range kanaele[k] {
			kanaele[k][i] = float32(samples[q.gelesen+int64(i)])
		}
	}

	o := q.Ort()
	o.Start += q.position
	q.verfaelsche(&o, kanaele)

	if q.fehler == "liefert einen Kanal" {
		kanaele = kanaele[:1]
	}

	namen := []string{"L", "R"}[:len(kanaele)]
	if q.fehler == "wechselt Kanalbezeichnungen" && q.position > 0 {
		slices.Reverse(namen)
	}

	b, err := audio.NeuerBlock(audio.Kopf{
		Ort: o, Kanaele: namen, Quelle: audio.Zeitbezug{Quellrate: q.inhalt.Rate},
	}, kanaele)
	if err != nil {
		return audio.Lesung{}, err
	}

	if q.fehler != "wiederholt den ersten Block" {
		q.position += n
		q.gelesen += n
	}

	return audio.Lesung{Block: b, Ende: q.fehler == "Block und Ende zugleich"}, nil
}

// verfaelsche ändert Ort oder Samples eines Blocks nach dem ersten.
func (q *quellattrappe) verfaelsche(o *audio.Ort, kanaele [][]float32) {
	switch {
	case q.fehler == "vertauscht Kanäle" && len(kanaele) == 2:
		kanaele[0], kanaele[1] = kanaele[1], kanaele[0]
	case q.position == 0:
	case q.fehler == "verschiebt Blöcke":
		o.Start++
	case q.fehler == "wechselt den Strom":
		o.Strom = "anderer"
	case q.fehler == "wechselt den Abschnitt":
		o.Abschnitt = "1"
	case q.fehler == "ändert einen Wert":
		kanaele[0][len(kanaele[0])-1] += 1.0 / 32_768
	case q.fehler == "ändert den zweiten Kanal" && len(kanaele) == 2:
		kanaele[1][0] += 1.0 / 32_768
	}
}

func (q *quellattrappe) amEnde() (audio.Lesung, error) {
	wiederholt := q.beendet
	q.beendet = true
	q.enden++

	switch {
	case q.fehler == "Ende nur dreimal" && q.enden > 3:
		return audio.Lesung{}, errors.New("EOF")
	case q.fehler == "leere Lesung am Ende":
		return audio.Lesung{}, nil
	case q.fehler == "Fehler am Ende":
		return audio.Lesung{}, errors.New("EOF")
	case q.fehler == "Ende nur einmal" && wiederholt:
		return audio.Lesung{}, errors.New("EOF")
	case q.fehler == "leere Quelle scheitert" && q.gelesen == 0:
		return audio.Lesung{}, errors.New("leer")
	}

	return audio.Lesung{Ende: true}, nil
}

// TestQuellverstoesse verlangt je eingebautem Verstoß einen Befund zur genannten Zusage.
func TestQuellverstoesse(t *testing.T) {
	for zusage, verstoesse := range map[string][]string{
		"Inhalt": {
			"öffnet nicht", "falsche Rate im Profil", "falsche Kanalzahl im Profil", "Länge ändert sich", "Ort ohne Strom",
			"Rate des Orts weicht ab", "Ort wandert", "scheitert im Lesen", "verliert den letzten Frame",
			"liefert einen Kanal", "wiederholt den ersten Block", "Block und Ende zugleich", "vertauscht Kanäle",
			"verschiebt Blöcke", "wechselt den Strom", "wechselt den Abschnitt", "ändert einen Wert",
			"leere Lesung am Ende", "Fehler am Ende", "Ende nur einmal", "Ende nur dreimal",
			"leere Quelle scheitert", "wechselt Kanalbezeichnungen", "ändert den zweiten Kanal",
		},
		"Lücken": {
			"Länge ohne Lücken", "verschweigt Lücken", "Lücke zu kurz", "Lücke am falschen Ort",
			"Lücke in anderem Abschnitt", "Lücke und Ende zugleich",
		},
		"Unabhängigkeit": {"teilt Position", "teilt Puffer"},
		"Ablehnung": {
			"nimmt jeden Verweis", "falscher Fehler beim Öffnen", "Quelle trotz Ablehnung", "bleibt nach Ablehnung offen",
			"vertauscht die Ablehnungen",
		},
		"Lesefehler": {
			"Ende statt Lesefehler", "liest nach Lesefehler weiter", "übergeht den Ausfall", "Ende nach zwei Lesefehlern",
			"bleibt nach Ausfall offen",
		},
		"Freigabe": {
			"gibt nichts frei",
			"liest nach dem Schließen", "Ende nach dem Schließen", "zweites Schließen bricht ab", "zweites Schließen öffnet",
		},
	} {
		for _, fehler := range verstoesse {
			t.Run(fehler, func(t *testing.T) {
				verlange(t, zusage, vertrag.AudioquellenBefunde(quellprobe(quellbau{fehler: fehler, blocklaenge: 1024})))
			})
		}
	}
}

// TestUnvollstaendigeQuellprobe hält, dass eine Probe ohne Störung nicht still besteht.
func TestUnvollstaendigeQuellprobe(t *testing.T) {
	ohneAusfall := quellprobe(quellbau{blocklaenge: 1024})
	neu := ohneAusfall.Neu
	ohneAusfall.Neu = func(inhalt vertrag.Quellinhalt) vertrag.Quellaufbau {
		a := neu(inhalt)
		a.Ausfall = nil

		return a
	}

	verlange(t, "Lesefehler", vertrag.AudioquellenBefunde(ohneAusfall))

	ohneVerweis := quellprobe(quellbau{blocklaenge: 1024})
	ohneVerweis.Ungueltig = nil
	verlange(t, "Ablehnung", vertrag.AudioquellenBefunde(ohneVerweis))

	ohneVerweis.Ungueltig = func() []vertrag.Quellablehnung { return nil }
	verlange(t, "Ablehnung", vertrag.AudioquellenBefunde(ohneVerweis))

	beides := quellprobe(quellbau{blocklaenge: 1024})
	beides.OhneRessourcen = true
	verlange(t, "Freigabe", vertrag.AudioquellenBefunde(beides))

	ohneZaehlung := quellprobe(quellbau{blocklaenge: 1024})
	gezaehlt := ohneZaehlung.Neu
	ohneZaehlung.Neu = func(inhalt vertrag.Quellinhalt) vertrag.Quellaufbau {
		a := gezaehlt(inhalt)
		a.Offen = nil

		return a
	}
	verlange(t, "Freigabe", vertrag.AudioquellenBefunde(ohneZaehlung))
}

// TestZulaessigeQuellen hält, dass Blocklänge, erste Position und fehlende Länge frei sind.
func TestZulaessigeQuellen(t *testing.T) {
	for _, blocklaenge := range []int{1, 1000, 1024, audio.LaengsterBlock} {
		t.Run(strconv.Itoa(blocklaenge), func(t *testing.T) {
			vertrag.PruefeAudioquellen(t, quellprobe(quellbau{blocklaenge: blocklaenge}))
			vertrag.PruefeAudioquellen(t, quellprobe(quellbau{blocklaenge: blocklaenge, start: 480, unbekannt: true}))
		})
	}

	// Mit 16 Bit entspricht das einem Puffer von 1 MiB.
	vertrag.PruefeAudioquellen(t, quellprobe(quellbau{blocklaenge: audio.LaengsterBlock, voraus: 1 << 19}))

	ohne := quellprobe(quellbau{blocklaenge: 1024, fehler: "verschweigt Lücken"})
	ohne.OhneLuecken = true

	if befunde := vertrag.AudioquellenBefunde(ohne); !slices.Equal(befunde, nil) {
		t.Errorf("Format ohne Lücken: %v", befunde)
	}
}
