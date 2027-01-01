# Verifikation: slice-pegel-lauf — 2027-01-01

**Gegenstand:** `slice-pegel-lauf`, Commit `191275c` auf `main`, Diff `de248a7..191275c`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADR · **Modell:** claude-opus-5-6

**Bezug:** [LH-FA-03](../../spec/lastenheft.md#lh-fa-03--analysemodule-auswählen-und-erweitern),
[LH-FA-04](../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen),
[LH-QA-05](../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit),
[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md),
[ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md),
[ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md),
[ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md),
[SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
[SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl),
[SPEC-051](../../spec/specification.md#spec-051--ereignisfelder-im-jsonl-referenzauftrag),
[SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port),
[SPEC-059](../../spec/specification.md#spec-059--deterministische-wiederholung-und-modultests)

**Umgebung:** linux/amd64, Kopien außerhalb des Arbeitsbaums mit 1500 MB Speichergrenze, alle Werkzeuge über `make`.
In den Kopien fehlen die Tests direkt unter `src/bootstrap`. Der Review-Report zum selben Stand wurde nicht gelesen.

## Ergebnis

Die drei Liefer-Punkte sind erfüllt. Die eigenen Proben fanden keinen Fehler im Code. Von 44 Änderungen am Code melden
die Tests im Repo 41, drei bleiben unbemerkt (V-1). Eine Sensor-Seite beschreibt den alten Stand (V-2).

| Punkt | Urteil | Beleg |
|---|---|---|
| 1: Start, Übergabe, Beobachten, Lesen, Abschluss, Abbruch nach SPEC-044 | erfüllt | Alle sechs Operationen mit Planung, Pegelmodul und echter Ablage ausgeführt. Fehlt der Platz, entstehen weder Lauf noch Stand. Ohne Ereignisse bei der Übergabe, siehe V-3 |
| 2: Referenzauftrag, gleich bei `GOMAXPROCS` 1, 3 und 4 | erfüllt | Sollwerte aus den Integercodes nachgerechnet, 36 Läufe gleich, siehe unten |
| 3: Zustände nach SPEC-052, Teilstand lesbar und gekennzeichnet | erfüllt | Jede Zeile der Tabelle außer Reset einzeln ausgelöst, dazu jede Ablehnung an jeder Stelle eines Laufs |
| `make gates` | grün | Der Nachweis im Repo nennt `191275c`, nicht wiederholt. In der Kopie einzeln grün: `test`, `lint`, `arch-check` |
| Doku-Update | offen | Keine öffentliche Schnittstelle berührt, aber V-2 |
| Review, Closure-Notiz, Register, Risiken, Paarungen | offen | Stehen nach Auftrag noch aus, kein Mangel |

## Referenzauftrag nachgerechnet

Die Kontrolle summiert die Quadrate der Integercodes und teilt durch 32768².

| Intervall | Quadratsumme | RMS Soll | RMS Ist | Peak | dBFS Soll und Ist |
|---|---:|---:|---:|---:|---|
| [0,1024) | 128 | 0,35355339059327379 | 0,3535533905932738 | 0,5 | −9,030899869919436 |
| [1024,1025) | 0 | 0 | 0 | 0 | undefiniert, Grund `silence` |

Dazu kommt genau ein Abschluss [0,1025) mit `complete`.

**Wiederholung.** Je Kernzahl liefen zwölf Läufe gleichzeitig an einer Steuerung, mit zufälliger Blockteilung und
Rückstau bei etwa jedem vierten Angebot. Die Auftragskennung ist vor dem Vergleich ersetzt.

| Auftrag | Läufe bei 1, 3 und 4 | Ergebnis |
|---|---:|---|
| Referenz, 3 Datensätze | 36 | alle gleich |
| Drei Pegelmodule mit verschiedenen Fenstern, vier Kanäle, 20 000 Frames, 1041 Datensätze | 36 | alle gleich |

Dieselbe Probe und die Tests zu gleichzeitigen Aufrufen sind auch mit dem Race Detector grün (`GOFLAGS=-race`).

## Zustandstabelle aus SPEC-052

| Zeile | Beobachtung |
|---|---|
| Rückstau nach 1024 Frames | 1024 verbraucht, blockiert, nichts bestätigt |
| Blockiert, fortsetzen | Dieselbe Messung `0:0` erneut angeboten, bei erneutem Rückstau null Frames verbraucht |
| Reguläres Ende | Restfenster einmal gebildet, dann Abschluss angeboten |
| Abschluss blockiert, erneut abschließen | Nur der Abschluss wird erneut angeboten, kein neues Fenster |
| Abgeschlossen, erneut abschließen | Gleicher Stand, kein weiteres Angebot |
| Abbruch nach 500 Frames | Messung [0,500) als nicht endgültig, Abschluss `cancelled` mit demselben Ende |
| Terminal, weitere Übergabe | Null Verbrauch und SPEC-086 nach `complete`, `cancelled`, `failed` und `incomplete`, Stand unverändert |
| Terminal, Reset | Im Plan ausgenommen, nicht geprüft |

**Jede Stelle.** Ein Lauf mit zwei Modulen, drei Kanälen und 55 Datensätzen wurde an jedem Angebot gestört, einmal mit
regulärem Ende und einmal mit Abbruch:

- Rückstau, zweimal hintereinander: Das Ergebnis gleicht dem ungestörten Lauf.
- Ausfall: Es bleiben genau die Datensätze davor, danach folgt kein Angebot. Der Lauf endet als `failed` mit SPEC-015.
- Grenze bei einer Messung: Es bleiben die Datensätze davor und ein Abschluss `incomplete` oder `cancelled`.

Nach einem Ausfall steht kein Abschluss im Ergebnis. Die Kennzeichnung als unvollständig ist dann das fehlende
`complete` und das Ende `failed` im Laufstatus. Das entspricht SPEC-052 und steht am Port `Ergebnisabruf`.

**Nicht endliche Samples** lehnt schon der Audioblock mit Kanal, Frame und SPEC-012 ab. Der Lauf bleibt unverändert und
kann danach vollständig enden. Die Steuerung prüft selbst nicht noch einmal.

## Mutationen

Jede Änderung einzeln in einer Kopie, danach `make test`, dann zurückgenommen.

| Nr. | Änderung | Ergebnis |
|---|---|---|
| M-1 | Übergabe nach dem Laufende angenommen | rot |
| M-2 | Zustellung vor der Blockprüfung | rot |
| M-3 | Rückstau hält die Verarbeitung nicht an | rot |
| M-4 | Ausstehendes geht neuen Frames nicht voraus | rot |
| M-5 | Ganzer Block statt Schritt bis zur nächsten Ausgabe | rot |
| M-6 | Größter statt kleinster Bedarf der Module | rot |
| M-7 | Ausgaben eines gescheiterten Schritts eingereiht | rot |
| M-8 | Modulfehler endet als `incomplete` | rot |
| M-9 | Modulfehler am Ende verwirft auch Ausgaben früherer Schritte | **grün** (V-1) |
| M-10 | Erneuter Abschluss bildet Rest und Abschluss noch einmal | rot |
| M-11 | Abbruch endet als `complete` | rot |
| M-12 | Abbruch verwirft Ausstehendes | rot |
| M-13 | Ausstehendes bleibt nach der Grenze stehen | rot |
| M-14 | Grenze überschreibt einen Abbruch | rot |
| M-15 | Grenze beim Abschluss lässt `complete` stehen | rot |
| M-16 | Grenze macht aus einem Modulfehler `incomplete` | **grün** (V-1) |
| M-17 | Ausfall behält die frühere Diagnose | rot |
| M-18 | Ausfall endet als `incomplete` | rot |
| M-19 | Ausfall gilt wie Rückstau | rot |
| M-20 | Beobachtung erst am Ende nachgeführt | rot |
| M-21 | Position erst nach der Zustellung gesetzt | rot |
| M-22 | Stillstand mit Grund endet erst beim dritten Mal | **grün** (V-1) |
| M-23 | Zu großer Verbrauch eines Moduls nicht geprüft | rot |
| M-24 | Werte eines Moduls nicht kopiert | rot |
| M-25 | Latenz des Plans nicht verwendet | rot |
| M-26 | Start ohne Platz meldet keinen Fehler | rot |
| M-27 | Leere Modulliste angenommen | rot |
| M-28 | Abschluss beginnt immer bei null | rot |
| M-29 | Abgebrochene Messung ist endgültig | rot |
| M-30 | Abschluss nach Fehler ohne `technical_error` | rot |
| M-31 | Grenzfehler am Abschluss bleibt ein Grenzfehler | rot |
| M-32 | Abgelehnter Datensatz geht verloren | rot |
| M-33 | Zweite Messung doppelt veröffentlicht | rot |
| M-34 | Ergebnis wird mit falscher Kennung gelesen | rot |
| M-35 | Ausschnitt ohne verschobenen Beginn | rot |
| M-36 | Zeitachse rückt einen Frame zu weit | rot |
| M-37 | Module laufen parallel, Ausgaben nach Fertigstellung | rot, nur in `TestModulfehler` (V-4) |
| M-38 | Spitzenwert hängt an `GOMAXPROCS` 3 | rot |
| M-39 | Sperre fehlt bei Abschluss und Abbruch | rot |
| M-40 | Abschluss endet immer bei null | rot |
| M-41 | Rückstau am Abschluss gilt als Ende | rot |
| M-42 | Nicht endliche Samples angenommen | rot |
| M-43 | Übergabe meldet den Ausfall nicht | rot |
| M-44 | Abbruch ohne Restfenster | rot |

## Plan gegen Code

| Zeile aus §3 | Urteil |
|---|---|
| `src/hexagon/ports/driving` und `src/hexagon/model` | umgesetzt. Vier Ports, Paket `lauf`, dazu `Ausschnitt` am Audioblock |
| `src/hexagon/services` | umgesetzt. Pakete `steuerung`, `zeit` und `ergebnisse`. `ergebnisse` hat keine eigenen Tests, es wird über die Steuerung geprüft |
| `src/hexagon/ports/driven` und `src/adapters/driven/speicher` | umgesetzt. Port `Ergebnisanlage`, die Ablage ist unverändert |
| `src/bootstrap` | umgesetzt. Tests in `lauf_test.go`, Erlaubnisliste von Core unverändert |
| Testdateien | umgesetzt, Lücken siehe V-1 |

- **Ausschlüsse aus §1:** eingehalten. Kein Reset, keine Lücken, kein Entfernen, kein Programm verwendet die Dienste.
- **Nicht in §3:** Änderungen an Spezifikation, Architektur §2 und `.a-check.yml` in eigenen Commits vor dem Code.
- **Architektur §2 und §4:** stimmen zu ARC-004 und ARC-006 überein, `.a-check.yml` führt die Kante. Der Code
  verwendet sie noch nicht.
- **[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md):** eingehalten. Je Komponente ein Paket mit Hinweis zur API,
  `make arch-check` ohne Befund.
- **[ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md):** eingehalten, weder neuer Adapter noch fremdes Modul.
- **[ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md):** eingehalten. Der dort verlangte Vergleich eines Auftrags
  bei 1, 3 und 4 besteht jetzt.
- **[ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md):** eingehalten, `make lint` ohne Befund, Profil unverändert.

## Befunde

HIGH: keine. MEDIUM: keine.

| ID | Kategorie | Befund | Pfad | Vorschlag |
|---|---|---|---|---|
| V-1 | LOW | Drei Zusagen hält kein Test (M-9, M-16, M-22): Ausstehende Ausgaben früherer Schritte überstehen einen Modulfehler am Ende. Eine Grenze ändert ein Ende durch Modulfehler nicht. Stillstand mit Grund endet beim zweiten Mal. Der Code verhält sich in eigenen Proben in allen drei Fällen richtig | `src/hexagon/services/steuerung/steuerung_test.go` | Einen Test mit Rückstau vor dem Modulfehler, danach Annahme oder Grenze. Bei „zweimal mit“ die Aufrufe zählen |
| V-2 | LOW | Die Sensor-Seite sagt, einen Vergleich bei `GOMAXPROCS` 1, 3 und 4 gebe es nicht für einen ganzen Auftrag. Mit `TestWiederholung` gibt es ihn | `harness/sensors/zahlenformat.md:76` | Grenze 12 anpassen |
| V-3 | INFO | SPEC-044 nennt für „PCM übergeben“ Block und Ereignisse. Der Port nimmt nur den Block, und weder §1 noch der Kommentar nennen das | `src/hexagon/ports/driving/lauf.go:30` | Als Abgrenzung am Port nennen |
| V-4 | INFO | `TestWiederholung` führt ein Modul in einem Lauf nach dem anderen aus. Der Code rechnet nicht parallel, die Kernzahl kann dort wenig bewirken. Parallele Module in falscher Reihenfolge fallen nur nebenbei in `TestModulfehler` auf (M-37) | `src/bootstrap/full/lauf_test.go:162` | Mit der ersten Parallelität einen Auftrag mit mehreren Modulen ergänzen |

## Behauptet, aber nicht belegt

- Der Start-Trigger verlangt zu ARC-004 und ARC-006 eine Entscheidung des Auftraggebers. Commit `50bb143` enthält die
  Änderung, aber keinen Hinweis auf die Entscheidung.
- Die Zusagen aus V-1 stehen in SPEC-052, SPEC-033 und im Code, im Repo prüft sie kein Test.

## Nicht geprüft

- Reset, Lesebetrieb, Lücken, WAV und JSONL sowie Exitcodes, sie liegen außerhalb des Slice
- Vertragsprobe aus SPEC-044 mit Quelle, sie gehört zu `slice-pegel-lesebetrieb`
- Ausführung auf arm64
- `make gates` als ganzer Lauf sowie `core-check`, `full-check` und die Web-Prüfungen einzeln
- Race Detector über alle Tests, er lief nur mit der Auswahl oben
- Speicherbedarf und Dauer langer Läufe
- Ein Block, dessen Puffer der Aufrufer nach der Prüfung ändert, liefert NaN als gültigen Wert. Der Vertrag des
  Audioblocks schließt das aus, die Steuerung erkennt es nicht
- Closure-Punkte

## Vor dem Schließen zu tun

1. V-1 und V-2 beheben oder mit Grund annehmen.
2. V-3 und V-4 beheben oder annehmen.
3. Review-Report auswerten, Ausgänge der drei Risiken setzen, Register fortschreiben, §7 füllen, DoD abhaken,
   `make gates`.
