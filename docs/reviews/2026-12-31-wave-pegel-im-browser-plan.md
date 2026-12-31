# Review-Report: wave-pegel-im-browser, Plan — 2026-12-31

**Review-Art:** Plan — geprüft gegen Spezifikation, Architektur, ADRs und die Planungsregeln der Baseline.

**Gegenstand:** Commit `f2b2263`: Welle-Plan `wave-pegel-im-browser`, die sieben Slices `slice-pegel-browsertest`,
`slice-pegel-audioblock`, `slice-pegel-modul`, `slice-pegel-lauf`, `slice-pegel-wav`, `slice-pegel-auftrag` und
`slice-pegel-ansicht`, dazu die Änderung an der Roadmap.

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

- `AGENTS.md` §3 und §5, `harness/conventions.md`, Beobachtungs-Register
- `v7.2.0` · `regelwerk/modul-05-planning-harness.md` und `regelwerk/modul-06-roadmap.md`
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md),
  [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) (`Proposed`),
  [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md), [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md),
  [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md), [ADR-0007](../plan/adr/0007-installierter-linter.md),
  [ADR-0008](../plan/adr/0008-pnpm-als-paketmanager.md) und [ADR-0009](../plan/adr/0009-automatischer-browsertest.md)
- LH-FA-01, LH-FA-03, LH-FA-04, LH-FA-26, LH-FA-27, LH-FA-156, LH-QA-05, LH-QA-06, LH-QA-07, LH-QA-13, LH-QA-75,
  LH-RB-02 bis LH-RB-04
- LH-FA-01.a, LH-FA-04.a, LH-FA-24.a, LH-FA-26.a, LH-FA-27.a, LH-FA-156.a, SPEC-001 bis SPEC-003, SPEC-024, SPEC-026,
  SPEC-033, SPEC-037, SPEC-039, SPEC-044, SPEC-050, SPEC-052, SPEC-059, SPEC-067, SPEC-068, SPEC-070
- Architektur §1, §2 und §6, aus §4 die Abläufe zu Dateianalyse, Browser, Pegel, Modulwahl und Filterentwurf
- `.a-check.yml`, `.golangci.yml`, Web-Adapter, Verdrahtung und Prüfskripte der Web-Oberfläche

---

## Findings

Die Zeile hinter dem Dateinamen ist Lesehilfe, das Zitat ist der Anker. Alle Slice-Pfade liegen zum Stand des Laufs
unter `docs/plan/planning/open/`.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| P-1 | MEDIUM | Kein Slice liefert die Operationen „Profile abfragen“ und „Lauf beobachten“ am Driving Port. `slice-pegel-lauf` zählt fünf andere Operationen auf, `slice-pegel-auftrag` ändert nur Web-Adapter und Verdrahtung. `GET /api/modules` und `GET /api/jobs/{id}` haben damit keine Quelle, denn der Adapter darf keinen Dienst importieren | SPEC-044, SPEC-067, Architektur §2 | `slice-pegel-lauf.md:63` · „Planen, Starten, PCM übergeben, Abschließen und Ergebnis lesen folgen“ und `slice-pegel-auftrag.md:97` · „Routen, Upload, Startnummern“ | nein; ein Umweg über den Dienst färbt `make arch-check` rot | Vorgänger liefert benötigte Schnittstelle nicht |
| P-2 | MEDIUM | Strg+C muss aktive Arbeit abbrechen, temporäre Dateien entfernen und mit Exitcode 0 enden. `slice-pegel-lauf` lässt nur reguläres Ende oder Fehler zu, `slice-pegel-auftrag` verschiebt den Abbruch insgesamt in die Folgewelle. Beendet der Nutzer das Programm während einer langen Messung, ist das Verhalten ungeplant, obwohl DoD und Closure-Trigger verlangen, dass danach keine Datei liegen bleibt | SPEC-067 „Abbruch und Aufräumen“, SPEC-052 | `slice-pegel-lauf.md:51` · „Der Lauf endet hier regulär“ und `slice-pegel-auftrag.md:46` · „Ereignisstrom, Fortschritt in Prozent und Abbruch“ | nein | Ausschluss trifft benötigtes Verhalten |
| P-3 | MEDIUM | Nach einem Absturz entfernt der Adapter verwaiste Auftragsdateien beim nächsten Start, nach Prüfung von Besitzmarke und Sperre. Der Slice führt liegen gebliebene Dateien nur als Risiko, weder DoD noch Ausschluss nennen die Pflicht, und SPEC-024 fehlt im Kopf. Private Aufnahmen bleiben sonst auf der Platte, die Bedrohung an ARC-019 hat keinen Ausgang | SPEC-024, LH-QA-13, `v7.2.0` · `regelwerk/modul-04-adrs.md` §Bedrohung, Grenze, Ausgang | `slice-pegel-auftrag.md:133` · „Temporäre Dateien bleiben nach einem erzwungenen Programmende liegen“ | nein | Pflicht nur als Risiko geführt |
| P-4 | MEDIUM | Die Ergebnisablage ist auf 64 MiB je Sitzung begrenzt, eine Überschreitung endet mit SPEC-014 und `incomplete`. Kein Slice nennt SPEC-070 oder die Zählung. Bei rund 600 Bytes je Messung als JSON und Fenstern von 1024 Frames erreicht eine Stereoaufnahme mit 48 kHz die Grenze nach knapp 20 Minuten, siehe Gegenrechnung | SPEC-067 „Speicher und Medien“, SPEC-070 | `slice-pegel-auftrag.md:69` · „Der Upload liegt privat auf der Platte“ und `slice-pegel-ansicht.md:129` · „Lange Aufnahmen liefern mehr Messungen“ | nein | Ressourcengrenze ohne Träger |
| P-5 | MEDIUM | Der DoD-Punkt verlangt für die Fehlerfälle den HTTP-Status „ohne Kernstart“. Vier Zeilen der Tabelle treten erst nach dem Kernstart auf: Lauf noch nicht beendet, Lauf unvollständig oder fehlgeschlagen, Ablage überschritten, Decoderfehler nach Annahme. Welche Zeilen „zugehörig“ sind, steht nirgends. Der Teilstand mit Status 200 kann so ungeprüft bleiben | SPEC-067 „Fehlerzuordnung“ | `slice-pegel-auftrag.md:66` · „Die zugehörigen Fehlerfälle aus der Tabelle in“ | nein | DoD nicht wörtlich erfüllbar |
| P-6 | MEDIUM | Die Ansicht folgt SPEC-068, „soweit §1 nichts ausnimmt“. Nicht ausgenommen und nicht genannt sind Schrittnavigation, „Neue Analyse“, Verbindungsverlust mit „Erneut verbinden“, Minimum und Maximum je Zeitspalte und die Chorus-Simulation. Den Tabellenmodus streift nur ein Risiko. Wörtlich gelesen ist der Slice zu groß, eng gelesen fehlen diese Punkte still | SPEC-068, LH-FA-24.a, `v7.2.0` · `regelwerk/modul-05-planning-harness.md` §Ziel-Form: Slice | `slice-pegel-ansicht.md:60` · „Dateiwahl, Vorschau der wirksamen Werte, Start und Ergebnis folgen“ | nein | Umfang durch offenen Verweis |
| P-7 | MEDIUM | Mehrere Verschiebungen kommen in der Folgewelle nicht an. Die Roadmap-Zeile nennt weder Ereignisstrom noch Zoom und Spurwahl, Modulsuche und Parameterformular, Zählmodul oder Chorus-Simulation. Der dort genannte Vergleich nach LH-QA-75 verlangt außerdem je einen Mono- und Stereofall pro Pflichtformat, FLAC, MP3 und RAW führt keine Welle | `v7.2.0` · `regelwerk/modul-05-planning-harness.md` §Ziel-Form: Slice, Klasse 1, LH-FA-156, LH-QA-75 | `docs/plan/planning/in-progress/roadmap.md:32` · „Fortschritt und Abbruch, Dateianalyse über die CLI“, `slice-pegel-ansicht.md:45` · „Zoom, Ausschnitt und weitere Spuren aus“, `slice-pegel-modul.md:47` · „Zählmodul aus“ | nein | Verschiebung ohne annehmende Adresse |
| P-8 | MEDIUM | WAV mit 32 Bit und Float32 sowie die Raten 8, 16, 96 und 192 kHz sind Pflicht, der Slice liefert sie nicht und schließt sie nicht aus. Der Ausschluss nennt nur andere Formate. Offen ist auch, ob eine Datei mit 96 kHz abgelehnt wird: Sie liegt innerhalb der geprüften Grenzen, aber außerhalb der Liefermenge | LH-FA-26, LH-FA-26.a, SPEC-089 | `slice-pegel-wav.md:61` · „Der Leser verarbeitet PCM mit 16 und 24 Bit in Mono und Stereo“ und `slice-pegel-wav.md:46` · „Andere Formate aus“ | nein | Pflichtumfang weder geliefert noch ausgeschlossen |
| P-9 | MEDIUM | Zwei Slices überschreiten die Grenze von zwei Schichten. `slice-pegel-lauf` ändert Ports, vier Dienste und einen Adapter und nennt die Übergröße selbst als Risiko. `slice-pegel-wav` ändert Port, Adapter, Dienst und Verdrahtung. Die drei DoD-Punkte von `slice-pegel-lauf` bündeln mehr als zehn einzeln zu prüfende Zusagen | `v7.2.0` · `regelwerk/modul-05-planning-harness.md` §Ziel-Form: Slice | `slice-pegel-lauf.md:134` · „Der Slice führt vier Dienste zugleich ein und wird zu groß“ | nein | Slice zu groß geschnitten |
| P-10 | MEDIUM | `slice-pegel-lauf` führt Driven Ports für Ergebnisse mit ihrem ersten Adapter ein. Ihr Vertragstest ist mit diesem Adapter fällig, der Plan nennt keinen. Ein zweites Ergebnisziel, etwa JSONL in der Folgewelle, hat dann keinen gemeinsamen Nachweis für Rückstau und Schreibfehler | [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) §Konsequenzen „Der Vertragstest eines Ports kommt mit dessen erstem Adapter“ | `slice-pegel-lauf.md:97` · „Driven Ports für Veröffentlichung und bestätigten Stand“ | nein | Folgepflicht einer ADR nicht eingeplant |
| P-11 | MEDIUM | Drei Prüfungen, die der Entwurf mit dem ersten Analysemodul ansetzt, plant kein Slice: Importregel zu `math/rand` und `math/rand/v2`, Verbot von `runtime.NumCPU` und `runtime.GOMAXPROCS`, Auswertung des gebauten Programms auf `GOAMD64=v1`. Nach der Annahme im Pegelmodul sind sie fällig, der Text ist dann fest | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) §Fitness Function | `slice-pegel-audioblock.md:62` · „Die Typprüfungen zum Zahlenformat aus“ und `slice-pegel-modul.md:119` · „ist entschieden und der Status“ | nein | Fitness Function ohne Slice |
| P-12 | LOW | Die Startbedingung verlangt eine Entscheidung des Auftraggebers, nennt aber keinen Ort, an dem sie steht. Erlaubt sie die Abhängigkeit, ist neben Architektur §2 auch `.a-check.yml` zu ändern, dort fehlt die Kante von `steuerung` nach `operatoren`. Der Plan nennt die Datei nicht | `v7.2.0` · `regelwerk/modul-06-roadmap.md` §Roadmap-Regeln, `.a-check.yml` Kopf „KOPPLUNG“ | `slice-pegel-lauf.md:108` · „Der Auftraggeber hat entschieden, ob ARC-004“ | teilweise, `make arch-check` meldet die fehlende Kante | Trigger ohne nachlesbaren Beleg |
| P-13 | LOW | `slice-pegel-modul` nennt [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) nicht. Sie legt Modulvertrag und Vertragstest unter `src/hexagon/model` fest und sieht Einträge für `ireturn` und die Testpakete vor. In `.golangci.yml` fehlen beide, die Planliste nennt weder Ort noch Datei. `make lint` steht dem Slice so im Weg | [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) §Entscheidung „Vertragstests“ und „Ausnahmen“ | `slice-pegel-modul.md:96` · „Modulprofil und Messwert mit Einheit, Status und Grund“ | ja, `make lint` | Betroffene Gate-Konfiguration fehlt im Plan |
| P-14 | LOW | `make arch-check` wertet Testdateien wie Produktcode. Ein Test im Paket eines Dienstes darf das Ergebnisziel oder den WAV-Leser nicht importieren, ein Adapter keinen anderen Adapter. Die Pläne lassen den Ort der Tests offen, die Dienst und Adapter verbinden. Nur `slice-pegel-audioblock` nennt diese Grenze | [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), SPEC-114 | `slice-pegel-lauf.md:101` · „Testdateien“ und `slice-pegel-wav.md:100` · „Referenzdatei aus“ | ja, `make arch-check` | Ort verbindender Tests offen |
| P-15 | LOW | Vitest hat in `vite.config.ts` kein eigenes Suchmuster und nimmt jede Datei mit `.test.` oder `.spec.` unter `ui`. Dieselben Endungen verwendet Playwright als Vorgabe. Ohne Trennung führt `make web-check` die Browsertests aus und wird rot. `tsconfig.json` erfasst zudem nur `src` und `vite.config.ts`, Tests daneben bleiben ohne Typprüfung. Der Plan nennt nur die Textsuche | [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) „TypeScript prüft streng“, SPEC-119 | `slice-pegel-browsertest.md:94` · „Die Textsuche der Web-Quellen erhält für die Testdateien eine eigene Liste“ | ja, `make web-check` | Betroffene Gate-Konfiguration fehlt im Plan |
| P-16 | LOW | `BEO-GES/arm64-nur-gebaut` steht bei zwei Belegen, und das Pegelmodul erwartet selbst den dritten. Die Planungsregel verlangt dann einen eigenen Folge-Slice. Die Welle führt keinen und nennt auch keinen vorgesehenen Ausgang | `v7.2.0` · `regelwerk/modul-05-planning-harness.md` §Zwei Schritte vor der Modus-Begründung | `slice-pegel-modul.md:161` · „Ein dritter Beleg verlangt bei der Closure der Welle einen Ausgang“ | nein | Schwelle im Register ohne Slice |
| P-17 | INFO | Das Pegelmodul darf starten, bevor über das Zahlenformat entschieden ist. Bei Ablehnung oder Änderung geht der Slice nach `open/` zurück. Der Plan benennt das, die Reihenfolge ist zulässig | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) | `slice-pegel-modul.md:104` · „`slice-pegel-audioblock` liegt in `done/`“ | nein | Arbeit auf offenem Entwurf |

## Gegenrechnung zu P-4

- Ein Datensatz nach SPEC-003 mit RMS, Peak und RMS in dBFS hat als JSON-Zeile 602 Bytes, gezählt an einem
  selbst geschriebenen Beispiel mit 32 Zeichen langer Auftragskennung. Wie die Ablage zählt, legt die Spezifikation
  nicht fest.
- Zehn Minuten Stereo bei 48 kHz ergeben 28 125 Fenster je Kanal, zusammen 56 250 Datensätze und rund 32 MiB. Der
  Closure-Trigger liegt bei genau zehn Minuten damit unter der Grenze.
- 64 MiB fassen etwa 111 000 Datensätze, das entspricht knapp 20 Minuten. Mit kleinerem Hop oder größerer Darstellung
  im Speicher ist die Grenze früher erreicht.

## Vorschläge

Der Skill sieht keine Lösungsvorschläge vor. Dieser Auftrag verlangt sie, sie stehen deshalb getrennt vom Befund. Die
Entscheidung liegt beim Autor des Plans.

| ID | Vorschlag |
|---|---|
| P-1 | „Profile abfragen“ und „Lauf beobachten“ in DoD-Punkt 1 von `slice-pegel-lauf` aufnehmen, Reset dort ausdrücklich ausschließen |
| P-2 | Den Ausschluss auf den Abbruch durch den Nutzer in der Oberfläche begrenzen. Abbruch am Port in `slice-pegel-lauf` liefern, Strg+C während eines Laufs als Testfall in `slice-pegel-auftrag` |
| P-3 | Aufräumen beim nächsten Start mit Besitzmarke und Sperre in DoD-Punkt 3 aufnehmen oder als eigenen Slice in `open/` anlegen, SPEC-024 in den Kopf |
| P-4 | SPEC-070 in den Kopf von `slice-pegel-auftrag`, Zählung festlegen, einen Test mit Überschreitung in die DoD. Im Welle-Plan die erreichbare Dauer nennen |
| P-5 | Die Zeilen der Tabelle aufzählen und trennen: vor der Annahme ohne Kernstart, danach über Auftragsstatus und Teilstand |
| P-6 | Den Lieferumfang der Ansicht aufzählen statt auf SPEC-068 zu verweisen, Übriges in §1 mit Grund und Adresse ausschließen. Tabellenmodus und Verbindungsverlust eher liefern |
| P-7 | Die Roadmap-Zeile ergänzen und die Welle teilen, sie ist schon mit L geschätzt. Weitere Pflichtformate als eigene Zeile führen und LH-QA-75 erst danach vollständig ansetzen |
| P-8 | 32 Bit, Float32 und die übrigen Pflichtraten liefern oder mit Grund und Adresse ausschließen. Für ausgeschlossene Fälle die Ablehnung als Testfall nennen |
| P-9 | Rückstau und Schreibfehler samt Vertragstest vorab als eigenen Slice schneiden, wie es die Rückführung schon vorsieht. Bei `slice-pegel-wav` Port mit Lesebetrieb und Speicherquelle vom WAV-Leser trennen |
| P-10 | Vertragstest der Ergebnisports unter `src/hexagon/ports/driven` in Planliste und DoD aufnehmen, [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) in den Bezug |
| P-11 | Die drei Prüfungen `slice-pegel-audioblock` oder `slice-pegel-modul` zuordnen oder ihren Zeitpunkt vor der Annahme im Entwurf ändern |
| P-12 | Als Bedingung den geänderten Stand der Architektur nennen, etwa „§2 und §4 stimmen zu ARC-004 und ARC-006 überein“, und `.a-check.yml` in die Planliste aufnehmen |
| P-13 | [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) in den Bezug, `.golangci.yml` und das Paket des Vertragstests in die Planliste |
| P-14 | `src/bootstrap` als Ort der verbindenden Tests nennen, Dienste mit Attrappen im eigenen Paket prüfen |
| P-15 | Eigenes Verzeichnis und Suchmuster je Testläufer festlegen, `vite.config.ts` und `tsconfig.json` in die Planliste |
| P-16 | Ausgang im Welle-Plan vorsehen: Slice für einen Testlauf auf arm64 oder begründete Grenze |
| P-17 | keiner |

## Antworten auf die Prüffragen

- **Spezifikation und ADRs:** Abweichungen in P-1 bis P-8, P-10 und P-11. Bei SPEC-067 fehlen vor allem
  Portoperationen, Abbruch bei Strg+C, Aufräumen nach Absturz und die Ergebnisgrenze.
- **Reihenfolge:** Die Kette der Start-Trigger ist frei von Zyklen. Inhaltlich fehlt `slice-pegel-auftrag` der Vorlauf
  aus P-1. Innerhalb der Welle nehmen alle genannten Folge-Slices ihren Punkt an, in der Folgewelle nicht, siehe P-7.
- **Messbarkeit:** Nicht wörtlich erfüllbar ist P-5, nicht abgrenzbar P-6. Beim Closure-Trigger mit zehn Minuten steht
  die Ergebnisgrenze nach der Gegenrechnung nicht im Weg.
- **Größe:** Zu groß sind `slice-pegel-lauf` und `slice-pegel-wav`, siehe P-9.
- **Importkanten und Gates:** P-12 bis P-15. Der Pegelweg selbst braucht keine neue Kante in `.a-check.yml`.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Welle-Plan, Start-Trigger | geprüft, ohne Befund: beide beobachtbar, eingetreten und kein Ergebnis der Welle |
| Welle-Plan, Closure-Trigger | geprüft, ohne Befund: frischer Klon, unabhängig erzeugte Datei und gemessene lange Aufnahme gehen über die Slice-DoDs hinaus |
| Roadmap, offene Wellen, Ruhe-Marker, Abhängigkeitsgraph und Drift-Log | geprüft, ohne Befund: Inhalt der entfernten Zeile ist vollständig auf die Slices verteilt, keine Umplanung |
| Form der sieben Slices | geprüft, ohne Befund: Kopffelder, höchstens drei Liefer-Punkte, Begründung je Ausschluss, Rückführungen und Registersichtung vorhanden |
| `slice-pegel-browsertest` gegen [ADR-0009](../plan/adr/0009-automatischer-browsertest.md) | geprüft, ohne Befund außer P-15: Prüfsumme, Netzraum, zwei Browser, zwei Breiten, Voraussetzungen des Hosts und Gegenproben sind gedeckt |
| `slice-pegel-audioblock` gegen SPEC-002 und LH-FA-27 | geprüft, ohne Befund außer P-11 |
| `slice-pegel-modul` gegen SPEC-050 und LH-FA-04 | geprüft, ohne Befund: Sollwerte, Aufteilungen, Stille und Toleranz stimmen, das Spektrum ist ausgeschlossen und in der Roadmap aufgenommen |
| `slice-pegel-wav` gegen Kontrollfall 01 und SPEC-039 | geprüft, ohne Befund: leere, beschädigte und abgeschnittene Datei sowie Reservierung nach Header sind genannt |
| `slice-pegel-auftrag`, Startnummer und Lesefrist | geprüft, ohne Befund: Wiederholung, gleichzeitige Starts und eigene Frist für den Upload sind genannt |
| Hard Rules `AGENTS.md` §3.3 bis §3.8 | geprüft, ohne Befund: keine Lockerung eines Gates geplant, Gegenproben je neuem Gate vorgesehen |

Nicht geprüft: Verfügbarkeit und Größe der Browserarchive, Laufzeit und Speicherbedarf des Browsertests. P-13 bis P-15
sind aus Konfiguration und Sensor-Seiten gelesen, nicht durch einen Lauf mit Probedateien belegt.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 11 |
| LOW | 5 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Vorgänger liefert benötigte Schnittstelle nicht · Ausschluss trifft benötigtes
Verhalten · Pflicht nur als Risiko geführt · Ressourcengrenze ohne Träger · DoD nicht wörtlich erfüllbar · Umfang durch
offenen Verweis · Verschiebung ohne annehmende Adresse · Pflichtumfang weder geliefert noch ausgeschlossen · Slice zu
groß geschnitten · Folgepflicht einer ADR nicht eingeplant · Fitness Function ohne Slice · Trigger ohne nachlesbaren
Beleg · Betroffene Gate-Konfiguration fehlt im Plan · Ort verbindender Tests offen · Schwelle im Register ohne Slice ·
Arbeit auf offenem Entwurf

## Verdikt

**Merge-blockierend:** ja, wegen der MEDIUM-Befunde. Der Plan liegt bereits auf `main`. Für `slice-pegel-browsertest`
ist nur P-15 offen, er kann beginnen. P-11 ist vor dem Start von `slice-pegel-audioblock` zu klären, P-1, P-2, P-9 und
P-10 vor `slice-pegel-lauf`, die übrigen vor dem jeweils betroffenen Slice.

**Übergabe:** Die Findings gehen als Plan-Defekte an den Planner, die Finding-Klassen zusätzlich in die Closure des
jeweiligen Slice. Der Report ersetzt keine Verifikation der DoD.
