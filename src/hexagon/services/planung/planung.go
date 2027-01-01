package planung

import (
	"cmp"
	"fmt"
	"slices"
	"sort"
	"strings"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driving"
)

var _ driving.Auftragsplanung = (*Angebot)(nil)

// Plane bindet die gewählten Module an das Quellprofil.
//
// GRENZE: Abhängigkeiten zwischen Modulen löst die Planung nicht auf. Ein Modul, das welche nennt, lehnt
// sie ab.
func (a *Angebot) Plane(wunsch auftrag.Auftrag) (auftrag.Plan, error) {
	if wunsch.Quelle.Laenge < 0 && wunsch.Quelle.Laenge != auftrag.UnbekannteLaenge {
		return auftrag.Plan{}, abgelehnt("", auftrag.SchluesselLaenge, "%d Frames sind negativ", wunsch.Quelle.Laenge)
	}

	if wunsch.Ergebnisplatz < 0 && wunsch.Ergebnisplatz != auftrag.OhneGrenze {
		return auftrag.Plan{}, abgelehnt("", auftrag.SchluesselErgebnisplatz, "%d Bytes sind negativ", wunsch.Ergebnisplatz)
	}

	if len(wunsch.Module) == 0 {
		return auftrag.Plan{}, abgelehnt("", auftrag.SchluesselModule, "kein Modul gewählt")
	}

	gewaehlt := slices.Clone(wunsch.Module)
	slices.SortStableFunc(gewaehlt, func(x, y auftrag.Modulwahl) int { return cmp.Compare(x.Kennung, y.Kennung) })

	plan := auftrag.Plan{Quelle: wunsch.Quelle, Ersetzt: wunsch.Ersetzt}

	for i, wahl := range gewaehlt {
		if i > 0 && wahl.Kennung == gewaehlt[i-1].Kennung {
			return auftrag.Plan{}, abgelehnt(wahl.Kennung, auftrag.SchluesselModule, "mehrfach gewählt")
		}

		gebunden, err := a.binde(wunsch.Quelle.Eingang, wahl)
		if err != nil {
			return auftrag.Plan{}, err
		}

		plan.Module = append(plan.Module, gebunden)
	}

	if wunsch.Quelle.Laenge != auftrag.UnbekannteLaenge && wunsch.Ergebnisplatz != auftrag.OhneGrenze {
		plan.Hinweis = platzhinweis(plan.Module, wunsch.Quelle.Laenge, wunsch.Ergebnisplatz)
	}

	return plan, nil
}

func (a *Angebot) binde(eingang modul.Eingang, wahl auftrag.Modulwahl) (auftrag.Modulplan, error) {
	stelle := slices.IndexFunc(a.module, func(m modul.Modul) bool { return m.Profil().Kennung == wahl.Kennung })
	if stelle < 0 {
		return auftrag.Modulplan{}, abgelehnt(wahl.Kennung, auftrag.SchluesselModule, "unbekanntes Modul")
	}

	profil := a.module[stelle].Profil()
	if len(profil.Abhaengigkeiten) > 0 {
		return auftrag.Modulplan{}, abgelehnt(wahl.Kennung, auftrag.SchluesselAbhaengigkeiten,
			"Vorleistung wird nicht unterstützt: %s", strings.Join(profil.Abhaengigkeiten, ", "))
	}

	plan, err := a.module[stelle].Planen(eingang, wahl.Werte)
	if err != nil {
		return auftrag.Modulplan{}, err
	}

	return auftrag.Modulplan{Kennung: profil.Kennung, Version: profil.Version, Plan: plan}, nil
}

// platzhinweis sucht die größte Länge, deren Ergebnisse samt Abschluss in den Platz passen. Passt die
// ganze Länge, liefert es nichts.
//
// KOPPLUNG: Die Suche setzt voraus, dass modul.Plan.Umfang mit der Länge nicht kleiner wird.
func platzhinweis(module []auftrag.Modulplan, laenge, platz int64) *auftrag.Platzhinweis {
	passt := func(frames int64) bool {
		bedarf := int64(ergebnis.Abschlussreserve)
		for _, m := range module {
			bedarf += ergebnis.GroesseUmfang(m.Plan.Umfang(frames))
		}

		return bedarf <= platz
	}

	// Verdoppeln hält den Bedarf nahe am Platz. Auch bei der größten angegebenen Länge läuft er so nicht
	// über.
	oben := min(1, laenge)
	for oben < laenge && passt(oben) {
		oben += min(oben, laenge-oben)
	}

	if passt(oben) {
		return nil
	}

	erste := sort.Search(int(oben), func(frames int) bool { return !passt(int64(frames)) })

	return &auftrag.Platzhinweis{Reicht: int64(max(0, erste-1))}
}

func abgelehnt(kennung, schluessel, form string, werte ...any) error {
	return modul.Konfigurationsfehler{Modul: kennung, Schluessel: schluessel, Grund: fmt.Sprintf(form, werte...)}
}
