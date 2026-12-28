# Review-Report: spec-befunde-0f9bcb1 — 2026-12-28

**Review-Art:** Design — Spezifikation gegen Lastenheft.

**Gegenstand:** `e90677f..0f9bcb1` · zwei Commits auf `spec-befunde-beheben`, ohne Slice

**Skill:** `.harness/skills/reviewer.md` @ `0f9bcb1` ·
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

- Nutzerauftrag statt Slice-Plan: S-1 bis S-7 beheben, EDT mit Mittelung, Streuungsprüfung und Sollwert ergänzen
- S-8 und R-10 bleiben Hinweise, P-12 bleibt beim Auftraggeber offen
- Report `2026-12-28-spec-befunde-e90677f` mit den Befunden S-1 bis S-8
- `spec/lastenheft.md` — LH-FA-05, 112, 123, 157 und LH-QA-02, 11, 62, 66, 76
- `AGENTS.md` (Hard Rules)
- keine ADR und kein offener Slice vorhanden

---

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

Die Kennung T trennt diese Befunde von den Reihen F, N, P, Q, R und S. Alle Befunde stammen aus den geänderten
Regeln. Altbestand ist nicht darunter.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| T-1 | MEDIUM | Belegt eine Pause mindestens die Hälfte der Beats, ist der Median der Maxima selbst der Grundpegel. Jeder Beat der Pause übersteigt dann dessen Hälfte und gilt als Einsatz. Bei 1 % konstantem Grundpegel bleiben in 5 s Puls, 12 s Pause, 5 s Puls 21 Beats in der Pause, F1 fällt von 1,00 auf 0,66. Auch die Textprobe mit 4 s Pause scheitert, wenn davor und danach je 1,5 s Puls stehen (8 Beats, F1 0,60). Digitale Stille ist nicht betroffen. MEDIUM, weil nur Abschnitte mit so langem Pausenanteil verfehlen. | LH-FA-123, LH-QA-66 | `spec/specification.md` · „Unabhängig davon genügt mehr als die Hälfte des Medians“ gegen „entstehen keine Beats in der Pause“ | nein — Rechnung | Regel und Verfahren widersprechen sich |
| T-2 | MEDIUM | Schritt 2 übersieht einen Schnitt, wenn der Rest höchstens 20 dB unter dem Pegel am Schnitt liegt. Schritt 3 hält den Rest für Rauschboden, und die Stufe geht in die RT60-Gerade ein. Schnitt nach 25 dB mit Rest bei −43 dB ergibt je Band 14 bis 25 von 200 falsche Werte mit `valid`. Schnitt nach 20 dB mit Rest bei −38 dB ergibt 81 bis 125 von 200 falsche Werte mit `extrapolated`. Mit der vorigen Grenze von 10 dB sind es 0 bis 2. MEDIUM, weil Nullen und Reste ab etwa 22 dB unter dem Schnitt erkannt werden. | LH-FA-112 Boundary | `spec/specification.md` · „Fällt die Leistung um mehr als 20 dB“ gegen „oder einem leisen Rest“ | nein — Rechnung | Vorgeschriebenes Verfahren verfehlt Abnahmegrenze |
| T-3 | MEDIUM | Der Text nennt kein Kriterium, nach dem das Manifest ein Band für die EDT als identifizierbar festlegt. Bei einer Antwort je Referenz und RT60 von 0,3 bis 2 s bleiben 125 und 250 Hz immer unbestimmt, 500 Hz zu 70 % und 1 kHz zu 38 %, über sechs Oktaven 51 %. Zählen Bänder mit ausreichendem Abfall als identifizierbar, verfehlt das Verfahren die 85 %. Folgt das Manifest der Streuungsprüfung, wird die Quote erreicht. Diese Prüfung nutzt aber die berechnete EDT, und LH-QA-11 verbietet Ausschlüsse nach der Detektorausgabe. | LH-FA-112 Happy Path, LH-QA-62, LH-QA-11 | `spec/specification.md` · „legt mit dem Sollwert vorab fest, in welchen Bändern die EDT“ | nein — Rechnung | Bezugsgröße nicht festgelegt |
| T-4 | LOW | Die Mittelung lässt Umsetzungsfragen offen. Ungenannt ist, ob auch RT60 aus der gemittelten Kurve folgt, was gilt, wenn Schritt 3 nur eine der Antworten verwirft, und ob die Kanäle einer Stereoantwort als Messpositionen zählen. Die letzte Frage verdoppelt M. | LH-FA-112 | `spec/specification.md` · „gehen gemeinsam ein“ | nein — Lesung | Bezugsgröße nicht festgelegt |
| T-5 | LOW | Die Messansicht bindet genau eine Impulsantwort und rechnet nach LH-FA-112.a. Der Weg zu mehreren Antworten fehlt dort. Eine EDT von 0,5 s erscheint in der Ansicht erst ab dem Oktavband 2 kHz als Wert. | LH-FA-157, LH-QA-76 | `spec/specification.md` · „„Impulsantwort laden“ bindet eine lokale Datei“ | nein — Lesung | Regel ohne Eingabeweg |
| T-6 | LOW | Liegt neben einer Pause eine Passage mit Einsatz auf jedem dritten Beat, verketten sich die Fünferfolgen zu einer Pause. Im Muster 1111100100010010010011111 entfallen 15 Beats samt vier belegten, obwohl nur drei Beats am Stück leer sind. | LH-FA-123 | `spec/specification.md` · „Überlappende und aneinandergrenzende Folgen bilden eine Pause“ gegen „Einzelne und doppelte Lücken“ | nein — Rechnung | Regel und Verfahren widersprechen sich |
| T-7 | LOW | Die Grenze von 75 % erkennt Rauschboden in schmalen Bändern seltener. Im Band 125 Hz sind bei Rauschen von −50 dB 10 von 200 Zahlenwerten falsch, bei −45 dB 27. Mit den vorigen Grenzen waren es 4 und 11. LOW, weil bei −50 dB 90 % der Fälle richtig bleiben und ab 500 Hz höchstens 3 von 200 falsch sind. | LH-FA-112 | `spec/specification.md` · „mindestens 75 % des vorletzten“ | nein — Rechnung | Ergebnis hängt am Korpus |
| T-8 | LOW | Sehr kurzer Nachhall fällt schon von selbst um mehr als 20 dB zwischen beiden Fenstern. Bis RT60 0,07 s gelten 200 von 200 vollständigen Antworten als geschnitten, bei 0,08 s 43, ab 0,09 s keine. Der Text nennt diese Untergrenze nicht. | LH-FA-112 | `spec/specification.md` · „mit der mittleren Leistung der 50 ms danach“ | nein — Rechnung | Voraussetzung nicht genannt |
| T-9 | INFO | Schmalbandiges Rauschen wird häufiger bestätigt als mit der vorigen Regel, bei 200 Hz und Güte 10 in 27 statt 14 % der Fenster, bei Güte 30 in 75 statt 61 %. Das Signal ist im Fenster prinzipiell mehrdeutig, der Text nennt die Grenze. | LH-FA-05 Negative | `spec/specification.md` · „ist mit dieser Regel nicht von einem Ton zu trennen“ | nein — Rechnung | Ergebnis hängt am Korpus |

## Status der Befunde S-1 bis S-8

| Nummer | Status | Grundlage |
|---|---|---|
| S-1 | behoben | 20, 40 und 50 dB Abfall ergeben G von −12,29, −28,21 und −36,65 dB mit dem Status des Textes, auch mit Rest bei −80 dB |
| S-2 | behoben | Basszeit 2- und 2,6-fach, RT60 0,3 bis 2 s. 0 von 320 Antworten gelten als geschnitten. Nebenwirkung in T-2 |
| S-3 | behoben | F1 bei 0,15 bis 0,2 s 0,890 statt 0,850, bei Vibrato ± 20 Cent 0,955 statt 0,780, bei ± 30 Cent 0,932 statt 0,624 |
| S-4 | behoben | Abstand 50 ms steht im Text und in SPEC-106 |
| S-5 | behoben | Das gemeldete Muster behält alle Beats. Rest bei Verkettung in T-6 |
| S-6 | behoben | 200 bis 240 BPM mit Achteln und Ausklang, 32 von 32 mit F1 ab 0,85. Neu entsteht T-1 |
| S-7 | behoben | Der Text benennt die Grenze und verlangt die Angabe im Bericht |
| S-8 | offen als Hinweis | Bewusst nicht behandelt |

P-12 bleibt offen beim Auftraggeber, R-10 bleibt Hinweis. Beide sind hier nicht gezählt.

## EDT und Abnahmegrenze

Die Toleranz aus LH-FA-112 bleibt unverändert. Ein Sollwert aus der bekannten Antwort passt zu „bei bekannter IR“ und
zu LH-QA-62. Bandbezogene Gültigkeitsgrenzen verlangt LH-FA-112 selbst. Eine Absenkung der Grenze liegt damit nicht
vor. Offen ist der Umfang der Prüfung, weil das Kriterium für identifizierbare Bänder fehlt (T-3).

## Nachgerechnete Werte

| Gegenstand | Ergebnis |
|---|---|
| Beispielzahlen EDT | 88 Hz, fünf und drei Antworten, 0,57 s und 8,5 % bestätigt |
| Streuung der EDT | Rauschmodell, RT60 0,3 bis 2 s, M 1, 3 und 8, 300 Gruppen je Band. Konstante 1,50 bis 1,79 gegen 1,7 im Text. Gültige Werte liegen je Band und M zu 0 bis 3 %, einmal zu 6,5 % außerhalb der Toleranz zur eingestellten Nachhallzeit |
| EDT gegen Sollwert der Antwort | Eine Antwort, Rauschen −60 bis −40 dB oder Schnitt nach 15 bis 30 dB. Kein gültiger Wert außerhalb der Toleranz |
| RT60 mit Rauschen | −60 dB: kein falscher Wert in 1200 Fällen, 5 bis 14 % je Band hochgerechnet, höchstens 2,5 % unbestimmt |
| Schnitt mit Nullen oder Rest bei −55 dB | 15 bis 30 dB Abfall, 200 je Band. Kein falscher Wert mit `valid`, höchstens 2 mit `extrapolated` |
| Tonkorpus | 100-ms-Fenster, 1 bis 4 Töne, drei Klangarten, 12 Aufnahmen zu 3 s je Zeile. Dauer 0,5 bis 1 s 0,973, 0,3 bis 0,5 s 0,953, 0,2 bis 0,3 s 0,933 |
| Vibrato ± 40 Cent | F1 0,843, ohne Bestätigung 0,905. Kein stabiler Ton im Sinn von LH-QA-02, daher kein Befund |
| Pulskorpus | 40 bis 240 BPM, Hälfte mit Tempowechsel, 46 von 52 mit F1 ab 0,85. Die übrigen sechs verfehlen schon vor der Pausenregel, fünf davon mit doppeltem Tempo |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `spec/specification.md` · Kontrollfälle 05, 20, 112 und 123 | 05, 112 und 123 gegen die geänderten Regeln geprüft, ohne Befund. 20 ist vom Diff nicht berührt und nur darauf geprüft |
| `spec/specification.md` · SPEC-003, SPEC-049, SPEC-061, SPEC-068 | geprüft, ohne Befund |
| `spec/specification.md` · SPEC-106, SPEC-108, SPEC-109 gegen Fließtext | geprüft, genannte Werte stimmen überein |
| `spec/specification.md` · SPEC-107 | vom Diff nicht berührt, nicht erneut gerechnet |
| `spec/specification.md` · Raumantwort zu LH-FA-157 | geprüft, ohne Befund außer T-5 |
| `spec/specification.md` · Formatierung und ARC-Kennungen im Diff | Leerzeichen am Zeilenende, Spaltenzahl und Zeilenlängen geprüft, ohne Befund |
| `docs/reviews/` · eingecheckter Vorbericht | als Eingang gelesen, nicht erneut bewertet |
| Reale Aufnahmen und Raumantworten, einzelne starke Echos, DRR, Resonanzen | nicht geprüft |
| Filterwahl zu LH-FA-87, Laufzeit und Speicher | nicht geprüft |
| Vollständige Teilmengensuche der Tonauswahl | auf die 22 stärksten Kandidaten begrenzt, bei sechs Tönen auf 14 |
| Tempogitter | in Schritten von rund 4 % statt vollständig gerechnet |
| `make gates` | nicht ausgeführt, der Lauf schreibt den Gate-Nachweis |
| Unveränderte Abschnitte der Spezifikation | nicht erneut vollständig geprüft |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 3 |
| LOW | 5 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Regel und Verfahren widersprechen sich · Vorgeschriebenes Verfahren verfehlt
Abnahmegrenze · Bezugsgröße nicht festgelegt · Regel ohne Eingabeweg · Ergebnis hängt am Korpus · Voraussetzung nicht
genannt

## Verdikt

**Merge-blockierend:** ja — T-1 und T-2 sind Rückschritte gegenüber `e90677f`. T-1 erzeugt Beats in langen Pausen,
T-2 liefert falsche Nachhallzeiten mit dem Status `valid`. T-3 lässt offen, ob eine Umsetzung die 85 % erreicht.
S-1 bis S-7 sind behoben, und die Rechnung zur EDT hält ihre Toleranz ein.

**Übergabe:** Findings gehen an den Implementer (Rückkante
Review → Plan bei Plan-Defekt); die **Finding-Klassen** gehen zusätzlich
in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst
ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell,
dieses Verdikt) — er wird über Läufe hinweg nicht wieder gelesen, und
muss es nicht. Der Report ersetzt keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat
(Modul 11; anderes Prüf-Artefakt, anderer Eingabe-Kontext).
