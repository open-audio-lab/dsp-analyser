# Review-Report: slice-pegel-wav — 2027-01-01

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** Diff `7095031..4dcc23f` mit Spezifikation (`9be2ebc`), Plan (`d4e5183`) und Umsetzung (`4dcc23f`)

**Skill:** `.harness/skills/reviewer.md` @ `cf010e7` ·
**Modell:** claude-opus-5-6 · **Datum:** 2027-01-01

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

- Slice-Plan `slice-pegel-wav`
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md), [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md),
  [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md)
- [LH-FA-01](../../spec/lastenheft.md#lh-fa-01--audiodateien-analysieren),
  [LH-FA-26](../../spec/lastenheft.md#lh-fa-26--audio-dateiformate),
  [LH-FA-27](../../spec/lastenheft.md#lh-fa-27--einheitlicher-audio-datenvertrag),
  [LH-QA-07](../../spec/lastenheft.md#lh-qa-07--robustheit-und-speicherbedarf) und
  [LH-RB-04](../../spec/lastenheft.md#lh-rb-04--build-varianten), dazu LH-FA-01.a, LH-FA-26.a, LH-FA-27.a und LH-FA-31.a
  der Spezifikation
- [SPEC-026](../../spec/specification.md#spec-026--betriebsgrenzen),
  [SPEC-039](../../spec/specification.md#spec-039--schutz-und-freigabe-am-eingang),
  [SPEC-044](../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
  [SPEC-050](../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl),
  [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port),
  [SPEC-064](../../spec/specification.md#spec-064--schutzprüfung-vor-verarbeitung-nach-lh-qa-13), SPEC-067 und SPEC-110
  in Auszügen, [Fehler-Codes](../../spec/specification.md#4-fehler-codes-und-logging-felder)
- Architektur §1 bis §3 zu ARC-013, Port und Vertragstest für Audioquellen
- `AGENTS.md` §3
- Beobachtungen `BEO-GES/spezifikation-ergaenzung-widerspricht-bestand` und `BEO-GES/pruefung-laesst-umwege-offen`
- Report zu `slice-pegel-lesebetrieb`

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Bytes nach dem Container bleiben ohne Hinweis unbeachtet, sobald der data-Abschnitt Frames enthält. Fall: Ein Aufnahmegerät schreibt die Längen im Kopf nur von Zeit zu Zeit fort und stürzt ab. In der Probe nennt der Kopf die Hälfte der 24 000 Frames. Der Leser meldet 12 000 als Länge der Datei und danach das reguläre Ende, der Lauf gilt damit als vollständig. Die Regel lehnt genau diese Ursache nur beim leeren data-Abschnitt ab. Der Code folgt der neuen Regel. | [LH-FA-01](../../spec/lastenheft.md#lh-fa-01--audiodateien-analysieren) Happy Path, LH-FA-26.a | `spec/specification.md:1474` · „Sie bleiben unbeachtet, wenn der data-Abschnitt Frames enthält“, `src/adapters/driven/medien/container.go:170` · „d.container.laenge == 0 && schluss < d.groesse“ | ja — Probe P-2 | Unvollständige Eingabe gilt als vollständig |
| F-2 | LOW | Nach einem leeren data-Abschnitt gelten acht Nullbytes als leerer Abschnitt mit unbekannter Kennung. Eine Aufnahme mit Datenlänge null und richtiger Containergröße, die mit digitaler Stille beginnt und endet, ist bis 8176 Bytes eine gültige leere Datei. Ab 8184 Bytes wird sie abgelehnt, bei anderem Inhalt ebenso. Auch nach 1000 echten Frames bleiben 4000 Nullbytes im Container unbemerkt. LOW, weil nur kurze Stille betroffen ist. | LH-FA-26.a, [LH-FA-26](../../spec/lastenheft.md#lh-fa-26--audio-dateiformate) zu leeren und beschädigten Dateien | `src/adapters/driven/medien/container.go:115` · „switch string(kopf[:4])“, `src/adapters/driven/medien/container_test.go:87` · „unbekannte Kennung mit Null“ | ja — Probe P-2 | Unvollständige Eingabe gilt als vollständig |
| F-3 | LOW | SPEC-064 prüft erst Format, Rate und Kanalbelegung, dann die Bereiche aus Größenangaben. Der Leser prüft Container- und Abschnittsgrößen zuerst, und der neue Abschnitt nennt keine Reihenfolge. Fall: Neun Kanäle ergeben SPEC-011 und Exitcode 2. Reicht der Container zusätzlich über das Dateiende, ergibt dieselbe Datei SPEC-012 und Exitcode 1. Abgelehnt wird sie in beiden Fällen. | [SPEC-064](../../spec/specification.md#spec-064--schutzprüfung-vor-verarbeitung-nach-lh-qa-13) | `spec/specification.md:10892` · „Er prüft erst Format,“, `spec/specification.md:1476` · „Diese Prüfungen laufen vor dem ersten Sample“, `src/adapters/driven/medien/container.go:87` · „d.ende > d.groesse+1“ | ja — Probe P-3 | Zwei Stellen der Spezifikation uneinig über Inhalt |
| F-4 | LOW | Vier Zusagen hält kein Test, der vorliegende Code ist jeweils richtig. (a) Keine Reservierung nach Größenangaben: Ohne die Begrenzung auf 40 Bytes reserviert ein fmt-Abschnitt, der 3 GiB nennt, diese Menge. (b) Die Quellrate im Zeitbezug: Fest auf 48 000 gesetzt bleibt alles grün, obwohl der Vertragstest den Zeitbezug ausdrücklich dem Adapter überlässt. (c) Fehler ohne Pfad: Geprüft ist das nur beim Öffnen, nicht bei Lesefehlern im Kopf und in den Samples. (d) Leerer data-Abschnitt mit fehlend gezähltem Füllbyte am Schluss. | `AGENTS.md` §3.8, Plan §2, LH-FA-27 | `src/adapters/driven/medien/container.go:132` · „min(laenge, laengeExtensible)“, `src/adapters/driven/medien/quelle.go:155` · „audio.Zeitbezug{Quellrate: f.rate}“, `src/adapters/driven/medien/quelle.go:124` · „Lesen scheitert“, `src/adapters/driven/medien/container.go:179` · „Datei ist nicht lesbar“, `src/adapters/driven/medien/container.go:170` · „max(d.position, d.ende)“ | ja — Probe P-4 | Test hält neue Zusage nur zum Teil |
| F-5 | LOW | Die Regel verlangt bei jedem anderen Format Code und Bitzahl. Bei Extensible mit fremdem Unterformat nennt die Meldung nur die 16 Bytes der Kennung als Hexfolge, die Bitzahl fehlt. | LH-FA-26.a | `src/adapters/driven/medien/format.go:120` · „Unterformat %x ist nicht unterstützt“, `spec/specification.md:1468` · „Jedes andere Format unter Angabe von Code und Bitzahl“ | ja — Probe P-3 | Diagnose nennt weniger als zugesagt |
| F-6 | INFO | Verbreitete Dateien mit ungenauem Kopf lehnt der Leser ab, jeweils mit Byteposition und nach ausdrücklicher Regel: ffmpeg über eine Pipe (Platzhalter für die Länge), Containergröße gleich Dateigröße, Datenrate null, Abschnitt ungerader Länge ohne Füllbyte vor data. Ob Nutzer diese Dateien erwarten, entscheidet der Planner. Für WAV von der Standardeingabe passt die Regel zum Dateiende nicht, weil die Länge dort fehlt. | LH-FA-26.a, Plan §6 | `spec/specification.md:1473` · „Container reicht über das Dateiende hinaus“ | ja — Probe P-2 | Regel ohne späteren Anwendungsfall |
| F-7 | INFO | Nennt die Kanalmaske bei zwei Kanälen mehr Positionen als Kanäle, etwa 0x7, heißen die Kanäle „1“ und „2“. Nach der Beschreibung von Microsoft entfallen überzählige obere Bits, dann wären es links und rechts. Diese Quelle ist hier aus dem Gedächtnis genannt und nicht nachgeschlagen. Auf Pegel wirkt es nicht. | LH-FA-26.a | `src/adapters/driven/medien/format.go:161` · „maske == 0 \|\| maske == maskeStereo“ | nein — gelesen | Randfall eines fremden Formats |

## Ergänzungen der Spezifikation

Der neue Abschnitt ist gegen LH-FA-01.a, LH-FA-26.a, LH-FA-27.a, LH-FA-31.a, SPEC-012, SPEC-026, SPEC-039, SPEC-044,
SPEC-050, SPEC-052, SPEC-064 und SPEC-110 gelesen. Uneinig ist er nur mit SPEC-064 (F-3). Kontrollfall 01 mit 4099
Bytes passt: Der Längenfehler steht im Kopf, deshalb startet kein Decoderlauf. Grenzen mit SPEC-011, Kanalnamen bei ein
und zwei Kanälen, Füllbyte und leerer Datenbereich stimmen mit den vorhandenen Stellen überein.

## Belege

Die Proben liefen in einer Kopie von `4dcc23f` über `make test`, dort auf das Paket begrenzt, und über `make wav-fuzz`.
Die Kopie ist gelöscht.

- **P-1, Samples gegen unabhängige Rechnung.** Je 5003 Frames mit zufälligen Codes und Randwerten, 96 kHz, Container von
  ffmpeg, Sollwerte in Python aus den Codes berechnet und einmal auf Float32 gerundet. PCM16 in Mono, PCM24 und Float32
  in Mono und Stereo, PCM32 in Stereo: alle sechs Dateien bitgleich, auch subnormale Werte und Werte über 1.
- **P-2, Varianten von Dateien.**

  | Datei | Ergebnis |
  |---|---|
  | ffmpeg mit `LIST`, `bext`, Spitzenwerten, `-rf64 auto` mit `JUNK`, ohne Zusätze | angenommen, alle Frames |
  | PCM24 mono 8 kHz, PCM24 mono mit ungerader Länge, Float32 mono 192 kHz, leer | angenommen |
  | RF64, 8 Bit, Float64, sechs Kanäle | abgelehnt mit Format |
  | Länge unbekannt (ffmpeg über Pipe), beide Längen null, Container gleich Dateigröße, Datenrate null, Füllbyte fehlt vor data, zwei Nullbytes am Containerende | abgelehnt mit Byteposition |
  | Kopf nennt 12 000 von 24 000 Frames | angenommen mit 12 000 (F-1) |
  | Datenlänge null, im Container 8, 800, 8000 oder 8176 Nullbytes | angenommen als leer (F-2) |
  | Datenlänge null, im Container 8184 Nullbytes oder ein Sinus | abgelehnt |
  | 1000 Frames, danach 4000 Nullbytes im Container | angenommen mit 1000 (F-2) |

- **P-3, Fehler.** Neun Kanäle: SPEC-011. Dieselbe Datei mit zu großem Container: SPEC-012. Fremdes Unterformat:
  Meldung ohne Bitzahl.
- **P-4, Verstöße im Leser.** 21 Änderungen einzeln, 15 rot. Grün sind die Reservierung nach der fmt-Länge, die feste
  Quellrate, der Pfad in zwei Lesefehlern, der Schluss ohne Füllbyte und ein nicht gemerkter Fehler bei einem nicht
  endlichen Wert. Der letzte ändert nichts, weil derselbe Block wieder scheitert. Rot sind unter anderem Kanalmaske,
  Bytefolge bei 24 Bit, beide Ratengrenzen, gültige Bits, Unterformat, Füllbyte, Zahl der Abschnitte, 4 GiB, Pipe ohne
  Gegenseite und nicht geschlossene Dateien.
- **P-5, Ressourcen.** Eine dünn belegte Datei mit 4 GiB und einem fmt-Abschnitt von 3 GiB wird mit 9 KiB Speicher
  abgelehnt. `make wav-fuzz` über 35 s, 1,5 Millionen Dateien, kein Absturz.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driven/medien` | geprüft, ohne weiteren Befund als F-1 bis F-5 und F-7: Skalierung, Kanalfolge, Blockgrenzen, Kürzung im Lesen, Freigabe, keine Überläufe bei Größen und Raten, Durchgang durch Abschnitte begrenzt. Importiert nur Modell und Driven Ports. Integercodes werden ohne Umweg über float64 genau einmal auf Float32 gerundet, das widerspricht ADR-Regel und Skalierung nicht. Der Kommentar zu `O_NONBLOCK` nennt die Kopplung an Pipes und keine verworfene Alternative |
| `src/adapters/driven/medien/testdata` | geprüft, ohne Befund: Herkunft genannt, Sollwerte aus einer Formel |
| `src/bootstrap/full` | geprüft, ohne Befund: Referenzdatei von Python, Vergleich mit direkter Übergabe, kein Produktcode geändert |
| `src/hexagon` | gelesen, nicht geändert: Der Port passt zum Leser, Fehlerarten wie verlangt |
| `repo.mk`, `harness/README.md` | geprüft, ohne Befund: Target ohne Gate-Rolle im Index, Aussage zu `make test` trifft zu |
| `spec/specification.md` | geprüft, ohne weiteren Befund als F-1, F-3 und F-6: keine `ARC-*`-Kennung, Historie ergänzt |
| `docs/plan/planning` | geprüft, ohne Befund: reine Verschiebungen als eigene Commits, Zustandsfelder ohne Chronik |

**Nicht geprüft:** `make gates` (laut Auftrag auf `4dcc23f` grün, nicht wiederholt), arm64, vollständiges Lesen einer
Datei mit mehreren GiB, echte Lesefehler eines Datenträgers, Netzlaufwerke, Dateien aus anderen Programmen als ffmpeg
und Python, Erfüllung der DoD. Die während des Laufs geänderte, nicht eingecheckte Roadmap gehört
nicht zum Gegenstand.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 4 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Unvollständige Eingabe gilt als vollständig · Zwei Stellen der Spezifikation uneinig
über Inhalt · Test hält neue Zusage nur zum Teil · Diagnose nennt weniger als zugesagt · Regel ohne späteren
Anwendungsfall · Randfall eines fremden Formats

„Zwei Stellen der Spezifikation uneinig über Inhalt“, „Test hält neue Zusage nur zum Teil“ und „Regel ohne späteren
Anwendungsfall“ traten schon im Review zu `slice-pegel-lesebetrieb` auf. F-3 gehört zu
`BEO-GES/spezifikation-ergaenzung-widerspricht-bestand`, F-4 zu `BEO-GES/pruefung-laesst-umwege-offen`.

## Verdikt

**Merge-blockierend:** ja, wegen F-1. Falsch skalierte oder vertauschte Samples, ein Absturz oder eine Reservierung nach
Angaben der Datei fanden sich nicht.

**Übergabe:** Findings gehen an den Implementer, F-1, F-3 und F-6 zusätzlich als offene Fragen zur Spezifikation an den
Planner. Die Finding-Klassen gehen in die Slice-Closure §7. Der Report ersetzt keine Verifikation gegen die DoD.
