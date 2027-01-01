# Review-Report: slice-pegel-abruf — 2027-01-01

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** Diff `be991c4..4afb4f2` mit Spezifikation (`d8404be`) und Umsetzung (`9d9fee8`, `4afb4f2`)

**Skill:** `.harness/skills/reviewer.md` @ `cf010e7` ·
**Modell:** claude-opus-5-6 · **Datum:** 2027-01-01

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis; die `<Platzhalter>` darin sind Formbeispiele)*. Dieser
> Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link
> (`v<X.Y.Z>` · `regelwerk/<datei>.md` §<Abschnitt>). Der vendored Baum trägt
> genau einen Tag; der Sprung löscht den alten, und ein Link darauf färbt beim
> nächsten Bump ein Artefakt rot, das niemand mehr anfassen darf. Ein `pfad`-Feld
> auf den **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den
> Stand des Laufs und darf ihn festhalten (`v<X.Y.Z>` ·
> `regelwerk/grundlagen-harness-dateien.md` §harness/README.md als
> Einstiegspunkt — diese Zeile ist selbst ein Beispiel der Form).

**Eingangs-Kontext** (die Verträge, gegen die geprüft wurde — ohne
diese Liste ist der Lauf nicht reproduzierbar):

- Slice-Plan `slice-pegel-abruf`
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md),
  [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md)
- [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
  [LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz)
- [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
  [SPEC-003](../../spec/specification.md#spec-003--ergebnisdatensatz),
  [SPEC-022](../../spec/specification.md#spec-022--bibliothek-und-cli),
  [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port)
- `AGENTS.md` §3
- Report zu `slice-pegel-auftrag` vom selben Tag

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Ein Abruf, dessen Gegenseite nicht liest, hält sein Ergebnis ohne Frist fest, auch nachdem ein neuer Lauf es ersetzt hat. Jeder weitere ersetzte Lauf mit stockendem Abruf kommt hinzu. Mit 8 vollen Ergebnissen wuchs das Programm von 87 auf 633 MB, ohne Stocken blieb es unter 95 MB (P-1). Die Spezifikation begrenzt die Ergebnisablage auf 64 MiB je Sitzung und entfernt beim Ersetzen die Bindung des alten Stands. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156), Abschnitte „Speicher und Medien“ und „Abbruch und Aufräumen“ | `src/adapters/driving/web/datensatz.go` · „for d := range saetze {“ (Z. 84) | ja, mit einem Test, der Ergebnisse ohne Lesen abruft und die Läufe ersetzt | Langsame Gegenseite hält Speicher ohne Grenze |
| F-2 | MEDIUM | Das Programm, das `make full-check` baut, meldet als `build_version` immer `(devel)`, denn das Skript baut mit `-buildvcs=false`. Zwei Stände sind damit im Status nicht zu unterscheiden. Einen anderen Weg zum fertigen Programm bietet `make` nicht. Der Test merkt es nicht: Er baut selbst und schaltet die Angabe dafür mit `-buildvcs=auto` ein (P-2). | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156), Feld `build_version`, `AGENTS.md` §3.8 (Einstieg, den `make` verwendet) | `src/bootstrap/fullauftrag_test.go` · „"GOFLAGS=-buildvcs=auto"“ (Z. 44), `tools/harness/full-check.sh` · „GOFLAGS=-buildvcs=false“ | ja, mit der Bauangabe in `bin/full` | Test baut anders als das Produkt |
| F-3 | MEDIUM | Zwei neue Zusagen hält kein Test. Erstens: `finished` erscheint erst nach dem Freigeben der Mediendatei. Wird der Platz vor dem Löschen frei, bleiben alle Tests des Pakets `web` grün und die drei Auftragstests am Programm in je drei Läufen ebenso. Zweitens: Im Speicher liegt vom Array höchstens ein Puffer und ein Datensatz. Ein Puffer von 512 MiB bleibt grün (P-3). Das Muster war in `slice-pegel-upload` und `slice-pegel-auftrag` LOW, deshalb gilt hier MEDIUM. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156), Abschnitt „Auftragsstatus“, `AGENTS.md` §3.8 | `src/adapters/driving/web/auftraege.go` · „a.entferne(datei)“ in `fuehreAus`, `src/adapters/driving/web/datensatz.go` · „im Speicher liegt davon höchstens ein Puffer“ (Z. 70) | ja, durch Gegenprobe in `make test` | Test hält neue Zusage nur zum Teil |
| F-4 | INFO | Das neue Feld `frames` schließt markierte Lücken ein. Der vorhandene Absatz zum Fortschritt zählt n als „lückenlos übernommene“ Frames. Ob die Ansicht `frames` als n einsetzen darf, sagt der Text nicht. Bei WAV-Dateien entsteht keine Lücke, der Unterschied ist heute nicht auslösbar. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156), Abschnitte „Auftragsstatus“ und „Zustände und Fortschritt“ | `spec/specification.md` · „Übernommene Frames ab Beginn der Aufnahme, markierte Lücken eingeschlossen“ | nein | Zwei Wortlaute für dieselbe Größe |
| F-5 | INFO | `status_test.go` ist nicht mit `gofmt` formatiert, ebenso zwei ältere Testdateien. `make lint` prüft die Formatierung nicht und bleibt grün. | Maintainability | `src/adapters/driving/web/status_test.go` · „"Ereignisse":“ | nein — kein Gate prüft es | Formatierung ohne Sensor |

## Geprüfte Abläufe ohne Befund

- **Gleichzeitige Abrufe:** 6 Klienten lasen unter dem Race Detector 12 s lang Stand, Status und Ergebnis, während 79
  Läufe einander ersetzten. 1829 Statusantworten, 258 Ergebnisse, 11-mal 404 beim Ersetzen. Kein Datenrennen, keine
  fallende Statusnummer, keine gleiche Nummer mit anderem Inhalt, kein 409 auf das Ergebnis nach `finished`. Jeder Start
  unmittelbar nach `finished` erhielt 202.
- **Schema:** Jedes dieser Ergebnisse und fünf Randfälle hatten die Pflichtfelder, Schreibweisen und Wertregeln aus
  [SPEC-003](../../spec/specification.md#spec-003--ergebnisdatensatz). Randfälle: Datei ohne Frames, größter und
  kleinster Float32-Wert, NaN und Unendlich. Die beiden letzten enden mit `failed` und SPEC-012.
- **Programmende während des Abrufs:** Stockende Abrufe enden nach 2,1 s. Der Empfänger erhält einen Lesefehler, kein
  scheinbar vollständiges Ergebnis.
- **Abgebrochene Verbindung:** Nach dem Trennen ist der Speicher des Abrufs wieder frei.
- **Datenschutz:** Diagnosen nennen weder Pfad noch Dateinamen. Der WAV-Leser entfernt den Pfad aus Systemfehlern.
- **Kommentare:** Die Zusagen zu Frame null, Schloss und Ersetzen treffen zu. Kein Kommentar beschreibt Verworfenes.

## Belege

Die Proben liefen in einer Kopie von `4afb4f2` über `make` mit eigenem Cache-Verzeichnis. Die Kopie ist gelöscht.

- **P-1, stockende Abrufe.** 8 Läufe nacheinander, jeder füllt die Ablage mit 113 352 Messungen. Nach jedem Lauf eine
  Verbindung, die das Ergebnis anfordert und nicht liest. Speicher des Programms (VmRSS) nach jedem Lauf:

  | Lauf | 1 | 2 | 3 | 4 | 5 | 6 | 7 | 8 |
  |---|---|---|---|---|---|---|---|---|
  | nicht gelesen, MB | 87 | 173 | 244 | 313 | 389 | 457 | 533 | 633 |
  | nach 100 000 Bytes getrennt, MB | 85 | 86 | 87 | 84 | 88 | 89 | 94 | 95 |

- **P-2, Programmversion.** `bin/full/linux-amd64/dsp-analyser` im Repo, gebaut am Tag des Reviews, trägt als Version
  des Hauptmoduls `(devel)`. Diesen Wert liest `programmversion`.
- **P-3, Verstöße im Code.** 6 Änderungen einzeln, geprüft mit allen Tests des Pakets `web`.

  | Ergebnis | Änderung |
  |---|---|
  | rot | Status ohne Schloss (Race Detector), Abbruch als `completing`, `seeds` als JSON-null, Statusnummer läuft über Aufträge weiter |
  | grün | Platz frei vor dem Löschen (F-3), ganze Antwort im Puffer (F-3) |

- **P-4, Sensoren in der Kopie.** `make lint`, `make race-check` und `make arch-check` grün. Die fünf Tests des
  Full-Programms zu Auftrag, Ablagegrenze, Lesefehler und Ende bestanden in je drei Durchgängen.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driving/web` | geprüft, ohne weiteren Befund als F-1, F-3 und F-5 |
| `src/bootstrap` | geprüft, ohne weiteren Befund als F-2 |
| `spec/specification.md` | geprüft, ohne weiteren Befund als F-4: keine `ARC-*`-Kennung, Historie ergänzt |
| `README.md`, `README.de.md`, `harness/README.md` | geprüft, ohne Befund: Der beschriebene Stand trifft zu |
| `docs/plan/planning` | geprüft, ohne Befund: Verschiebungen als eigene Commits, Zustandsfelder ohne Chronik |

**Nicht geprüft:** `make gates` als Ganzes, `make web-check`, `make web-bundle-check` und `make browser-check`, arm64,
ein Programm mit eingetragenem Quellstand, Verhalten echter Browser beim Abruf, Lücken in der Aufnahme, ein Ausfall der
Ergebnisablage im Lauf und die Erfüllung der DoD. Das Schema prüfte eigener Testcode, kein unabhängiger Leser.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 3 |
| LOW | 0 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Langsame Gegenseite hält Speicher ohne Grenze · Test baut anders als das Produkt ·
Test hält neue Zusage nur zum Teil · Zwei Wortlaute für dieselbe Größe · Formatierung ohne Sensor

„Test hält neue Zusage nur zum Teil“ trat schon in mehreren Reviews dieser Welle auf und gehört zu
`BEO-GES/pruefung-laesst-umwege-offen`.

## Verdikt

**Merge-blockierend:** ja, wegen F-1 bis F-3. Status und Ergebnis selbst waren in allen Proben richtig.

**Übergabe:** F-1 bis F-3 gehen an den Implementer, F-4 an `slice-pegel-ansicht`, F-5 an den Steering-Loop. Die
Finding-Klassen gehen in die Slice-Closure §7. Der Report ersetzt keine Verifikation gegen die DoD.
