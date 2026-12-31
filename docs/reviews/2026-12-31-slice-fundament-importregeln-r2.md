# Review-Report: slice-fundament-importregeln, zweiter Lauf — 2026-12-31

**Review-Art:** Code — Nachprüfung der Befunde R-1 bis R-9 und Prüfung der Behebung gegen Plan, Entscheidungen, harte
Regeln und Konventionen.

**Gegenstand:** `slice-fundament-importregeln`, Diff `e05429b..23284bb`, Commits `cc6301e` und `23284bb`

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

- Plan `slice-fundament-importregeln`, Report des Vorlaufs
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md),
  [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- [LH-QA-06](../../spec/lastenheft.md#lh-qa-06--wartbarkeit), Architektur §1, §2 und die Port-Aussagen der übrigen
  Abschnitte, SPEC-044, SPEC-113 und SPEC-114
- `AGENTS.md` (Hard Rules)

---

## Status der Befunde aus dem Vorlauf

| ID | Status | Beleg |
|---|---|---|
| R-1 | behoben | SPEC-114 nennt keine `ARC-*`-Kennung mehr, die Spezifikation enthält keine |
| R-2 | behoben | Fall 5: `make gates` endet mit 2. Ausgenommen sind nur noch die Ablagen aus `.a-check.yml` und `.git`, jeweils ab der Wurzel. Ein Test belegt die Auswahl |
| R-3 | behoben für die gemeldeten Wege, `replace` als Grenze genannt | Fälle 7 und 8: Import aus `.harness/` und Verzeichnis-Link enden mit 2. Neue Wege stehen in R-10 und R-11 |
| R-4 | behoben | Beide Tabellen in Architektur §2 ergeben zusammen genau die Kanten der Regeldatei, siehe Fall 3 |
| R-5 | behoben | `repo.mk` · „Ein Rezept nennt ein geholtes Werkzeug mit seinem Pfad“ |
| R-6 | behoben | `harness/README.md` · „Tests von Umgebung und Importen“ |
| R-7 | behoben | Die Sensor-Seite nennt die Regel für Adapter und die Prüfung erzeugter Dateien. Zum neuen Zusatzsatz siehe R-12 |
| R-8 | behoben | Fall 9: `arch-check: .harness/state/bin/a-check fehlt, Abhilfe: make acheck-fetch` |
| R-9 | behoben | Fall 12: Ein nicht anlegbares oder nicht beschreibbares Verzeichnis endet mit 2, ein Abbruch beim Entpacken mit 1 und Meldung |

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills**. Bei Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| R-10 | MEDIUM | Der Test liest den Modulpfad nur in der Form `module <pfad>` richtig. Steht der Pfad in Anführungszeichen oder in einem Block `module ( … )`, was Go beides annimmt, liefert er einen falschen Wert statt eines Fehlers. Kein Import gilt dann als projektintern, und der Umweg aus R-3 bleibt bei grünem `make gates` unbemerkt | SPEC-113 „Importe innerhalb des Projekts zeigen auf Pakete unter `src/`“ | `src/bootstrap/importziel_test.go` · „len(felder) == 2 && felder[0] == "module"“ | ja; Fall 14 | Prüfung entfällt ohne Meldung |
| R-11 | LOW | Die Grenze nennt nur `replace` in `go.mod`. Eine Datei `go.work` bindet ein lokales Verzeichnis ohne `replace` ein und öffnet denselben Umweg | Maintainability | `harness/sensors/arch-check.md` · „Ein Umweg über `replace` auf ein lokales Verzeichnis“ | ja; Fall 15 | Prüfumfang kleiner als zugesagt |
| R-12 | LOW | Der Satz legt fest, wohin gemeinsamer Code zweier Adapter gehört. Die Regel steht in keiner höheren Quelle. Architektur §2 beschreibt das Modell als Fachtypen und Zustandswerte und die Ports als Verträge, technischer Adaptercode passt zu keinem von beiden | `AGENTS.md` §1 und §2, Architektur §2 | `harness/sensors/arch-check.md` · „Gemeinsamer Code zweier Adapter gehört in Modell oder Ports“ | nein | Regel ohne Quelle |
| R-13 | INFO | SPEC-113 sagt „für jede Go-Datei“, SPEC-114 „eine Go-Datei ohne Schicht“. Beide Prüfungen lassen die drei Ablagen der Werkzeuge aus, nur die Sensor-Seite nennt das. Den direkten Import eines projektinternen Pakets von dort weist der neue Test ab | SPEC-113, SPEC-114 | `spec/specification.md` · „lässt für jede Go-Datei nur Importe in den Formen zu“ | nein | Aussage widerspricht Verhalten |

### Folge und Vorschlag

Die Vorschläge stehen auf Wunsch des Auftrags hier, getrennt vom Befund. Der Implementer entscheidet.

| ID | Folge | Vorschlag |
|---|---|---|
| R-10 | Eine Umformung von `go.mod` schaltet die Prüfung still ab. Der Fall ist selten und im Diff sichtbar. MEDIUM steht er, weil die Prüfung dabei grün bleibt statt abzubrechen | Nur die eine Schreibweise zulassen und sonst abbrechen, mit Gegenproben für beide Formen |
| R-11 | Das Review achtet auf `go.mod` und übersieht `go.work` | `go.work` in der Grenze nennen oder die Datei im Test abweisen |
| R-12 | Der nächste zweite Adapter legt technischen Code ins Modell und beruft sich auf die Sensor-Seite | Satz streichen oder die Frage in Architektur oder ADR entscheiden |
| R-13 | Gering | Ausnahme in SPEC-113 und SPEC-114 nennen |

### Beurteilung der Grenze `replace`

Die Nennung genügt für diesen Slice. Der Umweg braucht eine sichtbare Änderung an `go.mod`, und a-check gibt dazu den
Hinweis `0 von 1 Import-Symbolen lösen auf eine Schicht auf`. [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
verlangt für jedes fremde Modul einen Eintrag in einer Freigabeliste und eine ADR. Ob das Lint-Profil auch ein lokales
`replace` meldet, ist nicht erprobt. Der Plan `slice-fundament-linter` nennt keine Gegenprobe dafür.

## Erprobung

Klone von `23284bb` außerhalb des Arbeitsbaums, linux/amd64, GNU Make 4.3, Go 1.27.5, a-check 0.27.0. Die Nummern 1
bis 12 folgen dem Vorlauf. `make` meldet Fehler eines Rezepts mit Exitcode 2.

| Nr. | Fall | Ergebnis |
|---|---|---|
| 1 | Unveränderter Stand, `make gates` und `make -j8 gates` | je 0 |
| 3 | Alle 225 Paare der 15 Bereiche, je als Code und Testdatei, gegen eine Abschrift der neuen Tabellen | Einzige Abweichung sind Importe zwischen Adaptern derselben Gruppe, wie auf der Sensor-Seite genannt |
| 5 | Backtick-Import in `src/hexagon/model/.xy` | `make gates` 2, `unzulässige Importform` |
| 7 | Modell importiert `.harness/lib`, dieses `services/analyse` | `make gates` 2, `Import außerhalb von src/` |
| 8 | Verzeichnis-Link unter `src/` nach `.tmp/`, dann `src` selbst als Link | je 2, `symbolischer Link unter src/` |
| 8 | Umweg über `replace` in `go.mod` | **0**, wie als Grenze genannt |
| 9 | Fremdes a-check im `PATH` mit und ohne Ablage, Ablage meldet 0.1.0 | Mit Ablage 0. Ohne Ablage 2 mit Abhilfe. Falsche Version: `Soll 0.27.0, Ist 0.1.0` |
| 12 | `acheck-fetch.sh` mit den Störungen des Vorlaufs, dazu ein vorhandenes, nicht beschreibbares Verzeichnis | 2 bei Aufruf, Host, Netz und Ablage, 1 bei veränderten Dateien und beim Entpacken. Die vorhandene Ablage blieb unverändert, Reste blieben keine |
| 14 | Wie 7, in `go.mod` steht der Modulpfad in Anführungszeichen oder im Block | je **0**. Mit Kommentar hinter dem Pfad bricht der Test ab, der Lauf wird rot |
| 15 | `go.work` bindet `.harness/lib` als eigenes Modul ein, das Modell importiert es | **0**. Ohne `go.work` scheitert der Build |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `spec/architecture.md` | geprüft, ohne Befund. Die Tabellen sind eindeutig und widersprechen sich nicht. In der Porttabelle in §2 und den übrigen Stellen zu Ports fand sich kein Portzugriff der sechs Dienste ohne Portgruppe |
| `.a-check.yml` | geprüft, ohne Befund. Kanten unverändert, Ausnahmen gleich der Liste im Test |
| `src/bootstrap` | Dateiauswahl, Links und relative Importe ohne Befund. Die Prüfung der Importform ist bis auf die Auswahl unverändert. Befund R-10 |
| `a-check.mk`, `repo.mk`, `tools/harness` | geprüft, ohne Befund |
| `harness/` | Gate-Index ohne Befund. Befunde R-11 und R-12 |
| `spec/specification.md` | Verweise auf die Architektur ohne Befund. Hinweis R-13 |
| `docs/plan/` | geänderte Zeilen im Slice-Plan geprüft, ohne Befund |

Nicht geprüft: Ausführung auf linux/arm64, andere Make-Versionen als 4.3, ein erneuter Lauf von `ai-harness-init`,
`make selbstpruefung` und die Herkunft des Digests aus den Release-Notes. Die 70 Schreibweisen des Vorlaufs und die
Ablage für arm64 liefen nicht erneut, weil Ausdrücke, Auswahl der Architektur und a-check gleich geblieben sind. Die
Formatierung nach `gofmt` ist nur gelesen.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 2 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Prüfung entfällt ohne Meldung · Prüfumfang kleiner als zugesagt · Regel ohne Quelle ·
Aussage widerspricht Verhalten

## Verdikt

**Merge-blockierend:** ja, wegen R-10. Die Befunde R-1 bis R-9 sind erledigt.

**Übergabe:** R-10 bis R-13 gehen an den Implementer. Danach genügt eine Nachprüfung von R-10 mit Fall 14, dann folgt
der Verifier. Die Finding-Klassen gehen in die Slice-Closure §7. Der Report ist ein Lauf-Beleg und ersetzt keine
Verifikation gegen die DoD.
