# Review-Report: slice-pegel-modul — 2026-12-31

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen, Spezifikation und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `slice-pegel-modul`, Commit `75e14e3` (Diff `edf5850..75e14e3`)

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

- Slice-Plan `slice-pegel-modul`
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md),
  [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md),
  [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- [LH-FA-02](../../spec/lastenheft.md#lh-fa-02--fortlaufende-audiodaten-analysieren),
  [LH-FA-03](../../spec/lastenheft.md#lh-fa-03--analysemodule-auswählen-und-erweitern),
  [LH-FA-04](../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen),
  [LH-FA-09](../../spec/lastenheft.md#lh-fa-09--analyse-konfigurieren-und-zurücksetzen)
- [SPEC-001](../../spec/specification.md#spec-001--modulprofil-und-auftrag),
  [SPEC-003](../../spec/specification.md#spec-003--ergebnisdatensatz),
  [SPEC-033](../../spec/specification.md#spec-033--blockübergaben-und-modulbindung),
  [SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl),
  [SPEC-121](../../spec/specification.md#3-defaults-und-konstanten), dazu SPEC-005, SPEC-011, SPEC-012, SPEC-051,
  SPEC-052, SPEC-059, SPEC-086, SPEC-088 sowie LH-FA-02.a, LH-FA-04.a und LH-FA-09.a
- `AGENTS.md` §3, besonders §3.6 bis §3.8
- Sensor-Seiten `zahlenformat.md` und `lint.md`

---

## Findings

Form nach §Output-Schema des Reviewer-Skills, Quelle `v7.2.0` · `regelwerk/modul-10-review-harness.md`
§Ziel-Form: Reviewer-Skill. Die Belege zu den Proben stehen darunter.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Der Vertragstest übergibt nie einen bereits verbrauchten Frame. Sein Fall „Frame doppelt“ bietet mit Index 1 den übernächsten Frame an und prüft damit dasselbe wie „Position übersprungen“. Nimmt ein Modul denselben Block zweimal an, bleibt der Test grün, und die Messung enthält Samples doppelt. | [SPEC-033](../../spec/specification.md#spec-033--blockübergaben-und-modulbindung) (Verbrauchte Frames), `AGENTS.md` §3.8 | `src/hexagon/model/modul/vertrag/operationen.go` · `versuch("Frame doppelt", ort, kanaele, 1)` (Zeile 200) | nein — `make test` bleibt grün, Probe P-1 | Prüfung erreicht den genannten Verstoß nicht |
| F-2 | MEDIUM | Der Umfang des Vertragstests folgt der vom Modul genannten Latenz, und niemand prüft diese Angabe. Nennt ein Modul mit Fenster 1024 eine Latenz bis 100, läuft kein Fenster voll, und unbrauchbare Ausgaben je Fenster bleiben ohne Befund. „Grenze“ nennt das nicht. | [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) (Vertragstests), `AGENTS.md` §3.8 | `src/hexagon/model/modul/vertrag/operationen.go` · `func (p *pruefer) laenge() int64 { return 3*p.plan.Angaben().Latenz + 64 }` (Zeile 18) | nein — Probe P-2 | Prüfumfang hängt an ungeprüfter Angabe des Prüflings |
| F-3 | MEDIUM | Die Kennungen über eine Lücke hinweg sind falsch herum geprüft. Ein Modul, das nach der Lücke Kennungen wiederholt, bleibt ohne Befund. Ein Modul mit fortlaufend gezählten, im Lauf eindeutigen Kennungen wird gemeldet, weil der Vergleich dieselben Kennungen wie in einem neuen Lauf verlangt. | [SPEC-003](../../spec/specification.md#spec-003--ergebnisdatensatz) (`event_id`), Zusage „innerhalb eines Laufs eindeutig“ in `ausgabe.go` | `src/hexagon/model/modul/vertrag/operationen.go` · `danach := p.fuehre(t.instanz, ende, signalA)` (Zeile 267) | nein — Probe P-3 | Prüfung lehnt Zulässiges ab und lässt den Verstoß zu |
| F-4 | MEDIUM | Der Vertragstest verlangt bei Start 1000 so viele Ausgaben wie bei Start 0, obwohl sein Signal an beiden Stellen verschieden ist. Ein Modul, dessen Ausgabezahl vom Signal abhängt, etwa Nulldurchgänge oder Einsätze, wird zu Unrecht gemeldet. | [LH-FA-03](../../spec/lastenheft.md#lh-fa-03--analysemodule-auswählen-und-erweitern), Plan §6 zweites Risiko | `src/hexagon/model/modul/vertrag/operationen.go` · `if len(spaeter) != len(soll) {` (Zeile 167) | ja — `make test` mit einem solchen Modul, Probe P-4 | Regel sperrt zulässigen Code |
| F-5 | MEDIUM | Der Teilstand beim Abbruch ist nirgends geprüft. Liefert das Pegelmodul beim Abbruch nichts, bleiben Vertragstest und eigene Tests grün, obwohl dieser Diff die Messungen angefangener Fenster in der Spezifikation neu festlegt. | [SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl) („Ein Abbruch liefert angefangene Fenster“), [SPEC-033](../../spec/specification.md#spec-033--blockübergaben-und-modulbindung) | `src/hexagon/services/analyse/pegel/lauf.go` · `return l.rest(grund), nil` (Zeile 84) | nein — `make test` bleibt grün, Probe P-5 | Test zu neuem öffentlichem Vertrag fehlt |
| F-6 | MEDIUM | Zwei Zusagen des Modulvertrags prüft der Vertragstest nicht, und „Grenze“ nennt sie nicht: Der Block gilt nur bis zur Rückkehr, und `Bedarf` nennt die Frames bis zur nächsten Ausgabe. Ein Modul, das den Block bis zum Abschluss behält, und ein Bedarf von −7 bleiben ohne Befund. Mit wiederverwendeten Puffern misst das erste Modul fremde Samples. | [SPEC-033](../../spec/specification.md#spec-033--blockübergaben-und-modulbindung) (Bedarf), `AGENTS.md` §3.8 | `src/hexagon/model/modul/vertrag/vertrag.go` · „GRENZE: Der Test kennt nur samplefähige Module“ (Zeile 4) | nein — Proben P-5 und P-6 | Umweg einer Prüfung fehlt in „Grenze“ |
| F-7 | LOW | `Angaben.Speicher` ist als Bedarf der Instanz für Samples beschrieben, die Puffer belegen aber bis zu 25 % mehr. Beim Vergrößern bestehen alter und neuer Puffer kurz zugleich. | `AGENTS.md` §3.7, [SPEC-033](../../spec/specification.md#spec-033--blockübergaben-und-modulbindung) (Ressourcen) | `src/hexagon/services/analyse/pegel/pegel.go` · `Speicher: int64(p.fenster) * int64(p.eingang.Kanaele) * bytesJeSample,` (Zeile 89) | nein — Probe P-7 | Kommentar sagt mehr zu als der Code |
| F-8 | LOW | `Profil` gilt laut Kommentar als Profil nach SPEC-001, führt aber weder Beobachtungsbedarf noch Latenz. Vorläufige Ausgaben mit Revision kennt der Vertrag ebenfalls nicht. Die „Grenze“ des Pakets nennt nur Ereignisse und Seed. | [SPEC-001](../../spec/specification.md#spec-001--modulprofil-und-auftrag), [SPEC-003](../../spec/specification.md#spec-003--ergebnisdatensatz), `AGENTS.md` §3.7 | `src/hexagon/model/modul/modul.go` · „GRENZE: Ereignisse beim Verarbeiten und ein Seed“ (Zeile 5) | nein — gelesen | Kommentar sagt mehr zu als der Code |
| F-9 | LOW | Die vier neuen Pakete `modul`, `vertrag`, `pegel` und `operatoren` tragen im Paketkommentar keinen Hinweis, dass sie nicht zur API gehören. | [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) („Alle übrigen Pakete tragen im Paketkommentar den Hinweis“) | `src/hexagon/services/analyse/pegel/pegel.go` · „Package pegel enthält das Modul level“ (Zeile 1), ebenso die drei anderen Paketkommentare | nein — gelesen | Pflichthinweis im Paketkommentar fehlt |
| F-10 | LOW | Das nun exportierte `Ort.Pruefe` ist über die Einbettung auch als `Kopf.Pruefe` sichtbar. Es prüft dort nur den Ort, ein Kopf ohne Kanäle oder mit falschem Zeitbezug gilt als fehlerfrei. | [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) (öffentliche Typen des Modells), Maintainability | `src/hexagon/model/audio/block.go` · `if err := k.Pruefe(int64(frames)); err != nil {` (Zeile 25) | nein — gelesen | Exportierter Name prüft weniger, als er nennt |
| F-11 | INFO | Liegen Lücken dichter als eine Fensterlänge, entsteht keine Messung, und keine Ausgabe nennt die davor liegenden Frames als unausgewertet. Die Regel passt zu LH-FA-02.a. Ob der Nutzer einen Hinweis braucht, ist eine Frage an Architect und Validator. | [LH-FA-02](../../spec/lastenheft.md#lh-fa-02--fortlaufende-audiodaten-analysieren) | `spec/specification.md` · „Vor einer Lücke verfallen angefangene Fenster“ (Zeile 10232) | nein — gelesen | Verworfene Eingabe ohne Hinweis |
| F-12 | INFO | Der Vertragstest nimmt nur die Status `valid` und `undefined` und die Arten Messung und Lücke an. SPEC-003 kennt weitere, etwa `undetermined` und `extrapolated`. Das erste Modul damit muss Konstanten und Test erweitern. | [SPEC-003](../../spec/specification.md#spec-003--ergebnisdatensatz) | `src/hexagon/model/modul/vertrag/treiber.go` · `return w.Status != modul.StatusUndefiniert` (Zeile 193) | nein — gelesen | Vertrag deckt nur einen Teil der Spezifikation |
| F-13 | INFO | `speise` ruft `t.Fatalf` auf und läuft im Vergleich der Kernzahlen in eigenen Goroutinen. Ein Fehler beendet dort nur die Goroutine, der Test meldet ihn dann zusätzlich als Abweichung. | Maintainability | `src/hexagon/services/analyse/pegel/pegel_test.go` · `gruppe.Go(func() { ist[i] = speise(` (Zeile 310) | nein — gelesen | Testabbruch außerhalb der Testgoroutine |

## Belege

Alle Proben liefen über `make test`, `make lint` und `make arch-check` in einer Kopie des Repos, die danach gelöscht
wurde.

- **P-1, doppelte Frames.** In `verlauf.go` wurde `ist != v.position` zu `ist > v.position`. Die Tests von `vertrag`
  und des Pegelmoduls blieben grün. Bei Fenster 8 ergab derselbe Block aus vier Frames, zweimal übergeben, eine
  Messung über [0,8) ohne Fehler.
- **P-2, Latenz.** Hülle um das Pegelmodul mit Vorgaben, die jede Ausgabe aus `Verarbeiten` durch Kanal 99, leere
  Kennung und NaN ersetzt. Genannte Latenz 0 und 100: je 0 Befunde. Latenz 1024: 144 Befunde.
- **P-3, Kennungen.** Modul mit einer Messung je 10 Frames und Latenz 10. Zählt es die Kennung über die Lücke weiter,
  meldet der Test „Ausgaben nach der Lücke“. Beginnt es nach der Lücke wieder bei 0, bleibt er ohne Befund.
- **P-4, Zahl der Ausgaben.** Modul mit einer Ausgabe je Nulldurchgang. Der Test meldete es bei 482 von 600 genannten
  Latenzen, etwa „Start bei Frame 1000 liefert 15 statt 14 Ausgaben“.
- **P-5, Abbruch und Bedarf.** Zwei Kopien des Pegelmoduls samt allen Tests: Abbruch mit `return nil, nil` und
  `Bedarf{Frames: -7}`. Beide Pakete blieben grün.
- **P-6, behaltener Block.** Modul, das den letzten Block speichert und beim Abschluss daraus liest: 0 Befunde. In
  Diensten meldet die Typprüfung ein solches Feld, hinter `any` oder in einer Funktion nicht.
- **P-7, Speicher.** Kapazität je Kanal bei Fenster 1024: 10 240 statt 8192 Bytes. Bei 192 000 Frames: 1 753 088
  statt 1 536 000 Bytes.
- **P-8, Rechenweg.** 4000 zufällige Läufe gegen eine unabhängige Rechnung: Fenster 1 bis 40, Hop kleiner und größer
  als das Fenster, 1 bis 3 Kanäle, Blöcke 1 bis 90, Lücken, Abschluss und Abbruch, Start 0, 1000, 2^40 und
  2^56 − 1500. Keine Abweichung in Intervall, Kanal, RMS, Peak, Vorbehalt und Reihenfolge.
- **P-9, Aufwand.** 10 s bei 48 kHz und acht Kanälen: 25 ms mit Vorgaben, 1,1 s bei Fenster 192 000 und Hop 3000,
  3,0 s bei Fenster 64 und Hop 1 mit 3,8 Millionen Ausgaben.
- **P-10, Lint.** Rückgabe von `modul.Modul` und einer eigenen Schnittstelle im Pegelmodul: beide gemeldet. Am
  unveränderten Stand endeten `make lint`, `make arch-check` und `make test` ohne Befund.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/services/analyse/pegel` | Rechenweg nach P-8 ohne Befund, Zurücksetzen und Zustand nach dem Ende gelesen und über den Vertragstest gesehen, weitere Befunde nur F-5, F-7, F-9 und F-13 |
| `src/hexagon/services/operatoren` | Formeln, leeres Intervall und Wertebereich von Float32 geprüft, ohne weiteren Befund |
| `src/hexagon/model/modul` | Grenzen, NaN, unbekannte Schlüssel und Fehlerarten geprüft, ohne weiteren Befund |
| `src/hexagon/model/umwandlung`, `src/hexagon/model/audio` | geprüft, ohne weiteren Befund |
| `.golangci.yml` | keine Lockerung. Den Eintrag für den Modulvertrag sieht [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md) vor, er trifft nur `Plan` und `Instanz`. Die dort ebenfalls erlaubte Ausnahme für das Paket des Vertragstests ist nicht gesetzt, das ist strenger |
| `src/bootstrap` | keine Lockerung. Die Signatur von `Anhaengen` ist genau nachgezogen, die Gegenproben ebenso |
| `spec/specification.md` (SPEC-050, SPEC-121, Historie) | mit Kontrollfall 02, SPEC-003, SPEC-005 und SPEC-052 vereinbar, kein Verweis auf `ARC-*`, ohne Befund außer F-11 |
| `harness/README.md`, `harness/sensors/zahlenformat.md`, Roadmap | stimmen mit dem Code überein, ohne Befund |

**Nicht geprüft:** `make gates`, `make core-check`, `make full-check`, Browser- und Web-Prüfungen, Ausführung auf
arm64, Verhalten unter dem Race Detector, Erfüllung der DoD.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 6 |
| LOW | 4 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Prüfung erreicht den genannten Verstoß nicht · Prüfumfang hängt an ungeprüfter
Angabe des Prüflings · Prüfung lehnt Zulässiges ab und lässt den Verstoß zu · Regel sperrt zulässigen Code ·
Test zu neuem öffentlichem Vertrag fehlt · Umweg einer Prüfung fehlt in „Grenze“ · Kommentar sagt mehr zu als der
Code · Pflichthinweis im Paketkommentar fehlt · Exportierter Name prüft weniger, als er nennt · Verworfene Eingabe
ohne Hinweis · Vertrag deckt nur einen Teil der Spezifikation · Testabbruch außerhalb der Testgoroutine

„Umweg einer Prüfung fehlt in ‚Grenze‘“, „Regel sperrt zulässigen Code“ und „Kommentar sagt mehr zu als der Code“
standen schon im Report zu `slice-pegel-audioblock` und zählen für den Steering Loop.

## Verdikt

**Merge-blockierend:** ja — F-1 bis F-6. Der Rechenweg des Pegelmoduls ist nicht betroffen, die Lücken liegen im
Vertragstest und in der Testabdeckung.

**Übergabe:** Findings gehen an den Implementer, die Finding-Klassen zusätzlich in die Slice-Closure §7. Der Report
ersetzt keine Verifikation gegen die DoD.
