package web

import "io/fs"

// PruefeSeite meldet, ob der Zugang mit diesem Bündel starten würde.
func PruefeSeite(quelle fs.FS) error {
	_, err := ladeSeite(quelle)

	return err
}
