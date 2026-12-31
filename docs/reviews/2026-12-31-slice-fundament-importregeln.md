# Review-Report: slice-fundament-importregeln — 2026-12-31

**Review-Art:** Code — gegen Plan, Entscheidungen, harte Regeln und Konventionen, dazu eine Erprobung der neuen Gates.

**Gegenstand:** `slice-fundament-importregeln`, Diff `95a62b6..e05429b`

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

- Plan `slice-fundament-importregeln`
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md),
  [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- [LH-QA-06](../../spec/lastenheft.md#lh-qa-06--wartbarkeit),
  [LH-RB-02](../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build)
- Architektur §1 und §2, SPEC-044 und SPEC-112 bis SPEC-114, `harness/conventions.md`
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
| R-1 | HIGH | SPEC-114 nennt drei `ARC-*`-Kennungen. Es sind die einzigen in der Spezifikation, vor dem Commit gab es keine | Reviewer-Skill, HIGH „Abwärtsverweis im Spec-Stratum“ | `spec/specification.md` · „Ports verwenden unter den Diensten nur ARC-003, ARC-004 und ARC-011“ | nein, `make docs-check` bleibt grün | Abwärtsverweis im Spec-Stratum |
| R-2 | HIGH | Der Test zur Importform überspringt jedes Verzeichnis mit führendem Punkt, auch unter `src/`. Go übersetzt solche Pakete, wenn ein anderes sie importiert. Ein verbotener Import in Backticks bleibt dort bei grünem `make gates` unbemerkt | [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) „aller Go-Dateien des Repos“, SPEC-113 „für jede Go-Datei“ | `src/bootstrap/importform_test.go` · „strings.HasPrefix(d.Name(), ".")“ | ja; Fall 5 | Prüfumfang kleiner als zugesagt |
| R-3 | MEDIUM | Ein Import innerhalb des Projekts, dessen Ziel in keiner Schicht liegt, ist kein Befund. Liegt das Ziel in einem ausgenommenen Verzeichnis, fängt ihn auch `coverage: fail` nicht. Das Modell erreicht so über ein Paket unter `.harness/` einen Dienst bei grünem `make gates` | SPEC-114 „Hält jeden Import innerhalb des Projekts“, [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) | `.a-check.yml` · „Was unter edges fehlt, ist verboten“ und `harness/sensors/arch-check.md` · „Was dort fehlt, ist verboten“ | ja; Fall 7 | Prüfumfang kleiner als zugesagt |
| R-4 | MEDIUM | Die Portkanten der Dienste folgen keiner der beiden Tabellen. Tabelle 1 erlaubt jedem Dienst beide Portgruppen, die Datei sperrt sie für sechs Dienste. Tabelle 2 nennt für Planung und Ergebnisse nur Driven Ports, die Datei erlaubt ihnen auch Driving Ports. SPEC-114 und die Sensor-Seite geben die Mischung als Aussage der Architektur aus | Architektur §2, [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) „die Tabelle aus Architektur §2 abbildet“ | `.a-check.yml` · „Schichten und Kanten bilden die beiden Tabellen in spec/architecture.md §2 ab“ und `harness/sensors/arch-check.md` · „weil Architektur §2 nur ihnen welche zuordnet“ | ja; Fall 3 | Regeldatei weicht von Quelle ab |
| R-5 | LOW | Die genannte Grenze trat mit GNU Make 4.3 nicht auf. Ein einfaches Rezept findet das Programm in der Ablage, auch vor einem gleichnamigen im `PATH` des Aufrufers | `AGENTS.md` §3.7 | `repo.mk` · „GNU make bis 4.3 sucht den Befehl eines einfachen Rezepts im eigenen PATH“ | ja; Fall 13 | Aussage widerspricht Verhalten |
| R-6 | LOW | Der Satz ist mit diesem Commit überholt, der Go-Code prüft auch die Importform. Beide READMEs sind angepasst | `AGENTS.md` §6 Schritt 7 | `harness/README.md` · „der Go-Code besteht aus Tests der Umgebung“ | nein | Aussage widerspricht Verhalten |
| R-7 | LOW | Die Sensor-Seite verschweigt eine Regel und beschreibt eine Grenze missverständlich. Importiert ein Adapter einen anderen derselben Gruppe, wird das Gate rot, obwohl Architektur §2 dazu nichts sagt. Erzeugte Go-Dateien im Repo werden geprüft, die Grenze nennt sie als nicht abgedeckt | Maintainability | `harness/sensors/arch-check.md` · „Erzeugter Code und Aufrufe über Reflexion“ und „Rot heißt“ | ja; Fälle 2 und 4 | Aussage widerspricht Verhalten |
| R-8 | INFO | `make pin-check` liest a-check über den `PATH`, `make arch-check` startet die Ablage. Fehlt sie und liegt ein anderes a-check 0.27.0 am Host, sind beide Umgebungsprüfungen grün, danach endet `arch-check` mit `not found`. Der Lauf bleibt rot | [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md) | `tools/harness/environment-inventory.txt` · „repo.mk stellt sie an den Anfang von PATH“ | ja; Fall 9 | Geprüftes und gestartetes Programm verschieden |
| R-9 | INFO | Lässt sich das Verzeichnis der Ablage nicht anlegen, endet das Skript mit 1. Der Kopf nennt 1 nur für eine abweichende Prüfsumme und ein Image ohne a-check | Maintainability | `tools/harness/acheck-fetch.sh` · „AUSGAENGE: 0 abgelegt“ | ja; Fall 12 | Aussage widerspricht Verhalten |

### Folge und Vorschlag

Die Vorschläge stehen auf Wunsch des Auftrags hier, getrennt vom Befund. Der Implementer entscheidet.

| ID | Folge | Vorschlag |
|---|---|---|
| R-1 | Die Spezifikation hängt an Kennungen einer Sicht, die sich aus ihr ableitet. Eine Umbenennung dort macht sie falsch | Satz streichen oder die Dienste mit Namen nennen. Der Verweis auf Architektur §2 reicht für die Regel |
| R-2 | Die zugesagte Ergänzung zu a-check fehlt genau dort. Der Fall ist unwahrscheinlich. Er steht als HIGH, weil er gegen den Wortlaut der ADR verstößt | Nur die Ablagen ausnehmen, die auch `.a-check.yml` nennt, und die Auswahl der Dateien mit einem Test belegen |
| R-3 | Ein Umweg über ein ausgenommenes Verzeichnis hebt die Schichtregel auf. `.harness/` enthält versionierte Dateien, der Fall übersteht also einen Klon | Importe auf ausgenommene Pfade abweisen, etwa im Go-Test, oder die Grenze in SPEC-114 und auf der Sensor-Seite nennen |
| R-4 | Ein Dienst mit einem Port, den Tabelle 1 erlaubt, wird rot. Ein Driving Port in Planung oder Ergebnisse bleibt grün, obwohl Tabelle 2 ihn nicht nennt. Wer nachliest, findet keine eindeutige Quelle | Zuordnung in Architektur §2 klären, dann Regeldatei, SPEC-114 und Sensor-Seite daran ausrichten |
| R-5 | Der Kommentar begründet den Pfad im Rezept mit einem Verhalten, das hier nicht eintritt | Beobachtung mit Make-Version belegen oder den Satz auf die Festlegung kürzen, dass Rezepte die Ablage mit Pfad nennen |
| R-6 | Der Einstieg nennt einen alten Stand | Importform ergänzen |
| R-7 | Der erste zweite Adapter mit gemeinsamem Code trifft auf eine Regel ohne Fundstelle | Regel für Adapter nennen, Grenze auf Code beschränken, der nicht als Datei im Repo liegt |
| R-8 | Die Meldung nennt weder Ursache noch Abhilfe | Hinweis auf `make acheck-fetch`, wenn die Ablage fehlt |
| R-9 | Eine Auswertung des Exitcodes hält ein Rechteproblem für eine falsche Prüfsumme | Ausgang ergänzen oder den Fall mit 2 beenden |

## Erprobung

Klone von `e05429b` außerhalb des Arbeitsbaums, linux/amd64, GNU Make 4.3, Go 1.27.5, a-check 0.27.0 aus
`make acheck-fetch`. `make` meldet Fehler eines Rezepts mit Exitcode 2.

| Nr. | Fall | Ergebnis |
|---|---|---|
| 1 | Frischer Klon: `make arch-check` und `make build` ohne a-check, dann `make acheck-fetch`, `make gates` und `make -j8 gates` | erst je 2 mit `a-check · Soll: anwesend · Ist: fehlt`, danach je 0 |
| 2 | 70 Schreibweisen eines verbotenen Imports, dazu besondere Dateinamen und Orte. Darunter Kommentare mit `/*`, Backtick, Anführungszeichen und Klammer, Build-Tags, cgo, BOM, `//line`, erzeugte Dateien, `testdata`, `vendor` und `_x` | Keine Lücke bei übersetzbaren Formen. Was der Test zulässt, meldet a-check. Drei Pfadformen übersieht a-check, Go lehnt sie als Importpfad ab. Ein Verzeichnis `.git` unter `src/` sieht a-check nicht, git nimmt es nicht auf |
| 3 | Alle 225 geordneten Paare der 15 Bereiche, je als Code und als Testdatei, gegen eine eigene Abschrift der Tabellen | Abweichungen nur bei den Portkanten der Dienste (R-4) und bei Importen zwischen Adaptern derselben Gruppe (R-7). Code und Testdatei verhalten sich gleich |
| 4 | Pakete ohne Schicht an 14 Orten. Adapter mit Unterpaket, mit externem Testpaket und mit Import eines anderen Adapters | 11 gemeldet, die übrigen 3 liegen in den ausgenommenen Ablagen. Nur der fremde Adapter wird gemeldet, mit `lateral-adapter` |
| 5 | `src/hexagon/model/.xy` importiert `services/analyse` in Backticks, das Modell importiert `.xy` | `make gates` endet mit **0** |
| 6 | Wie 5, Verzeichnis ohne Punkt | `make gates` endet mit 2, `unzulässige Importform` |
| 7 | Das Modell importiert ein Paket unter `.harness/lib`, dieses importiert `services/analyse`, beides in zulässiger Form | `make gates` endet mit **0**. a-check gibt nur den Hinweis `0 von 1 Import-Symbolen lösen auf eine Schicht auf` |
| 8 | Derselbe Umweg über einen Verzeichnis-Link nach `.tmp/` und über `replace` in `go.mod` | je **0**, gehört zu R-3. Ein Link auf eine einzelne Datei wird gemeldet |
| 9 | Attrappe von a-check im `PATH` des Aufrufers | Mit Ablage gewinnt die Ablage. Ohne Ablage `arch-check` Fehler 127. Meldet die Ablage 0.1.0, endet `pin-check` mit `Soll 0.27.0, Ist 0.1.0` |
| 10 | `A_CHECK_CARRIER` aus der Umgebung, dann als Argument von `make` | Die Umgebung wirkt nicht. Das Argument tauscht das Programm aus, wie bei jeder Make-Variable |
| 11 | `.a-check.yml` fehlt oder ist kein gültiges YAML | je Exitcode 2 von a-check |
| 12 | `acheck-fetch.sh`: Digest unbekannt, leer oder zu kurz, fremde Registry, kein Tag, Netz aus, kein Linux. Index, Manifest, erste und siebte Schicht verändert. Entpacken bricht ab, Verzeichnis nicht schreibbar | 2 bei Aufruf, Host und Netz, 1 bei jeder veränderten Datei. Eine vorhandene Ablage blieb immer unverändert, Reste blieben keine. Abbruch beim Entpacken und fehlende Rechte enden mit 1. Als arm64 wird das Binary für arm64 abgelegt |
| 13 | Einfaches Rezept `@a-check .` statt des Pfads, dazu ein Probeprogramm gleichen Namens in Ablage und `PATH` des Aufrufers | Beide Male läuft die Fassung aus der Ablage |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `.a-check.yml` | Schichten vollständig, Kanten zwischen Diensten, zu den Adaptern und zu `src/bootstrap` ohne Befund. Befunde R-3 und R-4 |
| `src/bootstrap` | Zulässige Formen entsprechen [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), alle fünf dort als nicht gemeldet geführten Schreibweisen haben eine Gegenprobe. Keine Suppression. Befund R-2 |
| `tools/harness` | Prüfkette von `acheck-fetch.sh` ohne Befund. Gegenüber `dcheck-fetch.sh` ersetzt es die Ablage in einem Schritt. Zeilen in Inventar und Pin-Liste ohne Befund. Hinweise R-8 und R-9 |
| `a-check.mk`, `repo.mk` | Einbindung, Reihenfolge, Einzelaufruf und `-j` ohne Befund, die Fragmente unter `harness/mk/` bleiben unberührt. Befund R-5 |
| `harness/` | Gate-Index, `environment-check.md` und `pin-check.md` stimmen mit dem Verhalten überein. Befunde R-6 und R-7 |
| `AGENTS.md`, `README.md`, `README.de.md` | geprüft, ohne Befund |
| `spec/` | SPEC-114 Befunde R-1, R-3 und R-4, SPEC-113 Befund R-2, Historie ohne Befund |
| `docs/plan/` | geändertes Feld im Slice-Plan geprüft, ohne Befund |

Nicht geprüft: Ausführung auf linux/arm64, andere Make-Versionen als 4.3, ein erneuter Lauf von `ai-harness-init` mit
Architektur-Gate, `make selbstpruefung` und die Herkunft des Digests aus den Release-Notes von a-check. Eine Attrappe
des Go-Werkzeugs in der Ablage wurde nicht erprobt, der Versuch wurde als Umgehung des Command-Guards gesperrt. Die
Formatierung nach `gofmt` ist nur gelesen.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 2 |
| MEDIUM | 2 |
| LOW | 3 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Abwärtsverweis im Spec-Stratum · Prüfumfang kleiner als zugesagt ·
Regeldatei weicht von Quelle ab · Aussage widerspricht Verhalten · Geprüftes und gestartetes Programm verschieden

## Verdikt

**Merge-blockierend:** ja, wegen R-1 bis R-4.

**Übergabe:** R-1 bis R-3 und R-5 bis R-9 gehen an den Implementer. R-4 braucht zuerst eine Klärung der Zuordnung in
Architektur §2 und geht dafür an den Architect. Nach der Behebung folgt ein zweites Review, dann der Verifier. Die
Finding-Klassen gehen in die Slice-Closure §7. Der Report ist ein Lauf-Beleg und ersetzt keine Verifikation gegen die
DoD.
