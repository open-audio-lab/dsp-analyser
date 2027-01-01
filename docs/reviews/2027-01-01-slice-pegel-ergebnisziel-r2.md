# Review-Report: slice-pegel-ergebnisziel, Nachprüfung — 2027-01-01

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `slice-pegel-ergebnisziel`, Commit `cdd1dd2` (Diff `18b0d84..cdd1dd2`), der F-1 bis F-10 aus
`2027-01-01-slice-pegel-ergebnisziel.md` und V-1 bis V-5 aus `2027-01-01-slice-pegel-ergebnisziel-verifikation.md`
beheben soll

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

- Slice-Plan `slice-pegel-ergebnisziel`, dazu `slice-pegel-auftrag` in `open/`, und die beiden oben genannten Reports
- Vorgaben des Auftrags: Der Hinweis zum Arbeitsspeicher (F-8, V-3) folgt mit der Closure-Notiz. Über ein Gate mit
  Prüfung auf Datenrennen entscheidet der Auftraggeber
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- [SPEC-003](../../spec/specification.md#spec-003--ergebnisdatensatz),
  [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
  [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
  [SPEC-070](../../spec/specification.md#3-defaults-und-konstanten)
- `AGENTS.md` §3, vor allem §3.7 und §3.8

---

## Stand der früheren Befunde

| Befund | Stand | Beleg |
|---|---|---|
| F-1, V-2 | behoben | Fehlt die Sperre in einer der vier Methoden oder in allen, ist `make test` in 30 von 30 Paketläufen rot. Die Grenze steht am Test. Was ohne Prüfung auf Datenrennen offen bleibt, nennt N-4 |
| F-2 | behoben | Ein Ziel mit einem gemeinsamen Strom aus JSON-Zeilen besteht mit `GemeinsamerAusfall` ohne Befund. Ohne Bedarf gesetzt, wird die Ausnahme gemeldet. Lücke dabei siehe N-2 |
| F-3 | behoben | Werte als JSON-Objekt und umgekehrte Reihenfolge bleiben ohne Befund. Doppelte und fehlende Werte werden gemeldet. Nebenwirkung siehe N-1 |
| F-4, V-1 | behoben | Alle fünf Verfälschungen aus F-4 und alle fünf aus V-1 haben ein fehlerhaftes Ziel, das der Vertragstest meldet. Nebenwirkung siehe N-3, Rest siehe N-5 |
| F-5 | behoben | Die Attrappe mit unnötigem `OhneStandNachAusfall` wird gemeldet, der Test dazu besteht |
| F-6 | behoben | Beide Kommentare nennen die geltende Zusage im Indikativ |
| F-7 | übertragen | `slice-pegel-auftrag` führt das Risiko in §6 mit offenem Ausgang |
| F-8, V-3 | offen, wie vereinbart | Der Kommentar der Ablage nennt die Abweichung in beide Richtungen. Der Ausgang des Risikos in Plan §6 steht noch aus |
| F-9 | behoben | Der Kommentar zu `Bedarf` nennt den Teil über der Abschlussreserve |
| F-10 | behoben | [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering) nennt SPEC-015 nach dem Entfernen, die Ablage verhält sich so |
| V-4 | behoben | Sperrt ein zu großer Abschluss weitere Messungen nicht, ist `TestAbschlussMitWerten` rot |
| V-5 | behoben | Alle Kommentare zur Zählweise nennen SPEC-067. SPEC-070 steht nur noch bei der Grenze selbst |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | LOW | Der Vergleich ohne Reihenfolge gilt auch für den Datensatz des Aufrufers. Ein Ziel, das dessen Werte an Ort und Stelle sortiert, bleibt deshalb ohne Befund. Kommentar und Port sagen zu, dass der Datensatz beim Aufrufer bleibt. Mit dem genauen Vergleich an dieser Stelle entstehen 26 Befunde, die Fassung vor dem Commit verglich so. Betroffen wäre ein Dienst, der denselben Datensatz gleichzeitig weiterverwendet. | `AGENTS.md` §3.8 | `src/hexagon/ports/driven/vertrag/ergebnis.go` · „if !gleicherDatensatz(vorher, d) {“ (Zeile 337) | ja — Probe P-2, `make test` bleibt mit dem Verstoß grün | Vertragstest hält neue Zusage nur zum Teil |
| N-2 | LOW | Bei `GemeinsamerAusfall` bietet der Test dem anderen Auftrag nur einen Datensatz an. Ein Ziel, das den anderen Auftrag danach wieder annimmt, bleibt ohne Befund. Der Kommentar sagt, er falle „ebenso aus“. Für den ersten Auftrag prüft der Test vier Angebote. Ein zweiter Versuch kann nach [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering) eine beschädigte Zeile verlängern. | [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering), `AGENTS.md` §3.8 | `src/hexagon/ports/driven/vertrag/ergebnis.go` · „anderer Auftrag nach gemeinsamem Ausfall“ (Zeile 240) | ja — Probe P-2, `make test` bleibt mit dem Verstoß grün | Vertragstest hält neue Zusage nur zum Teil |
| N-3 | LOW | Der Vertragstest liest dieselbe Sicht in zwei verschränkten Durchläufen. Der Port nennt das nicht als Zusage, er verlangt nur bei jedem Durchlauf dieselben Datensätze. Hält ein Leser während des Durchlaufs eine Sperre, bleibt der Test ohne Meldung hängen, statt einen Befund zu liefern. | [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering), `AGENTS.md` §3.8 | `src/hexagon/ports/driven/vertrag/ergebnis.go` · „l.verschraenkt(l.soll[auftragA], spaeter)“ (Zeile 278) | ja — Probe P-2 | Vertragstest verlangt mehr als der Port |
| N-4 | INFO | Eine vorhandene, aber zu schwache Sperre fällt selten auf: Lesesperre beim Veröffentlichen in fünf von sechs Läufen grün, Sicht erst nach der Freigabe gebildet in sechs von sechs. Mit nur einem Prozessor bleibt auch die ganz fehlende Sperre grün. Die Grenze am Test deckt das ab. Mit Prüfung auf Datenrennen sind beide schwachen Sperren rot und die Ablage grün. Das gehört zur Entscheidung des Auftraggebers über das Gate. | `AGENTS.md` §3.8 | `src/adapters/driven/speicher/ablage_test.go` · „Eine fehlende Sperre fällt auf“ (Zeile 282) | ja — Probe P-1 | Test zur Nebenläufigkeit erkennt schwache Sperre nicht |
| N-5 | INFO | Lücken kommen nur ohne Kanal und ohne Werte vor, `technical_error` nur beim Abschluss. Ein Ziel, das Kanal oder Werte einer Lücke weglässt oder eine Messung mit technischem Fehler als `not_executed` ablegt, bleibt ohne Befund. Das Pegelmodul liefert solche Datensätze nicht. | [SPEC-003](../../spec/specification.md#spec-003--ergebnisdatensatz) | `src/hexagon/ports/driven/vertrag/ergebnis.go` · „ohneWerte(auftragA, 4, modul.ArtLuecke“ (Zeile 153) | ja — Probe P-2 | Vertragstest hält neue Zusage nur zum Teil |

Vorschläge, die Entscheidung liegt beim Implementer: bei N-1 den Datensatz des Aufrufers samt Reihenfolge vergleichen,
bei N-2 ein zweites Angebot und einen Abschluss ergänzen, bei N-3 die Zusage am Port nennen.

## Belege

Alle Proben liefen über `make` in drei Kopien von `cdd1dd2`, die danach gelöscht wurden. Ohne Änderung waren dort grün:
`make test`, `make lint`, `make arch-check`, `make core-check`, `make full-check` und `make docs-check-host`.

- **P-1, Sperren.** Je drei Kopien der Ablage ohne Sperre in „Stand“, „Veröffentlichen“, „Eröffnen“, „Entfernen“ und
  überall, zwei Läufe auf 20 Prozessoren: alle 30 rot, im ersten Lauf durchweg Abbruch wegen gleichzeitigen Zugriffs
  auf die Map. Mit `GOMAXPROCS=2` alle 15 rot, mit `GOMAXPROCS=1` alle 15 grün. Sperre nur um den Zugriff auf die Map:
  6 von 6 rot, die Belegung stimmt am Ende nicht. Mit `GOFLAGS=-race` und verringerter Testmenge: beide schwachen
  Sperren aus N-4 rot, unveränderte Ablage und Vertragstest grün.
- **P-2, Vertragstest.** Ein Ziel mit JSON-Zeilen, gemeinsamem Strom und Werten als Objekt: kein Befund, auch nicht mit
  dem genauen Vergleich aus N-1. Hüllen um die Attrappe für N-1, N-2 und N-5: je kein Befund. Werte verdoppelt oder ein
  Wert mit der Zahl null weggelassen: gemeldet. Leser mit Sperre im Durchlauf: nach fünf Sekunden ohne Ergebnis.
- **P-3, zu großer Abschluss.** Ablage sperrt danach weitere Messungen nicht: `TestAbschlussMitWerten` rot.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model/ergebnis` | geprüft, ohne Befund: nur Kommentare geändert, sie entsprechen Code und Spezifikation |
| `src/hexagon/ports/driven/vertrag` | geprüft, ohne weiteren Befund als N-1, N-2, N-3 und N-5 |
| `src/adapters/driven/speicher` | geprüft, ohne weiteren Befund als N-4: im Produktcode nur Kommentare geändert, Erwartungswerte der neuen Tests nachgerechnet |
| `spec/specification.md` | geprüft, ohne Befund: ein Satz ergänzt, keine `ARC-*`-Kennung, kein Widerspruch zur Ablage |
| `docs/plan/planning/open` | geprüft, ohne Befund: Risiko mit offenem Ausgang in der Form der übrigen |

**Nicht geprüft:** `make gates` als Ganzes, `make web-check`, `make web-bundle-check` und `make browser-check` (die
Kopien lagen ohne installierte Pakete vor, der Commit ändert keine Web-Datei), ein vollständiger Lauf mit Prüfung auf
Datenrennen (der erste Versuch endete an der Zeitgrenze von 170 Sekunden), arm64, Erfüllung der DoD.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 3 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Vertragstest hält neue Zusage nur zum Teil (dreimal) · Vertragstest verlangt mehr als
der Port · Test zur Nebenläufigkeit erkennt schwache Sperre nicht

## Verdikt

**Merge-blockierend:** nein. F-1 bis F-6, F-9 und F-10 sowie V-1, V-2, V-4 und V-5 sind behoben, F-7 ist auf
`slice-pegel-auftrag` übertragen. F-8 und V-3 bleiben bis zur Closure-Notiz offen.

**Übergabe:** Findings gehen an den Implementer, die Finding-Klassen zusätzlich in die Slice-Closure §7. Der Report
ersetzt keine Verifikation gegen die DoD.
