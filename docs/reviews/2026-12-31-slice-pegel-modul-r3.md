# Review-Report: slice-pegel-modul, zweite Nachprüfung — 2026-12-31

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `slice-pegel-modul`, Commit `240b368` (Diff `ad5de67..240b368`, nur `src`), der die Befunde N-1 bis N-4
aus `2026-12-31-slice-pegel-modul-r2.md` und R-1 bis R-5 aus `2026-12-31-slice-pegel-modul-verifikation-r2.md`
beheben soll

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

- Slice-Plan `slice-pegel-modul` und die beiden oben genannten Reports
- [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md),
  [SPEC-033](../../spec/specification.md#spec-033--blockübergaben-und-modulbindung)
- `AGENTS.md` §3.7 und §3.8

---

## Stand der früheren Befunde

| Befund | Stand | Beleg |
|---|---|---|
| N-1 | behoben | Modul für Übersteuerung mit `OhneTeilstand` und `OhneMessung`: 0 Befunde. Ohne `OhneMessung` genau ein Befund je Kanal, „Soll [], Ist []“ kommt nicht mehr vor |
| N-2 | behoben | Verlauf mit Lücken und Abbrüchen vor der Position: rot mit „vor der Position“ und „Abbruch vor der Position“ |
| N-3, R-1 | behoben | `treiber.go.orig` ist gelöscht |
| N-4, R-5 | behoben für wachsende Puffer | Anfangspuffer der Länge 0: `TestPufferWaechstNicht` rot, 14 statt 2 Anforderungen. Zu große Puffer siehe M-1 |
| R-2 | behoben | Bedarf um einen Frame zu groß: alle vier Fälle von `TestBedarf` rot. Bedarf ohne Pause: „vor der Pause“ rot |
| R-3 | behoben | Verlauf, der Strom und Rate einer Lücke übergeht: rot mit „anderer Strom“ und „andere Rate“ |
| R-4 | behoben | Latenz des Pegelmoduls um einen Frame zu klein: alle Proben rot nach 2 s, bei 2 GB Speichergrenze |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| M-1 | INFO | `TestPufferWaechstNicht` zählt Anforderungen, nicht Bytes, und endet vor der ersten Messung. Ein doppelt so großer Anfangspuffer bleibt grün, obwohl die Angabe zum Speicher dann halb so groß ist wie der Bedarf. Der Testkommentar sagt „belegt die Angabe zum Speicher“. | `AGENTS.md` §3.7 | `src/hexagon/services/analyse/pegel/pegel_test.go` · „TestPufferWaechstNicht belegt die Angabe zum Speicher“ | nein — Probe P-2 | Kommentar sagt mehr zu als der Code |
| M-2 | INFO | Die falschen Lücken laufen in zufälliger Reihenfolge der Map über dieselbe Instanz. Nimmt ein Modul eine davon an, verschiebt sich seine Position, und die folgenden Fälle melden Folgefehler. Welche das sind, wechselt je Lauf. Rot bleibt der Test in jedem Fall. | Maintainability | `src/hexagon/model/modul/vertrag/operationen.go` · `for was, ort := range falsch {` | nein — Ursache gelesen, Folgefehler gesehen | Diagnose hängt an der Reihenfolge einer Map |

## Kann die Begrenzung einen Verstoß verschwinden lassen?

Ganz verschwinden kann er nicht: Der Zähler beginnt je Operation neu, die ersten 20 Befunde stehen immer in der Liste,
und danach folgt „weitere Befunde sind nicht aufgeführt“. Ein Modul mit Verstoß bleibt also rot.

Verdeckt werden kann seine Ursache: Ein Modul, das doppelte Frames annimmt und zugleich an jedem Frame einen Fehler
macht, zeigt „Frame doppelt“ nicht. Nach dem Beheben des häufigen Fehlers erscheint die Meldung. Der Hinweis in der
Liste sagt das, daher kein Befund. Eine Gegenprobe, die eine bestimmte Meldung hinter 20 anderen erwartet, würde rot,
nicht still grün.

## Belege

Alle Proben liefen über `make test` in einer Kopie von `240b368`, die danach gelöscht wurde. Ohne Änderung endeten dort
`make test`, `make lint` und `make arch-check` ohne Befund.

- **P-1, Vertragstest.** Modul mit einer Messung je Kanal und Frame über einer Schwelle. Schwelle 1 mit beiden
  Ausnahmen: 0 Befunde, nur mit `OhneTeilstand`: 2. Schwelle 0,6: 0. Mit Annahme doppelter Frames: 2, beide „Frame
  doppelt“. Zusätzlich je Frame eine Messung für Kanal 99: 109 Befunde, höchstens 21 je Operation, „Frame doppelt“
  nicht genannt.
- **P-2, Pegelmodul.** Kopien mit allen Tests: Anfangspuffer 0, doppelter Anfangspuffer, Bedarf um 1 zu groß, Bedarf
  aus der Pufferlänge, Latenz um 1 zu klein. Grün blieb nur der doppelte Anfangspuffer.
- **P-3, Verlauf.** Lücke mit fremdem Strom, fremder Rate und früherer Position sowie Abbruch an früherer Position
  zugleich angenommen: Alle vier Proben des Pegelmoduls, der Zähler und die Durchgänge rot, je Verstoß eine Meldung.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/hexagon/model/modul/vertrag` | `OhneMessung`, `fremdeOrte`, `ohneKennung`, `melde` samt Kürzen und „GRENZE“ geprüft, ohne weiteren Befund |
| `src/hexagon/services/analyse/pegel` | nur Testdatei geändert, `TestBedarf` und die gemeinsame Blockanlage geprüft, ohne weiteren Befund |

**Nicht geprüft:** `make gates`, `make core-check`, `make full-check`, Browser- und Web-Prüfungen, Ausführung auf
arm64, Race Detector, Erfüllung der DoD.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 0 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Kommentar sagt mehr zu als der Code · Diagnose hängt an der Reihenfolge einer Map

## Verdikt

**Merge-blockierend:** nein. N-1 bis N-4 und R-1 bis R-5 sind behoben. Aus dem ersten Lauf bleibt F-11 als fachliche
Frage an den Nutzer offen.

**Übergabe:** Findings gehen an den Implementer, die Finding-Klassen zusätzlich in die Slice-Closure §7. Der Report
ersetzt keine Verifikation gegen die DoD.
