# Review-Report: slice-pegel-lauf — 2027-01-01

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `slice-pegel-lauf`, Diff `de248a7..191275c` (Architektur und Importregel `50bb143`, Spezifikation
`394d59f`, Plan `f80d3f9`, Code `191275c`)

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

- Slice-Plan `slice-pegel-lauf`, dazu `slice-pegel-lesebetrieb` und `slice-pegel-auftrag` in `open/`
- Freigabe des Auftraggebers: ARC-004 darf ARC-006 direkt verwenden, danach Umsetzung des Slices
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- [LH-FA-03](../../spec/lastenheft.md#lh-fa-03--analysemodule-auswählen-und-erweitern),
  [LH-FA-04](../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen),
  [LH-QA-05](../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit)
- [SPEC-017](../../spec/specification.md#spec-017--diagnose),
  [SPEC-030](../../spec/specification.md#spec-030--auftragsgrenzen-und-ablauf),
  [SPEC-033](../../spec/specification.md#spec-033--blockübergaben-und-modulbindung),
  [SPEC-037](../../spec/specification.md#spec-037--pcm-freigabe-und-modulzustände),
  [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
  [SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl),
  [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port),
  [SPEC-059](../../spec/specification.md#spec-059--deterministische-wiederholung-und-modultests),
  [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) und die
  [Fehler-Codes](../../spec/specification.md#4-fehler-codes-und-logging-felder)
- Architektur §1, §2 und §4 mit ARC-004, ARC-005, ARC-006 und ARC-011
- `AGENTS.md` §3
- Beobachtungen `BEO-GES/architektur-abschnitte-uneinig`, `BEO-GES/datenrennen-ungeprueft` und
  `BEO-GES/pruefung-laesst-umwege-offen`
- Report zu `slice-pegel-planung`

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Scheitert ein Modul, entfallen auch fertige Ausgaben und offene Fenster unabhängiger Module. SPEC-030 sieht vor, dass ein Modulfehler nur seine abhängigen Pfade beendet und ein unabhängiger Pfad sein Ergebnis noch abschließen kann. Die neue Regel in SPEC-052 schließt das aus, ohne SPEC-030 zu nennen. Fall: Neben dem Pegelmodul scheitert ein zweites Modul bei Frame 1023, die schon berechnete Messung [0,1024) fehlt dann im Ergebnis. Mit dem Pegelmodul allein tritt der Fall nicht ein. | [SPEC-030](../../spec/specification.md#spec-030--auftragsgrenzen-und-ablauf), [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port) | `spec/specification.md` · „verwirft der Dienst die Ausgaben aller Module aus diesem Schritt“, `src/hexagon/services/steuerung/ausfuehrung.go` · „reiht es keine davon ein“ | ja — Probe P-3 | Zwei Stellen der Spezifikation uneinig über Inhalt |
| F-2 | MEDIUM | Ein beendeter Lauf behält seine Modulinstanzen mit ihren Samplepuffern. SPEC-037 verlangt die Freigabe temporärer Bereiche nach der letzten Nutzung durch Abschluss und Abbruch. Fall: 50 beendete Läufe mit Fenster 192 000 und einem Kanal halten 77 MB, bei acht Kanälen sind es rechnerisch 12,3 MB je Lauf. Die „GRENZE“ nennt nur den letzten Stand, und der Plan verschiebt nur das Entfernen beendeter Läufe. | [SPEC-037](../../spec/specification.md#spec-037--pcm-freigabe-und-modulzustände) | `src/hexagon/services/steuerung/steuerung.go` · „Ein beendeter Lauf bleibt mit seinem letzten Stand im Speicher“ | ja — Probe P-2 | Speicher nach Laufende nicht freigegeben |
| F-3 | MEDIUM | Der neue Driven Port „Ergebnisstand anlegen“ hat mit der Ablage einen Adapter, aber keinen Vertragstest. Die Kopplung im Portpaket sagt ihn für jeden Adapter zu. Fall: Ein zweites Ziel, das einen vorhandenen Stand beim Anlegen leert oder fehlenden Platz anders meldet, besteht den gemeinsamen Test. Nicht HIGH, weil weder Schicht noch Werkzeug noch Hard Rule verletzt ist und die Ablage beide Ablehnungen in eigenen Tests hält. | [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) | `src/hexagon/ports/driven/ergebnis.go` · „type Ergebnisanlage interface“ | nein — gelesen, kein Gate prüft das Vorhandensein | Neuer Port ohne Vertragstest |
| F-4 | MEDIUM | Mehrere Zusagen der Steuerung hält kein Test. Grün bleiben: Ein Modulfehler beim Abschluss verwirft eine bei Rückstau zurückgehaltene Messung, eine Grenze macht aus einem anstehenden Modulfehler `incomplete`, `Starte` ohne Sperre, `SetzeFort` ohne Sperre, ein anderer Grund beim Abbruch, `technical_error` im Abschluss `incomplete`. Fall: Eine spätere Änderung verliert so eine Messung oder meldet das falsche Ende, `make test` bleibt grün. Der vorliegende Code verhält sich in allen geprüften Fällen richtig. | `AGENTS.md` §3.8, [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port) | `src/hexagon/services/steuerung/ausfuehrung.go` · „Ein Abbruch oder ein Modulfehler bleibt das Ende“ | ja — Probe P-5, sechs Verstöße ohne roten Test | Test hält neue Zusage nur zum Teil |
| F-5 | LOW | Die Zeile zu SPEC-088 nennt als Bedingung, dass das Modul keinen Bedarf nennt. Nach der Ergänzung in SPEC-033 gilt der Code auch beim zweiten Stillstand mit Bedarf. Die Tabelle ist nicht angepasst. | [SPEC-033](../../spec/specification.md#spec-033--blockübergaben-und-modulbindung), [SPEC-088](../../spec/specification.md#4-fehler-codes-und-logging-felder) | `spec/specification.md` · „Modul verbraucht nichts und nennt keinen Bedarf“ | nein — gelesen | Zwei Stellen der Spezifikation uneinig über Inhalt |
| F-6 | LOW | Architektur §2 nennt für ARC-011 in der Komponententabelle nur Driven Ports für Veröffentlichung und bestätigte Revisionen und schließt nicht genannte aus. Die Porttabelle desselben Abschnitts ordnet ARC-011 seit diesem Diff auch das Anlegen zu, und der Code verwendet es. | Architektur §2, [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) | `spec/architecture.md` · „Driven Ports für Veröffentlichung und bestätigte Revisionen“ | nein — gelesen | Architektur-Abschnitte uneinig |
| F-7 | LOW | `Uebergib` sagt zu, dass der Lauf bei einem `audio.Eingabefehler` unverändert ist. Liefert ein Modul diese Art, findet `errors.As` sie auch im `Modulfehler`, obwohl der Lauf mit `failed` beendet ist. Dasselbe gilt für `modul.Zustandsfehler`. Mit dem Pegelmodul ist das nicht erreichbar, weil die Zeitachse dieselben Bedingungen vorher prüft. | [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port), Maintainability | `src/hexagon/ports/driving/lauf.go` · „Der Block passt nicht zum Lauf, der Lauf ist unverändert“ | nein — Probe P-3 | Fehlerart nicht eindeutig |
| F-8 | LOW | Erreicht ein Abbruch die Grenze der Ablage, entfallen ausstehende Messungen, und der Stand nennt keine Diagnose. SPEC-014 verlangt, den Grund zu melden. Der Aufrufer erfährt nur „abgebrochen“ und nicht, dass dem Teilstand Messungen fehlen. | [SPEC-014](../../spec/specification.md#4-fehler-codes-und-logging-felder) | `src/hexagon/model/lauf/lauf.go` · „Bei einem Abbruch fehlt sie“ | nein — der vorhandene Test „beim Abbruch“ verlangt die fehlende Diagnose | Verlust ohne Meldung |
| F-9 | LOW | Die Diagnose eines Modulfehlers trägt nur dann einen Fehlercode, wenn die Ursache zufällig einen hat. Bei falscher Framezahl und beliebigen Modulfehlern fehlt er. SPEC-017 verlangt einen Code in jeder Diagnose, für ein gescheitertes Modul legt die Spezifikation keinen fest. | [SPEC-017](../../spec/specification.md#spec-017--diagnose) | `src/hexagon/model/lauf/lauf.go` · „Modulfehler beendet einen Lauf“ | nein — Probe P-3 | Diagnose ohne Fehlercode |
| F-10 | LOW | Der Kommentar sagt ohne Einschränkung zu, dass die Folge der Datensätze nicht von der Blockteilung abhängt. Das gilt nur für Module, die ihren Bedarf nennen. Zwei Module ohne Bedarf ergeben bei einem Block aus drei Frames a, a, a, b, b, b und bei drei Blöcken a, b, a, b, a, b. SPEC-059 lässt die andere Reihenfolge zu, an einer Grenze sind dann aber andere Messungen bestätigt. | [SPEC-059](../../spec/specification.md#spec-059--deterministische-wiederholung-und-modultests), `AGENTS.md` §3.7 | `src/hexagon/services/steuerung/ausfuehrung.go` · „hängt nicht von der Blockteilung ab“ | nein — Probe P-1 | Zusage im Kommentar ohne ihre Voraussetzung |
| F-11 | INFO | „Schritt“ ist in SPEC-052 nicht erklärt. Scheitert ein Modul bei Frame 3, endet der Abschluss bei einem Block aus fünf Frames bei 0, bei einzelnen Frames bei 3. Die bestätigten Messungen unterscheiden sich entsprechend. | [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port) | `spec/specification.md` · „Ausgaben aller Module aus diesem Schritt“ | nein — Probe P-1 | Begriff der Spezifikation nicht festgelegt |
| F-12 | INFO | Während Abschluss oder Abbruch rechnen und zustellen, nennt die Beobachtung noch `analysis`. Die Phasen `completing` und `cancelling` erscheinen nur bei Rückstau. SPEC-067 unterscheidet Abschlussphase und laufenden Abbruch. Mit der Ablage im Speicher ist diese Zeit sehr kurz. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) | `src/hexagon/services/steuerung/ausfuehrung.go` · „defer a.zeige()“ | nein — Probe P-4 | Zwischenzustand nicht beobachtbar |

## Ergänzungen der Spezifikation

Code und Ergänzungen stimmen überein: Grenze, Zielausfall, Modulfehler, späterer Abschluss oder Abbruch, PCM nach dem
Laufende, zurückgewiesener Block und wiederholter Stillstand verhalten sich wie beschrieben. Offen sind die Bezüge zu
älteren Stellen der Spezifikation in F-1 und F-5 und der Begriff in F-11.

## Belege

Die Proben liefen über `make test` in zwei Kopien von `191275c`. Dort waren die Tests unter `src/bootstrap` entfernt
und das Target auf die Pakete `steuerung`, `ergebnisse`, `zeit` und `audio` begrenzt.

- **P-1, Blockteilung.** Zwei Module ohne Bedarf und ein Modul, das bei Frame 3 scheitert, je mit großen und kleinen
  Blöcken. Ergebnis in F-10 und F-11.
- **P-2, Speicher.** 50 Läufe gestartet und abgeschlossen, danach zweimal aufgeräumt: 77 056 544 Byte mehr belegt.
- **P-3, Modulfehler.** Ein Modul liefert `audio.Eingabefehler`: erkannt, Stand beendet mit `failed`. Pegelmodul und
  ein Modul, das im zweiten Schritt scheitert: bestätigt sind nur dessen erste Ausgabe und der Abschluss [0,1023),
  die Diagnose hat keinen Code.
- **P-4, Beobachtung im Ziel.** Beim Angebot des Abschlusses nach einem Abbruch nennt der Stand `analysis`.
- **P-5, Verstöße.** Ohne roten Test: die sechs aus F-4. Rot: `Uebergib` ohne Sperre, Bedarf nicht nachgeführt,
  Zielausfall ohne Ende, Diagnose eines Abbruchs durch die Grenze gesetzt, Stillstand über Fortschritt hinweg gezählt.
- **P-6, Zufallsvergleich.** 6000 Läufe mit drei Fensterlängen, zufälligen Blöcken, Rückstau, Grenze, Ausfall, falschen
  Blöcken, Abschluss und Abbruch, verglichen mit einem ungestörten Lauf: kein verlorener oder doppelter Datensatz, jede
  bestätigte Position richtig, jedes Ende richtig. Enden: 2462 abgebrochen, 1593 vollständig, 1049 fehlerhaft, 896
  unvollständig. Modulfehler kamen darin nicht vor.
- **P-7, Gleichzeitigkeit.** Acht Goroutinen mit je 300 Läufen, dazu P-6 und die vorhandenen Tests zu gleichzeitigem
  Ende und Beobachtung mit `GOFLAGS=-race`: kein Datenrennen.
- **P-8, Modulfehler mit Rückstau.** Die zurückgehaltene Messung wird noch bestätigt. Folgt darauf eine Grenze, bleibt
  das Ende `failed` mit der Diagnose des Moduls.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model/audio` | geprüft, ohne Befund: Ausschnitt ohne Kopie, Grenzen gehalten, Kapazität begrenzt |
| `src/hexagon/model/lauf` | geprüft, ohne weiteren Befund als F-8 und F-9 |
| `src/hexagon/ports/driving` | geprüft, ohne weiteren Befund als F-7: kleine Schnittstellen, nur das Modell importiert |
| `src/hexagon/ports/driven` | geprüft, ohne weiteren Befund als F-3 |
| `src/hexagon/services/ergebnisse` | geprüft, ohne Befund: Reihenfolge, Abschluss nach SPEC-051, eigene Werte je Datensatz, zugestellter Speicher frei |
| `src/hexagon/services/steuerung` | geprüft, ohne weiteren Befund als F-1, F-2, F-4 und F-10 bis F-12: erstes Ende gewinnt, höchstens ein Abschluss, keine Unterscheidung nach Modulkennungen |
| `src/hexagon/services/zeit` | geprüft, ohne Befund: Ablehnung ohne Wirkung, fehlende Lücken als Grenze genannt |
| `src/bootstrap/full` | geprüft, ohne Befund: nur ein Test, Sollwerte aus SPEC-050 |
| `.a-check.yml` | geprüft, ohne Befund: eine Kante, sie entspricht der Freigabe und Architektur §2 |
| `spec/architecture.md` | geprüft, ohne weiteren Befund als F-6: keine ADR-Bezüge, keine Planung |
| `spec/specification.md` | geprüft, ohne weiteren Befund als F-1, F-5 und F-11: keine `ARC-*`-Kennung in der Änderung |
| `docs/plan/planning` | geprüft, ohne Befund: reine Verschiebungen als eigene Commits, Zustandsfelder ohne Chronik, Aufgaben an Folge-Slices dort genannt |

**Nicht geprüft:** `make gates` (laut Auftrag auf `191275c` grün, nicht wiederholt), Laufzeit und Wartezeit eines
Abbruchs bei acht Kanälen und starker Überdeckung, Ausführung auf arm64, Verstöße in `src/bootstrap/full`, Erfüllung
der DoD.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 4 |
| LOW | 6 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Zwei Stellen der Spezifikation uneinig über Inhalt · Speicher nach Laufende nicht
freigegeben · Neuer Port ohne Vertragstest · Test hält neue Zusage nur zum Teil · Architektur-Abschnitte uneinig ·
Fehlerart nicht eindeutig · Verlust ohne Meldung · Diagnose ohne Fehlercode · Zusage im Kommentar ohne ihre
Voraussetzung · Begriff der Spezifikation nicht festgelegt · Zwischenzustand nicht beobachtbar

Die Klassen von F-1 und F-5 und von F-10 traten schon im Review zu `slice-pegel-planung` auf, dort als F-3 und F-6.
F-6 gehört zu `BEO-GES/architektur-abschnitte-uneinig`, die dieser Diff als gestrichen führt.

## Verdikt

**Merge-blockierend:** ja, wegen F-1 bis F-4.

**Übergabe:** Findings gehen an den Implementer, F-1 zusätzlich als offene Frage zur Spezifikation an den Planner. Die
Finding-Klassen gehen in die Slice-Closure §7. Der Report ersetzt keine Verifikation gegen die DoD.
