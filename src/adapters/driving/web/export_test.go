package web

import (
	"context"
	"io/fs"
)

// BetreibeMit ist Betreiben mit einem anderen Bündel als dem eingebetteten.
func (z Zugang) BetreibeMit(ctx context.Context, inhalt fs.FS, bereit func(adresse, startcode string) error) error {
	return z.betreibe(ctx, inhalt, bereit)
}
