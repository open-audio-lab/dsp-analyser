# Review-Report: spec-befunde-34e7ac6 — 2026-12-28

**Review-Art:** Design — Spezifikation gegen Lastenheft, UI-Dokumentation gegen Prototyp und Nutzervorgabe.

**Gegenstand:** `c62b670..34e7ac6` · zwei Commits auf `spec-befunde-beheben`, ohne Slice

**Skill:** `.harness/skills/reviewer.md` @ `34e7ac6` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-28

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

- Nutzerauftrag statt Slice-Plan: Q-1 bis Q-10 beheben, P-12 bleibt beim Auftraggeber offen
- Vorgabe zu `docs/ui/funktionsabgleich.md`: beschreibend, ohne Verweise auf Spezifikation oder Lastenheft, ohne
  Chronik und Planung
- Report `2026-12-28-spec-befunde-c62b670` mit den Befunden Q-1 bis Q-10
- `spec/lastenheft.md` — LH-FA-05, 37, 38, 78 bis 83, 87, 112, 123 und LH-QA-02, 11, 13, 18, 27, 51, 54, 62, 66
- `AGENTS.md` (Hard Rules)
- keine ADR vorhanden

---

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

Die Kennung R trennt diese Befunde von den Reihen F, N, P und Q.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| R-1 | HIGH | Ein abgeschnittener Nachhall gilt weiter als `valid`, sobald nach dem Schnitt ein leiser Rest folgt. Die Regel zu K wirkt nur bei exakten Nullen. S beruht auf der bandgefilterten Antwort u, deren Ausklang auch über aufgefüllte Nullen läuft. 40 von 40 nach 12 bis 30 dB geschnittenen Antworten mit Nullen am Ende erhalten im Oktavband `valid`, RT60 liegt 12 bis 55 % zu tief (Median 28 %). Breitbandig genügt Dither mit 16 Bit nach dem Schnitt, bei 20 dB sind es −30 %. Rest von Q-2. | LH-FA-112 Boundary, LH-QA-62 | `spec/specification.md` · „Vorher rückt $K$ hinter den“ | nein — Rechnung | Vorgeschriebenes Verfahren verfehlt Abnahmegrenze |
| R-2 | MEDIUM | Die neue zweite Einsatzbedingung bezieht sich auf den Median aller Beats und streicht leise Abschnitte als Pause. Liegt höchstens die Hälfte der Beats 26 dB unter dem Rest, entfallen sie alle. F1 fällt bei 30, 40 und 50 % leisem Anteil auf 0,82, 0,75 und 0,67, der Pfad selbst erreicht 1,00. Bis 20 dB bleibt F1 bei 1,00. Durch die Änderung neu, denn die erste Bedingung allein erhält diese Beats. MEDIUM, weil nur Folgen mit großem Pegelsprung betroffen sind. | LH-FA-123, LH-QA-66 | `spec/specification.md` · „es erreicht 10 % des Medians dieser“ gegen „Der örtliche Bezug hält leise Abschnitte neben lauten auswertbar“ | nein — Rechnung | Regel und Verfahren widersprechen sich |
| R-3 | MEDIUM | Der Zuschlag von 10 dB hält die Gerade nicht vom Rauschboden fern. Bei konstantem Rauschen ist G gerade der Pegel der gesamten Rauschenergie, die Gerade bis G läuft also in den flachen Teil. Bei einer Messlänge von 3 · RT60 und Rauschen 50 oder 45 dB unter dem Anfang liegt RT60 16 oder 23 % zu hoch, erlaubt sind 15 %. `valid` überschreitet die Grenze erst bei sehr langen Messungen (24 % bei 9 · RT60). Die Änderung strich zugleich die Bedingung, dass die Grenzpegel vor dem Rauschboden liegen. MEDIUM, weil die großen Fehler meist den Status `extrapolated` tragen, den das Lastenheft zulässt. | LH-FA-112, LH-QA-62 | `spec/specification.md` · „hält die Auswertung vom Schnitt und vom Rauschboden fern“ | nein — Rechnung | Regel und Verfahren widersprechen sich |
| R-4 | MEDIUM | Für schmalbandiges Rauschen verweist der Text auf eine Prüfung der Frequenzstabilität nach SPEC-061. Dort steht dazu weder Regel noch Toleranz, auch LH-FA-05.a nennt keine Schwelle. Die Fensterregel allein bestätigt bei Rauschen um 200 Hz mit Güte 10 in 5 von 10 Fenstern Töne, mit Güte 5 in 1 von 10. | LH-FA-05 Negative, LH-QA-02 | `spec/specification.md` · „Ohne stabile Frequenz im Zeitverlauf nach SPEC-061 bleibt es unsicher“ | nein — Textvergleich und Rechnung | Verweis ohne Regel |
| R-5 | LOW | Bei fünf gleich starken, isolierten Tönen erreichen mehrere Vierermengen denselben Score. Die neue Regel bestätigt vier davon ohne Gleichstandsregel. Kontrollfall 05 lässt bei fünf gleich zuverlässigen Kandidaten die mehrdeutige vierte Position unbestimmt. LOW, weil der Kontrollfall zusätzlich konkurrierende Energie voraussetzt und fünf Töne über den Pflichtumfang gehen. | LH-FA-05 | `spec/specification.md` · „bleiben die vier Töne der“ gegen „Position bleibt unbestimmt“ | nein | Tie-Break nicht dokumentiert |
| R-6 | LOW | Die Filtersuche darf alle 256 Auswertungen verbrauchen. Die anschließende Gegenprobe zur Identifizierbarkeit verschiebt jeden Parameter und zählt nach LH-QA-27 mit, hat aber keinen reservierten Anteil. Im Korpus verbrauchen bis −50 dB Rauschen unter 1 % der Fälle mindestens 254 Auswertungen, bei −40 dB 3 %. | LH-QA-27 | `spec/specification.md` · „Reicht das Restbudget für keinen weiteren Schritt“ | nein — Zählung | Budget nicht reserviert |
| R-7 | LOW | Bei der Reihe aus Hoch- und Tiefpass begrenzt der Text nur die Mitte auf 20 Hz bis 20 kHz. Die Startform mit sieben Oktaven legt die obere Grenze ab 2,1 kHz Mitte über Nyquist, wo die Vorverzerrung nicht definiert ist. In der Nachrechnung blieb das ohne Einfluss auf das Ergebnis. | LH-FA-87 | `spec/specification.md` · „ist die Eckfrequenz die geometrische Mitte beider“ | nein | Randfall nicht definiert |
| R-8 | INFO | Zwei Tiefpässe erster Ordnung mit verschiedenen Grenzen stehen nicht in der Liste. 34 von 40 erhalten eine falsche Ordnung ohne Vorbehalt zum Typ. Andere Kaskaden bleiben fast immer unbestimmt. Der Text benennt dieses Verhalten. LH-QA-51 bleibt erreichbar, solange Filter außerhalb der Liste höchstens rund 14 % des Korpus stellen. | LH-QA-51, LH-FA-83 | `spec/specification.md` · „Darunter erscheint er als der“ | nein — Rechnung | Ergebnis hängt am Korpus |
| R-9 | INFO | Über dem genannten Grundpegel von 1 % entstehen wieder Beats in der Pause, im Mittel 3,6 bei 2 % und 5,3 bei 3 %. F1 bleibt dabei in 35 von 37 Läufen ab 0,85, zwei Läufe verwirft die Rasterprüfung ganz. | LH-FA-123 | `spec/specification.md` · „einem Grundpegel bis 1 % der Pulsstärke“ | nein — Rechnung | Ergebnis hängt am Korpus |
| R-10 | INFO | Die Tonalitätsgrenze verwirft das ganze Fenster, auch wenn nur ein Ton schlecht erklärt ist. Das trifft vor allem vier Töne in tiefer, enger Lage und Töne mit starkem Oberton über 2093 Hz. Der Verlust an F1 beträgt ohne Formanttöne und bis 15 dB Rauschabstand höchstens 0,007, mit Formanttönen 0,005 bis 0,03. In zwei der drei gemischten Korpora mit Formanttönen blieb F1 über 0,90. | LH-FA-05 | `spec/specification.md` · „Andernfalls bleibt das Fenster tonlos“ | nein — Rechnung | Prüfregel verwirft gültigen Fall |
| R-11 | INFO | LH-FA-38.a verlangt nach jedem erfolglosen Durchgang die halbierte Schrittweite und versteht einen Schritt als Durchgang nach LH-FA-37.a. Der Filterfit erhöht stattdessen die Dämpfung und zählt einen Gauß-Newton-Schritt. Die Grenzen 32, 3 und 256 hält er ein, die Ausnahme vom allgemeinen Text ist nicht benannt. | LH-FA-38 | `spec/specification.md` · „ist ein bewerteter Schritt nach LH-FA-38“ gegen „Nach jedem erfolglosen Durchgang halbiert die Suche die Schrittweite“ | nein | Abweichung nicht benannt |
| R-12 | INFO | Bei „Suche beenden“ nennt der Abgleich berechnete Stoppregeln. Der Prototyp wiederholt dort nur Schrittbudget und Toleranz aus den Eingaben. | Maintainability | `docs/ui/funktionsabgleich.md` · „Berechnet: Stoppregeln.“ | nein — Vergleich mit `renderRecord` | Beschreibung ungenau |

## Status der Befunde Q-1 bis Q-10

| Nummer | Status | Grundlage |
|---|---|---|
| Q-1 | behoben | Weißes, rosa und braunes Rauschen ergibt in 60 von 60 Fenstern keinen Ton. Schmalbandiges Rauschen siehe R-4 |
| Q-2 | teilweise | Behoben, wenn die Messung am Schnitt endet. Mit leisem Rest danach siehe R-1 |
| Q-3 | behoben | 79 Startauswertungen bestätigt, höchstens 256 insgesamt, im Mittel rund 180. Rest in R-6 |
| Q-4 | behoben | Im genannten Bereich bis 1 % Grundpegel. 21 von 21 Rauschläufen bleiben offen. Die Pausenregel erzeugt R-2 |
| Q-5 | behoben | Hochpass mit Tiefpass und zwei gleiche Stufen mit Güte sind erfasst, das Manifest ist von der Liste unabhängig. Hinweis in R-8 |
| Q-6 | behoben | Erst das Überschreiten von 4 GiB beendet den Lauf |
| Q-7 | behoben | Die Oktave erscheint als unsichere Alternative |
| Q-8 | unverändert | Hinweis zu Sonderkorpora ohne erwartete Aktion, nicht erneut gerechnet |
| Q-9 | behoben | Alternativen umfassen jetzt ein Viertel bis zum Vierfachen des Tempos |
| Q-10 | behoben | Alle zwölf Aufgaben nennen den Hilfswert, siehe R-12 |

P-12 bleibt offen beim Auftraggeber und ist hier nicht gezählt.

## Nachgerechnete Werte

| Gegenstand | Ergebnis |
|---|---|
| Tonproben im Text | 0,01361, 0,02722 und 0,03923 bestätigt, fünf isolierte Sinustöne 0,25 und 0,07 aus der Formel |
| Tonkorpora aus Audio | Hann-Fenster 100 ms, 1 bis 4 Töne, Halbtonraster E2 bis C7, Pegelabstand bis 12 dB, Strahlsuche statt aller Teilmengen. Sinus 0,975, Sägezahn 0,958, ungerade Teiltöne 0,963, Instrumentmodell 0,954, gemischt 0,959, mit 20 dB Rauschabstand 0,962 |
| Tonkorpora mit Formanttönen | Gemischt 0,917, 0,915 und in einem kleineren Lauf 0,897 (182 Fenster), ohne Grenze 0,922, 0,924 und 0,923. Nur Formanttöne 0,753, ohne Grenze 0,783. Das eigene Formantmodell schwächt den Grundton stark, der Rückstand ist überwiegend Altbestand |
| Filterkorpus in der Liste | 25 Einträge, 40 Hz bis 14 kHz, Güte 0,5 bis 20, Rückführung bis 0,95. Ohne Rauschen 1468 von 1475, bei −60 dB 1339 von 1350, bei −50 dB 1419 von 1425, bei −40 dB 1077 von 1300 (83 %) |
| Filter mit halbem Budget | 128 Auswertungen ergeben 2238 von 2275. Zwei getrennte Kanäle passen damit in einen Auftrag |
| Schnittprobe | −12,3, −28,2 und −36,7 dB bestätigt. Ohne Rest nach dem Schnitt liegt RT60 höchstens 1,2 % daneben, EDT höchstens 7 % |
| Pulskorpus | 146 Folgen zu 20 s, 40 bis 240 BPM, Hälfte mit Tempowechsel, Unterteilung bis 40 %, Grundpegel 0 bis 3 %. 146 mit F1 ab 0,85 und richtigem Tempo bei mindestens 80 % der Beats |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `spec/specification.md` · Budget gegen LH-FA-37.a, LH-FA-38.a, SPEC-066, SPEC-009, LH-QA-18, LH-QA-54 | geprüft, ohne Befund außer R-6 und R-11 |
| `spec/specification.md` · Nachhallstatus gegen SPEC-003, SPEC-049, Kontrollfälle 20 und 112, LH-FA-157.a | geprüft, untereinander widerspruchsfrei |
| `spec/specification.md` · SPEC-106 bis SPEC-108 gegen Fließtext | geprüft, genannte Werte stimmen überein |
| `spec/specification.md` · ARC-Kennungen | geprüft, ohne Befund |
| `spec/specification.md`, `docs/ui/` · Tabellen und Zeilenumbrüche | Spaltenzahl und Zeilenende geprüft, ohne Befund |
| `docs/ui/funktionsabgleich.md` gegen `docs/ui/prototyp.html` | geänderte Zeilen gegen `renderRecord` geprüft, ohne Befund außer R-12 |
| `docs/ui/` · Vorgabe des Nutzers | keine Verweise auf Spezifikation oder Lastenheft, keine Chronik, keine Planung |
| `docs/reviews/` · eingecheckter Vorbericht | als Eingang gelesen, nicht erneut bewertet |
| Prototyp im Browser | nicht bedient, nur Quelltext gelesen |
| `make gates` | nicht ausgeführt, der Lauf schreibt den Gate-Nachweis |
| Reale Aufnahmen, Einsatzstärke aus Audio, Laufzeit und Speicher | nicht geprüft |
| Laufzeitschätzung und die 30 schmalbandigen Fälle zu LH-QA-51, Resonanzen und DRR | nicht geprüft |
| Unveränderte Abschnitte der Spezifikation | nicht erneut vollständig geprüft |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 1 |
| MEDIUM | 3 |
| LOW | 3 |
| INFO | 5 |

**Finding-Klassen dieses Laufs:** Vorgeschriebenes Verfahren verfehlt Abnahmegrenze ·
Regel und Verfahren widersprechen sich · Verweis ohne Regel · Tie-Break nicht dokumentiert ·
Budget nicht reserviert · Randfall nicht definiert · Ergebnis hängt am Korpus ·
Prüfregel verwirft gültigen Fall · Abweichung nicht benannt · Beschreibung ungenau

## Verdikt

**Merge-blockierend:** ja — R-1 gibt für einen zu kurzen Nachhall einen falschen Wert als gültig aus, das Lastenheft
verlangt dort unbestimmt oder eine Kennzeichnung. R-2 ist durch die Änderung neu, R-3 und R-4 lassen Regeln falsch
begründet oder unvollständig. Tonkorpora ohne Formanttöne, Filterliste und Pulskorpus erreichen ihre Abnahmegrenzen.

**Übergabe:** Findings gehen an den Implementer (Rückkante
Review → Plan bei Plan-Defekt); die **Finding-Klassen** gehen zusätzlich
in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst
ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell,
dieses Verdikt) — er wird über Läufe hinweg nicht wieder gelesen, und
muss es nicht. Der Report ersetzt keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat
(Modul 11; anderes Prüf-Artefakt, anderer Eingabe-Kontext).
