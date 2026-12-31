# Verifikationsbericht: slice-fundament-geruest — 2026-12-31

**Gegenstand:** `slice-fundament-geruest`, Commit `6acc3d4`, Diff `main...6acc3d4`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADRs · **Modell:** claude-opus-5-6

**Bezug:** [LH-RB-01](../../spec/lastenheft.md#lh-rb-01--programmiersprache),
[LH-RB-02](../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build),
[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md),
SPEC-099, SPEC-112 und SPEC-113, `v7.2.0` · `regelwerk/modul-11-verification.md`

**Umgebung:** Klon außerhalb des Arbeitsbaums, linux/amd64, Go 1.27.5 aus einem Paketmanager, eigener und anfangs
leerer `GOMODCACHE` und `GOCACHE`, d-check aus dem Repo kopiert. Go lief nur über `make`. `make` meldet Fehler immer
mit Exitcode 2. „Isoliert“ heißt: `make -o environment-check -o pin-check …` überspringt die beiden Vorprüfungen,
damit der Wächter dahinter allein antwortet.

## Ergebnis

Die drei Liefer-Punkte sind erfüllt. Eine DoD-Verletzung liegt nicht vor. Geschlossen werden kann der Slice noch
nicht: Es fehlen die Closure-Punkte, und davor ist das Sub-Area-Kürzel festzulegen (siehe Risiko 4).

## DoD

| Punkt | Urteil | Beleg |
|---|---|---|
| Go gepinnt: `go.mod`, Inventar `exakt`, Pin-Liste | erfüllt | Alle drei Zeilen vorhanden. `make pin-check` endet mit 0 und meldet `go · Soll: 1.27.5 (go.mod) · Ist: 1.27.5`. Fehlt eine der drei Zeilen, wird es rot (P-3 bis P-5) |
| Erprobung: kein Umschalten, kein Nachladen, `make pin-check` rot | erfüllt | Mit 1.26.4 und 1.28.0 in `go.mod` bleibt das Ist 1.27.5, der `GOMODCACHE` bleibt leer, `make pin-check` wird rot (P-1, P-2) |
| Build und Tests in `make gates`, Versionstest, roter Test färbt rot | erfüllt | Grüner Lauf zeigt `ok … src/bootstrap`. Versionstest und roter Test sind als rot gesehen (P-6, P-7) |
| `make gates` grün | erfüllt auf dem Zweig, auf `main` offen | Exitcode 0 im Klon, einzeln und mit `-j8`, Gate-Nachweis geschrieben. §5 verlangt den Lauf auf `main` |
| Review durchgeführt, Report liegt vor | erfüllt | Zwei Reports, der zweite prüft `6acc3d4` und blockiert nicht. Er ist noch nicht committet |
| Doku-Update | erfüllt | Alle sieben genannten Stellen sind im Diff und stimmen mit dem Verhalten überein. Die Gate-Liste beider README-Dateien entspricht dem Lauf |
| Closure-Notiz mit Lerneintrag | offen, Closure | §7 ist leer |
| Beobachtungs-Register | offen, Closure | Die Ablage enthält nur ihre `README.md`, das Kürzel fehlt |
| Ausgang je Risiko | offen, Closure | Alle vier stehen auf „offen bis zur Closure“, Vorschlag unten |
| Drei Paarungen | offen, Welle-Closure | Das Repo arbeitet mit Wellen, nach dem Wortlaut der DoD prüft die nächste Welle-Closure |

## Plan gegen Diff

| Prüfung | Ergebnis |
|---|---|
| Inhalt aus §3 | vollständig: `go.mod`, Inventar, Pin-Liste, `repo.mk`, Testdatei unter `src/bootstrap` |
| Im Diff, aber nicht im Plan | `.d-check.yml`, zwei Kommentarzeilen zu `pinsync` aus Befund G-4 des ersten Reviews. Ohne Wirkung auf die Prüfung |
| Ausschluss Produktcode | eingehalten, die einzige Go-Datei ist eine Testdatei |
| Ausschluss Importregeln und Linter | eingehalten, weder Konfiguration noch Target |
| Ausschluss native Bibliotheken | eingehalten, `go.mod` nennt keine Abhängigkeit |
| Rückführungen aus §4 | keine ausgelöst, die generierten Skripte sind unverändert |

## ADRs und Anforderungen

| Vorgabe | Ergebnis |
|---|---|
| [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md): ein Modul an der Wurzel, Pfade der Architektur | eingehalten. Der Modulpfad entspricht der Adresse des Repos, so verlangt es der Plan |
| [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md): Pin-Stelle `go.mod`, Erprobung an echter Installation | eingelöst, früher als verlangt. Die ADR nennt den ersten Produktcode als Zeitpunkt |
| [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md): `GOTOOLCHAIN=local` in `repo.mk` | wirksam. Ohne die Zeile versucht Go den Download (P-2) |
| [LH-RB-02](../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build): Prüfung vor Build und Tests, Protokoll mit Soll und Ist | erfüllt für linux/amd64, auch beim Einzelaufruf von `make build` und `make test` |
| [LH-RB-01](../../spec/lastenheft.md#lh-rb-01--programmiersprache): Build mit `CGO_ENABLED=0` | nicht nachgewiesen und von der DoD nicht verlangt. Es gibt noch keinen DSP-Kern |

## Gegenproben

Jede Änderung wurde einzeln ausgeführt und zurückgenommen. Danach endete `make gates` wieder mit 0.

| Nr. | Wächter | Änderung | Ergebnis |
|---|---|---|---|
| P-1 | `make pin-check` für Go | `go.mod` nennt 1.26.4, dann 1.28.0 | rot: `Soll 1.26.4, Ist 1.27.5` und `Soll 1.28.0, Ist 1.27.5`. `build`, `test` und `gates` brechen dort ab |
| P-2 | `GOTOOLCHAIN=local` in `repo.mk` | `go.mod` nennt 1.28.0, `build` isoliert | rot: `requires go >= 1.28.0 (running go 1.27.5; GOTOOLCHAIN=local)`, nichts geladen |
| P-2 | ebenso | zusätzlich `export GOTOOLCHAIN` entfernt, Proxy unerreichbar | `go: downloading go1.28.0`, dann `connection refused`. Die Probe erkennt ein Nachladen also |
| P-3 | Go-Zeile im Inventar | Zeile entfernt | `pin-check` und `gates` rot: `Pin-Stelle ohne Zeile im Inventar` |
| P-3 | ebenso | Soll auf 1.27.4 | `environment-check` und `pin-check` rot |
| P-4 | Go-Zeile in der Pin-Liste | Zeile entfernt | `pin-check` rot: `abgeleitetes Soll ohne Zeile in pin-sources.txt` |
| P-5 | `go`-Direktive | Zeile aus `go.mod` entfernt | `pin-check` rot: `0 Treffer, erwartet ist genau einer` |
| P-6 | `TestGoVersionEntsprichtPin` | `go.mod` nennt 1.26.4, `test` isoliert | rot: `Go-Version: Soll go1.26.4, Ist go1.27.5` |
| P-7 | `make test` in `GATE_CHECKS` | fehlschlagender Test | `test` und `gates` rot, auch mit `-j8`, kein Gate-Nachweis |
| P-7 | ebenso | zusätzlich `test` aus `GATE_CHECKS` entfernt | `gates` grün. Die Aufnahme in die Kette trägt den Befund |
| P-8 | `make build` | Übersetzungsfehler in einem Paket | `build` und `gates` rot: `cannot use "kein int"` |
| P-8 | ebenso | zusätzlich `build` aus `GATE_CHECKS` entfernt | `gates` bleibt rot, weil `make test` dasselbe Paket übersetzt |
| P-9 | Voraussetzung `build test: environment-check pin-check` | Attrappe meldet 1.27.6 | `build`, `test`, `gates` rot, auch mit `-j8`. Die Attrappe wurde nur nach der Version gefragt |
| P-9 | ebenso | zusätzlich die Zeile entfernt | `make build` endet mit 0 und ruft `build ./...` auf |

## Risiken aus §6

| Nr. | Risiko | Ausgang nach heutigem Stand | Beleg |
|---|---|---|---|
| 1 | Paketmanager hebt Go an | weiter offen | Nicht eingetreten, installiert ist 1.27.5. Tritt es ein, werden Gates und Einzelaufrufe rot (P-9, mit Attrappe) |
| 2 | Bootstrap verliert die Go-Zeile | weiter offen | Im Repo nicht eingetreten. Ein Lauf von `ai-harness-init` in einem eigenen Klon entfernte die Zeile tatsächlich. `make pin-check` wurde danach rot |
| 3 | Modul nur mit Testcode stört den Build | entfallen | `make build` endet mit 0 und ohne Warnung |
| 4 | Sub-Area-Kürzel fehlt | weiter offen, vor der Closure zu lösen | „Weiter offen“ führt nach `v7.2.0` · `regelwerk/modul-05-planning-harness.md` ins Register. Die Risiken 1 und 2 brauchen das Kürzel deshalb schon bei dieser Closure. Ist es festgelegt, entfällt Risiko 4 |

## Hinweise ohne Einfluss auf das Urteil

- Derselbe Lauf von `ai-harness-init` setzte auch zwei Texte in `.claude/hooks/pretooluse-command-guard.sh` auf
  „make/Docker-only“ zurück. `make pin-check` meldet das nicht, die übrigen Gates liefen in diesem Klon nicht. Es
  betrifft Bestand, nicht diesen Slice, und passt als Beobachtung zu Risiko 2.
- `make build` fand in P-8 nichts, was `make test` nicht auch fand. Die DoD verlangt beide Targets.

## Nicht geprüft

- linux/arm64
- ein echter Wechsel der Go-Installation, P-9 nutzt eine Attrappe
- `make dcheck-fetch` im frischen Klon und `make selbstpruefung`
- `make gates` auf `main` nach der Übernahme
- Einfluss von `GOFLAGS` und `GOEXPERIMENT`

## Vor dem Schließen zu tun

1. Kürzel der Sub-Area in `harness/conventions.md` festlegen.
2. Risiken 1 und 2 ins Beobachtungs-Register eintragen, alle vier Ausgänge in §6 setzen.
3. §7 mit Lerneintrag füllen, DoD-Punkte abhaken, zweites Review und diesen Bericht committen.
4. Zweig nach `main` übernehmen, dort `make gates` fahren, dann der reine Move nach `done/`.
