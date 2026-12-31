# Review-Report: slice-fundament-linter, zweiter Lauf — 2026-12-31

**Review-Art:** Code — Nachprüfung der Befunde R-1 bis R-9 und Prüfung der Behebung gegen Plan, Entscheidungen, harte
Regeln und Konventionen.

**Gegenstand:** `slice-fundament-linter`, Diff `712b60a..3e13643`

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

- Plan `slice-fundament-linter`, Report des Vorlaufs
- [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md), [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md),
  [ADR-0007](../plan/adr/0007-installierter-linter.md)
- [LH-QA-06](../../spec/lastenheft.md#lh-qa-06--wartbarkeit),
  [LH-RB-02](../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build)
- SPEC-115, `harness/conventions.md`, `AGENTS.md` (Hard Rules)
- Vorgabe aus dem Auftrag: Erzeugte Go-Dateien sind ein Befund, das Repo enthält keine
- Quelltext der Linter in golangci-lint 2.15.0, soweit er Kommentare auswertet

---

## Stand der Befunde aus dem ersten Lauf

| ID | Stand | Beleg |
|---|---|---|
| R-1 | behoben | `//line` und `/*line` sind ein Befund, alle drei früheren Fälle rot |
| R-2 | teilweise | `Code generated … DO NOT EDIT.` ist vorn und hinten in der Datei ein Befund, SPEC-115 und Sensor-Seite sind angepasst. Eine zweite Kennzeichnung fehlt, siehe S-1 |
| R-3 | behoben | Umbenannter Import, Punkt-Import und Funktion als Wert werden gemeldet. Nebenwirkung siehe S-2 |
| R-4 | behoben | `generic` ist entfernt, die fehlenden Einträge nennt ein Kommentar der Klasse Grenze |
| R-5 | behoben | Skriptkopf und Sensor-Seite nennen 2, das Skript endet mit 2 |
| R-6 | behoben | Unlesbare Datei unter `testdata` endet mit 2 |
| R-7 | behoben | `"http://lint:8080/x"` und `// Nolint-Direktiven …` sind kein Befund mehr. Die Zeichenkette `"//nolint"` bleibt einer, die Sensor-Seite nennt das |
| R-8 | behoben | `AGENTS.md` §3.1 trägt den früheren Wortlaut |
| R-9 | behoben | Ein Link auf eine Datei mit Direktive ist ein Befund, ein toter Link endet mit 2 |

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| S-1 | HIGH | Die Zeile `// Created by cgo - DO NOT EDIT` gilt `unused` und einem Teil der Regeln von `staticcheck` ebenfalls als Kennzeichnung erzeugter Dateien. Das Suchmuster kennt sie nicht. Eine unbenutzte Funktion bleibt damit bei grünem Lauf unbemerkt | `AGENTS.md` §3.2, SPEC-115 „oder die Datei als erzeugt kennzeichnet“ | `tools/harness/lint.sh` · „code generated .*do not edit“ | ja; Fall 3 | Prüfumfang kleiner als zugesagt |
| S-2 | LOW | Seit `analyze-types` meldet `forbidigo` in `src/bootstrap` auch `sys.Stdout` nach `import sys "os"`. Die Ausnahme verlangt den Text `os.Std…` und greift dann nicht. Die ADR erlaubt den Zugriff dort | [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) „Ausnahmen“ | `.golangci.yml` · „text: os\.Std(out\|err)“ | ja; Fall 5 | Regeldatei weicht von Quelle ab |
| S-3 | LOW | Zwei weitere Angaben im Quelltext nehmen `unused` den Befund, ohne dass Skript oder Sensor-Seite sie nennen: `//go:linkname` mit zwei Namen und `import "C"` in derselben Datei. Beide haben eine eigene Aufgabe im Bau, die Zusage „kein Kommentar“ gilt trotzdem nicht ohne Einschränkung | SPEC-115 „kein Kommentar … Befunde unterdrückt“ | `harness/sensors/lint.md` · „Grenze — was das Grün nicht abdeckt“ | ja; Fall 6 | Prüfumfang kleiner als zugesagt |
| S-4 | LOW | Eine Zeile `ignore ./src/hexagon/model` in `go.mod` nimmt Pakete aus `./...`. Sie lassen sich weiter importieren und werden dann übersetzt, der Linter liest sie nicht. Der Fall bestand schon in `712b60a` und fehlte im ersten Report | SPEC-115 „Prüft alle Go-Pakete des Moduls“ | `harness/sensors/lint.md` · „Dateien, die Go beim Bauen übergeht.“ | ja; Fall 7 | Prüfumfang kleiner als zugesagt |

### Folge und Vorschlag

Die Vorschläge stehen auf Wunsch des Auftrags hier, getrennt vom Befund. Der Implementer entscheidet.

| ID | Folge | Vorschlag |
|---|---|---|
| S-1 | Ein handgeschriebener Kommentar unterdrückt Befunde. Der Fall ist unwahrscheinlich, er steht als HIGH, weil er derselbe Verstoß ist wie R-2 | Die Zeile ins Suchmuster und auf die Sensor-Seite aufnehmen |
| S-2 | Ein zulässiger Zugriff wird rot. Der Fehlalarm ist laut und mit dem üblichen Import vermeidbar | Ausnahme an den Meldungstext statt an den Namen im Quelltext binden |
| S-3 | Heute keine, das Repo verwendet beides nicht. Mit dem ersten Adapter für eine native Bibliothek entfällt `unused` in dessen Dateien | Beide Fälle unter „Grenze“ nennen |
| S-4 | Eine Änderung in `go.mod` verkleinert den Prüfumfang still, auch für `make build` und `make test` | Unter „Grenze“ nennen oder `ignore` in `go.mod` abweisen |

## Erprobung

Kopien von `3e13643` außerhalb des Arbeitsbaums, linux/amd64, GNU Make 4.3, Go 1.27.5, golangci-lint 2.15.0, eigener
Zwischenspeicher je Kopie. Aufruf über `make lint`, wenn nichts anderes steht. `make` meldet Fehler eines Rezepts mit
Exitcode 2.

| Nr. | Fall | Ergebnis |
|---|---|---|
| 1 | Unveränderter Stand: `make lint`, `make -j8 gates` | je 0 |
| 2 | `//line` auf `a_test.go`, auf `src/bootstrap/` und auf `.y`, dazu `/*line`. `Code generated … DO NOT EDIT.` lang und kurz, vorn und hinten | immer 2, die Suche nennt Datei und Zeile |
| 3 | Unbenutzte Funktion und `for _ = range`, je mit und ohne `// Created by cgo - DO NOT EDIT` | ohne Zeile 2, mit Zeile je **0**, für die unbenutzte Funktion auch bei `make test arch-check build`. `revive` und SA4024 melden weiter |
| 4 | 18 Schreibweisen von Direktiven, fünf harmlose Texte, dazu Formen am Rand wie `//nolint-ireturn` und `//gocyclo: ignore` | Alle 18 gemeldet. Von den Texten nur die Zeichenkette `"//nolint"`. `//gocyclo: ignore` nimmt nur den Befund von `gocyclo` weg, `cyclop` meldet dieselbe Funktion mit derselben Schwelle |
| 5 | `fmt` und `os` direkt, umbenannt, als Punkt-Import und als Wert, `print`, `println`, `os.NewFile`, Beispielfunktion, Testfunktion | Im Modell alle Verbote gemeldet, `os.NewFile` und die Beispielfunktion wie dokumentiert nicht. In `src/bootstrap` ist `os.Stdout` grün, `sys.Stdout` **2** |
| 6 | Unbenutzte Funktion mit `//go:linkname unbenutzt probe.anders` und in einer Datei mit `import "C"` | mit `linkname` **0**, auch `make build` ist grün. Mit cgo fehlt der Befund von `unused`, `revive` und S1005 melden weiter |
| 7 | `ignore ./src/hexagon/model` in `go.mod`, ein Test in `src/bootstrap` importiert ein Paket daraus mit einer Paketvariablen | `make lint`, `make test`, `make build` und `make arch-check` je **0** |
| 8 | Typparameter als Rückgabe, fremdes Modul mit und ohne `// indirect` | je 2 mit `ireturn` und `gomodguard_v2` |
| 9 | Link auf Datei mit Direktive, toter Link, unlesbare Datei unter `testdata`, Dateiname mit Zeilenumbruch, `go 1.28.0` mit direktem Aufruf | immer rot. Ausgang des Skripts 1 beim ersten Fall, sonst 2 |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `.golangci.yml` | `analyze-types`, `ireturn` und der Kommentar zu den fehlenden Einträgen ohne Befund. Befund S-2 |
| `tools/harness/lint.sh` | Trennung von Dateiliste und Suche, Ausgänge und Kopfkommentar ohne Befund. Befund S-1 |
| `harness/sensors/lint.md` | Verbote, Grenze zu Umwegen und Tabelle der Ausgänge stimmen mit dem Verhalten überein. Befunde S-3 und S-4 |
| `AGENTS.md` | geprüft, ohne Befund |
| `spec/` | SPEC-115 Befunde S-1, S-3 und S-4 |
| `docs/reviews/` | Der erste Report ist unverändert abgelegt. Der Bericht des Verifiers wurde nicht bewertet |

Nicht geprüft: linux/arm64 und andere Make-Versionen als 4.3. Kommentare, die Linter auswerten, wurden im Quelltext der
aktiven Linter gesucht, nicht in jeder ihrer Abhängigkeiten. Die Lücken des ersten Reports bestehen weiter.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 1 |
| MEDIUM | 0 |
| LOW | 3 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Prüfumfang kleiner als zugesagt · Regeldatei weicht von Quelle ab

## Verdikt

**Merge-blockierend:** ja, wegen S-1. Alle übrigen Befunde des ersten Laufs sind behoben.

**Nachtrag:** Während des Laufs lagen im Arbeitsbaum Änderungen an `.golangci.yml`, `tools/harness/lint.sh` und der
Sensor-Seite, die nicht zum geprüften Diff gehören und nicht committet waren. In einer Kopie mit den beiden ersten
Dateien war Fall 3 rot und `sys.Stdout` in `src/bootstrap` grün, `fmt.Println` dort und `sys.Stdout` im Modell blieben
rot. Mit diesem Stand sind S-1 und S-2 behoben, sobald er unverändert committet ist.

**Übergabe:** S-1 bis S-4 gehen an den Implementer. Für S-1 und S-2 genügt eine Nachprüfung der Fälle 3 und 5. Die
Finding-Klassen gehen in die Slice-Closure §7. Der Report ist ein Lauf-Beleg und ersetzt keine Verifikation gegen die
DoD.
