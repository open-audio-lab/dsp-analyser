package driven

import (
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/audio"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
)

// Audioquellen öffnet Quellen für die Operation „Audio lesen“.
type Audioquellen interface {
	// Oeffne prüft Format und Angaben der Quelle, auf die der Verweis zeigt. Jeder Aufruf liefert eine
	// unabhängige Leseposition. Eine Ablehnung ist ein audio.Eingabefehler, dann ist nichts freizugeben.
	Oeffne(verweis string) (Audioquelle, error)
}

// Audioquelle ist eine geöffnete Quelle mit einem Abschnitt. Aufrufe kommen nacheinander.
//
// GRENZE: Ein Wechsel von Abschnitt oder Format und die Prüfsumme der ganzen Datei nach SPEC-044 fehlen.
type Audioquelle interface {
	// Profil nennt Rate, Kanäle und Länge. Die Länge reicht vom ersten Frame bis zum Ende und umfasst
	// Lücken. Kennt die Quelle sie nicht, steht dort auftrag.UnbekannteLaenge.
	Profil() auftrag.Quellprofil
	// Ort nennt Strom, Abschnitt, Rate und den ersten Frame.
	Ort() audio.Ort
	// Lies liefert den nächsten Block, die nächste Lücke oder das Ende. Blöcke und Lücken schließen ohne
	// Abstand aneinander an. Nach dem Ende liefert jeder Aufruf wieder das Ende. Ein Fehler ist technisch
	// und endgültig, auch jeder weitere Aufruf liefert dann einen. Der Block gilt bis zum nächsten Aufruf
	// von Lies oder Schliesse.
	//
	// KOPPLUNG: Ein Abbruch wartet auf den laufenden Aufruf. Er kehrt deshalb in begrenzter Zeit zurück.
	Lies() (audio.Lesung, error)
	// Schliesse gibt die Quelle frei. Danach liefert Lies einen Fehler, ein weiteres Schliesse wirkt nicht.
	Schliesse()
}
