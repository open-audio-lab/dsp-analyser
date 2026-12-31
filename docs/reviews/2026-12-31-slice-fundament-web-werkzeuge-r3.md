# Review-Report: slice-fundament-web-werkzeuge, dritter Lauf — 2026-12-31

**Review-Art:** Code — Nachprüfung der Befunde X-1 bis X-4 und Prüfung der Behebung gegen Plan, Entscheidungen, harte
Regeln und Konventionen.

**Gegenstand:** `slice-fundament-web-werkzeuge`, Diff `0e9a034..a2a3b73`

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

- Reports des ersten und zweiten Laufs zu `slice-fundament-web-werkzeuge`
- Plan `slice-fundament-web-werkzeuge`
- [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md)
- SPEC-119
- `AGENTS.md` (Hard Rules)
- Maßstab aus dem Auftrag: Die Prüfungen fangen Versehen ab. Absichtliche Verschleierung im eigenen Quelltext
  gehört nicht dazu

---

## Stand der Befunde aus dem zweiten Lauf

| ID | Stand | Beleg |
|---|---|---|
| X-1 | behoben | Fall 2. Fremdes CSS über `composes` und `@value` und ein Plugin von oberhalb des Repos sind Befunde von `make web-check`. Der Kommentar in `vite.config.ts` beschreibt die Aufteilung richtig |
| X-2 | behoben | Fall 3. Jeder Zweig der Sperre hat eine eigene Gegenprobe, sie laufen in `make web-bundle-check` mit |
| X-3 | behoben | Die Regel und ihre Begründung sind entfallen, `{style}` steht als Grenze auf der Sensor-Seite |
| X-4 | als Grenze dokumentiert | Fall 4. Skript und Sensor-Seite nennen den Stilblock am Zeilenanfang |

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| Y-1 | INFO | Die Suche hält auch `Array.from("abc")` für eine Einbindung. Die Meldung nennt Datei und Text, aber anders als die übrigen Meldungen keine Zeile. Der Lauf wird rot, nichts bleibt verdeckt | Maintainability | `tools/harness/web-suche.mjs` · „einbindung findet den Namen hinter import“ | ja; Fall 5 | Suche meldet zulässigen Code |
| Y-2 | INFO | `/// <reference types="…" />` auf ein Paket oberhalb des Repos bleibt ohne Befund, die Sensor-Seite spricht von jeder Einbindung in Skripten. Betroffen sind nur Typen, das Bündel ändert sich dadurch nicht | Maintainability | `harness/sensors/web-check.md` · „jede Einbindung, die weder ein Paket“ | ja; Fall 6 | Prüfung deckt weniger ab, als ihre Doku zusagt |

## Restwege und Grenzen

Die dokumentierten Grenzen stimmen. `{style}`, der Stilblock am Zeilenanfang und ein Kommentar vor dem Namen bleiben wie
beschrieben ohne Befund. Bei Skriptmodulen fängt die Sperre im Bau auch den dritten Fall ab, offen ist er nur in CSS
und `vite.config.ts`. Dass jemand dort versehentlich einen Kommentar zwischen `from` und den Namen setzt und zugleich
eine fremde Datei meint, ist unwahrscheinlich. Gemessen am Maßstab des Auftrags ist kein Restweg blockierend.

## Erprobung

Kopie von `a2a3b73` außerhalb des Arbeitsbaums, linux/amd64, Node 26.15.1, ohne Netz.

| Nr. | Fall | Ergebnis |
|---|---|---|
| 1 | Unveränderter Stand: `make web-check`, `make web-bundle-check` | je 0 |
| 2 | `composes` und `@value` auf CSS neben `ui`. Plugin `evil` in `vite.config.ts` | je 2 |
| 3 | Sperre: Prüfung der Module aus, Prüfung der Dateien aus, Plugin entfernt | je 2, die passende Gegenprobe scheitert |
| 4 | Kommentar vor dem Namen in CSS, `{style}`, Stilblock im Element am Zeilenanfang | 0, wie dokumentiert |
| 5 | `Array.from("abc")` | 2 (Y-1) |
| 6 | `/// <reference types="evil" />` mit Typen oberhalb des Repos | 0 (Y-2) |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driving/web/ui` | geprüft, ohne Befund |
| `tools/harness` | Regel, Gegenproben und Aufruf in `web.sh` passen zusammen. Hinweis Y-1 |
| `harness/sensors/web-check.md` | Grenzen treffen zu. Hinweis Y-2 |
| `docs/reviews/` | Report des zweiten Laufs abgelegt, ohne Befund |
| Harte Regeln | Keine Suppression. Die Regel zu `{style}` ging über die Entscheidung hinaus, ihr Wegfall senkt keine vereinbarte Schwelle |

Nicht geprüft: linux/arm64, Verhalten im Browser, `make gates` als Gesamtlauf und die Go-Gates (kein Go-Code geändert),
`make web-lock`, `make web-install` und ein Lauf ohne installiertes Node. Die Erfüllung der DoD prüft der Verifier.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 0 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Suche meldet zulässigen Code · Prüfung deckt weniger ab, als ihre Doku zusagt

## Verdikt

**Merge-blockierend:** nein.

**Übergabe:** Y-1 und Y-2 verlangen keine Aktion. Der Slice geht an den Verifier. Der Report ist ein Lauf-Beleg und
ersetzt keine Verifikation gegen die DoD.
