# Nachverifikation: slice-fundament-linter — 2026-12-31

**Gegenstand:** `slice-fundament-linter`, Commit `3e13643` auf `main`, Diff `712b60a..3e13643`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADRs · **Modell:** claude-opus-5-6

**Bezug:** [erster Bericht](2026-12-31-slice-fundament-linter-verifikation.md),
[ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md), [ADR-0007](../plan/adr/0007-installierter-linter.md),
[LH-QA-06](../../spec/lastenheft.md#lh-qa-06--wartbarkeit), SPEC-115

**Umgebung:** wie im ersten Bericht, Klone von `3e13643`. Alle früheren Proben liefen erneut, dazu 19 neue Fälle.

## Ergebnis

Die drei Liefer-Punkte gelten weiter. F-1 bis F-5 sind in der gemeldeten Form erledigt. Zu F-1 bleibt ein Rest: Eine
dritte Kennzeichnung für erzeugten Code unterdrückt noch Befunde (F-6, LOW). Sie widerspricht SPEC-115 und ist vor dem
Schließen mit einer Ergänzung im Suchmuster zu beheben oder als Grenze zu nennen.

## Befunde des ersten Berichts

| ID | Status | Beleg |
|---|---|---|
| F-1 | behoben, Rest in F-6 | `//line`, `/*line …*/` und `Code generated … DO NOT EDIT.` färben `make gates` rot, der Linter startet nicht. Vorher waren `//line` und `Code generated` grün |
| F-2 | behoben | `lint.sh` endet bei `go 1.28.0` mit 2, Sensor-Seite und Skriptkopf nennen das |
| F-3 | behoben | Umbenannte Importe von `fmt` und `os` und der Punkt-Import werden gemeldet. Beispielfunktionen bleiben grün, die Sensor-Seite nennt das als Grenze |
| F-4 | behoben | `ireturn` meldet jetzt einen zurückgegebenen Typparameter. Die fehlenden Einträge zu Modulvertrag und Vertragstests stehen als Grenze im Profil |
| F-5 | behoben | `AGENTS.md` §3.1 trägt wieder den früheren Wortlaut |

## Liefer-Punkte

| Punkt | Urteil | Beleg |
|---|---|---|
| Version und Prüfsumme gepinnt, sonst kein Start | erfüllt | Alle Fälle zu V-1 bis V-5 wieder rot, ohne `run` |
| Profil entspricht [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md), Schema, Gate | erfüllt | Listen ohne Differenz, alle 29 Linter melden, Grenzwerte unverändert, Schemafehler rot. `gates` mit Verstoß rot, auch mit `-j8`, ohne `lint` in der Kette grün |
| Suche nach Direktiven, Gegenversuche | erfüllt | 22 von 22 Fundstellen. Auch ein symbolischer Link auf eine Datei mit `//nolint` wird gemeldet, eine unlesbare Datei endet mit 2 |

`make gates` ist im Klon von `3e13643` grün, mit Gate-Nachweis.

**Geändertes Profil:** `forbidigo` meldet alle sieben Verbote der ADR, mit `pkg` auch unter anderem Namen. Eine eigene
Methode `Print` und `fmt.Fprintln` bleiben erlaubt. In `src/bootstrap` sind `os.Stdout` und `os.Stderr` frei,
`fmt.Println`
nicht. `ireturn` erlaubt die Schnittstellen der Portpakete, dazu nur die Vorgaben des Linters.

## Neue Findings

| ID | Kategorie | Befund | Vorschlag |
|---|---|---|---|
| F-6 | LOW | `// Created by cgo - DO NOT EDIT` passt nicht auf das Suchmuster, `staticcheck` wertet die Zeile aber als Kennzeichnung für erzeugten Code. In der Probe mit acht Befunden fallen S1002, `unparam` und `unused` weg. Mit `b == true` allein bleibt `make gates` grün | `created by cgo - do not edit` ins Suchmuster aufnehmen |
| F-7 | INFO | Sensor-Seite und Profil nennen nur `revive` und `unused` als Linter, die erzeugte Dateien übergehen. In der Probe fallen auch `ineffassign`, `unparam` und S1002 von `staticcheck` weg. Die Folge, das Verbot, ist richtig | „etwa“ ergänzen oder die Liste vervollständigen |
| F-8 | INFO | In `src/bootstrap` wird `o.Stdout` nach `import o "os"` jetzt gemeldet, weil die Ausnahme auf den Text `os.Std…` passt. Die ADR erlaubt den Zugriff dort. Ein Import ohne neuen Namen vermeidet den Fall | Hinnehmen oder als Grenze nennen |

## Nicht geprüft

Die Punkte des ersten Berichts gelten weiter, außer der Wirkung der Korrektur zu F-1. Den Report des Reviewers habe ich
nicht ausgewertet, ob seine Befunde behoben sind, bestätigt dieser Bericht nicht.

## Vor dem Schließen zu tun

1. F-6 beheben oder entscheiden, dann diesen einen Fall wiederholen. Zu F-7 und F-8 Stellung nehmen.
2. Diesen Bericht committen, danach die offenen Closure-Punkte aus dem ersten Bericht.
