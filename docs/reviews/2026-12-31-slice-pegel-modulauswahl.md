# Review-Report: slice-pegel-modulauswahl — 2026-12-31

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `slice-pegel-modulauswahl`, Commit `cc37af6` (Diff `2fdf429..cc37af6`)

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

- Slice-Plan `slice-pegel-modulauswahl`
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md),
  [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md), [ADR-0009](../plan/adr/0009-automatischer-browsertest.md)
- [LH-FA-03](../../spec/lastenheft.md#lh-fa-03--analysemodule-auswählen-und-erweitern),
  [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse)
- [SPEC-001](../../spec/specification.md#spec-001--modulprofil-und-auftrag),
  [SPEC-033](../../spec/specification.md#spec-033--blockübergaben-und-modulbindung),
  [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
  [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
  [SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui),
  [SPEC-121](../../spec/specification.md#3-defaults-und-konstanten)
- Architektur §1 und §2 mit ARC-003 und ARC-019
- `AGENTS.md` §3

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Bei 360 CSS-Pixeln zerfallen Wörter der Einstellungstabelle mitten im Wort ohne Trennstrich: „Einstellu/ng“, „Fensterlä/nge“, „Schrittwe/ite“, gesehen in Firefox. Bei 320 Pixeln in Chromium bricht auch „Vorgab/e“. Die Breite 360 ist ein Prüffall, `erwartePassendeBreite` bleibt grün, weil der Umbruch das Überlaufen verhindert. | [ADR-0009](../plan/adr/0009-automatischer-browsertest.md), [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse) | `src/adapters/driving/web/ui/src/Einrichten.svelte` · „overflow-wrap: anywhere;“ (Zeile 88) | nein — Probe P-2, kein Gate sieht es | Prüfung der Breite übersieht zerteilte Wörter |
| F-2 | MEDIUM | Der Fall „meldet ein beendetes Programm beim erneuten Verbinden“ besteht auch, wenn der Knopf „Erneut verbinden“ nichts tut. Der erwartete Text und der Knopf stehen schon vor dem Tastendruck auf der Seite. Die Wirkung des Knopfs hält nur der Komponententest mit nachgebildetem `fetch`, der Browsertest belegt den Versuch gegen das beendete Programm nicht. | `AGENTS.md` §3.8 | `src/adapters/driving/web/ui/browsertest/einrichten.pw.ts` · „await page.keyboard.press('Enter');“ (Zeile 68) | ja — Probe P-1, `make browser-check` bleibt mit dem Verstoß grün | Erwartung gilt schon vor der geprüften Handlung |
| F-3 | LOW | Die Zeile „Benötigt“ und das Trennen mehrerer Bedingungen prüft kein Test: Ohne die Zeile, mit Bedingungen ohne Trennzeichen und mit einem als leer gelesenen fehlenden Feld `dependencies` blieben alle 25 Komponententests grün. Das Pegelmodul hat keine Abhängigkeit, der Browsertest erreicht den Zweig daher nicht. | `AGENTS.md` §3.8 | `src/adapters/driving/web/ui/src/Einrichten.svelte` · „{#if m.dependencies.length > 0}“ (Zeile 43) | ja — Probe P-3, `make web-check` | Anzeigezweig ohne Test |
| F-4 | LOW | [SPEC-001](../../spec/specification.md#spec-001--modulprofil-und-auftrag) verlangt Regeln als Text mit den Anzeigenamen der Parameter. Der Vertragstest prüft nur, dass Namen vorhanden sind. Ein Profil mit zweimal demselben Namen und mit Schlüsseln statt Namen in der Bedingung blieb in den Go-Tests ohne Befund. Den Text des Pegelmoduls vergleicht der Browsertest, ein weiteres Modul hält der Vertragstest nicht. | [SPEC-001](../../spec/specification.md#spec-001--modulprofil-und-auftrag), `AGENTS.md` §3.8 | `src/hexagon/model/modul/vertrag/operationen.go` · „Parameter ohne Namen: %+v“ | ja — Probe P-4, `make test` | Vertragstest hält neue Zusage nur zum Teil |
| F-5 | LOW | Der Kommentar sagt, den Modulabruf beantworte jeder Test gleich. „nennt ein leeres Angebot“, „sperrt, wenn nur der Modulabruf die Sitzung ablehnt“ und die sieben Fälle zum unlesbaren Angebot legen eigene Antworten fest. Diese hängen an der Reihenfolge der beiden Abrufe, was der Kommentar nicht nennt. | `AGENTS.md` §3.7 | `src/adapters/driving/web/ui/src/App.test.ts` · „Den Modulabruf beantwortet jeder Test gleich“ | nein — gelesen | Kommentar sagt mehr zu als der Code |
| F-6 | INFO | In einem Aufruf fehlt das Leerzeichen nach dem Komma, das entspricht nicht der üblichen Go-Formatierung. `make lint` meldet es nicht, das Lint-Profil enthält keine Formatprüfung. Eine Regel dazu führt das Repo nicht. | Maintainability | `src/adapters/driving/web/web.go` · „log.New(z.Meldungen,"dsp-analyser“ (Zeile 79) | nein — `make lint` grün, kein Target prüft die Form | Formatierung des Go-Codes ungeprüft |
| F-7 | INFO | Das Profil enthält laut [SPEC-001](../../spec/specification.md#spec-001--modulprofil-und-auftrag) auch Block- und Samplefähigkeit, Beobachtungsbedarf und Latenz, der Port „Profile abfragen“ liefert Fähigkeiten. Die neue Feldtabelle und die Antwort führen nichts davon und sagen nicht, dass es fehlt. Das berührt das Risiko aus Plan §6 zur Form der Antwort. | [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering) | `spec/specification.md` · „Ein Eintrag trägt diese Felder, eine leere Liste bleibt eine Liste“ | nein — gelesen | Antwort lässt Profilangaben unerwähnt |
| F-8 | INFO | Derselbe Abschnitt verlangt weiter, dass der Modulabruf die Grenzen für Datei und Ergebnisablage liefert. Die Feldtabelle nennt keinen Ort dafür. Der Plan verschiebt sie begründet auf `slice-pegel-upload` und `slice-pegel-ergebnisziel`, die Tabelle ist dann zu ergänzen. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) | `spec/specification.md` · „Der Modulabruf liefert diese Grenzen zusammen mit der Profilversion“ | nein — gelesen | Feldtabelle ohne zugesagte Angabe |

## Belege

Alle Proben liefen über `make` in einer Kopie von `cc37af6`, die danach gelöscht wurde. Ohne Änderung waren dort grün:
`make test`, `make lint`, `make arch-check`, `make docs-check-host`, `make web-check`, `make web-bundle-check` und
`make browser-check` mit 32 Läufen.

- **P-1, wirkungsloser Knopf.** `onclick` von „Erneut verbinden“ durch eine leere Funktion ersetzt, Bündel neu gebaut:
  `make browser-check` endet mit 0, alle 32 Läufe bestanden.
- **P-2, Bilder.** Zusätzlicher Browserfall mit Bildern bei 1280, 360 und 320 Pixeln und dem Text der echten Antwort.
  Angesehen: Chromium 1280 und 320, Firefox 360. Kein Überlaufen bei 320 Pixeln in beiden Browsern.
- **P-3, Anzeige.** Zeile „Benötigt“ entfernt, Bedingungen ohne Trennzeichen verbunden, fehlende `dependencies` als
  leere Liste gelesen, alles in einem Lauf: `make web-check` endet mit 0.
- **P-4, Pegelprofil.** Beide Parameter „Schrittweite“ genannt, Bedingung mit Schlüsseln und Faktor 99: Kein Go-Test
  meldete die Änderung. Der Lauf selbst endete rot, weil aus P-1 eine Bündeldatei in der Kopie lag, die
  `TestPflichtdateien` beanstandete.
- **P-5, Dienst und Antwort.** Sortierung entfernt: `TestFesteReihenfolge` rot. Leere Liste als `null`: `TestModule` und
  `TestOhneModule` rot. Die übrige Bündeldatei lag auch in diesem Lauf.

Die Antwort des gebauten Programms trägt alle Felder der Tabelle in
[SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156). Vorgaben
und Grenzen entsprechen [SPEC-121](../../spec/specification.md#3-defaults-und-konstanten): je 1024 Frames, 1 bis
192 000, höchstens das 64-Fache.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/ports/driving` | geprüft, ohne Befund: importiert nur das Modell, Hinweis zur API nach [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) vorhanden |
| `src/hexagon/services/planung` | geprüft, ohne Befund: Reihenfolge, doppelte und leere Kennung, Rückgabe ohne Rückwirkung |
| `src/hexagon/services/analyse/pegel` | geprüft, ohne Befund: Text und Werte entsprechen [SPEC-121](../../spec/specification.md#3-defaults-und-konstanten) |
| `src/hexagon/model/modul` | geprüft, ohne weiteren Befund als F-4 |
| `src/adapters/driving/web`, Go | geprüft, ohne weiteren Befund als F-6: Host, Origin und Sitzung vor der neuen Route, Methoden 200 und 405, 401 ohne und mit altem Token |
| `src/bootstrap` | geprüft, ohne Befund: Verdrahtung nur in Full, das gebaute Programm liefert genau `level` |
| `src/adapters/driving/web/ui/src` | geprüft, ohne weiteren Befund als F-1, F-3 und F-5: Texte ohne HTML eingesetzt, Fokus auf der Überschrift, Tabelle mit Kopfzellen, Bereich je Modul benannt, Ablehnung eines der beiden Abrufe sperrt |
| `src/adapters/driving/web/ui/browsertest` | geprüft, ohne weiteren Befund als F-1 und F-2 |
| `src/adapters/driving/web/dist` | geprüft, ohne Befund: ein neuer Bau ergibt dasselbe Bündel |
| `README.md`, `README.de.md`, `harness/README.md` | geprüft, ohne Befund: Aussagen stimmen mit dem Programm überein |
| `spec/specification.md` | geprüft, ohne weiteren Befund als F-7 und F-8, die Änderung nennt keine `ARC-*`-Kennung |

**Nicht geprüft:** `make gates` als Ganzes, `make core-check`, Screenreader, Ausführung auf arm64, die Formatierung mit
einem Werkzeug (kein Target), die übrigen Bilder aus P-2, Erfüllung der DoD.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 2 |
| LOW | 3 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Prüfung der Breite übersieht zerteilte Wörter · Erwartung gilt schon vor der
geprüften Handlung · Anzeigezweig ohne Test · Vertragstest hält neue Zusage nur zum Teil · Kommentar sagt mehr zu als
der Code · Formatierung des Go-Codes ungeprüft · Antwort lässt Profilangaben unerwähnt · Feldtabelle ohne zugesagte
Angabe

## Verdikt

**Merge-blockierend:** ja, wegen F-1 und F-2.

**Übergabe:** Findings gehen an den Implementer, die Finding-Klassen zusätzlich in die Slice-Closure §7. Der Report
ersetzt keine Verifikation gegen die DoD.
