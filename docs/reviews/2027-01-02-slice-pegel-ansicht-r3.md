# Review-Report: slice-pegel-ansicht, dritter Lauf — 2027-01-02

**Review-Art:** Code — Nachprüfung der Korrekturen, geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen
die DoD.

**Gegenstand:** Commit `1a627ef` und seine Folgen, `dist/` nur als erzeugtes Bündel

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

- Zweiter Report zu `slice-pegel-ansicht` vom selben Tag
- [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse)
- [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156)
- `AGENTS.md` §3

---

## Stand der früheren Befunde

| Befund | Ergebnis | Beleg |
|---|---|---|
| N-1 | behoben | „Hier läuft eine andere Messung.“ erscheint nur bei laufendem Status. Ohne die Bedingung wird der neue Test rot |
| N-2 | behoben | Die Gegenprobe aus dem zweiten Lauf ist jetzt rot |
| N-3 | zweiter Auslöser behoben | Die Nummer verschwindet gleich nach der Ablehnung, ohne diese Zeile werden zwei Tests rot. Der erste Auslöser bleibt und steht noch nicht im Repo, angekündigt ist das Beobachtungs-Register bei der Closure |
| N-4 | zum Teil behoben | Die Meldung erscheint, wenn der andere Lauf beim Nachlesen schon angenommen ist. Rest in R-1 |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| R-1 | INFO | In zwei Abläufen fehlt die Meldung zur eigenen, unterbrochenen Übertragung weiter. Erstens: Beim Nachlesen ist die höhere Nummer des anderen Tabs noch belegt, `#offen` übernimmt sie, und der Vergleich trifft die eigene nicht mehr. Zweitens: Der Nutzer lädt neu, nachdem der andere Tab eine höhere Nummer gemessen hat. Gezeigt wird dessen Ergebnis als „Aufnahme“, also ohne falschen Namen. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156), Abschnitt „Wiederholung eines Starts“ | `src/adapters/driving/web/ui/src/auftrag.svelte.ts` · „const fremd = this.#starts.has(this.#offen) && this.#offen !== letzter?.start;“ | ja, in `make web-check` | Abgebrochener Start ohne Meldung |

## Falsche Meldung durch `fremd`

Keine gefunden. `fremd` verlangt, dass der Tab den offenen Start selbst gesendet hat und der letzte Lauf eine andere
Nummer trägt. Ohne offenen Start ist `#offen` null und steht nie in der Liste. Wurde der eigene Lauf angenommen und
danach ersetzt, stimmt der neue Text ebenfalls: Zu dieser Datei gibt es kein Ergebnis mehr.

| Ablauf, nachgestellter Server | Ansicht | Meldung |
|---|---|---|
| Eigener Start angenommen, Antwort verloren | Ergebnisse, eigener Name | keine |
| Eigener Start erst belegt, dann angenommen | Ergebnisse, eigener Name | keine |
| Eigener Lauf, Störung, „Erneut verbinden“ | Analyse, eigener Name | keine |
| Unterbrochen, anderer Tab misst noch | Analyse, ohne eigenen Namen | unterbrochen, andere Messung läuft |
| Unterbrochen, höhere Nummer erst belegt (R-1) | Ergebnisse, ohne eigenen Namen | keine |
| Neuladen, höhere Nummer gemessen (R-1) | Ergebnisse, ohne eigenen Namen | keine |

## Belege

Die Proben liefen in einer Kopie von `1a627ef` über `make` mit eigenem Cache-Verzeichnis. Die Kopie ist gelöscht.

- **Verstöße im Code:** 4 Änderungen einzeln, alle rot: Ablehnung geht bei einer Störung verloren, Nummer bleibt nach
  der Ablehnung gemerkt, `fremd` ohne Wirkung, Zusatz zur anderen Messung ohne Bedingung.
- **Sensoren:** Alle 90 Komponententests bestanden. `make browser-check`: 56 Läufe bestanden, Playwright 48 s.
  `make web-bundle` ergibt genau das eingecheckte Bündel.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driving/web/ui/src` | geprüft, ohne weiteren Befund als R-1 |
| `src/adapters/driving/web/dist` | geprüft, ohne Befund: gleich einem neuen Bau |

**Nicht geprüft:** `make gates` als Ganzes, die Abläufe der Tabelle im echten Browser, ein echtes Vorleseprogramm,
Code außerhalb des Diffs und die Erfüllung der DoD.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 0 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Abgebrochener Start ohne Meldung

## Verdikt

**Merge-blockierend:** nein.

**Übergabe:** R-1 geht zur Kenntnis an den Implementer. Der erste Auslöser aus N-3 geht mit der Slice-Closure §7 ins
Beobachtungs-Register. Der Report ersetzt keine Verifikation gegen die DoD.
