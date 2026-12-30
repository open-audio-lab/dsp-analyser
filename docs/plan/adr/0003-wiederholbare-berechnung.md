# ADR-0003: Wiederholbare Berechnung bei paralleler Ausführung

**Status:** Proposed

**Datum:** 2026-12-30

**Autor:** Dietmar Burkard (Entwurf mit Claude)

**Bezug:** [`LH-QA-05`](../../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit),
[`LH-QA-30`](../../../spec/lastenheft.md#lh-qa-30--profilinteroperabilität-und-reproduzierbarkeit),
[`LH-RB-02`](../../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build)

**Schärft:** [`SPEC-002`](../../../spec/specification.md#spec-002--audioblock),
[`SPEC-059`](../../../spec/specification.md#spec-059--deterministische-wiederholung-und-modultests),
[`LH-FA-51.a`](../../../spec/specification.md#lh-fa-51a--adaptive-auswahl-und-verfeinerung-von-hypothesen),
[`LH-FA-70.a`](../../../spec/specification.md#lh-fa-70a--modellierung-analoger-nichtidealitäten)

**Regeln:** Baseline-Regelwerk `modul-04-adrs.md` §Ziel-Form: ADR (MADR).

---

## Kontext

Gleiche Eingaben, Konfigurationen und Seeds liefern auf derselben Build- und Laufzeitumgebung identische
fachliche Ergebnisse. Die Spezifikation legt Float32 an den Blockgrenzen, eigene Seed-Zweige je Verwendung
und fortlaufende Budgetplätze vor dem parallelen Rendern fest. Offen sind das Zahlenformat innerhalb der
Berechnung, die Herkunft der Zufallsfolgen und die Regel für das Zusammenführen paralleler Ergebnisse.

Drei Eigenschaften von Go wirken darauf ein:

- Der Compiler darf Multiplikation und Addition ohne Zwischenrundung verschmelzen. Ob er es tut, hängt von der
  Zielarchitektur ab. Ergebnisse auf amd64 und arm64 können daher in den letzten Stellen abweichen.
- Die Iterationsreihenfolge einer Map und die Abschlussreihenfolge von Goroutinen sind nicht festgelegt.
- Die Dokumentation von `math/rand/v2` nennt keine Zusage, dass eine Folge über Go-Versionen gleich bleibt.

## Entscheidung

Wir wählen **float64 im Kern, abgeleitete Seed-Zweige und Zusammenführung in fester logischer Reihenfolge**.

- **Zahlenformat:** Audioblöcke tragen Float32. Berechnungen und Zustände verwenden float64. Gerundet wird
  einmal beim Schreiben in den Ausgabeblock.
- **Zufall:** Jede Verwendung erhält eine eigene PCG-Quelle aus `math/rand/v2`. Ihr Startwert entsteht per
  SHA-256 aus Auftragsseed, Verwendungszweck und den stabilen Kennungen, etwa Patch, Modul, Stimme und
  Kornindex. Die globale Quelle des Pakets und die Uhrzeit sind als Zufallsquelle ausgeschlossen.
- **Parallelität:** Parallele Teilaufgaben erhalten vor dem Start eine fortlaufende Nummer und schreiben in
  einen eigenen Ergebnisplatz. Summen, Ranglisten und Ausgaben entstehen danach in der Reihenfolge dieser
  Nummern. Maps werden vor einer Ausgabe oder Summe nach Schlüssel sortiert.
- **Plattformen:** Identität gilt je Zielarchitektur und gepinnter Go-Version. `GOAMD64` ist auf `v1`
  festgelegt. Zwischen amd64 und arm64 gelten die fachlichen Toleranzen der Qualitätsziele.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — Keine Festlegung | kein Aufwand vorab | Abweichungen hängen von der Ablaufplanung ab und sind schwer nachzustellen |
| B — Kern nur mit einer Goroutine | Reihenfolge ist ohne Zusatzregel fest | Hypothesensuche nutzt nur einen Prozessorkern, das Zeitbudget wird schlechter genutzt |
| C — Float32 im gesamten Kern | halber Speicherbedarf je Wert | Rundungsfehler wachsen in rekursiven Filtern und langen Summen, Referenzrechnungen verlangen doppelte Genauigkeit |
| D — Identität über alle Architekturen | ein Sollwert für amd64 und arm64 | jede Multiplikation vor einer Addition braucht eine erzwungene Rundung, auch `math` rechnet je Architektur verschieden |
| **E — float64, Seed-Zweige, feste Reihenfolge** | parallele Läufe sind identisch, der Umfang der Zusage entspricht dem Lastenheft | mehr Speicher je Zustand, Ergebnisplätze und Sortierung kosten Laufzeit |

## Konsequenzen

- Positiv: Die Zahl der Prozessorkerne ändert das fachliche Ergebnis eines vollständigen Laufs nicht.
- Positiv: Ein zusätzliches Modul verschiebt die Zufallsfolgen der übrigen Module nicht.
- Negativ: Zustände und Zwischenpuffer belegen gegenüber Float32 den doppelten Speicher und zählen gegen die
  Grenzen aus [`SPEC-026`](../../../spec/specification.md#spec-026--betriebsgrenzen).
- Negativ: Ein Wechsel der Go-Version kann Ergebnisse in den letzten Stellen ändern und ist als Änderung der
  Umgebung zu behandeln.
- Folgepflicht: Seed-Ableitung und Zusammenführung liegen in je einem gemeinsamen Paket. Feste Sollwerte der
  Zufallsfolgen machen eine Änderung durch eine neue Go-Version sichtbar.

## Fitness Function (falls maschinell prüfbar)

| Tooling | Regel | Make-Target |
|---|---|---|
| Go-Test | Derselbe Auftrag liefert mit `GOMAXPROCS` 1 und 4 nach dem Vergleich aus SPEC-059 dieselben fachlichen Daten. | besteht nicht, entsteht mit dem ersten Produktcode |
| Go-Test | Die ersten Werte der Zufallsfolge zu festen Kennungen stimmen mit abgelegten Sollwerten überein. | besteht nicht, entsteht mit dem ersten Produktcode |
| Importprüfung | `math/rand/v2` wird nur im Paket der Seed-Ableitung importiert, `math/rand` nirgends. | besteht nicht, entsteht mit dem ersten Produktcode |

## Re-Evaluierungs-Trigger

- Eine Messung zeigt, dass float64 eine Speicher- oder Zeitgrenze des Lastenhefts verletzt.
- Der Sollwerttest der Zufallsfolge schlägt nach einem Wechsel der Go-Version fehl.
- Eine Anforderung verlangt identische Ergebnisse über Architekturen hinweg.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-30 | Proposed | — |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
Spätere Korrekturen oder Schärfungen entstehen als neue ADR mit
`Supersedes` (Baseline-Regelwerk `modul-04-adrs.md`
§Hard Rule für Accepted-ADRs).
