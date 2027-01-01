package web_test

import (
	"errors"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"regexp"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/open-audio-lab/dsp-analyser/src/adapters/driving/web"
)

// buendel liest das eingecheckte Bündel, aus dem embed die ausgelieferten Dateien nimmt.
func buendel(t *testing.T) map[string]string {
	t.Helper()

	dateien := map[string]string{}
	quelle := os.DirFS("dist")

	err := fs.WalkDir(quelle, ".", func(name string, eintrag fs.DirEntry, err error) error {
		if err != nil || eintrag.IsDir() {
			return err
		}

		inhalt, err := fs.ReadFile(quelle, name)
		dateien[name] = string(inhalt)

		return err
	})
	if err != nil {
		t.Fatal(err)
	}

	return dateien
}

// TestAuslieferung weist Inhalt, Inhaltstyp und Kopfzeilen jeder Datei nach (ADR-0006, LH-FA-156).
func TestAuslieferung(t *testing.T) {
	l := starte(t)
	typen := map[string]string{
		".html": "text/html; charset=utf-8", ".js": "text/javascript; charset=utf-8",
		".css": "text/css; charset=utf-8", ".svg": "image/svg+xml", ".txt": "text/plain; charset=utf-8",
	}

	dateien := buendel(t)
	pfade := map[string]string{"/": "index.html"}

	for name := range dateien {
		pfade["/"+name] = name
	}

	for pfad, name := range pfade {
		for _, methode := range []string{http.MethodGet, http.MethodHead} {
			// sende prüft nosniff und Content Security Policy.
			antwort, text := l.sende(t, anfrage{methode: methode, pfad: pfad})

			soll := dateien[name]
			if antwort.ContentLength != int64(len(soll)) {
				t.Errorf("%s %s: Länge Soll %d, Ist %d", methode, pfad, len(soll), antwort.ContentLength)
			}

			if methode == http.MethodHead {
				soll = ""
			}

			if antwort.StatusCode != http.StatusOK || text != soll {
				t.Errorf("%s %s: Status %d oder Inhalt weicht vom Bündel ab", methode, pfad, antwort.StatusCode)
			}

			if ist := antwort.Header.Get("Content-Type"); ist != typen[path.Ext(name)] || ist == "" {
				t.Errorf("%s %s: Content-Type Ist %q", methode, pfad, ist)
			}
		}
	}
}

// pruefeInhalt meldet, was HTML, CSS und SVG des Bündels außer den zugelassenen Angaben enthalten.
// Unbekannte Elemente und Attribute sind ein Befund, in CSS jede Funktion und jede Regel mit @.
func pruefeInhalt(name, text string) string {
	switch path.Ext(name) {
	case ".html":
		erlaubt := regexp.MustCompile(`<!doctype html>|<html lang="de">|<meta charset="utf-8" />|` +
			`<meta name="viewport" content="width=device-width, initial-scale=1" />|<title>[^<>]*</title>|` +
			`<script type="module" crossorigin src="/assets/[\w-]+\.js"></script>|` +
			`<link rel="stylesheet" crossorigin href="/assets/[\w-]+\.css">|` +
			`<link rel="icon" type="image/svg\+xml" href="/assets/[\w-]+\.svg" />|` +
			`<div id="app"></div>|</?(?:head|body)>|</html>|\s+`)

		return erlaubt.ReplaceAllString(text, "")
	case ".css":
		return regexp.MustCompile(`[\w-]+\(|@|//|\\`).FindString(text)
	case ".svg":
		erlaubt := regexp.MustCompile(`<svg xmlns="http://www\.w3\.org/2000/svg" viewBox="[\d ]+">|` +
			`<(?:rect|path)(?: (?:width|height|rx|d|fill|stroke|stroke-width|stroke-linecap)="[\w #.,-]*")* />|</svg>|\s+`)

		return erlaubt.ReplaceAllString(text, "")
	default:
		return ""
	}
}

// TestInhaltDesBuendels hält die Regel aus ADR-0006: keine fremde Adresse in HTML und CSS, keine
// Skripte, Stile oder Ereignisattribute im HTML-Text.
func TestInhaltDesBuendels(t *testing.T) {
	dateien := buendel(t)
	for name, text := range dateien {
		if rest := pruefeInhalt(name, text); rest != "" {
			t.Errorf("%s: nicht zugelassen: %q", name, rest)
		}
	}

	for zusatz, name := range map[string]string{
		`<script>x()</script>`:                                "a.html",
		`<script type="module" src="//example.org"></script>`: "a.html",
		`<style>p{}</style>`:                                  "a.html",
		`<div id="app" onclick="x()"></div>`:                  "a.html",
		`<p style="color:red"></p>`:                           "a.html",
		`<img src="https://example.org/a.png">`:               "a.html",
		`<base href="https://example.org/">`:                  "a.html",
		`p{background:URL(a.png)}`:                            "a.css",
		`@import "https://example.org/a.css"`:                 "a.css",
		`p{background:u\72l(a.png)}`:                          "a.css",
		`p{background:image("https://example.org/a.png")}`:   "a.css",
		`p{background:cross-fade("a.png","b.png")}`:          "a.css",
		`<script>x()</script></svg>`:                          "a.svg",
		`<path onload="x()" />`:                               "a.svg",
		`<image href="https://example.org/a.png" />`:          "a.svg",
	} {
		if pruefeInhalt(name, zusatz) == "" {
			t.Errorf("Gegenprobe ohne Befund: %s", zusatz)
		}
	}
}

func TestLizenzhinweis(t *testing.T) {
	l := starte(t)

	_, text := l.sende(t, anfrage{methode: "GET", pfad: "/lizenzen.txt"})
	for _, teil := range []string{"\n## svelte - ", "Copyright (c) 2016-", "Permission is hereby granted, free of charge"} {
		if !strings.Contains(text, teil) {
			t.Errorf("Lizenzhinweis ohne %q", teil)
		}
	}
}

// TestPflichtdateien weist nach, dass der Zugang mit unvollständigem Bündel nicht startet: Er meldet
// den Fehler und gibt keine Adresse frei (SPEC-067).
func TestPflichtdateien(t *testing.T) {
	freigabe := errors.New("Adresse freigegeben")
	ort := neuerOrt(t)
	starteMit := func(name string, inhalt []byte) error {
		bestand := fstest.MapFS{}
		for datei, text := range buendel(t) {
			bestand[datei] = &fstest.MapFile{Data: []byte(text)}
		}

		delete(bestand, name)

		if inhalt != nil {
			bestand[name] = &fstest.MapFile{Data: inhalt}
		}

		return web.Zugang{Profile: angebot(nil), Auftragsbereich: ort, Meldungen: io.Discard}.
			BetreibeMit(t.Context(), bestand, func(_, _ string) error { return freigabe })
	}

	if err := starteMit("", nil); !errors.Is(err, freigabe) {
		t.Fatalf("eingechecktes Bündel: %v", err)
	}

	for name := range buendel(t) {
		for fall, inhalt := range map[string][]byte{"fehlt": nil, "leer": {}} {
			err := starteMit(name, inhalt)
			if err == nil || errors.Is(err, freigabe) || !strings.Contains(err.Error(), "/"+name) {
				t.Errorf("%s %s: Fehler %v", name, fall, err)
			}
		}
	}

	if err := starteMit("assets/a.woff2", []byte("x")); err == nil || errors.Is(err, freigabe) {
		t.Errorf("Datei ohne Inhaltstyp: Fehler %v", err)
	}
}
