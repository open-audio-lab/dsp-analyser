# Review-Report: slice-fundament-importregeln, dritter Lauf — 2026-12-31

**Review-Art:** Code — Nachprüfung der Befunde R-10 bis R-13 und Prüfung der Behebung auf neue Fehler.

**Gegenstand:** `slice-fundament-importregeln`, Diff `23284bb..d90a637`, Commit `d90a637`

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

- Plan `slice-fundament-importregeln`, Reports der beiden Vorläufe
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), SPEC-113 und SPEC-114
- `AGENTS.md` (Hard Rules)

---

## Status der Befunde aus dem Vorlauf

| ID | Status | Beleg |
|---|---|---|
| R-10 | behoben | Fall 14: Jede andere Schreibweise der `module`-Direktive bricht den Lauf ab. `TestModulpfad` hält die Formen fest, auch eine doppelte und eine fehlende Direktive |
| R-11 | behoben | `harness/sensors/arch-check.md` · „oder über eine Datei `go.work`, fällt nur im Review auf“. Fall 15 bestätigt die Grenze |
| R-12 | behoben | Der Satz zum gemeinsamen Code zweier Adapter ist gestrichen |
| R-13 | behoben | SPEC-113 · „außerhalb der Ablagen der Werkzeuge“, SPEC-114 · „Ausgenommen sind die Ablagen der Werkzeuge“ |

## Findings

Keine neuen Findings. Maßgeblich ist das **§Output-Schema des Reviewer-Skills**
(`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill).

## Erprobung

Klon von `d90a637` außerhalb des Arbeitsbaums, linux/amd64, GNU Make 4.3, Go 1.27.5, a-check 0.27.0. Die Nummern
folgen den Vorläufen. `make` meldet Fehler eines Rezepts mit Exitcode 2.

| Nr. | Fall | `make gates` |
|---|---|---|
| 1 | Unveränderter Stand, einzeln und mit `-j8` | je 0 |
| 7 | Modell importiert `.harness/lib`, dieses `services/analyse` | 2, `Import außerhalb von src/` |
| 14 | Wie 7, Modulpfad in Anführungszeichen, im Block, im Block mit Anführungszeichen, hinter einem Tabulator oder mit Kommentar | je 2, `go.mod enthält nicht genau eine Zeile der Form` |
| 14 | Wie 7, Modulpfad in Backticks | 2, der Build lehnt die Datei ab: `invalid quoted string` |
| 15 | `go.work` bindet `.harness/lib` als eigenes Modul ein | 0, wie als Grenze genannt |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/bootstrap` | geprüft, ohne Befund. Der Kommentar zu `modulpfad` entspricht dem Verhalten |
| `harness/sensors` | geänderte Stellen geprüft, ohne Befund |
| `spec/specification.md` | geänderte Einträge geprüft, ohne Befund |
| `docs/reviews/` | Die Reports der Vorläufe sind unverändert |

Nicht geprüft: die noch nicht committeten Änderungen im Arbeitsbaum an READMEs, Slice-Plan, Register und
Verifikation, dazu dieselben Punkte wie im Vorlauf (linux/arm64, andere Make-Versionen, `ai-harness-init`,
`make selbstpruefung`, Herkunft des Digests). Die Formatierung nach `gofmt` ist nur gelesen.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 0 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** keine

## Verdikt

**Merge-blockierend:** nein. R-1 bis R-13 sind erledigt.

**Übergabe:** Der Code-Stand `d90a637` geht an den Verifier. Der Report ist ein Lauf-Beleg und ersetzt keine
Verifikation gegen die DoD.
