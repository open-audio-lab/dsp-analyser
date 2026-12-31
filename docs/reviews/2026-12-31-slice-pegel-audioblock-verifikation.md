# Verifikation: slice-pegel-audioblock — 2026-12-31

**Gegenstand:** `slice-pegel-audioblock`, Commit `592c3e4` auf `main`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADR · **Modell:** claude-opus-5-6

**Bezug:** [LH-FA-27](../../spec/lastenheft.md#lh-fa-27--einheitlicher-audio-datenvertrag),
[LH-QA-05](../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit),
[LH-QA-06](../../spec/lastenheft.md#lh-qa-06--wartbarkeit),
[ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) (`Proposed`),
[SPEC-002](../../spec/specification.md#spec-002--audioblock),
[SPEC-046](../../spec/specification.md#spec-046--zeitauflösung-medien-und-zustandsgrenzen)

**Umgebung:** linux/amd64, Kopie außerhalb des Arbeitsbaums mit 2 GB Speichergrenze, alle Läufe über `make`. Die vier
in der Kopie gebauten Programme haben dieselben Prüfsummen wie die unter `bin/` im Repo.

## Ergebnis

Die drei Liefer-Punkte sind erfüllt. V-1 und V-2 (MEDIUM) betreffen die Erprobung und sollten dem Auftraggeber
vorliegen, bevor er über [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) entscheidet.

| Punkt | Urteil | Beleg |
|---|---|---|
| 1: Audioblock und Lücke | erfüllt | Abschnitte „Nachgerechnet“ und „Gegenproben am Modell“, dazu V-4 |
| 2: Umwandlung | erfüllt | Abschnitte „Nachgerechnet“ und „Gegenproben am Modell“ |
| 3: Prüfungen der Fitness Function | erfüllt | Abschnitt „Fitness Function“. Beide Gegenversuche der ADR sind rot, Lücken in V-1 bis V-3 |
| Doku-Update | erfüllt | `harness/sensors/zahlenformat.md` mit Vertrag und Grenze, `harness/README.md` §Sensors verweist darauf |
| `make gates` | grün laut Nachweis | Der Nachweis im Repo nennt `592c3e4`. Nicht wiederholt |

## Nachgerechnet

Eigene Tests in der Kopie über `make test`. Sollwerte der Quellzeit stammen aus einer Rechnung mit exakten Brüchen in
Python.

| Gegenstand | Ergebnis |
|---|---|
| Umrechnung auf die Quellzeit | 8400 Fälle stimmen in ganzem Frame und Anteil exakt: alle Paare aus zehn Raten mit Randwerten, dazu 3000 zufällige |
| Wertebereich der Umrechnung | Das Ergebnis liegt zwischen −24 · 2^56 und 25 · 2^56 und passt in int64. 2^56 Frames sind bei 192 kHz rund 11 893 Jahre, die Angabe „über 10 000“ stimmt |
| Rate und Quellrate | 8000, 8001, 191 999 und 192 000 angenommen, 0, 7999 und 192 001 abgelehnt |
| Blocklänge | 1, 127, 128, 8191 und 8192 angenommen, 0 und 8193 abgelehnt |
| Position | Ende genau bei 2^56 angenommen, ein Frame weiter abgelehnt. Ebenso Lücke, Ursprung und Laufzeit, auch bei den Grenzen von int64 |
| Ort eines Fehlers | NaN im letzten Frame des achten Kanals nennt Kanal 7 und Frame 2^56 − 1 |
| Grenze von Float32 | Der größte Wert unter 2^128 − 2^103 wird zu ±MaxFloat32, der Wert selbst wird abgelehnt, der Block bleibt unverändert |
| Hin- und Rückwandlung | 2550 Bitmuster über alle endlichen Exponenten und beide Vorzeichen bitgenau |

## Gegenproben am Modell

Je eine Änderung am Produktcode, `make test` jeweils rot mit passender Meldung.

| Zusage | Änderung | Meldung |
|---|---|---|
| Nicht endliche Samples | NaN nicht geprüft | „kein Eingabefehler“ |
| Höchstens 8192 Frames | Grenze 8193 | „Block trotz Ablehnung“ beim zu langen Block |
| Gleich lange Kanäle | Vergleich nur auf „länger“ | „Block trotz Ablehnung“ bei ungleich langen Kanälen |
| Frame im Abschnitt | Startframe nicht addiert | Soll Frame 105, Ist Frame 5 |
| Zielblock unverändert | Prüfen und Schreiben in einer Schleife | `TestSchreibenAbgelehnt` rot bei NaN, unendlich und zu großem Wert |
| Überlauf in Float32 | Unendlich nicht geprüft | „Block verändert: [5 +Inf]“ |
| Werte außerhalb von −1 bis +1 | Beim Lesen begrenzt | Soll 1,5, Ist 1 |

## Fitness Function

Eigene Pakete unter den echten Pfaden der Kopie, geprüft mit `make test`, die Bauangaben mit `make core-check` und
`make full-check`.

| Zeile der ADR | Verstoß rot | Umweg rot |
|---|---|---|
| Importe | `math/rand` in einem Adapter, zugleich als Umweg mit `//go:build ignore` | `math/rand/v2` mit anderem Namen in einer Testdatei |
| Rechnung in Float32 | `a-b` in einer Datei nur für arm64 | `*=` mit abgeleitetem Typparameter, Umwandlung über einen lokalen Alias eines benannten Typs |
| Float32 in Diensten | Gegenversuch Echo mit `[]float32`, Zeiger und Map in der Steuerung | Gegenversuch Filterzustand aus einem Blockwert, eigener Typ `B audio.Block` |
| Block in Feld oder Paketvariable | Paketvariable im Renderer, deren Typ aus dem Modell einen Block enthält | Feld `atomic.Pointer[audio.Block]` in den Signaloperatoren |
| Ziele der Umwandlung | nur in der mitgelieferten Gegenprobe | Nicht exportierter Puffertyp als Rückgabe |
| Kernzahl | nur in der mitgelieferten Gegenprobe | `GOMAXPROCS` in einem Port, Import mit Punkt, Aufruf in einem Funktionswert |
| Bauangaben | `GOAMD64=v3` im Skript | Wert nur am Bauaufruf gesetzt (Core v2, Full v3), `GOARM64=v9.0`, falsche Architektur, Go mit eingeschaltetem Experiment |

**Zulässiger Code bleibt grün:** Pegelmodul mit Lesen, Rechnen in float64 und Schreiben, generische Funktion für
float64 und int64, Auswertung von Eingabefehler und Quellzeit, Port mit Block und Lücke, Warteschlange aus Blöcken in
der Steuerung, Testdatei mit Rechnung in Float32. Nicht grün bleiben die Fälle in V-1 und V-5.

**Noch offen laut Slice:** Zufallsfolge und Wiederholung mit `GOMAXPROCS`. Die ADR nennt beide als „besteht nicht“.

## Plan gegen Code

| Zeile aus §3 | Urteil |
|---|---|
| `src/hexagon/model` | umgesetzt in `audio` und `umwandlung` |
| `src/bootstrap` | umgesetzt. Die Typermittlung der Core-Prüfung ist verallgemeinert und wird mitverwendet |
| Testdateien des Modells | umgesetzt |
| Prüflinge der Typprüfung | umgesetzt, Verstöße, Umwege und zulässige Beispiele in `zahlenprobe_test.go` |
| `core-check.sh` und `full-check.sh` | umgesetzt über das gemeinsame Skript `programm-check.sh`, das nicht im Plan steht. Gelesen wird die Datei unter `bin/` |
| [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) | umgesetzt, Abschnitt „Erprobung“ und Spalte der Targets |

Nicht im Plan, aber passend: SPEC-113, SPEC-116 und SPEC-118 beschreiben die neuen Prüfungen. Die Ausschlüsse aus §1
sind eingehalten. Der Test verwendet kein Fremdmodul, die Rückführung dafür greift nicht.

## Befunde

| ID | Kategorie | Befund | Pfad | Vorschlag |
|---|---|---|---|---|
| V-1 | MEDIUM | Kein Dienst kann einen neuen Block anlegen. `audio.NeuerBlock(k, nil)` in der Zeitaufbereitung ist rot, weil schon die Signatur Float32 enthält, und die Umwandlung schreibt nur in vorhandene Blöcke. Betroffen sind ein unverbrauchter Rest nach SPEC-033, das eigene Raster der Zeitaufbereitung und jede Ausgabe des Renderers. Die ADR verbietet das nicht, das Gate ist hier strenger. Das zweite Risiko aus §6 ist damit belegt | `src/bootstrap/zahlenformat_test.go` · `func (z zahlen) ausdruecke` | Im Modell eine Funktion anbieten, die einen Block aus Kopf und float64-Werten oder Framezahl anlegt, als zulässiges Beispiel prüfen und in „Erprobung“ nennen |
| V-2 | MEDIUM | Das Echo aus dem Gegenversuch bleibt grün, wenn sein Verlauf im Modell liegt: Ein Typ unter `src/hexagon/model` hält `[]float32` und einen Block, der Dienst hält ihn über eine Schnittstelle, die nur float64 zeigt. Die ADR verlangt float64 für Verläufe. „Grenze“ nennt den Fall nicht (`AGENTS.md` §3.8) | `harness/sensors/zahlenformat.md` · „Grenze“ | Im Modell Felder und Paketvariablen mit Float32 oder Block nur in `audio` zulassen oder den Umweg in „Grenze“ aufnehmen |
| V-3 | LOW | Pakete unter `testdata` liest die Typprüfung nicht, weil das Muster `./src/hexagon/...` sie auslässt. Ein Paket `src/hexagon/model/testdata/v` mit Produkt in Float32 und `runtime.NumCPU`, importiert vom Web-Adapter, blieb in `make build`, `make test`, `make arch-check` und `make full-check` grün. Die Sensor-Seite nennt „alle Pakete unter `src/hexagon`“ | `src/bootstrap/zahlenformat_test.go` · `"./src/hexagon/..."` | Jede Go-Datei unter `src/hexagon` außer Tests muss im Importgraphen vorkommen, sonst Befund |
| V-4 | LOW | Der Paketkommentar sagt, Block und Lücke entstünden nur über eine Prüfung. `audio.Block{}` und `audio.Luecke{}` sind überall möglich: Die Lücke hat Dauer null, `Frames()` des leeren Blocks bricht mit „index out of range“ ab | `src/hexagon/model/audio/block.go` · Paketkommentar | Den Nullwert im Kommentar ausnehmen und `Frames()` dafür null liefern lassen |
| V-5 | INFO | Eine Typbedingung, die `cmp.Ordered` auf `~float64` einschränkt, gilt als Float32, obwohl sie es ausschließt. `laesstZu` bildet keine Schnittmenge. Der Fehler geht zur sicheren Seite, der Fall ist selten | `src/bootstrap/zahlenformat_test.go` · `func laesstZu` | In „Grenze“ nennen |
| V-6 | INFO | Eine exportierte Funktion der Umwandlung darf Float32 als `any` liefern oder intern in Float32 summieren und float64 zurückgeben, beides ist grün. Die ADR nimmt das Paket von der Rechenregel aus, sagt aber „andere Ziele in Float32 bietet es nicht an“ | `harness/sensors/zahlenformat.md` · „Grenze“ | Als Aufgabe des Reviews in „Grenze“ nennen |
| V-7 | INFO | Entfällt der Aufruf von `programm-check.sh`, bleibt `make full-check` auch mit `GOAMD64=v3` grün. Eine Gegenprobe für das Skript gibt es im Repo nicht | `tools/harness/full-check.sh` | Annehmen oder den Aufruf in einem Test verlangen |

## Nicht geprüft

- `make gates` als Ganzes, `make lint` nur am unveränderten Stand der Kopie (grün)
- Andere Go-Version ohne Experiment: Eine zweite Fassung ist nicht installiert, eine Änderung in `go.mod` stoppt schon
  die Umgebungsprüfung
- Fremde Module, die in Float32 rechnen, und ein eigenes `go.mod` unter `src/hexagon`
- Ausführung auf arm64, Rechenzeit und Speicherbedarf in float64
- `Quellframe` mit Rate null oder einer Position außerhalb der Grenzen: Die Funktion prüft beides nicht, nur gelesen

## Vor dem Schließen zu tun

1. V-1 und V-2 beheben oder im Abschnitt „Erprobung“ der ADR nennen, V-3 und V-4 beheben oder annehmen.
2. Review-Report abwarten und Blockierendes beheben.
3. Ausgänge der zwei Risiken setzen, Register fortschreiben, §7 mit Lerneintrag füllen, DoD abhaken, `make gates`.
