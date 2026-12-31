# Review-Report: slice-fundament-startseite, zweiter Lauf — 2026-12-31

**Review-Art:** Code — Nachprüfung der Befunde T-1 bis T-13 und Review der Änderungen dazu, mit Gegenproben zu den
Tests und Proben am gebauten Programm.

**Gegenstand:** `slice-fundament-startseite`, Diff `d6fdcba..c7d5a9d`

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

- Plan `slice-fundament-startseite`, erster Report `2026-12-31-slice-fundament-startseite`
- [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md)
- [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse)
- SPEC-067, SPEC-068, SPEC-117
- `AGENTS.md` (Hard Rules, besonders §3.7)
- Beobachtung `BEO-GES/pruefung-laesst-umwege-offen`

---

## Stand der Befunde aus dem ersten Lauf

| ID | Stand | Beleg |
|---|---|---|
| T-1 | behoben | Der Kommentar steht im Indikativ und nennt die Zusage |
| T-2 | behoben | Der Test startet über `betreibe`. Verwirft es den Fehler, wird `make test` rot |
| T-3 | behoben | Ohne Formular, `role="alert"`, `role="status"` oder `aria-disabled` wird `make web-check` rot |
| T-4 | behoben | `aria-invalid` steht nur bei leerem oder abgelehntem Code, die Gegenprobe wird rot |
| T-5 | behoben | Frist von 10 Sekunden und Text beim Laden. Folgen in U-1 und U-3 |
| T-6 | teilweise | Der Hinweis gehört jetzt zur Beschreibung des Felds. Zur wiederholten Meldung siehe U-2 |
| T-7 | behoben | Während der Prüfung gibt es weder Knopf noch Codefeld. Ohne die Sperre oder den Zustand „laden“ wird `make web-check` rot |
| T-8 | behoben | Die Regel ohne Umrandung ist entfernt, der Browserlauf nennt den Fokus als sichtbar |
| T-9 | behoben | Beide Kommentare treffen zu |
| T-10 | behoben | Bindung ergänzt |
| T-11 | behoben | SPEC-067 und SPEC-117 nennen den Fall mit Code und Exitcode, passend zum Programm |
| T-12 | behoben | Jede Funktion und jede Regel mit `@` ist ein Befund, die Grenze zum JavaScript ist genannt |
| T-13 | behoben | Die Lücken stehen unter „Nicht geprüft“. Zum Wortlaut siehe U-1 |

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| U-1 | LOW | Kein Komponententest lässt eine Antwort ausbleiben. Geprüft ist nur, dass der Austausch ein Abbruchsignal trägt. Mit einer Frist von über elf Tagen bleibt `make web-check` grün. Das Browserprotokoll verweist für die ausbleibende Antwort auf Komponententests | Maintainability | `docs/reviews/2026-12-31-slice-fundament-startseite-browserlauf.md` · „dafür bestehen nur Komponententests“ und `src/adapters/driving/web/ui/src/App.test.ts` · „expect(tausch.signal).toBeInstanceOf(AbortSignal);“ | ja; Fall 3 | Prüfumfang kleiner als zugesagt |
| U-2 | LOW | Der Kommentar sagt zu, dass auch ein gleicher Text angesagt wird. Leeren und Setzen folgen unmittelbar aufeinander, der Browser zeichnet dazwischen kein Bild. Ob ein Screenreader den Wechsel bemerkt, ist nicht belegt. Betroffen ist nur wiederholtes leeres Absenden, bei einem abgelehnten Code liegt die Anfrage dazwischen. Ohne das Warten zwischen beiden Schritten bleibt `make web-check` grün | `AGENTS.md` §3.7, SPEC-068 | `src/adapters/driving/web/ui/src/SitzungOeffnen.svelte` · „damit auch ein gleicher Text angesagt wird“ | teilweise; Fälle 4 und 5, die Ansage selbst nicht | Aussage ohne Beleg |
| U-3 | LOW | Läuft die Frist beim Austausch ab, kann das Programm die Anfrage später noch annehmen und den Code verbrauchen. Das Token geht dabei verloren. Der nächste Versuch mit dem stehen gebliebenen Code wird abgelehnt, die Meldung zur Frist nennt diese Möglichkeit nicht | SPEC-067 (atomarer Verbrauch), Maintainability | `src/adapters/driving/web/ui/src/api.ts` · „signal: AbortSignal.timeout(fristMs)“ | ja; Fall 6 | Verlorene Antwort nach Verbrauch |

U-1 steht als LOW, obwohl die Klasse wiederholt auftritt: Das Fehlen der Frist beim Austausch fällt auf, offen bleibt
nur ihr Wert. U-3 steht als LOW, weil die Ablehnung den Neustart nennt und weder Daten noch Zugang gefährdet sind.

## Erprobung

Kopie von `c7d5a9d` außerhalb des Arbeitsbaums, linux/amd64.

| Nr. | Fall | Ergebnis |
|---|---|---|
| 1 | Unveränderter Stand: `make test`, `make full-check`, `make lint`, `make arch-check`, `make web-check`, `make web-bundle-check`, `make docs-check-host` | je 0 |
| 2 | Neun Gegenproben einzeln: Startfehler verworfen, `role="alert"`, `role="status"` der Kopfzeile, `aria-disabled`, Formular, Sperre der Prüfung, Zustand „laden“ und Fokus auf die Überschrift entfernt, `aria-invalid` bei jeder Meldung | je 2, der zuständige Test wird rot |
| 3 | Frist auf 999 999 999 ms gesetzt, `make web-check` | **0** |
| 4 | Warten zwischen Leeren und Setzen der Meldung entfernt, `make web-check` | **0** |
| 5 | Zweites leeres Absenden mit Aufzeichnung der Änderungen | leer, dann gleicher Text, beides vor der nächsten Aufgabe und vor dem nächsten Bild |
| 6 | Gebautes Programm angehalten, Code gesendet, nach 3 s ohne Antwort getrennt, Programm fortgesetzt, Code erneut gesendet | **401**, der Code ist verbraucht. Danach Strg+C mit Exitcode 0 |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driving/web` | Start prüft das Bündel vor dem Binden, `Betreiben` und Test teilen denselben Weg, Reihenfolge der Zugangsprüfungen unverändert, ohne Befund |
| `src/adapters/driving/web/ui` | Der Fokus geht nach jeder Prüfung in das Feld oder auf die Überschrift, die Kopfzeile meldet jeden Wechsel im Statusbereich. Befunde U-1 bis U-3 |
| `src/adapters/driving/web/dist` | Neuer Bau ergibt dieselben Dateien, ohne Befund |
| `spec/` | SPEC-067 und SPEC-117 stimmen untereinander und mit dem Programm überein, kein Abwärtsverweis, ohne Befund |
| `harness/` | Texte und Bindung treffen zu, ohne Befund |
| `docs/reviews/`, Browserlauf | Stand und Meldungstext entsprechen dem Code. Befund U-1 |
| Harte Regeln | Keine Suppression, keine gelockerte Schwelle. Kommentar U-2 |

Nicht geprüft: Verhalten in einem echten Browser, der wiederholte Browserlauf ist nur gelesen. Screenreader,
Sichtbarkeit des Fokus auf der Überschrift nach Bedienung mit der Maus, linux/arm64, `make gates` als Gesamtlauf und
`make core-check`. Die Erfüllung der DoD prüft der Verifier.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 3 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Prüfumfang kleiner als zugesagt · Aussage ohne Beleg · Verlorene Antwort nach
Verbrauch

## Verdikt

**Merge-blockierend:** nein.

**Übergabe:** U-1 bis U-3 gehen an den Implementer, dort genügt Annahme oder Begründung. Danach folgt der Verifier.
Die Finding-Klassen gehen in die Slice-Closure §7. Der Report ist ein Lauf-Beleg und ersetzt keine Verifikation gegen
die DoD.
