# Verifikation: slice-pegel-ansicht — 2027-01-02

**Gegenstand:** `slice-pegel-ansicht`, Commit `24dfbb2` auf `main`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADR · **Modell:** claude-opus-5-6

**Bezug:** [LH-FA-04](../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen),
[LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
[ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md),
[ADR-0009](../plan/adr/0009-automatischer-browsertest.md),
[SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl),
[SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
[SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui)

**Umgebung:** linux/amd64, Kopie außerhalb des Arbeitsbaums, begrenzter Speicher, Werkzeuge nur über `make`. Eigene
Browserfälle bedienen das gebaute Full-Programm in Chromium und Firefox bei 1280 und 360 CSS-Pixeln ohne externes Netz.
Produktcode und Bündel waren dabei unverändert. Für die eigenen Fälle liefen in der Kopie zwei statt drei Browser
zugleich, mit längeren Zeitgrenzen und ohne erneuten Lauf der Go-Tests. Der Review-Report wurde nicht gelesen.

## Ergebnis

Die drei Liefer-Punkte sind bestätigt. Kein Befund steht dem Schließen entgegen.

| Punkt | Urteil |
|---|---|
| 1: Einrichten | bestätigt, Hinweis V-1 |
| 2: Verlauf | bestätigt, Hinweise V-2 und V-4 |
| 3: Ergebnis | bestätigt |
| `make gates` | grün nach Nachweis: nennt `24dfbb2`, Inhaltshash nachgerechnet und gleich |
| Doku-Update | erfüllt: beide README, `harness/README.md` und Sensor-Seite des Browsertests |
| Review, Closure-Notiz, Register, Risiken, Paarungen | offen, stehen noch aus |
| Ansicht durch den Auftraggeber (§5 des Plans) | offen, nicht Teil dieser Prüfung |

**Angaben des Implementers:** 79 Komponententests und 52 Browserfälle selbst wiederholt, alle grün. Der Browsertest lief
46 Sekunden. `make web-bundle-check` ist in der Kopie grün.

## Selbst beobachtet

Jeder Fall dieses Abschnitts lief in beiden Browsern und beiden Breiten, sofern nichts anderes dabeisteht.

**Liefer-Punkt 1: Einrichten**

- Vor der Wahl stehen „Größte Datei 4 GiB“ und „Platz für Ergebnisse 64 MiB“ auf der Seite.
- Nach der Wahl erscheinen Name, Größe, Format, Kanäle, Rate und Dauer. Bei einer Textdatei mit der Endung `.wav`
  steht viermal „Noch ungeprüft“.
- Ablehnung durch das Programm: „Nicht gestartet: RIFF/WAVE, Byte 0: Kennung "kein" statt "RIFF". Bitte eine andere
  Datei auswählen.“ Ein fehlender Datenabschnitt nennt ebenfalls Ort und nächsten Schritt.
- Eine Datei über 4 GiB wird nicht gesendet. Grund und nächster Schritt stehen am Startknopf (V-1).
- Nach einer Ablehnung bleibt das vorige Ergebnis unter derselben Kennung erreichbar. „Neue Analyse“ beginnt danach mit
  leerer Auswahl und ohne alte Meldung.
- Zweimal Enter und ein Doppelklick auf „Analyse starten“ ergeben je genau einen Start.

**Liefer-Punkt 2: Verlauf**

- **15 Minuten Stereo, 43 200 001 Frames:** Die Ansicht zeigt nacheinander Übertragung in MiB, „Auftrag wird geprüft“,
  steigende Prozentwerte, „Ergebnis wird geladen“ und das Ergebnis. Die Messung dauert rund zwei bis drei Sekunden.
- **Neuladen in der echten Messung:** gleiche Kennung, Dateiname bleibt, Fortschritt läuft weiter, danach das Ergebnis.
  Die nächste Startnummer bleibt zwei. Gleiches gilt für dreimal Neuladen in Folge und beim Laden des Ergebnisses.
- **Neuladen in der Übertragung einer Datei mit 3 GiB:** „Die Übertragung wurde unterbrochen, es läuft keine Messung“
  mit Aufforderung zur Auswahl. Kein Lauf entsteht, das vorige Ergebnis bleibt, die nächste Datei wird gemessen.
- **25 Minuten Stereo:** Der Hinweis nennt 20:09 min schon während der Messung. Der Lauf endet mit „Messung
  fehlgeschlagen“, „Limit erreicht“ und 113 352 Messungen. Nach dem Neuladen steht derselbe Endstand da.
- **Verbindungsverlust in der echten Messung:** Der Stand bleibt sichtbar und gilt als veraltet. „Erneut verbinden“
  führt erst bei erreichbarem Programm weiter und übernimmt dieselbe Kennung ohne zweiten Start.
- **Programmende in Messung und Übertragung:** „Keine Antwort vom Programm“ mit „Erneut verbinden“.

**Liefer-Punkt 3: Ergebnis**

- **Referenzdatei:** Der mitgelieferte Fall prüft Zeiten, Frames, Status und Werte gegen
  [SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl), selbst wiederholt.
- **Eigene Rechnung:** Pseudozufällige Stereodatei mit 7181 Frames, ein Kanal laut, einer fast still. Alle 48
  angezeigten Werte weichen höchstens 10⁻⁶ FS und 10⁻⁵ dB vom Soll ab.
- **Viele Seiten:** 84 376 Messungen auf 1688 Seiten. Der Sprung zur letzten Seite dauert unter 0,1 Sekunden. Eingaben
  wie 0, 99999 und leer landen auf einer gültigen Seite. Auch der Teilstand mit 113 352 Messungen lässt sich öffnen.
- **Nur Tastatur:** Von der Dateiwahl bis zum Ergebnis reichen Tab und Enter. Tab erreicht danach Seitenwahl und, wo die
  Tabelle breiter als das Fenster ist, auch sie. Pfeil rechts verschiebt sie bis zum Rand.
- **360 CSS-Pixel:** Keine Ansicht ragt über den Rand, auch nicht mit langem Dateinamen.

**Mutationen.** Je eine Änderung in der Kopie. 26 liefen gegen die Komponententests, acht gegen die vier Fälle in
`messung.pw.ts` mit neu gebautem Bündel. Ohne Änderung sind beide Läufe grün.

| Änderung | Komponententests | Browsertest |
|---|---|---|
| Größengrenze entfällt | rot | – |
| Ablehnung ohne nächsten Schritt | rot | – |
| „Noch ungeprüft“ entfällt | rot | – |
| Kanäle und Rate im Dateikopf vertauscht | rot | – |
| Abgebrochener Dateidialog leert die Auswahl | rot | – |
| Hinweis auf das verfallende Ergebnis entfällt | rot | – |
| „Neue Analyse“ behält die Datei | **grün** | **grün** (V-3) |
| Hinweis zur vollen Ablage entfällt | rot | rot |
| Prozent bezogen auf die passende statt die ganze Länge | **grün** | rot |
| Stand nicht als veraltet gekennzeichnet | rot | – |
| Kopfzeile ohne „Verbindung gestört“ | rot | – |
| Letzter Lauf wird nicht übernommen | rot | rot |
| Startnummer nicht gemerkt | rot | – |
| Unterbrochener Start ohne Meldung | rot | – |
| Älterer Stand ersetzt den neueren | rot | – |
| Kein erneutes Lesen bei ersetztem Lauf | rot | – |
| „Einrichten“ während des Laufs bedienbar | rot | – |
| Gescheiterter Lauf öffnet „Ergebnisse“ | rot | – |
| Gescheiterter Schritt gilt als laufend | rot | – |
| „Limit erreicht“ entfällt | rot | – |
| Fokus nicht auf der Überschrift | rot | – |
| Stille als Zahl null | rot | rot |
| Feste Einheit | rot | – |
| Letzter Frame um eins zu hoch | rot | – |
| Eine Messung je Seite fehlt | rot | – |
| Ergebnis ohne Abschluss gilt als gültig | rot | – |
| dBFS nur mit drei Nachkommastellen | – | rot |
| Spitzenwert als RMS beschriftet | – | rot |
| Tabelle ohne eigenen Scrollbereich | – | rot bei 360 |

## Nur gelesen: Plan gegen Code

- **`src/adapters/driving/web/ui/src`:** umgesetzt mit `Einrichten.svelte`, `Analyse.svelte` und `Ergebnisse.svelte`,
  der Ablauf liegt in `auftrag.svelte.ts`.
- **`src/adapters/driving/web/dist`:** neu gebaut, in der Kopie Byte für Byte reproduziert.
- **Komponententests und Browsertest:** umgesetzt in `Auftrag.test.ts` und `messung.pw.ts`.
- **Nicht in §3:** Dokumentation aus der DoD und drei statt zwei Browser zugleich in `playwright.config.ts`. Der Commit
  nennt beides.
- **Abgrenzung aus §1:** eingehalten. Kurve, Ereignisstrom, Abbruch, Export, Suche und Parameterformular fehlen wie
  geplant.
- **[ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md):** eingehalten. Kein neues Paket, Texte nur über
  Ausdrücke von Svelte, Messwerte rechnet das Go-Programm.
- **[ADR-0009](../plan/adr/0009-automatischer-browsertest.md):** eingehalten. Geprüft wird das gebaute Programm, ohne
  Wiederholung. Ein Fall setzt echte Antworten der API zurück, die Sensor-Seite nennt das als Grenze.

## Befunde

HIGH: keine. MEDIUM: keine. LOW: 3. INFO: 2.

**V-1 · LOW · Grund bei zu großer Datei steht fern der Dateiwahl**

- **Ort:** `src/adapters/driving/web/ui/src/Einrichten.svelte`, `starte` und Absatz `startsperre`
- **Auslöser:** Datei über 4 GiB wählen und „Analyse starten“ drücken, bei 360 CSS-Pixeln.
- **Befund:** Der Grund steht nur unten am Startknopf. Der Fokus springt nach oben zu „Datei wechseln“, der Text liegt
  dann außerhalb des Fensters. Der Knopf verweist auf `meldung`, und die ist leer. Knapp über der Grenze zeigt die Seite
  zudem „Größe 4 GiB“ neben „Größte Datei 4 GiB“.
- **Vorschlag:** Den Grund auch an der Dateiwahl zeigen.

**V-2 · LOW · Hinweis zur vollen Ablage bleibt nach dem Ende stehen**

- **Ort:** `src/adapters/driving/web/ui/src/Analyse.svelte:88`
- **Auslöser:** Stereodatei mit 25 Minuten messen und das Ende abwarten.
- **Befund:** Neben „Messung fehlgeschlagen“ steht weiter „Ist die Aufnahme länger, endet die Messung dort“. Auch vor
  dem Ende ist die Länge bekannt und steht darüber. Der Grund nennt Rohzahlen: „592 Bytes nötig, 384 von 67108864 frei“.
- **Vorschlag:** Hinweis nur während des Laufs zeigen und bei bekannter Länge ohne „Ist die Aufnahme länger“
  formulieren.

**V-3 · LOW · Leere Auswahl nach „Neue Analyse“ ohne Test**

- **Ort:** `src/adapters/driving/web/ui/src/auftrag.svelte.ts:80`
- **Auslöser:** Zeile `this.datei = null` entfernen. Komponententests und die vier Messfälle bleiben grün.
- **Befund:** [SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui)
  verlangt die leere Auswahl. Wirksam ist die Zeile nach einer abgelehnten Datei, wenn der Nutzer
  zum vorigen Ergebnis geht und dort „Neue Analyse“ wählt. Das Programm verhält sich heute richtig.
- **Vorschlag:** Diesen Weg in `Auftrag.test.ts` ergänzen.

**V-4 · INFO · „Einstellungen prüfen“ fehlt ohne Eintrag im Plan**

- **Ort:** Ansicht Analyse nach fehlgeschlagenem Lauf
- **Befund:** [SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui)
  nennt dafür „Einstellungen prüfen“. Die DoD verlangt nur „Neue Analyse“, §1 schließt den Punkt
  nicht ausdrücklich aus. Ohne Parameterformular fehlt dem Nutzer nichts.
- **Vorschlag:** In der Welle mit dem Parameterformular aufnehmen.

**V-5 · INFO · Bei 360 CSS-Pixeln sind Zeit und Wert nicht zugleich sichtbar**

- **Ort:** `src/adapters/driving/web/ui/src/Ergebnisse.svelte:97`
- **Befund:** Die Tabelle läuft wie verlangt in einem eigenen Bereich. Zum Wert muss der Nutzer scrollen, dann fehlen
  Zeit und Kanal. Auch die Beschriftung „Seite 1.688 von 1.688“ ist abgeschnitten.
- **Vorschlag:** Annehmen oder mit `slice-pegel-kurve` verbessern.

## Zu den Risiken aus §6

- **Lange Aufnahmen mit vielen Zeilen:** nicht eingetreten. Die Tabelle zeigt 50 Messungen je Seite. Zwischen Messende
  und Anzeige lagen bei 15 Minuten Stereo rund 1,5 bis 3 Sekunden mit „Ergebnis wird geladen“.
- **Unbekannte Länge wirkt wie ein Stillstand:** mit WAV nicht ausgelöst. Eine Datei mit Längenangabe 0xFFFFFFFF wurde
  sofort bis zum Dateiende gemessen. Die Anzeige ohne Länge prüft nur ein Komponententest.

## Nicht geprüft

- `make gates` als eigener Lauf. Gestützt auf den Nachweis, einzelne Gates siehe oben
- Screenreader, sichtbares Fenster, unverändertes Firefox, arm64
- Unbekannte Länge, voller Datenträger (507) und stockende Übertragung (408) am gebauten Programm
- Arbeitsspeicher von Programm und Browser bei großen Ergebnissen
- Sicht des Auftraggebers mit eigener Datei und Closure-Punkte

## Vor dem Schließen zu tun

1. Über V-1 bis V-3 entscheiden.
2. Review-Report auswerten, Auftraggeber die Ansicht zeigen, Ausgang der Risiken setzen, Register fortschreiben, §7
   füllen, DoD abhaken, `make gates`.
