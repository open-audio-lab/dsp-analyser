# Review-Report: slice-pegel-audioblock, zweite Nachprüfung — 2026-12-31

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `slice-pegel-audioblock`, Commit `5d2f6df` (Diff `5d2f6df~1..5d2f6df`), der die Befunde N-1 bis N-11
aus `2026-12-31-slice-pegel-audioblock-r2.md` beheben soll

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

- Report `2026-12-31-slice-pegel-audioblock-r2.md`
- [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) (`Proposed`), SPEC-113,
  [LH-QA-05](../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit)
- `AGENTS.md` §3.7 und §3.8, Sensor-Seite `zahlenformat.md` im Stand des Commits

---

## Stand der früheren Befunde

| Befund | Stand | Beleg |
|---|---|---|
| N-1 | behoben, Rest in R-1 | Import von `os/exec` in einem Dienst rot, `plugin` über die mitgelieferte Gegenprobe |
| N-2 | behoben | `var Alt []*audio.Block` und eine Paketvariable mit Struktur um einen Porttyp rot, Feld im Porttyp zulässig |
| N-3 | behoben | `float32 \| float64` mit Vergleich ohne Befund, `a * b` und `Z(a)` mit derselben Bedingung rot |
| N-4 | behoben | `cmp.Compare[float64]` und `slices.Max[[]float64]` ohne Befund |
| N-5 | behoben | `Quelle[*audio.Block]` und `Abnehmer[*audio.Block]` ohne Befund, `Ring[*audio.Block]` rot |
| N-6 | behoben | SPEC-113 nennt Paketvariablen, Audioblock und Felder von Porttypen, gelesen |
| N-7 | behoben | Kommentar nennt den Abbruch bei Rate null, gelesen |
| N-8 | behoben | Beide Wege melden „Wert ist in Float32 nicht endlich“, gelesen |
| N-9 | angenommen, Wortlaut in R-2 | „Grenze“ 9 |
| N-10 | behoben | Typparameter `S` und lokale Konstante `N` ohne Befund |
| N-11 | angenommen | „Grenze“ 2 nennt fremde Module und die Liste in `make lint` |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| R-1 | LOW | Die Seite sagt „kein Prozessstart über `os` oder `syscall`“ zu. `syscall.RawSyscall(syscall.SYS_EXECVE, …)` in einem Dienst bleibt grün, ebenso der Import von `net/http/cgi`, das Programme startet. „Grenze“ nennt beides nicht. SPEC-116 nennt rohe Systemaufrufe für die Prüfung von Core als Grenze. | `AGENTS.md` §3.8 | `harness/sensors/zahlenformat.md` · „kein Prozessstart“ | nein — `make test` bleibt grün, Probe P-2 | Umweg einer Prüfung fehlt in „Grenze“ |
| R-2 | INFO | „Grenze“ 9 nennt `cmp.Ordered` „in Feldern und beim Rechnen“ als Befund. In Diensten genügt schon ein Parameter: `func Ordne[K cmp.Ordered](s []K) { slices.Sort(s) }` ist rot. | Maintainability | `harness/sensors/zahlenformat.md` · „`cmp.Ordered` lässt Float32 zu“ | ja — `make test`, Probe P-3 | Sensor-Seite ungenauer als der Code |

## Neue Lücken durch die vier Änderungen

- **Generische Signaturen übersprungen:** keine Lücke gefunden. Aufruf und Wert von `Hole[int]` mit Ergebnis
  `[]float32`, die Deklaration einer generischen Funktion mit `[]float32` und `Halte[float32]` sind rot.
- **Typargumente nur bei der Standardbibliothek:** Eigene Typen werden über ihren Aufbau erkannt, auch ein rekursiver
  Typ mit `atomic.Pointer[T]`. Neu grün ist ein Speicher hinter einer eigenen generischen Schnittstelle, etwa
  `Speicher[*audio.Block]` im Dienst oder `Speicher[float32]` im Modell. „Grenze“ 4 deckt das ab.
- **Typbedingung mit `|`:** keine Lücke gefunden, Rechnung und Umwandlung bleiben rot.
- **Lokale Namen in der Umwandlung:** keine Lücke gefunden. Exportierte Methode und exportiertes Feld an einem nicht
  exportierten Typ, Alias, Schnittstelle, generische Funktion und Funktionsvariable sind rot.

## Belege

Alle Proben liefen gebündelt über `make test` in einer Kopie von `5d2f6df`, die danach gelöscht wurde. Die Pakete lagen
unter den echten Pfaden, geprüft hat der unveränderte `TestZahlenformat`.

- **P-1, zulässiger Code** zu N-3, N-4, N-5 und N-10: Exit 0.
- **P-2, Umwege:** roher Systemaufruf, `net/http/cgi` und Speicher hinter generischen Schnittstellen: Exit 0.
- **P-3, Verstöße:** alle oben als rot genannten Fälle gemeldet, je Fall in allen vier Läufen.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/bootstrap` | geprüft, ohne weiteren Befund |
| `src/hexagon/model/audio` | geprüft, ohne Befund |
| SPEC-113 und [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) | geänderte Sätze geprüft, ohne Befund |

**Nicht geprüft:** `make gates` und seine übrigen Teile außer den hier genannten Läufen, Ausführung auf arm64, `plugin`
am echten Pfad, der übrige Inhalt der Dokumente. `make lint` lief einmal am unveränderten Stand der Kopie: grün.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 1 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Umweg einer Prüfung fehlt in „Grenze“ · Sensor-Seite ungenauer als der Code

## Verdikt

**Merge-blockierend:** nein. N-1 bis N-11 sind behoben oder angenommen. R-1 und R-2 betreffen den Wortlaut der
Sensor-Seite.

**Übergabe:** Findings gehen an den Implementer, die Finding-Klassen zusätzlich in die Slice-Closure §7. Der Report
ersetzt keine Verifikation gegen die DoD.
