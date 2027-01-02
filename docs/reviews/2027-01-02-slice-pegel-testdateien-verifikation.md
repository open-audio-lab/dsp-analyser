# Verifikation: slice-pegel-testdateien — 2027-01-02

**Gegenstand:** `slice-pegel-testdateien`, Commit `efab6f0` auf `main`

**Rolle:** Verifier, geprüft gegen DoD, Plan und Spezifikation · **Modell:** claude-opus-5-6

**Bezug:** [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
[ADR-0009](../plan/adr/0009-automatischer-browsertest.md),
[SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl)

**Umgebung:** linux/amd64, Kopie außerhalb des Arbeitsbaums, begrenzter Speicher, Werkzeuge nur über `make`. In der
Kopie baute und testete `make full-check` das Programm einmal. Die Browserläufe verwendeten es mit
`make -o full-check browser-check` ohne neuen Bau. Der Review-Report wurde nicht gelesen.

## Ergebnis

Beide Liefer-Punkte sind bestätigt. Kein Befund steht dem Schließen entgegen. V-1 sollte vorher behoben werden, weil
eine Handprobe des Auftraggebers sonst in der letzten Stelle vom genannten Ergebnis abweicht.

| Punkt | Urteil |
|---|---|
| 1: Dateien und Beschreibung | bestätigt, Abweichung in der letzten Stelle (V-1) |
| 2: Browsertest und Test der Liste | bestätigt, Hinweise V-2 und V-3 |
| `make gates` | grün nach Nachweis: nennt `efab6f0`, Inhaltshash vor den Reports nachgerechnet und gleich |
| Doku-Update | bestätigt: beide README und die Sensor-Seite nennen die Dateien |
| Review, Closure-Notiz, Register, Risiko, Paarungen | offen, stehen noch aus |

**Angaben des Implementers:** 101 Komponententests und 64 Browserläufe wiederholt, alle grün.

## Selbst beobachtet

**Messung am echten Programm.** `web --ohne-startcode`, jede Datei über die API und zusätzlich im Browser in allen vier
Kombinationen. Die Sollwerte hat ein eigenes Python-Skript aus den Bytes gerechnet. Verglichen wurden alle Fenster,
Kanäle und Grenzen. Die größte Abweichung beträgt 2·10⁻¹⁵ dB, bei RMS und Spitzenwert ist sie null.

| Datei | Ausgang | Anzeige im Browser | Spalte „Erwartetes Ergebnis“ |
|---|---|---|---|
| `referenz.wav` | vollständig, 1025 Frames, 2 Messungen | 0,353553 / 0,500000 / -9,03090, danach Stille | stimmt |
| `sinus-stereo.wav` | vollständig, 98.304 Frames, 192 Messungen | Kanal 0: 0,353552 / -9,03093, Kanal 1: 0,176776 / -15,05155 | RMS weicht in der letzten Stelle ab (V-1) |
| `stille.wav` | vollständig, 1024 Frames, 2 Messungen | 0,000000, „Nicht definiert: Stille“ in beiden Kanälen | stimmt |
| `leer.wav` | vollständig, 0 Frames, keine Messung | „Die Aufnahme enthält keine Audiodaten.“ | stimmt |
| `abgeschnitten.wav` | abgelehnt mit 422 | „Nicht gestartet: … Container endet laut Kopf bei Byte 2094, die Datei hat 1000.“ | stimmt |
| `ungueltiger-wert.wav` | fehlgeschlagen, 4096 von 8000 Frames, 4 Messungen | Grund nennt Frame 5000, viermal RMS 0,250000 | stimmt |

**Dateien**

- Die sechs Prüfsummen stimmen mit der Beschreibung überein.
- Das Skript aus der Beschreibung erzeugt alle sechs Dateien Byte für Byte neu.
- ffprobe liest Format, Rate, Kanäle und Länge wie beschrieben. Bei `abgeschnitten.wav` meldet es ein beschädigtes
  Paket.
- ffmpeg misst `sinus-stereo.wav` über die ganze Länge mit −9,0307 und −15,0513 dB RMS. Der Abstand von 0,0003 dB ist
  ein Faktor 32768/32767 und passt zu dessen Skalierung.
- `referenz.wav` entspricht Aufbau und Größen aus
  [SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl).
- Alle Dateien zusammen belegen 432 KB.

**Änderungen an Dateien, Liste und Beschreibung.** Ohne Änderung sind alle Läufe grün. Bei `make test` galt je Lauf eine
Änderung. Im Browser liefen einige zusammen, wenn sie verschiedene Fälle betreffen, das Urteil gilt dem einzelnen Fall.
„Nachgezogen“ heißt: Die Prüfsumme in der Beschreibung passt zur geänderten Datei.

| Änderung | `make test` | Browsertest |
|---|---|---|
| Ein Byte in `stille.wav` | rot | – |
| `leer.wav` fehlt | rot | rot |
| Neue Datei ohne Beschreibung | rot | – |
| Neue Datei, versteckt (`.neu.wav`) | rot | – |
| Neue Datei, andere Schreibweise (`NEU.WAV`) | rot | – |
| Neue Datei in einem Unterordner | rot | – |
| Neue Datei mit Beschreibung, aber nicht in der Liste | rot | – |
| Prüfsumme in der Beschreibung falsch | rot | – |
| Zeile von `stille.wav` fehlt in der Beschreibung | rot | – |
| Sinus um 10 % leiser, nachgezogen | rot | – |
| Kanäle des Sinus vertauscht, nachgezogen | rot | rot |
| Letztes Fenster des Sinus still, nachgezogen | rot | grün, prüft nur das erste Fenster |
| Referenz halb so laut, nachgezogen | rot | rot |
| Ein Sample in `stille.wav` ungleich null, nachgezogen | rot | rot |
| NaN in Frame 5001 statt 5000, nachgezogen | **grün** (V-3) | rot |
| `abgeschnitten.wav` enthält kein Audio, nachgezogen | **grün** (V-3) | **grün** (V-3) |
| `abgeschnitten.wav` ist die ganze Referenz | – | rot |
| Erwarteter Wert in der Beschreibung falsch | **grün** (V-2) | – |
| Beschriebene Datei gibt es nicht | **grün** (V-2) | – |
| Zweite Zeile zu `leer.wav` mit falscher Prüfsumme | **grün** (V-2) | – |
| Pfad der Testdateien fehlt in `browser.sh` | – | rot, alle sechs Fälle mit Messung |

Einen Dateinamen außerhalb der Liste meldet `make web-check` als Typfehler.

## Nur gelesen: Plan gegen Code

- **Alle Zeilen aus §3** sind umgesetzt. Die erzeugten WAV-Bytes sind aus dem Browsertest entfernt, jeder Fall mit einer
  Messung wählt eine eingecheckte Datei. Alle sechs Dateien kommen vor.
- **Nicht im Plan, aber nötig:** `tools/harness/browser.sh` übergibt den Pfad. `missQuelle` lässt einen Fehler nur noch
  genau dann zu, wenn der Lauf als fehlerhaft endet.
- **Ersetzt:** `TestLeereDatei` ging in `TestWerteDerTestdateien` auf. Die Grenzen des Abschlusses bei leerer Datei,
  [0,0), prüft der neue Test nicht mehr ausdrücklich.
- **Abgrenzung aus §1:** eingehalten. Keine lange und keine fremde Aufnahme, kein eigenes Werkzeug zur Erzeugung.

## Befunde

HIGH: keine. MEDIUM: keine. LOW: 1. INFO: 2.

**V-1 · LOW · Erwarteter RMS des Sinus weicht von der Anzeige ab**

- **Ort:** `src/bootstrap/full/testdata/README.md:9`
- **Auslöser:** `sinus-stereo.wav` von Hand messen und mit der Spalte vergleichen.
- **Befund:** Die Beschreibung nennt 0,353553 und 0,176777 FS, die Seite zeigt 0,353552 und 0,176776. Das Programm misst
  richtig. Die Beschreibung nennt den Wert des idealen Sinus, die Datei enthält auf 16 Bit gerundete Samples. Der Test
  lässt 10⁻⁴ zu und meldet das nicht. Die Pegel nennt die Beschreibung mit vier, die Seite mit fünf Nachkommastellen.
- **Vorschlag:** Die angezeigten Werte eintragen: 0,353552 FS und −9,03093 dBFS, 0,176776 FS und −15,05155 dBFS.

**V-2 · INFO · Der Test liest nur Name und Prüfsumme der Beschreibung**

- **Ort:** `src/bootstrap/full/testdateien_test.go:48`
- **Auslöser:** Einen erwarteten Wert ändern, eine Zeile ohne Datei oder eine zweite Zeile mit falscher Prüfsumme
  einfügen. `make test` bleibt grün.
- **Befund:** Die DoD verlangt das nicht, sie nennt geänderte, fehlende und nicht beschriebene Dateien. Eine falsche
  Angabe fällt erst bei der Handprobe auf.
- **Vorschlag:** Die Dateinamen der Tabelle mit der Sollliste vergleichen. Für die Werte genügt V-1.

**V-3 · INFO · Grund der Ablehnung und Frame des Fehlers im Go-Test ungeprüft**

- **Ort:** `src/bootstrap/full/testdateien_test.go:113` und `:77`
- **Auslöser:** `abgeschnitten.wav` durch eine Datei ohne Audio ersetzen und die Prüfsumme nachziehen. Go-Test und
  Browsertest bleiben grün.
- **Befund:** Beide nehmen jede Ablehnung an. Den Frame 5000 hält nur der Browsertest. Ohne nachgezogene Prüfsumme ist
  jede solche Änderung rot.
- **Vorschlag:** Annehmen oder in `TestAbgeschnitteneDatei` den Grund vergleichen.

## Zum Risiko aus §6

- **Binärdateien lassen das Repo wachsen:** gering. 432 KB, davon 393 KB für `sinus-stereo.wav`. Jede spätere Fassung
  einer Datei kommt in der Historie hinzu.

## Nicht geprüft

- `make gates` als eigener Lauf. Gestützt auf den Nachweis, einzelne Gates siehe oben
- Anhören des Stereosignals, nur Frequenz und Pegel nach Skript und Messung
- Im Browser die Seiten 2 bis 4 der Sinus-Tabelle. Alle 192 Messungen sind über die API verglichen
- Unverändertes Firefox, sichtbares Fenster, arm64
- Bytegleiche Erzeugung mit einer anderen Python-Version

## Vor dem Schließen zu tun

1. V-1 beheben, über V-2 und V-3 entscheiden.
2. Review-Report auswerten, Ausgang des Risikos setzen, Register fortschreiben, §7 füllen, DoD abhaken, `make gates`.
