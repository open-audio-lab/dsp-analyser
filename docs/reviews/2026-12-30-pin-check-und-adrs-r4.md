# Review-Report: pin-check-und-adrs, vierter Lauf — 2026-12-30

**Review-Art:** Design — Nachprüfung von V-1 bis V-5 und Prüfung der neuen Festlegungen.
Ein Slice-Plan besteht nicht, geprüft wurde gegen den Auftrag, die Spezifikation und die Konventionen.

**Gegenstand:** Commit `5a21114` auf dem Zweig `pruef-weg-und-adrs`.
Vorlauf: `docs/reviews/2026-12-30-pin-check-und-adrs-r3.md`.

**Skill:** `.harness/skills/reviewer.md` @ `cf010e7` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-30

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

- LH-FA-03, LH-QA-06, LH-RB-04
- SPEC-022, SPEC-033, SPEC-044, `spec/architecture.md` §1 und §2
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md),
  [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md), [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md),
  [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- `AGENTS.md` (Hard Rules)
- `v7.2.0` · `regelwerk/modul-04-adrs.md`
- Nur gelesen: Importerkennung von a-check, Pakete `go/parser` und `go/scanner` aus Go 1.27.5

Go lief nicht. Dass die Schreibweisen aus W-1 gültiges Go sind, ist an Parser und Scanner gelesen. Nach
Entscheidung des Auftraggebers sind die fehlende Versionsausgabe von a-check und fehlende
Installationshilfen kein Befund.

---

## Status der Befunde aus dem Vorlauf

| ID | Status | Beleg |
|---|---|---|
| V-1 | teilweise behoben | Der Alias mit Umlaut ist genannt und durch die Importform ausgeschlossen, ebenso Backticks und maskierte Zeichen. Die Zusage, dass die Form nur sicher erkannte Schreibweisen zulässt, trifft nicht zu, siehe W-1 |
| V-2 | behoben | Der Go-Test zur Importform ersetzt die Formatprüfung. Er steht in der Fitness Function, die Folgepflicht nennt Werkzeug und Zeitpunkt |
| V-3 | behoben | Der Vertragstest nennt alle sieben Operationen aus SPEC-033 und zwei gleichzeitig laufende Instanzen |
| V-4 | behoben | Modulvertrag, seine Typen und das Paket des Vertragstests gehören zur öffentlichen API |
| V-5 | behoben | [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md) nennt die Übersteuerung. `tools/harness/pin-check.sh` setzt die Variable am Aufruf selbst, die Aussage zu `make pin-check` stimmt |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| W-1 | MEDIUM | Die Importform lässt Schreibweisen zu, die a-check übersieht. `import"…/src/adapters/driven/datei"` und in einer Gruppe `d"…/datei"` erfüllen jede genannte Bedingung, ihnen fehlt nur der Leerraum vor dem Anführungszeichen. Offen lässt der Wortlaut „eine eigene Zeile“ auch den letzten Import mit der schließenden Klammer dahinter und den Pfad in der Zeile nach `import`. Ein Umsetzer, der die Bedingungen und die verlangten Gegenproben erfüllt, erhält einen grünen Lauf bei verbotenem Import vom Modell auf einen Adapter. Eine Formatprüfung, die das auffinge, ist nicht mehr vorgesehen. Der Re-Evaluierungs-Trigger ist damit vor der Annahme erfüllt | [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) | `docs/plan/adr/0001-schichten-und-go-pakete.md` · „je Import eine eigene Zeile, der Pfad in doppelten Anführungszeichen“ | nein, kein Gate; Gegenproben 1 bis 9 | Zusage zur Prüfabdeckung zu weit |

## Antworten auf die Prüffragen

**Importform.** Sie schließt die in der Erprobung genannten Lücken, aber nicht alle. Ursache ist, dass a-check
`import`, Alias und Pfad durch Leerraum getrennt in derselben Zeile erwartet und eine Gruppe nur erkennt, wenn
`import (` allein in der Zeile steht. Eine Zeile mit schließender Klammer wertet es in einer Gruppe nicht aus. Diese
Bedingungen nennt die Form nicht. Kommentare werden vorher entfernt, deshalb gilt auch ein Kommentar zwischen
Alias und Pfad als fehlender Leerraum.

**Öffentliche API.** Die Erweiterung ist verträglich. Ein fremdes Modul importiert nur das Modell, `src/bootstrap`
darf es nach Architektur §2 an die Dienste übergeben. LH-FA-03 verlangt eine dokumentierte Schnittstelle
und schließt nur
das dynamische Laden nativer Plugins aus, die Registrierung im Konstruktor geschieht beim Bau der Anwendung.
[ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) legt Vertrag und Vertragstest an dieselben Orte.
Die Erlaubnisliste in
[ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) gilt dem eigenen Startprogramm von Core und bleibt unberührt.

**Annahme der ADRs aus fachlicher Sicht.** Die Entscheidung trifft der Auftraggeber.

| ADR | Einschätzung |
|---|---|
| [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) | noch nicht, W-1 steht dagegen. Nach `Accepted` ließe sich die Form nur per Folge-ADR ändern |
| [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) | annehmbar, kein offener Befund. Baut auf der Entscheidung zum Paketschnitt auf, die W-1 nicht berührt |
| [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) | annehmbar, kein offener Befund |
| [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md) | annehmbar, kein offener Befund |
| [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) | annehmbar, kein offener Befund |

[ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) und
[ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) sind vom Commit nicht berührt und nur auf
Verträglichkeit geprüft.

## Gegenproben

Alle Läufe mit a-check v0.26.0 an Kopien des Beispielbaums unterhalb von `mktemp -d`. In jedem Fall importiert
`src/hexagon/model/x.go` das Paket `src/adapters/driven/datei`. In der Spalte Form steht, ob die Schreibweise den
Wortlaut der ADR erfüllt.

| Nr. | Schreibweise | Form | a-check |
|---|---|---|---|
| 1 | `import"…"` ohne Leerzeichen | erfüllt | **nicht gemeldet** |
| 2 | `import d"…"`, Alias ohne Leerzeichen | erfüllt | **nicht gemeldet** |
| 3 | `d"…"` in mehrzeiliger Gruppe | erfüllt | **nicht gemeldet** |
| 4 | `."…"` in mehrzeiliger Gruppe | erfüllt | **nicht gemeldet** |
| 5 | Kommentar statt Leerzeichen zwischen Alias und Pfad | erfüllt | **nicht gemeldet** |
| 6 | schließende Klammer hinter dem letzten Import | Auslegung | **nicht gemeldet** |
| 7 | erster Import in der Zeile von `import (`, verbotener Import in der nächsten | Auslegung | **nicht gemeldet** |
| 8 | Pfad in der Zeile nach `import` oder nach `import .` | Auslegung | **nicht gemeldet** |
| 9 | `import` und öffnende Klammer in getrennten Zeilen | erfüllt | **nicht gemeldet** |
| 10 | Backticks, Alias `größe`, maskiertes Zeichen | verletzt | nicht gemeldet |
| 11 | einzeilige Gruppe, hinter der Paketzeile, zwei Anweisungen in einer Zeile | verletzt | nicht gemeldet |
| 12 | übliche Schreibweise, `import(` ohne Leerzeichen, leere Gruppe davor | erfüllt | je gemeldet |
| 13 | Kommentar mit Klammer oder Anführungszeichen vor dem Import oder hinter dem Vorgänger | erfüllt | je gemeldet |
| 14 | Semikolon am Zeilenende, Import nach cgo-Präambel, Datei mit BOM | erfüllt | je gemeldet |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `docs/plan/adr/` | Befund W-1. Die Änderungen an den ADRs zu Sollwerten und Lint-Profil sind geprüft, ohne Befund |
| `spec/` | unverändert, SPEC-033 und Architektur §2 passen zu API und Vertragstest, ohne Befund |
| `repo.mk`, `tools/harness/` | unverändert, nur zu V-5 gelesen, ohne Befund |

`make gates` lief vor dem Anlegen dieses Reports auf `5a21114` ohne Befund.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 0 |
| INFO | 0 |

V-2 bis V-5 sind behoben, V-1 teilweise.

**Finding-Klassen dieses Laufs:** Zusage zur Prüfabdeckung zu weit

## Verdikt

**Merge-blockierend:** ja — W-1. Der Befund betrifft nur die Importform in
[ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md).

**Übergabe:** Findings gehen an den Implementer. Der Report ist ein Lauf-Beleg und ersetzt keine
Verifikation gegen die Anforderungen.
