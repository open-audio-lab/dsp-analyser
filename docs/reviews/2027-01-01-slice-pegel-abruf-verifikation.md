# Verifikation: slice-pegel-abruf — 2027-01-01

**Gegenstand:** `slice-pegel-abruf`, Commit `4afb4f2` auf `main`, Diff `be991c4..4afb4f2`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADR · **Modell:** claude-opus-5-6

**Bezug:** [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
[LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz),
[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md),
[ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md),
[SPEC-003](../../spec/specification.md#spec-003--ergebnisdatensatz),
[SPEC-012 und SPEC-014](../../spec/specification.md#4-fehler-codes-und-logging-felder),
[SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl),
[SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
[SPEC-070](../../spec/specification.md#3-defaults-und-konstanten)

**Umgebung:** linux/amd64, Kopie außerhalb des Arbeitsbaums mit eigenem git-Repo und 1500 MB Speichergrenze, eigenes
Cache-Verzeichnis, Go nur über `make`. Die Proben starten das gebaute Full-Programm an einem Pseudoterminal und
sprechen HTTP. Produktcode unverändert, in den Testhilfen sind nur zwei Zeitgrenzen verlängert. Der Review-Report zum
selben Stand wurde nicht gelesen.

## Ergebnis

Die drei Liefer-Punkte sind bestätigt. Das Full-Programm aus `make full-check` nennt als Programmversion nur `(devel)`
(V-1). Das erfüllt den Wortlaut der DoD, hilft dem Nutzer aber nicht.

| Punkt | Urteil |
|---|---|
| 1: Status und Ergebnis, Referenzauftrag, Neuladen | bestätigt |
| 2: 404, 409, Teilstand, Ablagegrenze, Decoderfehler | bestätigt |
| 3: Felder des Status, Hinweis, Versionen | bestätigt, Hinweis V-1 |
| `make gates` | grün nach Nachweis: nennt `4afb4f2`, Inhaltshash nachgerechnet und gleich |
| Doku-Update | erfüllt: Lücken in SPEC-067 geklärt, README und `harness/README.md` angepasst |
| Review, Closure-Notiz, Register, Risiken, Paarungen | offen, stehen noch aus |

## Selbst beobachtet

**Liefer-Punkt 1: Referenzauftrag**

- `referenz.wav` ergibt drei Datensätze. [0,1024): RMS 0,3535533905932738, Peak 0,5, −9,030899869919436 dBFS, Abweichung
  null. [1024,1025): RMS und Peak 0, Pegel JSON-null mit `undefined` und `silence`. Abschluss [0,1025) `complete`.
- Kennungen, Modul, Kanal, Abschnitt und Revision entsprechen der Tabelle in SPEC-051.
- Neuladen: neue Verbindung, Adresse aus `last_job`. Status und Ergebnis sind Byte für Byte gleich.
- Schema: Die Probe liest das JSON-Schema aus dem Text von SPEC-003 und prüft jeden Datensatz aller Abrufe dieser
  Liste, dazu die Regeln zu Grund, Wert und Intervall. Null Verstöße bei rund 660 000 Datensätzen. 26 absichtlich
  falsche Datensätze meldet der Prüfer alle.
- Eine leere Aufnahme liefert nur den Abschluss [0,0) `complete`.
- Ohne oder mit falschem Token 401, mit fremdem Origin 403, jeweils für Status und Ergebnis und ohne Messwerte.
- Antworten tragen `application/json` und `Cache-Control: no-store`.

**Liefer-Punkt 2: Fehler und Teilstand**

- **Unbekannt und ersetzt:** je 404 für Status und Ergebnis mit „Auftrag ist unbekannt oder ersetzt“. Nach einer
  abgelehnten Datei (422) bleibt das letzte Ergebnis abrufbar.
- **Laufend:** 409 mit „Auftrag läuft“ beim Ergebnis, der Status bleibt abrufbar. Ein neuer Start erhält 409.
- **Volle Ablage, Fenster und Hop 1, mono:** 113 352 Frames enden `complete`. Ein Frame mehr und 120 000 Frames enden
  `incomplete` mit `SPEC-014 LIMIT_REACHED`, 113 352 Messungen und dem Abschluss. Das Ergebnis kommt mit 200, zweimal
  gleich.
- **Volle Ablage, Vorgaben, stereo:** 58 036 224 Frames enden `complete`, ein Frame mehr `incomplete`.
- **Decoderfehler, NaN in Frame 5000:** angenommen mit 202, danach `failed` mit `SPEC-012 INVALID_INPUT` und „Quelle ab
  Frame 4096“. Acht Messungen und der Abschluss [0,4096) `failed` mit 200. Nach neuer Verbindung gleich.
- **Decoderfehler im ersten Frame:** `failed`, nur der Abschluss [0,0).
- **Datei im Lauf gekürzt:** `failed` mit SPEC-012 nach 11 264 Frames, Teilstand mit 200. Der nächste Auftrag endet
  `complete`.

**Liefer-Punkt 3: Status**

- Der Status trägt genau die 13 Felder aus SPEC-067, geprüft bei jeder Abfrage.
- Lauf über 100 000 000 Frames mit 975 Abfragen: Phasen `analysis`, `completing`, `finished`. `frames` und `revision`
  fallen nie. `sequence` steigt bei jeder Änderung um eins, sonst nicht. `completion_status` steht erst bei `finished`.
- `result_fit_frames` ist schon während der Analyse gesetzt: 113 352 und 58 036 224. Bis genau zu dieser Länge ist das
  Feld JSON-null, und der Lauf endet vollständig.
- `module_versions` nennt `level` mit 1.0.0 wie der Modulabruf, `seeds` ist leer.
- `build_version` entspricht der Angabe im gebauten Programm und enthält den Commit der Kopie. Ohne Quellstand beim Bau
  steht dort `(devel)`.

**Neuer Start, Nutzdaten, Speicher**

- 400 Starts unmittelbar nach `finished`, darunter zehn nach 20 000 000 Frames, bei drei ständig abfragenden
  Gegenstellen: kein 409. Jedes dabei gelesene Ergebnis war vollständig und gehörte zur angefragten Kennung.
- Sieben beendete Läufe, erfolgreich, unvollständig und fehlerhaft, auf Dateien geprüft: nach `finished` keine übrig.
- Keine Antwort auf Start, Status oder Ergebnis nennt Startcode, Token, Dateiname, Ablagepfad oder den Titeltext aus der
  WAV-Datei. Standardausgabe und Terminal nennen weder Startcode, Token, Dateiname, Ablagepfad noch eine SPEC-Meldung.
  Nach dem Titeltext wurde in den Ausgaben nicht gesucht.
- Volles Ergebnis mit 62 MB Antwort: Das Programm belegt nach der Messung 84 MB, mit vier offenen Abrufen 104 MB. Wird
  der Lauf dabei ersetzt, kommen die offenen Abrufe vollständig an, neue erhalten 404. Höchstwert 117 MB.
- `make arch-check` ohne Befund, `make race-check` grün, beide in der Kopie.

**Mutationen.** Je eine Änderung in der Kopie, danach `make test` nur mit den acht Tests zu Status, Ergebnis,
Referenzauftrag, Ablagegrenze und Lesefehler. Ohne Änderung ist der Lauf grün.

| Nr. | Änderung | Ergebnis |
|---|---|---|
| M-1 | `finished` schon bei belegtem Platz | rot |
| M-2 | Feste Programmversion | rot |
| M-3 | Ergebnis während des Laufs | rot |
| M-4 | Hinweis entfällt | rot |
| M-5 | Jede Kennung trifft den letzten Lauf | rot |
| M-6 | Zahl trotz Status `undefined` | rot |
| M-7 | Diagnose ohne Code | rot |
| M-8 | Statusnummer steigt bei jeder Abfrage | rot |
| M-9 | Teilstand mit 409 | rot |
| M-10 | `frames` nennt die erwartete Länge | rot |
| M-11 | Datei erst nach der Freigabe des Platzes entfernt | **grün** (V-2) |

## Nur gelesen: Plan gegen Code

- **`src/adapters/driving/web`:** umgesetzt in `status.go` und `datensatz.go`, Weiche in `annahme.go`.
- **`src/bootstrap/full`:** umgesetzt. `programmversion` liest `debug.ReadBuildInfo`.
- **Testdateien:** umgesetzt. Referenzauftrag, Neuladen und Fehlerzeilen sind abgedeckt, die Ausgaben prüft `beende`.
- **Nicht in §3:** SPEC-067, beide README, `harness/README.md` und Planungsdokumente. Kern und Driven Adapter sind
  unverändert.
- **Abgrenzung aus §1:** eingehalten. `/events`, `/cancel` und `/export` ergeben bei `GET` 404 (selbst beobachtet).
- **[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md):** eingehalten. Der Webadapter importiert nur Modell und
  Driving Ports.
- **[ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md):** eingehalten. Nur `src/bootstrap/full` verdrahtet die
  neuen Ports, Core ist unverändert.

## Befunde

HIGH: keine. MEDIUM: keine. LOW: 1. INFO: 1.

**V-1 · LOW · Programm aus `make full-check` ohne aussagekräftige Version**

- **Ort:** `tools/harness/full-check.sh`, `GOFLAGS=-buildvcs=false`
- **Befund:** README nennt `make full-check` als Weg zum Full-Programm. Dieser Bau schaltet den Quellstand ab. Das
  vorhandene `bin/full/linux-amd64/dsp-analyser` trägt `(devel)`, und der Status meldet bei einem Bau mit derselben
  Einstellung `(devel)`. `TestFullAuftrag` schaltet den Quellstand eigens ein, der Unterschied fällt dort nicht auf.
  SPEC-067 lässt `(devel)` zu, ein Ergebnis lässt sich damit keinem Stand zuordnen.
- **Vorschlag:** Den Quellstand in `full-check` eintragen, oder das zweite Risiko aus §6 mit Folge-Slice weiterführen.

**V-2 · INFO · Reihenfolge von Löschen und Freigabe ohne sicheren Test**

- **Ort:** `src/adapters/driving/web/auftraege.go`, `fuehreAus`
- **Befund:** Der Code löscht zuerst die Datei und gibt dann den Platz frei, wie SPEC-067 es verlangt. Wird die
  Reihenfolge vertauscht, bleiben die acht Tests grün, weil das Zeitfenster sehr kurz ist (M-11).
- **Vorschlag:** Annehmen oder das Löschen im Test verzögern.

## Zu den Risiken aus §6

- **Großes Ergebnis im Speicher:** nicht eingetreten. Die Antwort wird fortlaufend geschrieben, siehe Messung oben.
- **Bau ohne Angaben aus dem Repo:** eingetreten beim Programm aus `make full-check` (V-1).
- **`last_job` nennt einen schon entfernten Lauf:** in 400 Ersetzungen nicht gesehen. SPEC-067 beschreibt den Fall, die
  Ansicht muss ihn behandeln.
- **409 unmittelbar nach dem Ende:** behoben, 400 Starts ohne 409.

## Nicht geprüft

- `make gates` als eigener Lauf, darunter Lint und Browsertest. Gestützt auf den Nachweis
- Abgebrochener Lauf mit Teilstand am gebauten Programm, eine Abbruchroute fehlt noch. `TestErgebnisform` deckt die Form
  im Webadapter ab
- Phase `cancelling`, unbekannte Länge und Modulfehler am gebauten Programm. Nur Tests des Webadapters gelesen
- Ausführung auf arm64, Verhalten in einem Browser
- Closure-Punkte

## Vor dem Schließen zu tun

1. Über V-1 entscheiden.
2. Review-Report auswerten, Ausgang der Risiken setzen, Register fortschreiben, §7 füllen, DoD abhaken, `make gates`.
