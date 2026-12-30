# ADR-0005: SOLID-nahes Lint-Profil für den Go-Code

**Status:** Accepted

**Datum:** 2026-12-30

**Autor:** Dietmar Burkard (Entwurf mit Claude)

**Bezug:** [`LH-QA-06`](../../../spec/lastenheft.md#lh-qa-06--wartbarkeit),
[`LH-FA-03`](../../../spec/lastenheft.md#lh-fa-03--analysemodule-auswählen-und-erweitern),
[`LH-RB-01`](../../../spec/lastenheft.md#lh-rb-01--programmiersprache),
[`LH-RB-02`](../../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build),
[ADR-0001](0001-schichten-und-go-pakete.md), [ADR-0004](0004-pruefung-der-sollwerte.md)

**Schärft:** [Architektur §2, Hexagonale Architektur](../../../spec/architecture.md#hexagonale-architektur),
[`SPEC-033`](../../../spec/specification.md#spec-033--blockübergaben-und-modulbindung),
[`SPEC-044`](../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering)

**Regeln:** Baseline-Regelwerk `modul-04-adrs.md` §Ziel-Form: ADR (MADR).

---

## Kontext

Die Architektur regelt Schichten, Ports und Verdrahtung. Für den Entwurf innerhalb der Pakete gibt es keine
prüfbare Regel, und für den Go-Code ist noch kein Linter gewählt. Ausnahmen im Quelltext (`//nolint`) sind
im Repo bereits verboten.

SOLID beschreibt fünf Entwurfsprinzipien. Ein Werkzeug kann sie nicht als Ganzes prüfen, wohl aber Anzeichen
für Verstöße melden. Der Auftraggeber setzt in sechs weiteren Go-Projekten ein Profil für golangci-lint mit
gemeinsamem Kern ein: dieselben 27 Linter und dieselben Schwellen.

## Entscheidung

Wir wählen **das gemeinsame Profil des Auftraggebers mit zentral begründeten Ausnahmen und ergänzen es um
Tests für die Prinzipien, die ein Linter nicht erfasst**.

**Linter.** Aktiv ist nur, was das Profil nennt (`default: none`):

- Grundprüfung: `errcheck`, `govet`, `ineffassign`, `staticcheck`, `unused`
- SOLID-nah: `containedctx`, `contextcheck`, `cyclop`, `dupl`, `fatcontext`, `forbidigo`, `funlen`,
  `gochecknoglobals`, `gochecknoinits`, `gocognit`, `gocyclo`, `iface`, `inamedparam`, `interfacebloat`,
  `ireturn`, `maintidx`, `nestif`, `noctx`, `reassign`, `revive`, `testpackage`, `unparam`
- Zusätzlich: `nolintlint` gegen Ausnahmen ohne Begründung, `gomodguard_v2` mit einer Freigabeliste. Ein
  fremdes Go-Modul braucht einen Eintrag dort und eine ADR.

**Schwellen.**

| Linter | Wert |
|---|---|
| `cyclop`, `gocyclo` | 15 |
| `gocognit` | 20 |
| `funlen` | 100 Zeilen, 60 Anweisungen |
| `nestif` | 5 |
| `interfacebloat` | 10 Methoden |
| `maintidx` | 20 |
| `dupl` | 150 |

**Regeln von `revive`.** `blank-imports`, `context-as-argument`, `context-keys-type`, `dot-imports`, `empty-block`,
`error-naming`, `error-return`, `error-strings`, `errorf`, `exported`, `if-return`, `increment-decrement`,
`indent-error-flow`, `package-comments`, `range`, `receiver-naming`, `redefines-builtin-id`, `superfluous-else`,
`time-naming`, `unexported-return`, `unreachable-code`, `unused-parameter`, `var-declaration`, `var-naming` und
`unused-receiver`. Diese Liste führen vier der sechs Projekte, die übrigen zwei legen keine fest.

**Verbote von `forbidigo`.** `fmt.Print`, `fmt.Printf`, `fmt.Println`, `print`, `println`, `os.Stdout` und
`os.Stderr`. `panic` ist nicht verboten. Dass ungültige Eingaben das Programm nicht abbrechen, prüfen die Tests zu
[`LH-QA-07`](../../../spec/lastenheft.md#lh-qa-07--robustheit-und-speicherbedarf).

**Zuordnung zu SOLID.**

| Prinzip | Prüfung |
|---|---|
| S, eine Verantwortung | Größe und Komplexität über `funlen`, `cyclop`, `gocyclo`, `gocognit`, `nestif`, `maintidx`. Je Komponente ein Paket nach [ADR-0001](0001-schichten-und-go-pakete.md). |
| O, erweiterbar ohne Umbau | Ein unabhängiges Testmodul wird über die Registrierung eingebunden, ohne bestehende Detektoren zu ändern. Eine Fallunterscheidung nach Modulkennungen in der Ausführung ist ein Befund im Review. |
| L, austauschbare Implementierungen | Alle Adapter eines Driven Ports bestehen denselben Vertragstest. Alle Analysemodule bestehen den Vertragstest zu den Operationen aus SPEC-033. |
| I, kleine Schnittstellen | `interfacebloat` und `iface`. Ob ein Aufrufer alle Methoden braucht, prüft das Review. |
| D, Abhängigkeit nach innen | Importkanten nach [ADR-0001](0001-schichten-und-go-pakete.md), dazu `ireturn`, `gochecknoglobals` und `gochecknoinits`. |

**Vertragstests.** Ein Vertragstest ist eine exportierte Testfunktion in einem eigenen Paket. Jede Implementierung
ruft sie aus ihrer Testdatei mit einem Konstruktor auf.

- Für einen Driven Port liegt das Paket unter `src/hexagon/ports/driven`. Es braucht nur den Port und das Modell
  und bleibt damit in den erlaubten Kanten.
- Der Modulvertrag aus SPEC-033 liegt in `src/hexagon/model`, weil Planung, Auftragssteuerung und Module ihn
  brauchen und die Ports dem Zugang von außen dienen. Sein Vertragstest liegt in einem Paket darunter. Er prüft
  jede Operation aus SPEC-033: Planen mit gültigem und unzulässigem Profil, Starten mit leerer Historie je
  Instanz, Verarbeiten mit Teilverbrauch und mit Grund bei null Fortschritt, getrennte Historie nach einer Lücke,
  Abschluss, Abbruch und Zurücksetzen. Zwei gleichzeitig laufende Instanzen beeinflussen einander nicht.
- Nur Testdateien importieren diese Pakete, das prüft das Review.

**Ausnahmen.** Sie stehen nur im Profil, möglichst auf eine Datei oder einen Linter begrenzt, und beginnen mit
einem Kommentar `# Why:`. Testdateien sind von Komplexität, Funktionslänge, `noctx`, `unparam` sowie
ungenutzten Parametern und Empfängern ausgenommen. Dieselbe Ausnahme gilt für die Pakete der Vertragstests, deren
Code nicht in Testdateien liegt. `ireturn` erlaubt die Schnittstellen der Portpakete und den Modulvertrag, damit
eine Zustandsfabrik ihn zurückgeben darf. Auf Standardausgabe und Standardfehler greift nur `src/bootstrap`
direkt zu. Eine höhere Schwelle für alle
Dateien braucht eine Folge-ADR.

**Ausführung.** golangci-lint läuft am Host. Seine Version ist gepinnt, mit der Prüfform `exakt` im
Umgebungsinventar und einer Zeile in der Liste der Pin-Stellen nach
[ADR-0004](0004-pruefung-der-sollwerte.md). Version und Prüfsumme je Architektur stehen in einer eigenen Datei neben
`d-check.mk`. Ein eigenes Target lädt das Archiv der Veröffentlichung, prüft es gegen die Prüfsumme und legt das
Programm unter `.harness/state/bin` ab. `repo.mk` stellt diese Ablage für alle Targets an den Anfang von `PATH`.
Docker, ein Paketmanager und eine Installation über Go sind dafür nicht nötig.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — SOLID als Vorgabe ohne Prüfung | kein Aufwand | Einhaltung bleibt Auslegung, Verstöße fallen nur im Review auf |
| B — Nur die Grundprüfung | wenige Fehlalarme | meldet Fehler, aber keine Anzeichen für schlechten Entwurf |
| C — Eigenes, strengeres Profil | auf Signalverarbeitung zugeschnitten, etwa kleinere Schnittstellen | Werte wären ohne Code geraten, eine Grenze von fünf Methoden läge unter den sieben Operationen des Modulvertrags in SPEC-033 |
| **D — Gemeinsames Profil mit Vertragstests** | erprobt, gleiche Regeln in allen Projekten, deckt jedes Prinzip mit einer Prüfung oder dem Review ab | Schwellen stammen nicht aus Signalverarbeitung, Vertragstests sind selbst zu schreiben |

## Konsequenzen

- Positiv: Entwurfsprobleme fallen beim Lauf auf, mit Datei und Zeile.
- Positiv: Ein neuer Adapter weist seine Austauschbarkeit mit dem vorhandenen Vertragstest nach.
- Negativ: Lange Rechenkerne können Schwellen überschreiten. Sie werden aufgeteilt oder erhalten eine
  begründete Ausnahme für diese Datei.
- Negativ: `gochecknoglobals` meldet auch Tabellen mit festen Koeffizienten als Paketvariable. Sie entstehen im
  Konstruktor oder in einer Funktion.
- Negativ: `cyclop` und `gocyclo` messen dasselbe und melden denselben Fall doppelt. Das gemeinsame Profil hat
  Vorrang vor der kürzeren Liste.
- Negativ: golangci-lint muss mit einer Go-Version gebaut sein, die mindestens der in `go.mod` entspricht. Beide
  Pins werden deshalb zusammen gehoben.
- Folgepflicht: Der erste Produktcode bringt Profil, Pin, Bezug, Targets, die Suche nach `//nolint` und die
  Festlegung in der Spezifikation mit.
- Folgepflicht: Der Vertragstest eines Ports kommt mit dessen erstem Adapter, der des Modulvertrags mit dem ersten
  Analysemodul.

## Fitness Function (falls maschinell prüfbar)

| Tooling | Regel | Make-Target |
|---|---|---|
| golangci-lint | Der Go-Code hat keinen Befund nach dem Profil. | besteht nicht, entsteht mit dem ersten Produktcode |
| golangci-lint | Das Profil entspricht dem Schema der gepinnten Version. | besteht nicht, entsteht mit dem ersten Produktcode |
| Textsuche | Keine Go-Datei enthält eine Direktive `//nolint`, auch keine begründete. | besteht nicht, entsteht mit dem ersten Produktcode |
| Go-Test | Jeder Adapter eines Driven Ports besteht dessen Vertragstest. | besteht nicht, entsteht mit dem ersten Produktcode |
| Go-Test | Jedes Analysemodul besteht den Vertragstest zu SPEC-033. | besteht nicht, entsteht mit dem ersten Produktcode |
| Go-Test | Ein unabhängiges Testmodul läuft nach seiner Registrierung, bestehende Detektoren bleiben unverändert. | besteht nicht, entsteht mit dem ersten Produktcode |

Gegenversuche sind eine Funktion über der Komplexitätsschwelle, eine Schnittstelle mit elf Methoden, eine
Direktive `//nolint` mit und ohne Begründung, ein Adapter, der den Portvertrag verletzt, und ein Modul, das nach
einer Lücke die alte Historie weiterführt: Jeder wird mit seiner Regel gemeldet. Die begründete Direktive meldet
nur die Textsuche, `nolintlint` lässt sie zu.

## Re-Evaluierungs-Trigger

- Mehr als drei Dateien mit Rechenkernen brauchen eine Ausnahme von derselben Schwelle.
- Ein Linter des Profils entfällt oder ändert seine Bedeutung in einer neuen Version von golangci-lint.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-30 | Proposed | — |
| 2026-12-30 | Accepted | — |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
Spätere Korrekturen oder Schärfungen entstehen als neue ADR mit
`Supersedes` (Baseline-Regelwerk `modul-04-adrs.md`
§Hard Rule für Accepted-ADRs).
