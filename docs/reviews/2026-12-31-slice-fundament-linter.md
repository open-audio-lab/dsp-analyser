# Review-Report: slice-fundament-linter — 2026-12-31

**Review-Art:** Code — gegen Plan, Entscheidungen, harte Regeln und Konventionen, dazu eine Erprobung des neuen Gates.

**Gegenstand:** `slice-fundament-linter`, Diff `d7d0914..712b60a`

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

- Plan `slice-fundament-linter`
- [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md), [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md),
  [ADR-0007](../plan/adr/0007-installierter-linter.md)
- [LH-QA-06](../../spec/lastenheft.md#lh-qa-06--wartbarkeit),
  [LH-RB-02](../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build)
- SPEC-112 bis SPEC-115, `harness/conventions.md`
- `AGENTS.md` (Hard Rules)
- Quelltext von golangci-lint 2.15.0 und seinen Linter-Modulen, soweit er Direktiven auswertet

---

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| R-1 | HIGH | Ein Kommentar `//line` nach der Paketzeile unterdrückt Befunde, und die Suche kennt ihn nicht. Er gibt dem folgenden Code einen anderen Dateinamen. Mit `a_test.go` greifen die Ausnahmen für Tests, mit einem Pfad unter `src/bootstrap/` die Ausnahme für `os.Stdout`. Bei einer Endung ungleich `.go` entfallen Befunde mehrerer Linter | `AGENTS.md` §3.2, [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) „Ausnahmen“, SPEC-115 | `tools/harness/lint.sh` · „Diese Direktiven werten golangci-lint und seine Linter aus.“ | ja; Fälle 5 bis 7 | Prüfumfang kleiner als zugesagt |
| R-2 | HIGH | Eine Zeile `// Code generated … DO NOT EDIT.` schaltet in ihrer Datei alle Regeln von `revive` und den Linter `unused` ab, auch am Dateiende. `generated: disable` wirkt nur auf den Filter von golangci-lint, nicht auf die Linter selbst. Die Suche meldet die Zeile nicht | `AGENTS.md` §3.2, SPEC-115 „einschließlich Testdateien und erzeugter Dateien“ | `.golangci.yml` · „Auch erzeugte Dateien werden geprueft.“ und `harness/sensors/lint.md` · „auch Testdateien und erzeugte Dateien“ | ja; Fall 8 | Prüfumfang kleiner als zugesagt |
| R-3 | MEDIUM | Die Verbote von `forbidigo` vergleichen nur den Text im Quelltext. Mit einem umbenannten Import, etwa `import f "fmt"` und `f.Println`, bleibt der Lauf grün, ebenso bei `os.Stdout`. Die Sensor-Seite nennt diese Grenze nicht | [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) „Verbote von `forbidigo`“ | `.golangci.yml` · „pattern: ^fmt\.Print(f\|ln)?$“ | ja; Fall 9 | Prüfumfang kleiner als zugesagt |
| R-4 | LOW | Drei Abweichungen von der ADR sind nirgends benannt. Unter `ireturn` fehlt der Modulvertrag. Die Ausnahme für die Pakete der Vertragstests fehlt. Unter `ireturn` steht `generic`, das weder die ADR noch die Vorgabe des Linters enthält | [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) „Ausnahmen“ | `.golangci.yml` · „- generic“ | ja; Fall 10 | Regeldatei weicht von Quelle ab |
| R-5 | LOW | Bei einer zu alten Go-Sprachversion endet das Skript mit 2, nicht mit 3. Schon die Schemaprüfung bricht ab, und ihr Fehler wird immer zu 2 | Maintainability | `tools/harness/lint.sh` · „etwa 3 bei einer zu alten Go-Sprachversion“ und `harness/sensors/lint.md` · „etwa 3 bei einer zu alten Go-Sprachversion“ | ja; Fall 12 | Aussage widerspricht Verhalten |
| R-6 | LOW | Ein Fehler von `grep` ist von „kein Treffer“ nicht zu unterscheiden, `find` meldet beide Male 1. Eine nicht lesbare Datei mit `//nolint` unter `testdata` führt zu Exitcode 0 | Maintainability | `tools/harness/lint.sh` · „find meldet 1, wenn grep nichts findet.“ | ja; Fall 13 | Fehler als Erfolg gewertet |
| R-7 | LOW | Die Suche unterscheidet Kommentare nicht von anderem Text. Sie meldet die Zeichenkette `"http://lint:8080/x"`, die Zeichenkette `"//nolint"` und den Satz `// Nolint-Direktiven sind verboten.` als Unterdrückung. Skript und Sensor-Seite sprechen nur von Kommentaren und Direktiven | Maintainability | `harness/sensors/lint.md` · „Verboten sind alle Direktiven, die golangci-lint oder seine Linter auswerten“ | ja; Fall 4 | Aussage widerspricht Verhalten |
| R-8 | LOW | Der Zusatz macht aus einem Verbot ohne Bedingung eines mit Zweck. Nach dem Wortlaut ist ein Paketmanager am Host zulässig, solange kein roter Lauf der Anlass ist. Weder der Plan noch [ADR-0007](../plan/adr/0007-installierter-linter.md) verlangt das | `AGENTS.md` §3.1 | `AGENTS.md` · „um einen roten Lauf zu beheben“ | nein | Harte Regel im Wortlaut gelockert |
| R-9 | INFO | Die Suche folgt keinen symbolischen Links. Ein Link `a.go` auf eine Datei mit Direktive erreicht den Linter ungeprüft. `make gates` bleibt unter `src/` rot, weil `make test` Links dort abweist | SPEC-115 | `tools/harness/lint.sh` · „-type f -name '*.go'“ | ja; Fall 14 | Prüfumfang kleiner als zugesagt |

### Folge und Vorschlag

Die Vorschläge stehen auf Wunsch des Auftrags hier, getrennt vom Befund. Der Implementer entscheidet.

| ID | Folge | Vorschlag |
|---|---|---|
| R-1 | Eine Ausnahme im Quelltext bleibt bei grünem Gate möglich. Das Ziel des Slice ist damit nicht erreicht | `//line` und `/*line` in die Suche aufnehmen und auf der Sensor-Seite nennen |
| R-2 | Ein handgeschriebener Kommentar nimmt eine Datei aus 25 vereinbarten Regeln. Drei Texte sagen das Gegenteil | Die Kopfzeile abweisen, solange das Repo keinen erzeugten Go-Code führt, oder die Grenze in SPEC-115, Profil und Sensor-Seite nennen. Die zweite Lösung lässt den Weg offen und braucht eine Entscheidung |
| R-3 | Ein Dienst schreibt auf die Standardausgabe, ohne dass ein Gate es meldet | `analyze-types` von `forbidigo` erproben, sonst die Grenze auf der Sensor-Seite nennen |
| R-4 | Die erste Zustandsfabrik und der erste Vertragstest werden rot, obwohl die ADR sie zulässt. `generic` lässt eine Rückgabe zu, die niemand entschieden hat | Die zwei noch fehlenden Ausnahmen als offen benennen, bis die Pakete bestehen. `generic` streichen oder begründen |
| R-5 | Wer den Exitcode auswertet, sucht den Fehler im Profil | Beispiel streichen oder den Fall unter 2 führen |
| R-6 | Der Fall ist selten, weil git keine Leserechte speichert. Der Kommentar deckt ihn trotzdem nicht ab | Dateiliste und Suche trennen und den Ausgang von `grep` auswerten |
| R-7 | Der Fehlalarm ist laut und umgehbar, die Meldung erklärt ihn aber nicht | Auf der Sensor-Seite nennen, dass die Suche Text liest. Für `lint:` genügt der Anfang mit `//lint:ignore` und `//lint:file-ignore` |
| R-8 | Ein Agent kann die Regel enger lesen, als sie gemeint ist | Alten Wortlaut behalten. Dass der Host golangci-lint mitbringt, sagt der neue Absatz schon |
| R-9 | Nur der Einzelaufruf ist betroffen | keiner nötig |

## Erprobung

Kopien von `712b60a` außerhalb des Arbeitsbaums, linux/amd64, GNU Make 4.3, Go 1.27.5, golangci-lint 2.15.0, eigener
Zwischenspeicher je Kopie. Aufruf über `make lint`, wenn nichts anderes steht. `make` meldet Fehler eines Rezepts mit
Exitcode 2.

| Nr. | Fall | Ergebnis |
|---|---|---|
| 1 | Unveränderter Stand: `make lint`, `make gates`, `make -j8 gates`, `make -j8 lint`, dazu `make lint` ohne Netz | je 0 |
| 2 | Abgleich von `.golangci.yml` mit den Listen aus [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) | 29 Linter und 25 Regeln von `revive` stimmen überein, die Schwellen ebenso |
| 3 | Eine Datei mit Verstößen gegen das Profil, dazu Grenzwerte | 27 Linter melden, `gomodguard_v2` in Fall 11 und `nolintlint` in Fall 14. Grün bei 15 Verzweigungen, 60 Anweisungen, 100 Zeilen im Rumpf und 10 Methoden, rot jeweils eins darüber |
| 4 | 20 Schreibweisen von Direktiven, dazu drei harmlose Texte | Alle wirksamen Formen gemeldet, auch mit Tabulator, drittem Schrägstrich, Großschrift und CR. Drei Blockkommentare meldet die Suche nicht, sie unterdrücken auch nichts. Die drei harmlosen Texte werden gemeldet (R-7) |
| 5 | Funktion mit Komplexität 26, davor `//line a_test.go:1` | ohne Kommentar 2 mit `cyclop`, `gocognit`, `gocyclo`, mit Kommentar **0** |
| 6 | `os.Stdout` in `src/hexagon/model`, davor `//line ../../../bootstrap/x.go:1` | ohne Kommentar 2 mit `forbidigo`, mit Kommentar **0** |
| 7 | Ungeprüfter Fehler von `os.Remove`, davor `//line a.y:1` | ohne Kommentar 2 mit `errcheck`, mit Kommentar **0**. In einer größeren Datei fehlten auch `revive`, `gocognit` und `gocyclo`, andere Linter meldeten weiter |
| 8 | Datei mit fünf Befunden von `revive` und einem von `unused`, dazu `// Code generated by hand. DO NOT EDIT.` am Anfang oder am Ende | ohne Zeile 2, mit Zeile beide Male **0** |
| 9 | `fmt.Println` und `os.Stdout`, direkt und über einen umbenannten Import | direkt 2, umbenannt **0**. In `src/bootstrap` ist `os.Stdout` erlaubt, `fmt.Println` nicht |
| 10 | Konstruktor gibt eine Schnittstelle zurück, einmal aus `ports/driven`, einmal aus `src/hexagon/model` | Port 0, Modell 2 mit `ireturn` |
| 11 | Fremdes Modul über `replace`, mit der Freigabeliste und mit leerer Liste | mit Liste 2 mit `gomodguard_v2`, leer 0. Der Kommentar zum eigenen Modul trifft zu |
| 12 | Attrappe mit anderer Version, anderer Prüfsumme und ohne Prüfsumme. Programm fehlt. Pin geändert oder in falscher Form. Inventar abweichend. Profil leer oder mit unbekanntem Schlüssel. Syntax- und Typfehler. `go 1.28.0` mit direktem Aufruf des Skripts | immer rot, der Linter startet bei keiner Abweichung der Herkunft. Eine Prüfsumme aus der Umgebung wirkt nicht. Bei 1.28 endet das Skript mit **2** |
| 13 | Datei ohne Leserecht im Paket und unter `testdata`, Verzeichnis ohne Leserecht | Paket 2, `testdata` **0** mit einer Fehlerzeile von `grep`, Verzeichnis 2 |
| 14 | Link `a.go` auf eine Datei mit `//nolint:all` | nur `nolintlint` meldet, die Suche nicht. `make test` ist rot |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `.golangci.yml` | Linter, Schwellen, Regeln, Verbote, Freigabeliste und Ausnahmen für Tests und `src/bootstrap` entsprechen der ADR. `allow-parallel-runners` und der Eintrag des eigenen Moduls sind im Kommentar begründet. Befunde R-2 bis R-4 |
| `golangci-lint.mk`, `repo.mk` | Reihenfolge, Einzelaufruf und `-j` ohne Befund. Beide Umgebungsprüfungen laufen vor dem Linter |
| `tools/harness` | Herkunftsprüfung, Inventar und Pin-Liste ohne Befund. Befunde R-1, R-5, R-6, R-7 und R-9 |
| `src/bootstrap` | Die Liste der ausgenommenen Verzeichnisse ist inhaltlich gleich und keine Paketvariable mehr, ohne Befund |
| `harness/` | Gate-Index, `environment-check.md` und `pin-check.md` stimmen mit dem Verhalten überein. `lint.md` Befunde R-1, R-2, R-5 und R-7 |
| `AGENTS.md` | §3.2 stimmt bis auf R-1 und R-2. §3.1 Befund R-8 |
| `README.md`, `README.de.md` | geprüft, ohne Befund |
| `spec/` | SPEC-115 Befunde R-1 und R-2. Kein Netz nötig trifft zu, das Schema liegt im Programm. Historie ohne Befund |
| `docs/plan/` | Annahme von [ADR-0007](../plan/adr/0007-installierter-linter.md), Index und geänderter Slice-Plan geprüft, ohne Befund |

Nicht geprüft: Ausführung auf linux/arm64, andere Make-Versionen als 4.3, die Herkunft der Prüfsumme bei
`sum.golang.org`, das Verhalten eines Archivs der Veröffentlichung (nur als Attrappe). Von den 25 Regeln von `revive`
wurden mindestens vier ausgelöst, die übrigen nur mit der Liste verglichen. Die Grenzwerte von `gocognit`, `nestif`,
`maintidx` und `dupl` wurden nicht einzeln erprobt.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 2 |
| MEDIUM | 1 |
| LOW | 5 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Prüfumfang kleiner als zugesagt · Regeldatei weicht von Quelle ab ·
Aussage widerspricht Verhalten · Fehler als Erfolg gewertet · Harte Regel im Wortlaut gelockert

Die Klassen „Prüfumfang kleiner als zugesagt“, „Regeldatei weicht von Quelle ab“ und „Aussage widerspricht Verhalten“
standen schon im Report zu `slice-fundament-importregeln` vom selben Tag.

## Verdikt

**Merge-blockierend:** ja, wegen R-1 bis R-3.

**Übergabe:** Alle Findings gehen an den Implementer. Soll erzeugter Go-Code zulässig bleiben, geht R-2 vorher an den
Architect. Nach der Behebung folgt ein zweites Review, dann der Verifier. Die Finding-Klassen gehen in die
Slice-Closure §7. Der Report ist ein Lauf-Beleg und ersetzt keine Verifikation gegen die DoD.
