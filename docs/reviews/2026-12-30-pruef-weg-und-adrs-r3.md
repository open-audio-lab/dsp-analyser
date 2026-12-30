# Review-Report: pruef-weg-und-adrs, dritter Lauf — 2026-12-30

**Review-Art:** Design — Nachprüfung der Befunde R-1 bis R-5 und des Rests von P-5, ohne Slice-Plan.

**Gegenstand:** `git diff 9b20135..b21992b -- docs/plan/adr`, ADR-Stand unverändert bis `5483389`.
Vorläufe: `docs/reviews/2026-12-30-pruef-weg-und-adrs.md` und `docs/reviews/2026-12-30-pruef-weg-und-adrs-r2.md`.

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

- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), Konventionen im ADR-Index
- `spec/architecture.md` §1 und §2
- SPEC-001, SPEC-002, SPEC-110, LH-FA-42.a, LH-FA-70.a, LH-FA-155.a
- `AGENTS.md` (Hard Rules)
- Quelltext der Standardbibliothek von Go 1.27.5 (`os`, `syscall`, `math/rand/v2`), nur gelesen

Geprüft sind nur die geänderten Stellen und ihre Verträglichkeit mit diesen Quellen. Eine Go-Toolchain lief nicht.

---

## Status der Befunde

| ID | Status | Beleg |
|---|---|---|
| R-1 | behoben | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) · „in je einem Paket unter `src/hexagon/model`“. Architektur §2 erlaubt Diensten und beiden Adaptergruppen den Import des Modells, damit auch ARC-006, ARC-009 und ARC-018. Die Prüfungen gelten jetzt für `src/hexagon` und widersprechen dem Ort nicht mehr. Messanregungen sind in die Zufallsregel aufgenommen |
| R-2 | behoben | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) · „dessen zugrunde liegender Typ `float32` oder `complex64` ist“. Das Beispiel aus R-2 rechnet mit einem Float32-Operanden und wird gemeldet, benannte Typen aus dem Modell ebenso |
| P-5, Rest | teilweise behoben | Rechnen in Float32 ist abgedeckt. Ein Zustand, der nur in Float32 gespeichert wird, bleibt unbemerkt, siehe S-1 |
| R-3 | behoben | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) · „Verwendungszweck nennt genau eine Seedkennung“. Die Seedkennung geht in die Ableitung ein, exportiert wird der gebundene Wert. Das passt zu `seeds` in SPEC-110 und zum Seed je Zufallsquelle in LH-FA-42.a |
| R-4 | behoben | [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) · „verwendet `os.StartProcess`, `syscall.StartProcess`, `syscall.ForkExec` oder `syscall.Exec`“. Die Funktionen bestehen im Quelltext, die zu weite Folgerung ist entfallen, die Restlücke ist benannt |
| R-5 | behoben | [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) · „Beide Auswertungen laufen je Zielplattform mit `CGO_ENABLED=0` und mit `CGO_ENABLED=1`“ |

## Neue Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| S-1 | MEDIUM | Die neue Typprüfung verbietet Rechnen und Umwandeln in Float32, nicht das Halten von Zuständen. Ein Echo mit Rückkopplung kann seinen Verlauf als `[]float32` führen, je Sample über das Umwandlungspaket lesen, in float64 rechnen und über dasselbe Paket zurückschreiben. Es rundet dann in jedem Umlauf statt einmal beim Ausgabeblock und besteht alle Prüfungen. Die vorige Regel hätte das Feld am Typnamen erkannt, sie ist mit dieser Änderung entfallen | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) | `docs/plan/adr/0003-wiederholbare-berechnung.md` · „und keine Umwandlung in diese Typen“, gegen „Berechnungen und Zustände verwenden float64“ | nein, kein Gate; an den Sprachregeln nachvollziehbar | Fitness Function prüft Entscheidung nur teilweise |
| S-2 | LOW | Die Änderung legt zwei weitere Spec-Stellen verbindlich aus, das Feld `Schärft` nennt sie nicht: Architektur §2 mit drei Rechenpaketen im Modell, dessen Verantwortung dort nur Fachtypen und Zustandswerte umfasst, und die Seedkennung am Auftrag. Für letztere verweist der Text auf SPEC-001, das nur „Seeds“ nennt. Die Seedkennung steht in SPEC-110. Wer die ADRs zu einer dieser Stellen über `Schärft` sucht, findet diese nicht | ADR-Index, Konvention zum Feld `Schärft` | `docs/plan/adr/0003-wiederholbare-berechnung.md` · „**Schärft:** [`SPEC-002`]“ | nein, `make docs-check` meldet es nicht | Schärft-Feld unvollständig |

S-1 ist enger als R-2, weil die Umwandlung ausdrücklich im Code steht. Die Einstufung folgt der Regel des Skills
für Muster, die schon zweimal LOW waren (P-7, R-4, R-5).

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `docs/plan/adr/0002-trennung-von-core-und-full.md` | Geänderte Zeilen und Folgetext geprüft, ohne Befund |
| `docs/plan/adr/0003-wiederholbare-berechnung.md` | Befunde S-1 und S-2 |
| [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) | unverändert, mit den Paketen im Modell verträglich, ohne Befund |
| Float32-Regel und SPEC-002 | Lesen, Kopieren und Nullsetzen von Blockwerten bleibt zulässig, das Schreiben gerechneter Werte läuft über das Umwandlungspaket, ohne Befund |
| Seed-Regel und LH-FA-70.a | Eigener Zweig aus Patch, Modul und Stimme bleibt erhalten, ohne Befund |
| Umsetzbarkeit | `go/types` liefert Typ und verwendetes Objekt je Ausdruck, die Regeln sind damit prüfbar. Nicht erprobt |

`make gates` lief vor dem Anlegen dieses Reports auf `5483389` ohne Befund.

## Summary

Gezählt sind die neuen Findings dieses Laufs.

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 1 |
| INFO | 0 |

R-1 bis R-5 sind behoben, der Rest von P-5 teilweise. P-12 und P-13 waren nicht Gegenstand und bleiben zurückgestellt.

**Finding-Klassen dieses Laufs:** Fitness Function prüft Entscheidung nur teilweise · Schärft-Feld unvollständig

## Verdikt

**Merge-blockierend:** ja — S-1. Der Befund betrifft nur
[ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md), die nach `Accepted` nur noch per Folge-ADR änderbar ist.

**Übergabe:** Findings gehen an den Implementer. Der Report ist ein Lauf-Beleg und ersetzt keine
Verifikation gegen die Anforderungen.
