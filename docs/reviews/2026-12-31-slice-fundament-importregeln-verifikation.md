# Verifikationsbericht: slice-fundament-importregeln — 2026-12-31

**Gegenstand:** `slice-fundament-importregeln`, Commit `d90a637`, Diff `95a62b6..d90a637`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADRs · **Modell:** claude-opus-5-6

**Bezug:** [LH-QA-06](../../spec/lastenheft.md#lh-qa-06--wartbarkeit),
[LH-RB-02](../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build),
[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md),
[ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md), Architektur §2, SPEC-112 bis SPEC-114,
`v7.2.0` · `regelwerk/modul-11-verification.md`

**Umgebung:** Klone und Kopien außerhalb des Arbeitsbaums, linux/amd64, GNU Make 4.3, Go 1.27.5, a-check 0.27.0 und
d-check 0.94.0 aus `make dcheck-fetch acheck-fetch`. Go lief nur über `make`. a-check meldet einen Befund mit
Exitcode 1, `make` macht daraus 2.

## Ergebnis

Die drei Liefer-Punkte sind erfüllt. Eine DoD-Verletzung liegt nicht vor, R-10 bis R-13 sind behoben. Zu schließen
ist der Slice erst nach den offenen Closure-Punkten und einem grünen `make gates` auf `main`.

## DoD

| Punkt | Urteil | Beleg |
|---|---|---|
| a-check gepinnt, Bezug ohne Docker, Versionsabgleich | erfüllt | V-1 bis V-5. Ein falscher Digest legt nichts ab, eine andere Version färbt `make pin-check` und `make gates` rot |
| Regeldatei nach Architektur §2, `coverage: fail`, Lauf als Gate | erfüllt | V-6 bis V-9. Alle 161 verbotenen Paare enden mit Exitcode 1, alle 49 erlaubten mit 0 |
| Go-Test weist die nicht gemeldeten Schreibweisen ab | erfüllt | V-10. a-check übersieht jede davon weiterhin, der Test meldet jede |
| `make gates` grün | erfüllt auf dem Zweig, auf `main` offen | Exitcode 0 im frischen Klon nach dem Holen, einzeln und mit `-j8`. §5 verlangt den Lauf auf `main` |
| Review durchgeführt, Report liegt vor | erfüllt | Zwei Reports, beide committet. Der zweite blockierte wegen R-10, siehe F-1 |
| Doku-Update | erfüllt | Gate-Index, `make arch-check` als Sensor-Seite und SPEC-114 vorhanden und im Einklang mit dem Verhalten |
| Closure-Notiz mit Lerneintrag | offen, Closure | §7 ist leer |
| Beobachtungs-Register | offen, Closure | Für diesen Slice besteht noch kein Beleg unter `evidence/` |
| Ausgang je Risiko | offen, Closure | Beide stehen auf „offen bis zur Closure“, Vorschlag unten |
| Drei Paarungen | offen, Welle-Closure | Nach dem Wortlaut der DoD prüft sie die nächste Welle-Closure |

## Findings

Keines blockiert den Merge.

| ID | Kategorie | Befund | Vorschlag |
|---|---|---|---|
| F-1 | LOW | Der zweite Review-Report steht auf „Merge-blockierend: ja“, und für `d90a637` gibt es keinen Reviewer-Beleg. Den verlangten Fall 14 deckt V-11 ab, ein Review des Commits ersetzt das nicht | In der Closure-Notiz auf V-11 verweisen oder den kleinen Diff kurz nachprüfen lassen |
| F-2 | LOW | R-4 ging laut erstem Review an den Architect. Commit `cc6301e` ändert Architektur §2, nennt aber weder Entscheidung noch Rolle. Inhaltlich trägt die Änderung, siehe unten | In der Closure-Notiz festhalten, wer die Zuordnung entschieden hat |
| F-3 | INFO | Beide README-Dateien nennen nur Tests von Umgebung und Importform. Seit `23284bb` prüft ein Test auch das Ziel der Importe, `harness/README.md` sagt es richtig | Bei nächster Gelegenheit angleichen |

## Nachprüfung der Befunde R-10 bis R-13

| ID | Status | Beleg |
|---|---|---|
| R-10 | behoben | V-11. Anführungszeichen und Blockform färben `make gates` rot, auch ohne den Umweg. Derselbe Aufbau blieb auf `23284bb` grün, die Probe ist also empfindlich |
| R-11 | behoben | Die Sensor-Seite nennt `go.work` als Grenze. Der Umweg endet weiterhin mit 0, wie dort beschrieben (V-12) |
| R-12 | behoben | Der Satz zum gemeinsamen Code zweier Adapter ist entfernt |
| R-13 | behoben | SPEC-113 und SPEC-114 nennen die Ausnahme für die Ablagen der Werkzeuge |

## Plan gegen Diff

| Prüfung | Ergebnis |
|---|---|
| Inhalt aus §3 | vollständig, jede Zeile hat ihre Entsprechung im Diff |
| Im Diff, aber nicht im Plan | `AGENTS.md`, beide README-Dateien und die Sensor-Seiten zu `make environment-check` und `make pin-check`. Folgeänderungen der Doku ohne neue Regel |
| Nachträglich in den Plan aufgenommen | Die Zeile zu `spec/architecture.md` und der Test zum Ziel der Importe kamen mit `23284bb`, nach dem ersten Code. Anlass waren R-3 und R-4 |
| Über die ADR hinaus | [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) verlangt nur den Test zur Importform. Der Test zum Ziel und das Verbot von Links unter `src/` schließen Lücken und widersprechen ihr nicht |
| Ausschlüsse aus §1 | eingehalten: kein Linter, keine Prüfung über Zwischenpakete, kein Produktcode |
| Rückführungen aus §4 | keine ausgelöst, der Bezug ohne Docker gelingt |

### Änderung an Architektur §2

Commit `cc6301e` lockert keine geltende Regel, er verschärft sie.

| Stelle | Vorher | Nachher | Wirkung |
|---|---|---|---|
| Erste Tabelle, Dienste | „beide Portgruppen“ für alle neun Dienste | nur die je Komponente genannten | Sechs Dienste verlieren den Zugriff auf Ports: ARC-005 bis ARC-010 |
| ARC-003 und ARC-011 | Driving Ports nur über die erste Tabelle erlaubt | ausdrücklich genannt | keine Erweiterung gegenüber der ersten Tabelle |
| ARC-004 | „erforderliche Auftragsports“ | dazu „aus Driving und Driven Ports“ | keine Erweiterung |

Wer die zweite Tabelle allein als abschließend las, sieht zwei neue Kanten, ARC-003 und ARC-011 zu Driving Ports.
Dagegen sprechen der alte Wortlaut der ersten Tabelle und das Diagramm derselben Sektion, in dem Dienste die Driving
Ports implementieren. Eine ADR nach `AGENTS.md` §3.6 ist nicht nötig: Vor diesem Slice gab es kein Gate dafür, und die
Kanten der Regeldatei sind seit `e05429b` unverändert. Offen bleibt nur der Nachweis der Rolle aus F-2.

## ADRs und Anforderungen

| Vorgabe | Ergebnis |
|---|---|
| [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md): Pin in eigener Datei, eigenes Skript, je Dienst ein Paket | eingehalten |
| [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md): Vergleich der gemeldeten Version | eingehalten. a-check 0.27.0 gibt seine Version aus, die in [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) genannte Ergänzung ist nicht nötig |
| [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md): Ablage am Anfang von `PATH` | eingehalten in `repo.mk` |
| SPEC-112 bis SPEC-114 | Verhalten entspricht dem Text, `make arch-check` läuft ohne Netz und erst nach den Umgebungsprüfungen |
| [LH-QA-06](../../spec/lastenheft.md#lh-qa-06--wartbarkeit), [LH-RB-02](../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build) | Beitrag des Slice nachgewiesen, für linux/amd64 |

## Gegenproben

| Nr. | Prüfung | Änderung | Ergebnis |
|---|---|---|---|
| V-1 | Digest | letzte Ziffer in `a-check.mk` geändert, mit und ohne vorhandene Ablage | Abruf scheitert mit 404, Exitcode 2. Nichts abgelegt, eine vorhandene Ablage bleibt gleich |
| V-2 | Prüfkette | Index, Manifest oder Schicht beim Abruf um ein Byte verändert | je `Pruefsumme … weicht ab`, Exitcode 1, nichts abgelegt. Ohne Veränderung wird abgelegt |
| V-3 | Bezug ohne Docker | Attrappe von `docker` im `PATH` | kein Aufruf, a-check abgelegt |
| V-4 | Versionsabgleich | Pin auf 0.26.0, dann Programm meldet 0.26.0 | `pin-check`, `arch-check` und `gates` rot mit Soll und Ist |
| V-5 | Ablage fehlt | anderes a-check 0.27.0 im `PATH` | `gates` rot: `Abhilfe: make acheck-fetch` |
| V-6 | Kanten | alle 210 geordneten Paare der 15 Bereiche, je als Code und als Testdatei, Sollwerte aus Architektur §2 abgeleitet | 420 Läufe, keine Abweichung |
| V-7 | `coverage: fail` | Paket an acht Orten ohne Schicht | je Exitcode 1, ohne die Zeile je 0. In der ausgenommenen Ablage `.harness/` 0, wie dokumentiert |
| V-8 | Aufnahme in die Kette | verbotene Kante, dann Paket ohne Schicht | `gates` rot, auch mit `-j8`, kein Gate-Nachweis |
| V-9 | ebenso | zusätzlich `arch-check` aus `GATE_CHECKS` entfernt, Paket ohne Schicht | `gates` grün. Die Aufnahme trägt den Befund |
| V-10 | Importform | sieben übersetzbare Schreibweisen eines verbotenen Imports, siehe unten | `build` 0, `arch-check` 0, `test` und `gates` rot |
| V-11 | Modulpfad (R-10) | Modell → `.harness/lib` → `services/analyse`, `go.mod` in fünf übersetzbaren Formen | alle rot. In einfacher Form `Import außerhalb von src/`, sonst `go.mod enthält nicht genau eine Zeile`. Pfad in Backticks lehnt schon der Build ab |
| V-12 | `go.work` (R-11) | bindet `.harness/lib` als Modul ein | 0, nur ein Hinweis von a-check |

### Verbotene Kanten je Zeile

Jede Zahl steht für Ziele, die a-check mit Exitcode 1 und der importierenden Datei gemeldet hat.

| Zeile in Architektur §2 | Verbotene Ziele, gemeldet von möglich |
|---|---|
| Modell | 14 von 14 |
| Driving Ports, Driven Ports | je 13 von 13 |
| Dienste, zweite Tabelle: ARC-006 | 13 von 13 |
| ARC-005, ARC-007, ARC-008, ARC-010 | je 12 von 12 |
| ARC-009 | 10 von 10 |
| ARC-003, ARC-011 | je 11 von 11 |
| ARC-004 | 4 von 4 |
| Driving Adapter, Driven Adapter | je 12 von 12 |
| Bootstrap | keine verbotene Kante, darf alles verdrahten |

Nicht Teil dieser Zählung sind Importe innerhalb eines Bereichs. Zwischen zwei Adaptern derselben Gruppe meldet
a-check `lateral-adapter`, die Sensor-Seite nennt das.

### Schreibweisen aus ADR-0001

Backticks, einzeilige Gruppe, Import hinter der Paketzeile, zwei Anweisungen in einer Zeile, Alias `größe`, kein
Leerraum vor dem Pfad ohne und mit Alias. Jede war der einzige Verstoß in einem Programm, das sich übersetzen lässt.
In zulässiger Form meldet a-check denselben Import.

## Risiken aus §6

| Nr. | Risiko | Vorschlag für den Ausgang | Beleg |
|---|---|---|---|
| 1 | Generator überschreibt `a-check.mk` | weiter offen, Beleg zu `BEO-GES/bootstrap-verwirft-repo-anpassungen` | Im Repo nicht eingetreten, in einer Kopie bestätigt: `ai-harness-init` v0.13.0 mit `add-lang` und Architektur-Gate ersetzt die Datei. Version, `make acheck-fetch` und `make arch-check` sind weg, ein anderes Image ist gepinnt |
| 2 | Frischer Klon braucht Netz | Planner entscheidet, vertretbar ist „entfallen“ mit Begründung | Der Bedarf besteht: Ohne Holen sind `gates`, `arch-check` und `build` rot und nennen beide Werkzeuge. Nach einem Lauf von `make dcheck-fetch acheck-fetch` ist `make gates` ohne Netz grün |

**Zu Risiko 1:** Der Verlust bleibt nicht unbemerkt. `make pin-check` meldet
`Pin-Stelle a-check.mk traegt 0 Treffer`, auch wenn nur diese Datei ersetzt wird. Fehlt die Zeile im Inventar, meldet
es `Pin-Stelle ohne Zeile im Inventar`. Das Inventar behielt in diesem Lauf die Zeile zu a-check. `.a-check.yml` und
`repo.mk` blieben unverändert.

**Zu Risiko 2:** Für „entfallen“ spricht: Der Bezug über das Netz ist in
[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md)
so gewählt, beide README-Dateien nennen den Befehl, und der Closure-Trigger der Welle setzt das Holen voraus.
„Eingetreten“ verlangt einen Carveout oder
Folge-Slice, dafür gibt es keinen Anlass. Die Meldung von `make environment-check` nennt den Befehl zum Holen nicht.

## Hinweis ohne Einfluss auf das Urteil

Fehlt die Zeile zu a-check in der Pin-Liste, vergleicht `make pin-check` die Version nicht mehr und bleibt grün, auch
bei falschem Pin. Die Sensor-Seite von `make pin-check` nennt diese Grenze, für d-check gilt sie ebenso.

## Nicht geprüft

- linux/arm64 und andere Make-Versionen als 4.3
- Herkunft des Digests aus den Release-Notes von a-check. Belegt ist, dass das Image zu diesem Digest 0.27.0 meldet
- `ai-harness-init` im vollen Lauf, mit und ohne `--lang`. Er bricht ohne Netz ab, Netz war dafür nicht freigegeben
- die in [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md)
  genannten 23.484 Schreibweisen mit a-check 0.27.0, der Lauf dort nutzte 0.26.0
- `make gates` auf `main` nach der Übernahme und `make selbstpruefung`

## Vor dem Schließen zu tun

1. Diesen Bericht committen, F-1 und F-2 in der Closure-Notiz beantworten.
2. Ausgänge beider Risiken setzen, Beleg zu Risiko 1 ins Register eintragen.
3. §7 mit Lerneintrag und den Finding-Klassen beider Reviews füllen, DoD-Punkte abhaken.
4. Zweig nach `main` übernehmen, dort `make gates` fahren, dann der reine Move nach `done/`.
