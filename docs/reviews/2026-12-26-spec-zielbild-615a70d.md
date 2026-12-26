# Review-Report: spec-zielbild-615a70d — 2026-12-26

**Review-Art:** Design — fachliche Gegenprüfung im Erstellerkontext. Unabhängiger Rollenwechsel ausstehend.

**Gegenstand:** `b130e2a..615a70d` und ergänzende Diagramme im Arbeitsbaum

**Skill:** `.harness/skills/reviewer.md` @ `615a70d` ·
**Modell:** Codex · **Datum:** 2026-12-26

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

**Eingangs-Kontext**

- `spec/lastenheft.md` mit LH-FA-01 bis LH-FA-155 und zugehörigen Qualitätsanforderungen
- `spec/specification.md`, `spec/architecture.md`, `AGENTS.md` und `harness/conventions.md`
- Designprüfung des Zielbilds ohne aktive ADR oder Slice-Plan

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | HIGH | Der Float32-Pfad verliert beim unveränderten PCM32-Rundlauf 64 LSB bei erlaubtem Fehler von 1 LSB. Ein verlustfreier Nebenpfad ist offen. | LH-FA-26, LH-FA-27, LH-FA-31, LH-QA-10 | `spec/specification.md:1604` · „Ein gleich langer Float32-Puffer je Kanal“ | nein — manuell A | Präzisionsverlust |
| F-2 | HIGH | Die Zuordnung nach endlichen Werten kann die perfekte Trennung ausschließen und die vertauschte bewerten. | LH-FA-14, LH-FA-140, LH-QA-09 | `spec/specification.md:222` · „maximaler summierter endlicher SI-SDR“ | nein — manuell B | Sonderfall der Optimierung |
| F-3 | MEDIUM | Bei Stille auf einem Kanal ergibt die normierte Korrelation 0/0. Der Ausgabestatus für diesen Lag fehlt. | LH-FA-92, LH-FA-29 | `spec/specification.md:1007` · „teilt durch das Produkt ihrer Normen“ | nein — manuell C | Nullnorm |
| F-4 | MEDIUM | Paarweise Toleranzvergleiche können bei der Sortierung einen Zyklus erzeugen. Die Bildung eindeutiger Gruppen ist offen. | LH-FA-47, LH-FA-51, LH-QA-26 | `spec/specification.md:579` · „Bei Gleichwertigkeit gemäß LH-QA-26 ordnet die kanonische Kennung die Ausgabe.“ | nein — manuell D | Nichttransitive Rangfolge |
| F-5 | MEDIUM | Bandzahl, Grenzen und Normierung der Mel-Filter bleiben offen. Unabhängige Berechnungen können die Abnahmetoleranz überschreiten. | LH-FA-136, LH-QA-70 | `spec/specification.md:1395` · „Die Mel-Distanz verwendet Dreiecksgewichte“ | nein — manuell E | Unbestimmtes Messverfahren |

## Gegenbeispiele

- **A** PCM32 ohne Dither. 1 073 741 888 geteilt durch 2³¹ ergibt 0,5000000298023224.
  Float32 rundet zur geraden Mantisse auf 0,5. Rückskalierung ergibt 1 073 741 824.
- **B** Referenzen a = (1, −1, 0, 0) und b = (1, 0, −1, 0), Ausgaben a und b.
  Die direkte Zuordnung erhält zweimal den Sonderstatus perfekt. Über Kreuz beträgt der Projektionsfaktor
  jeweils ½, das Energieverhältnis 0,5/1,5 und der endliche SI-SDR jeweils −4,77 dB.
- **C** Bei Lag 0 liefern (0, 0) und (1, 0) das Skalarprodukt 0 und das Normprodukt 0.
- **D** Z = 0,01000, Y = 0,01009 und X = 0,01018. Je zwei Nachbarn liegen innerhalb von 1 %,
  die äußeren Werte außerhalb. Aufsteigende Kennungen bei Gleichwertigkeit und sonst kleinere Kosten
  ergeben Y vor Z, X vor Y und Z vor X.
- **E** Ein mittleres Bin mit Leistung 1 gegen Stille liefert für das Band mit Gewichten (½, 1, ½)
  den Wert 1, bei Normierung auf Summe eins den Wert ½. Beide Filter sind dreieckig.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Rückverfolgbarkeit | Alle 155 funktionalen Kennungen sind vertreten. Die fachliche Detailprüfung erfolgte stichprobenartig. |
| Architektur | Die Abläufe einschließlich LH-FA-38 sind im Arbeitsbaum grafisch beschrieben. Bei der Sichtung ergab sich kein zusätzlicher blockierender Diagrammbefund. |

## Zusammenfassung

2 HIGH, 3 MEDIUM, 0 LOW, 0 INFO.

Das Lastenheft umfasst 4.388 Zeilen und 29.164 Wörter, die Spezifikation 1.992 Zeilen und 16.436 Wörter.
Für die weitere Ausarbeitung ist je Kennung zu prüfen, ob Eingaben, Berechnung, Zustandswechsel,
Grenzfälle, Fehlerausgaben und erwartete Ergebnisse unabhängig implementierbar und prüfbar sind.
Die Beispiele A bis E belegen fachliche Lücken. Eine vollständige Tiefenprüfung aller 155 Verträge steht aus.

**Finding-Klassen dieses Laufs:** Präzisionsverlust, Sonderfall der Optimierung, Nullnorm,
Nichttransitive Rangfolge, Unbestimmtes Messverfahren.

## Verdikt

**Merge-blockierend:** ja — F-1 und F-2 betreffen unmittelbar die Abnahme, F-3 bis F-5 die Reproduzierbarkeit.

**Übergabe:** Implementer zur fachlichen Klärung und Ergänzung der Verträge.
Unabhängiges Review und Verifikation stehen aus.
