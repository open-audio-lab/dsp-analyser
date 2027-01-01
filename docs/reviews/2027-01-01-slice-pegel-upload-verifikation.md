# Verifikation: slice-pegel-upload — 2027-01-01

**Gegenstand:** `slice-pegel-upload`, Commits `f75f99b` (Spezifikation) und `ed04c7c` (Code) auf `main`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADR · **Modell:** claude-opus-5-6

**Bezug:** [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
[LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz),
[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md),
[SPEC-024](../../spec/specification.md#spec-024--lokale-datenhaltung),
[SPEC-026](../../spec/specification.md#spec-026--betriebsgrenzen),
[SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156)

**Umgebung:** linux/amd64, Kopie außerhalb des Arbeitsbaums mit 1500 MB Speichergrenze, eigenes Cache-Verzeichnis, Go
nur über `make`. Das Programm bietet noch keinen Upload an. Für die Proben bekam es in der Kopie eine Route, die
`mitFrist`, `empfange` und `lehneUploadAb` unverändert aufruft, mit der Frist von 30 s und der Lesefrist des Servers von
5 s. Der Review-Report zum selben Stand wurde nicht gelesen.

## Ergebnis

Die drei Liefer-Punkte sind erfüllt. Keine Probe widerlegt eine Zusage aus der DoD. Drei Zusagen aus der Spezifikation
stimmen im Code, werden aber von keinem Test gehalten (V-1).

| Punkt | Urteil | Beleg |
|---|---|---|
| 1: Eigene Kennung, privates Verzeichnis, gezählt, 413 über der Grenze, Teilinhalt entfernt | erfüllt | Verzeichnis 0700, Dateien 0600. Genau 4 GiB ergibt 200, ein Byte mehr 413 und keine Datei |
| 2: Stillstand endet, langsame Übertragung nicht, Abbruch entfernt den Teilinhalt | erfüllt | Stillstand endet nach 30,0 s mit 408. Ein Byte je 22 s läuft 88 s durch. Nach FIN, RST und halbem Schließen ist die Datei weg |
| 3: Aufräumen nach Absturz, zweites Programm und Fremdes unberührt | erfüllt | SIGKILL mitten in der Übertragung, der nächste Start entfernt beide Dateien. Ein laufendes Programm vollendet danach seine Übertragung |
| `make gates` | grün | Nachweis vor dem Commit entstanden. Sein Inhaltshash ist für den Baum von `ed04c7c` nachgerechnet und gleich |
| Doku-Update | erfüllt | `harness/README.md` nennt Auftragsbereich und fehlende Route richtig |
| Review, Closure-Notiz, Register, Risiken, Paarungen | offen | Stehen nach Auftrag noch aus, kein Mangel |

## Eigene Proben am gebauten Programm

**Grenze und Ablage**

| Probe | Beobachtung |
|---|---|
| 0, 1, 999 999, 1 000 000 Bytes bei einer Grenze von 1 000 000 | 200, je eine Datei mit 0600 |
| 1 000 001 und 50 000 000 Bytes | 413, keine Datei |
| 50 MB angekündigt, ein Byte über der Grenze gesendet, dann still | 413 sofort |
| 300 MB mit curl, je fünfmal mit Länge, als Formular und ohne Länge | 15-mal kommt 413 bei curl an |
| 4 294 967 296 Bytes bei der echten Grenze | 200 nach 9 s, Datei vollständig, höchstens 8 MB RSS |
| 4 294 967 297 Bytes | 413, keine Datei |
| Datenträger mit 2 MB, 5 MB gesendet | 507, Teilinhalt entfernt, Platz wieder frei |

**Frist**

| Probe | Beobachtung |
|---|---|
| Kein Byte, 50 von 100 und 99 von 100 Bytes, dann still | 408 nach 30,0 s |
| Ohne Länge und im Formularteil, dann still | 408 nach 30,0 s |
| Ein Byte je 22 s, auch als Formular, und je 10 s | 200 nach 88, 66 und 80 s |
| 34 s Pause vor dem letzten Byte | 408 |
| Ohne Länge, nur der Kopf eines Stücks tropft | 408, Bytes ohne Nutzinhalt verlängern die Frist nicht |
| Stillstand im Kopf des Formularteils | beendet nach 30,0 s, aber mit 400 (V-2) |
| Zeilen vor dem ersten Formularteil tropfen 80 s | beendet erst 30 s nach der letzten Zeile (V-2) |

**Abbruch, Absturz und Fremdes**

| Probe | Beobachtung |
|---|---|
| Verbindung mit FIN, RST und halb geschlossen | Datei innerhalb von 0,2 s entfernt, bei halbem Schließen Antwort 400 |
| SIGINT, SIGTERM und SIGHUP, das erste bei hängender Übertragung | Exitcode 0, nach 2 s beendet, Bereich leer |
| SIGKILL bei laufender Übertragung und einer fertigen Datei | Nächster Start entfernt Verzeichnis, Teilinhalt und Datei |
| Zweites und drittes Programm während der Übertragung des ersten | Alles vom ersten bleibt, 900 000 Bytes vollständig |
| 6 Programme mit SIGKILL beendet, danach 12 gleichzeitig gestartet | Alles Verwaiste entfernt, zwölf Verzeichnisse, keine Meldung |
| Links auf Datei und Verzeichnis und eine Pipe mit dem Namen einer Kennung | Bleiben samt Marke, Ziele unverändert |
| Link als Verzeichnis eines Laufs, nach außen und auf ein laufendes Programm | Bleibt, Ziele unverändert |
| Pipe als Besitzmarke, Marke als zweiter Name einer gesperrten Marke | Bleibt, der Start wartet nicht |
| Verzeichnis eines anderen Nutzers mit gültiger Marke, eigenes daneben | Das fremde bleibt, das eigene wird entfernt |
| Ablage eines anderen Nutzers, mit 0770, ohne Schreibrecht, relative Angabe | Exitcode 1 mit SPEC-117, keine Adresse |
| Ohne `XDG_CACHE_HOME` | `~/.cache/dsp-analyser` im eigenen Testverzeichnis angelegt |
| Systemaufrufe beim Start | Marke unter Zwischennamen angelegt, gesperrt, geschrieben, dann umbenannt |

## Mutationen

Jede Änderung einzeln in der Kopie, danach `make test` mit den Tests von `web` und `bootstrap`, dann zurückgenommen.
M-5 und M-21 ließen sich in der ersten Fassung nicht übersetzen und liefen geändert erneut.

| Nr. | Änderung | Ergebnis |
|---|---|---|
| M-1 | Verzeichnis mit 0755 | rot |
| M-2 | Dateien mit 0644 | rot |
| M-3 | Grenze ein Byte kleiner | rot |
| M-4 | Grenze ein Byte größer | rot |
| M-5 | Zu große Datei still gekürzt angenommen | rot |
| M-6 | Teilinhalt bleibt liegen | rot |
| M-7 | Frist nie gesetzt | rot |
| M-8 | Frist gilt für die ganze Übertragung | rot |
| M-9 | Frist 31 s | rot |
| M-10 | Stillstand ergibt 400 | rot |
| M-11 | Lesefehler genau an der Grenze gilt als Ende | rot |
| M-12 | Schreibfehler nicht unterschieden | rot |
| M-13 | Aufräumen ohne Prüfung der Sperre | rot |
| M-14 | Lauf hält keine Sperre | rot |
| M-15 | Inhalt der Marke nicht geprüft | rot |
| M-16 | Link als Verzeichnis eines Laufs zugelassen | rot |
| M-17 | Besitzer des Verzeichnisses nicht geprüft | **grün** (V-1) |
| M-18 | Marke darf ein Link sein | rot |
| M-19 | Links im Verzeichnis werden entfernt | rot |
| M-20 | Jede reguläre Datei wird entfernt | rot |
| M-21 | Name des Laufs nur am Anfang geprüft | rot |
| M-22 | Marke trotz fremder Dateien entfernt | rot |
| M-23 | Marke schon vor der Sperre unter ihrem Namen | **grün** (V-1) |
| M-24 | Besitzer der Ablage nicht geprüft | rot |
| M-25 | Start räumt nicht auf | rot |
| M-26 | Geordnetes Ende entfernt nichts | rot |
| M-27 | SIGHUP nicht behandelt | rot |
| M-28 | SIGTERM nicht behandelt | **grün** (V-1) |
| M-29 | Neue Dateien während des Schließens möglich | rot |

## Plan gegen Code

| Zeile aus §3 | Urteil |
|---|---|
| `src/adapters/driving/web` | umgesetzt in `bereich.go` und `upload.go`. Der Modulabruf nennt `input_file_bytes`, die Tabelle der Spezifikation auch |
| `src/bootstrap/full` | umgesetzt. Full reicht Ort und Grenze herein, aufgeräumt wird im Webzugang vor der Ausgabe der Adresse |
| Testdateien | umgesetzt, je Stichwort unten |

| Stichwort der Testzeile | Test im Repo | Hält die Zusage |
|---|---|---|
| Dateirechte | `TestEmpfang` | ja, M-1 und M-2 |
| Grenze | `TestEmpfang`, `TestLesefehlerAnDerGrenze` | ja, M-3 bis M-5 und M-11 |
| Verbindungsabbruch | `TestVerbindungsabbruch`, `TestUnvollstaendigesFormular` | ja, eigene Probe mit RST ergänzt |
| Erzwungenes Programmende | `TestFullAbsturz` mit SIGKILL | ja, M-25. Die Datei legt der Test selbst an, die eigene Probe überträgt sie |
| Zwei Programme | `TestFullAbsturz`, `TestAufraeumen`, `TestGleichzeitigeStarts` | ja, M-13 und M-14 |
| Symbolischer Link | `TestFremdesBleibt` | ja, M-16, M-18 und M-19 |

- **Nicht in §3:** `GroessteDatei` in `src/adapters/driven/medien` ist jetzt öffentlich, damit die Grenze an einer
  Stelle steht. SIGTERM und SIGHUP beenden geordnet, dazu ein Satz in SPEC-067. Beides dient dem Ziel aus §1.
- **Ausschlüsse aus §1:** eingehalten. Es gibt weder Route noch Dateiteile zu `resource_ids`.

## Spezifikation und ADR gegen Code

| Stelle | Urteil |
|---|---|
| SPEC-024, Auftragsbereich | eingehalten. Alle Merkmale einzeln geprüft, Scheitern wird gemeldet |
| SPEC-026 | eingehalten, 4 GiB eingeschlossen. Die Grenze kommt aus dem WAV-Leser |
| SPEC-067, Frist und Fehlertabelle | eingehalten für 408, 413 und 507. Beim Formularkopf offen, siehe V-2 |
| SPEC-067, Start und Serverende | eingehalten |
| SPEC-117 und SPEC-124 | eingehalten, 30 s |
| LH-QA-13 | im Umfang des Slice erfüllt. Fehlerantworten nennen weder Pfad noch Kennung |
| [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) | eingehalten. Der Webadapter importiert den WAV-Leser nicht, Full verbindet beide |

## Befunde

HIGH: keine. MEDIUM: keine. LOW: 1. INFO: 2.

| ID | Kategorie | Befund | Pfad | Vorschlag |
|---|---|---|---|---|
| V-1 | LOW | Drei Zusagen hält kein Test, der Code ist richtig. Grün bleibt alles, wenn das Aufräumen den Besitzer des Verzeichnisses nicht prüft (M-17), wenn die Marke vor der Sperre unter ihrem Namen erscheint (M-23) und wenn SIGTERM nicht behandelt wird (M-28) | `src/adapters/driving/web/bereich.go:182`, `src/adapters/driving/web/bereich.go:86`, `src/bootstrap/full/full.go:46` | SIGTERM in `TestFullAbsturz` ergänzen. Die beiden anderen testen oder als ungeprüft in der Closure nennen |
| V-2 | INFO | Für den Formularkopf gilt die Frist nur teilweise. Stillstand dort ergibt 400 statt 408, weil der Fehler aus dem Lesen des Kopfs die Ursache nicht weitergibt. Zeilen vor dem ersten Teil sind keine Nutzbytes, beginnen die Frist aber neu. Kein Programm ist betroffen, die Route folgt erst | `src/adapters/driving/web/upload.go:29`, `src/adapters/driving/web/upload.go:102` | In `slice-pegel-auftrag` behandeln, etwa Ablauf im `fristleser` merken und die Zeit bis zum Dateiteil begrenzen |
| V-3 | INFO | Endet das Programm beim Start zwischen Anlegen des Verzeichnisses und Umbenennen der Marke, bleibt ein Verzeichnis ohne gültige Marke dauerhaft liegen. Nachgestellt mit leerem Verzeichnis und mit `besitzmarke.neu`. Es enthält nie eine Aufnahme, die Spezifikation verlangt dieses Verhalten | `src/adapters/driving/web/bereich.go:77` | Annehmen |

## Zu den Risiken aus §6

- **Löschen fremder Dateien:** Keine der Proben mit Links, Pipes, fremdem Besitzer, falscher Marke oder laufendem
  Programm führte zu einem Verlust. Eine reguläre Datei, die jemand unter der Namensform einer Kennung in ein verwaistes
  Verzeichnis legt, wird wie vorgesehen entfernt.
- **Offene Verbindungen:** Je Verbindung reicht ein Byte in 30 s, eine Höchstzahl gibt es nicht. Noch ruft keine Route
  die Annahme auf. Entscheidend wird, dass `slice-pegel-auftrag` vor dem Lesen Sitzung, Herkunft und Startnummer prüft.

## Nicht geprüft

- `make gates` als ganzer Lauf, `make lint`, `make arch-check` und `make race-check`
- Ausführung auf arm64
- Upload aus einem Browser, die Zeile mit 413 stützt sich auf curl und eigene Verbindungen
- Ablage auf einem Netzlaufwerk oder einem Dateisystem ohne verlässliche Sperre
- Stromausfall und Absturz des Betriebssystems
- Closure-Punkte

## Vor dem Schließen zu tun

1. V-1 beheben oder mit Grund annehmen.
2. V-2 in den Plan von `slice-pegel-auftrag` übernehmen.
3. Review-Report auswerten, Ausgang beider Risiken setzen, Register fortschreiben, §7 füllen, DoD abhaken, `make gates`.
