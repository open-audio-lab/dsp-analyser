package speicher_test

import (
	"errors"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/open-audio-lab/dsp-analyser/src/adapters/driven/speicher"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/ports/driven/vertrag"
)

// Größen nach SPEC-067, hier ausgeschrieben.
const (
	reserve          = 4096
	groesseAbschluss = 256
	groesseMessung   = 592
)

func TestVertrag(t *testing.T) {
	vertrag.PruefeErgebnisziel(t, vertrag.Ergebnisprobe{
		Neu: func(auftraege ...string) vertrag.Ergebnisaufbau {
			a := speicher.NeueAblage(speicher.Sitzungsgrenze)

			for _, auftrag := range auftraege {
				eroeffne(t, a, auftrag)
			}

			return vertrag.Ergebnisaufbau{Ziel: a, Leser: a, Anlage: a, Ausfall: a.Entferne}
		},
		OhneRueckstau:        true,
		OhneStandNachAusfall: true,
	})
}

func TestSitzungsgrenze(t *testing.T) {
	if speicher.Sitzungsgrenze != 67_108_864 {
		t.Errorf("Ist %d", speicher.Sitzungsgrenze)
	}
}

// messung hat die Form einer Pegelmessung mit drei Werten.
func messung(auftrag string, nummer int) ergebnis.Datensatz {
	return ergebnis.Datensatz{
		Auftrag: auftrag, Modul: "level", Ereignis: strconv.Itoa(nummer) + ":0", Art: modul.ArtMessung,
		Abschnitt: "0", Start: int64(nummer) * 1024, Ende: int64(nummer+1) * 1024, Rate: 48_000,
		Ausfuehrung: ergebnis.Ausgefuehrt, Endgueltig: true,
		Werte: []modul.Messwert{
			modul.Gueltig("rms", "FS", 0.5), modul.Gueltig("peak", "FS", 0.5), modul.Gueltig("rms_level", "dBFS", -6),
		},
	}
}

func abschluss(auftrag string) ergebnis.Datensatz {
	return ergebnis.Datensatz{Auftrag: auftrag, Art: ergebnis.ArtAbschluss, Abschluss: ergebnis.Unvollstaendig}
}

func eroeffne(t *testing.T, a *speicher.Ablage, auftrag string) {
	t.Helper()

	if err := a.Eroeffne(auftrag, ""); err != nil {
		t.Fatal(err)
	}
}

func uebernimm(t *testing.T, a *speicher.Ablage, datensaetze ...ergebnis.Datensatz) {
	t.Helper()

	for _, d := range datensaetze {
		if err := a.Veroeffentliche(d); err != nil {
			t.Fatalf("%s: %v", d.Ereignis, err)
		}
	}
}

func verlangeGrenze(t *testing.T, err error, soll ergebnis.Grenzfehler) {
	t.Helper()

	if ist := new(ergebnis.Grenzfehler); !errors.As(err, ist) || *ist != soll {
		t.Errorf("Soll %+v, Ist %v", soll, err)
	}
}

func verlangeAnzahl(t *testing.T, a *speicher.Ablage, auftrag string, soll int) {
	t.Helper()

	stand, vorhanden := a.Stand(auftrag)
	gelesen := 0

	if vorhanden {
		for range stand.Datensaetze {
			gelesen++
		}
	}

	if !vorhanden || stand.Anzahl != soll || gelesen != soll {
		t.Errorf("Auftrag %s: Soll %d, Ist %d, gelesen %d", auftrag, soll, stand.Anzahl, gelesen)
	}
}

// TestGrenze füllt die Ablage genau und mit einem Byte zu wenig. Der Abschluss passt in beiden Fällen.
func TestGrenze(t *testing.T) {
	const genau = reserve + 2*groesseMessung

	t.Run("genau", func(t *testing.T) {
		a := speicher.NeueAblage(genau)
		eroeffne(t, a, "x")
		uebernimm(t, a, messung("x", 0), messung("x", 1))

		verlangeGrenze(t, a.Veroeffentliche(messung("x", 2)),
			ergebnis.Grenzfehler{Bedarf: groesseMessung, Frei: 0, Grenze: genau})
		verlangeAnzahl(t, a, "x", 2)
		uebernimm(t, a, abschluss("x"))
		verlangeAnzahl(t, a, "x", 3)
	})

	t.Run("ein Byte zu wenig", func(t *testing.T) {
		a := speicher.NeueAblage(genau - 1)
		eroeffne(t, a, "x")
		uebernimm(t, a, messung("x", 0))

		verlangeGrenze(t, a.Veroeffentliche(messung("x", 1)),
			ergebnis.Grenzfehler{Bedarf: groesseMessung, Frei: groesseMessung - 1, Grenze: genau - 1})

		// Auch ein kleinerer Datensatz, für den der Platz reicht, wird abgelehnt.
		klein := messung("x", 2)
		klein.Werte = nil
		verlangeGrenze(t, a.Veroeffentliche(klein),
			ergebnis.Grenzfehler{Bedarf: 256, Frei: groesseMessung - 1, Grenze: genau - 1})
		verlangeAnzahl(t, a, "x", 1)
		uebernimm(t, a, abschluss("x"))
		verlangeAnzahl(t, a, "x", 2)
	})
}

// TestGemeinsameGrenze hält, dass laufender und letzter Stand zusammen zählen und Entferne den Platz
// vollständig zurückgibt. Der beendete Stand zählt mit seinem Abschluss, nicht mehr mit der Reserve.
func TestGemeinsameGrenze(t *testing.T) {
	const grenze = reserve + groesseAbschluss + 3*groesseMessung

	a := speicher.NeueAblage(grenze)
	eroeffne(t, a, "alt")
	uebernimm(t, a, messung("alt", 0), messung("alt", 1), abschluss("alt"))

	eroeffne(t, a, "neu")
	uebernimm(t, a, messung("neu", 0))
	verlangeGrenze(t, a.Veroeffentliche(messung("neu", 1)),
		ergebnis.Grenzfehler{Bedarf: groesseMessung, Frei: 0, Grenze: grenze})
	verlangeGrenze(t, a.Eroeffne("dritter", ""), ergebnis.Grenzfehler{Bedarf: reserve, Frei: 0, Grenze: grenze})

	if _, vorhanden := a.Stand("dritter"); vorhanden {
		t.Error("abgelehnter Stand besteht")
	}

	uebernimm(t, a, abschluss("neu"))
	verlangeAnzahl(t, a, "alt", 3)

	a.Entferne("alt")
	a.Entferne("alt")
	a.Entferne("neu")

	if _, vorhanden := a.Stand("alt"); vorhanden {
		t.Error("entfernter Stand besteht")
	}

	// Danach passt wieder genau so viel wie in eine leere Ablage.
	eroeffne(t, a, "neu")
	uebernimm(t, a, messung("neu", 0), messung("neu", 1), messung("neu", 2))
	verlangeGrenze(t, a.Veroeffentliche(messung("neu", 3)),
		ergebnis.Grenzfehler{Bedarf: groesseMessung, Frei: groesseAbschluss, Grenze: grenze})
}

// TestErsetzenInVollerAblage hält, dass der Platz des ersetzten Stands dem neuen ganz zur Verfügung steht.
// Reicht er trotzdem nicht, bleibt der alte Stand.
func TestErsetzenInVollerAblage(t *testing.T) {
	const grenze = reserve + 3*groesseMessung

	a := speicher.NeueAblage(grenze)
	eroeffne(t, a, "alt")
	uebernimm(t, a, messung("alt", 0), messung("alt", 1), messung("alt", 2), abschluss("alt"))

	verlangeGrenze(t, a.Eroeffne("neu", ""),
		ergebnis.Grenzfehler{Bedarf: reserve, Frei: reserve - groesseAbschluss, Grenze: grenze})

	if err := a.Eroeffne("neu", "alt"); err != nil {
		t.Fatal(err)
	}

	uebernimm(t, a, messung("neu", 0), messung("neu", 1), messung("neu", 2))
	verlangeGrenze(t, a.Veroeffentliche(messung("neu", 3)),
		ergebnis.Grenzfehler{Bedarf: groesseMessung, Frei: 0, Grenze: grenze})
	uebernimm(t, a, abschluss("neu"))

	// Zwei beendete Stände füllen die Ablage. Der Platz des kleineren reicht nicht für einen neuen.
	eng := speicher.NeueAblage(reserve + groesseAbschluss)
	eroeffne(t, eng, "klein")
	uebernimm(t, eng, abschluss("klein"))
	eroeffne(t, eng, "gross")
	verlangeGrenze(t, eng.Eroeffne("neu", "klein"),
		ergebnis.Grenzfehler{Bedarf: reserve, Frei: groesseAbschluss, Grenze: reserve + groesseAbschluss})
	verlangeAnzahl(t, eng, "klein", 1)
}

// TestAbschlussMitWerten hält, dass nur der Teil eines Abschlusses, der über den reservierten Platz
// hinausgeht, freien Platz braucht. Nach der Ablehnung passt noch ein kleinerer Abschluss.
func TestAbschlussMitWerten(t *testing.T) {
	mit := func(werte int) ergebnis.Datensatz {
		d := abschluss("x")
		d.Werte = slices.Repeat([]modul.Messwert{modul.Gueltig("n", "1", 1)}, werte)

		return d
	}

	// 34 Werte zählen mit dem Datensatz 4064 Byte, 35 Werte 4176 Byte.
	knapp := speicher.NeueAblage(reserve + 79)
	eroeffne(t, knapp, "x")
	verlangeGrenze(t, knapp.Veroeffentliche(mit(35)), ergebnis.Grenzfehler{Bedarf: 80, Frei: 79, Grenze: 4175})
	uebernimm(t, knapp, mit(34))

	// 38 Werte brauchen 416 Byte über der Reserve. Auch eine Messung, die in die freien 300 Byte passt,
	// wird danach abgelehnt.
	danach := speicher.NeueAblage(reserve + 300)
	eroeffne(t, danach, "x")
	verlangeGrenze(t, danach.Veroeffentliche(mit(38)), ergebnis.Grenzfehler{Bedarf: 416, Frei: 300, Grenze: 4396})

	klein := messung("x", 0)
	klein.Werte = nil
	verlangeGrenze(t, danach.Veroeffentliche(klein), ergebnis.Grenzfehler{Bedarf: 256, Frei: 300, Grenze: 4396})

	genau := speicher.NeueAblage(reserve + 80)
	eroeffne(t, genau, "x")
	uebernimm(t, genau, mit(35))

	voll := speicher.NeueAblage(reserve)
	eroeffne(t, voll, "x")
	uebernimm(t, voll, mit(34))
}

func TestEroeffneZweimal(t *testing.T) {
	a := speicher.NeueAblage(speicher.Sitzungsgrenze)
	eroeffne(t, a, "x")
	uebernimm(t, a, messung("x", 0))

	if err := a.Eroeffne("x", ""); !errors.As(err, new(ergebnis.Ausgabefehler)) {
		t.Errorf("Ist %v", err)
	}

	verlangeAnzahl(t, a, "x", 1)
}

// TestGleichzeitig liest, während zwei Aufträge wachsen. Jede Sicht ist ein lückenloser Anfang des
// Laufs.
func TestGleichzeitig(t *testing.T) {
	const anzahl = 2_000

	a := speicher.NeueAblage(speicher.Sitzungsgrenze)
	eroeffne(t, a, "x")
	eroeffne(t, a, "y")

	var gruppe sync.WaitGroup

	for _, auftrag := range []string{"x", "y"} {
		gruppe.Go(func() {
			for i := range anzahl {
				if err := a.Veroeffentliche(messung(auftrag, i)); err != nil {
					t.Error(err)
				}
			}
		})
		gruppe.Go(func() {
			for gelesen := 0; gelesen < anzahl; {
				stand, _ := a.Stand(auftrag)
				if stand.Anzahl < gelesen {
					t.Errorf("Anzahl fällt von %d auf %d", gelesen, stand.Anzahl)

					return
				}

				gelesen = 0

				for d := range stand.Datensaetze {
					if d.Auftrag != auftrag || d.Start != int64(gelesen)*1024 {
						t.Errorf("Datensatz %d: %+v", gelesen, d)

						return
					}

					gelesen++
				}

				if gelesen != stand.Anzahl {
					t.Errorf("%d genannt, %d gelesen", stand.Anzahl, gelesen)

					return
				}

				runtime.Gosched()
			}
		})
	}

	gruppe.Wait()
}

// TestGleichzeitigeAuftraege legt Stände an, liest und entfernt sie in vielen Goroutinen. Danach ist die
// Belegung auf das Byte genau die der verbliebenen Messungen.
//
// GRENZE: Eine fehlende Sperre fällt auf, weil Zugriffe sich überschneiden. Sicher ist das nur mit einer
// Prüfung auf Datenrennen, die kein Target enthält.
func TestGleichzeitigeAuftraege(t *testing.T) {
	const (
		goroutinen = 16
		runden     = 3_000
		grenze     = goroutinen * (2*reserve + 4*groesseMessung)
	)

	a := speicher.NeueAblage(grenze)

	var gruppe sync.WaitGroup

	for g := range goroutinen {
		gruppe.Go(func() {
			bleibt, geht := strconv.Itoa(g)+" bleibt", strconv.Itoa(g)+" geht"
			if err := a.Eroeffne(bleibt, ""); err != nil {
				t.Error(err)
			}

			for i := range runden {
				if err := a.Eroeffne(geht, ""); err != nil {
					t.Error(err)
				}

				if err := a.Veroeffentliche(messung(geht, i)); err != nil {
					t.Error(err)
				}

				if stand, vorhanden := a.Stand(geht); !vorhanden || stand.Anzahl != 1 {
					t.Errorf("Runde %d: Stand %v mit %d Datensätzen", i, vorhanden, stand.Anzahl)
				}

				a.Entferne(geht)
			}

			if err := a.Veroeffentliche(messung(bleibt, 0)); err != nil {
				t.Error(err)
			}
		})
	}

	gruppe.Wait()

	frei := int64(grenze - goroutinen*(reserve+groesseMessung))
	gross := messung("0 bleibt", 1)
	gross.Werte = slices.Repeat(gross.Werte, 1_000)
	verlangeGrenze(t, a.Veroeffentliche(gross), ergebnis.Grenzfehler{Bedarf: 256 + 3_000*112, Frei: frei, Grenze: grenze})
}

// TestSpeicherbedarf hält den belegten Arbeitsspeicher einer vollen Ablage unter der gezählten Größe.
// Eigene Kennungen je Datensatz entsprechen dem Lauf eines Moduls.
func TestSpeicherbedarf(t *testing.T) {
	a := speicher.NeueAblage(speicher.Sitzungsgrenze)
	eroeffne(t, a, "x")

	vorher := belegt()
	anzahl := 0

	for ; ; anzahl++ {
		if a.Veroeffentliche(messung("x", anzahl)) != nil {
			break
		}
	}

	bedarf := belegt() - vorher

	runtime.KeepAlive(a)
	t.Logf("%d Messungen, %d Bytes belegt", anzahl, bedarf)

	if anzahl != 113_352 {
		t.Errorf("Soll 113352 Messungen nach SPEC-067, Ist %d", anzahl)
	}

	if bedarf > speicher.Sitzungsgrenze {
		t.Errorf("%d Bytes belegt, gezählt sind höchstens %d", bedarf, speicher.Sitzungsgrenze)
	}
}

func belegt() int64 {
	runtime.GC()

	var m runtime.MemStats

	runtime.ReadMemStats(&m)

	return int64(m.HeapAlloc)
}

func TestFehlertexte(t *testing.T) {
	a := speicher.NeueAblage(300)

	for teil, err := range map[string]error{
		"kein Ergebnisstand zu Auftrag fehlt": a.Veroeffentliche(messung("fehlt", 0)),
		"1000 Bytes nötig, 2 von 3 frei":      ergebnis.Grenzfehler{Bedarf: 1000, Frei: 2, Grenze: 3},
	} {
		if err == nil || !strings.Contains(err.Error(), teil) {
			t.Errorf("Soll %q, Ist %v", teil, err)
		}
	}
}
