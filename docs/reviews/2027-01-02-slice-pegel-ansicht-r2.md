# Review-Report: slice-pegel-ansicht, zweiter Lauf — 2027-01-02

**Review-Art:** Code — Nachprüfung der Korrekturen, geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen
die DoD.

**Gegenstand:** Diff `d90538c..ecfbd5b`, `dist/` nur als erzeugtes Bündel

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

- Erster Report zu `slice-pegel-ansicht` vom selben Tag, dazu die Angaben des Auftrags zu drei Änderungen aus der
  Verifikation und zur offenen Grenze
- Slice-Plan `slice-pegel-ansicht`
- [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse)
- [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
  [SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui)
- `AGENTS.md` §3

---

## Stand der früheren Befunde

| Befund | Ergebnis | Beleg |
|---|---|---|
| F-1 | behoben | Die Antwort 200 gilt als Ablehnung. Der neue Browserfall besteht in allen vier Kombinationen. Auch nach einer Störung direkt danach bleibt der eigene Name vom fremden Ergebnis getrennt (P-2). Rest in N-2 und N-3 |
| F-2 | behoben | „Neue Analyse“ fehlt während der Übertragung, Datei und Balken bleiben, danach ist der Knopf wieder da (P-1) |
| F-3 | behoben | Der Fokus geht an die Überschrift „Analyse“, in allen vier Kombinationen. Ohne den Aufruf wird der Test rot |
| F-4 | behoben | Sechs der sieben Verstöße sind jetzt rot (P-3). Den siebten, die Frist von 10 s, hielt schon vorher ein Test in `App.test.ts`. Meine Gegenprobe im ersten Lauf ließ diese Datei aus, der Punkt war falsch |
| F-5 | behoben | Ein Ergebnis ohne Abschluss ist lesbar, als unvollständig gekennzeichnet, und „Einrichten“ ist erreichbar |
| F-6 | behoben | Die Ansage ist während des Versuchs leer. Bleibt sie stehen, wird der Test rot |
| F-7 | behoben | Der Satz nennt die Zuordnung „üblicherweise“ |
| Zu große Datei | behoben | Der Grund steht bei der Dateiwahl und gehört zur Beschreibung des Knopfs |
| Hinweis zum Ergebnisplatz | behoben | Er entfällt mit dem Ende, ein Test hält das |
| Leere Auswahl nach „Neue Analyse“ | behoben | Ein Test wählt vorher eine Datei, die abgelehnt wird |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | MEDIUM | Die neue Meldung in „Analyse“ behauptet eine Messung, die es nicht gibt, und widerspricht sich selbst. Auslöser in einem einzigen Tab: Ein Ergebnis liegt vor, eine neue Datei wird übertragen, der Nutzer lädt neu. Bis das alte Ergebnis geladen ist, steht dort: „Die Übertragung wurde unterbrochen, es läuft keine Messung. … Hier läuft eine andere Messung.“ Der Text hat `role="alert"`. Bei einem Ergebnis von zwei Minuten Aufnahme stand er 0,2 bis 0,7 s. Scheitert das Laden, bleibt er stehen (P-1). | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156), Abschnitt „Zustände und Fortschritt“ | `src/adapters/driving/web/ui/src/Analyse.svelte` · „Hier läuft eine andere Messung.“ | ja, in `make web-check` | Meldung ohne Prüfung des Zustands |
| N-2 | MEDIUM | Der Code ist richtig, aber kein Test hält, dass eine Ablehnung eine Störung übersteht. Antwortet der Server mit 200 und scheitert danach der Abruf des Auftragsstands, merkt sich die Ansicht die Ablehnung bis „Erneut verbinden“. Ohne diese Zeile gilt der fremde Lauf wieder als eigener, also F-1. Alle 55 Tests in `Auftrag.test.ts` bleiben dabei grün (P-3). MEDIUM, weil sich das Muster wiederholt. | `AGENTS.md` §3.8 | `src/adapters/driving/web/ui/src/auftrag.svelte.ts` · „this.#abgelehnt = abgelehnt;“ (Z. 134) | ja, durch Gegenprobe in `make web-check` | Test hält neue Zusage nur zum Teil |
| N-3 | LOW | Die gemeldete Grenze besteht und steht nirgends im Repo. Endet die Übertragung ohne Antwort und hat ein anderer Tab dieselbe Nummer belegt, erscheint sein Ergebnis unter dem eigenen Dateinamen, ohne Meldung. Dasselbe geschieht, wenn nach der Antwort 200 der Auftragsstand nicht ladbar ist und der Nutzer dann neu lädt (P-2). Bewertung unten. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156), Abschnitt „Wiederholung eines Starts“, `AGENTS.md` §3.7 (Grenze) | `src/adapters/driving/web/ui/src/auftrag.svelte.ts` · „else await this.verbinde(unterbrochen, false);“ (Z. 125) | ja, mit einem Fall in `make browser-check` | Bekannte Grenze nicht festgehalten |
| N-4 | INFO | Bricht die eigene Übertragung ab und hat ein anderer Tab danach schon eine höhere Nummer gemessen, zeigt die Ansicht dessen Ergebnis als „Aufnahme“. Dass die eigene Datei nicht gemessen wurde, sagt sie nicht. Der Name ist richtig leer. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156), Abschnitt „Wiederholung eines Starts“ | `src/adapters/driving/web/ui/src/auftrag.svelte.ts` · „this.#hoechste() > (letzter?.start ?? 0)“ (Z. 169) | ja, in `make web-check` | Abgebrochener Start ohne Meldung |

## Bewertung der offenen Grenze

Die Grenze ist für diesen Slice vertretbar und blockiert nicht. Die Ansicht folgt der Spezifikation: Nach einer
unterbrochenen Antwort übernimmt sie die Kennung anhand der gespeicherten Nummer. Der Auftragsstand nennt nur
Nummer und Kennung, daraus lässt sich der Absender nicht ableiten. Eine sichere Unterscheidung verlangt deshalb
eine Änderung am Vertrag aus
[SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156).

Nötig sind drei Umstände zugleich: ein duplizierter Tab, seitdem kein Neuladen im ersten und dort ein Abbruch oder
Neuladen während der Übertragung. Die Folge ist aber ein falsch benanntes Ergebnis ohne Hinweis. Deshalb braucht die
Grenze einen Ort im Repo und einen Ausgang. Der zweite Auslöser in N-3 fällt nicht unter diese Begründung: Dort kennt
die Ansicht die Ablehnung schon.

## Geprüfte Abläufe ohne Befund

- **Startnummern:** Nach einer Ablehnung, bei belegter Nummer eines anderen Tabs und nach dem Ende gehört der
  gezeigte Name zum gezeigten Start oder fehlt.
- **Alter Grund:** Nach jeder Klärung gelten wieder die Vorgaben, eine spätere Störung meldet keine alte Ablehnung.
- **Fokus:** Bei gescheitertem Versuch bleibt er am Knopf, bei verlorener Sitzung greift der neue Aufruf nicht ein.

## Belege

Die Proben liefen in einer Kopie von `ecfbd5b` über `make` mit eigenem Cache-Verzeichnis. Die Kopie ist gelöscht.

- **P-1, echtes Programm, alle vier Kombinationen.** Aufnahme von 120 s gemessen, zweite Übertragung angehalten, neu
  geladen. Die Seite protokollierte ihre Meldungen. Der widersprüchliche Text stand von 192 bis 493 ms
  (Chromium 1280), 395 bis 1050 ms (Firefox 1280), 135 bis 644 ms (Chromium 360) und 172 bis 349 ms (Firefox 360).
  Die Probe zu F-2 bestand hier ebenfalls in allen vier.

  Ein früherer Durchgang mit 400 s Aufnahme endete bei hoher Last an der Zeitgrenze. Darin scheiterten die Probe zu
  N-1 in beiden Browsern mit 1280 Pixeln und einmal die Probe zu F-2 in Firefox. Fehlertexte liegen nicht vor.
- **P-2, fremder Lauf.**

  | Ablauf | Gezeigter Name | Umgebung |
  |---|---|---|
  | 200, Störung, „Erneut verbinden“ | keiner, Ablehnung steht da | nachgestellter Server |
  | Abbruch ohne Antwort, Nummer belegt | eigener, falsch (N-3) | echtes Programm, beide Browser mit 1280 |
  | 200, Störung, Neuladen | eigener, falsch (N-3) | nachgestellter Server |
  | Abbruch, anderer Tab mit höherer Nummer | keiner, keine Meldung (N-4) | nachgestellter Server |

- **P-3, Verstöße im Code.** 12 Änderungen einzeln, geprüft mit `Auftrag.test.ts`.

  | Ergebnis | Änderung |
  |---|---|
  | rot | sechs Verstöße aus F-4, Name bleibt nach der Ablehnung, „Neue Analyse“ immer sichtbar, kein Fokus nach dem Verbinden, Ansage bleibt stehen |
  | grün | Ablehnung geht bei einer Störung verloren (N-2), Aufruf ohne Frist (Test steht in `App.test.ts`) |

- **P-4, Sensoren in der Kopie.** Alle 87 Komponententests bestanden. `make browser-check` ohne Proben: 56 Läufe
  bestanden, Playwright 1,1 min bei hoher Last, die Grenze liegt bei 90 s. `make web-bundle` ergibt genau das
  eingecheckte Bündel.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driving/web/ui/src` | geprüft, ohne weiteren Befund als N-1 bis N-4 |
| `src/adapters/driving/web/ui/browsertest` | geprüft, ohne Befund |
| `src/adapters/driving/web/dist` | geprüft, ohne Befund: gleich einem neuen Bau |

**Nicht geprüft:** `make gates` als Ganzes, ein echtes Vorleseprogramm, unverändertes Firefox, arm64, N-1 mit voller
Ergebnisablage, N-3 mit 360 Pixeln, das Duplizieren über das Menü des Browsers statt mit `window.open` und die
Erfüllung der DoD.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 2 |
| LOW | 1 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Meldung ohne Prüfung des Zustands · Test hält neue Zusage nur zum Teil · Bekannte
Grenze nicht festgehalten · Abgebrochener Start ohne Meldung

## Verdikt

**Merge-blockierend:** ja, wegen N-1 und N-2. Alle früheren Befunde sind behoben.

**Übergabe:** N-1 bis N-3 gehen an den Implementer, N-4 zur Kenntnis. Die Finding-Klassen gehen in die Slice-Closure
§7. Der Report ersetzt keine Verifikation gegen die DoD.
