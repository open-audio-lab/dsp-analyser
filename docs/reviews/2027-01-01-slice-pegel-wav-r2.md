# Review-Report: slice-pegel-wav, zweiter Lauf — 2027-01-01

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** Korrekturen in `6c4892f`, Diff `4dcc23f..6c4892f` für `src` und `spec`. Vorgänger sind der
[erste Review](2027-01-01-slice-pegel-wav.md) (F-1 bis F-7) und die
[Verifikation](2027-01-01-slice-pegel-wav-verifikation.md) (V-1 bis V-5)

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

- Slice-Plan `slice-pegel-wav` und die beiden oben genannten Reports
- Vorgabe aus dem Auftrag: Nennen Container und data-Abschnitt beide 0xFFFFFFFF, reicht data bis zum Dateiende
- [LH-FA-01](../../spec/lastenheft.md#lh-fa-01--audiodateien-analysieren),
  [LH-FA-26](../../spec/lastenheft.md#lh-fa-26--audio-dateiformate), dazu LH-FA-01.a und LH-FA-26.a der Spezifikation
- [SPEC-026](../../spec/specification.md#spec-026--betriebsgrenzen),
  [SPEC-064](../../spec/specification.md#spec-064--schutzprüfung-vor-verarbeitung-nach-lh-qa-13)
- `AGENTS.md` §3, vor allem §3.7 und §3.8
- Beobachtungen `BEO-GES/spezifikation-ergaenzung-widerspricht-bestand` und `BEO-GES/pruefung-laesst-umwege-offen`

---

## Stand der früheren Befunde

| Befund | Stand | Beleg |
|---|---|---|
| F-1 | behoben | Nach dem Container sind nur noch `ID3`, `TAG` und `APETAGEX` zulässig. Die Probe mit 12 000 von 24 000 Frames wird abgelehnt (P-1), ebenso 400 000 zufällige veraltete Köpfe (P-2) |
| F-2, V-4 | behoben | Nullbytes sind keine Kennung mehr, Stille nach leerem oder verkürztem data-Abschnitt wird abgelehnt |
| F-3 | behoben | Die Größen zählen nach dem Format. Neun Kanäle ergeben auch bei zu großem Container SPEC-011, ein Test hält das. Die Länge eines Abschnitts bis einschließlich fmt prüft der Leser weiter vorher, anders ist das Format nicht erreichbar |
| F-4, V-1 | behoben | Reservierung nach der fmt-Länge, feste Quellrate, Pfad im Fehler und Schluss mit ungezähltem Füllbyte färben `make test` rot (P-3). Der Fall mit acht Kanälen ist ergänzt |
| F-5, V-2 | behoben | Die Meldung nennt Code, Bitzahl und Unterformat |
| F-6 | behoben | ffmpeg über eine Pipe wird gelesen. Die übrigen Varianten bleiben nach ausdrücklicher Regel abgelehnt, siehe N-4. WAV von der Standardeingabe steht in der Roadmap |
| F-7 | behoben | Maske 0x7 ergibt links und rechts |
| V-3 | behoben | „vorzeitiges Dateiende“ statt „EOF“, ein Test hält das |
| V-5 | teilweise | Restbytes und Inhalt über den Container stehen in der Regel. Extensible mit zu wenigen Feldern lehnt der Leser weiter ab, die Regel nennt es nicht. Hinweis ohne erwartete Aktion |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | MEDIUM | Mit dem Platzhalter zählt alles bis zum Dateiende als Samples, auch ein Anhang oder ein weiterer Abschnitt. Fall: Eine Datei aus `ffmpeg … pipe:1` erhält nachträglich ein ID3v1-Feld mit 128 Bytes. Der Leser meldet 24 032 statt 24 000 Frames, der Peak steigt von 0,088 auf 0,909 FS, also um gut 20 dB, und der Lauf gilt als vollständig. Bei einem Abschnitt `LIST` am Ende sind es drei Frames und 0,612 FS. Dieselben Anhänge erkennt der Leser bei bekannter Länge. Die Spezifikation nennt als Folge des Platzhalters nur ein unerkanntes vorzeitiges Ende, nicht fremde Bytes als Samples. Der Code folgt der Regel. ffmpeg selbst schreibt in die Pipe nichts hinter die Samples, auch nicht mit `-write_peak on`. | LH-FA-26.a, [LH-FA-01](../../spec/lastenheft.md#lh-fa-01--audiodateien-analysieren) | `spec/specification.md:1478` · „reicht der data-Abschnitt bis zum Dateiende“, `src/adapters/driven/medien/container.go:142` · „d.offen && kennung == "data" && laenge == platzhalter“ | ja — Probe P-1 | Fremde Bytes gelten als Samples |
| N-2 | LOW | SPEC-064 lässt eine Längenangabe n nur bei n ≤ L − a zu, LH-FA-01.a prüft die deklarierte Datenlänge zuerst gegen die verfügbaren Bytes. Der Platzhalter verletzt beides und wird angenommen. Die Ausnahme steht nur in LH-FA-26.a. Wer SPEC-064 umsetzt oder prüft, lehnt Dateien aus einer Pipe ab. | [SPEC-064](../../spec/specification.md#spec-064--schutzprüfung-vor-verarbeitung-nach-lh-qa-13), LH-FA-01.a | `spec/specification.md:10901` · „Eine Länge n ist nur bei“, `spec/specification.md:152` · „zuerst die deklarierte Datenlänge“ | ja — `TestZulaessigeContainer`, Fall „Länge unbekannt“ | Zwei Stellen der Spezifikation uneinig über Inhalt |
| N-3 | LOW | Zwei neue Zusagen hält kein Test ganz, der Code ist richtig. (a) Kennungen mit Steuerzeichen von 0x01 bis 0x1F: Geprüft sind nur Null, DEL und ein Umlaut. (b) Der Anhang beginnt mit der Kennung: `make test` bleibt grün, wenn sie irgendwo in den ersten acht Bytes stehen darf oder `APE` für `APETAGEX` genügt. Dann gälten wieder mehr Dateien mit veraltetem Kopf als vollständig. | `AGENTS.md` §3.8, LH-FA-26.a | `src/adapters/driven/medien/container.go:135` · „r < ' '“, `src/adapters/driven/medien/container.go:222` · „strings.HasPrefix(string(anfang), kennung)“ | ja — Probe P-3 | Test hält neue Zusage nur zum Teil |
| N-4 | INFO | Abgelehnt werden jetzt auch vollständige Dateien mit einem einzelnen Nullbyte oder mit auf 2048 Bytes aufgefüllter Länge hinter dem Container. Vorher waren sie zulässig. Ebenfalls abgelehnt bleiben andere Platzhalter wie 0x7FFFFFFF oder 0x7FFFF000. Die Regel sagt das ausdrücklich, für das zweite Risiko aus §6 des Plans zählt es mit. | LH-FA-26.a, Plan §6 | `spec/specification.md:1475` · „Alles andere, weil eine nicht abgeschlossene Aufnahme“ | ja — Probe P-1 | Zulässige Variante abgelehnt |
| N-5 | INFO | Der Platzhalter entsteht nicht nur in einer Pipe. ffmpeg schreibt ihn auch in eine gewöhnliche Datei und ersetzt ihn erst am Ende. Eine abgebrochene Aufnahme trägt deshalb beide Platzhalter und gilt bei ganzen Frames als vollständig. Das ist der dokumentierte Fall, die Regel nennt als Ursache aber nur die Pipe. In der Probe fiel der Abbruch durch zwei verwaiste Bytes auf. | LH-FA-26.a | `spec/specification.md:1477` · „Schreibt ein Programm in eine Pipe“ | ja — Probe P-1 | Regel nennt Ursache unvollständig |

## Unvollständige Aufnahmen

Außer beim Platzhalter in beiden Feldern fand sich kein Fall, in dem eine verkürzte oder unfertige Aufnahme still als
vollständig gilt. Übrig bleibt, was am Inhalt nicht erkennbar ist: ein Kopf, der zum Zeitpunkt des Abbruchs genau zur
Dateigröße passt, und ein Verlust von Samples vor dem Schreiben. Zufällig können Samples auch mit den Zeichen eines
Anhangs beginnen.

## Belege

Die Proben liefen in einer Kopie von `6c4892f` über `make test`, dort auf das Paket begrenzt, und über `make wav-fuzz`.
Die Kopie ist gelöscht.

- **P-1, Dateien.** Stereo mit 48 kHz, 24 000 Frames und Peak 0,088 FS, soweit nicht anders genannt.

  | Datei | Ergebnis |
  |---|---|
  | ffmpeg über Pipe: PCM16, mit `bext`, mit Spitzenwerten, `-rf64 auto` | angenommen, gleiche Frames und gleicher Pegel wie die Datei mit bekannter Länge |
  | ffmpeg über Pipe: PCM24 mono mit 1001 Frames, null Frames | angenommen mit 1001 und 0 |
  | Pipe, danach ID3v1 | angenommen mit 24 032 Frames, Peak 0,909 (N-1) |
  | Pipe, danach `LIST` | angenommen mit 24 003 Frames, Peak 0,612 (N-1) |
  | Pipe, nach der Hälfte abgeschnitten | angenommen mit 12 000, dokumentierter Fall |
  | ffmpeg schreibt in eine Datei und wird beendet | beide Platzhalter, abgelehnt wegen zwei verwaister Bytes (N-5) |
  | Bekannte Länge, danach ID3v1 | angenommen mit 24 000 |
  | Beide Längen veraltet, nur data veraltet, Container offen und data veraltet oder null, beide null | abgelehnt |
  | Platzhalter nur in data, 0x7FFFFFFF, 0x7FFFF000 | abgelehnt |
  | Ein oder 2048 Nullbytes nach dem Container | abgelehnt (N-4) |
  | Platzhalter bei genau 4 GiB und einem Byte mehr | angenommen, darüber SPEC-011 |

- **P-2, veraltete Köpfe.** 400 000 Dateien in Mono mit 16 Bit, Stille, Rauschen in vier Pegeln, fünf Arten falscher
  Größen außer dem Platzhalter in beiden Feldern: keine angenommen.
- **P-3, Verstöße.** 19 Änderungen einzeln, 15 rot. Grün sind die drei Fälle aus N-3 und die Prüfung, ob der Container
  vor dem fmt-Abschnitt endet. Dort wird die Datei auch ohne sie abgelehnt, nur mit anderer Meldung.
- **P-4, Fuzz.** `make wav-fuzz` über 30 s, 1,3 Millionen Dateien, kein Absturz.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driven/medien` | geprüft, ohne weiteren Befund als N-1 und N-3: Platzhalter nur gemeinsam wirksam, Füllbyte, Reihenfolge, Grenze von 4 GiB und Speicherbedarf |
| `src/adapters/driven/medien/testdata` | geprüft, ohne Befund: neue Datei mit Herkunft, beide Größen 0xFFFFFFFF laut Beschreibung, Samples im Test verglichen |
| `spec/specification.md` | geprüft, ohne weiteren Befund als N-1, N-2, N-4 und N-5. SPEC-026 passt: Beim Öffnen ist die Dateigröße auch mit Platzhalter bekannt, deshalb SPEC-011 statt SPEC-014. Keine `ARC-*`-Kennung in der Änderung |
| Kommentare nach `AGENTS.md` §3.7 | geprüft, ohne Befund |

**Nicht geprüft:** `make gates` (laut Auftrag auf `6c4892f` grün, nicht wiederholt), arm64, WAV von der Standardeingabe,
Dateien aus Aufnahmegeräten und anderen Programmen als ffmpeg, vollständiges Lesen mehrerer GiB, Erfüllung der DoD.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 2 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Fremde Bytes gelten als Samples · Zwei Stellen der Spezifikation uneinig über Inhalt ·
Test hält neue Zusage nur zum Teil · Zulässige Variante abgelehnt · Regel nennt Ursache unvollständig

N-2 gehört wie F-3 zu `BEO-GES/spezifikation-ergaenzung-widerspricht-bestand`, N-3 zu
`BEO-GES/pruefung-laesst-umwege-offen`.

## Verdikt

**Merge-blockierend:** ja, wegen N-1. Die früheren Befunde sind bis auf einen Hinweis aus V-5 behoben.

**Übergabe:** Findings gehen an den Implementer, N-1, N-2 und N-5 zusätzlich als offene Fragen zur Spezifikation an den
Planner, weil der Platzhalter eine Vorgabe aus dem Auftrag ist. Die Finding-Klassen gehen in die Slice-Closure §7. Der
Report ersetzt keine Verifikation gegen die DoD.
