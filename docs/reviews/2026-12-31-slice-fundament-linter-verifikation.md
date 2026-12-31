# Verifikationsbericht: slice-fundament-linter — 2026-12-31

**Gegenstand:** `slice-fundament-linter`, Commit `712b60a` auf `main`, Diff `d7d0914..712b60a`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADRs · **Modell:** claude-opus-5-6

**Bezug:** [LH-QA-06](../../spec/lastenheft.md#lh-qa-06--wartbarkeit),
[LH-RB-02](../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build),
[ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md), [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md),
[ADR-0007](../plan/adr/0007-installierter-linter.md), SPEC-112 und SPEC-115,
`v7.2.0` · `regelwerk/modul-11-verification.md`

**Umgebung:** Klone von `712b60a` außerhalb des Arbeitsbaums, linux/amd64, Go 1.27.5, golangci-lint 2.15.0 des Hosts.
Go lief nur über `make`. Ob der Linter startete, hielt eine Hülle um das Programm fest, die seine Aufrufe
protokolliert.

## Ergebnis

Die drei Liefer-Punkte sind nach ihrem Wortlaut erfüllt. SPEC-115 ist es nicht ganz: Zwei Kommentare, die keine
Direktiven eines Linters sind, unterdrücken Befunde, und `make gates` bleibt grün (F-1). Damit ist auch das Ziel aus §1
des Plans an dieser Stelle verfehlt. F-1 ist vor dem Schließen zu beheben oder in SPEC-115 als Grenze zu entscheiden.

## DoD

| Punkt | Urteil | Beleg |
|---|---|---|
| Version und Prüfsumme gepinnt, Prüfform `exakt`, sonst kein Start | erfüllt | V-1 bis V-5. In allen neun Abweichungen über die Hülle erhielt das Programm kein `run` |
| Profil entspricht [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md), Schema nimmt es an, Lauf als Gate | erfüllt | V-6 bis V-12. Linter, Schwellen, Regeln und Verbote ohne Differenz |
| Suche nach Direktiven, mögliche Gegenversuche rot | erfüllt | V-13 bis V-16. Alle 22 Fundstellen gemeldet. Zur Lücke außerhalb des Wortlauts siehe F-1 |
| `make gates` grün | erfüllt | Exitcode 0 im Klon von `712b60a`, mit Gate-Nachweis. Nach Korrekturen zu wiederholen |
| Review durchgeführt, Report liegt vor | offen | Läuft gleichzeitig, der Report war nicht Eingabe dieses Berichts |
| Doku-Update | erfüllt bis auf F-1 und F-2 | `AGENTS.md` §3.2, Gate-Index, Sensor-Seite zu `make lint` und SPEC-115 vorhanden |
| Closure-Notiz mit Lerneintrag | offen, Closure | §7 ist leer |
| Beobachtungs-Register | offen, Closure | Kein Beleg für diesen Slice |
| Ausgang je Risiko | offen, Closure | Vorschlag unten |
| Drei Paarungen | offen, Welle-Closure | Nach dem Wortlaut der DoD |

## Findings

| ID | Kategorie | Befund | Vorschlag |
|---|---|---|---|
| F-1 | MEDIUM | SPEC-115 sagt zu, dass kein Kommentar Befunde unterdrückt und erzeugte Dateien geprüft werden. Beides hält nicht: `//line z_test.go:1` hinter der Paketzeile gibt der Datei die Ausnahmen für Tests, eine Funktion mit 70 Zweigen bleibt grün. Mit einem Pfad nach `src/bootstrap/` gilt dasselbe für `os.Stdout`. Der Kopf `// Code generated … DO NOT EDIT.` senkt in einer Probe acht Befunde auf zwei (V-17, V-18). Weder `lint.sh` noch die Sensor-Seite nennt das | Beide Formen in die Suche aufnehmen, solange kein erzeugter Go-Code vorliegt, auch `/*line …*/`. Sonst SPEC-115, den Kommentar bei `generated: disable` und die Sensor-Seite einschränken |
| F-2 | LOW | Die Sensor-Seite und der Kopf von `lint.sh` nennen Ausgang 3 bei zu alter Go-Sprachversion. Tatsächlich endet das Skript mit 2, weil schon die Schemaprüfung abbricht (V-5) | Beide Stellen berichtigen |
| F-3 | LOW | `forbidigo` vergleicht den Text im Quelltext. `f.Println` nach `import f "fmt"` bleibt grün (V-19), ebenso `fmt.Println` in Beispielfunktionen von Tests. Die ADR nennt keine dieser Ausnahmen | `analyze-types: true` erproben oder als Grenze auf der Sensor-Seite nennen |
| F-4 | INFO | `ireturn` lässt zusätzlich `generic` zu, das [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) nicht nennt. Der Modulvertrag und die Ausnahme für Pakete der Vertragstests fehlen im Profil, beide Gegenstände bestehen noch nicht | Beim ersten Analysemodul und beim ersten Vertragstest nachziehen |
| F-5 | INFO | `AGENTS.md` §3.1 verbietet Installationen am Host jetzt nur noch, „um einen roten Lauf zu beheben“. Die ADR verlangt nur, golangci-lint als Voraussetzung zu nennen, der Plan nennt §3.1 nicht | In der Closure-Notiz bestätigen lassen |

## Plan gegen Code

| Prüfung | Ergebnis |
|---|---|
| Inhalt aus §3 | vollständig, jede Zeile hat ihre Entsprechung im Diff |
| Im Diff, aber nicht im Plan | `AGENTS.md` §3.1 (F-5), beide README-Dateien nach der Folgepflicht aus [ADR-0007](../plan/adr/0007-installierter-linter.md), Sensor-Seiten zu `make environment-check` und `make pin-check` |
| Über [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) hinaus | Die Suche meldet auch Direktiven einzelner Linter. Der Plan verlangt es |
| Testcode | Eine Paketvariable wurde zur Funktion, der Inhalt ist gleich, die Tests sind grün |
| Ausschlüsse aus §1 | eingehalten |
| Änderung des Plans | `d570511` richtet Liefer-Punkte und Risiken auf [ADR-0007](../plan/adr/0007-installierter-linter.md) aus, vor dem Code |
| Trigger aus §4 | Start erfüllt, `slice-fundament-geruest` liegt in `done/`. Keine Rückführung ausgelöst, golangci-lint ist mit Go 1.27 gebaut |

## ADRs und Spezifikation

| Vorgabe | Ergebnis |
|---|---|
| [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md) und SPEC-112 | eingehalten, Pin-Zeile und Protokoll mit Soll und Ist vorhanden |
| [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) | Profil eingehalten, vier Ausnahmen, jede mit `# Why:`. Zu Rändern siehe F-3 und F-4 |
| [ADR-0007](../plan/adr/0007-installierter-linter.md) | eingehalten: installiertes Programm, Pin in eigener Datei, Prüfsumme vor dem Lauf, erste Version 2.15.0, Folgepflicht erfüllt |
| SPEC-115 | eingehalten bis auf F-1. Der Lauf gelingt ohne Netz (V-12) |

## Gegenproben

`make` meldet jeden Fehler eines Skripts mit Exitcode 2. „Rot“ heißt hier: Exitcode ungleich null mit der genannten
Ursache.

| Nr. | Prüfung | Änderung | Ergebnis |
|---|---|---|---|
| V-1 | Andere Prüfsumme | fertiges Archiv 2.15.0, über Hülle und direkt über `PATH` | rot, `Ist keine`, kein Start |
| V-2 | Andere Version | Archiv 2.16.0, über Hülle und direkt über `PATH`. Dann auch Pin und Inventar auf 2.16.0 | rot in `environment-check`, danach an der Prüfsumme, kein Start |
| V-3 | Pin-Stellen | Pin allein auf 2.16.0, Pin und Inventar auf 2.16.0, Inventar allein auf 2.15, beide auf 2.15 | je rot, kein Start. Ein Präfix genügt nicht |
| V-4 | Prüfsumme im Pin | ein Zeichen geändert, dann verkürzt. Dazu golangci-lint nicht im `PATH` | je rot, kein Start |
| V-5 | Go-Sprachversion | `go 1.28.0` in `go.mod` | `make lint` rot in `pin-check`. `lint.sh` direkt: Abbruch mit 2, `run` allein mit 3 |
| V-6 | Listenvergleich | Skript liest die Listen aus [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) | 29 von 29 Lintern, 25 von 25 Regeln von `revive`, 7 von 7 Verboten. Neun Schwellenwerte gleich |
| V-7 | Jeder Linter meldet | je ein Verstoß | alle 29 melden |
| V-8 | Schwellen | Werte auf und über der Grenze | 15/16 Zweige, 20/21 kognitiv, 60/61 Anweisungen, 100/101 Zeilen, 10/11 Methoden: nur der höhere Wert ist ein Befund |
| V-9 | Ausnahmen | dieselben Verstöße in Testdatei und Bootstrap | nur die der ADR greifen. In Tests melden `errcheck`, `gochecknoglobals` und `forbidigo` weiter, in Bootstrap `fmt.Println` |
| V-10 | Schema | unbekannter Schlüssel, falscher Typ, vertippte Regel, Profil fehlt | je rot, kein Start. Einen unbekannten Linter lehnt erst `run` ab |
| V-11 | Gate-Kette | Paketvariable im Modell, einzeln und mit `-j8` | `gates` rot, kein Nachweis. Ohne `lint` in `GATE_CHECKS` grün |
| V-12 | Ohne Netz | leerer Zwischenspeicher, eigener Netz-Namensraum | grün |
| V-13 | Direktiven | 19 Schreibweisen, dazu Testdatei, Datei mit Build-Tag und `testdata` | 22 von 22 gemeldet, kein Start |
| V-14 | `//nolint` mit Begründung | Suche an, aus und `lint` aus der Kette | Suche meldet, `nolintlint` lässt sie zu, ohne `lint` ist `gates` grün |
| V-15 | `//nolint` ohne Begründung | Suche aus | `nolintlint` meldet |
| V-16 | Fremdes Modul | Import über `replace`, ohne und mit Eintrag | `gomodguard_v2` meldet, mit Eintrag grün |
| V-17 | `//line` | 70 Zweige und `os.Stdout` im Modell, je mit und ohne Kommentar | ohne rot, mit Kommentar `gates` **grün** |
| V-18 | `Code generated` | Datei mit acht Befunden, dann `b == true` allein | es bleiben zwei, ausgefallen sind `ineffassign`, `revive`, `unparam`, `unused` und S1002. Der Einzelfall lässt `gates` **grün** |
| V-19 | Alias für `fmt` | `f.Println` im Modell | `gates` **grün** |

Aus [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
bleiben zwei Gegenversuche offen, der Adapter und das Modul. Sie brauchen Port und Modul, der Plan schließt
sie aus.

## Risiken aus §6

| Nr. | Risiko | Vorschlag für den Ausgang | Beleg |
|---|---|---|---|
| 1 | Verändertes Programm fällt nicht auf | weiter offen, Eintrag ins Register | Besteht: Eine Attrappe mit echter Versionsausgabe, die nichts prüft, lässt `make lint` trotz vier Befunden grün. [ADR-0007](../plan/adr/0007-installierter-linter.md) nimmt das in Kauf, die Sensor-Seite nennt es |
| 2 | Linter umbenannt oder entfallen | entfallen | In 2.15.0 bestehen alle 29 und melden, ohne Hinweis auf Veraltetes. Ein unbekannter Name färbt `make lint` rot, eine neue Version verlangt eine Änderung des Pins |

## Nicht geprüft

- linux/arm64 und ein zweiter Rechner mit eigenem Bau von golangci-lint
- Prüfsumme gegen `sum.golang.org`, das braucht Netz. [ADR-0007](../plan/adr/0007-installierter-linter.md)
  nennt die Übereinstimmung
- je Regel von `revive` ein eigener Verstoß, verglichen ist die Liste, das Schema nimmt alle Namen an
- `nestif` und `maintidx` genau auf der Grenze, gezeigt ist je ein klarer Verstoß
- Wirkung einer Korrektur zu F-1

## Vor dem Schließen zu tun

1. F-1 beheben oder entscheiden, F-2 berichtigen, zu F-3 und F-5 Stellung nehmen. Danach V-17 und V-18 wiederholen.
2. Befunde des Reviews abarbeiten, beide Reports committen.
3. Ausgänge der Risiken setzen, Risiko 1 ins Register eintragen.
4. §7 mit Lerneintrag füllen, DoD-Punkte abhaken, `make gates` auf `main`, dann der reine Move nach `done/`.
