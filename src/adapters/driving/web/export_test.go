package web

import (
	"context"
	"io"
	"io/fs"
)

// BetreibeMit ist Betreiben mit einem anderen Bündel als dem eingebetteten.
func BetreibeMit(ctx context.Context, meldungen io.Writer, inhalt fs.FS, bereit func(adresse, startcode string) error) error {
	return betreibe(ctx, meldungen, inhalt, bereit)
}
