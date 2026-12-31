# Nachverifikation: slice-fundament-web-sitzung — 2026-12-31

**Gegenstand:** `slice-fundament-web-sitzung`, Commit `a33742c` auf `main`, Diff `123e17e..a33742c`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADR · **Modell:** claude-opus-5-6

**Bezug:** [erster Bericht](2026-12-31-slice-fundament-web-sitzung-verifikation.md),
[LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
[LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz),
[ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md), SPEC-022, SPEC-052, SPEC-067, SPEC-095 und SPEC-117

**Umgebung:** wie im ersten Bericht, neue Kopie von `a33742c`. Ströme, Exitcodes und HTTP-Antworten sind wieder am
gebauten Programm gemessen, am Pseudoterminal und über rohe TCP-Verbindungen.

## Ergebnis

F-1, F-2 und F-4 sind behoben, F-3 ist angenommen. Die drei Liefer-Punkte und das Doku-Update sind weiter erfüllt. Neue
Befunde gibt es nicht. Aus Sicht der Verifikation stehen nur noch die Closure-Punkte aus.

## Befunde des ersten Berichts

| ID | Status | Beleg |
|---|---|---|
| F-1 | behoben | Neun Formen unter HTTP/1.0, sieben davon mit `Transfer-Encoding`, dahinter je eine Anfrage mit gültigem Token: je genau eine Antwort mit `Connection: close`, dann Verbindungsende. Vorher 401, 200. Ohne den neuen Teil der Bedingung wird `TestInhaltBeendetVerbindung` rot, `HTTP/1.0: Verbindung bleibt offen` |
| F-2, Bindung | behoben | Bindet der Zugang `0.0.0.0` und zeigt `127.0.0.1` an, wird `TestNurEineAdresse` rot, `Zugang antwortet auch auf 127.0.0.2`. Vorher grün |
| F-2, Terminal | behoben | Fragt die Prüfung stdin statt stderr, wird `TestFullOhneTerminal` rot, für Pipe und `/dev/null`. Vorher grün |
| F-2, Fehlercode | behoben | Ohne `SPEC-117 LISTEN_FAILED` in den Betriebsmeldungen wird `TestBetriebsmeldung` rot und zeigt die Meldung ohne Code. Vorher grün |
| F-3 | angenommen | Entscheidung liegt vor, Verhalten unverändert |
| F-4 | behoben | Bleibt der Listener offen, endet `make full-check` nach 17 s rot, `TestAustauschAmEnde` meldet `Listener bleibt offen`. Vorher hing der Lauf |

T-1 aus dem dritten Review-Report ist ebenfalls behoben: Scheitert das Binden, meldet `TestBetriebsmeldung` sofort
`Zugang endet vor der Bereitschaft` mit der Ursache. Die übrigen Tests warten dann je 10 s. Ein ganzer Lauf mit diesem
Fehler war nach 80 s noch nicht fertig, ich habe ihn abgebrochen. Die Wartezeit ist je Test begrenzt.

## Liefer-Punkte und Doku

| Punkt | Urteil | Beleg |
|---|---|---|
| 1: Befehl, Bindung, Ströme, Ende | erfüllt | Einziger Lauscher ist `127.0.0.1:<Port>`. stdout trägt nur die Adresse, stderr den Startcode. Mit stderr als Pipe, `/dev/null` oder Datei bei stdin am Terminal: 2, ohne Aufruf von `bind` oder `listen`. Belegter Port: 1 mit SPEC-117 und Ursache. Strg+C: 0, bei hängenden Anfragen nach 2 s. Core meldet `unbekannter Befehl "web"` mit 2 |
| 2: Codeaustausch | erfüllt | Falscher und wiederholter Code 401, die Sitzung gilt weiter. 40 gleichzeitige Versuche: einmal 200, 39-mal 401. Ohne Origin, mit fremdem Origin und fremdem Host 403 |
| 3: Schutz der Routen | erfüllt | Zehn Anfragen zu Host, Port, Origin und Token mit dem Status nach SPEC-067, auch an `/`. Leerer Stand wie beschrieben, überall `no-store`, keine CORS-Kopfzeile. Der Startcode steht einmal am Terminal, das Token nie |
| Doku-Update | erfüllt | README-Dateien und Spezifikation sind seit `123e17e` unverändert, ihre Aussagen stimmen mit den neuen Messungen überein |
| `make gates` | grün | Exitcode 0 in der Kopie. Der Nachweis im Repo nennt `a33742c` |
| Review | erfüllt | Der dritte Report deckt `d6600b7` bis `7712402` ab, ohne blockierenden Befund. `a33742c` ergänzt danach nur den Test zu T-1 und den Report |

**Verbindungen unter HTTP/1.1:** Mit Länge, in Stücken und mit defektem Nachsatz endet die Verbindung weiter nach einer
Antwort. Zwei Anfragen ohne Inhalt teilen sie sich weiter. Gilt die Bedingung nur noch für HTTP/1.0, wird
`TestAblehnungOhneInhalt` rot. Beide Teile der Bedingung sind damit durch Tests gehalten.

## Nicht geprüft

- Die Punkte des ersten Berichts gelten weiter: arm64, echter Browser, Abbruch des Listeners im Betrieb, Absturz eines
  Handlers und Zugriff von einem zweiten Rechner.
- Die Gegenproben des ersten Berichts zu unverändertem Code habe ich nicht wiederholt.
- Aussagen des dritten Review-Reports zu Last und Race-Detektor sind nicht nachgemessen.

## Vor dem Schließen zu tun

1. Diesen Bericht committen, Ausgänge der Risiken setzen, Register fortschreiben.
2. §7 mit Lerneintrag füllen, DoD-Punkte abhaken, `make gates` auf `main`, dann der reine Move nach `done/`.
