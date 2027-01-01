package vertrag_test

import (
	"slices"
	"strings"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driven/vertrag"
)

// attrappe ist ein Ergebnisziel mit einer gemeinsamen Liste für alle Aufträge. Fehler nennt den
// eingebauten Verstoß, leer heißt keiner.
type attrappe struct {
	fehler      string
	auftraege   []string
	liste       []ergebnis.Datensatz
	beendet     map[string]bool
	ausgefallen map[string]bool
	gestaut     bool
}

func aufbau(fehler string) func(auftraege ...string) vertrag.Ergebnisaufbau {
	return func(auftraege ...string) vertrag.Ergebnisaufbau {
		a := &attrappe{fehler: fehler, auftraege: auftraege, beendet: map[string]bool{}, ausgefallen: map[string]bool{}}

		return vertrag.Ergebnisaufbau{
			Ziel: a, Leser: a, Anlage: a,
			Rueckstau: func() { a.gestaut = true },
			Ausfall: func(auftrag string) {
				a.ausgefallen[auftrag] = true

				if fehler == "fällt für alle aus" || fehler == "fällt für andere kurz aus" {
					for _, jeder := range auftraege {
						a.ausgefallen[jeder] = true
					}
				}

				if fehler == "verliert Stand beim Ausfall" {
					a.liste = slices.DeleteFunc(a.liste, func(d ergebnis.Datensatz) bool { return d.Auftrag == auftrag })
				}
			},
		}
	}
}

func (a *attrappe) Eroeffne(auftrag, ersetzt string) error {
	if ersetzt != "" && !slices.Contains(a.auftraege, auftrag) {
		return a.ersetze(auftrag, ersetzt)
	}

	if slices.Contains(a.auftraege, auftrag) {
		if a.fehler == "entfernt trotz Ablehnung" {
			a.entferne(ersetzt)
		}

		switch a.fehler {
		case "leert beim Anlegen":
			a.liste = slices.DeleteFunc(a.liste, func(d ergebnis.Datensatz) bool { return d.Auftrag == auftrag })
		case "legt doppelt an":
			return nil
		case "legt Abgeschlossenes neu an":
			if a.beendet[auftrag] {
				return nil
			}
		case "falscher Fehler beim Anlegen":
			return ergebnis.Grenzfehler{}
		}

		return ergebnis.Ausgabefehler{Grund: "Stand besteht"}
	}

	if a.fehler == "legt nichts Neues an" {
		return ergebnis.Ausgabefehler{Grund: "geht nicht"}
	}

	if a.fehler != "meldet Anlage ohne Stand" {
		a.auftraege = append(a.auftraege, auftrag)
	}

	return nil
}

func (a *attrappe) ersetze(auftrag, ersetzt string) error {
	if !slices.Contains(a.auftraege, ersetzt) && a.fehler != "ersetzt Unbekanntes" {
		if a.fehler == "legt trotz Ablehnung an" {
			a.auftraege = append(a.auftraege, auftrag)
		}

		return ergebnis.Ausgabefehler{Grund: "kein Stand"}
	}

	switch a.fehler {
	case "ersetzt nie":
		return ergebnis.Ausgabefehler{Grund: "geht nicht"}
	case "behält Ersetztes":
	case "ersetzt alle":
		for _, jeder := range slices.Clone(a.auftraege) {
			a.entferne(jeder)
		}
	default:
		a.entferne(ersetzt)
	}

	if a.fehler != "ersetzt ohne neuen Stand" {
		a.auftraege = append(a.auftraege, auftrag)
	}

	return nil
}

func (a *attrappe) entferne(auftrag string) {
	a.auftraege = slices.DeleteFunc(a.auftraege, func(jeder string) bool { return jeder == auftrag })
	a.liste = slices.DeleteFunc(slices.Clone(a.liste), func(d ergebnis.Datensatz) bool { return d.Auftrag == auftrag })
	a.beendet[auftrag] = false
	a.ausgefallen[auftrag] = a.fehler != "nimmt zu Ersetztem"
}

func (a *attrappe) Veroeffentliche(d ergebnis.Datensatz) error {
	abschluss := d.Art == ergebnis.ArtAbschluss

	if a.fehler == "bricht ab" {
		panic("Fehler im Ziel")
	}

	if a.ausgefallen[d.Auftrag] && (!abschluss || a.fehler != "schließt trotz Ausfall") {
		return a.ausfall(d)
	}

	if a.beendet[d.Auftrag] && !a.nimmtNachAbschluss(abschluss) {
		if a.fehler == "falscher Fehler nach Abschluss" {
			return ergebnis.Ausgabefehler{Grund: "zu"}
		}

		return modul.Zustandsfehler{Aufruf: "Veröffentlichen"}
	}

	if a.gestaut && a.fehler != "staut nie" {
		return a.stau(d, abschluss)
	}

	a.beendet[d.Auftrag] = abschluss
	a.uebernimm(d)

	return nil
}

func (a *attrappe) nimmtNachAbschluss(abschluss bool) bool {
	return a.fehler == "nimmt nach Abschluss" || a.fehler == "nimmt zweiten Abschluss" && abschluss
}

func (a *attrappe) ausfall(d ergebnis.Datensatz) error {
	switch a.fehler {
	case "meldet Ausfall als Erfolg":
		return nil
	case "erholt sich nach Ausfall":
		a.ausgefallen[d.Auftrag] = false
	case "fällt für andere kurz aus":
		a.ausgefallen[d.Auftrag] = d.Auftrag == a.auftraege[0]
	case "übernimmt beim Ausfall":
		a.uebernimm(d)
	case "falscher Fehler beim Ausfall":
		return ergebnis.Rueckstau{}
	}

	return ergebnis.Ausgabefehler{Grund: "Datenträger voll"}
}

func (a *attrappe) stau(d ergebnis.Datensatz, abschluss bool) error {
	a.gestaut = a.fehler == "staut für immer"

	switch a.fehler {
	case "übernimmt beim Stau":
		a.uebernimm(d)
	case "schließt beim Stau":
		a.beendet[d.Auftrag] = abschluss
	}

	return ergebnis.Rueckstau{}
}

func (a *attrappe) uebernimm(d ergebnis.Datensatz) {
	if a.fehler == "ändert den Datensatz" && len(d.Werte) > 0 {
		d.Werte[0].Name = "anders"
	}

	if a.fehler == "sortiert beim Aufrufer" {
		slices.SortFunc(d.Werte, func(x, y modul.Messwert) int { return strings.Compare(x.Name, y.Name) })
	}

	if a.fehler != "teilt Werte mit dem Aufrufer" {
		d = d.Kopie()
	}

	switch {
	case a.fehler == "verwirft still" && len(a.liste) > 0:
		return
	case a.fehler == "übernimmt doppelt":
		a.liste = append(a.liste, d)
	case a.fehler == "verwirft Abschluss" && d.Art == ergebnis.ArtAbschluss:
		return
	case a.fehler == "vergisst den Grund" && len(d.Werte) > 0:
		d.Werte[1].Grund = ""
	case a.fehler == "vergisst die Art des Abschlusses" && d.Abschluss != ergebnis.OhneAbschluss:
		d.Abschluss = ergebnis.Vollstaendig
	case a.fehler == "ersetzt frühere Revision" && d.Revision > 0:
		a.liste = slices.DeleteFunc(a.liste, func(alt ergebnis.Datensatz) bool {
			return alt.Auftrag == d.Auftrag && alt.Ereignis == d.Ereignis
		})
	}

	if a.verfaelsche(&d) {
		return
	}

	if a.fehler == "neueste zuerst" {
		a.liste = slices.Insert(a.liste, 0, d)

		return
	}

	a.liste = append(a.liste, d)
}

// verfaelsche ändert einzelne Felder oder meldet, dass der Datensatz verloren geht.
func (a *attrappe) verfaelsche(d *ergebnis.Datensatz) bool {
	luecke := d.Art == modul.ArtLuecke

	switch a.fehler {
	case "verwirft Lücken":
		return luecke
	case "Lücke wird Messung":
		if luecke {
			d.Art = modul.ArtMessung
		}
	case "Kanal 0 statt keinem":
		d.Kanal = max(0, d.Kanal)
	case "immer ausgeführt":
		d.Ausfuehrung = ergebnis.Ausgefuehrt
	case "Abschluss ohne Werte":
		if d.Art == ergebnis.ArtAbschluss {
			d.Werte = nil
		}
	case "rundet auf 32 Bit":
		for i, w := range d.Werte {
			d.Werte[i].Zahl = float64(float32(w.Zahl))
		}
	case "hält zwei Revisionen":
		a.liste = slices.DeleteFunc(a.liste, func(alt ergebnis.Datensatz) bool {
			return alt.Auftrag == d.Auftrag && alt.Ereignis == d.Ereignis && alt.Revision < d.Revision-1
		})
	case "sortiert Werte":
		slices.SortFunc(d.Werte, func(x, y modul.Messwert) int { return strings.Compare(x.Name, y.Name) })
	}

	return false
}

func (a *attrappe) zu(auftrag string) []ergebnis.Datensatz {
	var eigene []ergebnis.Datensatz

	for _, d := range a.liste {
		if d.Auftrag == auftrag || a.fehler == "mischt Aufträge" {
			eigene = append(eigene, d)
		}
	}

	return eigene
}

func (a *attrappe) Stand(auftrag string) (ergebnis.Stand, bool) {
	if !slices.Contains(a.auftraege, auftrag) && a.fehler != "kennt jeden Auftrag" {
		return ergebnis.Stand{}, false
	}

	eigene, gelesen := a.zu(auftrag), false
	if len(eigene) == 0 && a.fehler == "ohne leeren Stand" {
		return ergebnis.Stand{}, false
	}

	anzahl := len(eigene)
	if a.fehler == "zählt falsch" {
		anzahl++
	}

	stelle := 0
	if a.fehler == "gemeinsame Leseposition" {
		return ergebnis.Stand{Anzahl: anzahl, Datensaetze: func(weiter func(ergebnis.Datensatz) bool) {
			for stelle = 0; stelle < len(eigene); {
				stelle++

				if !weiter(eigene[stelle-1].Kopie()) {
					return
				}
			}
		}}, true
	}

	return ergebnis.Stand{Anzahl: anzahl, Datensaetze: func(weiter func(ergebnis.Datensatz) bool) {
		if a.fehler == "Sicht wächst mit" {
			eigene = a.zu(auftrag)
		}

		if a.fehler == "nur einmal lesbar" && gelesen {
			return
		}

		gelesen = true

		for _, d := range eigene {
			if a.fehler != "teilt Werte mit dem Leser" {
				d = d.Kopie()
			}

			if !weiter(d) {
				return
			}
		}
	}}, true
}

// TestVerstoesse verlangt zu jedem fehlerhaften Ziel einen Befund unter der Zusage, die es bricht.
func TestVerstoesse(t *testing.T) {
	for zusage, verstoesse := range map[string][]string{
		"Anlage": {
			"leert beim Anlegen", "legt doppelt an", "legt Abgeschlossenes neu an", "falscher Fehler beim Anlegen",
			"legt nichts Neues an", "meldet Anlage ohne Stand",
		},
		"Ersetzen": {
			"ersetzt nie", "ersetzt Unbekanntes", "legt trotz Ablehnung an", "entfernt trotz Ablehnung",
			"behält Ersetztes", "ersetzt alle", "ersetzt ohne neuen Stand", "nimmt zu Ersetztem",
		},
		"Bestätigung": {
			"bricht ab", "ändert den Datensatz", "verwirft still", "übernimmt doppelt", "verwirft Abschluss",
			"vergisst den Grund", "vergisst die Art des Abschlusses", "ersetzt frühere Revision", "neueste zuerst",
			"mischt Aufträge", "kennt jeden Auftrag", "ohne leeren Stand", "zählt falsch", "nur einmal lesbar",
			"verwirft Lücken", "Lücke wird Messung", "Kanal 0 statt keinem", "immer ausgeführt", "Abschluss ohne Werte",
			"rundet auf 32 Bit", "hält zwei Revisionen", "sortiert beim Aufrufer",
		},
		"Abschluss": {"nimmt nach Abschluss", "nimmt zweiten Abschluss", "falscher Fehler nach Abschluss"},
		"Rückstau":  {"staut nie", "staut für immer", "übernimmt beim Stau", "schließt beim Stau"},
		"Schreibfehler": {
			"meldet Ausfall als Erfolg", "erholt sich nach Ausfall", "übernimmt beim Ausfall",
			"falscher Fehler beim Ausfall", "fällt für alle aus", "verliert Stand beim Ausfall",
			"schließt trotz Ausfall",
		},
		"Sicht": {
			"teilt Werte mit dem Aufrufer", "teilt Werte mit dem Leser", "Sicht wächst mit", "gemeinsame Leseposition",
		},
	} {
		for _, fehler := range verstoesse {
			t.Run(fehler, func(t *testing.T) {
				verlange(t, zusage, vertrag.ErgebniszielBefunde(vertrag.Ergebnisprobe{Neu: aufbau(fehler)}))
			})
		}
	}
}

func verlange(t *testing.T, zusage string, befunde []string) {
	t.Helper()

	if !slices.ContainsFunc(befunde, func(b string) bool { return strings.HasPrefix(b, zusage+": ") }) {
		t.Errorf("kein Befund unter %q: %q", zusage, befunde)
	}
}

// TestUnvollstaendigeProbe verlangt einen Befund, wenn eine Probe eine Störung weder auslöst noch
// ausnimmt, und wenn sie beides tut.
func TestUnvollstaendigeProbe(t *testing.T) {
	ohne := func(aendere func(*vertrag.Ergebnisaufbau)) func(...string) vertrag.Ergebnisaufbau {
		return func(auftraege ...string) vertrag.Ergebnisaufbau {
			a := aufbau("")(auftraege...)
			aendere(&a)

			return a
		}
	}

	ohneStau := ohne(func(a *vertrag.Ergebnisaufbau) { a.Rueckstau = nil })
	ohneAusfall := ohne(func(a *vertrag.Ergebnisaufbau) { a.Ausfall = nil })
	ohneAnlage := ohne(func(a *vertrag.Ergebnisaufbau) { a.Anlage = nil })

	verlange(t, "Anlage", vertrag.ErgebniszielBefunde(vertrag.Ergebnisprobe{Neu: ohneAnlage}))
	verlange(t, "Anlage", vertrag.ErgebniszielBefunde(vertrag.Ergebnisprobe{Neu: aufbau(""), OhneAnlage: true}))
	verlange(t, "Rückstau", vertrag.ErgebniszielBefunde(vertrag.Ergebnisprobe{Neu: ohneStau}))
	verlange(t, "Rückstau", vertrag.ErgebniszielBefunde(vertrag.Ergebnisprobe{Neu: aufbau(""), OhneRueckstau: true}))
	verlange(t, "Schreibfehler", vertrag.ErgebniszielBefunde(vertrag.Ergebnisprobe{Neu: ohneAusfall}))

	// Ausnahmen, die das Ziel nicht braucht.
	verlange(t, "Schreibfehler",
		vertrag.ErgebniszielBefunde(vertrag.Ergebnisprobe{Neu: aufbau(""), OhneStandNachAusfall: true}))
	verlange(t, "Schreibfehler",
		vertrag.ErgebniszielBefunde(vertrag.Ergebnisprobe{Neu: aufbau(""), GemeinsamerAusfall: true}))

	// Ein gemeinsamer Ausfall ist für jeden Auftrag dauerhaft.
	verlange(t, "Schreibfehler", vertrag.ErgebniszielBefunde(
		vertrag.Ergebnisprobe{Neu: aufbau("fällt für andere kurz aus"), GemeinsamerAusfall: true}))

	// ZUSAGE: Ein Ziel, das nie staut oder keinen Stand anlegt, ist mit Angabe der Ausnahme zulässig.
	vertrag.PruefeErgebnisziel(t, vertrag.Ergebnisprobe{Neu: ohneAnlage, OhneAnlage: true})
	vertrag.PruefeErgebnisziel(t, vertrag.Ergebnisprobe{Neu: ohneStau, OhneRueckstau: true})
}

// TestZulaessig hält, dass fehlerfreie Ziele anderer Bauart als die Ablage ohne Befund bleiben.
func TestZulaessig(t *testing.T) {
	vertrag.PruefeErgebnisziel(t, vertrag.Ergebnisprobe{Neu: aufbau("")})
	vertrag.PruefeErgebnisziel(t, vertrag.Ergebnisprobe{Neu: aufbau("sortiert Werte")})
	vertrag.PruefeErgebnisziel(t, vertrag.Ergebnisprobe{Neu: aufbau("fällt für alle aus"), GemeinsamerAusfall: true})
}
