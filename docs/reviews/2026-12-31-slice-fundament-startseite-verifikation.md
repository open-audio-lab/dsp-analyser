# Verifikation: slice-fundament-startseite — 2026-12-31

**Gegenstand:** `slice-fundament-startseite`, Commit `3082905` auf `main`, Umsetzung `81a827b..3082905`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADR · **Modell:** claude-opus-5-6

**Bezug:** [zweiter Review-Report](2026-12-31-slice-fundament-startseite-r2.md),
[Browserlauf](2026-12-31-slice-fundament-startseite-browserlauf.md),
[LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
[LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz),
[LH-RB-03](../../spec/lastenheft.md#lh-rb-03--lokale-verarbeitung),
[ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md), [ADR-0008](../plan/adr/0008-pnpm-als-paketmanager.md),
SPEC-067, SPEC-068 und SPEC-117

**Umgebung:** linux/amd64, zwei Kopien außerhalb des Arbeitsbaums, eine davon ohne `node_modules`. Das dort gebaute
Full-Programm hat dieselbe Prüfsumme wie das Programm des Browserlaufs (`475ebf65…`). Das Protokoll gilt also für den
geprüften Stand.

## Ergebnis

Die drei Liefer-Punkte und das Doku-Update sind erfüllt. U-1 bis U-3 sind behoben. Vier Hinweise (INFO) bleiben, keiner
verhindert den Abschluss.

| Punkt | Urteil | Beleg |
|---|---|---|
| 1: Ansicht „Sitzung öffnen“ | erfüllt | Tabelle „Ansicht“ |
| 2: Einbettung | erfüllt | Tabellen „Gegenproben“ und „Gebautes Programm“ |
| 3: Browserlauf | erfüllt | Abschnitt „Browserlauf“ |
| Doku-Update | erfüllt | Beide README-Dateien beschreiben Start, Entsperren und Bau ohne Node wie gemessen. `harness/README.md` §Sensors nennt die eingebetteten Dateien bei `make test`, die Sensor-Seite ihre Regeln und Grenzen. Keine Stelle außerhalb der Reports sagt noch, dass die Seite fehlt |
| `make gates` | grün | Exitcode 0 in der Kopie nach 31 s. Der Nachweis im Repo nennt `3082905` |
| Review | erfüllt | Zwei Reports, ohne blockierenden Befund. `9934575` hat kein Reviewer gesehen, die Änderungen sind hier geprüft |

## Ansicht

Jede Zusage ist in Chromium und Firefox bei beiden Breiten beobachtet. Die Gegenprobe ändert die Quelle, danach endet
`make web-check` mit 2 und der zuständige Test ist rot.

| Zusage | Beobachtet | Gegenprobe rot |
|---|---|---|
| Beschriftetes Feld, Herkunft des Codes, Aktion | Beschriftung „Startcode“, Fokus im Feld, Hinweis auf das Terminal | Beschriftung gelöst, Startfokus entfernt |
| Einfügen und Absenden mit Enter | Strg+V, Enter, „Sitzung geöffnet“ | Knopf sendet nicht mehr |
| Code verschwindet nach dem Austausch | Weder in Adresse noch in Seite | nicht geprobt |
| Falscher Code: Fokus und Korrekturmeldung | Meldung am Feld, Fokus im Feld | Fokus nach der Meldung entfernt |
| Nach dem Neuladen entsperrt | „Sitzung aktiv“, kein Codefeld. Das Token steht nur im Tabspeicher, nicht in `localStorage` oder Cookies | Token nicht gemerkt, nicht gelesen, in `localStorage` |
| Ungültiges Token: Neustart genannt | Hinweis mit Strg+C, Befehl und neuer Adresse, Feld mit Fokus, Token entfernt | Hinweis entfernt, Token behalten |
| Kopfzeile mit lokalem Betrieb und Sitzungsstatus (SPEC-068) | „Lokaler Betrieb · Keine Sitzung“ und „Sitzung aktiv“ | nicht geprobt, siehe Report r2 |

Der Weg zur Ansicht „Einrichten“ nach SPEC-068 fehlt. Der Plan schließt ihn aus und die Seite sagt es.

## Einbettung

### Gegenproben

Der unveränderte Stand ergibt 0. Jede Änderung einzeln ergibt `make test` 2. `make test` gehört zu `make gates`.

| Regel aus [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) | Änderung | Roter Test |
|---|---|---|
| Keine fremde Adresse, nichts Ausführbares im HTML | Fremdes Skript, Skript im Text, Stil im Text, Ereignisattribut | `TestInhaltDesBuendels` |
| Keine fremde Adresse im CSS | `url(https://…)`, `@import` | `TestInhaltDesBuendels` |
| SVG, über die ADR hinaus | Skript im Symbol | `TestInhaltDesBuendels` |
| Lizenzhinweis von Svelte | Name im Hinweis entfernt | `TestLizenzhinweis` |
| Inhaltstyp, `nosniff`, Content Security Policy | Falscher Typ, `nosniff` entfernt, Richtlinie entfernt, `'unsafe-inline'` ergänzt | `TestAuslieferung` |
| Kein Start ohne Pflichtdatei | Prüfung entfernt, von der Startseite genannte Dateien nicht mehr Pflicht | `TestPflichtdateien` |
| Schutz der Dateien | Dateien vor der Prüfung des Hosts ausgeliefert, schreibende Methode erlaubt | `TestSchutzDerRouten` |
| Bindung | `0.0.0.0` statt `127.0.0.1` | `TestNurEineAdresse` |

`svelte-check`, Vitest, Textsuche und Bau mit Vergleich liefen im Gate-Lauf grün. Ihre Gegenproben stehen im
[Bericht zu den Web-Werkzeugen](2026-12-31-slice-fundament-web-werkzeuge-verifikation.md), Werkzeuge und Pakete sind
seither unverändert.

### Gebautes Programm

| Probe | Ergebnis |
|---|---|
| Alle fünf Dateien mit GET und HEAD | 200, Inhalt gleich dem Bündel, erwarteter Inhaltstyp, `nosniff`, `no-store`, Content Security Policy wie in [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) |
| Jede Datei mit fremdem Host, `localhost`, fremdem Origin, POST ohne Origin | je 403, POST mit eigenem Origin 405 |
| `/assets/`, `/dist/index.html`, `/../web.go`, `/%2e%2e/web.go` | je 404 |
| Programm ohne `index.html`, ohne `lizenzen.txt`, ohne CSS, mit leerem Skript, ohne Symbol | je Exitcode 1 mit `SPEC-117 LISTEN_FAILED` und Namen der Datei, stdout leer, kein Startcode, kein Aufruf von `bind` oder `listen` |
| `make full-check` ohne Node, pnpm und `node_modules` | 0, beide Programme mit denselben Prüfsummen wie mit Node. `make web-check` endet dort mit 2 |

## Browserlauf

**Skript geprüft:** Die Schritte belegen, was das Protokoll sagt. Eingaben in die Seite sind Tastenereignisse, die
Browser laufen im Netzraum ohne Außenverbindung. Nur das Codefeld in Schritt 8 prüft das Skript nicht ausdrücklich, ich
habe es nachgemessen.

**Wiederholt:** Chromium 159.0.8154.107 und Firefox 162.0.1, je 43 von 43 Prüfungen. Versionen und Ergebnis jedes
Schritts sind gleich dem Lauf des Implementers.

**Ergänzt:** Ein eigener Lauf prüft Fälle, die das Protokoll nicht nennt oder als offen führt, je Browser 33 von 33.

| Fall | Ergebnis in beiden Browsern und Breiten |
|---|---|
| Geladene Ressourcen | Skript, Stil und Symbol, alle von der eigenen Adresse |
| „Erneut verbinden“ nach einer unterbrochenen Abfrage | Fokus auf der Überschrift, Tab, Enter, danach „Sitzung aktiv“. Die Unterbrechung ist im Browser nachgestellt |
| Waagerechter Überlauf bei Meldung, gestörter Verbindung, abgelaufenem Zugang und beendetem Programm | keiner |
| Konsole in den Abschnitten, deren Meldungen das Skript verwirft | Keine Meldung zur Content Security Policy. Chromium vermerkt 401 und die abgelehnte Verbindung |

## Behebung von U-1 bis U-3

| ID | Urteil | Beleg |
|---|---|---|
| U-1 | behoben | Frist 999 999 999 ms, 15 s, ohne Frist und Abbruch als andere Antwort gewertet: `make web-check` je 2. Bei angehaltenem Programm erscheint die Meldung in beiden Browsern nach 10,1 bis 10,2 s, nach 7 s noch nicht |
| U-2 | behoben | Der Kommentar sagt nur noch, dass sich die Seite ändert. In beiden Browsern wird die Meldung beim zweiten leeren Absenden leer und dann neu gesetzt. Ohne Leeren und ohne Warten ist `make web-check` je 2. Eine Ansage im Screenreader behauptet der Text nicht mehr |
| U-3 | behoben | Programm angehalten, Code gesendet, Frist abgewartet: Die Meldung nennt den möglichen Verbrauch und den Neustart. Nach dem Fortsetzen wird derselbe Code abgelehnt, wie angekündigt. Ohne den Zusatz ist `make web-check` 2 |

## Plan gegen Code

Alle fünf Zeilen aus §3 sind umgesetzt, die drei Ausschlüsse aus §1 eingehalten. Die Pakete der Oberfläche, das
Lint-Profil und die Prüfwerkzeuge sind unverändert, keine Suppression ist hinzugekommen. Zu den Abweichungen siehe F-3.

## Befunde

| ID | Kategorie | Befund | Pfad |
|---|---|---|---|
| F-1 | INFO | Fehlt Node, aber ein pnpm, das Node braucht, liegt im Pfad, endet `make full-check` mit 2: `pin-check: BEFUND pnpm`, Ist `unlesbar`. Fehlen beide, gelingt der Bau. Die README-Dateien nennen diesen Fall nicht. Er betrifft nur die Prüfung der Umgebung, nicht den Bau | `README.de.md` · „Node und pnpm dürfen dafür fehlen“ |
| F-2 | INFO | Der Zusatz aus U-3 sagt zu viel: Auch ein Tippfehler wird nach der Frist abgelehnt, ohne dass der Code verbraucht ist. Die Meldung zur Ablehnung nennt dann beide Möglichkeiten | `src/adapters/driving/web/ui/src/SitzungOeffnen.svelte` · „Wird der Startcode danach abgelehnt, ist er verbraucht“ |
| F-3 | INFO | Der Slice ändert SPEC-067 und SPEC-117. Der Plan führt `spec/specification.md` in §3 nicht und SPEC-117 nicht unter den berührten Stellen. Die Änderung folgt aus T-11 des ersten Reviews und passt zum Programm | Plan §3 und „Berührte Spec-Stellen“ |
| F-4 | INFO | Das Protokoll nennt für Chromium nur die Meldung zu Status 401. Nach dem Ende des Programms steht dort auch die abgelehnte Verbindung. Das Skript verwirft diese Meldungen, ohne sie zu bewerten | [Browserlauf](2026-12-31-slice-fundament-startseite-browserlauf.md) · „Konsole“ |

## Nicht geprüft

- Sichtbares Fenster, Start über das Startprogramm der Snaps, Screenreader, Vergrößerung und Breiten unter 360 Pixeln
- Gesperrter Tabspeicher im echten Browser, dafür besteht nur ein Komponententest
- Altes Token gegen ein neu gestartetes Programm auf demselben Port, nachgestellt ist es über den Tabspeicher
- Start des Programms auf linux/arm64
- Prüfsummen und Inhalt der installierten Pakete

**Zwischenfall:** Eine Probe zu fehlenden Pflichtdateien lief durch einen Fehler in meinem Skript zuerst im Repo statt
in der Kopie. Sie hat Dateien unter `dist` gelöscht und aus Git zurückgeholt und das ignorierte Verzeichnis `bin/`
entfernt. `dist` ist danach gleich der Kopie, `git status` war sauber. `bin/` stammt jetzt aus der Kopie von
`3082905`. Für Full auf amd64 ist die Prüfsumme gleich wie vorher, für die drei anderen Programme lag kein
Vergleichswert vor. Die Ergebnisse oben stammen aus der Wiederholung in der Kopie.

## Vor dem Schließen zu tun

1. Diesen Bericht committen, F-1 bis F-4 annehmen oder beheben.
2. Ausgänge der drei Risiken setzen, Register fortschreiben, §7 mit Lerneintrag füllen.
3. DoD-Punkte abhaken, `make gates` auf `main`, dann der reine Move nach `done/`.
