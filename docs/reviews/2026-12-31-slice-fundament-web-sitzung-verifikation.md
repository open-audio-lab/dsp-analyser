# Verifikationsbericht: slice-fundament-web-sitzung — 2026-12-31

**Gegenstand:** `slice-fundament-web-sitzung`, Commit `123e17e` auf `main`, Diff `34bf78e..123e17e`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADR · **Modell:** claude-opus-5-6

**Bezug:** [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
[LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz),
[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md),
[ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md),
[ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md), SPEC-017, SPEC-022, SPEC-052, SPEC-067, SPEC-095,
SPEC-117 und SPEC-118, `v7.2.0` · `regelwerk/modul-11-verification.md`

**Umgebung:** Kopien von `123e17e` außerhalb des Arbeitsbaums, linux/amd64, Go 1.27.5. Go lief nur über `make`. Ströme,
Exitcodes und HTTP-Antworten sind mit einem eigenen Skript am gebauten Programm gemessen, am Pseudoterminal und über
rohe TCP-Verbindungen, nicht über die Tests des Slice.

## Ergebnis

Die drei Liefer-Punkte und das Doku-Update sind erfüllt. Die Änderungen aus `d6600b7` und `123e17e` wirken: Nach einer
Anfrage mit Inhalt endet die Verbindung, die Ablehnung kommt sofort. Eine Ausnahme bleibt bei HTTP/1.0 (F-1).

Vier Befunde, keiner widerlegt einen Punkt der DoD. F-2 betrifft zwei Zusagen, die der Code einhält, aber kein Test
absichert. F-1 und F-2 sind klein und vor dem Schließen zu beheben oder zu entscheiden.

## DoD

| Satz | Urteil | Beleg |
|---|---|---|
| `dsp-analyser web` entsteht in Full | erfüllt | V-1. Programme für amd64 und arm64, `help` nennt `web` |
| Bindet nur 127.0.0.1 | erfüllt, Test unvollständig | V-2. Einziger Lauscher ist `127.0.0.1:<Port>`, andere Adressen des Rechners lehnen ab. Zum Test siehe F-2 |
| Gibt nach dem Binden die Adresse aus | erfüllt | V-2, V-6. Bei Bindefehler bleibt stdout leer |
| Core kennt den Befehl nicht | erfüllt | V-1, G-14, G-15 |
| Startcode nur auf Standardfehler und nur an ein interaktives Terminal | erfüllt, Test unvollständig | V-2 bis V-4. Auf stdout steht nur die Adresse. Zum Test siehe F-2 |
| Ohne Terminal Diagnose und Exitcode 2 vor dem Binden | erfüllt | V-4. Kein Aufruf von `bind` oder `listen` im Systemaufruf-Protokoll |
| Bindefehler nennt die Ursache und endet mit Fehler | erfüllt | V-6. Exitcode 1, SPEC-117 und `address already in use` |
| Strg+C beendet Listener und Sitzung | erfüllt | V-5, G-12, G-13 |
| Falscher und wiederholter Code 401, Sitzung bleibt gültig | erfüllt | V-7, G-6, G-7 |
| Von zwei gleichzeitigen Versuchen gelingt genau einer | erfüllt | V-7, 40 gleichzeitig: einmal 200, 39-mal 401. G-8 zeigt, dass das Schloss dafür sorgt |
| `POST /session` ohne oder mit fremdem Origin 403 | erfüllt | V-7, G-4, G-5 |
| Fremder Host oder falscher Port 403, auch außerhalb von `/api` | erfüllt | V-8, G-2, G-3. Von `net/http` vorab beantwortete Anfragen siehe F-3 |
| Fehlendes oder altes Token 401, fremder Origin mit gültigem Token 403 | erfüllt | V-8, G-5, G-9. Ein echtes Token eines anderen Laufs ergibt ebenfalls 401 |
| `GET /api/jobs` liefert mit Token den leeren Stand | erfüllt | V-8. `{"reserved_start":null,"last_job":null,"next_start":1}` |
| `Cache-Control: no-store`, keine CORS-Freigabe | erfüllt | V-8, V-9, G-10. Jede Antwort des Zugangs trägt den Header, CORS-Kopfzeilen gibt es nirgends. Grenze siehe F-3 |
| Code und Token fehlen in URL und Logs | erfüllt | V-11, G-11. Der Startcode steht genau einmal am Terminal, das Token nie. Ein Token in der Adresse gilt nicht |
| `make gates` grün | erfüllt | Exitcode 0 in der Kopie von `123e17e`, 21 s. Der Nachweis im Repo nennt `123e17e` |
| Review durchgeführt, Report liegt vor | teilweise | Zwei Reports, der zweite ohne blockierenden Befund. `d6600b7` und `123e17e` hat kein Reviewer gesehen. Dieser Bericht prüft ihr Verhalten, ersetzt aber kein Review |
| Doku-Update | erfüllt | Beide README-Dateien nennen Befehl, Startcode, fehlende Seite und 404. SPEC-067 nennt 403 bei fehlendem Origin, die Ströme und Exitcode 2 ohne Terminal. Die Aussagen stimmen mit den Messungen überein |
| Closure-Notiz, Register, Ausgang je Risiko | offen, Closure | Planmäßig, Vorschläge unten |
| Drei Paarungen | offen, Welle-Closure | Nach dem Wortlaut der DoD |

## Findings

| ID | Kategorie | Befund | Vorschlag |
|---|---|---|---|
| F-1 | LOW | Eine HTTP/1.0-Anfrage mit `Transfer-Encoding: chunked` und `Connection: keep-alive` hält die Verbindung offen, und ihr Inhalt wird als nächste Anfrage beantwortet: **401, dann 200** (V-10). `net/http` übergeht die Kodierung bei HTTP/1.0 und meldet Länge 0, deshalb greift die Bedingung in `annahme.go` nicht. RFC 9112 §6.1, auf den SPEC-095 verweist, verlangt hier das Schließen. Der neue Kommentar „ein ungelesener Rest gelangt nicht in die nächste Anfrage“ stimmt für diesen Fall nicht. Host, Origin und Sitzung werden auch für die zweite Anfrage geprüft, ohne Token ergibt sie 401. Browser senden HTTP/1.0 nicht | Auch bei Protokoll unter 1.1 schließen. In einer Probe endet die Verbindung dann nach der ersten Antwort, `make full-check` bleibt grün |
| F-2 | LOW | Drei Änderungen lassen die Tests grün. Der Zugang bindet `0.0.0.0` und zeigt weiter `127.0.0.1` an (G-1). Die Terminalprüfung fragt stdin statt stderr, `web 2>datei` schriebe den Startcode dann in die Datei (G-16). Den Meldungen im Betrieb fehlt der Fehlercode aus `d6600b7` (G-17). Der Code hält alle drei Zusagen ein (V-2, V-4, V-12) | Die ersten beiden sichern den Zugang und verdienen einen Test: Verbindung über `127.0.0.2` muss scheitern, `web` mit stdin am Terminal und stderr in einer Pipe muss mit 2 enden. Der dritte ist verzichtbar |
| F-3 | INFO | Eine lesbare Anfrage mit unbekanntem `Expect` und fremdem Host erhält 417 statt 403 und kein `no-store`. SPEC-067 nimmt nur nicht lesbare Anfragen aus. Die Antwort enthält keine Nutzdaten. Der erste Review-Report nennt 417 bereits unter R-4 | Hinnehmen, bei nächster Änderung an SPEC-067 den Satz weiter fassen |
| F-4 | INFO | `TestAustauschAmEnde` wartet in einer Schleife ohne Grenze darauf, dass der Listener schließt. Bleibt er offen, meldet der Lauf nicht den Fehler, sondern hängt. Die Probe wurde nach 100 s abgebrochen, das Zeitlimit von Go liegt bei 10 min (G-13) | Schleife mit einer Frist versehen |

## Plan gegen Code

| Prüfung | Ergebnis |
|---|---|
| Inhalt aus §3 | vollständig, jede Zeile hat ihre Entsprechung im Diff |
| Im Diff, aber nicht in §3 | `src/adapters/driving/cli/web.go` samt Test, die Funktion `Befehle` in `src/bootstrap/core`, `fullprogramm_test.go`, `tools/harness/full-check.sh`, Gate-Index und `.gitignore`. Alle folgen aus dem Liefergegenstand |
| Spezifikation über den Wortlaut der DoD hinaus | Feldnamen von Anfrage und Antwort, Felder von `GET /jobs`, SPEC-117, SPEC-118 und Exitcode 0 bei Strg+C. Sie beschreiben das gemessene Verhalten |
| Ausschlüsse aus §1 | eingehalten. Keine Seite, `/` liefert 404. `GET /api/modules` liefert mit Token 404, `POST /api/jobs` 405 |
| Trigger aus §4 | Start erfüllt, `slice-fundament-core` liegt in `done/`. Keine Rückführung ausgelöst, `go.mod` ist unverändert |

## Spezifikation und ADR

| Vorgabe | Ergebnis |
|---|---|
| SPEC-067, Start und Zugriff | eingehalten für den Umfang des Slice. Statische Ansicht, Pflichtressourcen, Content Security Policy und Token im Tab gehören zur Seite |
| SPEC-067, Serverende | eingehalten. Exitcode 0, auch bei hängender Anfrage nach höchstens 2 s |
| SPEC-022 | eingehalten. Core und Full weisen ihre Variante aus, ein weiteres Argument hinter `web` endet mit 2 |
| SPEC-052 | eingehalten. 0, 1 und 2 wie in der Tabelle. Ausnahme ist die beim Start geschlossene Ausgabe, siehe „Bekannte Grenze“ |
| SPEC-117 | eingehalten beim Bindefehler und bei Störungen im Betrieb. Den Abbruch des Listeners im Betrieb habe ich nicht ausgelöst |
| SPEC-118 | eingehalten. Bau für beide Architekturen, Tests aller fünf erreichten Pakete |
| [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse) | Teil „Start und Zugang“ gezeigt. Die übrigen Akzeptanzkriterien brauchen Seite und Aufträge |
| [LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz) | eingehalten. Ein Lauscher nur nach ausdrücklichem Start, keine Zugangsdaten in Meldungen, Größen und Fristen begrenzt |
| [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) | eingehalten. `make arch-check` grün, beide Adapter tragen den Hinweis zur API, das Startprogramm enthält keine Fachlogik |
| [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) | eingehalten. Full verwendet die Befehle von Core, jedes Startprogramm importiert genau seine Verdrahtung. Für Full prüft das kein Test, die Fitness Function der ADR verlangt es nur für Core |
| [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) | Core erreicht den Web-Adapter nicht (G-15). `nosniff` ist gesetzt. Alles Weitere entsteht mit der ersten eingebetteten Datei |

## Messungen am gebauten Programm

| Nr. | Prüfung | Ergebnis |
|---|---|---|
| V-1 | `web` und `help` in beiden Varianten, `file`, Bau in zweitem Verzeichnis | Core: 2 mit `unbekannter Befehl "web"`, Hilfe ohne `web`. Full statisch gelinkt, SHA-256 je Architektur in beiden Verzeichnissen gleich |
| V-2 | Start am Terminal, `ss`, Zugriff über 127.0.0.2 und zwei Netzadressen | stdout nur `http://127.0.0.1:<Port>/`, stderr Startcode und Hinweis. Ein Lauscher auf 127.0.0.1, sonst Verbindung abgelehnt |
| V-3 | stdout voll, abgebrochene Pipe | je 1 mit SPEC-015, kein Startcode |
| V-4 | stderr als Pipe, `/dev/null`, Datei, geschlossen. Dazu Datei bei stdin und stdout am Terminal | je 2, stdout leer, bei Pipe und Datei Diagnose mit SPEC-011. In den ersten drei Fällen zusätzlich null Aufrufe von `bind` und `listen` gezeigt |
| V-5 | Strg+C ohne Last, mit hängender Anfrage, zweimal. SIGTERM | je 0, nach 0,0 s, 2,0 s, 2,0 s und 0,0 s. Offene Verbindung getrennt, Adresse danach nicht erreichbar |
| V-6 | Netznamensraum mit einem einzigen, belegten Port | 1 mit SPEC-117 und Ursache, stdout leer |
| V-7 | Codeaustausch: falsch, wiederholt, ohne und mit fremdem Origin, fremder Host, 40 gleichzeitig | 401, 401, 403, 403, 403, einmal 200. Die Sitzung bleibt nach den Fehlversuchen gültig |
| V-8 | 23 Anfragen zu Host, Port, Origin, Token, Methode und Pfad, darunter `CONNECT`, `TRACE`, absolute Adresse, `/x/../api/jobs`, `/API/jobs`, HTTP/2-Vorspann | Status wie in SPEC-067, kein Weg an den Prüfungen vorbei |
| V-9 | Wiederverwendung: 22 Abläufe, meist eine Anfrage, deren Inhalt selbst eine gültige Anfrage ist, und dahinter eine echte. Mit Länge, in Stücken, mit defektem Stück und Nachsatz, über der Größengrenze, mit `Expect`, `HEAD`, verzögertem Inhalt | Nach jeder Anfrage mit Inhalt genau eine Antwort mit `Connection: close`, dann Verbindungsende. Zwei Anfragen ohne Inhalt teilen sich die Verbindung weiter. Ausnahme in V-10 |
| V-10 | HTTP/1.0 mit `Transfer-Encoding` und `keep-alive` | 401, 200 auf derselben Verbindung (F-1). Ohne `keep-alive` nur 401 |
| V-11 | Startcode und Token in Adresse, defekter Adresse, Anfragezeile, Host und Kopfzeile, TLS-Anfang | Weder Antworten noch Terminal geben sie wieder |
| V-12 | 60 unfertige Anfragen bei 40 Dateinummern | Meldungen `SPEC-117 LISTEN_FAILED: http: Accept error: …`, reguläre Antwort nach 5,3 s, Strg+C endet mit 0 |
| V-13 | `curl` mit 20 MiB Inhalt an `/api/jobs` und `/session`, mit und ohne `Expect`, je zehnmal | immer 401 beim Client angekommen, das Schließen verschluckt die Antwort nicht |

**Bekannte Grenze:** Ist stdout beim Start geschlossen, läuft `web` weiter und zeigt nur den Startcode, die Adresse geht
verloren. Die Beobachtung `BEO-GES/geschlossene-ausgabe-meldet-erfolg` beschreibt das bereits. Bei der Closure kann
dieser Slice dort als Beleg dazukommen.

## Gegenproben

Je Zeile eine eigene Kopie mit genau diesem Verstoß. „Rot“ heißt: Der genannte Test scheitert mit der passenden Meldung.

| Nr. | Verstoß | Ergebnis |
|---|---|---|
| G-1 | Bindet `0.0.0.0` und zeigt es an. Dann dasselbe mit angezeigtem `127.0.0.1` | rot in `TestCodeaustausch`, danach **grün** in beiden Targets (F-2) |
| G-2 | Host ungeprüft, nur Port ungeprüft | je rot in `TestSchutzDerRouten`, 200 statt 403 |
| G-3 | Prüfung der Herkunft nur unter `/api` | rot in `TestSchutzDerRouten` |
| G-4 | Schreibend ohne Origin erlaubt | rot, `POST /session mit Origin ohne: Soll 403, Ist 200` |
| G-5 | Origin ungeprüft | rot in `TestSchutzDerRouten` |
| G-6 | Code bleibt nach dem Austausch gültig | rot in `TestCodeaustausch` und `TestGleichzeitigerAustausch` |
| G-7 | Falscher Code beendet die Sitzung | rot, `Sitzung nach falsch: Soll 200, Ist 401` |
| G-8 | Schloss beim Austausch entfernt. Dann mit 20 ms Pause vor dem Verbrauch. Dann Pause mit Schloss | grün wie im Test benannt, rot mit 16-mal 200, grün. Das Schloss trägt die Zusage |
| G-9 | Sitzung unter `/api` ungeprüft | rot in `TestCodeaustausch` und `TestSchutzDerRouten` |
| G-10 | `no-store` entfernt, CORS-Freigabe ergänzt | je rot in `pruefeKopf` |
| G-11 | Token auf Standardfehler geschrieben | rot in `TestFullProgramm`, also in `make test`. `make full-check` bleibt grün |
| G-12 | Strg+C unbehandelt, Sitzung endet nicht | rot in `TestFullProgramm`, rot in `TestAustauschAmEnde` |
| G-13 | Listener bleibt nach dem Ende offen | kein Ergebnis, der Lauf hängt (F-4) |
| G-14 | Core bietet `web` an | rot in `TestCoreProgramm` |
| G-15 | Core importiert den Web-Adapter | rot in `TestCoreUmfang`, `steht nicht in der Erlaubnisliste` |
| G-16 | Terminal ungeprüft, immer erkannt, `/dev/null` gilt als Terminal, stdin statt stderr geprüft | dreimal rot in `TestWebBefehl` (dort durch Absturz, weil der Zugang doch startet) und `TestFullOhneTerminal`, der letzte Fall **grün** (F-2) |
| G-17 | Fehlercode der Betriebsmeldungen entfernt | **grün** (F-2) |
| G-18 | Verbindung bleibt nach Inhalt offen, dann Schließen nur bei bekannter oder nur bei unbekannter Länge | je rot in `TestAblehnungOhneInhalt`, Antwort erst nach 5 s |
| G-19 | Vollduplex statt Schließen, der Stand vor `d6600b7` | rot in `TestInhaltBeendetVerbindung`, `Verbindung bleibt offen` |
| G-20 | Startcode auf stdout, Exitcode 1 ohne Terminal, Exitcode 2 bei Bindefehler, falsche Startnummer | je rot in `TestWebBefehl` und `TestLeererStand` |

G-18 und G-19 belegen, dass die beiden noch nicht begutachteten Commits von Tests gehalten werden. Die Befunde S-1 und
S-3 des zweiten Review-Reports sind damit behoben, S-2 ebenfalls, aber ohne Test.

## Risiken aus §6

| Nr. | Risiko | Vorschlag für den Ausgang | Beleg |
|---|---|---|---|
| 1 | Zugang ohne Seite nur mit Tests und HTTP-Werkzeug zu zeigen | eingetreten, tragbar | Alle Punkte ließen sich so prüfen. Das Verhalten im Browser zeigt erst `slice-fundament-startseite` |
| 2 | Terminalerkennung je Zielplattform verschieden | weiter offen für arm64 | Auf amd64 richtig in V-2 und V-4. Für arm64 ist nur der Bau gezeigt |

## Nicht geprüft

- Start und Tests auf arm64, Verhalten in einem echten Browser
- Abbruch des Listeners im Betrieb und Absturz eines Handlers
- Güte des Zufalls über die Quelle `crypto/rand` hinaus, die Tests dazu hat der zweite Review-Lauf geprüft
- Zugriff von einem zweiten Rechner, gezeigt ist nur die Ablehnung über zwei eigene Netzadressen
- `make gates` im Repo selbst, der Nachweis dort nennt `123e17e`

## Vor dem Schließen zu tun

1. F-1 und F-2 beheben oder begründet hinnehmen, zu F-3 und F-4 Stellung nehmen.
2. `d6600b7`, `123e17e` und die Korrekturen durch einen Reviewer ansehen lassen.
3. Diesen Bericht committen, Ausgänge der Risiken setzen, Register fortschreiben.
4. §7 mit Lerneintrag füllen, DoD-Punkte abhaken, `make gates` auf `main`, dann der reine Move nach `done/`.
