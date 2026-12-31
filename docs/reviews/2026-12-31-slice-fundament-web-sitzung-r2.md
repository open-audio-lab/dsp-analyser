# Review-Report: slice-fundament-web-sitzung, zweiter Lauf — 2026-12-31

**Review-Art:** Code — Nachprüfung der Befunde R-1 bis R-7 und Prüfung der Behebung gegen Plan, Entscheidungen, harte
Regeln und Konventionen, dazu Proben mit weiterverwendeten Verbindungen und Läufe der Tests unter Last.

**Gegenstand:** `slice-fundament-web-sitzung`, Diff `68eacc5..43d8e17`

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

- Erster Report zu `slice-fundament-web-sitzung` vom selben Tag, Befunde R-1 bis R-7
- Plan `slice-fundament-web-sitzung`
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md),
  [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
  [LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz)
- SPEC-017, SPEC-067, SPEC-078, SPEC-117
- `AGENTS.md` (Hard Rules)
- Quelltext von `net/http` aus Go 1.27.5 zu Vollduplex, Verwerfen von Rümpfen und Weiterverwendung von Verbindungen

---

## Stand der Befunde aus dem ersten Lauf

| ID | Stand | Beleg |
|---|---|---|
| R-1 | behoben | Fälle 2 und 3. Ablehnungen kommen sofort, hängende Verbindungen enden nach 5 s. Bei 300 hängenden Anfragen und 256 Dateinummern antwortet der Zugang nach 6,3 s statt gar nicht. Hinweis S-5 |
| R-2 | behoben | Fall 6. Fester Startcode und festes Token färben den Test rot. Hinweis S-4 |
| R-3 | behoben, Rest benannt | Fall 6. Alle Abschaltungen färben die Tests rot, bis auf den Entzug eines schon vergebenen Tokens. Diese Grenze nennt der Testkommentar |
| R-4 | behoben | Der Kommentar gilt nur noch für Antworten des Zugangs, SPEC-067 nennt nicht lesbare Anfragen |
| R-5 | behoben | Fall 3. Annahmefehler erscheinen auf Standardfehler, ohne Zugangsdaten. Folgebefund S-2 |
| R-6 | behoben | `.gitignore` nennt beide Targets |
| R-7 | unverändert, begründet | Das Verhalten entspricht der HTTP-Regel, war INFO |

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| S-1 | LOW | Neu durch Vollduplex: Endet ein in Stücken gesendeter Inhalt an `/session` mit defektem Nachsatz, verwendet `net/http` die Verbindung weiter und liest die folgenden Bytes als neue Anfrage. Ohne Vollduplex schließt es sie. Eine Prüfung wird nicht umgangen, jede so gelesene Anfrage durchläuft Host, Origin und Sitzung | SPEC-067, [LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz) | `src/adapters/driving/web/annahme.go:22` · „EnableFullDuplex()“ | ja; Fälle 4 und 5, kein Gate | Verbindung nach defekter Anfrage weiterverwendet |
| S-2 | LOW | Meldungen im Betrieb gehen ohne Fehlercode an Standardfehler, etwa `dsp-analyser: http: Accept error: …`. SPEC-017 verlangt in Diagnosen einen Fehlercode, alle übrigen Diagnosen der CLI tragen einen | SPEC-017 | `src/adapters/driving/web/web.go:54` · „log.New(meldungen, "dsp-analyser: ", 0)“ | ja; Fall 3 | Diagnose ohne Fehlercode |
| S-3 | INFO | Bei einem Inhalt über 256 KiB schließt der Server nach der Ablehnung weiter die Verbindung, kündigt das aber nicht mehr mit `Connection: close` an. Ein Client, der die Verbindung wiederverwenden will, erfährt es erst beim nächsten Senden | SPEC-067 | `src/adapters/driving/web/annahme.go:22` · „EnableFullDuplex()“ | ja; Fälle 2 und 5 | Verbindungsende nicht angekündigt |
| S-4 | INFO | Der Zufallstest erkennt feste Stellen, aber keine geringe Entropie. Ein Startcode aus einem einzigen, 16-mal wiederholten Zufallsbyte besteht ihn. Der Kommentar sagt nicht mehr zu | SPEC-078 | `src/adapters/driving/web/web_test.go:544` · „an jeder Stelle wechselnde Zeichen“ | ja; Fall 6 | Prüfumfang kleiner als zugesagt |
| S-5 | INFO | Die Frist von 5 s gilt für den ganzen Inhalt jeder Anfrage. Für Zugang und Codeaustausch passt das. Ein Upload nach SPEC-067 mit bis zu 4 GiB bräuchte eine eigene Frist | SPEC-067, [LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz) | `src/adapters/driving/web/web.go:51` · „ReadTimeout:    lesefrist,“ | nein, betrifft einen späteren Slice | Grenze für Folge-Slice |

### Fehlerszenario

| ID | Szenario |
|---|---|
| S-1 | Vor dem Zugang steht ein Vermittler, der Verbindungen mehrerer Clients teilt und den defekten Nachsatz anders auswertet. Antworten geraten dann in die falsche Zuordnung. Browser erzeugen solche Inhalte nicht, und einen Vermittler sieht die Spezifikation nicht vor. Deshalb LOW |
| S-2 | Dem Zugang gehen die Dateinummern aus. Der Nutzer sieht englische Meldungen ohne Code und findet sie in der Fehlertabelle nicht |

## Erprobung

Kopie von `43d8e17` außerhalb des Arbeitsbaums, linux/amd64, Go 1.27.5. Rohe Anfragen gingen über TCP an das gebaute
Programm am Pseudoterminal.

| Nr. | Fall | Ergebnis |
|---|---|---|
| 1 | Unveränderter Stand: `make full-check`, `make test`, `make arch-check`, `make lint`, `make docs-check-host` | je 0 |
| 2 | Inhalt, der selbst wie eine Anfrage mit gültigem Token aussieht: sofort, nach 1 s, nach 6 s, über 256 KiB, in Stücken, mit defektem Stück, hinter dem JSON von `/session`, über der Größengrenze, mit `Expect`, unter HTTP/1.0 | Ablehnung sofort, der Inhalt wird **nie** als Anfrage beantwortet. Danach folgt die echte Anfrage oder das Verbindungsende |
| 3 | Unfertiger Kopf, Verbindung ohne Anfrage, 300 hängende Anfragen bei 256 Dateinummern | Ende nach 5,0 s, 5,0 s, reguläre Antwort nach 6,3 s mit Meldungen auf Standardfehler. Strg+C endet mit 0 |
| 4 | `/session` in Stücken mit unvollständigem JSON und defektem Nachsatz, dahinter zwei Anfragen | **401, 200, 401** auf derselben Verbindung. An `/api/jobs` schließt der Server nach 401 |
| 5 | Wie 4 und Inhalt über 256 KiB, Vollduplex entfernt | je 401 mit `Connection: close`, dann Verbindungsende |
| 6 | Einzeln entfernt: Vollduplex, Lesefrist, Kopfgrenze, Größengrenze, Zufall des Startcodes, Zufall des Tokens, Sitzungsende, Reihenfolge von Sitzung und Inhalt | je 2, die neuen Tests greifen. Nur der Entzug des Tokens entfernt: **0**, als Grenze genannt. Startcode aus einem Zufallsbyte: **0** |
| 7 | Tests des Web-Adapters mit 3 % und 1 % einer CPU, dazu fünfmal mit 10 % und viermal mit Race-Detektor | je 0, 13,7 s bei 1 % statt 8,8 s |

Bei `Content-Length` zusammen mit `Transfer-Encoding` gilt die Kodierung in Stücken. Das entspricht der HTTP-Regel.

Die Zeitgrenzen der neuen Tests lassen Reserve: 2 s für eine sofortige Antwort, 10 s für eine Frist von 5 s. Die Pause
von 100 ms in `TestAustauschAmEnde` entscheidet nicht über das Ergebnis: Kommt der Kopf erst nach Beginn des Endes an,
gilt ebenfalls 401. Versagen kann der Test erst, wenn der Rechner die Endfrist von 2 s verschläft. Die Rechnung im
Kommentar von `TestZufall` stimmt, der Fehlalarm liegt bei etwa 1,2 · 10⁻⁷ je Lauf.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driving/web` | R-1 bis R-5 behoben, kein Weg an den Prüfungen vorbei. Befunde S-1 bis S-5 |
| `src/bootstrap/full` | Nur die Verdrahtung greift auf Standardfehler zu, ohne Befund |
| `spec/` | Ergänzung in SPEC-067 trifft das Verhalten, kein Abwärtsverweis, ohne Befund |
| `.gitignore` | ohne Befund |
| `docs/reviews/` | Erster Report abgelegt, ohne Befund |
| Harte Regeln | Keine Suppression, keine gelockerte Schwelle, Kommentare ohne Befund |

Nicht geprüft: Verhalten in einem echten Browser, Ausführung auf linux/arm64, `make gates` als Gesamtlauf und
`make core-check`, Meldung bei einem Absturz im Handler, Betrieb hinter einem Vermittler. Die Erfüllung der DoD prüft
der Verifier.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 2 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Verbindung nach defekter Anfrage weiterverwendet · Diagnose ohne Fehlercode ·
Verbindungsende nicht angekündigt · Prüfumfang kleiner als zugesagt · Grenze für Folge-Slice

## Verdikt

**Merge-blockierend:** nein.

**Übergabe:** S-1 und S-2 gehen an den Implementer, Annahme oder Begründung genügt. S-5 gehört in den Slice, der
`POST /api/jobs` bringt. Danach folgt der Verifier. Der Report ist ein Lauf-Beleg und ersetzt keine Verifikation gegen
die DoD.
