package planung_test

import (
	"errors"
	"maps"
	"math"
	"reflect"
	"slices"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/services/planung"
)

// messer ist ein planbares Modul. Es liefert alle schritt Frames eine Ausgabe mit einem Wert.
type messer struct {
	modul.Modul

	kennung         string
	abhaengigkeiten []string
}

func (m messer) Profil() modul.Profil {
	return modul.Profil{
		Kennung: m.kennung, Version: "1-" + m.kennung, Abhaengigkeiten: m.abhaengigkeiten,
		Parameter: []modul.Parameter{{Schluessel: "schritt", Vorgabe: 10, Kleinster: 1, Groesster: 100, Ganzzahlig: true}},
		Kanaele:   modul.Bereich{Kleinster: 1, Groesster: 2},
		Raten:     modul.Bereich{Kleinster: 8_000, Groesster: 48_000},
	}
}

func (m messer) Planen(eingang modul.Eingang, werte map[string]float64) (modul.Plan, error) {
	wirksam, err := m.Profil().Binde(eingang, werte)
	if err != nil {
		return nil, err
	}

	return messplan{eingang: eingang, werte: wirksam}, nil
}

type messplan struct {
	modul.Plan

	eingang modul.Eingang
	werte   map[string]float64
}

func (p messplan) Angaben() modul.Angaben {
	return modul.Angaben{Eingang: p.eingang, Werte: maps.Clone(p.werte)}
}

func (p messplan) Umfang(frames int64) modul.Umfang {
	anzahl := frames / int64(p.werte["schritt"])

	return modul.Umfang{Ausgaben: anzahl, Werte: anzahl}
}

const (
	reserve  = 4096
	ausgabe  = 256 + 112
	schritt5 = 5
)

func angebot(t *testing.T) *planung.Angebot {
	t.Helper()

	a, err := planung.NeuesAngebot(messer{kennung: "b"}, messer{kennung: "a"},
		messer{kennung: "c", abhaengigkeiten: []string{"a"}})
	if err != nil {
		t.Fatal(err)
	}

	return a
}

// wunsch liefert einen zulässigen Auftrag mit den Modulen in der genannten Reihenfolge.
func wunsch(kennungen ...string) auftrag.Auftrag {
	w := auftrag.Auftrag{
		Quelle:        auftrag.Quellprofil{Eingang: modul.Eingang{Rate: 48_000, Kanaele: 2}, Laenge: 1000},
		Ergebnisplatz: auftrag.OhneGrenze,
	}

	for _, k := range kennungen {
		w.Module = append(w.Module, auftrag.Modulwahl{Kennung: k})
	}

	return w
}

func plane(t *testing.T, w auftrag.Auftrag) auftrag.Plan {
	t.Helper()

	plan, err := angebot(t).Plane(w)
	if err != nil {
		t.Fatal(err)
	}

	return plan
}

// TestBindung hält Module, Versionen, wirksame Werte und die Unabhängigkeit von der Reihenfolge.
func TestBindung(t *testing.T) {
	w := wunsch("b", "a")
	w.Module[0].Werte = map[string]float64{"schritt": schritt5}
	w.Ersetzt = "alt"

	plan := plane(t, w)

	if w.Module[0].Kennung != "b" {
		t.Fatalf("Auswahl des Aufrufers ist umgeordnet: %+v", w.Module)
	}

	// Eine spätere Änderung am Auftrag erreicht den Plan nicht.
	w.Module[0].Werte["schritt"] = 7

	if plan.Quelle != w.Quelle || plan.Ersetzt != "alt" || plan.Hinweis != nil || len(plan.Module) != 2 {
		t.Fatalf("Ist %+v", plan)
	}

	for i, soll := range []struct {
		kennung, version string
		schritt          float64
	}{{"a", "1-a", 10}, {"b", "1-b", schritt5}} {
		ist := plan.Module[i]
		angaben := modul.Angaben{Eingang: w.Quelle.Eingang, Werte: map[string]float64{"schritt": soll.schritt}}

		if ist.Kennung != soll.kennung || ist.Version != soll.version || !reflect.DeepEqual(ist.Plan.Angaben(), angaben) {
			t.Errorf("Soll %+v, Ist %+v mit %+v", soll, ist, ist.Plan.Angaben())
		}
	}

	slices.Reverse(w.Module)
	w.Module[1].Werte["schritt"] = schritt5

	if anders := plane(t, w); !reflect.DeepEqual(plan, anders) {
		t.Errorf("andere Reihenfolge: Soll %+v, Ist %+v", plan, anders)
	}
}

// TestAblehnung verlangt je Fall SPEC-011 mit Modul und Schlüssel und keinen Plan.
func TestAblehnung(t *testing.T) {
	mit := func(aendere func(*auftrag.Auftrag), kennungen ...string) auftrag.Auftrag {
		w := wunsch(kennungen...)
		aendere(&w)

		return w
	}
	wert := func(schluessel string, zahl float64) func(*auftrag.Auftrag) {
		return func(w *auftrag.Auftrag) { w.Module[0].Werte = map[string]float64{schluessel: zahl} }
	}

	for name, fall := range map[string]struct {
		wunsch            auftrag.Auftrag
		modul, schluessel string
	}{
		"ohne Modul":           {wunsch(), "", "modules"},
		"unbekanntes Modul":    {wunsch("a", "x"), "x", "modules"},
		"leere Kennung":        {wunsch(""), "", "modules"},
		"andere Schreibweise":  {wunsch("A"), "A", "modules"},
		"doppelt":              {wunsch("a", "a"), "a", "modules"},
		"doppelt nach anderem": {wunsch("a", "b", "a"), "a", "modules"},
		"Abhängigkeit":         {wunsch("c", "a"), "c", "dependencies"},
		"Wert zu groß":         {mit(wert("schritt", 101), "a"), "a", "schritt"},
		"Wert keine Zahl":      {mit(wert("schritt", math.NaN()), "a"), "a", "schritt"},
		"unbekannter Eintrag":  {mit(wert("fremd", 1), "b"), "b", "fremd"},
		"Rate zu hoch":         {mit(func(w *auftrag.Auftrag) { w.Quelle.Eingang.Rate = 48_001 }, "a"), "a", "rate_hz"},
		"zu viele Kanäle":      {mit(func(w *auftrag.Auftrag) { w.Quelle.Eingang.Kanaele = 3 }, "a"), "a", "channels"},
		"negative Länge":       {mit(func(w *auftrag.Auftrag) { w.Quelle.Laenge = -2 }, "a"), "", "frame_count"},
		"negativer Platz":      {mit(func(w *auftrag.Auftrag) { w.Ergebnisplatz = -2 }, "a"), "", "result_store_bytes"},
	} {
		t.Run(name, func(t *testing.T) {
			plan, err := angebot(t).Plane(fall.wunsch)

			var f modul.Konfigurationsfehler
			if !errors.As(err, &f) || f.Modul != fall.modul || f.Schluessel != fall.schluessel || f.Grund == "" {
				t.Errorf("Soll Konfigurationsfehler zu %q, %s, Ist %v", fall.modul, fall.schluessel, err)
			}

			if !reflect.DeepEqual(plan, auftrag.Plan{}) {
				t.Errorf("Plan trotz Ablehnung: %+v", plan)
			}
		})
	}
}

// TestPlatzhinweis hält die Grenze auf das Byte. Modul a liefert alle 10 Frames eine Ausgabe.
func TestPlatzhinweis(t *testing.T) {
	const ganz = -1

	for name, fall := range map[string]struct {
		module        []string
		laenge, platz int64
		// reicht ist ganz, wenn kein Hinweis entsteht.
		reicht int64
	}{
		"genau passend":         {[]string{"a"}, 1000, reserve + 100*ausgabe, ganz},
		"ein Byte zu wenig":     {[]string{"a"}, 1000, reserve + 100*ausgabe - 1, 999},
		"halb":                  {[]string{"a"}, 1000, reserve + 50*ausgabe, 509},
		"zwei Module zusammen":  {[]string{"a", "b"}, 1000, reserve + 100*ausgabe, 509},
		"nur der Abschluss":     {[]string{"a"}, 1000, reserve, 9},
		"nicht einmal der":      {[]string{"a"}, 1000, reserve - 1, 0},
		"leere Quelle passt":    {[]string{"a"}, 0, reserve, ganz},
		"leere Quelle zu groß":  {[]string{"a"}, 0, reserve - 1, 0},
		"ein Frame":             {[]string{"a"}, 1, reserve, ganz},
		"größte Länge":          {[]string{"a"}, math.MaxInt64, reserve + 50*ausgabe, 509},
		"größter Platz":         {[]string{"a", "b"}, math.MaxInt64, 1 << 60, (1<<60-reserve)/(2*ausgabe)*10 + 9},
		"unbekannte Länge":      {[]string{"a"}, auftrag.UnbekannteLaenge, 0, ganz},
		"ohne Grenze":           {[]string{"a"}, math.MaxInt64, auftrag.OhneGrenze, ganz},
		"kein Platz angegeben":  {[]string{"a"}, 1000, 0, 0},
		"Länge knapp über halb": {[]string{"a"}, 510, reserve + 50*ausgabe, 509},
		"Länge knapp darunter":  {[]string{"a"}, 509, reserve + 50*ausgabe, ganz},
	} {
		t.Run(name, func(t *testing.T) {
			w := wunsch(fall.module...)
			w.Quelle.Laenge, w.Ergebnisplatz = fall.laenge, fall.platz

			switch hinweis := plane(t, w).Hinweis; {
			case hinweis == nil && fall.reicht != ganz:
				t.Errorf("Soll Hinweis bis %d, Ist keiner", fall.reicht)
			case hinweis != nil && hinweis.Reicht != fall.reicht:
				t.Errorf("Soll %d, Ist %d", fall.reicht, hinweis.Reicht)
			}
		})
	}
}

func TestFehlertexte(t *testing.T) {
	for _, fall := range []struct {
		soll   string
		wunsch auftrag.Auftrag
	}{
		{"modules: kein Modul gewählt", wunsch()},
		{"Modul x, modules: unbekanntes Modul", wunsch("x")},
		{"Modul a, modules: mehrfach gewählt", wunsch("a", "a")},
		{"Modul c, dependencies: Vorleistung wird nicht unterstützt: a", wunsch("c")},
	} {
		if _, err := angebot(t).Plane(fall.wunsch); err == nil || err.Error() != fall.soll {
			t.Errorf("Soll %q, Ist %v", fall.soll, err)
		}
	}
}
