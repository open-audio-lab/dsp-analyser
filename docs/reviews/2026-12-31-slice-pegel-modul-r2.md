# Review-Report: slice-pegel-modul, Nachprüfung — 2026-12-31

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen, Spezifikation und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `slice-pegel-modul`, Commit `ad5de67` (Diff `3c9681e..ad5de67`), der die Befunde F-1 bis F-13 aus
`2026-12-31-slice-pegel-modul.md` beheben soll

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

- Slice-Plan `slice-pegel-modul`, Report des Vorlaufs und `2026-12-31-slice-pegel-modul-verifikation.md`
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md),
  [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- [LH-FA-03](../../spec/lastenheft.md#lh-fa-03--analysemodule-auswählen-und-erweitern),
  [LH-FA-04](../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen)
- [SPEC-003](../../spec/specification.md#spec-003--ergebnisdatensatz),
  [SPEC-033](../../spec/specification.md#spec-033--blockübergaben-und-modulbindung),
  [SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl)
- `AGENTS.md` §3, besonders §3.7 und §3.8

---

## Stand der früheren Befunde

„Rot“ heißt: Die Probe aus dem Vorlauf lag in einer Kopie, und der Test meldete sie.

| Befund | Stand | Beleg |
|---|---|---|
| F-1 | behoben für Blöcke | `ist > v.position` im Verlauf färbt Vertragstest und Pegeltests rot mit „Frame doppelt“. Lücke und Abbruch siehe N-2 |
| F-2 | behoben, Rest unter „GRENZE“ | Fenster 1024 mit genannter Latenz 0, 100 und 1023 rot, mit 1024 ohne Befund. Fenster 8000 mit Latenz 0 und 100 bleibt grün, das nennt „GRENZE“ |
| F-3 | behoben | Nach der Lücke wiederholte Kennung rot, fortlaufend gezählte Kennung ohne Befund |
| F-4 | behoben | Modul je Nulldurchgang mit Latenz 1 und 7 ohne Befund, ebenso ein Modul mit wechselnder Intervalllänge. Module ohne Ausgabe siehe N-1 |
| F-5 | behoben | Abbruch mit `return nil, nil` rot in `TestVertrag` und `TestRestfenster` |
| F-6 | behoben, Rest unter „GRENZE“ | Behaltener Block rot über „andere Blocklängen“, Bedarf −7 rot. Falscher positiver Bedarf ist als Grenze genannt |
| F-7 | behoben | 4500 Läufe: Die Kapazität jedes Puffers ist genau die Fensterlänge, siehe N-4 |
| F-8 | behoben | „GRENZE“ in `modul.go` nennt Revisionen und Beobachtungsbedarf. Die Latenz steht im Plan, weil sie von den Werten abhängt |
| F-9 | behoben | Hinweis in `modul`, `vertrag`, `pegel` und `operatoren`, zusätzlich in `umwandlung` |
| F-10 | behoben | `PruefeOrt` ist eine Funktion, `Kopf` hat keine Methode dieses Namens mehr |
| F-11 | offen, absichtlich | Fachliche Frage an den Nutzer, laut Auftrag nicht geändert |
| F-12 | angenommen | „GRENZE“ nennt die Arten und Status aus Paket `modul` |
| F-13 | behoben | `uebergib` gibt Fehler zurück, `t.Fatal` läuft nur in der Testgoroutine |

## Findings

Form nach §Output-Schema des Reviewer-Skills, Quelle `v7.2.0` · `regelwerk/modul-10-review-harness.md`
§Ziel-Form: Reviewer-Skill. Die Belege zu den Proben stehen darunter.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | MEDIUM | Ein zulässiges Modul, das im Testsignal nichts findet, wird gemeldet, etwa eine Erkennung von Übersteuerung. Zwei Stellen lehnen es ab: „Kanal 0 ohne Messung“ und „Ausgaben nach der Lücke: Soll [], Ist []“. Die zweite vergleicht eine fehlende mit einer leeren Liste. Für beide gibt es keine Ausnahme wie `OhneTeilstand`, und „GRENZE“ nennt sie nicht. | [LH-FA-03](../../spec/lastenheft.md#lh-fa-03--analysemodule-auswählen-und-erweitern), Plan §6 zweites Risiko, Skill (Muster schon mehrfach LOW) | `src/hexagon/model/modul/vertrag/operationen.go` · `p.messungen(soll)` (Zeile 227) und `ohneKennung(soll), ohneKennung(danach)` (Zeile 332) | ja — `make test` mit einem solchen Modul, Probe P-2 | Regel sperrt zulässigen Code |
| N-2 | LOW | Lücke und Abbruch prüft der Vertragstest nur an einer zu späten Position. Nimmt ein Modul eine Lücke an, die vor seiner Position beginnt, markiert es ein falsches Intervall, und alle Tests bleiben grün. Beim Abbruch gilt dasselbe. | [SPEC-033](../../spec/specification.md#spec-033--blockübergaben-und-modulbindung) (Position der Lücke), `AGENTS.md` §3.8 | `src/hexagon/model/modul/vertrag/operationen.go` · `neueLuecke(p.ort(beginn + 1))` (Zeile 295) und `Abbrechen(grundAbbruch, t.position+1)` (Zeile 378) | nein — `make test` bleibt grün, Probe P-3 | Umweg einer Prüfung fehlt in „Grenze“ |
| N-3 | LOW | Der Commit enthält die Sicherungsdatei `treiber.go.orig` mit einem Zwischenstand des Treibers. Kein Gate meldet sie, und eine Suche im Quellbaum findet damit veralteten Code. | Maintainability, Plan §3 (nicht vorgesehen) | `src/hexagon/model/modul/vertrag/treiber.go.orig` · ganze Datei, 195 Zeilen | nein — `make test lint arch-check docs-check` bleibt grün | Arbeitsdatei im Commit |
| N-4 | INFO | Die Zusage, dass die Puffer nicht wachsen, hält kein Test. Mit einem Anfangspuffer der Länge 0 bleiben die Pegeltests grün, und die Angabe zum Speicher ist wieder zu klein. | `AGENTS.md` §3.7 | `src/hexagon/services/analyse/pegel/lauf.go` · `make([]float64, 0, l.plan.fenster)` (Zeile 109) | nein — Probe P-4 | Zusage ohne Test |

## Belege

Alle Proben liefen über `make test` in einer Kopie von `ad5de67`, die danach gelöscht wurde. Ohne Änderung endeten dort
`make test`, `make lint`, `make arch-check` und `make docs-check` ohne Befund.

- **P-1, frühere Proben.** Hülle um das Pegelmodul mit fremder Latenz, Modul mit einer Messung je 10 Frames und zwei
  Arten der Kennung, Modul je Nulldurchgang, Modul mit behaltenem Block, Kopien des Pegelmoduls ohne Teilstand und
  mit Bedarf −7. Ergebnisse in der Tabelle oben.
- **P-2, Modul ohne Fund.** Messung nur bei einem Betrag über 1, das Testsignal erreicht höchstens 1. Mit
  `OhneTeilstand` drei Befunde: beide Kanäle ohne Messung und „Soll [], Ist []“.
- **P-3, frühere Position.** Der Verlauf nahm Lücken vor seiner Position und Abbrüche an kleinerer Position an.
  Vertragstest mit allen Gegenproben und die unveränderten Pegeltests blieben grün.
- **P-4, Puffer.** `make([]float64, 0)` in einer Kopie des Pegelmoduls: alle Tests grün.
- **P-5, Rechenweg.** 4500 zufällige Läufe gegen eine unabhängige Rechnung, je Instanz drei Läufe mit Zurücksetzen
  dazwischen, Lücken, Abschluss und Abbruch, Start bis 2^56 − 1500: keine Abweichung. Wiederverwendete Puffer
  hinterlassen keine alten Samples.
- **P-6, weitere Fenster.** Vertragstest am Pegelmodul mit 1024/256, 1000/999 und 7/1 ohne Befund. 100/8000 verlangt
  `OhneTeilstand`, wie das Feld es beschreibt.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model/modul/vertrag` | Latenzprüfung samt 0 und Grenzfall ± 1, Überschreiben des Blocks, `OhneTeilstand`, Vergleich ohne Kennung und Intervalle bei späterem Start geprüft, ohne weiteren Befund. `OhneTeilstand` schaltet die Prüfung für Abschluss und Abbruch ganz ab, das Pegelmodul verwendet es nur bei zwei von vier Proben |
| `src/hexagon/model/modul`, `src/hexagon/model/audio`, `src/hexagon/model/umwandlung` | geprüft, ohne Befund |
| `src/hexagon/services/analyse/pegel`, `src/hexagon/services/operatoren` | geprüft, ohne weiteren Befund |
| `docs/plan` (Plan §3) | stimmt mit dem Diff überein, ohne Befund |

**Nicht geprüft:** `make gates`, `make core-check`, `make full-check`, Browser- und Web-Prüfungen, Ausführung auf
arm64, Race Detector, Befunde V-1 bis V-9 der Verifikation, Erfüllung der DoD.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 2 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Regel sperrt zulässigen Code · Umweg einer Prüfung fehlt in „Grenze“ ·
Arbeitsdatei im Commit · Zusage ohne Test

Die ersten beiden Klassen standen schon in den Reports zu `slice-pegel-audioblock` und im Vorlauf. Nach §Pflege des
Skills gehören sie in den Steering Loop.

## Verdikt

**Merge-blockierend:** ja — N-1. N-2 und N-3 sind nicht blockierend. Von den 13 früheren Befunden sind elf behoben,
F-12 ist als Grenze angenommen, F-11 bleibt absichtlich offen.

**Übergabe:** Findings gehen an den Implementer, die Finding-Klassen zusätzlich in die Slice-Closure §7. Der Report
ersetzt keine Verifikation gegen die DoD.
