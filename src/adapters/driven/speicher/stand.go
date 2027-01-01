package speicher

import "github.com/open-audio-lab/dsp-analyser/src/hexagon/model/ergebnis"

// seitenlaenge begrenzt den Platz, den ein Stand im Voraus anlegt.
const seitenlaenge = 256

type seite [seitenlaenge]ergebnis.Datensatz

// stand sammelt die Datensätze eines Auftrags in Seiten. Eine belegte Stelle ändert sich nie, Sichten
// lesen sie deshalb ohne Sperre, und beim Wachsen wird kein Datensatz umkopiert.
type stand struct {
	seiten []*seite
	anzahl int
	// belegt enthält bis zum Abschluss dessen Reserve, danach seine Größe.
	belegt  int64
	voll    bool
	beendet bool
}

func (s *stand) haengeAn(d ergebnis.Datensatz) {
	stelle := s.anzahl % seitenlaenge
	if stelle == 0 {
		s.seiten = append(s.seiten, new(seite))
	}

	s.seiten[len(s.seiten)-1][stelle] = d
	s.anzahl++
}

// sicht hält Seiten und Anzahl des Augenblicks fest. Datensätze dahinter liest sie nicht.
func (s *stand) sicht() ergebnis.Stand {
	seiten, anzahl := s.seiten, s.anzahl

	return ergebnis.Stand{Anzahl: anzahl, Datensaetze: func(weiter func(ergebnis.Datensatz) bool) {
		for i := range anzahl {
			if !weiter(seiten[i/seitenlaenge][i%seitenlaenge].Kopie()) {
				return
			}
		}
	}}
}
