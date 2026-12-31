# Review-Report: slice-pegel-audioblock — 2026-12-31

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `slice-pegel-audioblock`, Commit `592c3e4` (Diff `592c3e4~1..592c3e4`)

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

- Slice-Plan `slice-pegel-audioblock`
- [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) (`Proposed`), dazu
  [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) und
  [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md)
- [LH-FA-27](../../spec/lastenheft.md#lh-fa-27--einheitlicher-audio-datenvertrag),
  [LH-QA-05](../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit)
- [SPEC-002](../../spec/specification.md#spec-002--audioblock),
  [SPEC-046](../../spec/specification.md#spec-046--zeitauflösung-medien-und-zustandsgrenzen),
  SPEC-012, SPEC-113, SPEC-116, SPEC-118, dazu LH-FA-95.a, LH-FA-148.a und LH-FA-149.a
- `AGENTS.md` §3, besonders §3.7 und §3.8
- Sensor-Seiten `zahlenformat.md` und `core-check.md`

---

## Findings

Form nach §Output-Schema des Reviewer-Skills, Quelle `v7.2.0` · `regelwerk/modul-10-review-harness.md`
§Ziel-Form: Reviewer-Skill. Die Belege zu den Proben stehen darunter.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Rechnen in Float32 bleibt im Kern auf drei Wegen grün, die „Grenze“ nicht nennt: ein lokaler Alias auf einen Typparameter (`type s = Z`), eine Funktion in Go-Assembler und `C.float` über CGO. Der Alias widerspricht dem Kommentar, der Typparameter und abgeleitete Typen zusagt. | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) (Fitness Function, Typparameter), `AGENTS.md` §3.8 | `src/bootstrap/zahlenformat_test.go` · `func schmaleZahl(typ types.Type) bool {` (Zeile 256) und `z.rechnungen()` (Zeile 108) | nein — `make test`, `make build` und `make arch-check` bleiben grün, Probe P-1 | Umweg einer Prüfung fehlt in „Grenze“ |
| F-2 | MEDIUM | Das Paket der Umwandlung kann einen freien Puffer in Float32 anbieten, ohne Befund: `Runden[S ~[]float32](ziel S, …)`, ebenso mit `~*float32` und mit Rückgabe `any`. Ein Modellpaket erhält so gerundete Werte außerhalb des Blocks. Die Zusage „Einziges Ziel ist der Block“ gilt damit nicht, „Grenze“ nennt den Weg nicht. | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) („andere Ziele in Float32 bietet es nicht an“), `AGENTS.md` §3.8 | `src/bootstrap/zahlenformat_test.go` · `func (s suche) in(typ types.Type) bool {` (Zeile 303), Zusage in `harness/sensors/zahlenformat.md` · „Einziges Ziel ist der Block“ | nein — `make test` bleibt grün, Probe P-2 | Umweg einer Prüfung fehlt in „Grenze“ |
| F-3 | MEDIUM | Der Vertrag sagt Rot zu, wenn der Kern Samples in Float32 außerhalb des Audioblocks hält. Geprüft wird das nur in Diensten: Eine Paketvariable oder ein Feld `[]float32` im Modell ist grün, und ein Dienst hält darüber einen Verlauf in Float32, wenn der Modelltyp hinter einer Schnittstelle steht. | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) („Verzögerungsspeicher und Verläufe halten float64“), `AGENTS.md` §3.8 | `harness/sensors/zahlenformat.md` · „hält Samples in Float32 außerhalb des Audioblocks“ | nein — Probe P-3 | Sensor-Seite sagt mehr zu als der Code |
| F-4 | MEDIUM | `NeuerBlock` nimmt denselben oder einen überlappenden Puffer für mehrere Kanäle an. `Schreiben` in Kanal 0 ändert dann still Kanal 1 und meldet Erfolg. Weder Kommentar noch Test nennen die Bedingung. | [SPEC-002](../../spec/specification.md#spec-002--audioblock) („Ein gleich langer Float32-Puffer je Kanal“), [LH-FA-27](../../spec/lastenheft.md#lh-fa-27--einheitlicher-audio-datenvertrag) (Stereoinformation bleibt erhalten) | `src/hexagon/model/audio/block.go` · `return &Block{kopf, slices.Clone(samples)}, nil` | nein — kein Test, Probe P-4 | Vorbedingung eines öffentlichen Vertrags fehlt |
| F-5 | MEDIUM | `Laufzeit` zählt ganze Frames. Die Spezifikation führt gebrochene Laufzeiten, etwa 3,25 und 5,75 Frames im Kontrollfall 149. Ein Block aus einem solchen Zweig trägt eine um bis zu einen halben Frame falsche Abbildung, ohne dass der Vertrag den Rest ausweisen kann. | [SPEC-002](../../spec/specification.md#spec-002--audioblock) (`mapping` „einschließlich Laufzeitkorrektur“), [LH-FA-27](../../spec/lastenheft.md#lh-fa-27--einheitlicher-audio-datenvertrag) („keine ungemeldete Zeitverschiebung“), LH-FA-149.a | `src/hexagon/model/audio/ort.go` · `Laufzeit int64` | nein — gelesen, noch kein Aufrufer | Datentyp zu grob für einen Kontrollfall der Spezifikation |
| F-6 | LOW | Kein Dienst kann einen neuen Block anlegen: `audio.NeuerBlock` nimmt `[][]float32` und ist dort ein Befund, auch in der Zeitaufbereitung, und das Paket `umwandlung` bietet keinen Ersatz. Ein Ratenwechsel mit anderer Blocklänge wird damit bei regelgerechtem Code rot. Der Abschnitt „Erprobung“ nennt die Lücke nicht. | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) („Zulässiger Code mit Block, Umwandlung und Port bleibt ohne Befund“), LH-FA-95.a, Plan §6 zweites Risiko | `docs/plan/adr/0003-wiederholbare-berechnung.md` · „Zulässiger Code mit Block, Umwandlung und“ | ja — `make test` mit einem solchen Dienst, Probe P-5 | Regel sperrt zulässigen Code |
| F-7 | LOW | Der Kommentar sagt zu, Block und Lücke entstünden nur über eine Prüfung. `audio.Block{}` und `audio.Luecke{}` sind außerhalb des Pakets zulässig: `Frames` bricht mit einer Panik ab, die Lücke hat die Dauer 0. | `AGENTS.md` §3.7 | `src/hexagon/model/audio/block.go` · „Beide entstehen nur“ (Zeile 1) | nein — Probe P-4 | Kommentar sagt mehr zu als der Code |
| F-8 | LOW | Ein Kanalindex außerhalb des Blocks beendet `Anhaengen` und `Schreiben` mit einer Panik, `Quellframe` ebenso bei Rate 0. Die Kommentare nennen diese Vorbedingungen nicht, der von `Schreiben` nennt für falsche Eingaben nur den Eingabefehler. | `AGENTS.md` §3.7 (Grenze) | `src/hexagon/model/umwandlung/umwandlung.go` · `puffer := block.Kanal(kanal)` | nein — Probe P-4 | Vorbedingung eines öffentlichen Vertrags fehlt |
| F-9 | INFO | Uhrzeit, `crypto/rand` und `hash/maphash` als Zufallsquelle im Kern sind ohne Befund. [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) schließt die Uhrzeit aus und verlangt eine PCG-Quelle, „Grenze“ nennt diese Wege nicht. | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) („Zufall in Berechnungen“) | `harness/sensors/zahlenformat.md` · „Grenze — was das Grün nicht abdeckt“ | nein — gesehen in einer Probe | Umweg einer Prüfung fehlt in „Grenze“ |
| F-10 | INFO | Ein Feld `func(*audio.Block)` ist zulässig, ein Feld `iter.Seq[*audio.Block]` ein Befund, obwohl auch dieser Typ nur eine Funktion ist. | Maintainability | `src/bootstrap/zahlenformat_test.go` · `for argument := range typ.TypeArgs().Types() {` (Zeile 336) | ja — `make test` mit einem solchen Feld | Regel sperrt zulässigen Code |
| F-11 | INFO | Die Prüfung meldet unter `src/hexagon` auch Prozessstarts wie `os.StartProcess`. Die Sensor-Seite nennt aus derselben Funktion nur die Direktiven. | Maintainability | `src/bootstrap/zahlenformat_test.go` · `fremdcode(q, melde)` (Zeile 101) | ja — am Code gelesen | Sensor-Seite ungenauer als der Code |

## Belege

Alle Proben liefen über `make` in einer Kopie des Repos, die danach gelöscht wurde. Kleine Module liefen durch
`neuePruefung(…).typbefunde(…)` mit `zahlenregeln`, die Fälle „im Quellbaum“ durch den unveränderten
`TestZahlenformat`.

- **P-1, Rechnen.** Im Quellbaum als Paket unter `src/hexagon/model`: Alias auf Typparameter, `Mul` in Assembler
  für amd64 und arm64 sowie `C.float(a) * C.float(b)`. `make test`, `make build` und `make arch-check` endeten mit 0,
  die Tests bestätigten die Produkte aus Alias und Assembler. Ein danach ergänztes `a * a` in Float32 meldete der
  Test in allen vier Läufen, die Prüfung war also wirksam. Das CGO-Paket fiele in Core über die Suche nach
  CGO-Dateien auf, sobald Core es erreicht, außerhalb davon nicht. `make lint` meldete am Alias nur Schreibweisen und
  die generische Rückgabe, keine Rechnung.
- **P-2, Umwandlung.** `Runden[S ~[]float32]` im Quellbaum: `make test` grün. `S ~*float32` und Rückgabe `any` im
  kleinen Modul: kein Befund. In Diensten fällt der erste Weg auf, sobald ein Element gelesen wird.
- **P-3, Speichern.** `var Verlauf []float32` mit `append` im Modell: kein Befund. Dienst mit Feld
  `model.Speicher`, dahinter ein Modelltyp mit `[]float32`: kein Befund.
- **P-4, Laufzeitverhalten.** Gemeinsamer Puffer `{1, 2}` für beide Kanäle, `Schreiben` von `{7, 8}` in Kanal 0:
  Kanal 1 enthält `{7, 8}`, Fehler `nil`. Überlappung um einen Frame: Kanal 1 enthält `{8, 3}`. Nullwert des Blocks,
  Kanal 2 von 2 und Rate 0: jeweils Panik.
- **P-5, neuer Block.** `audio.NeuerBlock(nil)` in `src/hexagon/services/zeit`: „Ausdruck enthält Float32“.
- **P-6, Bauangaben.** `make core-check` mit `GOAMD64=v3` und mit `GOARM64=v8.2` in `core-check.sh`: beide rot mit der
  erwarteten Meldung. Unverändert endeten `make core-check` und `make full-check` mit 0.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model/audio` | Grenzwerte, Reihenfolge der Prüfungen, Kanal und Frame im Fehler geprüft, ohne weiteren Befund. Bei geprüftem Kopf bleibt `Quellframe` in int64: höchstens 25 · 2^56 |
| `src/hexagon/model/umwandlung` | Rundung, Überlauf nach dem Runden und unveränderter Zielblock bei Ablehnung geprüft, ohne weiteren Befund |
| `src/bootstrap/coreumfang_test.go`, `coregegenprobe_test.go` | geprüft, ohne Befund. Die Regel für Core läuft weiter über alle Pakete außerhalb der Standardbibliothek, auch über fremde Module |
| `tools/harness` | geprüft, ohne Befund |
| `spec/specification.md` (SPEC-113, SPEC-116, SPEC-118) | geprüft, ohne Befund |
| `harness/README.md`, `harness/sensors/core-check.md` | geprüft, ohne Befund |

**Nicht geprüft:** `make gates` an HEAD (laut Auftrag grün), Browser- und Web-Prüfungen, Ausführung auf arm64, ein
Programm mit abweichender Go-Version, Laufzeit und Speicher der Typprüfung. Die vollständigen Tests in
`src/bootstrap` endeten in der Kopie nicht innerhalb von 100 Sekunden. Eine Probe darin war ein Typ, dessen
Instanziierung nicht endet und den `make build` ablehnt. Danach liefen dort nur die für die Proben nötigen Tests.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 5 |
| LOW | 3 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Umweg einer Prüfung fehlt in „Grenze“ · Sensor-Seite sagt mehr zu als der Code ·
Vorbedingung eines öffentlichen Vertrags fehlt · Datentyp zu grob für einen Kontrollfall der Spezifikation ·
Regel sperrt zulässigen Code · Kommentar sagt mehr zu als der Code · Sensor-Seite ungenauer als der Code

## Verdikt

**Merge-blockierend:** ja — F-1 bis F-5. F-6 gehört vor die Entscheidung über
[ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md), weil die Erprobung das Gegenteil nahelegt.

**Übergabe:** Findings gehen an den Implementer, die Finding-Klassen zusätzlich in die Slice-Closure §7. Der Report
ersetzt keine Verifikation gegen die DoD.
