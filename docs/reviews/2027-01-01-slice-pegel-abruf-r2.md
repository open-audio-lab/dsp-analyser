# Review-Report: slice-pegel-abruf, zweiter Lauf — 2027-01-01

**Review-Art:** Code — Nachprüfung der Korrekturen, geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen
die DoD.

**Gegenstand:** Diff `e827818..b0d43c5`

**Skill:** `.harness/skills/reviewer.md` @ `cf010e7` ·
**Modell:** claude-opus-5-6 · **Datum:** 2027-01-01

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

- Erster Report zu `slice-pegel-abruf` vom selben Tag, aus der Verifikation der Befund V-1
- Slice-Plan `slice-pegel-abruf`
- [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse)
- [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
  [SPEC-118](../../spec/specification.md#7-festlegungen-der-harness-werkzeuge)
- `AGENTS.md` §3

---

## Stand der früheren Befunde

| Befund | Ergebnis | Beleg |
|---|---|---|
| F-1 | behoben | 24 stockende Abrufe über 8 ersetzte Ergebnisse: Der Speicher bleibt zwischen 107 und 118 MB, vorher wuchs er auf 633 MB (P-1). Die Spezifikation nennt den Abbruch |
| F-2, V-1 | behoben | `make full-check` trägt Commit und Version ein und wird ohne `-buildvcs=auto` rot (P-3). Rest in N-2 |
| F-3 | behoben | Beide Verstöße aus dem ersten Lauf sind jetzt rot: `TestEndeNachFreigabe` und `TestStockenderAbruf` (P-2) |
| F-4 | behoben | n ist der Wert `frames`, markierte Lücken zählen an beiden Stellen mit |
| F-5 | behoben | `status_test.go` ist formatiert. Die zwei älteren Dateien liegen außerhalb des Diffs |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | MEDIUM | Der Code ist richtig, aber kein Test hält, dass ein fertiger Abruf nicht mehr vorgemerkt ist. Ohne das Entfernen trifft das nächste Ersetzen die weiterverwendete Verbindung, und eine spätere, unbeteiligte Antwort bricht ab. Browser verwenden Verbindungen weiter. Die Auftrags- und Statustests des Pakets `web` bleiben dabei grün, die eigene Probe wird rot (P-2). Ebenso grün bleibt das Weglassen der aufgehobenen Frist, die der Kommentar zusagt. MEDIUM wie F-3, weil sich das Muster wiederholt. | `AGENTS.md` §3.8 | `src/adapters/driving/web/status.go` · „delete(a.abrufe, abruf)“ (Z. 101) und „hebt auch die Frist eines Abbruchs auf“ (Z. 96) | ja, mit einem Test, der nach einem gelesenen Ergebnis ersetzt und dieselbe Verbindung weiterverwendet | Test hält neue Zusage nur zum Teil |
| N-2 | LOW | `make full-check` prüft jetzt den Commit, die Festlegung des Gates nennt das nicht. SPEC-118 verweist weiter nur auf die Bauangaben aus SPEC-116, ebenso die Sensor-Seite zum Zahlenformat. Dass die Prüfung ohne Repo und in einem Repo ohne Commit still entfällt, steht nur als Kommentar im Skript, nicht unter „Grenze“. In beiden Fällen war der Lauf grün mit `(devel)` (P-3). | [SPEC-118](../../spec/specification.md#7-festlegungen-der-harness-werkzeuge), `AGENTS.md` §3.8 | `tools/harness/full-check.sh` · „Ohne Repo, etwa in einer Kopie der Dateien“, `harness/sensors/zahlenformat.md` · „Bauangaben in `make core-check` und `make full-check`“ | nein | Gate prüft mehr, als seine Festlegung nennt |

## Geprüfte Abläufe ohne Befund

- **Wiederverwendung der Verbindung:** 6 Klienten fragten unter dem Race Detector 15 s lang auf weiterverwendeten
  Verbindungen ab, während 74 Läufe einander ersetzten. 298 Ergebnisse brachen ab, 139 kamen ganz an, 6750
  Folgeabrufe gelangen alle. Nach einem Abbruch schließt der Server die Verbindung.
- **Abruf genau beim Ersetzen:** Vormerken und Ersetzen liegen unter demselben Schloss. Ein Abruf ist entweder
  vorgemerkt und bricht ab, oder er erhält 404. Kein abgebrochenes Ergebnis sah vollständig aus.
- **Datenrennen:** keines, weder in der Probe noch in `make race-check`.
- **Mehrere stockende Abrufe:** Drei je Lauf teilen sich ein Ergebnis. Alle 21 Abrufe ersetzter Läufe endeten mit
  Lesefehler. Das Programm endet trotz der drei letzten nach 2,0 s mit Exitcode 0.

## Belege

Die Proben liefen in einer Kopie von `b0d43c5` über `make` mit eigenem Cache-Verzeichnis. Die Kopie ist gelöscht.

- **P-1, stockende Abrufe.** 8 Läufe mit je 113 352 Messungen und drei Abrufen ohne Lesen. VmRSS nach jedem Lauf in
  MB: 107, 118, 115, 114, 111, 114, 117, 115.
- **P-2, Verstöße im Code.** 5 Änderungen einzeln, geprüft mit den Auftrags- und Statustests des Pakets `web`.

  | Ergebnis | Änderung |
  |---|---|
  | rot | kein Abbruch beim Ersetzen, Platz frei vor dem Löschen, ganze Antwort im Puffer |
  | grün | Abruf bleibt vorgemerkt (N-1), Frist bleibt bestehen (N-1) |

  Die erste grüne Änderung ergab in der Probe mit weiterverwendeten Verbindungen „unexpected EOF“ beim Abruf des
  Auftragsstands. Die zweite lief nicht gegen diese Probe.
- **P-3, `make full-check`.**

  | Umgebung | Ergebnis | Version im Programm |
  |---|---|---|
  | Repo mit Commit | grün | Pseudoversion mit Commit, für amd64 und arm64 |
  | Repo mit Commit, ohne `-buildvcs=auto` | rot | — |
  | kein Repo | grün | `(devel)` |
  | Repo ohne Commit | grün | `(devel)` |

  Meldet `programmversion` fest `(devel)`, wird `TestFullAuftrag` im Repo rot. Das vorhandene Programm unter `bin/full`
  nennt `b0d43c5296f6`.
- **P-4, Sensoren in der Kopie.** `make lint`, `make race-check` und `make full-check` grün.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driving/web` | geprüft, ohne weiteren Befund als N-1 |
| `tools/harness` | geprüft, ohne weiteren Befund als N-2 |
| `spec/specification.md` | geprüft, ohne weiteren Befund als N-2: keine `ARC-*`-Kennung, neue Sätze ohne Widerspruch |
| `harness/README.md` | geprüft, ohne Befund: Die Zeile nennt die neue Prüfung und ihre Bedingung |

**Nicht geprüft:** `make gates` als Ganzes, `make test` als Ganzes, `make web-check`, `make web-bundle-check` und
`make browser-check`, echte Browser beim Abbruch eines Abrufs, das Programm für arm64 im Betrieb, ein Bau in einem
Arbeitsbaum von `git worktree` und die Erfüllung der DoD.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 1 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Test hält neue Zusage nur zum Teil · Gate prüft mehr, als seine Festlegung nennt

## Verdikt

**Merge-blockierend:** ja, wegen N-1. Es fehlt nur der Test, das Verhalten war in allen Proben richtig. Alle fünf
früheren Befunde und V-1 sind behoben.

**Übergabe:** N-1 und N-2 gehen an den Implementer. Die Finding-Klassen gehen in die Slice-Closure §7. Der Report
ersetzt keine Verifikation gegen die DoD.
