# Review-Report: wave-pegel-im-browser, Plan, zweiter Lauf — 2026-12-31

**Review-Art:** Plan — geprüft gegen Lastenheft, Spezifikation, Architektur, ADRs, Hard Rules und die Planungsregeln
der Baseline.

**Gegenstand:** Stand `e468da2`, inhaltlich die Überarbeitung aus Commit `bdbdcfb`: Welle-Plan
`wave-pegel-im-browser`, die zehn Slices in `open/` und die Roadmap. `slice-pegel-browsertest` liegt in `done/` und
gehört nicht dazu.

**Skill:** `.harness/skills/reviewer.md` @ `cf010e7` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-31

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

- Erster Report `2026-12-31-wave-pegel-im-browser-plan`, Befunde P-1 bis P-17
- `AGENTS.md` §3, `harness/README.md`, Sensor-Seiten zu `make core-check`, `make lint` und `make arch-check`
- `v7.2.0` · `regelwerk/modul-05-planning-harness.md` und `regelwerk/modul-06-roadmap.md`
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md),
  [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md),
  [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) (`Proposed`) und
  [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- [LH-FA-01](../../spec/lastenheft.md#lh-fa-01--audiodateien-analysieren),
  [LH-FA-04](../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen),
  [LH-FA-26](../../spec/lastenheft.md#lh-fa-26--audio-dateiformate),
  [LH-FA-27](../../spec/lastenheft.md#lh-fa-27--einheitlicher-audio-datenvertrag),
  [LH-QA-05](../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit),
  [LH-QA-07](../../spec/lastenheft.md#lh-qa-07--robustheit-und-speicherbedarf),
  [LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz),
  [LH-RB-04](../../spec/lastenheft.md#lh-rb-04--build-varianten)
- [SPEC-001](../../spec/specification.md#spec-001--modulprofil-und-auftrag),
  [SPEC-002](../../spec/specification.md#spec-002--audioblock),
  [SPEC-003](../../spec/specification.md#spec-003--ergebnisdatensatz),
  [SPEC-024](../../spec/specification.md#spec-024--lokale-datenhaltung),
  [SPEC-026](../../spec/specification.md#spec-026--betriebsgrenzen),
  [SPEC-033](../../spec/specification.md#spec-033--blockübergaben-und-modulbindung),
  [SPEC-037](../../spec/specification.md#spec-037--pcm-freigabe-und-modulzustände),
  [SPEC-039](../../spec/specification.md#spec-039--schutz-und-freigabe-am-eingang),
  [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
  [SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl),
  [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port),
  [SPEC-059](../../spec/specification.md#spec-059--deterministische-wiederholung-und-modultests),
  [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
  [SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui),
  [SPEC-070](../../spec/specification.md#3-defaults-und-konstanten),
  [SPEC-089](../../spec/specification.md#6-externe-verträge)
- Architektur §1 bis §3, aus §4 die Abläufe zu Dateianalyse, Browser und Pegel
- `.a-check.yml`, `.golangci.yml`, `repo.mk`, `src/bootstrap`, Web-Adapter und die Skripte zu Core und Full
- Vorgabe des Auftraggebers: Jede Welle bringt die echte Web-Oberfläche früh sichtbar voran

---

## Stand der Befunde aus dem ersten Report

| ID | Stand | Beleg oder Rest |
|---|---|---|
| P-1 | behoben | `slice-pegel-lauf` liefert „Profile abfragen“ und „Lauf beobachten“ |
| P-2 | behoben | Abbruch am Port in `slice-pegel-lauf`, Strg+C in `slice-pegel-auftrag` und im Closure-Trigger |
| P-3 | behoben | `slice-pegel-upload`, dritter Liefer-Punkt |
| P-4 | teilweise | Grenze und Zählweise haben mit `slice-pegel-ergebnisziel` einen Träger. Die Berücksichtigung bei der Planung fehlt, siehe R-6 |
| P-5 | behoben | Fehlerzeilen sind aufgezählt und nach Annahme getrennt |
| P-6 | behoben | Umfang aufgezählt, Kurve als eigener Slice. Ein kleiner Rest steht in R-18 |
| P-7 | behoben | Jede Verschiebung steht in der Zeile der genannten Folgewelle |
| P-8 | behoben | Alle Sampleformate und Pflichtraten stehen im Liefer-Punkt. Zwei Randfälle nennt R-7 |
| P-9 | teilweise | Kein Slice berührt mehr als zwei Schichten. `slice-pegel-lauf` führt weiter vier Dienste ein, siehe R-5 |
| P-10 | behoben | Vertragstest in `slice-pegel-ergebnisziel` und `slice-pegel-lesebetrieb` |
| P-11 | teilweise | Die Prüfungen sind `slice-pegel-audioblock` zugeordnet, aber nicht vollständig, siehe R-3 und R-8 |
| P-12 | teilweise | Die Startbedingung ist beobachtbar und `.a-check.yml` genannt. Wer die Architektur klärt, steht nirgends, siehe R-12 |
| P-13 | behoben | Ort des Vertragstests und `.golangci.yml` stehen in der Planliste |
| P-14 | behoben | `src/bootstrap` ist als Ort der verbindenden Tests genannt |
| P-15 | behoben | Mit `slice-pegel-browsertest` umgesetzt, dort nicht erneut geprüft |
| P-16 | behoben | Closure-Trigger verlangt einen Ausgang für `BEO-GES/arm64-nur-gebaut` |
| P-17 | offen, zulässig | Hinweis ohne erwartete Aktion. Die Reihenfolge ist unverändert |

## Findings

Die Zeile hinter dem Dateinamen ist Lesehilfe, das Zitat ist der Anker. Alle Slice-Pfade liegen zum Stand des Laufs
unter `docs/plan/planning/open/`.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| R-1 | MEDIUM | Vor `slice-pegel-ansicht` liegen acht Slices ohne sichtbare Änderung der Oberfläche, vor der Überarbeitung waren es fünf. Bricht die Welle in der Mitte ab oder dauert sie länger, zeigt der Browser weiter nur „Sitzung öffnen“. `slice-pegel-ergebnisziel`, `slice-pegel-lesebetrieb` und `slice-pegel-upload` sind zudem nach Schichten geschnitten und bringen einzeln keinen nutzbaren Stand | Vorgabe des Auftraggebers, `v7.2.0` · `regelwerk/modul-05-planning-harness.md` §Ziel-Form: Slice | `docs/plan/planning/wave-pegel-im-browser.md:83` · „Die Reihenfolge der Tabelle ist die Reihenfolge der Umsetzung“ | nein | Sichtbares Ergebnis erst am Ende der Welle |
| R-2 | MEDIUM | „Alle Felder“ ist nicht eindeutig. [SPEC-002](../../spec/specification.md#spec-002--audioblock) führt auch Originalcodes, die der Export hält, und eine Abbildung mit Laufzeitkorrektur, deren Form offen ist. Bei der Rate stehen „positiv“ und 8 bis 192 kHz nebeneinander, eine Blocklänge von 128 bis 8192 Frames gilt als Konfiguration. Ein Block, der weniger als 128 Frames ablehnt, scheitert später an 1025 einzelnen Frames aus [SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl). Die Lücke mit Start und Dauer braucht `slice-pegel-modul`, kein Slice liefert ihren Typ | [SPEC-002](../../spec/specification.md#spec-002--audioblock), [LH-FA-27](../../spec/lastenheft.md#lh-fa-27--einheitlicher-audio-datenvertrag), [SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl) | `slice-pegel-audioblock.md:58` · „Der Audioblock trägt alle Felder aus“ und `slice-pegel-modul.md:64` · „Eine Lücke trennt“ | nein | Umfang durch offenen Verweis |
| R-3 | MEDIUM | Der Ort der Prüfung auf `GOAMD64=v1` fehlt. Ein Test unter `src/bootstrap` baut nach vorhandenem Muster ein eigenes Programm und setzt den Wert dabei selbst (`goUmgebung`). Fällt der Wert in `core-check.sh` oder `full-check.sh` weg und setzt der Aufrufer `v3`, bleibt dieser Test grün, während das Programm unter `bin/` abweicht. Beide Skripte stehen nicht in der Planliste | `AGENTS.md` §3.8, [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) §Fitness Function | `slice-pegel-audioblock.md:65` · „im gebauten Programm“ | ja, Gegenprobe mit entferntem Wert im Skript | Prüfung setzt am falschen Einstieg an |
| R-4 | MEDIUM | Die Planung braucht das Quellprofil vor dem Start, der Status die erwarteten Frames, und ein ungültiges Medium soll vor der Annahme 422 ergeben. Der Port „Audio lesen“ liefert im Plan nur Frames, Lücke, Ende oder Fehler. Nach Architektur §2 darf die Planung keinen Medienport verwenden. Ohne Weg für das Profil fällt eine defekte Datei erst nach 202 auf | [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering), [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) „Fehlerzuordnung“, [LH-FA-01](../../spec/lastenheft.md#lh-fa-01--audiodateien-analysieren) Kontrollfall 01, Architektur §2 | `slice-pegel-lesebetrieb.md:59` · „liefert gültige Frames, Lücke, reguläres Ende oder technischen Fehler nach“ und `slice-pegel-auftrag.md:70` · „ungültiges Profil oder Medium (422)“ | nein | Vorgänger liefert benötigte Schnittstelle nicht |
| R-5 | MEDIUM | `slice-pegel-lauf` bündelt acht Portoperationen, vier neue Dienste, Wiederholungsprobe und fünf Störfälle in drei Punkten und nennt die Übergröße weiter als Risiko. `slice-pegel-auftrag` bündelt fünf Routen, Startnummern unter Gleichzeitigkeit, elf Fehlerzeilen und das Programmende. Die Zahl der Liefer-Punkte ist eingehalten, eine Review-Sitzung reicht dafür voraussichtlich nicht. Fehler bei gleichzeitigem Abbruch und Abschluss können so untergehen | `v7.2.0` · `regelwerk/modul-05-planning-harness.md` §Ziel-Form: Slice | `slice-pegel-lauf.md:137` · „Der Slice führt vier Dienste zugleich ein und wird zu groß“ und `slice-pegel-auftrag.md:68` · „wiederholte Startnummer erzeugt auch bei gleichzeitigen Anfragen keinen zweiten Lauf“ | nein | Slice zu groß geschnitten |
| R-6 | MEDIUM | Die Planung soll den bestehenden Stand beim Ressourcennachweis berücksichtigen, und eine dort erkennbare Überschreitung ist [SPEC-011](../../spec/specification.md#4-fehler-codes-und-logging-felder) vor dem Start. Bei WAV sind Länge, Fenster und damit die Zahl der Messungen vorher bekannt. Der Plan kennt nur die Überschreitung im Lauf mit [SPEC-014](../../spec/specification.md#4-fehler-codes-und-logging-felder). Offen ist damit, ob eine zu lange Aufnahme abgelehnt wird oder einen Teilstand ergibt. Offen ist auch, ob der Abschluss in eine volle Ablage noch passt | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) „Speicher und Medien“, [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port), [SPEC-070](../../spec/specification.md#3-defaults-und-konstanten) | `slice-pegel-ergebnisziel.md:62` · „letzten Stand zusammen“ und `slice-pegel-auftrag.md:71` · „erreichte Ablagegrenze“ | nein | Ressourcengrenze ohne Träger |
| R-7 | MEDIUM | WAVE Extensible gehört nach [SPEC-089](../../spec/specification.md#6-externe-verträge) zum Vertrag, steht aber nur als Risiko im Plan. Für mehr als 16 Bit je Sample ist diese Form üblich. Eine solche Datei kann abgelehnt werden, obwohl alle Liefer-Punkte erfüllt sind. Ungeregelt ist außerdem eine Datei mit drei bis acht Kanälen: Sie besteht die Kanalgrenze, gehört aber nicht zur Liefermenge | [SPEC-089](../../spec/specification.md#6-externe-verträge), [SPEC-026](../../spec/specification.md#spec-026--betriebsgrenzen), [LH-FA-26](../../spec/lastenheft.md#lh-fa-26--audio-dateiformate) | `slice-pegel-wav.md:134` · „WAV-Varianten mit zusätzlichen Abschnitten oder erweitertem Formatfeld“ | nein | Pflicht nur als Risiko geführt |
| R-8 | LOW | Zwei Teile der Fitness Function fehlen in der Aufzählung: `math/rand/v2`, das nur die Seed-Ableitung importieren darf, und die gepinnte Go-Version im gebauten Programm. Ausgenommen sind sie nicht | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) §Fitness Function | `slice-pegel-audioblock.md:64` · „Zahlenformat, Import von `math/rand`“ | nein | Fitness Function unvollständig übernommen |
| R-9 | LOW | Das Doku-Update hängt an einem eigenen Target. Laufen die Prüfungen in `make test`, wie die Planliste nahelegt, entfällt es nach dem Wortlaut. Umwege, die die Typprüfung nicht meldet, hätten dann keinen Platz, etwa `math.Float32frombits` | `AGENTS.md` §3.8, [SPEC-113](../../spec/specification.md#7-festlegungen-der-harness-werkzeuge) | `slice-pegel-audioblock.md:74` · „falls ein eigenes Target entsteht“ | nein | Grenze einer Prüfung ohne Ort |
| R-10 | MEDIUM | Zwei Fehlerfälle des Blocks sind offen. Ein float64-Wert über dem Bereich von Float32 kann beim Schreiben unendlich werden, ebenso ein nicht endlicher Zwischenwert. Der Plan sagt nicht, ob die Umwandlung ablehnt. Bei der Ablehnung nicht endlicher Eingaben fehlt, dass Fehlercode, Kanal und Position zu nennen sind. Im Plan fehlt auch [SPEC-012](../../spec/specification.md#4-fehler-codes-und-logging-felder) | [LH-FA-27](../../spec/lastenheft.md#lh-fa-27--einheitlicher-audio-datenvertrag), [LH-FA-04](../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen) Kontrollfall 04, [SPEC-012](../../spec/specification.md#4-fehler-codes-und-logging-felder) | `slice-pegel-audioblock.md:61` · „wandelt zwischen Float32 im Block und float64 im Kern um“ | nein | Fehlerverhalten am Rand offen |
| R-11 | LOW | Das Ergebnis der Erprobung soll dem Auftraggeber vorliegen, der Ort ist nicht genannt. Die Spalte „Make-Target“ des Entwurfs nennt die Prüfungen „besteht nicht“. Das trifft nach diesem Slice nicht mehr zu und ist nach der Annahme fest | `AGENTS.md` §3.5, `v7.2.0` · `regelwerk/modul-06-roadmap.md` §Roadmap-Regeln | `slice-pegel-audioblock.md:116` · „das Ergebnis der Erprobung liegt dem Auftraggeber zur Entscheidung über“ | nein | Übergabe ohne Artefakt |
| R-12 | LOW | Architektur §2 erlaubt ARC-004 den Aufruf von ARC-006 weiter nicht, §4 beschreibt ihn weiter. Die Klärung ist Startbedingung von `slice-pegel-lauf`, aber weder ein Slice noch eine Person führt sie. Der Lauf steht sonst nach drei Slices still | `v7.2.0` · `regelwerk/modul-05-planning-harness.md` §Trigger je Lifecycle-Übergang, `BEO-GES/architektur-abschnitte-uneinig` | `slice-pegel-lauf.md:111` · „Architektur §2 und §4 stimmen darin“ | nein | Startbedingung ohne Träger |
| R-13 | LOW | Der vollständige Ergebnisdatensatz mit Revision, Art und Abschluss sowie Auftrag, Plan und Laufstatus sind Typen des Modells. `slice-pegel-ergebnisziel` und `slice-pegel-lauf` brauchen sie, ihre Planlisten nennen `src/hexagon/model` nicht. Mit dem Modell berührt `slice-pegel-ergebnisziel` drei Bereiche | [SPEC-003](../../spec/specification.md#spec-003--ergebnisdatensatz), [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering), Architektur §2 | `slice-pegel-ergebnisziel.md:93` · „Ergebnisziel im Speicher“ und `slice-pegel-modul.md:97` · „Messwert mit Einheit, Status und Grund“ | nein | Typ ohne liefernden Slice |
| R-14 | LOW | Der Liefer-Punkt verlangt Rückstau und Schreibfehler vom Ziel im Speicher. Dort tritt beides ohne eingebaute Störung nicht auf. Ob ein echtes Ziel den Vertragstest dafür umschaltbar machen muss oder eine Attrappe genügt, ist offen | [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering) „Vertragsprobe“, [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) „Vertragstests“ | `slice-pegel-ergebnisziel.md:60` · „meldet Rückstau vor der Übernahme oder einen Schreibfehler“ | nein | DoD nicht wörtlich erfüllbar |
| R-15 | LOW | Die Begründung für den Ausschluss der Prozentangabe trifft nicht zu. `GET /api/jobs/{id}` liefert gültige und erwartete Frames schon mit `slice-pegel-auftrag`. Zugleich steht „wirkt wie ein Stillstand“ als Risiko im selben Plan | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) „HTTP-Vertrag“ | `slice-pegel-ansicht.md:46` · „Schnittstellen dafür“ | nein | Ausschluss mit unzutreffendem Grund |
| R-16 | LOW | Der Status nennt ab Annahme die Programmversion. Das Programm führt im Quelltext keine, und kein Slice legt Herkunft und Form fest | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) „HTTP-Vertrag“ | `slice-pegel-auftrag.md:63` · „`GET /api/jobs/{id}`“ | nein | Pflichtfeld ohne Quelle |
| R-17 | LOW | Die Bedingung für die Rückführung nach `open/` ist schon heute erfüllt: Die Spezifikation nennt ein „privates Verzeichnis“ ohne Ort. Liegt es auf einem Dateisystem im Arbeitsspeicher, belegt eine Datei bis 4 GiB dort den Speicher des Rechners. Auch die Dauer der Frist ist nicht festgelegt | [SPEC-024](../../spec/specification.md#spec-024--lokale-datenhaltung), [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) „Speicher und Medien“ | `slice-pegel-upload.md:105` · „Die Spezifikation lässt den Ort des Auftragsbereichs offen“ | nein | Bekannte Lücke als Rückführung statt Startbedingung |
| R-18 | LOW | Eine gültige leere Datei ist im Leser eingeplant, in beiden Ansichten nicht. Verlangt sind Abschlussstatus, lesbare Achsen und ein inaktiver Cursor | [SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui) „Spuren und Zeitbezug“, [LH-FA-24](../../spec/lastenheft.md#lh-fa-24--visualisierung) Kontrollfall 24 | `slice-pegel-ansicht.md:66` · „Stille“ und `slice-pegel-kurve.md:60` · „Der Browsertest prüft die Referenzdatei, eine einzelne Spitze“ | nein | Pflichtfall in Folgeschicht nicht genannt |
| R-19 | INFO | `harness/README.md` nennt den Produktcode ohne Audioanalyse. Ab `slice-pegel-modul` stimmt das nicht mehr, die Anpassung ist erst in `slice-pegel-ansicht` vorgesehen | Maintainability | `slice-pegel-ansicht.md:75` · „§Safety and scope boundaries“ | nein | Zustandsangabe zeitweise veraltet |

## Vorschläge

Der Skill sieht keine Lösungsvorschläge vor. Dieser Auftrag verlangt sie, sie stehen deshalb getrennt vom Befund. Die
Entscheidung liegt beim Autor des Plans.

| ID | Vorschlag |
|---|---|
| R-1 | Einen kleinen sichtbaren Slice vorziehen. Variante A sofort: Dateiwahl mit Name, Format, Kanälen, Rate und Dauer, im Browser aus dem WAV-Header gelesen, sonst „Noch ungeprüft“, Start noch gesperrt. Variante B nach dem Pegelmodul: Planung mit Profilen aus `slice-pegel-lauf` lösen und `GET /api/modules` samt Vorschau daran anschließen |
| R-2 | Im Liefer-Punkt aufzählen: Strom, Abschnitt, Startframe, Framezahl, Rate, Kanäle, Samples, Zeitursprung und Abbildung. Originalcodes ausschließen, sie gehören zum Export. Abbildung in dieser Welle ohne Umrechnung. Grenzen 8 bis 192 kHz und 128 bis 8192 Frames der Planung zuordnen oder begründet dem Block, kurze Blöcke ausdrücklich zulassen. Typ der Lücke hier aufnehmen |
| R-3 | Die Prüfung an die Programme unter `bin/` binden, also in `core-check.sh` und `full-check.sh` nach dem Bau. Beide Skripte und die Sensor-Seite in die Planliste. Gegenprobe: Wert im Skript entfernen und `GOAMD64=v3` vorgeben |
| R-4 | Den Port in `slice-pegel-lesebetrieb` um das Öffnen mit Quellprofil und erwarteter Framezahl ergänzen. Festlegen, dass ARC-004 es liest und an ARC-003 übergibt, diese Kante besteht. Testfall: beschädigter Header ergibt 422 ohne Kernstart |
| R-5 | Die in der Rückführung genannte Teilung von `slice-pegel-lauf` jetzt vollziehen: Planung und Profile, danach Lauf und Ergebnis. Bei `slice-pegel-auftrag` Start mit Startnummer von Status und Ergebnis trennen. Das passt zu Variante B aus R-1 |
| R-6 | Prüfung der erwarteten Messungen gegen die Restgröße in die Planung aufnehmen oder in der Spezifikation festlegen, dass die Ablage nur im Lauf prüft. Platz für den Abschluss vorab reservieren und als Grenzfall testen |
| R-7 | Extensible mit PCM und Float in den ersten Liefer-Punkt und die Testliste aufnehmen. Drei bis acht Kanäle entweder liefern oder als Ablehnungsfall nennen |
| R-8 | Beide Teile in den Liefer-Punkt aufnehmen |
| R-9 | Sensor-Seite unabhängig von einem Target verlangen, dazu die Zeile zu `make test` und [SPEC-113](../../spec/specification.md#7-festlegungen-der-harness-werkzeuge). Umwege unter „Grenze“ aufführen |
| R-10 | Für nicht endliche und zu große Werte beim Schreiben eine Ablehnung festlegen, dazu je einen Testfall. [SPEC-012](../../spec/specification.md#4-fehler-codes-und-logging-felder) in den Kopf, Kanal und Frameposition als Teil des Fehlers |
| R-11 | Einen Abschnitt „Erprobung“ im Entwurf vorsehen, wie ihn [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) führt, und die Spalte vor der Annahme aktualisieren. [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) in die Planliste |
| R-12 | Die Klärung vor oder neben `slice-pegel-modul` als eigenen kleinen Vorgang mit Verantwortlichem führen |
| R-13 | `src/hexagon/model` in beide Planlisten aufnehmen oder den Ergebnisdatensatz schon in `slice-pegel-modul` liefern |
| R-14 | Klarstellen: Das Ziel bestätigt und meldet die Grenze. Rückstau und Schreibfehler weist eine Attrappe nach, der Vertragstest prüft sie, soweit ein Ziel sie erzeugen kann |
| R-15 | Prozentanzeige über die Statusabfrage gleich liefern oder den Grund berichtigen |
| R-16 | Herkunft der Programmversion festlegen, etwa eine Konstante im Repo, und dem Slice zuordnen |
| R-17 | Ort, Rechte und Frist vor dem Start in [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) festlegen und dies als Startbedingung nennen |
| R-18 | Leere Datei als Fall des Browsertests in beide Slices aufnehmen |
| R-19 | keiner |

## `slice-pegel-audioblock` im Einzelnen

**Ohne Rückfrage umsetzbar:** nein, aber nur wegen R-2, R-3 und R-10. Alle drei kann der Planner aus vorhandenen
Vorgaben klären. R-8, R-9 und R-11 lassen sich im selben Zug beheben.

**Passt zum vorhandenen Code:** ja.

- `src/hexagon` besteht noch nicht. Schicht und Kante für `src/hexagon/model` stehen schon in `.a-check.yml`, ein
  Unterpaket für die Umwandlung darf das Modell importieren.
- `src/bootstrap/coreumfang_test.go` prüft bereits mit `go/types` ohne Fremdmodul. Die Rückführung wegen eines
  Fremdmoduls ist daher unwahrscheinlich. Der vorhandene Code sieht nur Pakete, die das Startprogramm von Core
  erreicht, und wertet nur verwendete Namen aus. Die neue Prüfung braucht alle Pakete unter `src/hexagon` und die
  Typen der Ausdrücke, die Datei wird also erweitert oder ergänzt.
- Unter `src/hexagon/services` liegt nach diesem Slice kein Paket. Die Regel zu Feldern und Variablen läuft im Repo
  über eine leere Menge, ihr Nachweis stammt allein aus den Prüflingen.
- Kein Programm erreicht das Modell. `make core-check` und `make full-check` testen es noch nicht, `make test` schon.

**Fehlende Entscheidung des Auftraggebers:** keine für den Inhalt. Die Entscheidung zu R-1 kann aber einen anderen Slice
davor setzen.

## Klärung und Entscheidungen

**Vor dem Start von `slice-pegel-audioblock`:** R-2, R-3 und R-10 durch den Planner, R-1 durch den Auftraggeber.

**Entscheidung des Auftraggebers:**

| Thema | Frage | Spätestens vor |
|---|---|---|
| R-1 | Soll ein sichtbarer Schritt in der Oberfläche vorgezogen werden, und in welcher Variante? | `slice-pegel-audioblock` |
| [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) | Annahme, Änderung oder Ablehnung nach der Erprobung | Abschluss von `slice-pegel-modul` |
| R-12 | Darf ARC-004 die ARC-006 direkt aufrufen? | `slice-pegel-lauf` |
| R-6 | Zu lange Aufnahme vor dem Start ablehnen oder Teilstand liefern? Dazu die Zählweise der Ablage | `slice-pegel-ergebnisziel` |
| R-17 | Ort der hochgeladenen Dateien | `slice-pegel-upload` |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Welle-Plan, Start- und Closure-Trigger | geprüft, ohne Befund: beobachtbar, kein Ergebnis der Welle als Startbedingung, Closure geht über die Slice-DoDs hinaus |
| Roadmap | geprüft, ohne Befund: Verschiebungen angenommen, Trigger und Graph stimmen überein, Drift-Log nennt nur die Umplanung, Ruhe-Marker passt zu leerem `in-progress/` |
| Start-Trigger der zehn Slices | geprüft, ohne Befund außer R-12 und R-17: eine Kette ohne Zyklus, sie entspricht der Tabelle im Welle-Plan |
| Form der zehn Slices | geprüft, ohne Befund: Kopffelder, je drei Liefer-Punkte, Begründung je Ausschluss, Rückführungen, Risiken und Registersichtung vorhanden |
| Importkanten | geprüft, ohne Befund außer R-4 und R-12: Vertragstests, Adapter, Dienste und verbindende Tests liegen in erlaubten Kanten |
| `slice-pegel-modul` gegen [SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl), [SPEC-033](../../spec/specification.md#spec-033--blockübergaben-und-modulbindung) und [LH-FA-04](../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen) | geprüft, ohne Befund: Sollwerte, Aufteilungen, Stille und Toleranz stimmen |
| `slice-pegel-wav` gegen Kontrollfall 01 und [SPEC-039](../../spec/specification.md#spec-039--schutz-und-freigabe-am-eingang) | geprüft, ohne Befund außer R-7 |
| `slice-pegel-upload` gegen [SPEC-024](../../spec/specification.md#spec-024--lokale-datenhaltung) und [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) | geprüft, ohne Befund außer R-17: Besitzmarke, Sperre, Bytezählung und Verbindungsabbruch sind genannt |
| `slice-pegel-kurve` gegen [LH-FA-24](../../spec/lastenheft.md#lh-fa-24--visualisierung) und [SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui) | geprüft, ohne Befund außer R-18: Minimum, Maximum und Tasten stimmen, Zoom und Spurwahl haben eine Adresse |
| Hard Rules `AGENTS.md` §3.2 bis §3.8 | geprüft, ohne Befund außer R-3 und R-9: keine Lockerung eines Gates, keine Suppression geplant |

**Nicht geprüft:**

- `make gates` lief nicht, nach Angabe des Auftrags ist es an `e468da2` grün. Gelaufen ist nur `make docs-check-host`.
- R-3 ist aus Skripten und Testcode gelesen, nicht mit einer Gegenprobe belegt. Die Umsetzbarkeit der Typprüfung ist
  aus dem vorhandenen Test abgeleitet, nicht erprobt.
- `slice-pegel-browsertest` und seine Umsetzung, der Prototyp unter `docs/ui/` und fachliche Rechenwege außerhalb der
  Pegelmessung.
- Laufzeit, Speicherbedarf und Größe der Ergebnisse. Die Rechnung mit rund 20 Minuten stammt aus dem ersten Report.
- Ob Umfang und Aufwand der Folgewellen realistisch geschätzt sind.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 8 |
| LOW | 10 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Sichtbares Ergebnis erst am Ende der Welle · Umfang durch offenen Verweis · Prüfung
setzt am falschen Einstieg an · Vorgänger liefert benötigte Schnittstelle nicht · Slice zu groß geschnitten ·
Ressourcengrenze ohne Träger · Pflicht nur als Risiko geführt · Fitness Function unvollständig übernommen · Grenze einer
Prüfung ohne Ort · Fehlerverhalten am Rand offen · Übergabe ohne Artefakt · Startbedingung ohne Träger · Typ ohne
liefernden Slice · DoD nicht wörtlich erfüllbar · Ausschluss mit unzutreffendem Grund · Pflichtfeld ohne Quelle ·
Bekannte Lücke als Rückführung statt Startbedingung · Pflichtfall in Folgeschicht nicht genannt · Zustandsangabe
zeitweise veraltet

## Verdikt

**Merge-blockierend:** ja, wegen der MEDIUM-Befunde. Der Plan liegt bereits auf `main`. Von den 17 alten Befunden sind
zwölf behoben, vier teilweise und ein Hinweis unverändert. Vor `slice-pegel-audioblock` sind R-1, R-2, R-3 und R-10 zu
klären, die übrigen vor dem jeweils betroffenen Slice.

**Übergabe:** Die Findings gehen als Plan-Defekte an den Planner, die Finding-Klassen zusätzlich in die Closure des
jeweiligen Slice. Der Report ersetzt keine Verifikation der DoD.
