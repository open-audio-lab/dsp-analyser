// Package planung enthält das Angebot an Modulen, aus dem Aufträge entstehen (ARC-003). Es gehört
// nicht zur öffentlichen API (ADR-0001).
package planung

import (
	"cmp"
	"errors"
	"fmt"
	"slices"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driving"
)

var _ driving.Profilabfrage = (*Angebot)(nil)

// Angebot sind die registrierten Module nach SPEC-033, geordnet nach Kennung.
type Angebot struct {
	module []modul.Modul
}

// NeuesAngebot registriert die Module. Jede Kennung ist vorhanden und eindeutig.
func NeuesAngebot(module ...modul.Modul) (*Angebot, error) {
	geordnet := slices.Clone(module)
	slices.SortStableFunc(geordnet, func(a, b modul.Modul) int {
		return cmp.Compare(a.Profil().Kennung, b.Profil().Kennung)
	})

	for i, m := range geordnet {
		kennung := m.Profil().Kennung

		if kennung == "" {
			return nil, errors.New("ohne Kennung registriertes Modul")
		}

		if i > 0 && kennung == geordnet[i-1].Profil().Kennung {
			return nil, fmt.Errorf("doppelt registriertes Modul %s", kennung)
		}
	}

	return &Angebot{module: geordnet}, nil
}

// Profile liefert die Profile der Module in fester Reihenfolge.
func (a *Angebot) Profile() []modul.Profil {
	profile := make([]modul.Profil, len(a.module))
	for i, m := range a.module {
		profile[i] = m.Profil()
	}

	return profile
}
