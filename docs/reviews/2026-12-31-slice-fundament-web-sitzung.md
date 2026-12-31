# Review-Report: slice-fundament-web-sitzung — 2026-12-31

**Review-Art:** Code — gegen Plan, Entscheidungen, harte Regeln und Konventionen, dazu Umgehungsversuche am lokalen
Zugang mit rohen Anfragen und Gegenproben zu den Tests.

**Gegenstand:** `slice-fundament-web-sitzung`, Diff `34bf78e..68eacc5`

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

- Plan `slice-fundament-web-sitzung`
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md),
  [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md), [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md)
- [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
  [LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz),
  [LH-RB-04](../../spec/lastenheft.md#lh-rb-04--build-varianten)
- SPEC-011, SPEC-015, SPEC-017, SPEC-022, SPEC-052, SPEC-067, SPEC-078, SPEC-117, SPEC-118, Architektur §6 zu ARC-019
- `AGENTS.md` (Hard Rules)
- Beobachtung `BEO-GES/pruefung-laesst-umwege-offen`, Reports zu `slice-fundament-core`
- Quelltext von `net/http` aus Go 1.27.5, soweit er Rümpfe verwirft, selbst antwortet und protokolliert

---

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| R-1 | MEDIUM | Eine Anfrage, die ohne Lesen des Rumpfs abgelehnt wird, bekommt keine Antwort, solange ihr angekündigter Rumpf unter 256 KiB oder ohne Längenangabe ausbleibt. `net/http` liest ihn vor dem Senden der Antwort, und dafür gilt keine Frist. Betroffen sind 403, 401, 404 und 405, auch von fremdem Host und ohne Sitzung. Nur der Codeaustausch setzt eine Lesefrist | SPEC-067 „Gesperrter Zugriff vor Nutzdatenannahme“, [LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz) | `src/adapters/driving/web/web.go:49` · „ReadHeaderTimeout: kopffrist,“ und `src/adapters/driving/web/annahme.go:77` · „SetReadDeadline(time.Now().Add(kopffrist))“ | ja; Fälle 5 und 6, kein Gate | Fehlende Frist bei abgelehnter Anfrage |
| R-2 | MEDIUM | Kein Test prüft, dass Startcode und Token zufällig sind. Mit dem festen Code `00000000-00000000-00000000-00000000` und einem festen Token bleibt `make test` grün. Geprüft wird nur die Form | SPEC-067, SPEC-078, [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse) | `src/adapters/driving/web/web_test.go:161` · „Startcode hat nicht die Form von 128 Bit in vier Gruppen“ | ja; Fall 8 | Prüfumfang kleiner als zugesagt |
| R-3 | MEDIUM | Mehrere Zusagen lassen sich gemeinsam aus dem Code entfernen, ohne dass ein Test rot wird: Entzug der Sitzung am Ende, Sitzungsprüfung vor dem Lesen des Rumpfs, Kopffrist, Kopfgrenze, Lesefrist und Größengrenze des Codeaustauschs, Verwerfen der Servermeldungen. `TestEnde` prüft das alte Token an einem neuen Server, der noch keine Sitzung hat. Dort ist jedes Token ungültig | SPEC-067, Maintainability | `src/adapters/driving/web/web_test.go:361` · „das alte Token gilt“ und `src/adapters/driving/web/sitzung.go:55` · „beenden entzieht Startcode und Token die Gültigkeit“ | ja; Fall 9 | Prüfumfang kleiner als zugesagt |
| R-4 | LOW | Antworten, die `net/http` selbst erzeugt (400, 417, 431, 501), tragen kein `Cache-Control: no-store`. Der Testkommentar sagt die Kopfzeile für jede Antwort zu. Ein fehlender Host in HTTP/1.1 und ein doppelter Host enden so mit 400 statt 403. Zugangsdaten enthielt keine dieser Antworten | SPEC-067 „Antworten nutzen `Cache-Control: no-store`“ | `src/adapters/driving/web/web_test.go:105` · „hält die Zusagen, die für jede Antwort gelten“ | ja; Fall 3 | Aussage widerspricht Verhalten |
| R-5 | LOW | Der Kommentar begründet das Verwerfen aller Servermeldungen damit, dass sie Anfragedaten nennen. Im Quelltext nennen sie Gegenadresse, Annahmefehler, Aufrufstelle oder den Wert eines Absturzes samt Aufrufliste, aber weder Kopfzeilen noch Adresse der Anfrage. Verworfen werden damit auch Abstürze eines Handlers und wiederholte Annahmefehler | `AGENTS.md` §3.7, SPEC-017 | `src/adapters/driving/web/web.go:52` · „Meldungen von net/http nennen Anfragedaten“ | ja; Fall 10 | Aussage widerspricht Verhalten |
| R-6 | LOW | Der Kommentar nennt nur `make core-check` als Quelle von `bin/`. `make full-check` legt dort seit diesem Diff ebenfalls Programme ab | `AGENTS.md` §3.7 | `.gitignore:1` · „Gebaute Programme aus make core-check.“ | nein | Aussage widerspricht Verhalten |
| R-7 | INFO | Bei absoluter Adresse in der Anfragezeile zählt deren Host, die Kopfzeile `Host` wird übergangen. `GET http://127.0.0.1:<Port>/api/jobs` mit `Host: evil.example` und gültigem Token ergibt 200. Das entspricht der HTTP-Regel, die absolute Adresse geht vor. Browser senden diese Form nur an Proxys, und die Sitzungsprüfung greift weiter. Der Test deckt nur die umgekehrte Richtung ab | SPEC-067 | `src/adapters/driving/web/web_test.go:327` · „absolute Adresse fremd“ | ja; Fall 2 | Prüfumfang kleiner als zugesagt |

R-1 steht nicht als HIGH, weil die Anfrage abgelehnt bleibt und keine Prüfung umgangen wird. R-3 steht als MEDIUM,
weil dasselbe Muster in früheren Slices schon mehrfach als LOW gemeldet wurde.

### Fehlerszenario

| ID | Szenario |
|---|---|
| R-1 | Ein Programm eines anderen Nutzers auf demselben Rechner öffnet ohne Zugangsdaten viele Anfragen mit `Content-Length: 1` und sendet nichts weiter. Jede belegt dauerhaft eine Verbindung. Sind die Dateinummern verbraucht, bekommt der berechtigte Nutzer keine Antwort mehr, und die Diagnose bleibt leer. Ebenso wartet ein Client, dessen Upload stockt, unbegrenzt auf die Ablehnung |
| R-2 | Eine Umstellung der Erzeugung lässt den Zufall aus oder verwendet einen festen Wert. Alle Gates bleiben grün, und jeder lokale Prozess kann die Sitzung öffnen |
| R-3 | Eine Änderung am Serverende lässt die Sitzung gültig. Eine Anfrage auf bestehender Verbindung erhält während der Endfrist noch Auskunft. Beim späteren Upload liest der Server Nutzdaten vor der Ablehnung. Kein Lauf meldet beides |
| R-4 | Wer sich auf den Kommentar verlässt, prüft Antworten vor dem Handler nicht mehr. Kommt ein neuer Weg dazu, fällt die fehlende Kopfzeile nicht auf |
| R-5 | Ein Handler stürzt ab oder der Server nimmt wegen fehlender Dateinummern nichts mehr an. Der Nutzer sieht nur abgebrochene oder hängende Anfragen ohne Ursache |

## Erprobung

Kopie von `68eacc5` außerhalb des Arbeitsbaums, linux/amd64, Go 1.27.5. Das Programm lief an einem Pseudoterminal, die
Anfragen gingen als rohe Bytes über TCP ein.

| Nr. | Fall | Ergebnis |
|---|---|---|
| 1 | Unveränderter Stand: `make test`, `make full-check`, `make arch-check`, `make lint`, `make docs-check-host` | je 0 |
| 2 | Host und Origin: HTTP/1.0 mit und ohne Host, `OPTIONS *`, `CONNECT`, `TRACE`, klein geschriebene Methode, gefalteter Origin, absolute Adresse mit Nutzerangabe | keine Auskunft ohne Token, schreibende Methoden ohne Origin 403. Absolute lokale Adresse mit fremdem Host und Token **200** |
| 3 | Fehlender, doppelter und ungültiger Host, zu großer Kopf, defekter Pfad, fremdes `Expect`, unbekannte Kodierung, HTTP/0.9 | 400, 417, 431 und 501 **ohne** `no-store`, keine Zugangsdaten in der Antwort |
| 4 | Vorspann von HTTP/2, `Upgrade: h2c` und `websocket`, zwölf Pfadformen wie `//`, `/./`, `/../`, `%2f`, `%00` und `/API` | Vorspann 403, Upgrade ohne Wirkung 401, kein Pfad gibt ohne Token Auskunft |
| 5 | Rumpf angekündigt und nicht gesendet: fremder Host, `POST /api/jobs` ohne Token mit Länge 100 und in Stücken, `GET /`, `PUT /session` | **nach 40 s keine Antwort**, Verbindung offen. `POST /session` endet nach 10 s, eine Länge von 1 GiB ergibt sofort 401 |
| 6 | Grenze des Servers auf 256 Dateinummern gesetzt, 300 Anfragen wie in Fall 5, danach eine reguläre | **keine Antwort in 15 s**, Strg+C beendet weiter mit 0 |
| 7 | Ende mit hängender Anfrage, mit SIGTERM, Ausgabe nach `/dev/full`, Argument, keine freie Dateinummer | 0 nach 2,0 s, 0, 1 mit SPEC-015, 2 mit SPEC-011, 1 mit SPEC-117 |
| 8 | Fester Startcode und festes Token, `make test` | **0** |
| 9 | Alle Zusagen aus R-3 zugleich entfernt, `make test` | **0** |
| 10 | Servermeldungen auf Standardfehler, dann Fälle 2 bis 5 | keine Meldung, keine Zugangsdaten |
| 11 | Hostprüfung entfernt, Trennen nach der Endfrist entfernt | je 2, die Tests greifen |
| 12 | Tests von CLI und Web fünfmal mit Race-Detektor, dafür nur in der Kopie eingeschaltet | 0, kein Befund |

Dass kein Test das Schloss der Sitzung belegt, nennt der Testkommentar. Die Gegenprobe bestätigt es.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driving/web` | Kein Weg an Host-, Origin- oder Sitzungsprüfung vorbei gefunden. Codeverbrauch unter Schloss, Vergleich in fester Zeit, Bindung nur an 127.0.0.1. Befunde R-1 bis R-5 und R-7 |
| `src/adapters/driving/cli` | Ströme, Codes und Exitcodes stimmen mit SPEC-011, SPEC-015, SPEC-052 und SPEC-117 überein, ohne Befund |
| `src/bootstrap` | Verdrahtung nach [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md), Core lehnt `web` ab, kein Import zwischen Adaptern, ohne Befund |
| `tools/harness/full-check.sh`, `repo.mk` | Reihenfolge und Zusage treffen zu, ohne Befund |
| `harness/README.md`, `README.md`, `README.de.md` | Ist-Stand, Aufrufe und Gate-Liste treffen zu, ohne Befund |
| `spec/` | Kein Abwärtsverweis, Historie ergänzt, Exitcodes und Fehlercode widerspruchsfrei, ohne Befund |
| Harte Regeln | Keine Suppression, keine gelockerte Schwelle. Kommentare Befunde R-4 bis R-6 |

Nicht geprüft: Verhalten in einem echten Browser, Ausführung auf linux/arm64, `make gates` als Gesamtlauf und
`make core-check`, andere Terminalarten als Pseudoterminals, Last über Fall 6 hinaus. Die Erfüllung der DoD prüft der
Verifier.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 3 |
| LOW | 3 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Fehlende Frist bei abgelehnter Anfrage · Prüfumfang kleiner als zugesagt ·
Aussage widerspricht Verhalten

„Prüfumfang kleiner als zugesagt“ tritt damit im vierten Slice auf und betrifft
`BEO-GES/pruefung-laesst-umwege-offen`.

## Verdikt

**Merge-blockierend:** ja, wegen R-1 bis R-3.

**Übergabe:** Alle Findings gehen an den Implementer. Nach der Behebung folgt ein zweites Review, dann der Verifier.
Die Finding-Klassen gehen in die Slice-Closure §7. Der Report ist ein Lauf-Beleg und ersetzt keine Verifikation gegen
die DoD.
