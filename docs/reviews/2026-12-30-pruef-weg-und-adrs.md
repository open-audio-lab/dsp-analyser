# Review-Report: pruef-weg-und-adrs — 2026-12-30

**Review-Art:** Design und Code — Anforderungsänderung, Folgestellen und drei vorgeschlagene ADRs, ohne Slice-Plan.

**Gegenstand:** `git diff main...pruef-weg-und-adrs`, Commits `65bf46d`, `bcc8cb5`, `d65f779`.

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

- Auftrag des Auftraggebers: Prüf-Weg statt Docker-Voraussetzung, Sperrlogik des Guards unverändert,
  drei ADRs mit Status Proposed, Docker-Build kein ADR-Thema
- LH-QA-05, LH-QA-06, LH-QA-11, LH-QA-30, LH-RB-01 bis LH-RB-04, LH-FA-08
- SPEC-002, SPEC-022, SPEC-023, SPEC-026, SPEC-029, SPEC-034, SPEC-042, SPEC-059, SPEC-067, SPEC-099,
  LH-FA-51.a, LH-FA-70.a
- `spec/architecture.md` §1 bis §3
- `AGENTS.md` (Hard Rules), `harness/conventions.md`
- `v7.2.0` · `regelwerk/modul-04-adrs.md`, `regelwerk/modul-14-docker-harness.md`,
  `regelwerk/grundlagen-referenz-richtung.md`
- Quelltext der Standardbibliothek von Go 1.27.5 (`math`, `math/rand/v2`), nur gelesen
- README, Spezifikation und Dockerfile von `a-check`, lokaler Klon @ `20c9e5ef`, nur gelesen

Eine Go-Toolchain lief nicht. Aussagen zu Go stützen sich auf Quelltext und Sprachregeln, nicht auf Messungen.

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| P-1 | MEDIUM | Die Zusage „Identität je Zielarchitektur und gepinnter Go-Version“ trägt auf amd64 nicht. `math.Exp` wählt zur Laufzeit nach CPU einen Zweig mit oder ohne FMA (`math/exp_amd64.go`, `useFMA`), `GOAMD64=v1` ändert daran nichts. Zwei amd64-Rechner mit gleichem Binary können daher in Hüllkurven und Drift verschiedene letzte Stellen liefern, obwohl die ADR Identität zusagt | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md), LH-QA-05 | `docs/plan/adr/0003-wiederholbare-berechnung.md` · „Identität gilt je Zielarchitektur und gepinnter Go-Version“ | nein, kein Gate; am Go-Quelltext nachlesbar | ADR-Zusage weiter als die Plattform trägt |
| P-2 | MEDIUM | Die Entscheidung nummeriert parallele Teilaufgaben, legt aber nicht fest, dass ihre Zerlegung von der Kernzahl unabhängig ist. Teilt ein Dienst eine float64-Summe nach `GOMAXPROCS` auf, hält er jede Regel ein und kann bei 1 und 4 Kernen verschieden gerundete Summen liefern. Die Konsequenz „Die Zahl der Prozessorkerne ändert das fachliche Ergebnis … nicht“ folgt so nicht | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) | `docs/plan/adr/0003-wiederholbare-berechnung.md` · „Parallele Teilaufgaben erhalten vor dem Start eine fortlaufende Nummer“ | nein, der vorgesehene Go-Test besteht noch nicht | Konsequenz folgt nicht aus der Entscheidung |
| P-3 | MEDIUM | Offen ist, wo `package main` liegt. Die Verdrahtungen `src/bootstrap/core` und `src/bootstrap/full` haben je einen „eigenen Einstiegspunkt“, zugleich verwendet Full die Verdrahtung von Core, und die Konstruktoren unter `src/bootstrap` zählen zur öffentlichen API. Go verbietet den Import eines `main`-Pakets: Liegt der Einstiegspunkt dort, kann weder Full auf Core aufbauen noch eine Anwendung die Konstruktoren nutzen. Liegt er anderswo, fehlt dafür eine Schicht, denn keine Zeile der Tabelle in Architektur §2 darf `src/bootstrap` importieren | [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md), Architektur §2 | `docs/plan/adr/0002-trennung-von-core-und-full.md` · „zwei Verdrahtungen mit je einem eigenen Einstiegspunkt“ | nein, erst mit Code | ADRs lassen gemeinsame Schnittstelle offen |
| P-4 | MEDIUM | Der Pflichtvergleich erfasst nur „Build- und Testwerkzeuge“. Native Bibliotheken von Full, etwa für Codecs oder ALSA, müssen nach LH-RB-04 versioniert sein, werden aber von keiner Prüfung mit dem Host verglichen; ein versioniertes Image hätte sie mit festgelegt. Zwei Hosts mit gleichem Go und verschiedener Codec-Bibliothek bestehen die Prüfung und bauen verschiedene Full-Programme, trotz „reproduzierbar baubar“ | LH-RB-02, LH-RB-04 | `spec/lastenheft.md` · „Die Versionen der Build- und Testwerkzeuge sind im Repository gepinnt“ | nein, kein Gate | Umgebungs-Zusage deckt Abhängigkeit nicht |
| P-5 | MEDIUM | Zwei Festlegungen haben keine Fitness Function: float64 im Kern mit einmaliger Rundung und `GOAMD64=v1`. Ein Filterzustand in Float32 besteht alle drei genannten Prüfungen, weil er bei 1 und 4 Kernen gleich rundet | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md), `v7.2.0` · `regelwerk/modul-04-adrs.md` §Ziel-Form: ADR (MADR) | `docs/plan/adr/0003-wiederholbare-berechnung.md` · „## Fitness Function (falls maschinell prüfbar)“ | nein, kein Gate | Fitness Function prüft Entscheidung nur teilweise |
| P-6 | LOW | Der Kontext nennt die Wahl des Prüfwerkzeugs als offen, die Alternativen vergleichen nur den Paketschnitt. `a-check` ist ohne Gegenoption gesetzt, obwohl die ADR seine Textheuristik als Nachteil führt und die ADR zu Core und Full mit `go list` bereits den Importgraphen des Go-Werkzeugs auswertet | [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), `v7.2.0` · `regelwerk/modul-04-adrs.md` §Ziel-Form: ADR (MADR) | `docs/plan/adr/0001-schichten-und-go-pakete.md` · „welches Werkzeug die Abhängigkeitsregeln prüft“ | nein | Alternative nicht verglichen |
| P-7 | LOW | Die Regel „kein Paket des Full-Umfangs“ nennt kein Merkmal, an dem ein Paket als Full erkennbar ist, etwa Pfad oder Liste. Ein reiner Go-Adapter für ein Full-Format, den Core versehentlich importiert, ist damit nicht maschinell entscheidbar. Den Teil „ohne Python-Laufzeit“ prüft keine der beiden Zeilen | [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md), LH-RB-04 | `docs/plan/adr/0002-trennung-von-core-und-full.md` · „kein Paket des Full-Umfangs“ | nein | Fitness Function prüft Entscheidung nur teilweise |
| P-8 | LOW | Die Folge der gemeinsamen `go.mod` ist zu günstig dargestellt. Go wählt je Modul eine Version für den ganzen Build-Graphen, eine Abhängigkeit von Full kann also die Version einer auch von Core genutzten Bibliothek anheben. „Ein neuer Adapter des Full-Umfangs ändert Core nicht“ gilt dann nicht; genannt ist nur die gemeinsame Liste | [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md), `v7.2.0` · `regelwerk/modul-04-adrs.md` §Ziel-Form: ADR (MADR) | `docs/plan/adr/0002-trennung-von-core-und-full.md` · „Ein neuer Adapter des Full-Umfangs ändert Core nicht“ | nein | Nachteil der gewählten Option unvollständig |
| P-9 | LOW | Die Seed-Ableitung ist nicht eindeutig. Es fehlt, wie die Kennungen vor SHA-256 kodiert und getrennt werden und welche 128 der 256 Bit die zwei Startwerte der PCG-Quelle bilden. Ohne Trennung ergeben etwa Modul „1“ mit Stimme „12“ und Modul „11“ mit Stimme „2“ dieselbe Folge | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md), LH-FA-70.a | `docs/plan/adr/0003-wiederholbare-berechnung.md` · „SHA-256 aus Auftragsseed, Verwendungszweck“ | nein | Rechenregel nicht eindeutig |
| P-10 | LOW | „Jede Verwendung erhält eine eigene PCG-Quelle“ ist nicht auf Berechnungen begrenzt. SPEC-067 verlangt Startcode und Sitzungstoken mit 128 Bit Entropie, wofür `math/rand/v2` laut eigener Dokumentation ungeeignet ist. Eine Abgrenzung fehlt | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md), SPEC-067 | `docs/plan/adr/0003-wiederholbare-berechnung.md` · „Jede Verwendung erhält eine eigene PCG-Quelle“ | nein | Geltungsbereich der Regel offen |
| P-11 | LOW | Übersehene Folgestelle: Die Konventionen führen `docker` weiter als eine von drei vorausgesetzten Host-Abhängigkeiten, in der Tabelle „Dauerhaft, solange diese drei die einzigen Host-Abhängigkeiten sind“. LH-RB-02 und `AGENTS.md` §3.1 setzen Docker nicht mehr voraus | LH-RB-02 | `harness/conventions.md` · „Ein Repo, das nur diese drei voraussetzt“ | nein, `make docs-check` meldet es nicht | Folgestelle nicht nachgezogen |
| P-12 | LOW | Das Regelwerk verlangt für Soll-Herkunft und Ausführungsort des Umgebungs-Checks einen Eintrag `MR-<NNN>`. Der Adaptions-Block führt keinen, obwohl der Check mit diesem Diff alleiniger Träger der Umgebungs-Zusage auch für Build und Tests wird | `v7.2.0` · `regelwerk/modul-14-docker-harness.md` §Woher das Soll kommt | `harness/conventions.md` · „### Aktive Adaptionen“ | nein | Adaption nicht deklariert |
| P-13 | LOW | LH-RB-02 und SPEC-029 verlangen ein Prüfprotokoll mit Werkzeug, Soll und Ist. Der vorhandene, an LH-RB-02 gebundene Check gibt bei Grün nur „5/5 Pflicht-Werkzeuge tragen ihr Soll“ aus. Weder die Grenzen in der Sensorbeschreibung noch die Folgepflicht in `AGENTS.md` nennen diese Lücke | LH-RB-02, SPEC-029 | `harness/sensors/environment-check.md` · „## Grenze — was das Grün nicht abdeckt“ | ja — Ausgabe von `make environment-check` | Nachweisform nicht gedeckt |
| P-14 | INFO | Zur offenen Frage nach dem Bezug ohne Docker: `a-check` erscheint laut README als Image und enthält darin wie d-check ein statisches Binary. `tools/harness/dcheck-fetch.sh` sucht im Layer fest nach `d-check`. Der Weg erscheint übertragbar, ist hier aber nicht erprobt | [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) | `docs/plan/adr/0001-schichten-und-go-pakete.md` · „ohne Docker beziehen lässt“ | nein | Hinweis |

P-1 belegt die Zweigwahl nach CPU am Quelltext. Ein abweichender Zahlenwert ist nicht gemessen.
Der fehlende Eintrag aus P-12 bestand schon vor diesem Diff.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `spec/lastenheft.md` | Version, Datum und Historie passen zur Änderung, kein Abwärtsverweis; Befund P-4 |
| `spec/specification.md` | SPEC-023, SPEC-029, SPEC-034 und Historie geprüft, ohne Befund |
| `spec/architecture.md` | unverändert, keine Docker-Folgestelle, ohne Befund |
| `AGENTS.md` | Variante B, Pin-Stellen und Hinweis auf fehlende Go-Targets geprüft, ohne eigenen Befund |
| `.claude/hooks/` | Nur Kommentar und Meldungstext geändert, Sperrlogik unverändert, ohne Befund |
| `.claude/commands/` | Drei Texte geprüft, kein Rest von „Docker-only“, ohne Befund |
| `docs/ui/prototyp.html` | Drei geänderte Prüfprofile satzweise mit dem Lastenheft verglichen, Abweichungen nur bei den durch Titel ersetzten Kennungen, ohne Befund |
| `harness/` | Befunde P-11 bis P-13 |
| `docs/plan/adr/README.md` | Drei Einträge mit Status und Verweis, ohne Befund |
| Auftrag zu den ADRs | Status Proposed, Docker-Build nicht als ADR geführt, je mindestens vier Optionen und Trigger, ohne Befund |
| Übrige Aussagen zu Go | `internal`, Importzyklen, Verschmelzung nach Zielarchitektur, Map-Reihenfolge, übergangene cgo-Dateien bei `CGO_ENABLED=0` und fehlende Zusage in `math/rand/v2` treffen zu |

`make gates` lief vor dem Anlegen dieses Reports auf `d65f779` ohne Befund.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 5 |
| LOW | 8 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** ADR-Zusage weiter als die Plattform trägt ·
Konsequenz folgt nicht aus der Entscheidung · ADRs lassen gemeinsame Schnittstelle offen ·
Umgebungs-Zusage deckt Abhängigkeit nicht · Fitness Function prüft Entscheidung nur teilweise ·
Alternative nicht verglichen · Nachteil der gewählten Option unvollständig · Rechenregel nicht eindeutig ·
Geltungsbereich der Regel offen · Folgestelle nicht nachgezogen · Adaption nicht deklariert ·
Nachweisform nicht gedeckt

## Verdikt

**Merge-blockierend:** ja — P-1 bis P-5. P-1, P-2, P-3 und P-5 betreffen ADRs, die nach `Accepted` nur noch
per Folge-ADR änderbar sind. P-4 betrifft das Lastenheft im Status Draft.

**Übergabe:** Findings gehen an den Implementer. Der Report ist ein Lauf-Beleg und ersetzt keine
Verifikation gegen die Anforderungen.
