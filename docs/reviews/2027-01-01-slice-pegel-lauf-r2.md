# Review-Report: slice-pegel-lauf, Nachprüfung — 2027-01-01

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `slice-pegel-lauf`, Commit `af51627` (Diff `d91e8bf..af51627`), der F-1 bis F-12 aus
`2027-01-01-slice-pegel-lauf.md` und V-1 bis V-4 aus `2027-01-01-slice-pegel-lauf-verifikation.md` beheben soll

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

- Slice-Plan `slice-pegel-lauf` und die beiden oben genannten Reports
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- [SPEC-017](../../spec/specification.md#spec-017--diagnose),
  [SPEC-030](../../spec/specification.md#spec-030--auftragsgrenzen-und-ablauf),
  [SPEC-033](../../spec/specification.md#spec-033--blockübergaben-und-modulbindung),
  [SPEC-037](../../spec/specification.md#spec-037--pcm-freigabe-und-modulzustände),
  [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
  [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port),
  [SPEC-059](../../spec/specification.md#spec-059--deterministische-wiederholung-und-modultests) und die
  [Fehler-Codes](../../spec/specification.md#4-fehler-codes-und-logging-felder) mit SPEC-088 und SPEC-122
- Architektur §2 mit ARC-011
- `AGENTS.md` §3, vor allem §3.7 und §3.8

---

## Stand der früheren Befunde

| Befund | Stand | Beleg |
|---|---|---|
| F-1 | behoben | Die übrigen Module behalten ihre Ausgaben und liefern ihren Teilstand. SPEC-052 nennt SPEC-030 und widerspricht ihm nicht mehr. Proben P-1 und P-2 |
| F-2 | behoben | Kein Endzustand hält eine Modulinstanz, auch nicht bei Rückstau am Ende (P-1). Den Fall mit Rückstau hält kein Test, siehe N-3 |
| F-3 | behoben, Rest begründet offen | Der Vertragstest prüft das Anlegen an leerem, gefülltem, abgeschlossenem und neuem Stand. Fehlenden Platz prüft der Adapter selbst, das nennt die „GRENZE“ des Pakets |
| F-4, V-1 | behoben | Alle sechs Verstöße aus F-4 sowie M-9, M-16 und M-22 werden jetzt gemeldet (P-2) |
| F-5 | behoben | Die Zeile zu SPEC-088 nennt den zweiten Stillstand und stimmt mit SPEC-033 überein |
| F-6 | behoben | Die Komponententabelle in Architektur §2 nennt das Anlegen |
| F-7 | behoben | Die Ursache eines `Modulfehler` steht nicht mehr in der Fehlerkette, `TestFehlercode` hält das. Folge siehe N-1 |
| F-8 | behoben | Ein Abbruch an der Grenze nennt SPEC-014 als Diagnose, das Ende bleibt `cancelled`. Zum Exitcode siehe N-4 |
| F-9 | behoben | Jeder Modulfehler hat einen Code, SPEC-088 oder den neuen SPEC-122. Die Abgrenzung zu anderen Codes fehlt, siehe N-1 |
| F-10 | behoben | Der Kommentar nennt die Voraussetzung, dass jedes Modul seinen Bedarf angibt |
| F-11 | behoben | SPEC-052 erklärt den Schritt. Die Position nach einem Modulfehler hängt weiter von der Blockteilung ab, siehe N-2 |
| F-12 | teilweise | Während der Zustellung nennt die Beobachtung `completing` oder `cancelling`. Während die Module ihre letzten Ausgaben rechnen, nennt sie weiter `analysis`, siehe N-5 |
| V-2 | behoben | Die Sensor-Seite nennt den Vergleich für den Referenzauftrag |
| V-3 | behoben | Der Port nennt die fehlenden Ereignisse als „GRENZE“ |
| V-4 | begründet offen | Die Sensor-Seite nennt, dass der Vergleich Aufträge mit paralleler Berechnung nicht umfasst. Parallele Berechnung gibt es noch nicht |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | MEDIUM | SPEC-122 gilt für jedes Scheitern eines Moduls außer SPEC-088 und überschneidet sich mit SPEC-011, SPEC-014 und SPEC-016. Die Exitcodes dazu sind verschieden. Fall: Ein Modul lehnt den Start mit einem `Konfigurationsfehler` ab. Nach SPEC-011 ist das Exitcode 2, nach SPEC-122 Exitcode 1. Erreicht ein Modul im Lauf seine eigene Grenze, steht SPEC-014 mit Exitcode 3 gegen SPEC-122 mit 1. Der Code meldet immer SPEC-122, und der ursprüngliche Code ist über die Fehlerkette nicht mehr zu finden. Mit dem Pegelmodul tritt der Fall nicht ein. Für sich wäre das LOW. Die Klasse war mit F-3 zu `slice-pegel-planung` und F-5 schon zweimal LOW, deshalb nach Skill MEDIUM. | [SPEC-122](../../spec/specification.md#4-fehler-codes-und-logging-felder), [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port) | `spec/specification.md` · „Modul scheitert beim Start oder im Lauf, außer nach SPEC-088“, `src/hexagon/model/lauf/lauf.go` · „return "SPEC-122 MODULE_FAILED"“ | nein — Probe P-3 | Zwei Stellen der Spezifikation uneinig über Inhalt |
| N-2 | LOW | Nach einem Modulfehler zählt der ganze Schritt als verbraucht, auch wenn kein Modul ihn verarbeitet hat. Fall: Das einzige Modul scheitert am ersten Frame eines Blocks aus 3000. Gemeldet werden 3000 verbrauchte Frames und der Abschluss [0,3000), vor der Änderung null. Der Modulvertrag sagt, dass bei einem Fehler nichts verbraucht ist. Die Diagnose nennt nur das Modul, nicht die Position. Bei Fehler an Frame 5 endet der Lauf mit einzelnen Frames bei 6, mit einem Block aus zehn bei 10. SPEC-052 deckt das Ende nach dem Schritt, nennt diese Folge aber nicht. | [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port), [SPEC-030](../../spec/specification.md#spec-030--auftragsgrenzen-und-ablauf) | `src/hexagon/services/steuerung/ausfuehrung.go` · „return teil.Frames(), nil“ | nein — Probe P-3 | Position nach Fehler weiter als die Verarbeitung |
| N-3 | LOW | Zwei neue Zusagen hält kein Test. Grün bleibt `make test`, wenn die Modulinstanzen erst nach der Bestätigung des Abschlusses frei werden, also bei Rückstau am Ende gehalten bleiben. Grün bleibt es auch, wenn ein zweiter Modulfehler beim Teilstand die erste Diagnose ersetzt. Der vorliegende Code verhält sich in beiden Fällen richtig. | `AGENTS.md` §3.8 | `src/hexagon/services/steuerung/ausfuehrung.go` · „Die Modulinstanzen gibt es“ und „Der erste Modulfehler bleibt die Diagnose“ | ja — Probe P-2, `make test` bleibt grün | Test hält neue Zusage nur zum Teil |
| N-4 | INFO | Ein Abbruch kann jetzt mit der Diagnose SPEC-014 enden. Die Exitcode-Tabelle führt SPEC-014 nur bei 3 und zu 4 keinen Code. Der Satz zum ersten verbindlichen Endzustand führt zu 4, die Zeile selbst nennt den Hinweis nicht. | [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port) | `spec/specification.md` · „Bestätigter Benutzerabbruch“ | nein — gelesen | Zwei Stellen der Spezifikation uneinig über Inhalt |
| N-5 | INFO | Rest von F-12: Ruft die Steuerung `Abschliessen` oder `Abbrechen` der Module auf, nennt die Beobachtung noch `analysis`. Der Kommentar zu `beende` sagt die Phase nur für die Zustellung zu und stimmt. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) | `src/hexagon/services/steuerung/ausfuehrung.go` · „if err := a.sammle(letzte); err != nil“ | nein — Probe P-3 | Zwischenzustand nicht beobachtbar |

## Belege

Die Proben liefen über `make test` in zwei Kopien von `af51627`. Dort waren die Tests unter `src/bootstrap` entfernt und
das Target auf `services/steuerung`, `ports` und `adapters/driven` begrenzt.

- **P-1, Zufallsvergleich mit Modulfehlern.** 6000 Läufe mit ein bis vier Modulen, vier Fensterlängen, zufälligen
  Blöcken, Rückstau und je Lauf höchstens einer Grenze oder einem Ausfall. Module scheitern im Schritt, am Ende oder
  nicht, der Lauf endet durch Abschluss oder Abbruch. Soll je Modul ist ein eigener Lauf ohne Steuerung bis zur
  selben Position. Kein verlorener, doppelter oder falscher Datensatz, jedes Ende und jede Position wie erwartet, kein
  Aufruf eines gescheiterten oder beendeten Moduls. In jedem zwanzigsten Lauf war nach `runtime.GC` keine Instanz mehr
  erreichbar, auch nicht bei Rückstau am Ende.

  | Ende | Läufe | davon mit Grenze | davon mit Fehler im Schritt |
  |---|---:|---:|---:|
  | `complete` | 969 | 0 | 0 |
  | `cancelled` | 952 | 28 | 0 |
  | `incomplete` | 898 | 898 | 0 |
  | `failed` mit Abschluss | 2111 | 51 | 797 |
  | `failed` durch Ausfall | 1070 | 0 | 36 |

- **P-2, Verstöße.** 24 Änderungen einzeln, 22 rot, zwei grün (N-3). Rot sind etwa die sechs aus F-4, Stillstand
  erst beim dritten Mal, Ende beim ersten gescheiterten Modul, weiterer Aufruf eines gescheiterten Moduls, fehlender
  Teilstand, Ausfall ohne Freigabe, Ursache in der Fehlerkette und eine Ablage, die Vorhandenes neu anlegt oder leert.
- **P-3, Einzelfälle.** Ergebnisse in N-1, N-2 und N-5.
- **P-4, Zeitverhalten.** Die neuen Tests und P-1 bestehen mit `GOFLAGS=-race` ohne Datenrennen, dazu zweimal mit
  `GOMAXPROCS=1` bei einem Fünftel eines Kerns. `TestAufrufeNacheinander` wartet 50 ms auf ein verbotenes zweites
  Angebot. Ein langsamer Rechner kann damit einen Verstoß übersehen, richtigen Code aber nicht rot machen. Die übrigen
  neuen Tests warten auf Kanäle oder Gruppen.
- **P-5, zulässige Ziele, gelesen.** Der Vertragstest verlangt beim Anlegen nur, was am Port `Ergebnisanlage` steht.
  Verpackte Fehler, ein gemeinsamer Ausgabestrom und Ziele ohne Anlage bleiben zulässig. Das Anlegen nach einem Ausfall
  oder Entfernen ist weder am Port geregelt noch geprüft.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/services/steuerung` | geprüft, ohne weiteren Befund als N-2, N-3 und N-5: kein Endlosaufruf zwischen Grenze und Abschluss, höchstens ein Abschluss |
| `src/hexagon/model/lauf` | geprüft, ohne weiteren Befund als N-1 |
| `src/hexagon/ports/driving` | geprüft, ohne Befund: die Liste der Fehler stimmt jetzt auch bei Modulfehlern |
| `src/hexagon/ports/driven/vertrag` | geprüft, ohne Befund: sechs fehlerhafte Ziele werden unter „Anlage“ gemeldet, kein zulässiges Ziel gesperrt |
| `src/adapters/driven/speicher` | geprüft, ohne Befund: nur der Test geändert |
| `spec/specification.md` | geprüft, ohne weiteren Befund als N-1, N-2 und N-4: SPEC-122 nur einmal vergeben, keine `ARC-*`-Kennung in der Änderung |
| `spec/architecture.md` | geprüft, ohne Befund: Komponenten- und Porttabelle nennen zu ARC-011 dasselbe |
| `harness/sensors` | geprüft, ohne Befund |

**Nicht geprüft:** `make gates` (laut Auftrag auf `af51627` grün, nicht wiederholt), `src/bootstrap/full`, Wartezeit
eines Abbruchs bei starker Überdeckung, arm64, Erfüllung der DoD.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 2 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Zwei Stellen der Spezifikation uneinig über Inhalt · Position nach Fehler weiter als
die Verarbeitung · Test hält neue Zusage nur zum Teil · Zwischenzustand nicht beobachtbar

„Zwei Stellen der Spezifikation uneinig über Inhalt“ und „Test hält neue Zusage nur zum Teil“ traten schon im Review zu
diesem Slice auf, die erste auch in dem zu `slice-pegel-planung`.

## Verdikt

**Merge-blockierend:** ja, wegen N-1. Die früheren Befunde sind behoben oder begründet offen, von F-12 bleibt ein Rest
ohne Wirkung auf Ergebnisse. Im Ablauf der Steuerung fand sich kein neuer Fehler.

**Übergabe:** Findings gehen an den Implementer, N-1 zusätzlich als offene Frage zur Spezifikation an den Planner. Die
Finding-Klassen gehen in die Slice-Closure §7. Der Report ersetzt keine Verifikation gegen die DoD.
