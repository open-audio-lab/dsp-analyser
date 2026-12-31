# Verifikation: slice-pegel-browsertest — 2026-12-31

**Gegenstand:** `slice-pegel-browsertest`, Commit `36ba05a` auf `main`. Während der Prüfung kam `9d8ca0d` mit den
Behebungen aus dem Review hinzu, dafür gilt nur der Abschnitt „Nachprüfung an `9d8ca0d`“.

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADR · **Modell:** claude-opus-5-6

**Bezug:** [Review-Report](2026-12-31-slice-pegel-browsertest.md),
[LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
[LH-RB-02](../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build),
[ADR-0009](../plan/adr/0009-automatischer-browsertest.md), SPEC-120

**Umgebung:** linux/amd64, Kopie außerhalb des Arbeitsbaums mit 2 GB Speichergrenze, Browser aus dem Original verlinkt.
Das in der Kopie gebaute Full-Programm hat dieselbe Prüfsumme wie das im Repo (`87f12f01…`).

## Ergebnis

Die drei Liefer-Punkte sind erfüllt. Kein Befund widerlegt einen davon. V-1 (MEDIUM) und V-2 (LOW) sollten vor dem
Schließen behoben oder angenommen sein.

| Punkt | Urteil | Beleg |
|---|---|---|
| 1: Browser holen mit SHA-256-Wert | erfüllt | Abschnitt „Holen“ |
| 2: Browsertest in `make gates` nach der Entscheidung | erfüllt | Abschnitt „Festlegungen der ADR“, dazu V-1 zur Breite |
| 3: Verstoß und Umweg je Zusage rot | erfüllt | Abschnitt „Gegenproben“. Alle sechs ausdrücklich genannten Fälle sind rot gesehen |
| Doku-Update | erfüllt | Alle in der DoD genannten Stellen sind in `36ba05a` geändert, gemessene Dauer und Speicher passen zur Sensor-Seite |
| `make gates` | grün | `make -j2 gates` in der Kopie: Exitcode 0 nach 39 s, Spitze 1,2 GB. Der Nachweis im Repo nannte `36ba05a` |

## Holen

| Probe | Ergebnis |
|---|---|
| Echter Abruf des Firefox-Archivs mit geändertem Pin | Ausgang 1, nichts entpackt, kein Rest in der Ablage. Der gemeldete Ist-Wert ist genau die Prüfsumme aus `web.mk` |
| Kleines Archiv mit passender Prüfsumme, `curl` in der Kopie ersetzt | entpackt und unter der Prüfsumme abgelegt |
| Datei mit passender Prüfsumme, aber kein Archiv | Ausgang 2, kein Rest in der Ablage |
| Geänderte Version im Pin von Chromium | `make browser-check` rot: „Pin 161.0.8219.5, Playwright nennt 161.0.8219.4“ |

## Festlegungen der ADR

| Festlegung in [ADR-0009](../plan/adr/0009-automatischer-browsertest.md) | Urteil | Beleg |
|---|---|---|
| Werkzeug `@playwright/test`, nur beim Prüfen | erfüllt | Genau 1.66.1 in `package.json` und Lockfile, `playwright-cli` kommt im Prüfweg nicht vor |
| Browser und Versionen gibt Playwright vor | erfüllt | Vergleich mit `browsers.json` rot bei anderer Version |
| Bezug über eigenes Target, Ablage von Git ignoriert | erfüllt | Abschnitt „Holen“, `.harness/state/` ist ignoriert |
| Herkunft der Prüfsummen | erfüllt | Die Sensor-Seite nennt die Grenze |
| Gebautes Full-Programm am Pseudoterminal | erfüllt | Start über `script`. Änderungen am Go-Code und am Bündel schlagen auf die Fälle durch |
| Netzraum nur mit Loopback, Nachweis vorab | erfüllt | Der Playwright-Prozess hat einen eigenen Netzraum, einzige Schnittstelle `lo`, keine Rechte darin. Offenes Netz: 20 von 20 Fällen rot |
| Sandbox von Chromium eingeschaltet | erfüllt | Die Renderer laufen mit Seccomp-Filter, `--no-sandbox` fehlt |
| Breiten 1280 und 360 | erfüllt | Alle vier Kombinationen laufen. Die Breite selbst hält kein Vergleich, siehe V-1 |
| Tastatur, Rollen, Beschriftungen, Fokus | erfüllt | Die Fälle verwenden weder Klick noch `fill`. Der Knopf wird nur fokussiert, abgesendet wird mit Enter im Feld |
| Unerwartete Meldung und Verstoß gegen die Content Security Policy | erfüllt | Abschnitt „Gegenproben“, Grenzen in V-3 und V-4 |
| Teil von `make gates`, lädt nichts nach, begrenzte Laufzeit | erfüllt | Gate-Lauf, fehlender Browser und nicht endendes Programm |
| Keine Wiederholung, Warten auf Zustände | erfüllt | `retries: 1` in einem Fall wird als Befund gemeldet, feste Wartezeiten kommen nicht vor |
| Abnahme mit unverändertem Firefox bleibt eigene Prüfung | erfüllt | Die Sensor-Seite nennt sie als Grenze |
| Folgepflicht: absichtlicher Fehler je Browser | erfüllt | Abschnitt „Gegenproben“ |

**Fitness Function:** Alle drei Zeilen bestehen jetzt als Target: Fallliste und Browserversion in `make browser-check`,
Prüfsumme in `make browser-fetch`. In der ADR steht weiter „besteht nicht“, sie ist nach `Accepted` unveränderlich.

## Gegenproben

Ausgangsstand grün mit 20 von 20 Fällen in rund 20 s. Jede Änderung einzeln, wenn nicht anders genannt.

| Zusage | Änderung | Ergebnis |
|---|---|---|
| Browser vorhanden | Chromium entfernt | rot, Abhilfe genannt |
| Browserversion | Firefox 162.0 aus einem älteren Bau untergeschoben | rot, „Expected 162.0.1, Received 162.0“ |
| Netz gesperrt | `--net` entfernt | rot, Loopback lässt sich nicht einschalten |
| Netz gesperrt, Umweg | `--net` und das Einschalten von Loopback entfernt | rot, „externes Netz“ in allen Fällen |
| Keine unerwartete Meldung | `console.warn` in der Oberfläche | rot in allen 20 Fällen |
| Beschriftung | `label` durch `span` ersetzt, zusammen mit der Warnung | rot in 16 Fällen, der CSP-Fall fragt sie nicht ab |
| Content Security Policy | Stilattribut in `index.html` | rot in 16 Fällen, siehe V-4 |
| Content Security Policy, Umweg | Kopfzeile im Go-Programm entfernt | rot in beiden Browsern |
| Kein waagerechter Überlauf | Inhalt 500 Pixel breit, zusammen mit dem Stilattribut | rot nur bei 360 Pixeln |
| Jeder Fall läuft überall | `test.skip` nur in Firefox, `test.fixme`, `test.fail`, `test.only`, Breite 360 entfernt, Testdatei ohne Fall | je rot |
| Begrenzte Laufzeit | Programm ignoriert Strg+C, Frist auf 25 s verkürzt | rot nach 31 s, kein Prozess übrig |
| Trennung der Quellen | `node:net` in `src`, `@playwright/test` in einem Fall, Fall im Unterverzeichnis, Typfehler im Browsertest | `make web-check` je rot |

**Eigene Umwege, die grün bleiben:** siehe V-1 und V-3.

**Stabilität:** Die fünf Fälle bestanden viermal wiederholt (80 von 80) und dreimal wiederholt bei auf 2,5 Kerne
begrenzter Rechenzeit (60 von 60).

## Plan gegen Code

| Zeile aus §3 | Urteil |
|---|---|
| `src/adapters/driving/web/ui` | umgesetzt, kein zweites `package.json`. Zusätzlich kam `@types/node` hinzu, siehe V-6 |
| `tools/harness` | umgesetzt, die Textsuche führt je Node-Modul die erlaubten Dateien |
| `vite.config.ts` und `tsconfig.json` | umgesetzt mit einer eigenen `tsconfig.json` unter `browsertest`, `make web-check` prüft beide Verzeichnisse |
| `web.mk`, `Makefile` oder `repo.mk` | umgesetzt in `web.mk` und `repo.mk` |
| Inventar | umgesetzt für `script`, `unshare` und `ip` |
| Testdateien der Startseite | umgesetzt: falscher, richtiger und verbrauchter Code, Neuladen, Programmende, dazu Rollen und CSP |

Die Ausschlüsse aus §1 sind eingehalten.

## Befunde

| ID | Kategorie | Befund | Pfad |
|---|---|---|---|
| V-1 | MEDIUM | Die Breite wird nur mit sich selbst verglichen. Stehen alle Projekte auf 1280 Pixel, bestehen alle 20 Fälle, und der Bericht nennt sie weiter `chromium-360` und `firefox-360`. Dasselbe gilt für `test.use({ viewport })` in einem Fall. SPEC-120 verlangt beide Breiten, „Grenze“ nennt den Umweg nicht (`AGENTS.md` §3.8) | `src/adapters/driving/web/ui/browsertest/umgebung.ts` · `seite.viewportSize()?.width` |
| V-2 | LOW | Das Programm endet, bevor die Seiten geschlossen sind. Lädt Chromium dann noch eine Datei, meldet der Fall `ERR_CONNECTION_REFUSED` und ist ohne Fehler der Oberfläche rot. Ein Fall, der nur die Seite lädt, scheiterte so in 14 von 48 Läufen, nur in Chromium. Die fünf vorhandenen Fälle waren nicht betroffen, neue kurze Fälle können es sein. Betrifft das zweite Risiko aus §6 | `src/adapters/driving/web/ui/browsertest/umgebung.ts` · Reihenfolge von `programm` und `meldungen` |
| V-3 | LOW | Vier Umwege bleiben grün und fehlen in „Grenze“: `test.step.skip`, vorzeitiges `return`, eine Meldung nach dem Ende des Falls (`setTimeout` mit 400 ms, in einem von vier Läufen gemeldet) und ein eigener Browserkontext | `harness/sensors/browser-check.md` · „Grenze“ |
| V-4 | INFO | Der CSP-Fall erwartet jede Meldung mit „Content Security Policy“. Das Stilattribut in `index.html` meldet er deshalb nicht, die übrigen vier Fälle melden es. Die Sensor-Seite verlangt einen Ausdruck, der nur die erwartete Meldung trifft | `src/adapters/driving/web/ui/browsertest/start.pw.ts` · `const verstoss` |
| V-5 | INFO | Ein leeres Browserverzeichnis hält `make browser-fetch` für vorhanden. `make browser-check` ist rot und nennt als Abhilfe wieder `make browser-fetch`, das nichts ändert. Es hilft nur Löschen | `tools/harness/browser.sh` · `if [ -d "$1" ]` |
| V-6 | INFO | `@types/node` steht nicht im Plan. Die Typprüfung von `umgebung.ts` braucht es, ins Bündel gelangt es nicht | `src/adapters/driving/web/ui/package.json` |
| V-7 | INFO | Bei einem ausgelassenen Fall lautet die Meldung „skipped, erwartet war skipped“, bei `test.fail` „failed, erwartet war failed“. Der Grund für Rot ist daraus nicht zu lesen | `tools/harness/browser-ergebnis.mjs` · `erwartet war` |

## Nachprüfung an `9d8ca0d`

Kein vollständiger zweiter Durchgang. Die Tabellen oben gelten für `36ba05a`.

| Probe | Ergebnis |
|---|---|
| `make -j2 gates` | Exitcode 0 nach 36 s |
| Offenes Netz | rot in allen 20 Fällen |
| `console.error` in einem eigenen Kontext | jetzt rot in allen vier Kombinationen |
| SIGTERM an `browser.sh` während des Laufs | Ende nach 2 s, kein Prozess übrig |
| `ip` im Prüfprotokoll | Ist 6.1.0 statt unlesbar |
| V-1, ersetzte Breite in einem Fall | weiter grün |
| V-3 | `test.step.skip` und späte Meldung weiter grün. Vorzeitiges Ende steht jetzt in „Grenze“. Neu gefunden: Ein über `playwright` selbst gestarteter Browser umgeht Version und Meldungen, ebenfalls grün |

V-2, V-4, V-5 und V-7 sind an `9d8ca0d` nicht erneut geprobt, die betroffenen Stellen ändert der Commit nicht.

## Nicht geprüft

- Vollständiger Abruf und Entpacken der echten Archive, für Chromium auch die Prüfsumme des Archivs
- Host, der Netzräume ohne Administratorrechte verbietet, und fehlendes `script`, `unshare` oder `ip`
- Downloadgröße von 340 MB, Strg+C am Terminal, arm64
- Behebung von F-2 des Reviews (Browsertest im Bündel) mit eigener Probe

## Vor dem Schließen zu tun

1. V-1 und V-2 beheben oder annehmen, V-3 in „Grenze“ aufnehmen oder prüfen.
2. Die Behebungen in `9d8ca0d` einem Reviewer vorlegen, der erste Report nennt F-1 bis F-3 blockierend.
3. Ausgänge der drei Risiken setzen, Register fortschreiben, §7 mit Lerneintrag füllen, DoD abhaken, `make gates`.
