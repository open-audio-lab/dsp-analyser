# ADR-0003: Wiederholbare Berechnung bei paralleler Ausführung

**Status:** Accepted

**Datum:** 2026-12-30

**Autor:** Dietmar Burkard (Entwurf mit Claude)

**Bezug:** [`LH-QA-05`](../../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit),
[`LH-QA-30`](../../../spec/lastenheft.md#lh-qa-30--profilinteroperabilität-und-reproduzierbarkeit),
[`LH-RB-02`](../../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build),
[ADR-0001](0001-schichten-und-go-pakete.md)

**Schärft:** [`SPEC-002`](../../../spec/specification.md#spec-002--audioblock),
[`SPEC-059`](../../../spec/specification.md#spec-059--deterministische-wiederholung-und-modultests),
[`LH-FA-51.a`](../../../spec/specification.md#lh-fa-51a--adaptive-auswahl-und-verfeinerung-von-hypothesen),
[`LH-FA-70.a`](../../../spec/specification.md#lh-fa-70a--modellierung-analoger-nichtidealitäten),
[`SPEC-001`](../../../spec/specification.md#spec-001--modulprofil-und-auftrag),
[`SPEC-110`](../../../spec/specification.md#spec-110--projektdatei),
[Architektur §2, Hexagonale Architektur](../../../spec/architecture.md#hexagonale-architektur)

**Regeln:** Baseline-Regelwerk `modul-04-adrs.md` §Ziel-Form: ADR (MADR).

---

## Kontext

Gleiche Eingaben, Konfigurationen und Seeds liefern auf derselben Build- und Laufzeitumgebung identische
fachliche Ergebnisse. Die Spezifikation legt Float32 an den Blockgrenzen, eigene Seed-Zweige je Verwendung
und fortlaufende Budgetplätze vor dem parallelen Rendern fest. Offen sind das Zahlenformat innerhalb der
Berechnung, die Herkunft der Zufallsfolgen und die Regel für das Zusammenführen paralleler Ergebnisse.

Vier Eigenschaften von Go wirken darauf ein:

- Der Compiler darf Multiplikation und Addition ohne Zwischenrundung verschmelzen. Ob er es tut, hängt von der
  Zielarchitektur ab. Ergebnisse auf amd64 und arm64 können daher in den letzten Stellen abweichen.
- Einzelne Funktionen aus `math`, etwa `math.Exp` auf amd64, wählen ihren Rechenweg zur Laufzeit nach den
  Fähigkeiten der CPU. Dasselbe Programm kann daher auf zwei CPU-Modellen verschiedene letzte Stellen liefern.
- Die Iterationsreihenfolge einer Map und die Abschlussreihenfolge von Goroutinen sind nicht festgelegt.
- Die Dokumentation von `math/rand/v2` nennt keine Zusage, dass eine Folge über Go-Versionen gleich bleibt.

## Entscheidung

Wir wählen **float64 im Kern, abgeleitete Seed-Zweige und Zusammenführung in fester logischer Reihenfolge**.

- **Zahlenformat:** Audioblöcke tragen Float32. Berechnungen und Zustände verwenden float64. Gerundet wird
  einmal beim Schreiben in den Ausgabeblock. Das Paket der Umwandlung liest aus einem Block nach float64 und
  schreibt aus float64 in einen Block, andere Ziele in Float32 bietet es nicht an. Verzögerungsspeicher und
  Verläufe halten float64. Blöcke puffern nur ARC-004 und ARC-005, die darauf nicht rechnen.
- **Zufall in Berechnungen:** Jede Verwendung in Analyse, Suche, Rendering und Messanregung erhält eine eigene
  PCG-Quelle aus `math/rand/v2`. Die globale Quelle des Pakets und die Uhrzeit sind hier als Zufallsquelle
  ausgeschlossen.
- **Gebundene Seeds:** Der Auftrag bindet seine Seeds nach
  [`SPEC-001`](../../../spec/specification.md#spec-001--modulprofil-und-auftrag) je Seedkennung, wie sie
  [`SPEC-110`](../../../spec/specification.md#spec-110--projektdatei) in `seeds` führt.
  Der Verwendungszweck nennt genau eine Seedkennung. Projektdatei und Modellexport führen Seedkennung und
  gebundenen Wert, nicht den abgeleiteten Startwert.
- **Seed-Ableitung:** Die Felder sind in fester Folge die Kennung `dsp-seed-v1`, die Seedkennung, der gebundene
  Seed, der Verwendungszweck und die stabilen Kennungen in der Reihenfolge, die der Verwendungszweck
  festlegt, etwa Patch, Modul, Stimme und Kornindex. Jedes Feld ist UTF-8-Text, Ganzzahlen stehen dezimal ohne führende
  Nullen. Vor jedem Feld steht seine Bytelänge als vorzeichenlose 64-Bit-Zahl, höchstwertiges Byte zuerst.
  Über diese Bytefolge läuft SHA-256. Die Bytes 0 bis 7 bilden den ersten, die Bytes 8 bis 15 den zweiten
  Startwert der PCG-Quelle, jeweils mit dem höchstwertigen Byte zuerst.
- **Zugangsdaten:** Startcode und Sitzungstoken nach
  [`SPEC-067`](../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156)
  stammen aus `crypto/rand` und fallen nicht unter die Seed-Regel.
- **Parallelität:** Die Zerlegung in Teilaufgaben folgt ausschließlich aus Auftrag und Daten. Kernzahl,
  `GOMAXPROCS` und Auslastung bestimmen nur, wie viele Teilaufgaben gleichzeitig laufen. Jede Teilaufgabe
  erhält vor dem Start eine fortlaufende Nummer und schreibt in einen eigenen Ergebnisplatz. Summen,
  Ranglisten und Ausgaben entstehen danach in der Reihenfolge dieser Nummern. Maps werden vor einer Ausgabe
  oder Summe nach Schlüssel sortiert.
- **Plattformen:** Identität gilt für dasselbe Programm auf derselben Laufzeitumgebung einschließlich
  CPU-Modell. `GOAMD64` ist auf `v1` festgelegt, damit der Compiler auf amd64 für jede CPU denselben Code
  erzeugt. Zwischen verschiedenen CPU-Modellen und Architekturen gelten die fachlichen Toleranzen der
  Qualitätsziele.
- **Ort:** Seed-Ableitung, Zerlegung mit Zusammenführung und Umwandlung zwischen Float32 und float64 liegen
  in je einem Paket unter `src/hexagon/model`. Dienste und Adapter dürfen das Modell nach Architektur §2
  importieren, auch das Messlabor. Die drei Pakete greifen auf keine Dateien, Geräte oder Dienste zu.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — Keine Festlegung | kein Aufwand vorab | Abweichungen hängen von der Ablaufplanung ab und sind schwer nachzustellen |
| B — Kern nur mit einer Goroutine | Reihenfolge ist ohne Zusatzregel fest | Hypothesensuche nutzt nur einen Prozessorkern, das Zeitbudget wird schlechter genutzt |
| C — Float32 im gesamten Kern | halber Speicherbedarf je Wert | Rundungsfehler wachsen in rekursiven Filtern und langen Summen, Referenzrechnungen verlangen doppelte Genauigkeit |
| D — Identität über alle CPU-Modelle und Architekturen | ein Sollwert für alle Rechner | jede Multiplikation vor einer Addition braucht eine erzwungene Rundung, die betroffenen Funktionen aus `math` sind durch eigene zu ersetzen |
| **E — float64, Seed-Zweige, feste Reihenfolge** | parallele Läufe sind identisch, der Umfang der Zusage entspricht dem Lastenheft | mehr Speicher je Zustand, Ergebnisplätze und Sortierung kosten Laufzeit |

## Konsequenzen

- Positiv: Die Zahl der Prozessorkerne ändert das fachliche Ergebnis eines vollständigen Laufs nicht.
- Positiv: Ein zusätzliches Modul verschiebt die Zufallsfolgen der übrigen Module nicht.
- Negativ: Zustände und Zwischenpuffer belegen gegenüber Float32 den doppelten Speicher und zählen gegen die
  Grenzen aus [`SPEC-026`](../../../spec/specification.md#spec-026--betriebsgrenzen).
- Negativ: Ein Wechsel der Go-Version oder des CPU-Modells kann Ergebnisse in den letzten Stellen ändern und
  ist als Änderung der Umgebung zu behandeln. Vergleiche auf Identität brauchen denselben Rechnertyp.
- Negativ: Das Modell enthält neben Fachtypen drei Pakete mit Rechenregeln, die mehrere Schichten brauchen.
- Folgepflicht: Feste Sollwerte der Zufallsfolgen machen eine Änderung durch eine neue Go-Version sichtbar.

## Fitness Function (falls maschinell prüfbar)

| Tooling | Regel | Make-Target |
|---|---|---|
| Go-Test | Derselbe Auftrag liefert mit `GOMAXPROCS` 1, 3 und 4 nach dem Vergleich aus SPEC-059 dieselben fachlichen Daten. | besteht nicht, entsteht mit dem ersten Analysemodul |
| Go-Test | Die ersten Werte der Zufallsfolge zu festen Kennungen stimmen mit abgelegten Sollwerten überein. Modul „1“ mit Stimme „12“ und Modul „11“ mit Stimme „2“ ergeben verschiedene Folgen. | besteht nicht, entsteht mit der Seed-Ableitung |
| Importprüfung | `math/rand/v2` wird nur im Paket der Seed-Ableitung importiert, `math/rand` nirgends. | `make test`, weist bis zur Seed-Ableitung beide ab |
| Typprüfung mit `go/types` | Unter `src/hexagon` gibt es außerhalb des Pakets der Umwandlung keine Rechenoperation mit einem Operanden, dessen zugrunde liegender Typ `float32` oder `complex64` ist, und keine Umwandlung in diese Typen. Das gilt auch für abgeleitete und benannte Typen sowie für Typparameter, die sie zulassen. | `make test` |
| Typprüfung mit `go/types` | Unter `src/hexagon/services` enthält der Typ keiner Variablen und keines Feldes `float32` oder `complex64`, ausgenommen die Blocktypen des Modells. Im übrigen Kern gilt das für Felder und Paketvariablen außerhalb des Pakets des Audioblocks. Felder und Paketvariablen mit Blocktyp gibt es nur in den Paketen von ARC-004 und ARC-005, im Paket des Audioblocks und als Felder in Ports, die ihn übergeben. | `make test` |
| Typprüfung mit `go/types` | Unter `src/hexagon` werden `runtime.NumCPU` und `runtime.GOMAXPROCS` nur im Paket der Zerlegung verwendet. | `make test`, weist sie bis zur Zerlegung überall ab |
| Auswertung von `go version -m` | Das gebaute amd64-Programm nennt `GOAMD64=v1` und die gepinnte Go-Version. | `make core-check` und `make full-check` |

Die Typprüfung wertet den ermittelten Typ jedes Ausdrucks aus, nicht seinen Namen im Quelltext.
Gegenversuche sind ein Filterzustand, der seinen Typ aus einem Blockwert ableitet, und ein Echo, das seinen
Verlauf als `[]float32` führt: Beide werden gemeldet. Lesen und Schreiben über das Paket der Umwandlung bleibt
ohne Befund. Eine lokale Blockvariable, die eine Schleife als Speicher missbraucht, erfasst die Prüfung nicht,
dafür bleibt das Review zuständig.

## Erprobung

Audioblock und Umwandlung bestehen als Pakete `audio` und `umwandlung` unter `src/hexagon/model`. Die Regeln oben
sind mit der Standardbibliothek prüfbar, ein Fremdmodul braucht es nicht. Zulässiger Code mit Block, Umwandlung und
Port bleibt ohne Befund, beide Gegenversuche werden gemeldet.

- Vergleiche in Float32 gelten nicht als Rechenoperation, weil sie kein gerundetes Ergebnis liefern.
- In den Diensten meldet die Prüfung jeden Ausdruck, dessen Typ Float32 enthält, nicht nur Variablen und Felder. Ein
  Verlauf in einer Variablen vom Typ `any` fällt damit auf.
- Das Paket der Umwandlung bietet nach außen nur Namen an, die die Prüfung mit ihrer Signatur führt.
- Dienste erreichen Float32 nicht und können einen Block daher nicht selbst zusammensetzen. Das Paket der Umwandlung
  legt ihn deshalb aus Kopf und float64-Werten an. Zeitaufbereitung und Rendering brauchen das bei jedem Wechsel von
  Rate oder Blocklänge.
- Ein Verlauf in Float32 fällt auch im Modell auf, weil er dort als Feld oder Paketvariable steht. Hinter einer
  Schnittstelle bleibt er unerkannt.
- Assembler, native Dateien und Go-Dateien, die kein Lauf prüft, sind im Kern Befunde.
- Reflexion, `unsafe` und Float32 aus Funktionen der Standardbibliothek außer `math.Float32frombits` erkennt die
  Rechenregel nicht. In den Diensten fällt davon auf, was dort als Float32 ankommt.

Offen sind die Wiederholung mit verschiedenen Werten von `GOMAXPROCS`, die Seed-Ableitung und die Rechenzeit in
float64.

## Re-Evaluierungs-Trigger

- Eine Messung zeigt, dass float64 eine Speicher- oder Zeitgrenze des Lastenhefts verletzt.
- Der Sollwerttest der Zufallsfolge schlägt nach einem Wechsel der Go-Version fehl.
- Eine Anforderung verlangt identische Ergebnisse über CPU-Modelle oder Architekturen hinweg.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-30 | Proposed | — |
| 2026-12-31 | Accepted | — |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
Spätere Korrekturen oder Schärfungen entstehen als neue ADR mit
`Supersedes` (Baseline-Regelwerk `modul-04-adrs.md`
§Hard Rule für Accepted-ADRs).
