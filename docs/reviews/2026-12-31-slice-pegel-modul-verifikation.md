# Verifikation: slice-pegel-modul — 2026-12-31

**Gegenstand:** `slice-pegel-modul`, Commit `75e14e3` auf `main`, Diff `edf5850..75e14e3`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADR · **Modell:** claude-opus-5-6

**Bezug:** [LH-FA-03](../../spec/lastenheft.md#lh-fa-03--analysemodule-auswählen-und-erweitern),
[LH-FA-04](../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen),
[LH-QA-05](../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit),
[LH-QA-06](../../spec/lastenheft.md#lh-qa-06--wartbarkeit),
[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md),
[ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) (`Accepted`),
[ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md),
[SPEC-001](../../spec/specification.md#spec-001--modulprofil-und-auftrag),
[SPEC-033](../../spec/specification.md#spec-033--blockübergaben-und-modulbindung),
[SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl)

**Umgebung:** linux/amd64, Kopie außerhalb des Arbeitsbaums mit 2 GB Speichergrenze, alle Läufe über `make`. Der
Review-Report zum selben Stand wurde nicht gelesen.

## Ergebnis

Die drei Liefer-Punkte sind erfüllt, ein Rechenfehler im Modul wurde nicht gefunden. Die mitgelieferten Tests halten
das aber nur zum Teil fest: Werte überlappender und verkürzter Fenster und der Teilstand beim Abbruch sind ungeprüft
(V-1), und der Vertragstest nimmt ein Modul an, das nie eine Messung liefert (V-2).

| Punkt | Urteil | Beleg |
|---|---|---|
| 1: Sollwerte, Stille, Sinus | erfüllt | Abschnitt „Nachgerechnet“. `TestReferenzauftrag` und `TestSinus` prüfen dasselbe an weniger Punkten |
| 2: Aufteilungen und Lücke | erfüllt | `TestReferenzauftrag` mit 63, 961, 1 und mit 1025 einzelnen Frames, `TestLuecke`, dazu eigene Rechnung. Lücken der Tests in V-1 |
| 3: Vertragstest | erfüllt | `TestVerstoesse` meldet zu jeder Operation mindestens einen Verstoß. Von 24 eigenen Verstößen bleiben zehn ohne Befund, siehe V-2 und V-3 |
| `make gates` | grün | In der Kopie am unveränderten Stand ausgeführt, Exit 0 nach 33 s. Der Nachweis im Repo nennt ebenfalls `75e14e3` |
| Doku-Update | erfüllt | `harness/README.md` §Safety and scope boundaries nennt die Pegelmessung als Modul im Kern ohne Aufrufer. Das trifft zu |
| Review, Closure-Notiz, Register, Risiken, Paarungen | offen | Stehen nach Auftrag noch aus, kein Mangel |

## Nachgerechnet

Eigene Tests in der Kopie. Die Sollwerte folgen direkt der Definition: Fenster k beginnt bei k · Hop, RMS ist die
Wurzel aus dem Mittel der Quadrate über die vorhandenen Frames.

| Gegenstand | Ergebnis |
|---|---|
| Referenz [0,1024) | 512 Werte mit Betrag 0,5 ergeben die Quadratsumme 128 und RMS √(1/8). Ist 0,3535533905932738, Peak 0,5, −9,030899869919436 dBFS |
| Referenz [1024,1025) | RMS und Peak 0, dBFS `undefined` mit Grund `silence` |
| Sinus | 1200 Fälle: 30 Frequenzen von 100 Hz bis 9,5 kHz, 10 Pegel von −40 bis −6,7 dBFS, Phase 0 und 1,1, Fenster 1024 und 4800. Größte Abweichung von RMS, Peak und dBFS 5 · 10⁻⁷ dB, erlaubt sind 0,2 dB |
| Fensterfolge und Werte | Rauschen auf drei Kanälen, 2500 Frames, acht Paare aus Fenster und Hop (darunter 1024/256, 64/1 und 5/9), drei Aufteilungen: alle Intervalle, Reihenfolgen und Werte stimmen |
| Lücke und Abbruch | Dieselben acht Paare mit zwei Kanälen: Vor der Lücke nur volle Fenster, danach Beginn am Ende der Lücke ohne alte Samples, beim Abbruch alle angefangenen Fenster |
| Nicht endliche Werte | NaN, +∞, −∞ und 10³⁹ lehnt schon das Anlegen des Blocks ab. Das Modul selbst bekommt solche Werte nicht |

**Abdeckung der mitgelieferten Tests.** Der Sinustest enthält die Ränder 100 Hz, 10 kHz, −40 und −3 dBFS mit einem
Fenster von 4800 Frames. Er prüft RMS und Peak, nicht `rms_dbfs`.
Status und Grund bei Stille prüft nur das Fenster mit einem Frame.

## Mutationen am Modul

Je Zeile eine Änderung am Produktcode, danach `make test`. „Eigene“ sind die Tests aus „Nachgerechnet“.

| Nr. | Änderung | Mitgelieferte Tests | Eigene |
|---|---|---|---|
| M-1 | Fensterstart um einen Frame verschoben | rot | nicht ermittelt |
| M-2 | Hop durch Fensterlänge ersetzt | rot | rot |
| M-3 | Beim Weiterrücken entfallen die neuesten statt der ältesten Samples | **grün** | rot |
| M-4 | Am Ende nur ein Restfenster | rot | rot |
| M-5 | Abschluss ohne Restfenster | rot | rot |
| M-6 | Abbruch ohne Teilstand | **grün** | rot |
| M-7 | Abbruch mit anderem Vorbehalt | rot | nicht geprüft |
| M-8 | Samples bleiben nach der Lücke | rot | rot |
| M-9 | Fenster und Samples bleiben nach der Lücke | rot | rot |
| M-10 | Zurücksetzen leert nichts | rot | nicht ermittelt |
| M-11 | Zurücksetzen behält nur die Samples | rot | nicht geprüft |
| M-12 | Peak ohne Betrag | rot | rot |
| M-13 | Anderer Grund bei Stille | rot | nicht geprüft |
| M-14 | Stille schon bei RMS bis 0,005, also bei etwa −46 dBFS | **grün** | rot |
| M-15 | Verkürzte Fenster mit Nullen auf 1024 Frames aufgefüllt | **grün** | rot |
| M-16 | Kanalindex immer 0 | rot | rot |
| M-17 | Lücke als Messung ausgegeben | rot | nicht geprüft |
| M-18 | Index im Block nicht beachtet | rot | rot |
| M-19 | Pause zwischen Fenstern mitgemessen | rot | rot |
| M-20 | Restfenster nach Kanal statt nach Beginn geordnet, zugleich andere Kennung der Lücke | **grün** | rot |
| M-21 | Latenz, Speicher und Bedarf falsch, gebündelt | **grün** | nicht geprüft |
| M-22 | 64-fache Überdeckung abgelehnt | rot | rot |
| M-23 | Vorgabe 512 statt 1024 | rot | rot |
| M-24 | Längstes Fenster 48 000 statt 192 000 Frames | **grün** | nicht geprüft |
| M-25 | Verlauf vergleicht nur die Stromkennung | rot | nicht geprüft |
| M-26 | Prüfung auf Lücke ohne Dauer entfernt | grün, gleichwertig | — |

M-26 ändert kein Verhalten: Eine Lücke ohne Dauer hat auch keinen Ort und wird deshalb weiterhin abgelehnt.

## Verstöße gegen den Modulvertrag

Eine Hülle um das Pegelmodul verfälscht je eine Operation, geprüft mit zwei Kanälen, Fenster 100 und Hop 40. Keiner
dieser Verstöße steht so in `vertrag_test.go`. Die Hülle ohne Verstoß bleibt ohne Befund.

| Operation | Gemeldet | Nicht gemeldet |
|---|---|---|
| Profil | doppelter Schlüssel, leerer Kanalbereich, kein Ausgang | Vorgabe über der eigenen Obergrenze |
| Planen | zu großer Wert begrenzt statt abgelehnt, übergebene Werte verändert | falsche Latenz |
| Starten | zweite Instanz beginnt mit fremdem Stand | — |
| Verarbeiten | Fehler mit Verbrauch, Wert hängt vom Blockrest ab | negativer Bedarf, alle Ausgaben unterdrückt, letzter Kanal fehlt |
| Lücke | Intervall einen Frame zu kurz, doppelt markiert | Lücke aus fremdem Abschnitt angenommen |
| Abschließen | letzte Ausgabe doppelt | Restfenster verloren |
| Abbrechen | fremder Grund, abgelehnter Abbruch beendet den Lauf | Teilstand verloren |
| Zurücksetzen | ohne Wirkung | abgelehntes Zurücksetzen beendet den Lauf (vom Vertrag nicht geregelt) |
| Alle zusammen | — | Modul liefert nie eine Messung |

## Plan gegen Code

| Zeile aus §3 | Urteil |
|---|---|
| `src/hexagon/services/operatoren` | umgesetzt, Rechnung in float64 |
| `src/hexagon/services/analyse` | umgesetzt im Unterpaket `pegel` |
| `src/hexagon/model` | umgesetzt in `modul` und `modul/vertrag` |
| `.golangci.yml` | zum Teil: Eintrag für den Modulvertrag vorhanden, für den Vertragstest nicht, siehe V-7 |
| Testdateien | umgesetzt, Sollwerte aus den Integercodes berechnet |

- **Nicht im Plan, begründet:** `Block.Ort`, das exportierte `Ort.Pruefe` und die Indizes in `umwandlung.Anhaengen`
  braucht das Modul für den Teilverbrauch. Die Prüfung des Zahlenformats führt die neue Signatur.
- **Nicht im Plan, ohne Begründung:** Änderung der Spezifikation, siehe V-6.
- **Ausschlüsse aus §1:** eingehalten. Der Framezähler liegt nur in der Testdatei des Vertrags.
- **[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md):** Importe grün in `make gates`. Hinweise in den
  Paketkommentaren fehlen, siehe V-5.
- **[ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md):** eingehalten. Zustand und Rechnung in float64, der
  Vergleich bei `GOMAXPROCS` 1, 3 und 4 besteht für das Modul, der ganze Auftrag folgt mit `slice-pegel-lauf`.
- **[ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md):** eingehalten. Der Vertragstest liegt unter dem Modell,
  prüft alle genannten Operationen, und nur Testdateien importieren ihn.

## Befunde

HIGH: keine.

| ID | Kategorie | Befund | Pfad | Vorschlag |
|---|---|---|---|---|
| V-1 | MEDIUM | Werte überlappender Fenster, Werte verkürzter Fenster, der Teilstand beim Abbruch und die Reihenfolge der Restfenster bei mehreren Kanälen sind ungeprüft (M-3, M-6, M-15, M-20). `TestFensterfolge` verwendet nur Stille und vergleicht nur Intervalle, das Restfenster der Referenz enthält nur eine Null. SPEC-050 legt alle vier Punkte fest | `src/hexagon/services/analyse/pegel/pegel_test.go:204` | Einen Test mit unregelmäßigem Signal auf zwei Kanälen und Hop kleiner als Fenster ergänzen, der jeden Wert gegen die Definition rechnet, einmal mit Abschluss und einmal mit Abbruch |
| V-2 | MEDIUM | Der Vertragstest meldet nicht, wenn Abschließen den Rest oder Abbrechen den Teilstand verliert. Auch ein Modul, das nie eine Messung liefert, besteht. Beide Ausgaben sind der in SPEC-033 genannte Ausgang dieser Operationen. Die „GRENZE“ im Paketkommentar nennt nur fachlich falsche Werte (`AGENTS.md` §3.8) | `src/hexagon/model/modul/vertrag/operationen.go:300` | Mindestens eine Messung je Lauf verlangen und den Teilstand eines Abbruchs mit dem Abschluss an derselben Position vergleichen, abgesehen vom Vorbehalt. Sonst in „GRENZE“ aufnehmen |
| V-3 | LOW | Weitere Verstöße bleiben ohne Befund: Lücke aus fremdem Abschnitt, Vorgabe außerhalb der eigenen Grenzen, fehlender Kanal, negativer Bedarf, falsche Latenz. Beim Pegelmodul fallen auch falsche Angaben zu Latenz, Speicher und Bedarf nicht auf (M-21) | `src/hexagon/model/modul/vertrag/operationen.go:235` | Lücke mit fremdem Abschnitt, fremdem Strom und fremder Rate prüfen, Vorgaben gegen die Grenzen halten, Latenz und Bedarf mit der ersten Ausgabe vergleichen |
| V-4 | LOW | Der Speicher ist zu klein angegeben, weil der Puffer durch Anhängen wächst: 8192 statt 10 240 Bytes bei 1024 Frames, 1 536 000 statt 1 753 088 Bytes bei 192 000 Frames. Der Vertrag beschreibt die Angabe als Bedarf einer Instanz für Samples, die Planung soll damit rechnen | `src/hexagon/services/analyse/pegel/pegel.go:89` | Puffer mit der Fensterlänge anlegen |
| V-5 | LOW | Die Paketkommentare von `pegel`, `operatoren` und `vertrag` sagen nicht, dass die Pakete nicht zur öffentlichen API gehören. [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) verlangt das, `web` und `cli` haben den Hinweis | `src/hexagon/services/analyse/pegel/pegel.go:1` | Hinweis ergänzen |
| V-6 | LOW | SPEC-121 und zwei Sätze in SPEC-050 sind neu. Plan §3 und die Commit-Nachricht nennen die Änderung nicht. Inhaltlich passt sie zu LH-FA-02.a und zum Code. Die Obergrenze 192 000 Frames hält kein Test (M-24) | `spec/specification.md:10232` | In der Closure-Notiz nennen und die Grenzen aus SPEC-121 im Test festhalten |
| V-7 | INFO | Plan §3 kündigt einen Eintrag für das Paket des Vertragstests an, [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) sieht die Ausnahme vor. Der Code kommt ohne sie aus, `make lint` ist grün. Das Profil ist damit strenger als die ADR | `.golangci.yml:91` | So lassen und in der Closure-Notiz nennen |
| V-8 | INFO | SPEC-001 zählt Beobachtungsbedarf und Latenz zum Modulprofil. Die Latenz steht im Plan, weil sie vom Fenster abhängt, der Beobachtungsbedarf fehlt. Die „GRENZE“ des Pakets nennt nur Ereignisse und Seed | `src/hexagon/model/modul/profil.go:62` | In „GRENZE“ aufnehmen |
| V-9 | INFO | Eine zu hohe Schwelle für Stille fällt bis 0,005 nicht auf (M-14), weil kein Test `rms_dbfs` bei leisen Signalen liest | `src/hexagon/services/analyse/pegel/pegel_test.go:249` | `rms_dbfs` im Sinustest mitprüfen |

## Nicht geprüft

- Ausführung auf arm64. Die Ergebnisse dort sind nur gebaut, das Risiko aus §6 bleibt offen
- Ein Modul, das den Block über die Rückkehr hinaus festhält
- Rechenzeit, auch bei 64-facher Überdeckung und längstem Fenster
- `make gates` im Hauptrepo. Ausgeführt wurde der Lauf in der Kopie
- Sinus bei anderen Raten als 48 kHz und eigene Rechnung genau bei −3 dBFS und 10 kHz. Beide Ränder deckt `TestSinus`
- Aussagen der Commit-Nachrichten und die Closure-Punkte

## Vor dem Schließen zu tun

1. V-1 und V-2 beheben, V-3 bis V-6 beheben oder annehmen.
2. Review-Report auswerten und Blockierendes beheben.
3. Ausgänge der zwei Risiken setzen, Register fortschreiben, §7 mit Lerneintrag füllen, DoD abhaken, `make gates`.
