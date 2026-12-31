# Review-Report: slice-fundament-geruest — 2026-12-31

**Review-Art:** Code — gegen Plan, Entscheidungen, harte Regeln und Konventionen, dazu die Erprobung aus §5 des
Slice-Plans.

**Gegenstand:** `slice-fundament-geruest`, Diff `main...slice-fundament-geruest`, Commit `6024fc3` über `9718a98`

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

- Pläne `slice-fundament-geruest` und `wave-fundament`
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md),
  [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md), [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- [LH-RB-01](../../spec/lastenheft.md#lh-rb-01--programmiersprache),
  [LH-RB-02](../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build)
- SPEC-099, SPEC-112 und SPEC-113, `harness/conventions.md` mit MR-001 und MR-002
- `AGENTS.md` (Hard Rules)

---

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| G-1 | MEDIUM | `make build` allein baut mit jeder installierten Go-Version, die mindestens der in `go.mod` entspricht, und endet mit 0. Hebt der Paketmanager Go an, meldet der Einzelaufruf nichts, obwohl eine Prüfung vor dem Build Abweichungen ablehnen soll. Weder SPEC-113 noch der Gate-Index nennen diese Grenze | [LH-RB-02](../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build), Ziel des Slice „mit genau der gepinnten Go-Version“ | `repo.mk` · „build: ## Alle Go-Pakete uebersetzen — IN gates“ | ja; Fälle 2 und 13 der Erprobung | Einzelaufruf umgeht Umgebungsprüfung |
| G-2 | LOW | Die Aussage stimmt nicht mit dem Verhalten überein. Auch `make environment-check` und `make pin-check` rufen Go auf, um die Version zu lesen | `AGENTS.md` §3.1, [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md) | `AGENTS.md` · „über `make build` und `make test`, direkte Aufrufe sperrt“ | nein | Aussage widerspricht Verhalten |
| G-3 | LOW | Der Diff legt SPEC-113 an, der Plan nennt als berührte Spec-Stelle nur SPEC-112 | Slice-Plan, Feld „Berührte Spec-Stellen“ | `slice-fundament-geruest` · „SPEC-112 (Spezifikation §7)“ | nein | Pflichtangabe fehlt |
| G-4 | INFO | Zwei Kommentare aus dem Bootstrap passen nicht zur neuen Go-Zeile. Der Kopf des Inventars verortet die Pin-Stelle eines abgeleiteten Solls in `harness/mk/<lang>.mk`, hier ist es `go.mod`. `.d-check.yml` rät, `pinsync` zu aktivieren, sobald ein Pin an zwei Stellen steht. Das ist jetzt der Fall, die Entscheidung dagegen steht schon fest | MR-002, [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md) Option B | `tools/harness/environment-inventory.txt` · „steht gegen die Pin-Stelle im Sprach-Fragment“ und `.d-check.yml` · „Aktivieren, sobald ein Pin an zwei Stellen steht“ | nein | Aussage widerspricht Verhalten |
| G-5 | INFO | Der Gate-Index bindet `make build` an eine Anforderung, deren Nachweis einen Build mit `CGO_ENABLED=0` verlangt. Das Target setzt die Variable nicht. Ohne DSP-Kern gibt es heute nichts nachzuweisen, den Build ohne CGO bringt `slice-fundament-core` | [LH-RB-01](../../spec/lastenheft.md#lh-rb-01--programmiersprache), [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) | `harness/README.md` · „übersetzt erst `make test`“ | nein | Bindung ohne vollen Nachweis |

## Erprobung

Klon von `6024fc3` außerhalb des Arbeitsbaums, linux/amd64, installiert ist Go 1.27.5 aus einem Paketmanager.
`GOMODCACHE` und `GOCACHE` waren eigene, anfangs leere Verzeichnisse. d-check wurde aus dem Repo kopiert. Alle Läufe
gingen über `make`. `make` meldet jeden Fehler mit Exitcode 2, auch wenn das Skript darunter mit 1 endet.
„Geladen“ zählt die Dateien im `GOMODCACHE` nach dem Lauf.

| Nr. | Fall | Aufruf | Exit | Ausgabe (Auszug) | Geladen |
|---|---|---|---|---|---|
| 1 | Unveränderter Stand | `pin-check`, `build`, `test`, `gates` | je 0 | `go · Soll: 1.27.5 (go.mod) · Ist: 1.27.5`, `ok … src/bootstrap`. `build` gibt trotz des reinen Testpakets nichts aus | 0 |
| 2 | `go.mod` nennt 1.26.4 | `pin-check` | 2 | `Inventar nennt 1.27.5, die Pin-Stelle go.mod nennt 1.26.4` und `Soll 1.26.4, Ist 1.27.5` | 0 |
| 2 | ebenso | `build` | **0** | keine | 0 |
| 2 | ebenso | `test` | 2 | `Go-Version: Soll go1.26.4, Ist go1.27.5` | 0 |
| 2 | ebenso | `gates` | 2 | Abbruch in `pin-check`, `build` und `test` laufen nicht mehr | 0 |
| 3 | `go.mod` nennt 1.28.0 | `pin-check` | 2 | `Inventar nennt 1.27.5, die Pin-Stelle go.mod nennt 1.28.0` und `Soll 1.28.0, Ist 1.27.5` | 0 |
| 3 | ebenso | `build`, `test` | je 2 | `go.mod requires go >= 1.28.0 (running go 1.27.5; GOTOOLCHAIN=local)` | 0 |
| 3 | ebenso | `gates` | 2 | Abbruch in `pin-check` | 0 |
| 4 | Gegenprobe zu 3 mit `GOTOOLCHAIN=auto` am Aufruf, Proxy absichtlich unerreichbar | `build` | 2 | `go: downloading go1.28.0 (linux/amd64)`, dann `connection refused` | leere Sperrdatei |
| 4 | ebenso | `pin-check` | 2 | `Soll 1.28.0, Ist 1.27.5` | keine weitere |
| 5 | Absichtlich fehlschlagender Test | `build` | 0 | keine | 0 |
| 5 | ebenso | `test`, `gates` | je 2 | `--- FAIL: TestRot`, `absichtlich rot`. Kein Gate-Nachweis geschrieben | 0 |
| 6 | Übersetzungsfehler in einer Testdatei | `build` | 0 | keine, wie im Gate-Index beschrieben | 0 |
| 6 | ebenso | `test`, `gates` | je 2 | `cannot use "kein int"`, `[build failed]` | 0 |
| 7 | Übersetzungsfehler in einem Paket ohne Tests | `build`, `test`, `gates` | je 2 | `src/probe/probe.go:3:13: cannot use "kein int"` | 0 |
| 7 | ebenso | `-j8 gates` | 2 | dieselbe Meldung, kein Gate-Nachweis geschrieben | 0 |
| 8 | Zeile `toolchain go1.28.0` in `go.mod` ergänzt | `pin-check`, `build`, `test`, `gates` | je 0 | Go bleibt bei 1.27.5 und übergeht die Zeile | 0 |
| 9 | Nur das Inventar nennt 1.27.4 | `environment-check`, `pin-check`, `gates` | je 2 | `go · Soll: 1.27.4 · Ist: 1.27.5` und `Inventar nennt 1.27.4, die Pin-Stelle go.mod nennt 1.27.5` | 0 |
| 10 | Go-Zeile fehlt im Inventar | `pin-check` | 2 | `Pin-Stelle ohne Zeile im Inventar` | 0 |
| 11 | `go 1.27.5 // Pin` in `go.mod` | `pin-check`, `test` | je 2 | `Soll: unlesbar (go.mod)`, `go.mod enthält keine go-Direktive` | 0 |
| 12 | `go 1.27` in `go.mod` | `pin-check`, `test` | je 2 | `Soll 1.27, Ist 1.27.5`. `build` endet mit 0 | 0 |
| 13 | Go-Attrappe im `PATH` meldet 1.27.6 | `build` | **0** | die Attrappe wird ohne Prüfung aufgerufen | 0 |
| 13 | ebenso | `gates` | 2 | Abbruch in `environment-check`: `go · Soll: 1.27.5 · Ist: 1.27.6` | 0 |
| 13 | ebenso | `-j8 gates` | 2 | `build` und `test` starten vor dem Befund, der Lauf wird trotzdem rot | 0 |

**Ergebnis:** Go schaltet nicht um und lädt nichts nach. Fall 4 zeigt, dass die Probe ein Nachladen erkannt hätte.
`make pin-check` wird bei älterer und neuerer Version rot. Ein fehlschlagender Test und Übersetzungsfehler färben
`make gates` rot. Fall 10 belegt zum Risiko „Bootstrap verliert die Go-Zeile“, dass der Verlust auffällt.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `go.mod`, `src/bootstrap` | geprüft, ohne Befund. Modul an der Wurzel, nur Testcode, Importform nach [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), externes Testpaket nach [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md), keine Suppression |
| `repo.mk` | Befund G-1. Aufnahme in die Gate-Kette, Reihenfolge und Kommentare ohne Befund |
| `tools/harness` | Hinweis G-4. Go-Zeilen in Inventar und Pin-Liste ohne Befund, Skripte unverändert |
| `AGENTS.md` | Befund G-2, sonst ohne Befund |
| `README.md`, `README.de.md` | geprüft, ohne Befund. Beide Fassungen sagen dasselbe, die Liste der Gates entspricht `GATE_CHECKS` |
| `harness/` | Hinweis G-5. Sensor-Dateien, `harness/conventions.md`, MR-001 und MR-002 ohne Befund |
| `spec/` | SPEC-113 stimmt mit der Erprobung überein, die Lücke steht in G-1. SPEC-099, SPEC-103 und SPEC-112 gelten weiter |
| `docs/plan/` | Befund G-3. In Roadmap, Welle, offenen Slices und angenommenen ADRs ergab die Suche nach Aussagen zu Go nichts, was der Pin falsch macht |
| `.claude/`, `.githooks/`, `docs/ui/README.md` | nach überholten Aussagen zu Go durchsucht, ohne Befund |

Nicht geprüft: linux/arm64, ein echter Wechsel der Go-Installation (Fall 13 nutzt eine Attrappe), ein erneuter Lauf
von `ai-harness-init`, `make dcheck-fetch` im frischen Klon und `make selbstpruefung`. Die Formatierung nach `gofmt`
ist nur gelesen, ein Target dafür besteht nicht. Umgebungsvariablen wie `GOFLAGS` und `GOEXPERIMENT` wurden nicht
variiert.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 2 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Einzelaufruf umgeht Umgebungsprüfung · Aussage widerspricht Verhalten ·
Pflichtangabe fehlt · Bindung ohne vollen Nachweis

## Verdikt

**Merge-blockierend:** ja, wegen G-1. `make gates` fängt den Fall, der Einzelaufruf von `make build` nicht.

**Übergabe:** G-1 und G-2 gehen an den Implementer, G-3 an den Planner. Nach der Behebung von G-1 kann der Slice zum
Verifier. Die Finding-Klassen gehen in die Slice-Closure §7. Der Report ist ein Lauf-Beleg und ersetzt keine
Verifikation gegen die DoD.
