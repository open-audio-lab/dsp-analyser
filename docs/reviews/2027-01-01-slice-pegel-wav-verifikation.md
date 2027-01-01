# Verifikation: slice-pegel-wav — 2027-01-01

**Gegenstand:** `slice-pegel-wav`, Commit `4dcc23f` auf `main`, Diff `7095031..4dcc23f`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADR · **Modell:** claude-opus-5-6

**Bezug:** [LH-FA-01](../../spec/lastenheft.md#lh-fa-01--audiodateien-analysieren),
[LH-FA-26](../../spec/lastenheft.md#lh-fa-26--audio-dateiformate),
[LH-FA-27](../../spec/lastenheft.md#lh-fa-27--einheitlicher-audio-datenvertrag),
[LH-QA-07](../../spec/lastenheft.md#lh-qa-07--robustheit-und-speicherbedarf),
[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md),
[ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md),
[SPEC-026](../../spec/specification.md#spec-026--betriebsgrenzen),
[SPEC-039](../../spec/specification.md#spec-039--schutz-und-freigabe-am-eingang),
[SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
[SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl)

**Umgebung:** linux/amd64, Kopie außerhalb des Arbeitsbaums mit 1500 MB Speichergrenze, Go nur über `make test`. Eigene
WAV-Dateien stammen aus Python und ffmpeg. In der Kopie liefen die Tests des Lesers und von `src/bootstrap/full`, die
übrigen fehlten dort. Ein Review-Report zum selben Stand wurde nicht gelesen.

## Ergebnis

Die drei Liefer-Punkte sind erfüllt. Von 337 eigenen Dateien verhält sich eine anders als erwartet (V-4). Eine Zusage
aus Liefer-Punkt 2 stimmt im Code, wird aber nur zum Teil von Tests gehalten (V-1).

| Punkt | Urteil | Beleg |
|---|---|---|
| 1: Mindestumfang WAV, Vertragstest, Referenzdatei | erfüllt | Acht Sampleformate, neun Raten, Mono und Stereo ergeben bitgleiche Samples und die erwarteten Pegel. Der Vertragstest läuft für alle acht Formate. Referenzdatei und Sollwerte sind nachgerechnet |
| 2: Grenzen vor den Samples, keine ungeprüfte Reservierung | erfüllt | 4 GiB angenommen, ein Byte mehr abgelehnt. 9 Kanäle und 192 001 Hz ergeben SPEC-011. 1 GiB gelesen mit höchstens 30 MiB Speicher vom System. Testlücken bei V-1 |
| 3: Leere Datei, Kontrollfall 01, Fehler mit Format und Position, Fuzz-Test | erfüllt | Leer ergibt nur den Abschluss [0,0). Alle vier Zeilen aus Kontrollfall 01 stimmen. 140 von 141 Fehlerfällen abgelehnt, der letzte ist V-4. Fuzz-Lauf ohne Fund laut Auftrag |
| `make gates` | grün | Der Nachweis im Repo nennt `4dcc23f`, nicht wiederholt |
| Doku-Update | erfüllt | Keine öffentliche Schnittstelle berührt. `harness/README.md` nennt Leser und `make wav-fuzz` richtig |
| Review, Closure-Notiz, Register, Risiken, Paarungen | offen | Stehen nach Auftrag noch aus, kein Mangel |

## Sollwerte der Referenzdatei

| Größe | Eigene Rechnung | SPEC-050 |
|---|---|---|
| Datei, aus der Beschreibung neu aufgebaut | bytegleich mit `referenz.wav`, 2094 Bytes, RIFF-Feld 2086, data 2050 | gleich |
| Quadratsumme [0,1024), exakt als Bruch | 128 | 128 |
| RMS | 0,3535533905932738 | √(1/8) |
| RMS in dBFS | −9,030899869919436 | −9,030899869919436 |
| [1024,1025) | RMS und Peak null, dBFS unbestimmt | null mit Grund Stille |

Die vier Dateien aus ffmpeg enthalten die in ihrer Beschreibung genannten Samples, Formate und Abschnitte.

## Eigene Proben

Jede gültige Datei wurde gelesen, bitweise verglichen und mit Dienst und Pegelmodul gemessen. Die Sollpegel rechnete
Python aus den Float32-Werten.

| Probe | Beobachtung |
|---|---|
| 144 Dateien: PCM 16, 24, 32 und Float32, schlicht und Extensible, Mono und Stereo, sechs Pflichtraten sowie 8001, 11 025 und 191 999 Hz, 1 bis 2501 Frames | Samples bitgleich, Pegel in den Grenzen aus SPEC-050. 16 davon las auch ffmpeg gleich |
| 26 Dateien aus ffmpeg, auch mit `bext`, `levl` und ohne Zusatzabschnitte | Alle angenommen, Samples bitgleich |
| 26 Varianten: Füllbyte vorhanden, nicht gezählt oder fehlend, Zusätze an jeder Stelle, ID3 dahinter, 16 in 24, 16 in 32 und 24 in 32 Bit, sechs Kanalmasken, 1024 Abschnitte, vier leere Dateien, Kontrollfall 27 | Alle wie in LH-FA-26.a |
| 141 Fehlerfälle: jede Kürzung einer Datei, fremde Codecs aus ffmpeg, RF64, 5.1, Ausgabe in eine Pipe, 3 bis 9 Kanäle, falsche Raten und Bits, NaN und ±∞ | 140 abgelehnt mit passender Fehlerart und Position, NaN mit Kanal 1 und Frame 1200. Eine angenommen (V-4) |
| Datei während des Laufs gekürzt auf 1500 Frames und drei Bytes, auf 1024 Frames und auf null | [0,1024) endgültig, [1024,1500) nicht endgültig, Abschluss `failed`, Position richtig. Der Text endet mit „EOF“ (V-3) |
| 1 GiB Stereo ganz gelesen | 268 435 456 Frames, höchstens 30 MiB vom System |

## Regeln „WAV-Container“ gegen Code und Tests

| Regel | Code | Test im Repo |
|---|---|---|
| Reihenfolge, genau ein fmt und ein data, Zusätze überspringen, 1024 Abschnitte, Füllbyte | ja | ja |
| Format unter Angabe von Code und Bitzahl abgelehnt | ja, außer bei fremdem Unterformat (V-2) | ja |
| Gültige Bits, linksbündig, Skalierung nach gespeicherter Breite | ja | ja |
| Kein Kanal, Rate unter 8 kHz, drei bis acht Kanäle mit SPEC-012 | ja | nur drei Kanäle (V-1) |
| Framegröße und Datenrate | ja | ja |
| Angefangener Frame, Daten über Container oder Dateiende | ja | ja |
| Container über Dateiende, einzelnes fehlendes Füllbyte | ja | ja |
| Bytes nach dem Container | ja | ja |
| Prüfung vor dem ersten Sample, Speicher nicht nach Größenangaben | ja | Puffer ja, fmt-Abschnitt nein (V-1) |
| Über 4 GiB, acht Kanälen oder 192 kHz SPEC-011 | ja | ja, Wert acht selbst fehlt (V-1) |
| Kanalbezeichnungen und Maske | ja | ja |
| Fehlerangaben, Kürzung während des Lesens | ja | ja |

## Weitere Stellen gegen Code

| Stelle | Urteil |
|---|---|
| LH-FA-01, LH-FA-26 | im Umfang des Slice erfüllt. Null Bytes sind beschädigt, ein leerer data-Abschnitt ist leer |
| LH-FA-27 | eingehalten. Float-Werte über 1 bleiben erhalten, Kanalfolge und Position stimmen |
| LH-QA-07 | Speicher beim Lesen unabhängig von der Länge. Der einstündige Lauf mit Messung des Prozess-RSS gehört nicht zur DoD |
| SPEC-026, SPEC-039 | eingehalten. Gelesen wird höchstens die geprüfte Datenlänge |
| SPEC-044 | eingehalten. Die Prüfsumme der Datei fehlt weiterhin, der Port nennt das als Grenze |
| SPEC-089 | eingehalten, Codes 1, 3 und Extensible |

## Mutationen

Jede Änderung einzeln in einer Kopie, danach `make test`, dann zurückgenommen. Zwei weitere Änderungen hatten keine
Wirkung auf das Verhalten und sind nicht gezählt. M-41 sprengte in der ersten Fassung die Speichergrenze und lief mit
kleinerem Puffer erneut.

**Liefer-Punkt 1**

| Nr. | Änderung | Ergebnis |
|---|---|---|
| M-1 | PCM 32 Bit abgelehnt | rot |
| M-2 | PCM 24 Bit abgelehnt | rot |
| M-3 | Float32 abgelehnt | rot |
| M-4 | Vorzeichen bei 24 Bit verloren | rot |
| M-5 | 16 Bit als Big Endian | rot |
| M-6 | Teiler 32767 bei 16 Bit | rot |
| M-7 | PCM32 auf 24 Bit gekürzt | rot |
| M-8 | Kanäle vertauscht | rot |
| M-9 | Float auf [−1, 1] begrenzt | rot |
| M-10 | 8 kHz abgelehnt | rot |
| M-11 | 192 kHz abgelehnt | rot |
| M-12 | Rate unter 8 kHz nicht geprüft | rot |
| M-13 | Gültige Bits bei Float32 nicht geprüft | rot |
| M-14 | Mehr gültige als gespeicherte Bits erlaubt | rot |
| M-15 | Jede kleinere Zahl gültiger Bits erlaubt | rot |
| M-16 | 24 gültige von 32 Bit abgelehnt | rot |
| M-17 | Gültige Bits nie geprüft | rot |
| M-18 | Unterformat nicht geprüft | rot |
| M-19 | Zusatzlänge bei Extensible nicht geprüft | rot |
| M-20 | Framegröße nicht geprüft | rot |
| M-21 | Datenrate nicht geprüft | rot |
| M-22 | Kanalmaske ignoriert | rot |
| M-23 | Maske null ergibt Nummern | rot |
| M-24 | Mono heißt links | rot |
| M-25 | Position je Block null | rot |
| M-26 | Länge als unbekannt gemeldet | rot |
| M-27 | Blocklänge 512 | rot |
| M-28 | Zweiter fmt-Abschnitt erlaubt | rot |
| M-29 | Zweiter data-Abschnitt erlaubt | rot |
| M-30 | Füllbyte nicht übersprungen | rot |
| M-31 | Nur bekannte Abschnitte übersprungen | rot |

**Liefer-Punkt 2**

| Nr. | Änderung | Ergebnis |
|---|---|---|
| M-32 | Dateigröße nicht geprüft | rot |
| M-33 | Genau 4 GiB abgelehnt | rot |
| M-34 | Mehr als acht Kanäle ergeben SPEC-012 | rot |
| M-35 | Rate über 192 kHz angenommen | rot |
| M-36 | Mehr als zwei Kanäle angenommen | rot |
| M-37 | Vier bis acht Kanäle angenommen | **grün** (V-1) |
| M-38 | Null Kanäle angenommen | rot |
| M-39 | Acht Kanäle ergeben SPEC-011 | **grün** (V-1) |
| M-40 | fmt-Abschnitt in der Länge aus dem Header reserviert | **grün** (V-1) |
| M-41 | Puffer nach Datenlänge reserviert | rot |
| M-42 | Zahl der Abschnitte unbegrenzt | rot |
| M-43 | Abschnitt darf über den Container reichen | rot |
| M-44 | Abschnittslänge nicht geprüft | rot |

**Liefer-Punkt 3**

| Nr. | Änderung | Ergebnis |
|---|---|---|
| M-45 | Angefangener Frame angenommen | rot |
| M-46 | Position des angefangenen Frames falsch | rot |
| M-47 | Position der Kanalzahl falsch | rot |
| M-48 | Leer trotz folgender Bytes angenommen | rot |
| M-49 | Bytes nach dem Container immer abgelehnt | rot |
| M-50 | Fehlendes Füllbyte abgelehnt | rot |
| M-51 | Container über dem Dateiende angenommen | rot |
| M-52 | Fehlender data-Abschnitt ergibt leer | rot |
| M-53 | data vor fmt nicht gemeldet | rot |
| M-54 | Kennung WAVE nicht geprüft | rot |
| M-55 | RIFX angenommen | rot |
| M-56 | Vollständige Frames vor dem Lesefehler verworfen | rot |
| M-57 | Position des Lesefehlers auf Blockbeginn | rot |
| M-58 | Lesefehler nicht endgültig | rot |
| M-59 | Format fehlt bei nicht endlichem Wert | rot |
| M-60 | Datei nach Ablehnung offen | rot |
| M-61 | Öffnen wartet auf eine Pipe | rot |
| M-62 | Besondere Dateien zugelassen | rot |
| M-63 | Pfad steht im Fehler | rot |

## Plan gegen Code

| Zeile aus §3 | Urteil |
|---|---|
| `src/adapters/driven` | umgesetzt im Paket `medien`, ohne Fremdmodul |
| `src/bootstrap/full` | umgesetzt, nur Tests und Referenzdatei. Kein Programm bindet den Leser, wie geplant |
| `spec/specification.md` | umgesetzt in einem eigenen Commit vor dem Code |
| `repo.mk`, `harness/README.md` | umgesetzt, `wav-fuzz` steht nicht in den Gates |
| Testdateien | umgesetzt. Je Format und Pflichtrate ein Fall, leere, defekte und veränderte Dateien |

- **Nicht in §3:** nichts. `missQuelle` in `lesebetrieb_test.go` ist aus bestehendem Testcode herausgelöst.
- **Ausschlüsse aus §1:** eingehalten. Drei bis acht Kanäle enden mit SPEC-012 und der Kanalzahl.
- **[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md):** eingehalten. Der Leser importiert nur Modell und Driven
  Port, keine neue Kante.
- **[ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md):** eingehalten. Core und seine Erlaubnisliste sind
  unverändert.

## Befunde

HIGH: keine. MEDIUM: keine. LOW: 3. INFO: 2.

| ID | Kategorie | Befund | Pfad | Vorschlag |
|---|---|---|---|---|
| V-1 | LOW | Zwei Zusagen aus Liefer-Punkt 2 hält kein Test, der Code ist richtig. Reserviert der Leser den fmt-Abschnitt in der Länge aus dem Header, bleibt alles grün (M-40), bei einer großen Datei wären das bis zu 4 GiB. Ebenso, wenn er vier bis acht Kanäle annimmt (M-37) oder acht mit SPEC-011 ablehnt (M-39) | `src/adapters/driven/medien/container.go:132`, `src/adapters/driven/medien/container_test.go:162` | Dünn belegte Datei mit großem fmt-Abschnitt in `TestSpeicherbedarf`, Fall mit acht Kanälen in `TestAblehnung` |
| V-2 | LOW | Ein fremdes Unterformat bei Extensible, etwa Ambisonics, wird mit seiner GUID als Hexfolge abgelehnt. LH-FA-26.a verlangt bei jedem anderen Format Code und Bitzahl, die Bitzahl fehlt | `src/adapters/driven/medien/format.go:120` | Bitzahl ergänzen oder die Regel für fremde Unterformate anpassen |
| V-3 | LOW | Wird die Datei während des Lesens kürzer, lautet die Meldung „Lesen scheitert: EOF“. Format und Position stimmen, den Grund versteht ein Anwender nicht. LH-FA-01 verlangt einen verständlichen Fehler | `src/adapters/driven/medien/quelle.go:124` | `io.EOF` als „Datei endet vorzeitig“ melden |
| V-4 | INFO | Eine nicht abgeschlossene Aufnahme mit data-Länge null und passender Containergröße gilt als leer, wenn bis zu 8 KiB Stille folgen. Die Nullbytes lesen sich als leere Abschnitte. Die Regeln lassen das zu, ihre Absicht bei leerem data-Abschnitt ist eine andere. Mit hörbaren Samples lehnte der Leser die Probe ab | `src/adapters/driven/medien/container.go:120` | Annehmen oder Abschnitte mit Kennung aus Nullbytes nach leerem data-Abschnitt ablehnen |
| V-5 | INFO | Der Leser lehnt drei Fälle ab, die LH-FA-26.a nicht nennt: ein bis sieben Restbytes im Container, einen Zusatzabschnitt über das Containerende und Extensible mit zu wenigen Feldern. Der erste kann auch sonst brauchbare Dateien treffen, das berührt das zweite Risiko aus §6 | `src/adapters/driven/medien/container.go:98` | Regeln ergänzen und über Restbytes nach vollständigem data-Abschnitt bewusst entscheiden |

## Behauptet, aber nicht belegt

- „Keine Reservierung richtet sich ungeprüft nach Angaben des Headers“ hält im Repo nur für die Samplepuffer ein
  Test (V-1).
- Der Fuzz-Lauf von 30 s ohne Fund ist aus dem Auftrag übernommen. Eigene Belege sind die Fehlerfälle oben und
  `TestVeraenderteHeader`, das in jedem Lauf alle einzeln veränderten Bytes prüft.

## Nicht geprüft

- `make gates` als ganzer Lauf, `make wav-fuzz`, `make lint`, `make arch-check` und `make race-check`
- Ausführung auf arm64
- Eine Datei mit 4 GiB ganz gelesen, der einstündige Lauf und der Prozess-RSS aus LH-QA-07
- Dateien aus Aufnahmegeräten und anderen Programmen als ffmpeg und Python
- Eine Datei, deren Samples sich während des Lesens ändern. Der Code nennt das als Grenze
- Closure-Punkte

## Vor dem Schließen zu tun

1. V-1 bis V-3 beheben oder mit Grund annehmen.
2. V-4 und V-5 entscheiden und den Ausgang des zweiten Risikos darauf stützen.
3. Review-Report auswerten, Ausgang beider Risiken setzen, Register fortschreiben, §7 füllen, DoD abhaken, `make gates`.
