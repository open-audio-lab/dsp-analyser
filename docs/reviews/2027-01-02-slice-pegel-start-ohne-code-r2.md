# Review-Report: slice-pegel-start-ohne-code, zweite Runde — 2027-01-02

**Review-Art:** Code — Nachprüfung der Korrekturen zum ersten Report, nicht gegen die DoD.

**Gegenstand:** Commits `5a6d6dd` und `5af8234` (Diff `1abd3df..5af8234`, `src` und `spec`), `dist/` nur als erzeugtes
Bündel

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

- Report zu `slice-pegel-start-ohne-code` vom 2027-01-02, Befunde F-1 bis F-5
- Slice-Plan `slice-pegel-start-ohne-code`
- [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
  [LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz)
- [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
  [SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui)
- `AGENTS.md` §3

---

## Stand der Befunde aus dem ersten Report

| ID | Stand | Beleg |
|---|---|---|
| F-1 | behoben | Alle vier Verstöße sind jetzt rot, das fremde Token und das feste Token je einzeln geprüft (P-1) |
| F-2 | behoben | Kopf und Historie des Lastenhefts nennen 0.7.0 vom 2027-01-02 |
| F-3 | behoben | Die Seite ersetzt ein abgelehntes Token in beiden Browsern und Breiten selbst. Ein Rest steht in R-2 |
| F-4 | behoben | Die Spezifikation schränkt den Neustart auf Sitzungen mit Startcode ein, der Server erzeugt ohne Code keinen |
| F-5 | unverändert | INFO ohne erwartete Aktion |

Die Tests für die abgekürzte Option und den einfachen Strich sind vorhanden und bestehen.

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| R-1 | LOW | Der Browserfall hält seine Zusage „Der zweite Tab sperrt den ersten nicht aus“ nicht mehr. Sperrt ein neuer Tab die übrigen aus, holt der erste beim Neuladen selbst ein neues Token, und der Fall bleibt grün. Die Ausnahme für 401 gilt für den ganzen Fall und verdeckt auch die Meldung in der Konsole. Gegenprobe: Ein Server, der bei jedem Öffnen das Token wechselt, bestand in allen vier Kombinationen (P-2). Auf der Serverseite hält `make test` die Zusage. | `AGENTS.md` §3.8 | `src/adapters/driving/web/ui/browsertest/start.pw.ts` · „// Der zweite Tab sperrt den ersten nicht aus.“ und „// Ein Token aus einem früheren Programmlauf ersetzt die Seite selbst.“ | ja, durch Gegenprobe in `make browser-check` | Test hält neue Zusage nur zum Teil |
| R-2 | INFO | Zwei Störungen während des Ersetzens enden verschieden. Scheitert die Auskunft, zeigt die Seite das Codeformular mit dem Rat zum Neustart, auch wenn das Programm keinen Code verlangt. Scheitert erst das Öffnen, zeigt sie „Verbindung gestört“ mit „Erneut verbinden“. Im ersten Fall hilft Neuladen (P-3). Nötig sind ein abgelehntes Token und ein Ausfall im selben Moment. Die Spezifikation deckt den Neustart-Hinweis für diesen Fall. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) („sofern sie ohne Startcode kein neues erhält“) | `src/adapters/driving/web/ui/src/App.svelte` · „if (verlangt.art === 'ok' && !verlangt.inhalt) await oeffneOhneCode();“ | ja, in `make web-check` | Gleiche Ursache, zwei Endzustände |
| R-3 | INFO | Ersetzt die Seite das Token im laufenden Betrieb, verschwinden gewählte Datei, Dateiname und gezeigte Ergebnisse des bisherigen Laufs ohne Hinweis. Der Nutzer steht danach in „Einrichten“ und wählt neu. Auslöser wie bei F-3: Das Programm wurde neu gestartet und hat zufällig denselben Port. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) („holt die Seite einmal ein neues“) | `src/adapters/driving/web/ui/src/App.svelte` · „() => void erneuere()“ | nein | Zustand wechselt ohne Hinweis |

## Geprüfte Abläufe ohne Befund

- **Normalbetrieb mit Code:** Nach 401 fragt die Seite einmal `GET /session` ab und zeigt dann das Codeformular mit
  Neustart-Hinweis und Fokus im Feld. Einen leeren Code sendet sie nicht.
- **Endlosschleife:** Bei dauerhaftem 401 ersetzt die Seite das Token einmal und endet beim Hinweis. Danach geht keine
  Anfrage mehr hinaus.
- **Laufende Messung:** Nach einem einzelnen 401 führt die neue Sitzung zum Ergebnis derselben Messung. Der alte Auftrag
  wird beendet, späte Antworten bleiben ohne Wirkung.
- **Störung nach dem Codeaustausch:** „Erneut verbinden“ verwendet das erhaltene Token und verlangt den Code nicht
  erneut.
- **Gleichzeitige Wege:** Während des Ersetzens ist kein Bedienelement sichtbar, ein zweites Verbinden entsteht nicht.
- **Spezifikation:** Die geänderten Sätze widersprechen weder dem Lastenheft noch einander.

## Belege

Die Proben liefen in einer Kopie von `5af8234` über `make` mit eigenem Cache-Verzeichnis. Die Kopie ist gelöscht.

- **P-1, Verstöße im Code.** Je Änderung alle Fälle aus `App.test.ts`, für den Betrieb auch `Auftrag.test.ts`, für den
  Server alle Go-Tests.

  | Ergebnis | Änderung |
  |---|---|
  | rot | Token nach dem Austausch nicht gemerkt, 401 beim Öffnen ohne Hinweis, jedes Token gilt, festes Token |
  | rot | Ersetzen mehr als einmal, Ersetzen trotz verlangtem Code, kein Ersetzen im Betrieb |
  | grün, ohne Gewicht | 401 auf die Auskunft ohne Hinweis, der Server sendet das nicht · Anzeige „Sitzung wird geprüft“ beim Ersetzen · alter Auftrag beim Ersetzen nicht verworfen oder nicht angehalten, nach 401 plant er keine Abfrage mehr |

- **P-2, wechselndes Token.** Der Server vergab ohne Startcode bei jedem Öffnen ein neues Token, `TestOhneStartcode` war
  für diesen Lauf abgeschaltet. Alle 28 Läufe aus `start.pw.ts` bestanden.
- **P-3, Ablehnung im Betrieb.** Der Browser beantwortete Statusabfragen mit 401, in allen vier Kombinationen. Mit Code
  folgte auf die Ablehnung nur `GET /session`. Ohne Code und mit dauerhaftem 401 waren es insgesamt 7 Anfragen, in den
  nächsten 1,5 s keine weitere. Eine abgebrochene Auskunft nach altem Token ergab das Codeformular, das nächste
  Neuladen die Ergebnisse.
- **P-4, Sensoren in der Kopie ohne Proben.** `make web-check` mit 101 Komponententests, `make lint` und
  `make browser-check` mit 60 Läufen bestanden. `make web-bundle` ergibt genau das eingecheckte Bündel.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driving/cli` | geprüft, ohne Befund |
| `src/adapters/driving/web` | geprüft, ohne Befund |
| `src/adapters/driving/web/ui/src` | geprüft, ohne weiteren Befund als R-2 und R-3 |
| `src/adapters/driving/web/ui/browsertest` | geprüft, ohne weiteren Befund als R-1 |
| `src/adapters/driving/web/dist` | geprüft, ohne Befund: gleich einem neuen Bau |
| `spec` | geänderte Stellen geprüft, ohne Befund |

**Nicht geprüft:** `make gates` als Ganzes, `make test` ohne Änderung als eigener Lauf, ein echter Neustart auf
demselben Port, arm64, unverändertes Firefox und die Erfüllung der DoD. R-3 folgt aus dem Lesen.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 1 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Test hält neue Zusage nur zum Teil · Gleiche Ursache, zwei Endzustände · Zustand
wechselt ohne Hinweis

„Test hält neue Zusage nur zum Teil“ gehört zu `BEO-GES/pruefung-laesst-umwege-offen`.

## Verdikt

**Merge-blockierend:** nein. F-1 bis F-4 sind behoben, neue Fehler in den Zustandswechseln fanden sich nicht.

**Übergabe:** R-1 geht an den Implementer, R-2 und R-3 zur Kenntnis ebenso. Die Finding-Klassen gehen in die
Slice-Closure §7. Der Report ersetzt keine Verifikation gegen die DoD.
