# Verifikation: slice-pegel-start-ohne-code — 2027-01-02

**Gegenstand:** `slice-pegel-start-ohne-code`, Commits `027c5da` und `1abd3df` auf `main`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Lastenheft und Spezifikation · **Modell:** claude-opus-5-6

**Bezug:** [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
[LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz),
[ADR-0009](../plan/adr/0009-automatischer-browsertest.md),
[SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
[SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui)

**Umgebung:** linux/amd64, Kopie außerhalb des Arbeitsbaums, begrenzter Speicher, Werkzeuge nur über `make`. Eigene
Browserfälle bedienen das gebaute Full-Programm in Chromium und Firefox bei 1280 und 360 CSS-Pixeln ohne externes Netz.
Für sie und die Mutationen im Browser liefen die Go-Tests in der Kopie nicht erneut. Der Review-Report wurde nicht
gelesen.

## Ergebnis

Die drei Liefer-Punkte sind bestätigt. Kein Befund steht dem Schließen entgegen.

| Punkt | Urteil |
|---|---|
| 1: Kommandozeile | bestätigt, Hinweis V-3 |
| 2: Zugang | bestätigt, Hinweise V-2 und V-3 |
| 3: Browsertest | bestätigt |
| `make gates` | grün nach Nachweis: nennt `1abd3df`, Inhaltshash vor diesem Report nachgerechnet und gleich |
| Doku-Update | erfüllt bis auf den Kopf des Lastenhefts (V-1) |
| Review, Closure-Notiz, Register, Risiken, Paarungen | offen, stehen noch aus |

**Angaben des Implementers:** 95 Komponententests und 60 Browserläufe wiederholt, alle grün. `make full-check` ist
grün. Das neu gebaute Bündel ist Datei für Datei gleich dem eingecheckten.

## Selbst beobachtet

**Liefer-Punkt 1: Kommandozeile**

| Aufruf | Exitcode | stdout | stderr |
|---|---|---|---|
| `web` am Terminal | 0 nach Strg+C | Adresse | `Startcode: …`, „Beenden mit Strg+C“ |
| `web` ohne Terminal | 2 | leer | „web braucht Standardfehler an einem interaktiven Terminal“ |
| `web --ohne-startcode` am Terminal | 0 nach Strg+C | Adresse | Hinweis, „Beenden mit Strg+C“ |
| `web --ohne-startcode` ohne Terminal | 0 nach SIGINT | Adresse | Hinweis, „Beenden mit Strg+C“ |
| `web --ohne-startcode` mit vollem stdout | 1 | – | `SPEC-015 OUTPUT_FAILED` |

- **Hinweis:** „Ohne Startcode: Jedes Programm und jeder Nutzer auf diesem Rechner kann Aufträge starten und Ergebnisse
  lesen.“ Das entspricht dem Lastenheft.
- **Abgelehnt mit Exitcode 2, leerem stdout und Nennung des Arguments:** Option doppelt, `=true`, `=`, `=1`, andere
  Großschreibung, ein Strich, kein Strich, Unterstrich, fehlender letzter Buchstabe, Leerzeichen am Ende, weiteres
  Argument davor oder danach, leeres Argument, `--`, `--help`, `--port 1`. Drei davon auch am Terminal geprüft.
- `--ohne-startcode` vor oder ohne `web` ist ein unbekannter Befehl, Exitcode 2. `help` nennt die Option.

**Liefer-Punkt 2: Zugang**

- **Auskunft:** `GET /session` liefert `true` mit und `false` ohne Code. HEAD ergibt 200, PUT und DELETE ergeben 405.
- **Mit Code unverändert:** leerer Code 401, richtiger Code 200, derselbe Code erneut 401.
- **Ohne Code:** Leerer und beliebiger Code liefern dasselbe Token mit 26 Zeichen. Die API verlangt es weiter, ohne oder
  mit falschem Token gilt 401.
- **Fremder Host und fremde Herkunft:** 403 für `example.org`, `localhost`, fehlenden und falschen Port, `https` und
  `null`, jeweils beim Öffnen, bei der Auskunft und beim Lesen und Starten von Aufträgen, auch mit gültigem Token. Ohne
  Origin sind nur lesende Aufrufe möglich. Keine Ablehnung enthält das Token.
- **Andere Geräte:** Das Programm bindet nur an 127.0.0.1. Über die eigene Netzadresse kommt keine Verbindung zustande.
- **Fremde Webseite im Browser:** Eine Seite auf einem anderen lokalen Port kann weder Auskunft noch Token noch Aufträge
  lesen. Formular und Einbettung scheitern ebenfalls.
- **Messung ohne Code:** Die Referenzdatei lässt sich nach dem Öffnen der Adresse sofort wählen und messen. Die Tabelle
  zeigt sechs Zeilen, RMS und RMS-Pegel stimmen mit dem Soll überein. Nach dem Neuladen steht sie wieder da.
- **Mehrere Tabs:** Ein zweiter Tab zeigt das Ergebnis des ersten und misst danach eine eigene Datei, der erste bleibt
  aktiv. Fünf gleichzeitig geöffnete und neu geladene Tabs sind alle aktiv.
- **Ende:** Nach Strg+C meldet ein offener Tab beim nächsten Start „Keine Antwort vom Programm“.

**Liefer-Punkt 3: Browsertest.** Der Fall „öffnet ohne Startcode sofort, in jedem Tab“ lief in allen vier Kombinationen.
`umgebung.ts` prüft in jedem Fall, ob am Terminal der Code oder der Hinweis steht.

**Mutationen.** Je eine Änderung in der Kopie. Ohne Änderung sind alle Läufe grün.

| Änderung | Go-Tests | Komponententests | Browsertest |
|---|---|---|---|
| Option doppelt zulässig | rot | – | – |
| Weiteres Argument nach der Option zulässig | rot | – | – |
| Auch `-ohne-startcode` zulässig | **grün** (V-3) | – | – |
| Abgekürzte Option zulässig | **grün** (V-3) | – | – |
| Hinweis entfällt | rot | – | rot |
| Hinweis nennt die anderen Nutzer nicht | rot | – | – |
| Terminal auch mit der Option nötig | rot | – | – |
| Terminal ohne die Option nicht mehr nötig | rot | – | – |
| Option nicht verdrahtet | rot | – | rot |
| Immer ohne Code | rot | – | rot |
| Jeder Tab erhält ein neues Token | rot | – | rot |
| Festes statt zufälliges Token | **grün** (V-3) | – | – |
| Host und Herkunft beim Öffnen ungeprüft | rot | – | – |
| API ohne Token erreichbar | rot | – | – |
| Auskunft nennt immer einen Code | rot | – | – |
| DELETE öffnet die Sitzung | rot | – | – |
| Öffnen nach Serverende meldet Erfolg mit leerem Token | **grün**, leeres Token gilt nirgends | – | – |
| Formular erscheint trotzdem | – | rot | rot |
| Unlesbare Auskunft gilt als „kein Code“ | – | rot | – |
| Störung zeigt das Formular | – | rot | – |
| Seite fragt nie nach dem Code | – | rot | – |
| Gemerktes Token wird nicht verwendet | – | rot | – |
| Token wird nicht gemerkt | – | rot | – |
| Erneutes Verbinden bleibt gesperrt | – | rot | – |
| Zwei Verbindungsversuche zugleich | – | rot | – |
| Sperre behält das Token im Speicher der Seite | – | **grün**, ohne sichtbare Folge | – |
| Ablehnung beim Öffnen ohne Code bleibt ohne Anzeige | – | **grün** (V-4) | – |
| Kennzeichen des Falls falsch geschrieben | – | – | rot |

## Nur gelesen: Plan gegen Code

- **Alle Zeilen aus §3** sind umgesetzt. README und Sensor-Seite stehen nur in der DoD.
- **Abgrenzung aus §1:** eingehalten. Kein Browserstart, kein fester Port, kein Zugriff von anderen Geräten.
- **Spezifikation:** Auskunft, gemeinsames Token, Hinweis und Ablehnung anderer Argumente entsprechen dem neuen Text.
- **Reihenfolge:** Die Änderung an Lastenheft und Spezifikation steht im Commit vor dem Code und nennt die Freigabe.

## Befunde

HIGH: keine. MEDIUM: keine. LOW: 3. INFO: 1.

**V-1 · LOW · Kopf des Lastenhefts nennt die alte Version**

- **Ort:** `spec/lastenheft.md:3` und `:6`
- **Auslöser:** Kopf und Änderungshistorie vergleichen.
- **Befund:** Der Kopf nennt 0.6.0 vom 2026-12-31, die Historie endet mit 0.7.0 vom 2027-01-02.
- **Vorschlag:** Version und Datum im Kopf nachziehen.

**V-2 · LOW · Veraltetes Token führt ohne Code zum Formular und zu falschem Rat**

- **Ort:** `src/adapters/driving/web/ui/src/App.svelte:90`
- **Auslöser:** Programm mit `--ohne-startcode`, im Tab liegt ein Token eines früheren Laufs, dann neu laden.
- **Befund:** Die Seite verlangt einen Startcode, den es nicht gibt, und rät zum Neustart mit `dsp-analyser web`.
  [SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui) verlangt das Öffnen ohne
  Formular. Ein weiteres Neuladen genügt. Im Alltag tritt das nur auf, wenn ein neuer Lauf zufällig denselben Port
  erhält. Im Test war das Token von Hand gesetzt.
- **Vorschlag:** Nach einem abgelehnten Token zuerst die Auskunft abfragen und das Formular nur bei verlangtem Code
  zeigen.

**V-3 · LOW · Falsch geschriebene Option und zufälliges Token ohne Test**

- **Ort:** `src/adapters/driving/cli/web_test.go:36` und `src/adapters/driving/web/web_test.go:643`
- **Auslöser:** Abgekürzte Option oder einen Strich zulassen, ohne Code ein festes Token einsetzen. Die Go-Tests
  bleiben grün.
- **Befund:** Das Programm verhält sich heute richtig. Die DoD nennt falsch geschriebene Argumente, die Tests prüfen nur
  fremde, doppelte und mit Wert versehene. `TestZufall` prüft nur den Start mit Code.
- **Vorschlag:** `--ohne-start` und `-ohne-startcode` in `TestWebBefehl` aufnehmen, `TestZufall` um den Start ohne Code
  ergänzen.

**V-4 · INFO · Ablehnung beim Öffnen ohne Code ohne Test**

- **Ort:** `src/adapters/driving/web/ui/src/App.svelte:61`
- **Auslöser:** Die Zeile wirkungslos machen. Alle 95 Komponententests bleiben grün.
- **Befund:** Der Weg tritt nur ein, wenn das Programm zwischen Auskunft und Öffnen endet.
- **Vorschlag:** Annehmen oder zusammen mit V-2 prüfen.

## Zu den Risiken aus §6

- **Jeder Nutzer desselben Rechners liest mit:** besteht wie beschrieben. Das Programm weist bei jedem solchen Start
  darauf hin, ohne die Option bleibt der Code Pflicht.
- **Herkunftsprüfung trägt den Schutz allein:** nicht eingetreten. Alle fremden Herkünfte und Hosts enden mit 403,
  die Prüfung ist durch Go-Tests gehalten.

## Nicht geprüft

- `make gates` als eigener Lauf. Gestützt auf den Nachweis, einzelne Gates siehe oben
- Zugriff durch einen zweiten Nutzer und von einem zweiten Gerät
- Unverändertes Firefox, sichtbares Fenster, Screenreader, arm64
- Der Fall aus V-2 mit tatsächlich wiederverwendetem Port
- Gleichzeitige Messungen aus zwei Tabs ohne Code

## Vor dem Schließen zu tun

1. V-1 beheben, über V-2 und V-3 entscheiden.
2. Review-Report auswerten, Ausgang der Risiken setzen, Register fortschreiben, §7 füllen, DoD abhaken, `make gates`.
