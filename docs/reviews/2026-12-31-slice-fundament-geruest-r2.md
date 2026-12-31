# Review-Report: slice-fundament-geruest, zweiter Lauf — 2026-12-31

**Review-Art:** Code — Nachprüfung von G-1 bis G-5 und Suche nach neuen Fehlern durch die Korrektur.

**Gegenstand:** `slice-fundament-geruest`, Commit `6acc3d4` über `76c6262`.
Vorlauf: `docs/reviews/2026-12-31-slice-fundament-geruest.md`.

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

- Plan `slice-fundament-geruest`, Report des Vorlaufs
- [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md),
  [LH-RB-02](../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build), SPEC-099, SPEC-112 und SPEC-113
- `AGENTS.md` (Hard Rules)

---

## Status der Befunde aus dem Vorlauf

| ID | Status | Beleg |
|---|---|---|
| G-1 | behoben | `repo.mk` · „build test: environment-check pin-check“. Fälle 2 bis 5 unten: `make build` und `make test` enden bei jeder Abweichung mit Fehler, bevor Go übersetzt, auch mit `-j8` und `-k`. SPEC-113 und Gate-Index beschreiben das Verhalten richtig |
| G-2 | behoben | `AGENTS.md` §3.1 · „über `make`, direkte Aufrufe sperrt der Command-Guard“. Der neue Satz zur Prüfung vor Build und Test trifft zu |
| G-3 | behoben | Slice-Plan · „SPEC-112 und SPEC-113 (Spezifikation §7)“ |
| G-4 | in `.d-check.yml` behoben, sonst hingenommen | `.d-check.yml` · „pinsync bleibt aus“, mit Verweis auf [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md). Der Kopf des Inventars bleibt, weil `ai-harness-init` ihn neu schreibt |
| G-5 | offen, wie vereinbart | Der Build mit `CGO_ENABLED=0` gehört zu `slice-fundament-core` |

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills**. Bei Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| G-6 | INFO | `make build` und `make test` verlangen jetzt auch ein abgelegtes d-check, weil sie das ganze Inventar prüfen. Ein frischer Klon baut deshalb erst nach `make dcheck-fetch`. Das folgt aus SPEC-113, die Meldung nennt d-check. Die READMEs nennen den Schritt nur bei `make gates` | SPEC-113, Maintainability | `README.de.md` · „braucht vorher einmal `make dcheck-fetch` mit Netzzugang“ | ja; Fall 8 | Hinweis |

## Erprobung

Klon außerhalb des Arbeitsbaums auf `6acc3d4`, installiert ist Go 1.27.5. `GOMODCACHE` war anfangs leer und eigen.
`make` meldet jeden Fehler mit Exitcode 2. Die Attrappe steht im `PATH` vor Go und meldet 1.27.6. Sie schreibt bei
jedem anderen Aufruf eine Zeile, die in keiner Ausgabe vorkommt.

| Nr. | Fall | `build` | `test` | `gates` | Ausgabe (Auszug) |
|---|---|---|---|---|---|
| 1 | Unveränderter Stand, einzeln und mit `-j8` | 0 / 0 | 0 / 0 | 0 / 0 | Beide Prüfungen laufen je Aufruf einmal, auch bei `make -j8 build test` und `gates` |
| 2 | `go.mod` nennt 1.26.4, einzeln und mit `-j8` | 2 / 2 | 2 / 2 | 2 / 2 | `Soll 1.26.4, Ist 1.27.5`, Abbruch in `pin-check` |
| 3 | `go.mod` nennt 1.28.0, einzeln und mit `-j8` | 2 / 2 | 2 / 2 | 2 / 2 | `Soll 1.28.0, Ist 1.27.5`, Abbruch in `pin-check` |
| 4 | Attrappe meldet 1.27.6, einzeln und mit `-j8` | 2 / 2 | 2 / 2 | 2 / 2 | `go · Soll: 1.27.5 · Ist: 1.27.6`, weder Build noch Test gestartet |
| 5 | Attrappe, `make -k build test` | 2 | 2 | – | `Das Ziel „build“ wurde wegen Fehlern nicht neugemacht`, ebenso `test` |
| 6 | Absichtlich fehlschlagender Test, `gates` auch mit `-j8` | – | 2 | 2 / 2 | `absichtlich rot`, kein Gate-Nachweis geschrieben |
| 7 | Übersetzungsfehler in einem Paket | 2 | – | – | `cannot use "kein int"` |
| 8 | d-check nicht abgelegt | 2 | 2 | – | `d-check · Soll: anwesend · Ist: fehlt` |

Zwei Werte in einer Zelle stehen für den Einzellauf und den Lauf mit `-j8`. Der `GOMODCACHE` blieb in allen Fällen
leer.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `repo.mk` | geprüft, ohne Befund. Der Kommentar trifft zu, die Reihenfolge der Gate-Kette ist unverändert |
| `AGENTS.md`, `.d-check.yml` | geprüft, ohne Befund |
| `harness/` | Gate-Index geprüft, ohne Befund. Die Aussagen zu `make -j` in Fragment und Sensor-Datei bleiben richtig |
| `spec/` | SPEC-113 geprüft, ohne Befund |
| `docs/plan/` | geändertes Feld im Slice-Plan geprüft, ohne Befund |

Nicht geprüft: wie im Vorlauf linux/arm64, ein echter Wechsel der Go-Installation, ein erneuter Lauf von
`ai-harness-init`, `make dcheck-fetch` und `make selbstpruefung`.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 0 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Hinweis

## Verdikt

**Merge-blockierend:** nein.

**Übergabe:** Der Slice kann zum Verifier. G-5 geht an `slice-fundament-core`, G-6 braucht keine Aktion. Der Report ist
ein Lauf-Beleg und ersetzt keine Verifikation gegen die DoD.
