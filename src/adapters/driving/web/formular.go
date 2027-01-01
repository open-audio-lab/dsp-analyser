package web

import (
	"errors"
	"io"
	"mime/multipart"
	"net/http"

	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/auftrag"
	"github.com/open-audio-lab/dsp-analyser/src/hexagon/model/modul"
)

// formulargrenze ist SPEC-125.
const formulargrenze = 64 << 10

var errFormular = errors.New("übriges Formular überschreitet die Bytegrenze")

// formularzaehler begrenzt alle Bytes der Anfrage außer denen der Mediendatei.
//
// KOPPLUNG: mime/multipart liest voraus. Bytes der Datei zählen deshalb, bis dateiteil sie wieder abzieht. Der
// Rest reicht trotzdem: Vor einem weiteren Lesen sind in seinem Puffer weniger Dateibytes, als die
// Schlussgrenze lang ist.
type formularzaehler struct {
	quelle io.Reader
	rest   int64
	// fehler ist der letzte Lesefehler außer dem Ende. In den Kopfzeilen eines Teils gibt mime/multipart
	// stattdessen einen eigenen zurück.
	fehler error
}

func (z *formularzaehler) Read(puffer []byte) (n int, err error) {
	if z.rest > 0 {
		n, err = z.quelle.Read(puffer[:min(int64(len(puffer)), z.rest)])
		z.rest -= int64(n)
	} else if n, err = z.quelle.Read(make([]byte, 1)); n > 0 {
		n, err = 0, errFormular
	}

	if err != io.EOF {
		z.fehler = err
	}

	return n, err
}

// dateiteil nimmt die Bytes der Mediendatei aus der Zählung des Formulars.
type dateiteil struct {
	io.Reader

	zaehler *formularzaehler
}

func (d dateiteil) Read(puffer []byte) (int, error) {
	n, err := d.Reader.Read(puffer)
	d.zaehler.rest += int64(n)

	return n, err
}

// einreichung ist ein Formular während und nach dem Empfang. Die Datei liegt unter ihrer Kennung im Bereich.
type einreichung struct {
	bereich     *bereich
	dateigrenze int64
	zaehler     *formularzaehler

	gesehen map[string]bool
	datei   string
	module  []auftrag.Modulwahl
}

// nimmFormular liest alle Teile bis zum Ende des Formulars. Nach einem Fehler ist die Datei entfernt, sonst
// enthält er einen loeschfehler.
func (b *bereich) nimmFormular(r *http.Request, dateigrenze int64) (*einreichung, error) {
	zaehler := &formularzaehler{quelle: r.Body, rest: formulargrenze}
	r.Body = io.NopCloser(zaehler)

	teile, err := r.MultipartReader()
	if err != nil {
		return nil, lehneAb(http.StatusBadRequest, "", "Anfrage ist kein Formular mit Teilen")
	}

	e := &einreichung{bereich: b, dateigrenze: dateigrenze, zaehler: zaehler, gesehen: map[string]bool{}}

	if err = e.nimmTeile(teile); err == nil {
		return e, nil
	}

	err = errors.Join(err, zaehler.fehler)

	if e.datei != "" {
		err = errors.Join(err, b.entferne(e.datei))
	}

	return nil, err
}

func (e *einreichung) nimmTeile(teile *multipart.Reader) error {
	for {
		teil, err := teile.NextRawPart()

		// Ein abgeschnittenes Formular meldet das Dateiende nur in der Fehlerkette.
		if err == io.EOF {
			return e.pruefeVollstaendig()
		}

		if err != nil {
			return err
		}

		if err := e.nimmTeil(teil); err != nil {
			return err
		}
	}
}

func (e *einreichung) nimmTeil(teil *multipart.Part) (err error) {
	name := teil.FormName()
	if e.gesehen[name] {
		return lehneAb(http.StatusBadRequest, name, "Formularteil kommt mehrfach vor")
	}

	e.gesehen[name] = true

	switch name {
	case teilDatei:
		e.datei, err = e.bereich.empfange(dateiteil{teil, e.zaehler}, e.dateigrenze)
	case teilProfil:
		e.module, err = liesProfil(teil)
	case "":
		err = lehneAb(http.StatusBadRequest, "", "Formularteil ohne Namen")
	default:
		// GRENZE: Kein Modul im Repo verwendet Ressourcen. Ein Profil, das welche nennt, lehnt liesProfil ab.
		err = ablehnung{http.StatusUnprocessableEntity, fehlerangabe{
			Code: wahlweise(modul.Konfigurationsfehler{}.Code()), Part: wahlweise(name),
			Message: "Formularteil ist unbekannt, Ressourcen werden nicht unterstützt",
		}}
	}

	return err
}

func (e *einreichung) pruefeVollstaendig() error {
	for _, name := range []string{teilDatei, teilProfil} {
		if !e.gesehen[name] {
			return lehneAb(http.StatusBadRequest, name, "Formularteil fehlt")
		}
	}

	return nil
}
