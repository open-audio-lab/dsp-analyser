# ADR-0001: Schichten als Go-Pakete in einem Modul

**Status:** Accepted

**Datum:** 2026-12-30

**Autor:** Dietmar Burkard (Entwurf mit Claude)

**Bezug:** [`LH-RB-01`](../../../spec/lastenheft.md#lh-rb-01--programmiersprache),
[`LH-FA-08`](../../../spec/lastenheft.md#lh-fa-08--ergebnisse-bereitstellen),
[`LH-QA-06`](../../../spec/lastenheft.md#lh-qa-06--wartbarkeit)

**Schärft:** [Architektur §2, Hexagonale Architektur](../../../spec/architecture.md#hexagonale-architektur),
[`SPEC-022`](../../../spec/specification.md#spec-022--bibliothek-und-cli)

**Regeln:** Baseline-Regelwerk `modul-04-adrs.md` §Ziel-Form: ADR (MADR).

---

## Kontext

Die Architektur legt Bereiche unter `src/` und ihre zulässigen direkten Abhängigkeiten fest. Offen ist, wie
diese Bereiche auf Go-Module und Go-Pakete abgebildet werden, welche Pakete Anwendungen importieren dürfen
und welches Werkzeug die Abhängigkeitsregeln prüft.

Zwei Eigenschaften von Go prägen die Wahl. Der Compiler verbietet Importzyklen, kennt aber keine Schichten.
Ein Verzeichnis `internal` sperrt Importe von außerhalb des übergeordneten Verzeichnisbaums, unterscheidet
innerhalb dieses Baums jedoch nicht zwischen den Schichten.

Die Bibliotheksfassade ist ein Driving Adapter und darf nur Driving Ports und Modell importieren. Einen
betriebsbereiten Analyser kann deshalb nur `src/bootstrap` liefern.

## Entscheidung

Wir wählen **ein Go-Modul mit den Verzeichnissen der Architektur als Paketbaum und einer geprüften Liste
erlaubter Importkanten**.

- `go.mod` liegt im Wurzelverzeichnis. Die Paketpfade folgen den Bereichen aus Architektur §2.
- Öffentliche API sind die Bibliotheksfassade unter `src/adapters/driving`, die von ihr verwendeten Typen
  aus `src/hexagon/model` und die Konstruktoren unter `src/bootstrap`. Alle übrigen Pakete tragen im
  Paketkommentar den Hinweis, dass sie nicht zur API gehören.
- Neue Analysemodule entstehen in diesem Repo. Der Modulvertrag nach
  [`SPEC-033`](../../../spec/specification.md#spec-033--blockübergaben-und-modulbindung) und sein Vertragstest
  sind dokumentiert, gehören aber nicht zur öffentlichen API.
- Konstruktoren liegen in importierbaren Paketen. Startprogramme (`package main`) liegen in eigenen
  Unterverzeichnissen von `src/bootstrap` und gehören damit zur selben Schicht. Sie enthalten keine
  Fachlogik und rufen nur Konstruktor und Driving Adapter auf.
- Die Kanten zwischen den Schichten prüft `a-check` gegen eine Konfiguration, die die Tabelle aus
  Architektur §2 abbildet. Jede Komponente aus ARC-003 bis ARC-011 erhält unter `src/hexagon/services` ein
  eigenes Paket, damit auch die Kanten zwischen den Diensten prüfbar sind.
- `a-check` läuft am Host ohne Docker. Ein eigenes Skript holt das Binary nach dem Muster von
  `tools/harness/dcheck-fetch.sh` aus dem Image und prüft jede Schicht gegen den gepinnten Digest. Version und
  Digest stehen in einer eigenen Datei neben `d-check.mk`.
- Ein Go-Test findet die Importe aller Go-Dateien des Repos mit `go/parser` und vergleicht ihre Quellzeilen mit
  der Form, die `a-check` sicher erkennt. Er liegt in einer Testdatei unter `src/bootstrap`. Zulässig sind nur diese
  ganzen Zeilen, jede Abweichung ist ein Befund:
  - einzeln `import "pfad"` oder `import alias "pfad"`, ohne Einrückung
  - als Gruppe die Zeile `import (`, je Import eine Zeile `"pfad"` oder `alias "pfad"` und die Zeile `)`. Nur die
    Importzeilen dürfen eingerückt sein. Dazwischen sind Leerzeilen und Zeilen mit `//`-Kommentar erlaubt.
  - Zwischen den Teilen steht genau ein Leerzeichen. Am Zeilenende darf ein `//`-Kommentar folgen.
  - Der Pfad enthält keinen Rückstrich. Der Alias besteht aus ASCII-Buchstaben, Ziffern und Unterstrich oder ist
    ein Punkt.
  - Die Paketzeile enthält nur `package`, den Namen und höchstens einen `//`-Kommentar.

## Verglichene Alternativen

**Paketschnitt**

| Option | Pro | Contra |
|---|---|---|
| A — Keine Festlegung, Schnitt entsteht mit dem Code | kein Aufwand vorab | Schichtverstöße fallen erst im Review auf, spätere Umzüge ändern Importpfade der Anwender |
| B — Ein Go-Modul je Schicht | Abhängigkeiten stehen in jeder `go.mod` | mehrere Versionen in einem Repo, Änderungen über Schichten hinweg brauchen abgestimmte Stände |
| C — Kern unter `internal`, Fassade außerhalb | der Compiler sperrt fremde Importe | weicht von den Pfaden der Architektur ab, prüft die Schichten untereinander nicht |
| **D — Ein Modul, Pfade der Architektur, geprüfte Kanten** | Architektur und Code tragen dieselben Pfade, jede Kante ist prüfbar | nicht öffentliche Pakete sind technisch importierbar, ein weiteres Werkzeug ist zu pinnen |

**Prüfwerkzeug für die Kanten**

| Option | Pro | Contra |
|---|---|---|
| A — Nur Review | kein Werkzeug | Verstöße fallen spät oder gar nicht auf |
| B — `depguard` über golangci-lint | verbreitet, ein Linter wird für den Go-Code ohnehin gebraucht | Regeln sind Verbotslisten je Dateimuster, die Schichttabelle ist darin nur indirekt lesbar |
| C — Eigener Test auf Basis von `go list` | exakter Importgraph aus dem Go-Werkzeug, kein weiterer Pin | Regelformat, Meldungen und Gegenproben sind selbst zu schreiben und zu pflegen |
| **D — `a-check`** | Schichten und erlaubte Kanten stehen wie in Architektur §2 in einer Konfiguration, nicht zugeordnete Pakete werden gemeldet, Bezug ohne Docker ist erprobt | liest Importe mit Textheuristik und übersieht zwei Schreibweisen, gibt keine Version aus |

Option C bleibt der Ersatz, falls `a-check` die Bedingungen des Re-Evaluierungs-Triggers nicht erfüllt.

## Konsequenzen

- Positiv: Ein Verstoß gegen die Schichtung wird als Import mit Datei und Zeile sichtbar.
- Positiv: Eine neue Komponente braucht ein Paket und einen Eintrag in der Kantenliste.
- Negativ: Die Grenze der öffentlichen API ist eine Zusage im Kommentar, kein Compilerfehler.
- Negativ: `a-check` liest Importe mit Textheuristiken. Einen Import in Backticks, eine Importgruppe in
  einer Zeile, zwei Anweisungen in einer Zeile, einen Alias mit Umlaut und fehlenden Leerraum vor dem Pfad
  übersieht es. Der Go-Test zur Importform
  weist diese Schreibweisen ab. Dynamisch erzeugter Code bleibt außerhalb der Prüfung.
- Negativ: `a-check` v0.26.0 gibt keine Version aus. Der Abgleich nach [ADR-0004](0004-pruefung-der-sollwerte.md)
  vergleicht Versionen und braucht dafür eine Ergänzung: die Prüfsumme des Binarys oder eine Version, die
  `a-check` künftig selbst meldet.
- Folgepflicht: Der erste Produktcode bringt `a-check` mit Pin, Bezugsskript, Konfiguration, Make-Target und
  Abgleich des Pins mit.
- Folgepflicht: Der Go-Test zur Importform kommt mit derselben Änderung wie `a-check`. Gegenproben belegen, dass er
  jede unten als nicht gemeldet geführte Schreibweise abweist.

## Fitness Function (falls maschinell prüfbar)

| Tooling | Regel | Make-Target |
|---|---|---|
| `a-check` | Jeder projektinterne Import entspricht einer zulässigen Kante aus Architektur §2. Jedes Paket unter `src/` gehört zu genau einer Schicht. | besteht nicht, entsteht mit dem ersten Produktcode |
| Go-Test mit `go/parser` | Jeder Import steht in der Form, die `a-check` sicher erkennt. | besteht nicht, entsteht mit dem ersten Produktcode |

**Erprobung** vom 2026-12-30 mit `a-check` v0.26.0 (Digest `sha256:dee4e097…81db`) am Host, bezogen ohne Docker. Die
Regeln bildeten Architektur §2 mit neun Diensten ab, geprüft wurden Beispielbäume außerhalb des Repos:

| Fall | Ergebnis |
|---|---|
| Nur erlaubte Importe | kein Befund |
| Modell, Port oder Dienst importiert eine äußere Schicht | gemeldet |
| Driving Adapter importiert Dienst oder Driven Port, Driven Adapter importiert Driving Port | gemeldet |
| Adapter importiert anderen Adapter | gemeldet |
| Dienst importiert einen nicht erlaubten Dienst | gemeldet |
| Adapter oder Dienst importiert `src/bootstrap` | gemeldet |
| Neuer Dienst oder anderes Paket ohne Schicht | gemeldet |
| Verbotener Import mit Alias oder in einer Testdatei | gemeldet |
| Importpfad nur in einem Kommentar | kein Befund |
| Verbotener Import in Backticks | **nicht gemeldet** |
| Verbotener Import in einer einzeiligen Gruppe | **nicht gemeldet** |
| Verbotener Import hinter der Paketzeile in derselben Zeile | **nicht gemeldet** |
| Verbotener Import mit Alias `größe` | **nicht gemeldet** |
| Verbotener Import ohne Leerraum vor dem Pfad | **nicht gemeldet** |

Ein weiterer Lauf vom selben Tag kombinierte Anführungszeichen, Alias, Leerraum, Kommentare, Zeilenumbrüche und
Gruppenformen eines verbotenen Imports zu 23.484 Schreibweisen, darunter auch ungültiges Go. 301 davon sind nach der
oben festgelegten Form zulässig, und `a-check` meldete jede davon. Die Form war dabei als regulärer Ausdruck
nachgebildet, der Go-Test besteht noch nicht.

## Re-Evaluierungs-Trigger

- `a-check` lässt sich nicht mehr ohne Docker beziehen.
- `a-check` übersieht eine verbotene Kante, und der Go-Test zur Importform lässt ihre Schreibweise zu.
- Eine Anwendung importiert ein Paket außerhalb der öffentlichen API.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-30 | Proposed | — |
| 2026-12-30 | Accepted | — |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
Spätere Korrekturen oder Schärfungen entstehen als neue ADR mit
`Supersedes` (Baseline-Regelwerk `modul-04-adrs.md`
§Hard Rule für Accepted-ADRs).
