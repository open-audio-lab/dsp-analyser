package modul

// OhneKanal steht in Ausgabe.Kanal, wenn die Ausgabe alle Kanäle betrifft.
const OhneKanal = -1

// Art ist die Art eines Ergebnisses in der Schreibweise von SPEC-003.
type Art string

// Arten, die Module liefern.
const (
	ArtMessung Art = "measurement"
	ArtLuecke  Art = "gap"
)

// Status ist die Gültigkeit eines Messwerts in der Schreibweise von SPEC-003.
type Status string

// Status, die Module liefern.
const (
	StatusGueltig     Status = "valid"
	StatusUndefiniert Status = "undefined"
)

// Messwert ist eine benannte Größe. Zahl gilt nur beim Status StatusGueltig, sonst nennt Grund die
// Ursache.
type Messwert struct {
	Name    string
	Einheit string
	Zahl    float64
	Status  Status
	Grund   string
}

// Gueltig liefert einen Messwert mit Zahl.
func Gueltig(name, einheit string, zahl float64) Messwert {
	return Messwert{Name: name, Einheit: einheit, Zahl: zahl, Status: StatusGueltig}
}

// Undefiniert liefert einen Messwert, der mathematisch nicht bestimmt ist.
func Undefiniert(name, einheit, grund string) Messwert {
	return Messwert{Name: name, Einheit: einheit, Status: StatusUndefiniert, Grund: grund}
}

// Ausgabe ist ein Ergebnis im Intervall [Start,Ende) in Frames des Abschnitts.
type Ausgabe struct {
	// Ereignis ist innerhalb eines Laufs eindeutig.
	Ereignis string
	Art      Art
	Start    int64
	Ende     int64
	Kanal    int
	Werte    []Messwert
	// Vorbehalt ist leer, wenn die Ausgabe endgültig ist. Sonst nennt er, warum sie es nicht ist.
	Vorbehalt string
}
