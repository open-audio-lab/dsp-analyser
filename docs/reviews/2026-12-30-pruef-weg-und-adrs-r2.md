# Review-Report: pruef-weg-und-adrs, zweiter Lauf — 2026-12-30

**Review-Art:** Design und Code — Nachprüfung der Befunde P-1 bis P-11 und Prüfung des Gesamtstands, ohne Slice-Plan.

**Gegenstand:** `git diff main...pruef-weg-und-adrs` @ `9b20135`, Behebung in `d7d18d3`, `2b1bb90`, `8a7f285`.
Vorlauf: `docs/reviews/2026-12-30-pruef-weg-und-adrs.md`, geprüfter Stand `d65f779`.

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

- Auftrag des Auftraggebers: Prüf-Weg einschließlich nativer Bibliotheken, Docker keine Voraussetzung, Sperrlogik
  des Guards unverändert, drei ADRs mit Status Proposed, Docker-Build kein ADR-Thema, P-12 und P-13 zurückgestellt
- LH-QA-05, LH-QA-06, LH-QA-11, LH-QA-30, LH-RB-02, LH-RB-04, LH-FA-155
- SPEC-001, SPEC-002, SPEC-022, SPEC-023, SPEC-026, SPEC-029, SPEC-034, SPEC-059, SPEC-067, SPEC-110,
  LH-FA-42.a, LH-FA-51.a, LH-FA-70.a, LH-FA-155.a
- `spec/architecture.md` §1 bis §3
- `AGENTS.md` (Hard Rules), `harness/conventions.md`, `harness/sensors/environment-check.md`
- Quelltext der Standardbibliothek von Go 1.27.5 (`math`, `math/rand/v2`, `os`, `go/build`), nur gelesen
- README und Lastenheft von `a-check`, lokaler Klon @ `20c9e5ef`, nur gelesen

Eine Go-Toolchain lief nicht. Aussagen zu Go stützen sich auf Quelltext und Sprachregeln, nicht auf Messungen.

---

## Status der Befunde aus dem ersten Lauf

| ID | Status | Beleg |
|---|---|---|
| P-1 | behoben | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) · „Identität gilt für dasselbe Programm auf derselben Laufzeitumgebung einschließlich“ CPU-Modell. Die CPU-abhängige Zweigwahl in `math.Exp` steht im Kontext, der Wechsel des CPU-Modells in den Konsequenzen |
| P-2 | behoben | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) · „Die Zerlegung in Teilaufgaben folgt ausschließlich aus Auftrag und Daten“. Der Test läuft mit `GOMAXPROCS` 1, 3 und 4 |
| P-3 | behoben | [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) · „Konstruktoren liegen in importierbaren Paketen“ und [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) · „Die Startprogramme liegen als `package main` in“. Beide Orte gehören zur Schicht `src/bootstrap`, Full kann Core importieren |
| P-4 | behoben | `spec/lastenheft.md` · „und der verwendeten nativen Bibliotheken sind im“ (LH-RB-02), „versioniert und Teil dieser Prüfung“ (LH-RB-04). SPEC-023, `AGENTS.md`, Sensorbeschreibung und Prototyp sind nachgezogen |
| P-5 | teilweise behoben | `GOAMD64=v1` prüft jetzt eine Auswertung von `go version -m`. Die neue Prüfung zu float64 erfasst nur den geschriebenen Typnamen, siehe R-2 |
| P-6 | behoben | [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) · „**Prüfwerkzeug für die Kanten**“ mit vier Optionen und benanntem Ersatz |
| P-7 | behoben | [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) · „Eine Erlaubnisliste nennt die Adapterpakete und Fremdmodule“. Für den Python-Teil besteht eine eigene Zeile, deren Grenzen R-4 und R-5 betreffen |
| P-8 | behoben | [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) · „Abhängigkeit von Full kann daher die Version eines Moduls anheben“ |
| P-9 | behoben | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) · „Vor jedem Feld steht seine Bytelänge“. Kodierung, Trennung und Auswahl der 128 Bit sind eindeutig, das Beispiel ist Testfall. Zur Herkunft des Auftragsseeds siehe R-3 |
| P-10 | behoben | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) · „stammen aus `crypto/rand` und fallen nicht unter die Seed-Regel“ |
| P-11 | behoben | `harness/conventions.md` · „Dauerhaft, solange die Gates ohne Netz laufen“. Beide Stellen sind geändert, die Aussage trifft auf die Kette von `make gates` zu |
| P-12 | offen, zurückgestellt | `harness/conventions.md` ist an dieser Stelle unverändert, ein Eintrag `MR-<NNN>` dafür fehlt |
| P-13 | offen, zurückgestellt | `make environment-check` gibt bei Grün weiterhin nur „5/5 Pflicht-Werkzeuge tragen ihr Soll“ aus |

P-14 war ein Hinweis. Die ADR nennt das statische Binary und den auf d-check festgelegten Bezugsweg jetzt selbst.

## Neue Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| R-1 | MEDIUM | Die gemeinsamen Pakete für Seed-Ableitung, Zerlegung und Umwandlung haben keinen zulässigen Ort. Die Fitness Function legt Umwandlung und Zerlegung unter `src/hexagon/services`. Architektur §2 erlaubt dort nur Kanten zwischen genannten Komponenten: ARC-006 darf keinen Dienst importieren, ARC-009 nicht ARC-006. Nutzt ARC-006 die Umwandlung oder ARC-009 die Zerlegung, meldet `a-check` einen Verstoß. Dasselbe trifft ARC-018 in Core: Das Messlabor erzeugt nach LH-FA-155.a Rauschen mit Seed, darf als Driving Adapter keinen Dienst importieren und wegen der Importprüfung auch `math/rand/v2` nicht selbst verwenden. Unter `src/hexagon/model` wären die Importe zulässig, dem widerspricht der Wortlaut der Prüfung | [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md), Architektur §2, LH-RB-04 | `docs/plan/adr/0003-wiederholbare-berechnung.md` · „liegen in je einem gemeinsamen Paket“ | nein, erst mit Code | ADRs widersprechen sich an gemeinsamer Schnittstelle |
| R-2 | MEDIUM | Die Prüfung am Syntaxbaum sucht den Typnamen `float32`. Go leitet Typen ab: `z := block.Samples[0][0]` und `z = z*0.5 + x` mit einem Blockwert `x` rechnen in Float32, ohne dass der Name vorkommt. Ein so gebauter Filterzustand besteht Syntaxprüfung und `GOMAXPROCS`-Test, obwohl er die Entscheidung verletzt. Gleiches gilt für einen in `src/hexagon/model` benannten Float32-Typ, den Dienste verwenden. Rest von P-5 | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md), SPEC-002 | `docs/plan/adr/0003-wiederholbare-berechnung.md` · „steht der Typ `float32` nur im Paket der Umwandlung“ | nein, kein Gate; an den Sprachregeln nachvollziehbar | Fitness Function prüft Entscheidung nur teilweise |
| R-3 | LOW | Die Ableitung kennt genau einen Auftragsseed. Die Spezifikation führt mehrere: SPEC-001 bindet „Seeds“ an den Auftrag, LH-FA-42.a exportiert einen Seed je Zufallsquelle, SPEC-110 speichert `seeds` als Objekt mit Seedkennung. Offen bleibt, welcher davon als Auftragsseed eingeht und welcher Wert je Quelle exportiert wird | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md), LH-FA-42.a, SPEC-110 | `docs/plan/adr/0003-wiederholbare-berechnung.md` · „die Kennung `dsp-seed-v1`, der Auftragsseed, der“ | nein | Rechenregel nicht eindeutig |
| R-4 | LOW | Die Folgerung „Core startet damit weder Python noch ein anderes Programm“ trägt nicht. `os.StartProcess` startet Prozesse ohne Import von `os/exec`. Als nicht erfasst nennt die ADR nur `syscall` | [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md), LH-RB-04 | `docs/plan/adr/0002-trennung-von-core-und-full.md` · „Core startet damit weder Python noch ein anderes Programm“ | nein, kein Gate; am Go-Quelltext nachlesbar | Fitness Function prüft Entscheidung nur teilweise |
| R-5 | LOW | Beide Auswertungen von `go list -deps` laufen nur mit `CGO_ENABLED=1`, gebaut wird Core mit `CGO_ENABLED=0`. Dateien mit der Bedingung `!cgo` gehören zum gebauten Programm, fehlen aber im ausgewerteten Graphen. Importiert eine solche Datei `os/exec` oder ein nicht erlaubtes Fremdmodul, bleibt das unbemerkt. Die ADR nennt nur die umgekehrte Lücke | [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) | `docs/plan/adr/0002-trennung-von-core-und-full.md` · „Die Auswertung läuft mit eingeschaltetem CGO“ | nein, kein Gate | Fitness Function prüft Entscheidung nur teilweise |

Die Klasse „Fitness Function prüft Entscheidung nur teilweise“ trat über beide Läufe fünfmal auf
(P-5, P-7, R-2, R-4, R-5). Damit greift die Pflege-Regel des Skills ab drei Fällen.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `spec/lastenheft.md` | LH-RB-02, LH-RB-04, LH-QA-11 und Historie widerspruchsfrei, kein Abwärtsverweis, ohne Befund |
| `spec/specification.md` | SPEC-023, SPEC-029, SPEC-034 und Historie passen zum Lastenheft, ohne Befund |
| `spec/architecture.md` | unverändert, als Maßstab für R-1 gelesen, ohne eigenen Befund |
| `AGENTS.md` | Prüf-Weg, Go-Pin und Pin nativer Bibliotheken geprüft, ohne Befund |
| `.claude/` | Guard nur in Kommentar und Meldung geändert, Sperrlogik unverändert, drei Kommandotexte ohne Befund |
| `docs/ui/` | Drei geänderte Prüfprofile mit dem Lastenheft verglichen, ohne Befund |
| `harness/` | keine neuen Befunde, P-12 und P-13 bleiben offen |
| `docs/plan/adr/` | Index und Status Proposed stimmen, Befunde R-1 bis R-5 |
| SPEC-002 und Float32-Regel | Vereinbar: Dienste können Blöcke über den Typ aus `src/hexagon/model` lesen und kopieren, ohne `float32` zu nennen, neue Ausgabepuffer kann das Paket der Umwandlung liefern. Die Regel gilt nicht für Adapter |
| Dienstkanten in `a-check` | Abbildbar: Getrennte Schichten der Rolle `app` sind laut dessen Lastenheft über Kanten geregelt. Nicht erprobt |
| Übrige Aussagen zu Go | Verschmelzung nach Zielarchitektur, `useFMA` in `math/exp_amd64.go`, zwei 64-Bit-Startwerte von `NewPCG`, eine Version je Fremdmodul und Build-Angaben im Programm treffen zu |

`make gates` lief vor dem Anlegen dieses Reports auf `9b20135` ohne Befund.

## Summary

Gezählt sind die neuen Findings dieses Laufs.

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 2 |
| LOW | 3 |
| INFO | 0 |

Aus dem ersten Lauf: von P-1 bis P-11 zehn behoben, P-5 teilweise behoben, P-12 und P-13 zurückgestellt.

**Finding-Klassen dieses Laufs:** ADRs widersprechen sich an gemeinsamer Schnittstelle ·
Fitness Function prüft Entscheidung nur teilweise · Rechenregel nicht eindeutig

## Verdikt

**Merge-blockierend:** ja — R-1 und R-2. Beide betreffen ADRs, die nach `Accepted` nur noch per Folge-ADR
änderbar sind. Die Änderungen an Lastenheft, Spezifikation, Briefing und Harness blockieren nicht.

**Übergabe:** Findings gehen an den Implementer. Der Report ist ein Lauf-Beleg und ersetzt keine
Verifikation gegen die Anforderungen.
