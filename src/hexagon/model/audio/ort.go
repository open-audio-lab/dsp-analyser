package audio

import "math"

// Grenzen nach LH-FA-27. Für die kürzeste Länge gilt SPEC-046: Ein Restblock darf einen Frame haben.
const (
	KleinsteRate   = 8_000
	GroessteRate   = 192_000
	MeisteKanaele  = 8
	LaengsterBlock = 8192
)

// groesstePosition hält jede Umrechnung in Zeitbezug.Quellframe im Bereich von int64. Bei 192 kHz
// sind das über 10 000 Jahre.
const groesstePosition = 1 << 56

// Ort nennt Strom, Abschnitt und Position in Frames der Rate in Hz (SPEC-002).
type Ort struct {
	Strom     string
	Abschnitt string
	Start     int64
	Rate      int
}

// PruefeOrt hält Kennungen, Rate und das Intervall ab Start mit der Dauer in Frames gegen die Grenzen.
func PruefeOrt(o Ort, dauer int64) error {
	switch {
	case o.Strom == "":
		return ungueltig("Stromkennung fehlt")
	case o.Abschnitt == "":
		return ungueltig("Abschnittskennung fehlt")
	case !zulaessigeRate(o.Rate):
		return ungueltig("Rate %d Hz liegt nicht in %d bis %d Hz", o.Rate, KleinsteRate, GroessteRate)
	case o.Start < 0 || o.Start > groesstePosition || dauer > groesstePosition-o.Start:
		return ungueltig("Position %d mit %d Frames liegt nicht in 0 bis %d", o.Start, dauer, int64(groesstePosition))
	default:
		return nil
	}
}

func zulaessigeRate(rate int) bool { return rate >= KleinsteRate && rate <= GroessteRate }

// Zeitbezug bildet Frames eines Abschnitts auf Frames der Originalaufnahme ab (SPEC-002).
type Zeitbezug struct {
	// Ursprung ist der Quellframe zum Beginn des Abschnitts.
	Ursprung int64
	// Quellrate ist die Rate der Originalaufnahme in Hz.
	Quellrate int
	// Laufzeit ist die Verzögerung des Abschnitts gegenüber der Quelle in ganzen Frames des Abschnitts.
	Laufzeit int64
	// Laufzeitrest ergänzt Laufzeit um einen Bruchteil in [0,1).
	Laufzeitrest float64
}

func (z Zeitbezug) pruefe() error {
	switch {
	case !zulaessigeRate(z.Quellrate):
		return ungueltig("Quellrate %d Hz liegt nicht in %d bis %d Hz", z.Quellrate, KleinsteRate, GroessteRate)
	case z.Ursprung < 0 || z.Ursprung > groesstePosition:
		return ungueltig("Ursprung %d liegt nicht in 0 bis %d", z.Ursprung, int64(groesstePosition))
	case z.Laufzeit < 0 || z.Laufzeit > groesstePosition:
		return ungueltig("Laufzeit %d liegt nicht in 0 bis %d", z.Laufzeit, int64(groesstePosition))
	case !(z.Laufzeitrest >= 0 && z.Laufzeitrest < 1):
		return ungueltig("Laufzeitrest %v liegt nicht in [0,1)", z.Laufzeitrest)
	default:
		return nil
	}
}

// Quellframe liefert zu einem Frame des Abschnitts mit der Rate den ganzen Quellframe und den Anteil
// in [0,1) bis zum nächsten. Bei gleichen Raten ohne Laufzeitrest ist der Anteil null. Während der
// Laufzeit liegt das Ergebnis vor dem Ursprung. Zeitbezug, Frame und Rate gehören zu einem geprüften
// Block. Andere Werte prüft die Funktion nicht, bei Rate null bricht sie ab.
func (z Zeitbezug) Quellframe(frame int64, rate int) (ganz int64, anteil float64) {
	r, q := int64(rate), int64(z.Quellrate)
	abstand := frame - z.Laufzeit

	volle, rest := abstand/r, abstand%r
	if rest < 0 {
		volle--
		rest += r
	}

	ganz = z.Ursprung + volle*q + rest*q/r
	anteil = float64(rest*q%r)/float64(r) - z.Laufzeitrest*float64(q)/float64(r)

	unten := math.Floor(anteil)
	ganz += int64(unten)

	// Ein Betrag unter der Auflösung von float64 vor einem ganzen Frame rundet auf diesen Frame.
	if anteil -= unten; anteil == 1 {
		return ganz + 1, 0
	}

	return ganz, anteil
}
