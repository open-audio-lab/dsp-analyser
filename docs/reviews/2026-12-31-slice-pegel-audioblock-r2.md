# Review-Report: slice-pegel-audioblock, Nachprüfung — 2026-12-31

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `slice-pegel-audioblock`, Commit `101862c` (Diff `101862c~1..101862c`), der die Befunde F-1 bis F-11
aus `2026-12-31-slice-pegel-audioblock.md` und V-1 bis V-7 aus `2026-12-31-slice-pegel-audioblock-verifikation.md`
beheben soll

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

- Slice-Plan `slice-pegel-audioblock`, beide Reports des Vorlaufs
- [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) (`Proposed`), dazu
  [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md)
- [LH-FA-27](../../spec/lastenheft.md#lh-fa-27--einheitlicher-audio-datenvertrag),
  [LH-QA-05](../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit)
- [SPEC-002](../../spec/specification.md#spec-002--audioblock), SPEC-113
- `AGENTS.md` §3, besonders §3.7 und §3.8
- Sensor-Seite `zahlenformat.md` im Stand des Commits

---

## Stand der früheren Befunde

„Rot“ heißt: Der ursprüngliche Umweg lag unter dem echten Pfad in einer Kopie, und `make test` meldete ihn.

| Befund | Stand | Beleg |
|---|---|---|
| F-1 | behoben | Alias auf Typparameter, Assembler und `C.float` rot |
| F-2, V-6 | behoben, Rest unter „Grenze“ 7 | `~[]float32`, `~*float32` und Rückgabe `any` rot. Rechnen innerhalb der Umwandlung ist als Grenze genannt |
| F-3, V-2 | behoben, Rest unter „Grenze“ 4 | Paketvariable und Feld `[]float32` im Modell rot, auch wenn der Dienst nur eine Schnittstelle sieht |
| F-4 | behoben | Alle Lagen zweier Puffer mit 1 bis 9 Frames in 40 Plätzen: abgelehnt genau bei Überlappung |
| F-5 | behoben | `Laufzeitrest`, 118 800 Fälle gegen exakte Brüche, größte Abweichung 3,7 · 10⁻¹⁵ Quellframes |
| F-6, V-1 | behoben | Dienst mit `umwandlung.NeuerBlock` ohne Befund |
| F-7, V-4 | behoben | Kommentar nimmt die Nullwerte aus, `Frames` liefert 0 |
| F-8 | behoben | Vorbedingungen stehen in den Kommentaren, dazu N-7 |
| F-9 | angenommen | „Grenze“ 8 |
| F-10 | behoben für `iter.Seq` und `iter.Seq2` | Felder mit Iteratoren ohne Befund. Eigene generische Typen siehe N-5 |
| F-11 | offen | Die Seite nennt den Prozessstart jetzt, sagt aber mehr zu als der Code, siehe N-1 |
| V-3 | behoben | Paket unter `testdata`, vom Web-Adapter importiert, rot |
| V-5 | behoben im Modell, in Diensten angenommen | Mitgelieferte Gegenprobe „Typparameter eng“, „Grenze“ 9 |
| V-7 | angenommen | „Grenze“ 10 |

## Findings

Form nach §Output-Schema des Reviewer-Skills, Quelle `v7.2.0` · `regelwerk/modul-10-review-harness.md`
§Ziel-Form: Reviewer-Skill. Die Belege zu den Proben stehen darunter.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | MEDIUM | Die Seite sagt für den Kern „kein Prozessstart“ zu. Ein Dienst, der `exec.CommandContext(ctx, "nproc").Output()` aufruft, bleibt grün: Geprüft werden nur Funktionen wie `os.StartProcess`, nicht `os/exec` und `plugin`. Die Prüfung von Core meldet das Paket erst, wenn Core den Dienst erreicht, einen nur von Full erreichten nie. „Grenze“ nennt den Weg nicht. | `AGENTS.md` §3.8, [LH-QA-05](../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit) | `harness/sensors/zahlenformat.md` · „kein Prozessstart, kein Assembler“, Code `src/bootstrap/zahlenformat_test.go` · `fremdcode(q, melde)` | nein — Probe P-1 | Sensor-Seite sagt mehr zu als der Code |
| N-2 | LOW | Ports sind ganz von der Regel für gespeicherte Blöcke ausgenommen, auch ihre Paketvariablen. Die Auftragsplanung hält über `quelle.Alt = append(quelle.Alt, b)` Blöcke über die Übergabe hinaus, ohne Befund in `make test`. Der Kommentar begründet nur Porttypen, die ADR nur Ports, die einen Block übergeben. `make lint` meldet die globale Variable. | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) („in Ports, die ihn übergeben“), `AGENTS.md` §3.8 | `src/bootstrap/zahlenformat_test.go` · „Ein Porttyp darf einen Block übergeben.“ | nein in `make test`, ja in `make lint` — Probe P-1 | Umweg einer Prüfung fehlt in „Grenze“ |
| N-3 | LOW | Eine Typbedingung `float32 \| float64` gilt selbst als Rechnung: `func Groesser[Z float32 \| float64](a Z) bool { return a > 0 }` meldet „rechnet in float32“, ebenso `type Zahl interface{ float32 \| float64 }`. Mit Tilde bleibt dieselbe Funktion ohne Befund. Die Seite lässt Vergleiche zu. | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) (Fitness Function, „keine Rechenoperation“) | `src/bootstrap/zahlenformat_test.go` · `case *ast.BinaryExpr:` | ja — `make test`, Probe P-2 | Regel sperrt zulässigen Code |
| N-4 | LOW | In Diensten ist eine ausdrücklich instanziierte Funktion der Standardbibliothek ein Befund, auch für float64: `slices.SortFunc(s, cmp.Compare[float64])` und `slices.Max[[]float64](s)`. Gemeldet wird die generische Signatur vor der Instanziierung. Ohne die eckigen Klammern bleibt `cmp.Compare` ohne Befund. | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) (Dienste sortieren vor der Ausgabe) | `src/bootstrap/zahlenformat_test.go` · `for ausdruck, wert := range z.info.Types {` | ja — `make test`, Probe P-2 | Regel sperrt zulässigen Code |
| N-5 | LOW | Ein Dienst darf einen Port mit `Lies() (*audio.Block, error)` halten, denselben Port als `Quelle[*audio.Block]` nicht. Ebenso rot ist ein eigener Typ `Abnehmer[*audio.Block]`, der nur ein Feld `func(T)` hat. Die Ausnahme aus F-10 gilt nur für Typen, die selbst eine Funktion sind. | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) („Zulässiger Code mit Block, Umwandlung und Port bleibt ohne Befund“) | `src/bootstrap/zahlenformat_test.go` · `for argument := range typ.TypeArgs().Types() {` | ja — `make test`, Probe P-2 | Regel sperrt zulässigen Code |
| N-6 | LOW | SPEC-113 meldet gespeicherte Blöcke „außerhalb von Auftragssteuerung und Zeitaufbereitung“ und Float32 „in Feldern des übrigen Kerns“. Der Code nimmt auch Ports und das Paket des Audioblocks aus und prüft zusätzlich Paketvariablen. Sensor-Seite und ADR nennen beides. | SPEC-113, `harness/README.md` §Source precedence | `spec/specification.md` · „gespeicherte Blöcke außerhalb von Auftragssteuerung und Zeitaufbereitung, Assembler“ | nein — gelesen | Spezifikation ungenauer als der Code |
| N-7 | INFO | Der Kommentar von `Quellframe` sagt, andere Werte werte die Funktion ohne Prüfung aus. Bei Rate 0, etwa aus dem Kopf eines Nullwerts, bricht sie mit einer Panik ab. | `AGENTS.md` §3.7 (Grenze) | `src/hexagon/model/audio/ort.go` · „andere Werte wertet die Funktion ohne Prüfung aus“ | nein — Probe P-3 | Vorbedingung eines öffentlichen Vertrags fehlt |
| N-8 | INFO | `umwandlung.NeuerBlock` meldet für den endlichen Wert 10³⁹ „Sample ist nicht endlich“, `Schreiben` für denselben Wert „Wert ist in Float32 nicht endlich“. Kanal und Frame stimmen. | Maintainability | `src/hexagon/model/umwandlung/umwandlung.go` · `return audio.NeuerBlock(kopf, samples)` | nein — Probe P-3 | Fehlertext trifft die Ursache nicht |
| N-9 | INFO | Generischer Code mit `cmp.Ordered` ist rot, auch wenn nur Text verwendet wird: im Modell neu `type Rangliste[K cmp.Ordered] struct{ K []K }`, in Diensten eine Funktion, die Schlüssel einer Map sortiert. Das folgt der Definition der Seite. `slices.Sorted(maps.Keys(m))` bleibt ohne Befund. | Maintainability | `harness/sensors/zahlenformat.md` · „Typparametern, die einen davon zulassen“ | ja — `make test`, Probe P-2 | Regel sperrt zulässigen Code |
| N-10 | INFO | In der Umwandlung gelten auch Typparameter und lokale Namen mit großem Anfangsbuchstaben als Angebot, etwa `S` und `N` in der nicht exportierten Funktion `letztes[S any]`. Kommentar und Seite sprechen von Namen, die nach außen sichtbar sind. | Maintainability | `src/bootstrap/zahlenformat_test.go` · `if objekt == nil \|\| !objekt.Exported() {` | ja — `make test`, Probe P-2 | Regel sperrt zulässigen Code |
| N-11 | INFO | Ein fremdes Modul, das in Float32 rechnet und vom Modell mit `b.Kanal(0)` aufgerufen wird, bleibt in `make test`, `make build` und `make arch-check` grün. „Grenze“ nennt nur die Standardbibliothek. `make lint` sperrt das Modul, solange es nicht in der Liste zulässiger Module steht. | `AGENTS.md` §3.8 | `harness/sensors/zahlenformat.md` · „Rechnen in der Standardbibliothek“ | nein in `make test`, ja in `make lint` — Probe P-1 | Umweg einer Prüfung fehlt in „Grenze“ |

## Belege

Alle Proben liefen über `make` in einer Kopie von `101862c`, die danach gelöscht wurde. Die Pakete lagen unter den
echten Pfaden, geprüft hat der unveränderte `TestZahlenformat`. Ohne Änderung endete `make test` in der Kopie mit 0.

- **P-1, Umwege.** Drei Umwege zugleich: `os/exec` in `src/hexagon/services/analyse`, Paketvariable
  `Alt []*audio.Block` in `src/hexagon/ports/driven/quelle` mit Zugriff aus `src/hexagon/services/planung`, fremdes
  Modul über `replace` in `src/hexagon/model/filter`. `make test`, `make build` und `make arch-check` endeten mit 0.
  `make lint` meldete die globale Variable (`gochecknoglobals`) und das Modul (`gomodguard_v2`), zu `os/exec` nichts.
- **P-2, zulässiger Code.** Rot waren die in N-3, N-4, N-5, N-9 und N-10 genannten Fälle. Ohne Befund blieben:
  Bedingung mit Tilde und Vergleich, `cmp.Compare` ohne Klammern, `slices.Sorted(maps.Keys(m))`, Felder mit
  `iter.Seq2`, eigenem Funktionstyp, `func() (*audio.Block, bool)`, `chan func(*audio.Block)` und
  `atomic.Pointer[iter.Seq[*audio.Block]]`, Felder mit Lücke und Kopf, `iter.Pull` über Blöcke sowie ein Port, der
  Block oder Lücke in einer Struktur über `iter.Seq2` liefert.
- **P-3, Modell.** `Quellframe` für zwölf Raten auf beiden Seiten, 15 Laufzeitreste von der kleinsten Zahl über 0 bis
  zur größten unter 1, dazu Positionen und Laufzeiten bis 2^56: Der Anteil lag immer in [0,1). Rate 0 ergab „integer
  divide by zero“. `umwandlung.NeuerBlock` lehnte fehlende, leere, ungleich lange und zu lange Kanäle, NaN, 10³⁹ und
  den Wert 2^128 − 2^103 ab. Der nächstkleinere float64-Wert wurde angenommen. Die Prüfung eines Blocks mit 8 × 8192
  Samples dauerte rund 0,5 ms.
- **P-4, Gegenproben.** Eine Überlappungsprüfung mit nur einer Richtung und ein `Quellframe` ohne die Behandlung des
  Anteils 1 färbten `make test` rot, mit den Fällen „überlappt rückwärts“ und „kleinster Rest“.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model/audio` | Überlappung, Rundung, Grenzwerte und Nullwert geprüft, ohne weiteren Befund |
| `src/hexagon/model/umwandlung` | eigener Speicher je Kanal, Ablehnungen und Rundung geprüft, ohne weiteren Befund |
| `src/bootstrap` | `kernbefunde` mit Nebenläufigkeit, `laesstZu`, `suche.in`, `benannt` und die neuen Gegenproben geprüft, ohne weiteren Befund |
| [SPEC-002](../../spec/specification.md#spec-002--audioblock) | geprüft, ohne Befund. Beide neuen Sätze stimmen mit dem Code überein |
| [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) | Fitness Function und „Erprobung“ geprüft. Abweichungen stehen in N-2 und N-5 |

**Nicht geprüft:** `make gates`, `make core-check`, `make full-check`, `make web-check` und `make browser-check`,
`make lint` am unveränderten Stand, Ausführung auf arm64, Laufzeit im Vergleich zum Vorstand, ein endlos
instanziierter Typ. „Grenze“ 9 und 10 sind nur gelesen. Die parallelen Änderungen im Arbeitsbaum gehören nicht zum
Gegenstand.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 5 |
| INFO | 5 |

**Finding-Klassen dieses Laufs:** Sensor-Seite sagt mehr zu als der Code · Umweg einer Prüfung fehlt in „Grenze“ ·
Regel sperrt zulässigen Code · Spezifikation ungenauer als der Code · Vorbedingung eines öffentlichen Vertrags fehlt ·
Fehlertext trifft die Ursache nicht

„Regel sperrt zulässigen Code“ kommt über beide Läufe mehr als dreimal vor. Nach §Pflege des Skills gehört die Klasse
in den Steering Loop, sie betrifft auch das zweite Risiko aus §6 des Plans.

## Verdikt

**Merge-blockierend:** ja — N-1. Die Zusage steht neu in der Sensor-Seite, und kein Gate hält sie für einen Dienst, den
nur Full erreicht. N-3 bis N-5 sind nicht blockierend, gehören aber vor die Entscheidung über
[ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md). Von den 18 früheren Befunden ist nur F-11 offen.

**Übergabe:** Findings gehen an den Implementer, die Finding-Klassen zusätzlich in die Slice-Closure §7. Der Report
ersetzt keine Verifikation gegen die DoD.
