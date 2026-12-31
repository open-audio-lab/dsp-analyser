# Review-Report: slice-fundament-core, zweiter Lauf — 2026-12-31

**Review-Art:** Code — Nachprüfung der Befunde R-1 bis R-10 und Prüfung der Behebung gegen Plan, Entscheidungen, harte
Regeln und Konventionen, dazu neue Umgehungsversuche.

**Gegenstand:** `slice-fundament-core`, Diff `c1b1faf..28728b4`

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

- Erster Report zu `slice-fundament-core` vom selben Tag, Befunde R-1 bis R-10
- Plan `slice-fundament-core`
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md),
  [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- [LH-RB-01](../../spec/lastenheft.md#lh-rb-01--programmiersprache),
  [LH-RB-04](../../spec/lastenheft.md#lh-rb-04--build-varianten)
- SPEC-011, SPEC-015, SPEC-022, SPEC-052, SPEC-116
- `AGENTS.md` (Hard Rules)

---

## Stand der Befunde aus dem ersten Lauf

| ID | Stand | Beleg |
|---|---|---|
| R-1 | behoben | Fälle 2 und 3. Direktive und gebautes Programm werden unabhängig voneinander geprüft, für beide Architekturen |
| R-2 | behoben | Fall 4. Der Gate-Index sagt nicht mehr zu, als geprüft wird. Grenze 2 ist noch zu eng gefasst, siehe S-1 |
| R-3 | behoben | Fall 5, gemeldet für arm64 mit und ohne CGO |
| R-4 | behoben | Fall 7. Alle drei Abschaltungen färben `make test` rot. Hinweis S-4 |
| R-5 | behoben | Grenze 1 nennt Pakete ohne Zeile und spätere Änderungen |
| R-6 | teilweise behoben | Fall 8. `GOAMD64` wirkt nicht mehr, `GOEXPERIMENT` auf einem Weg weiterhin, siehe S-2 |
| R-7 | behoben | Fall 9. SPEC-022 und Programm stimmen überein |
| R-8 | behoben | Grenze 1 nennt Maschinencode im Speicher |
| R-9 | behoben | Fall 1. Die Spitze sinkt von 2249 bis 2396 auf 560 MiB |
| R-10 | teilweise behoben, Rest benannt | Fall 9. Die abgebrochene Pipe endet mit 1 und SPEC-015. Die geschlossene Standardausgabe endet weiter mit 0, der Eintrag im Beobachtungs-Register steht noch aus |

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| S-1 | LOW | Grenze 2 nennt nur Kern und Verdrahtung. Ein Webserver im schon gelisteten Paket `src/adapters/driving/cli` bleibt ebenfalls bei allen Gates grün, ohne neue Zeile. Grenze 1 nennt spätere Änderungen gelisteter Pakete nur für Prozessstarts | [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md), Maintainability | `harness/sensors/core-check.md` · „Fähigkeiten im Kern und in der Verdrahtung.“ | ja; Fall 6 | Prüfumfang kleiner als zugesagt |
| S-2 | LOW | Ein leeres `GOEXPERIMENT` hebt den Wert aus der Konfigurationsdatei von Go nicht auf, Go liest dann die Datei. Die Seite sagt zu, dass der Wert des Aufrufers nicht gilt. `make core-check` baut Core damit still in einer anderen Fassung. `make test` wird rot, weil der Versionstest den Zusatz meldet | `AGENTS.md` §3.7, Maintainability | `harness/sensors/core-check.md` · „des Aufrufers gelten in diesen Läufen nicht“ und `src/bootstrap/coreumfang_test.go` · „fest, unabhängig von den Werten“ | ja; Fall 8 | Aussage widerspricht Verhalten |
| S-3 | INFO | `Ausfuehren` schaltet `SIGPIPE` für den ganzen Prozess ab und stellt es nicht wieder her. Das Paket ist importierbar. Heute ruft es nur das Startprogramm auf, das danach endet | [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) „Konstruktoren liegen in importierbaren Paketen“ | `src/bootstrap/core/core.go` · „signal.Ignore(syscall.SIGPIPE)“ | nein | Prozessweite Nebenwirkung in importierbarem Paket |
| S-4 | INFO | Für die neue Prüfung des gebauten Programms gibt es keine Gegenprobe. Schaltet man sie ab, bleibt `make test` grün. Dieselbe Bibliothek meldet weiterhin die Suche nach der Direktive | Maintainability | `src/bootstrap/coreprogramm_test.go` · „if len(namen) > 0 {“ | ja; Fall 7 | Prüfung ohne Gegenprobe |

### Fehlerszenario

| ID | Szenario |
|---|---|
| S-1 | Ein Slice ergänzt einen Netzzugang im CLI-Paket. Wer die Grenzen liest, hält gelistete Adapter für geprüft |
| S-2 | Auf einem Rechner mit dauerhaft gesetztem `GOEXPERIMENT` in der Konfigurationsdatei von Go entsteht unter `bin/core` ein abweichendes Programm bei grünem Einzellauf |
| S-3 | Eine Anwendung ruft `Ausfuehren` auf und läuft weiter. Ihr eigenes Verhalten bei abgebrochener Pipe hat sich geändert |
| S-4 | Eine spätere Änderung macht die Prüfung wirkungslos, ohne dass ein Lauf es meldet |

## Erprobung

Neue Kopien von `28728b4` außerhalb des Arbeitsbaums, linux/amd64, 20 Kerne, GNU Make 4.3, Go 1.27.5. Wenn nichts
anderes steht, liefen `make test core-check arch-check lint`. `make` meldet Fehler eines Rezepts mit Exitcode 2.

| Nr. | Fall | Ergebnis |
|---|---|---|
| 1 | Unveränderter Stand: `make gates` und `make -j8 gates`, dazu Speicherspitze von `make test` | je 0, der Arbeitsbaum bleibt sauber, 560 MiB |
| 2 | `//go:cgo_import_dynamic _ _ "libm.so.6"` in `src/bootstrap/core` | 2, gemeldet als Direktive und als geladene Bibliothek für amd64 und arm64 |
| 3 | Wie 2, Suche nach der Direktive im Testcode abgeschaltet | 2, das gebaute Programm wird weiter gemeldet, die Gegenprobe wird ebenfalls rot |
| 4 | Paket `src/bootstrap/core/netz` mit Webserver | 2, `gehört nicht zur Verdrahtung von Core` |
| 5 | `x_arm64.go` im Startprogramm importiert den CLI-Adapter | 2, `arm64 CGO 0` und `arm64 CGO 1` |
| 6 | Webserver mit `net/http` in `src/adapters/driving/cli` und, in einer weiteren Kopie, im Startprogramm | je **0**. Das Startprogramm liegt unter `src/bootstrap/core` und fällt unter Grenze 2 |
| 7 | `make test`, je eine Kopie mit einer Abschaltung: nicht erreichte Zeilen, Typfehler, C-Quellen, Behandlung von `SIGPIPE`, geladene Bibliotheken | die ersten vier je 2, die letzte **0** |
| 8 | Datei, die nur mit `amd64.v3` oder `goexperiment.arenas` gebaut wird und `os.StartProcess` verwendet | Mit `GOAMD64=v3` enden `make test core-check` mit 0. Mit `GOEXPERIMENT=arenas` als Variable meldet nur der Versionstest. Mit demselben Wert in der Datei aus `GOENV` meldet der Umfangstest `os.StartProcess`, und `make core-check` endet mit **0** und baut `go1.27.5-X:arenas` |
| 9 | Programm: `help x`, `help` in eine geschlossene Pipe, Diagnose in eine geschlossene Pipe, `help >&-` | 2, 1 mit SPEC-015, 2, **0** |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/bootstrap/core` | Abgebrochene Pipe endet nach SPEC-052 mit 1. Hinweis S-3 |
| `src/bootstrap` | Neue Gegenproben greifen, die Begrenzung auf vier Fälle wirkt. Befund S-2, Hinweis S-4 |
| `tools/harness/core-check.sh` | Werte stimmen mit `goUmgebung` überein. Befund S-2 |
| `harness/` | Gate-Index ohne Befund. `core-check.md` Befunde S-1 und S-2 |
| `spec/` | SPEC-022 geprüft, kein Abwärtsverweis, ohne Befund |
| Harte Regeln | Keine Suppression, keine gelockerte Schwelle, Kommentare bis auf S-2 ohne Befund |

Nicht geprüft: Ausführung auf linux/arm64, ein Host ohne C-Compiler, andere Make-Versionen als 4.3, echte fremde Module
aus dem Netz, andere Werte der Go-Umgebung wie `GOFIPS140`, der Inhalt des Verifikations-Reports. S-3 ist gelesen, nicht
mit einer Anwendung erprobt. Die Erfüllung der DoD prüft der Verifier.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 2 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Prüfumfang kleiner als zugesagt · Aussage widerspricht Verhalten ·
Prozessweite Nebenwirkung in importierbarem Paket · Prüfung ohne Gegenprobe

## Verdikt

**Merge-blockierend:** nein. R-1 und R-2 sind behoben.

**Übergabe:** S-1 bis S-4 gehen an den Implementer, Annahme oder Begründung genügt. Danach folgt der Verifier. Der
offene Rest von R-10 und die Finding-Klassen gehen in das Beobachtungs-Register und in die Slice-Closure §7. Der Report
ist ein Lauf-Beleg und ersetzt keine Verifikation gegen die DoD.
