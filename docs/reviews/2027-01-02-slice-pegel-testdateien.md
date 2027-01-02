# Review-Report: slice-pegel-testdateien — 2027-01-02

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** Commit `efab6f0` (Diff `024cf6f..efab6f0`)

**Skill:** `.harness/skills/reviewer.md` @ `cf010e7` ·
**Modell:** claude-opus-5-6 · **Datum:** 2027-01-02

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

- Slice-Plan `slice-pegel-testdateien`
- [ADR-0009](../plan/adr/0009-automatischer-browsertest.md)
- [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse)
- [SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl)
- `AGENTS.md` §3, Sensor-Seite zu `make browser-check`
- Report zu `slice-pegel-start-ohne-code` vom 2027-01-02

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | LOW | Die Sollwerte von `sinus-stereo.wav` weichen in der letzten Stelle von der Datei und von der Anzeige ab. Die Beschreibung nennt 0,353553 FS, 0,176777 FS und −15,0515 dBFS. Die Nachrechnung ergibt 0,35355226 FS, 0,17677565 FS und −15,05155 dBFS, die Seite zeigt 0,353552, 0,176776 und −15,05155. Genannt sind die Werte des idealen Sinus, die Datei enthält auf 16 Bit gerundete Samples. Wer von Hand misst und vergleicht, sieht eine Abweichung ohne Erklärung. Die Tests lassen 10⁻⁴ zu und melden sie nicht. Die Messung selbst ist richtig. | Maintainability, Slice-Plan §1 (Handprobe mit erwartetem Ergebnis) | `src/bootstrap/full/testdata/README.md` · „Kanal 1: 0,176777 FS und −15,0515 dBFS“ (Z. 9) | nein — kein Gate hält die Sollwerte der Beschreibung | Beschriebener Sollwert weicht von der Datei ab |
| F-2 | LOW | Der Bestandstest prüft nur von der Datei zur Beschreibung. Eine Zeile für eine nicht vorhandene Datei und eine zweite, veraltete Zeile zu `stille.wav` mit falscher Prüfsumme blieben grün (P-3). Auslöser: Eine Datei wird entfernt oder ersetzt, und ihre alte Zeile bleibt stehen. | `AGENTS.md` §3.8 („meldet alles andere“) | `src/bootstrap/full/testdateien_test.go` · „if !slices.ContainsFunc(zeilen, func(zeile string) bool {“ (Z. 48) | ja, in `make test` | Prüfung lässt Umwege offen |

## Geprüfte Fragen ohne Befund

- **Skript und Prüfsummen:** Das Skript aus der Beschreibung erzeugt alle sechs Dateien bytegleich. Alle Prüfsummen
  stimmen, `referenz.wav` ist gegenüber dem früheren Stand unverändert.
- **Inhalt:** Kanäle, Rate, Format, Framezahl und die Lage des ungültigen Werts stimmen. `abgeschnitten.wav` besteht
  aus den ersten 1000 Bytes von `referenz.wav`.
- **Leere Datei:** Der entfernte Test `TestLeereDatei` prüfte auch Art, Beginn und Ende des Abschlusses. Der neue Test
  prüft nur Zahl und Abschluss. Die Zusage [0,0) halten `TestLeereQuelle` und `TestLeererLauf` weiter (P-3).
- **Defekte Datei, ungültiger Wert, duplizierter Tab:** Die Dateien entsprechen den früher erzeugten Bytes, nur
  `stille.wav` hat im Fall mit dupliziertem Tab zwei Kanäle und 1024 Frames statt einem und drei. Die Erwartung ist
  angepasst und gleich streng.
- **`missQuelle`:** Ein Fehler gilt nur noch zusammen mit dem Abschluss „fehlerhaft“ als zulässig. Alle Aufrufer prüfen
  den Abschluss selbst, ein unerwarteter Fehler bleibt rot.
- **Gebautes Programm:** Eingebettet wird nur `dist`. Samples, Dateinamen und Beschreibung kommen in keinem der vier
  gebauten Programme vor.
- **Hard Rules:** Keine Unterdrückung von Befunden, keine gelockerte Prüfung, keine Chronik in Kommentaren. Die
  Kennungen im Commit stimmen.

## Belege

Die Proben liefen in einer Kopie von `efab6f0` über `make` mit eigenem Cache-Verzeichnis. Die Kopie ist gelöscht.

- **P-1, Nachrechnung.** Ein eigenes Python-Skript las Kopf und Samples und bildete RMS, Spitzenwert und Pegel je
  Fenster und Kanal. In `sinus-stereo.wav` sind alle 96 Fenster je Kanal gleich.
- **P-2, Anzeige.** Der Browsertest gab die Werte der Tabelle zu `sinus-stereo.wav` aus. Alle vier Kombinationen
  zeigten die in F-1 genannten Werte.
- **P-3, Verstöße.**

  | Ergebnis | Änderung |
  |---|---|
  | rot in `make test` | ein Byte in `sinus-stereo.wav` geändert, `leer.wav` entfernt, `neu.wav` ohne Beschreibung ergänzt |
  | rot in `make test` | Abschluss einer leeren Aufnahme endet bei 1 statt 0, gemeldet von `TestLeereQuelle` und `TestLeererLauf` |
  | rot in `make browser-check` | Kanäle in `sinus-stereo.wav` vertauscht, ungültiger Wert bei Frame 4000 statt 5000. Der Go-Test der Dateien war dafür entfernt |
  | grün (F-2) | Zeile für eine nicht vorhandene Datei, zweite Zeile zu `stille.wav` mit falscher Prüfsumme |

- **P-4, Sensoren in der Kopie.** `make test`, `make lint`, `make web-check` mit 101 Tests und `make browser-check` mit
  64 Läufen in 38 s bestanden.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/bootstrap/full/testdata` | geprüft, ohne weiteren Befund als F-1 |
| `src/bootstrap/full` | geprüft, ohne weiteren Befund als F-2 |
| `src/adapters/driving/web/ui/browsertest` | geprüft, ohne Befund |
| `tools/harness/browser.sh`, `harness/sensors/browser-check.md` | geprüft, ohne Befund |
| `README.md`, `README.de.md` | geprüft, ohne Befund |

**Nicht geprüft:** `make gates` als Ganzes, `make race-check`, Ausführung auf arm64, unverändertes Firefox, die
Wiedergabe von `sinus-stereo.wav` über Lautsprecher, das Skript mit anderen Python-Versionen und die Erfüllung der DoD.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 2 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Beschriebener Sollwert weicht von der Datei ab · Prüfung lässt Umwege offen

„Prüfung lässt Umwege offen“ gehört zu `BEO-GES/pruefung-laesst-umwege-offen`.

## Verdikt

**Merge-blockierend:** nein.

**Übergabe:** F-1 und F-2 gehen an den Implementer. Die Finding-Klassen gehen in die Slice-Closure §7. Der Report
ersetzt keine Verifikation gegen die DoD.
