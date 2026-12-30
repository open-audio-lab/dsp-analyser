# Review-Report: pin-check-und-adrs, dritter Lauf — 2026-12-30

**Review-Art:** Code und Design — Nachprüfung von U-1 bis U-9 und Prüfung der Ergänzungen zu a-check.
Ein Slice-Plan besteht nicht, geprüft wurde gegen den Auftrag, die Spezifikation und die Konventionen.

**Gegenstand:** Commits `21d37be` und `3d667f7` auf dem Zweig `pruef-weg-und-adrs`.
Vorlauf: `docs/reviews/2026-12-30-pin-check-und-adrs-r2.md`.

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

- LH-FA-03, LH-QA-06, LH-RB-02
- SPEC-022, SPEC-033, SPEC-044, SPEC-059, SPEC-112, `spec/architecture.md` §1, §2 und der Ablauf zu LH-FA-03
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md),
  [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md), [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md),
  [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- `AGENTS.md` (Hard Rules), `harness/conventions.md`
- `v7.2.0` · `regelwerk/modul-04-adrs.md`
- Nur gelesen: Quelltext von a-check v0.26.0 und des Pakets `go/printer`, `.golangci.yml` der Vorbilder

Go und golangci-lint liefen nicht. Dass a-check keine Version ausgibt, ist nach Entscheidung des
Auftraggebers auf später verschoben und hier kein Befund.

---

## Status der Befunde aus dem Vorlauf

| ID | Status | Beleg |
|---|---|---|
| U-1 | behoben | [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) verlangt den Vertragstest für alle Analysemodule, führt ihn in der Fitness Function und nennt das Modul mit alter Historie als Gegenversuch. Zum Umfang des Tests siehe V-3 |
| U-2 | behoben | Die Textsuche nach `//nolint` steht in Fitness Function und Folgepflicht |
| U-3 | behoben | Die Orte sind genannt, die Ausnahmen gelten auch für diese Pakete. Beide Orte bestehen die Importprüfung (Gegenproben 15 und 16) |
| U-4 | behoben | `ireturn` erlaubt den Modulvertrag, sein Ort ist `src/hexagon/model` |
| U-5 | behoben | Pin-Datei, Prüfsumme je Architektur, Bezug und Ablage sind genannt. Mit der Ablage am Anfang von `PATH` lesen beide Checks das abgelegte Programm (Gegenprobe 28) |
| U-6 | behoben | 25 Regeln von `revive` und die Verbote von `forbidigo` sind aufgezählt. Die Liste stimmt mit d-check, ai-harness-init und odata-recorder überein, k-deskflight und m-trace führen keine |
| U-7 | behoben | `repo.mk` · `export GOTOOLCHAIN := local`. `make environment-check` meldet jetzt die installierte Fassung (Gegenproben 21 und 22). Rest siehe V-5 |
| U-8 | behoben | Der Kommentar nennt die beiden strengeren Regeln, das Skript ist sonst unverändert |
| U-9 | behoben | `harness/sensors/pin-check.md` · „**Mindestversion mit Pin-Stelle.**“ |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| V-1 | MEDIUM | Die ADR nennt genau zwei übersehene Schreibweisen und sagt zu, dass eine Formatprüfung die Lücke schließt. a-check übersieht auch einen verbotenen Import mit einem Alias außerhalb von ASCII, etwa `größe "…/src/adapters/driven/datei"`. Das ist gültiges Go in üblicher Formatierung, eine Formatprüfung meldet es nicht. Ein solcher Import vom Modell auf einen Adapter bliebe in beiden Prüfungen grün. Der Re-Evaluierungs-Trigger zu dieser Lage ist damit schon vor der Annahme erfüllt | [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) | `docs/plan/adr/0001-schichten-und-go-pakete.md` · „schließt die Lücke der zwei Schreibweisen“ | nein, kein Gate; Gegenproben 18 und 19. Die Aussage zur Formatprüfung ist am Quelltext von `go/printer` gelesen | Zusage zur Prüfabdeckung zu weit |
| V-2 | LOW | Die Formatprüfung trägt einen Teil der Importregel, fehlt aber in der Fitness Function. Die Folgepflicht nennt weder Werkzeug noch Zeitpunkt, anders als die zu a-check. Auch das Profil in [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) führt keine. Der erste Produktcode kann damit alle genannten Pflichten erfüllen und die bekannte Lücke offen lassen | [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) | `docs/plan/adr/0001-schichten-und-go-pakete.md` · „Eine Formatprüfung des Go-Codes“ | nein | Fitness Function prüft Entscheidung nur teilweise |
| V-3 | LOW | Der Vertragstest gilt den Operationen aus SPEC-033, seine Aufzählung lässt aber Planen und Starten aus. Ein Modul, dessen Instanzen sich einen Zustand teilen, verletzt „Eigene leere Historie je aktivierter Instanz“ und besteht den aufgezählten Umfang | SPEC-033, [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) | `docs/plan/adr/0005-solid-nahes-lint-profil.md` · „Teilverbrauch, null Fortschritt mit Grund“ | nein | Fitness Function prüft Entscheidung nur teilweise |
| V-4 | LOW | Zur öffentlichen API zählen aus dem Modell nur die Typen, die die Fassade verwendet. Der Modulvertrag wird bei der Registrierung gebraucht, und sein Testpaket fällt unter „Alle übrigen Pakete“ mit dem Hinweis, nicht zur API zu gehören. Ob ein Modul außerhalb dieses Repos den Vertrag nutzen darf, bleibt offen, obwohl LH-FA-03 eine dokumentierte Schnittstelle für neue Module verlangt | LH-FA-03, [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) | `docs/plan/adr/0001-schichten-und-go-pakete.md` · „Öffentliche API sind die Bibliotheksfassade“ | nein | Entscheidung lässt API-Grenze offen |
| V-5 | INFO | `make GOTOOLCHAIN=auto …` und `make -e` überschreiben die Zuweisung in `repo.mk`. `make environment-check` meldet dann wieder die nachgeladene Fassung. `make pin-check` bleibt rot, weil das Skript die Variable selbst setzt, `make gates` damit auch | [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md) | `repo.mk` · `export GOTOOLCHAIN := local` | nein; Gegenproben 23 bis 25 | Grenze des Sensors nicht benannt |

## Antworten auf die Prüffragen

**Erprobung von a-check.** Alle elf Zeilen der Tabelle sind bestätigt, auch „Adapter importiert anderen Adapter“
innerhalb derselben Gruppe, was die vorhandene Probe nicht prüft. Der Bezug ohne Docker gelang erneut und lieferte
dasselbe Programm. Unvollständig ist nur die Liste der übersehenen Schreibweisen (V-1).

**Abbildung von Architektur §2.** Die Regeln der Probe entsprechen beiden Tabellen: neun Dienste für ARC-003 bis
ARC-011, dieselben Kanten, `src/bootstrap` ohne Einschränkung. Die Probe erlaubt jedem Dienst beide Portgruppen,
das folgt der Zeile zu `src/hexagon/services`. Die engere Portnutzung einzelner Komponenten aus der zweiten Tabelle
prüft sie nicht. Die Verdrahtungen aus [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) bleiben ohne Befund.

**Modulvertrag und Vertragstests.** Der Ort im Modell ist mit den Kanten verträglich: Planung,
Auftragssteuerung und Module dürfen das Modell importieren, die Planung aber nicht die Analyse. Dem Ablauf zu
LH-FA-03 widerspricht er nicht, dort liefert ein Driven Port das Angebot an Profilen. Offen ist die Zugehörigkeit
zur öffentlichen API (V-4). Dass Produktcode ein Testpaket importiert, meldet a-check nicht (Gegenprobe 17). Die ADR
weist das dem Review zu.

**`GOTOOLCHAIN` in `repo.mk`.** Die Zuweisung wirkt in allen Rezepten und in Unteraufrufen von `make`, auch bei anders
gesetzter Umgebung. Grenze: V-5. Als Nebenwirkung kam in der Umgebung der Rezepte nur diese Variable hinzu.
Mit GNU Make 4.3 sieht `$(shell …)` weiter den Wert des Aufrufers, das nutzt heute kein Target für Go.
Erprobt ist das mit einem Probewerkzeug, nicht mit Go. Das nennt die ADR als Folgepflicht.

**Annahme der ADRs aus fachlicher Sicht.** Die Entscheidung trifft der Auftraggeber.

| ADR | Einschätzung |
|---|---|
| [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) | noch nicht. V-1 steht dagegen, V-2 und V-4 lassen sich nach `Accepted` nur per Folge-ADR klären |
| [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) | annehmbar, kein offener Befund |
| [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) | annehmbar, kein offener Befund |
| [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md) | annehmbar. V-5 ist ein Hinweis |
| [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) | annehmbar. V-3 sollte vorher entschieden sein, weil der Text danach fest ist |

[ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) und
[ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) sind von beiden
Commits nicht berührt und hier nur auf Verträglichkeit geprüft. Ihre Einzelprüfung steht in den Vorläufen.

## Gegenproben

Alle Läufe fanden an Kopien unterhalb von `mktemp -d` statt. Nr. 1 bis 19 verwenden a-check v0.26.0 mit den Regeln der
vorhandenen Probe.

| Nr. | Fall | Ergebnis |
|---|---|---|
| 1 | vorhandene Probe, 18 Fälle | wie in der ADR |
| 2 | Adapter auf anderen Adapter derselben Gruppe, Driving und Driven | je gemeldet |
| 3 | Modell auf Port, Dienst oder Bootstrap | je gemeldet |
| 4 | Driving Port auf Driven Port, Adapter oder Bootstrap | je gemeldet |
| 5 | Driven Adapter auf Dienst | gemeldet |
| 6 | ARC-006 auf ARC-005, ARC-004 und ARC-009 auf ARC-006 | je gemeldet |
| 7 | Datei direkt unter `src/hexagon/services`, Datei außerhalb von `src` | je gemeldet |
| 8 | Paket ohne Schicht und ohne Import | gemeldet |
| 9 | Verdrahtungen und Startprogramm nach [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) | kein Befund |
| 10 | Adapter auf `src/bootstrap/core` | gemeldet |
| 11 | externes Testpaket importiert das geprüfte Paket, wie es `testpackage` verlangt | kein Befund |
| 12 | Adapter oder Dienst mit eigenen Unterpaketen | kein Befund |
| 13 | verbotener Import mit Build-Tag, in Datei nur für arm64, mit CRLF | je gemeldet |
| 14 | verbotener Import mit Kommentar vor dem Pfad, in zweiter Gruppe, mit `_` oder `.` | je gemeldet |
| 15 | Vertragstest unter `src/hexagon/ports/driven`, aufgerufen vom Adapter | kein Befund |
| 16 | Vertragstest unter `src/hexagon/model`, aufgerufen vom Dienst | kein Befund |
| 17 | Produktcode importiert einen Vertragstest | nicht gemeldet |
| 18 | verbotener Import mit Alias `größe`, einzeln und in Gruppe | **nicht gemeldet** |
| 19 | derselbe Import mit Alias `groesse` | gemeldet |
| 20 | a-check erneut bezogen, richtiger Digest und veränderter Digest | byte-gleich zum vorhandenen Programm; Abbruch ohne Ablage |
| 21 | Probewerkzeug installiert 1.26.0, Pin 1.27.3, `make environment-check` | rot, ohne die Zeile in `repo.mk` grün |
| 22 | wie 21, Umgebung mit `GOTOOLCHAIN=auto` oder `go1.27.3+auto` | je rot |
| 23 | wie 21, `make GOTOOLCHAIN=auto environment-check` | grün |
| 24 | wie 21, `make -e` bei `GOTOOLCHAIN=auto` | grün |
| 25 | wie 23 mit `pin-check` | rot |
| 26 | Umgebung der Rezepte mit und ohne die Zeile verglichen | nur `GOTOOLCHAIN` kommt hinzu |
| 27 | Unteraufruf von `make` bei `GOTOOLCHAIN=auto` | `local` |
| 28 | Probe für golangci-lint in der Ablage, andere Fassung am Host, mit und ohne Ablage in `PATH` | mit: beide Checks grün; ohne: beide rot |

Weitere Schreibweisen, die a-check übersieht, etwa zwei Anweisungen in einer Zeile oder ein maskiertes Zeichen im Pfad,
schreibt die Go-Formatierung nach dem Quelltext um. Sie fallen unter die vorgesehene Formatprüfung.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `repo.mk` | Hinweis V-5, sonst ohne Befund |
| `tools/harness/` | geändert ist nur ein Kommentar in `pin-check.sh`, geprüft, ohne Befund |
| `harness/` | Sensor-Datei geprüft, ohne Befund |
| `docs/plan/adr/` | Befunde V-1 bis V-4. Status, Index, Bezug und Form ohne Befund |
| `spec/` | unverändert, SPEC-112 passt zu Skript und ADR, ohne Befund |

`make gates` lief vor dem Anlegen dieses Reports auf `3d667f7` ohne Befund.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 3 |
| INFO | 1 |

U-1 bis U-9 sind behoben.

**Finding-Klassen dieses Laufs:** Zusage zur Prüfabdeckung zu weit ·
Fitness Function prüft Entscheidung nur teilweise · Entscheidung lässt API-Grenze offen ·
Grenze des Sensors nicht benannt

## Verdikt

**Merge-blockierend:** ja — V-1. Der Befund betrifft nur [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md)
aus `21d37be`. Commit `3d667f7` ist für sich nicht blockiert.

**Übergabe:** Findings gehen an den Implementer. Der Report ist ein Lauf-Beleg und ersetzt keine
Verifikation gegen die Anforderungen.
