# Verifikation: slice-pegel-lesebetrieb — 2027-01-01

**Gegenstand:** `slice-pegel-lesebetrieb`, Commit `807e6d1` auf `main`, Diff `088a135..807e6d1`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADR · **Modell:** claude-opus-5-6

**Bezug:** [LH-FA-01](../../spec/lastenheft.md#lh-fa-01--audiodateien-analysieren),
[LH-FA-02](../../spec/lastenheft.md#lh-fa-02--fortlaufende-audiodaten-analysieren),
[LH-QA-05](../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit),
[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md),
[ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md),
[SPEC-002](../../spec/specification.md#spec-002--audioblock),
[SPEC-013](../../spec/specification.md#4-fehler-codes-und-logging-felder),
[SPEC-025](../../spec/specification.md#spec-025--prüfaufträge-und-ergebnisvergleich),
[SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
[SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl),
[SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port)

**Umgebung:** linux/amd64, Kopie außerhalb des Arbeitsbaums mit 1500 MB Speichergrenze, alle Werkzeuge über `make`.
In der Kopie fehlen die Tests direkt unter `src/bootstrap`. Für die Mutationen fehlten auch die Tests von Ablage, Web,
Kommandozeile, Modulvertrag und Pegelmodul. Der Review-Report zum selben Stand wurde nicht gelesen.

## Ergebnis

Die drei Liefer-Punkte sind erfüllt. Bei Quellen, die ihren Vertrag einhalten, fanden die eigenen Proben keinen Fehler.
Blöcke ohne Inhalt nimmt der Dienst dagegen ohne Meldung an (V-1). Der Vertragstest lehnt eine Bauart ab, die der Port
nicht ausschließt (V-2), und lässt einige Verstöße durch (V-3).

| Punkt | Urteil | Beleg |
|---|---|---|
| 1: Öffnen mit Quellprofil, Port „Audio lesen“, Vertragsprobe | erfüllt | Planung erhält Rate, Kanäle und Länge. 1024 und 1 Frames sowie 1025 einzelne ergeben mit Planung, Pegelmodul und Ablage dieselben Datensätze wie die direkte Übergabe. 24 Verstöße, 23 gemeldet. Lücke bei V-1 |
| 2: Eine Betriebsart, kein Lesen bei Rückstau und nach Abbruch | erfüllt | 200 Übergaben während des Lesens alle abgelehnt, Ergebnis unverändert. 18 Verstöße gemeldet, einer davon nur von `make race-check` |
| 3: Wiederverwendbarer Vertragstest | erfüllt | Eigene Quelle anderer Bauart besteht. Von 25 Abschwächungen des Tests bleiben vier unbemerkt, drei davon ohne Folge. Lücken bei V-2 und V-3 |
| `make gates` | grün | Der Nachweis im Repo nennt `807e6d1`, nicht wiederholt. In der Kopie einzeln grün: `test`, `race-check`, `lint`, `arch-check` |
| Doku-Update | erfüllt | Keine öffentliche Schnittstelle berührt, keine Sensor-Seite veraltet |
| Review, Closure-Notiz, Register, Risiko, Paarungen | offen | Stehen nach Auftrag noch aus, kein Mangel |

## Eigene Proben

| Probe | Beobachtung |
|---|---|
| Andere zulässige Quelle: liest nebenläufig voraus, zufällige Blocklängen bis 3000, Beginn bei 2⁴⁰, je Öffnung eigene Stromkennung, umhüllter Eingabefehler, Länge bekannt und unbekannt | Vertragstest 40-mal ohne Befund, auch mit Race Detector |
| Dieselbe Quelle, meldet eine Lücke in zwei anschließenden Teilen | Drei Befunde des Vertragstests (V-2) |
| Rückstau bei etwa jedem dritten Angebot, zufällige Blocklänge, zwei Kanäle, drei Lücken, 40 Läufe zu 40 Datensätzen | Jeder Lauf gleicht dem ungestörten |
| Quelle fällt während eines Rückstaus aus, Rückstau auch am Teilstand und am Abschluss | [0,1024) endgültig, [1024,1500) nicht endgültig, Abschluss `failed`. Die Diagnose bleibt bei jedem Aufruf dieselbe |
| Zwei gleichzeitige Leser und 200 direkte Übergaben | Übergaben ohne Verbrauch mit SPEC-011, Ergebnis wie ungestört |
| Abbruch bei fünf Millionen Blöcken zu einem Frame | Wirkt nach 1,1 ms, `Lies` liefert denselben Endstand |
| Quelle liefert Blöcke ohne Inhalt | Kein Fehler, ohne echte Blöcke kein Ende (V-1) |

## Spezifikation gegen Code

| Stelle | Urteil |
|---|---|
| SPEC-044, Lesebetrieb | eingehalten. Nur die Quelle bestimmt das Ende, die Länge umfasst Lücken, abweichendes Ende ist ein Lesefehler, Freigabe genau einmal |
| SPEC-044, Eingabehoheit | eingehalten, gebunden wird beim Start statt bei der Planung (V-5) |
| SPEC-044, Vertragsprobe | erfüllt. Gleichheit in `lesebetrieb_test.go` unter `full`, Rückstau der ersten Revision und Ausfall im Abschluss in `steuerung` mit Attrappen |
| SPEC-052 | eingehalten. Angefangene Fenster nicht endgültig, Code der Ursache oder SPEC-012. Code nach dem Ende siehe V-6 |
| SPEC-013 | eingehalten, soweit gebaut. Lücke als eigener Datensatz, Verlauf getrennt. Den Code gibt noch keine Ausgabe aus |
| SPEC-025, SPEC-050 | eingehalten. Datensätze in allen Feldern gleich, Fenster verfällt vor einer Lücke und beginnt danach neu |
| LH-FA-01 | im Umfang des Slice. Null Samples ergeben nur den Abschluss [0,0), Ablehnung beim Öffnen ist ein Eingabefehler |

## Mutationen

Jede Änderung einzeln in einer Kopie, danach `make test`, dann zurückgenommen. Sechs erste Fassungen ließen sich nicht
bauen oder änderten nichts, sie sind durch andere ersetzt und nicht gezählt.

**Liefer-Punkt 1**

| Nr. | Änderung | Ergebnis |
|---|---|---|
| M-1 | Profil nicht an die Planung | rot |
| M-2 | Profil ohne Länge an die Planung | rot |
| M-3 | Plan nicht zurückgegeben | rot |
| M-4 | Länge am Ende nicht geprüft | rot |
| M-5 | Nur zu frühes Ende gemeldet | rot |
| M-6 | Erste Position nicht abgezogen | rot |
| M-7 | Unbekannte Länge geprüft wie null | rot |
| M-8 | Lesung nicht geprüft | rot |
| M-9 | Lesung mit zwei Angaben erlaubt | rot |
| M-10 | Lesefehler endet als Abbruch | rot |
| M-11 | Lesefehler gilt als Ende | rot |
| M-12 | Abgelehnter Block ohne `Lesefehler` | rot |
| M-13 | Code des Lesefehlers immer SPEC-012 | rot |
| M-14 | Position im Fehler fest, abgelehnter Block | rot |
| M-15 | Position im Fehler fest, gescheiterte Anforderung | rot |
| M-16 | Diagnose nicht zurückgegeben | rot |
| M-17 | Fehlerhafter Lauf endet als `incomplete` | rot |
| M-18 | Lücke erreicht die Module nicht | rot |
| M-19 | Lücke verschwindet, nur die Achse rückt vor | rot |
| M-20 | Achse rückt bei einer Lücke nicht vor | rot |
| M-21 | Bedarf nach einer Lücke nicht zurückgesetzt | rot |
| M-22 | Ausgaben zu einer Lücke nicht kopiert | **grün** (V-4) |
| M-23 | Restfenster am Ende nicht endgültig | rot |
| M-24 | Art des Fehlers beim Öffnen verloren | rot |

**Liefer-Punkt 2**

| Nr. | Änderung | Ergebnis |
|---|---|---|
| M-25 | Direkte Übergabe im Lesebetrieb erlaubt | rot |
| M-26 | Direkte Übergabe erst nach dem Ende abgelehnt | rot |
| M-27 | `Schliesse` beendet den Lesebetrieb | rot |
| M-28 | `Schliesse` auch nach dem Ende abgelehnt | rot |
| M-29 | `Lies` bei direkter Übergabe ohne Fehler | rot |
| M-30 | Liest trotz Rückstau | rot |
| M-31 | Liest bei Rückstau einen Block voraus | rot |
| M-32 | Ausstehendes wird beim Lesen nicht zugestellt | rot |
| M-33 | Rest des Blocks nach Rückstau verworfen | rot |
| M-34 | Block nach Rückstau von vorn | rot |
| M-35 | Weitere Anforderung nach einem Abbruch | rot |
| M-36 | Sperre über das ganze Lesen, Abbruch wartet | rot |
| M-37 | Keine Sperre beim Lesen | grün in `make test`, rot in `make race-check` |
| M-38 | Quelle nach dem Ende nicht freigegeben | rot |
| M-39 | Quelle doppelt freigegeben | rot |
| M-40 | Quelle nach Planungsfehler nicht freigegeben | rot |
| M-41 | Quelle nach Startfehler nicht freigegeben | rot |
| M-42 | Quelle nach Zielausfall nicht freigegeben | rot |

**Liefer-Punkt 3**, Abschwächungen des Vertragstests

| Nr. | Änderung | Ergebnis |
|---|---|---|
| M-43 | Kanalzahl im Profil nicht geprüft | rot |
| M-44 | Rate im Profil nicht geprüft | rot |
| M-45 | Länge nicht geprüft | rot |
| M-46 | Unbekannte Länge verboten | rot |
| M-47 | Ort nicht geprüft | rot |
| M-48 | Angaben nach dem Ende nicht geprüft | rot |
| M-49 | Samples nicht geprüft | rot |
| M-50 | Nur Kanal 0 verglichen | **grün** (V-4) |
| M-51 | Anschluss nicht geprüft | rot |
| M-52 | Vom Anschluss nur die Position geprüft | rot |
| M-53 | Zu frühes Ende geduldet | rot |
| M-54 | Ende kein zweites Mal verlangt | rot |
| M-55 | Dauer der Lücke nicht direkt verglichen | grün, der Anschluss danach meldet sie |
| M-56 | Ort der Lücke nicht geprüft | rot |
| M-57 | Lückenfall ausgelassen | rot |
| M-58 | Zahl der Angaben nicht geprüft | grün, der Vergleich mit dem Inhalt meldet sie |
| M-59 | Erste Quelle nach der zweiten nicht geprüft | rot |
| M-60 | Ihr Block schon vor der zweiten geprüft | rot |
| M-61 | Art der Ablehnung nicht geprüft | rot |
| M-62 | Quelle trotz Ablehnung geduldet | rot |
| M-63 | Nach dem ersten Lesefehler kein zweiter verlangt | rot |
| M-64 | Ende statt Lesefehler geduldet | rot |
| M-65 | Fehler nach dem ersten Schließen nicht verlangt | grün, die Prüfung nach dem zweiten meldet ihn |
| M-66 | Zweites Schließen nicht geprüft | rot |
| M-67 | Nur mitten im Lesen geschlossen | rot |

## Plan gegen Code

| Zeile aus §3 | Urteil |
|---|---|
| `src/hexagon/ports/driven` | umgesetzt. Ports `Audioquellen` und `Audioquelle`, Vertragstest im Paket `vertrag` |
| `src/hexagon/services/steuerung` und `src/hexagon/services/zeit` | umgesetzt |
| `src/hexagon/ports/driving` und `src/hexagon/model/lauf` | umgesetzt. Port `Lesebetrieb`, Fehler `Lesefehler` |
| `src/bootstrap/full` | umgesetzt, nur Testdatei |
| Testdateien | umgesetzt. Lücke, leere Quelle und Fehler mitten im Lesen |

- **Nicht in §3:** Typ `Lesung` in `src/hexagon/model/audio` und der Schlüssel `input_mode` in
  `src/hexagon/model/auftrag`. Beide gehören zum Port und zur Ablehnung, der Umfang wächst nicht.
- **Spezifikation:** in einem eigenen Commit vor dem Code ergänzt, SPEC-012, SPEC-044 und SPEC-052.
- **Ausschlüsse aus §1:** eingehalten. Kein WAV, keine Prüfsumme, keine Warteschlange. Ein Wechsel von Strom,
  Abschnitt oder Rate beendet den Lauf mit einem Lesefehler.
- **[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md):** eingehalten, `make arch-check` ohne Befund, keine neue
  Kante.
- **[ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md):** eingehalten. Nur Testdateien importieren den
  Vertragstest, `make lint` ohne Befund, Profil unverändert. Der Vertragstest kommt vor dem ersten Adapter.

## Befunde

HIGH: keine. MEDIUM: keine.

| ID | Kategorie | Befund | Pfad | Vorschlag |
|---|---|---|---|---|
| V-1 | LOW | Ein Block ohne Inhalt aus der Quelle ist kein Lesefehler. Liefert sie nur solche, kehrt `Lies` nicht zurück, der Stand nennt weiter `analysis`. Ein Abbruch wirkt. Bei direkter Übergabe wird derselbe Block abgelehnt | `src/hexagon/services/steuerung/lesebetrieb.go:166` | Block ohne Frames wie eine ungültige Lesung behandeln, Fall in `TestLesefehlerImLauf` ergänzen |
| V-2 | LOW | Der Vertragstest lehnt eine Quelle ab, die eine Lücke in zwei anschließenden Teilen meldet. Der Port verbietet das nicht, der Dienst verarbeitet es, und `TestLuecke` verwendet es selbst | `src/hexagon/ports/driven/vertrag/quelle.go:386` | Am Port festlegen, dass eine Lücke in einem Stück kommt, oder Teile im Vertragstest zulassen |
| V-3 | LOW | Der Vertragstest übersieht drei Verstöße. Der dritte Aufruf nach dem Ende liefert einen Fehler. Auf zwei Lesefehler folgt ein Ende. Kanalbezeichnungen tauschen zwischen Blöcken, obwohl SPEC-002 im Abschnitt ein konstantes Format verlangt | `src/hexagon/ports/driven/vertrag/quelle.go:334` | Mehrmals statt einmal verlangen. Bezeichnungen der Blöcke vergleichen oder die Grenze im Kommentar nennen |
| V-4 | LOW | Zwei Zusagen hält kein Test. Ausgaben zu einer Lücke werden kopiert (M-22). Der Vertragstest vergleicht auch den zweiten Kanal (M-50), denn die Attrappe ändert nie nur ihn. Der Code ist in beiden Fällen richtig | `src/hexagon/services/steuerung/messung.go:43`, `src/hexagon/ports/driven/vertrag/quelle_test.go:256` | Attrappe mit Fehler nur in Kanal 1. Modul, das den Speicher seiner Lückenausgabe erneut verwendet |
| V-5 | INFO | SPEC-044 bindet die Betriebsart beim Planen, der Code erst beim Start. Ein Plan lässt sich deshalb für beide verwenden. Der Kommentar nennt das | `src/hexagon/model/auftrag/auftrag.go:5` | Spezifikation auf den Start anpassen |
| V-6 | INFO | Nach dem Ende eines Laufs im Lesebetrieb meldet eine direkte Übergabe SPEC-011. Die Tabelle in SPEC-052 nennt für terminale Zustände SPEC-086, ohne den Lesebetrieb auszunehmen | `src/hexagon/services/steuerung/ausfuehrung.go:49` | In SPEC-052 den Vorrang der Betriebsart nennen |
| V-7 | INFO | Der Port verlangt, dass `Lies` in begrenzter Zeit zurückkehrt. Der Vertragstest prüft das nicht, eine hängende Quelle hält ihn an. Die Grenze im Kommentar nennt es nicht | `src/hexagon/ports/driven/vertrag/quelle.go:59` | Grenze ergänzen |

## Behauptet, aber nicht belegt

- Der Plan sagt in §8, der Vertragstest bestehe mit zulässigen Quellen anderer Bauart. Im Repo belegen das nur
  Attrappen mit anderer Blocklänge, erster Position und Länge. Die eigene Quelle bestätigt es, mit der Ausnahme V-2.
- Die Zusagen aus V-4 stehen im Code, kein Test im Repo färbt sich bei ihrem Verlust rot.
- Die rund 40 Gegenproben der Implementierung sind nicht einzeln nachvollzogen. Das Urteil stützt sich auf die eigenen
  Mutationen.

## Nicht geprüft

- WAV, Prüfsumme, Livequellen und Exitcodes, sie liegen außerhalb des Slice
- Quellen mit verlustbehafteten Formaten. Der Vertragstest verlangt genaue Werte
- Mehrere echte Module an Lücken, im Repo besteht nur das Pegelmodul
- Eine Quelle mit bekannter Länge, die endlos liefert. Der Dienst prüft die Länge erst am Ende
- Ausführung auf arm64, `make gates` als ganzer Lauf
- Closure-Punkte

## Vor dem Schließen zu tun

1. V-1 bis V-4 beheben oder mit Grund annehmen. V-2 und V-3 vor dem WAV-Adapter klären, er ist der erste Nutzer des
   Vertragstests.
2. V-5 bis V-7 beheben oder annehmen.
3. Review-Report auswerten, Ausgang des Risikos setzen, Register fortschreiben, §7 füllen, DoD abhaken, `make gates`.
