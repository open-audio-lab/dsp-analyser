# Verifikation: slice-pegel-ergebnisziel — 2027-01-01

**Gegenstand:** `slice-pegel-ergebnisziel`, Commit `734a3ca` auf `main`, Diff `d9aab80..734a3ca`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADR · **Modell:** claude-opus-5-6

**Bezug:** [LH-FA-08](../../spec/lastenheft.md#lh-fa-08--ergebnisse-bereitstellen),
[LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz),
[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md),
[ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md),
[ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md),
[SPEC-003](../../spec/specification.md#spec-003--ergebnisdatensatz),
[SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
[SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port),
[SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
[SPEC-070](../../spec/specification.md#3-defaults-und-konstanten)

**Umgebung:** linux/amd64, Klone außerhalb des Arbeitsbaums mit 1,5 GB Speichergrenze (`make gates` 3 GB), alle Läufe
über `make`. Ein Review-Report zum selben Stand wurde nicht gelesen.

## Ergebnis

Die drei Liefer-Punkte, `make gates` und das Doku-Update sind erfüllt. Keine Behauptung des Implementers ist widerlegt.
Zwei gelten enger, als sie klingen: Der Vertragstest meldet alle 31 eingebauten Verstöße, aber fünf andere nicht (V-1).
Weniger Arbeitsspeicher als gezählt belegt die Ablage bei Pegelmessungen, nicht bei jedem Inhalt (V-3).

| Punkt | Urteil | Beleg |
|---|---|---|
| 1: Driven Ports und Ziel im Speicher | erfüllt | `Ergebnisziel` und `Ergebnisleser` bilden beide Zeilen aus SPEC-044 ab. Die Ablage besteht den Vertragstest. Die Attrappe staut je Datensatz einmal, danach steht er genau einmal im Stand |
| 2: Grenze, Zählweise, Reserve | erfüllt | Laufender und letzter Stand zählen zusammen (M-9), der Abschluss passt auch bei voller Ablage, der Teilstand bleibt lesbar. Genau an der Grenze und ein Byte darunter geprüft (M-5) |
| 3: Vertragstest | erfüllt | 31 fehlerhafte Ziele unter fünf Zusagen gemeldet, zwei fehlerfreie Bauarten ohne Befund. Neun eigene Verstöße ebenfalls gemeldet, fünf nicht (V-1) |
| `make gates` | grün | Im Klon am unveränderten Stand, Exit 0 nach 58 s, 32 Browserfälle, 26 Komponententests, Linter ohne Befund. Der Nachweis im Repo nennt ebenfalls `734a3ca` |
| Doku-Update | erfüllt | Zählweise in SPEC-067, Verweis darauf in der Zeile SPEC-070, Feld `limits` beim Modulabruf, Ablehnungen in SPEC-044, Eintrag in der Historie |
| Review, Closure-Notiz, Register, Risiken, Paarungen | offen | Stehen nach Auftrag noch aus, kein Mangel |

Die Entscheidungen des Auftraggebers sind umgesetzt, soweit sie die Ablage betreffen: feste Bytezahl je Messwert, Grenze
64 MiB, lesbarer Teilstand. Dass der Auftrag als unvollständig endet, setzt erst der Dienst aus `slice-pegel-lauf` um.
Die Ablage nimmt den Abschluss dafür an.

## Zählweise nachgerechnet

| Angabe | Spezifikation | Code und Messung |
|---|---|---|
| Datensatz, Wert, freier Text | 256, 112 und 64 Byte | `groesse.go` gleich, ein anderer Freibetrag oder ein fehlendes Textfeld fällt auf (M-12) |
| Reserve für den Abschluss | 4096 Byte | gleich |
| Pegelmessung mit drei Werten | 592 Byte | 256 + 3 · 112 = 592, gemessen 592 |
| Messungen in leerer Ablage | 113 352 | (67 108 864 − 4096) / 592, abgerundet 113 352, gemessen 113 352 |
| Dauer bei 48 kHz und zwei Kanälen | gut 20 Minuten | 56 676 Fenster zu 1024 Frames sind 20,15 Minuten |
| Grenze im Modulabruf | 64 MiB | Das gebaute Full-Programm nennt 67 108 864 (M-13) |

Belegter Arbeitsspeicher einer vollen Ablage, gemessen nach der Speicherbereinigung mit einem eigenen Test im Klon:

| Inhalt | Datensätze | Belegt | Belegt je gezähltem Byte |
|---|---|---|---|
| Pegelmessung wie aus dem Modul, Stereo | 113 352 | 49,0 MB | 0,73 |
| Ein Wert je Datensatz | 182 349 | 52,6 MB | 0,78 |
| Ohne Werte | 262 128 | 54,5 MB | 0,81 |
| Zwölf eigene Texte zu 64 Byte je Datensatz | 113 352 | 134,2 MB | 2,00 |

## Mutationen

Änderungen in Klonen, danach `make test`. Jede Änderung an der Ablage lief als eigenes Paket.

| Nr. | Änderung | Ergebnis |
|---|---|---|
| M-1 | Ablage teilt Werte mit dem Aufrufer oder mit dem Leser | je rot, Vertragstest |
| M-2 | Auftrag gilt nach dem Abschluss nicht als beendet | rot, Vertragstest |
| M-3 | Sicht wächst mit | rot, Vertragstest |
| M-4 | Datensatz ohne Stand still angenommen | rot, Vertragstest |
| M-5 | `>=` statt `>` an der Grenze | rot |
| M-6 | Reserve nicht belegt oder nicht angerechnet | je rot |
| M-7 | Nach der Ablehnung passt ein kleinerer Datensatz | rot |
| M-8 | `Entferne` gibt den Platz nicht frei, `Eroeffne` überschreibt einen Stand | je rot |
| M-9 | Jeder Stand hat die Grenze für sich | rot |
| M-10 | Sperre in `Stand` oder in `Veroeffentliche` entfernt | **grün**, mit `GOFLAGS=-race` je rot |
| M-11 | Ein zu großer Abschluss sperrt weitere Messungen nicht | **grün** |
| M-12 | Freier Text 63 Byte, zugleich Grund eines Werts nicht gezählt, anderer Fehlercode | rot |
| M-13 | Programm nennt ein Byte weniger, Modulabruf kürzt auf 32 Bit, Grenze 63 MiB | je rot |

Am unveränderten Stand meldet `make test` mit `GOFLAGS=-race` keinen ungeschützten Zugriff.

Eigene fehlerhafte Ziele gegen den Vertragstest:

| Verstoß | Ergebnis |
|---|---|
| Kanal, Ende, Abschnitt, Status oder Endgültigkeit verfälscht, Endgültigkeit nur beim Abschluss verloren | je gemeldet |
| Rückstau verwirft Älteres, Rückstau meldet Erfolg, Stand nach dem Abschluss unlesbar | je gemeldet |
| Datensätze der Art Lücke still verworfen | **nicht gemeldet** |
| Zahlen auf 32 Bit gerundet | **nicht gemeldet** |
| Ab der dritten Revision eines Ereignisses fällt die älteste weg | **nicht gemeldet** |
| Ausführung immer als ausgeführt abgelegt | **nicht gemeldet** |
| Zwei Durchläufe derselben Sicht teilen sich die Leseposition | **nicht gemeldet** |

## Plan gegen Code

| Zeile aus §3 | Urteil |
|---|---|
| `src/hexagon/model` | umgesetzt im Paket `ergebnis`. `detection`, `confidence` und `model` aus SPEC-003 fehlen, als Grenze im Paketkommentar genannt |
| `src/hexagon/ports/driven` | umgesetzt, Vertragstest im Paket `vertrag` darunter |
| `src/adapters/driven` | umgesetzt im Paket `speicher` |
| `src/adapters/driving/web` | umgesetzt, Feld `limits.result_store_bytes` in Antwort und Spezifikation |
| `src/bootstrap/full` | umgesetzt, gibt `speicher.Sitzungsgrenze` weiter |
| `.golangci.yml` | nicht geändert und nicht nötig, `make lint` ist grün |
| `spec/specification.md` | umgesetzt |
| Testdateien | umgesetzt, Rückstau und Schreibfehler im Vertragstest, Stand an und über der Grenze im Adapter |

- **Nicht im Plan, begründet:** SPEC-044 regelt jetzt die Ablehnung bei voller Ablage und nach dem Abschluss. Beides
  passt zu SPEC-003 und SPEC-052.
- **Ausschlüsse aus §1:** eingehalten. Kein Versand durch einen Dienst, `Eroeffne` und `Entferne` sind Methoden des
  Adapters, die Oberfläche ist unverändert, kein Export.
- **[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md):** eingehalten, `make arch-check` grün. Die vier neuen
  Pakete tragen den Hinweis zur API.
- **[ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md):** eingehalten, `make core-check` grün. Nur Full
  verwendet die Ablage.
- **[ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md):** eingehalten. Der Vertragstest ist eine exportierte
  Funktion in eigenem Paket unter dem Port, nur Testdateien importieren es. Das Lint-Profil ist unverändert.

## Befunde

HIGH: keine. MEDIUM: keine.

| ID | Kategorie | Befund | Pfad | Vorschlag |
|---|---|---|---|---|
| V-1 | LOW | Der Vertragstest bietet nur Messungen und Abschlüsse an, nur ausgeführte, je Ereignis höchstens zwei Revisionen und nur Zahlen, die in 32 Bit genau passen. Fünf Verstöße bleiben deshalb ohne Befund, die Grenze im Paketkommentar nennt sie nicht. Die Ablage selbst ist nicht betroffen. Jedes weitere Ziel soll aber denselben Test bestehen, und Dateiformate verlieren solche Angaben leichter | `src/hexagon/ports/driven/vertrag/ergebnis.go:75` | Eine Lücke, eine dritte Revision, eine nicht ausgeführte Messung und eine Zahl wie 0,1 ergänzen, je mit fehlerhaftem Ziel. Verschränktes Lesen ergänzen oder als Grenze nennen |
| V-2 | LOW | Fehlt die Sperre beim Lesen oder Schreiben, bleibt `TestGleichzeitig` in den Gates grün (M-10). Die Ablage sagt gleichzeitigen Zugriff zu, und `slice-pegel-lauf` wird ihn nutzen. Der ausgelieferte Code ist richtig | `src/adapters/driven/speicher/ablage_test.go:217` | Ein Gate mit `-race` prüfen oder die Grenze am Test nennen |
| V-3 | INFO | Mit vielen eigenen Texten bis 64 Byte belegt die Ablage das Doppelte der gezählten Größe. Die Spezifikation lässt Abweichungen zu, das Pegelmodul erzeugt solche Texte nicht. `TestSpeicherbedarf` belegt nur den Pegelfall | `src/adapters/driven/speicher/ablage_test.go:271` | Beim Ausgang des ersten Risikos in §6 nennen und vor dem nächsten Modul mit eigenen Texten neu bewerten |
| V-4 | INFO | Kein Test hält, dass nach einem abgelehnten, zu großen Abschluss auch Messungen abgelehnt werden (M-11). SPEC-044 verlangt es, der Code hält es ein | `src/adapters/driven/speicher/ablage.go:94` | In `TestAbschlussMitWerten` nach der Ablehnung eine Messung anbieten |
| V-5 | INFO | Kommentare nennen SPEC-070 als Ort der Zählweise. Sie steht in SPEC-067, die Zeile SPEC-070 verweist dorthin | `src/hexagon/model/ergebnis/groesse.go:3` | Im Kommentar SPEC-067 nennen |

## Nicht geprüft

- Ausführung auf arm64
- Arbeitsspeicher des ganzen Programms bei voller Ablage. Gemessen wurde nur die Ablage
- Dauer des Lesens einer vollen Ablage
- Ende des Auftrags als unvollständig, der Dienst dazu besteht noch nicht
- `make gates` im Hauptrepo. Ausgeführt wurde der Lauf im Klon
- Aussagen der Commit-Nachrichten und die Closure-Punkte

## Vor dem Schließen zu tun

1. V-1 und V-2 beheben oder mit Grund annehmen, am besten vor `slice-pegel-lauf`.
2. V-3 bis V-5 beheben oder annehmen.
3. Review-Report auswerten, Ausgänge der zwei Risiken setzen, Register fortschreiben, §7 füllen, DoD abhaken,
   `make gates`.
