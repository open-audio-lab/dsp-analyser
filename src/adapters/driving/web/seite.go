package web

import (
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"path"
	"regexp"
	"strconv"
)

// Das Bündel entsteht mit make web-bundle aus ui.
//
//go:embed dist
var buendel embed.FS

const (
	startseite     = "/index.html"
	lizenzhinweise = "/lizenzen.txt"

	// inhaltsregeln ist die Content Security Policy jeder Antwort, die der Zugang selbst erzeugt (ADR-0006).
	inhaltsregeln = "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self'; " +
		"connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'"
)

// datei ist eine ausgelieferte Datei mit ihrem Inhaltstyp.
type datei struct {
	typ    string
	inhalt []byte
}

// seite ordnet jedem Pfad der Oberfläche seine Datei zu.
type seite map[string]datei

// ladeSeite liest das Bündel. Es ist vollständig, wenn Startseite und Lizenzhinweise, alle von
// der Startseite genannten Dateien und zu jeder Datei der Inhaltstyp vorhanden sind.
func ladeSeite(quelle fs.FS) (seite, error) {
	dateien := seite{}

	err := fs.WalkDir(quelle, ".", func(name string, eintrag fs.DirEntry, err error) error {
		if err != nil || eintrag.IsDir() {
			return err
		}

		typ := inhaltstyp(name)
		if typ == "" {
			return fmt.Errorf("kein Inhaltstyp für %s", name)
		}

		inhalt, err := fs.ReadFile(quelle, name)
		dateien["/"+name] = datei{typ, inhalt}

		return err
	})
	if err != nil {
		return nil, fmt.Errorf("eingebettete Oberfläche nicht lesbar: %w", err)
	}

	pflicht := []string{startseite, lizenzhinweise}
	for _, verweis := range regexp.MustCompile(`(?:src|href)="([^"]*)"`).FindAllSubmatch(dateien[startseite].inhalt, -1) {
		pflicht = append(pflicht, string(verweis[1]))
	}

	for _, pfad := range pflicht {
		if len(dateien[pfad].inhalt) == 0 {
			return nil, errors.New("eingebettete Oberfläche unvollständig, es fehlt " + pfad)
		}
	}

	return dateien, nil
}

// inhaltstyp hängt nicht von den Typtabellen des Rechners ab.
func inhaltstyp(name string) string {
	switch path.Ext(name) {
	case ".html":
		return "text/html; charset=utf-8"
	case ".js":
		return "text/javascript; charset=utf-8"
	case ".css":
		return "text/css; charset=utf-8"
	case ".svg":
		return "image/svg+xml"
	case ".txt":
		return "text/plain; charset=utf-8"
	default:
		return ""
	}
}

func (s seite) liefere(w http.ResponseWriter, r *http.Request) {
	pfad := r.URL.Path
	if pfad == "/" {
		pfad = startseite
	}

	gefunden, ok := s[pfad]
	if !ok {
		http.Error(w, "nicht vorhanden", http.StatusNotFound)

		return
	}

	if !lesend(r) {
		falscheMethode(w, "GET, HEAD")

		return
	}

	w.Header().Set("Content-Type", gefunden.typ)
	w.Header().Set("Content-Length", strconv.Itoa(len(gefunden.inhalt)))

	// Ein Schreibfehler heißt, dass die Gegenseite die Verbindung getrennt hat.
	_, _ = w.Write(gefunden.inhalt)
}
