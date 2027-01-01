package web

import (
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"
	"syscall"
)

const (
	laufpraefix  = "sitzung-"
	markenname   = "besitzmarke"
	markeninhalt = "dsp-analyser Auftragsbereich 1\n"
	// rohmarke ist der Name der Marke, bis ihre Sperre besteht.
	rohmarke = markenname + ".neu"

	verzeichnisrechte = 0o700
	dateirechte       = 0o600
	fremdschreibbar   = 0o022
)

// bereich ist der Auftragsbereich eines Serverlaufs nach SPEC-024. Die Sperre auf der Marke hält
// andere Läufe vom Aufräumen ab, bis der Lauf endet.
type bereich struct {
	ablage *os.Root
	wurzel *os.Root
	marke  *os.File
	name   string

	// schloss verhindert neue Dateien, während schliesse das Verzeichnis leert.
	schloss sync.Mutex
}

// oeffneAblage legt das gemeinsame Verzeichnis aller Läufe bei Bedarf an. Es gehört dem Nutzer, und
// andere Nutzer dürfen darin nicht schreiben. Alle Verzeichnisse darin stammen damit vom Nutzer.
func oeffneAblage(ort string) (*os.Root, error) {
	if err := os.MkdirAll(ort, verzeichnisrechte); err != nil {
		return nil, fmt.Errorf("lokaler Auftragsbereich nicht angelegt: %w", err)
	}

	ablage, err := os.OpenRoot(ort)
	if err != nil {
		return nil, fmt.Errorf("lokaler Auftragsbereich nicht lesbar: %w", err)
	}

	angaben, err := ablage.Stat(".")

	switch {
	case err != nil:
		err = fmt.Errorf("lokaler Auftragsbereich nicht lesbar: %w", err)
	case !eigen(angaben) || angaben.Mode().Perm()&fremdschreibbar != 0:
		err = fmt.Errorf("lokaler Auftragsbereich %s gehört einem anderen Nutzer oder ist für andere beschreibbar", ort)
	default:
		return ablage, nil
	}

	return nil, errors.Join(err, ablage.Close())
}

// oeffneBereich legt das Verzeichnis dieses Laufs an. Der Bereich schließt ablage mit.
func oeffneBereich(ablage *os.Root) (*bereich, error) {
	b := &bereich{ablage: ablage, name: laufpraefix + rand.Text()}

	if err := b.richteEin(); err != nil {
		return nil, errors.Join(fmt.Errorf("lokaler Auftragsbereich nicht angelegt: %w", err), b.verwirf())
	}

	return b, nil
}

func (b *bereich) richteEin() (err error) {
	if err = b.ablage.Mkdir(b.name, verzeichnisrechte); err != nil {
		return err
	}

	if b.wurzel, err = b.ablage.OpenRoot(b.name); err != nil {
		return err
	}

	if b.marke, err = legeRohmarke(b.wurzel); err != nil {
		return err
	}

	// Ein zweites Programm räumt nur Verzeichnisse mit fertiger Marke auf. Die Sperre gehört zur
	// Datei und bleibt beim Umbenennen bestehen.
	return b.wurzel.Rename(rohmarke, markenname)
}

// legeRohmarke liefert die gesperrte und beschriebene Marke unter ihrem vorläufigen Namen.
func legeRohmarke(wurzel *os.Root) (*os.File, error) {
	marke, err := wurzel.OpenFile(rohmarke, os.O_WRONLY|os.O_CREATE|os.O_EXCL, dateirechte)
	if err != nil {
		return nil, err
	}

	if err = sperre(marke); err != nil {
		return nil, errors.Join(fmt.Errorf("exklusive Sperre: %w", err), marke.Close())
	}

	if _, err = marke.WriteString(markeninhalt); err != nil {
		return nil, errors.Join(err, marke.Close())
	}

	return marke, nil
}

// verwirf entfernt ein Verzeichnis, dessen Einrichtung gescheitert ist.
func (b *bereich) verwirf() error {
	var fehler []error

	if b.wurzel != nil {
		fehler = append(fehler, entferneDatei(b.wurzel, rohmarke))
	}

	fehler = append(fehler, entferneDatei(b.ablage, b.name), b.gibFrei())

	return errors.Join(fehler...)
}

func (b *bereich) gibFrei() error {
	var fehler []error

	if b.marke != nil {
		fehler = append(fehler, schliesseMarke(b.marke))
	}

	if b.wurzel != nil {
		fehler = append(fehler, b.wurzel.Close())
	}

	return errors.Join(append(fehler, b.ablage.Close())...)
}

// schliesse entfernt alle Dateien des Laufs und sein Verzeichnis. Danach nimmt der Bereich keine
// Datei mehr an. Eine Übertragung, die noch schreibt, hat keinen Namen mehr auf dem Datenträger.
func (b *bereich) schliesse() error {
	b.schloss.Lock()
	defer b.schloss.Unlock()

	if err := errors.Join(leere(b.ablage, b.name, b.wurzel, b.marke), b.gibFrei()); err != nil {
		return fmt.Errorf("lokaler Auftragsbereich nicht entfernt: %w", err)
	}

	return nil
}

// neueDatei legt eine leere Datei unter eigener Kennung an, nach schliesse scheitert sie mit
// fs.ErrClosed.
func (b *bereich) neueDatei() (*os.File, string, error) {
	b.schloss.Lock()
	defer b.schloss.Unlock()

	kennung := rand.Text()
	datei, err := b.wurzel.OpenFile(kennung, os.O_WRONLY|os.O_CREATE|os.O_EXCL, dateirechte)

	return datei, kennung, err
}

// pfad ist der Ort einer empfangenen Datei. Er geht nur an den Leser im eigenen Programm.
func (b *bereich) pfad(kennung string) string { return filepath.Join(b.ablage.Name(), b.name, kennung) }

// loeschfehler heißt, dass eine empfangene Datei bis zum Ende des Serverlaufs liegen bleibt.
type loeschfehler struct{ error }

func (f loeschfehler) Unwrap() error { return f.error }

// entferne löscht eine empfangene Datei. Der Fehler ist ein loeschfehler.
func (b *bereich) entferne(kennung string) error {
	if err := entferneDatei(b.wurzel, kennung); err != nil {
		return loeschfehler{err}
	}

	return nil
}

// raeumeAuf entfernt die Verzeichnisse beendeter Läufe. Was nicht alle Merkmale aus SPEC-024 trägt,
// bleibt unberührt.
func raeumeAuf(ablage *os.Root) error {
	eintraege, err := fs.ReadDir(ablage.FS(), ".")
	if err != nil {
		return fmt.Errorf("lokaler Auftragsbereich nicht lesbar: %w", err)
	}

	var fehler []error

	for _, eintrag := range eintraege {
		rest, passt := strings.CutPrefix(eintrag.Name(), laufpraefix)
		if !passt || !istKennung(rest) {
			continue
		}

		if err := raeumeLauf(ablage, eintrag.Name()); err != nil && !errors.Is(err, fs.ErrNotExist) {
			fehler = append(fehler, fmt.Errorf("verwaistes Verzeichnis %s nicht entfernt: %w", eintrag.Name(), err))
		}
	}

	return errors.Join(fehler...)
}

// raeumeLauf liefert fs.ErrNotExist, wenn die Marke fehlt oder ein anderes Programm schneller war.
func raeumeLauf(ablage *os.Root, name string) error {
	angaben, err := ablage.Lstat(name)
	if err != nil || !angaben.IsDir() || !eigen(angaben) {
		return err
	}

	wurzel, err := ablage.OpenRoot(name)
	if err != nil {
		return err
	}

	defer func() { _ = wurzel.Close() }()

	angaben, err = wurzel.Lstat(markenname)
	if err != nil || !angaben.Mode().IsRegular() {
		return err
	}

	// NFS vergibt die exklusive Sperre nur auf eine zum Schreiben geöffnete Datei.
	marke, err := wurzel.OpenFile(markenname, os.O_RDWR, 0)
	if err != nil {
		return err
	}

	defer func() { _ = schliesseMarke(marke) }()

	err = sperre(marke)
	if errors.Is(err, syscall.EWOULDBLOCK) {
		return nil
	}

	if err != nil {
		return err
	}

	inhalt, err := io.ReadAll(io.LimitReader(marke, int64(len(markeninhalt))+1))
	if err != nil || string(inhalt) != markeninhalt {
		return err
	}

	return leere(ablage, name, wurzel, marke)
}

// leere entfernt die empfangenen Dateien eines Laufs, danach Marke und Verzeichnis. Solange
// anderes darin liegt, bleiben diese beiden stehen. Die Marke ist vor ihrem Entfernen geschlossen,
// weil NFS eine offene Datei beim Löschen nur umbenennt und das Verzeichnis dann nicht leer ist.
func leere(ablage *os.Root, name string, wurzel *os.Root, marke *os.File) error {
	eintraege, err := fs.ReadDir(wurzel.FS(), ".")
	if err != nil {
		return err
	}

	fremdes := false

	for _, eintrag := range eintraege {
		switch {
		case eintrag.Name() == markenname:
		case istKennung(eintrag.Name()) && eintrag.Type().IsRegular():
			if err := entferneDatei(wurzel, eintrag.Name()); err != nil {
				return err
			}
		default:
			fremdes = true
		}
	}

	if fremdes {
		return nil
	}

	if err := errors.Join(schliesseMarke(marke), entferneDatei(wurzel, markenname)); err != nil {
		return err
	}

	return entferneDatei(ablage, name)
}

// schliesseMarke gibt die Sperre frei. Eine schon geschlossene Marke ist kein Fehler.
func schliesseMarke(marke *os.File) error {
	if err := marke.Close(); err != nil && !errors.Is(err, fs.ErrClosed) {
		return err
	}

	return nil
}

func entferneDatei(wurzel *os.Root, name string) error {
	if err := wurzel.Remove(name); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return err
	}

	return nil
}

// sperre nimmt die exklusive Sperre, ohne zu warten. Sie endet mit dem Schließen der Datei und mit
// dem Prozess.
func sperre(datei *os.File) error {
	return syscall.Flock(int(datei.Fd()), syscall.LOCK_EX|syscall.LOCK_NB)
}

func eigen(angaben fs.FileInfo) bool {
	stand, bekannt := angaben.Sys().(*syscall.Stat_t)

	return bekannt && int(stand.Uid) == os.Geteuid()
}

// istKennung hält die Form, die rand.Text liefert.
func istKennung(text string) bool {
	passt, err := regexp.MatchString(`^[A-Z2-7]{26}$`, text)

	return passt && err == nil
}
