package audio

// Lesung ist die Antwort einer Quelle auf eine Leseanforderung. Genau eine der drei Angaben ist gesetzt.
type Lesung struct {
	// Block enthält die nächsten Frames. Die Quelle bestimmt seine Länge.
	Block *Block
	// Luecke steht für fehlende Frames. Der Nullwert heißt, dass keine gemeldet ist.
	Luecke Luecke
	// Ende heißt, dass alle Frames gelesen sind.
	Ende bool
}

// Pruefe verlangt genau eine Angabe und im Block mindestens einen Frame, sonst ist die Lesung ein
// Eingabefehler.
func (l Lesung) Pruefe() error {
	if l.Block != nil && l.Block.Frames() < 1 {
		return ungueltig("Lesung mit leerem Block")
	}

	angaben := 0

	for _, gesetzt := range []bool{l.Block != nil, l.Luecke != Luecke{}, l.Ende} {
		if gesetzt {
			angaben++
		}
	}

	if angaben != 1 {
		return ungueltig("Lesung nennt %d statt einer Angabe aus Block, Lücke und Ende", angaben)
	}

	return nil
}
