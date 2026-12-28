# Review-Report: spec-befunde-6b14c3e — 2026-12-28

**Review-Art:** Design — Spezifikation gegen Lastenheft.

**Gegenstand:** `70ab250..6b14c3e` · ein Commit auf `spec-leichte-befunde`, ohne Slice

**Skill:** `.harness/skills/reviewer.md` @ `6b14c3e` ·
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

- Nutzerauftrag statt Slice-Plan: V-1 bis V-7 beheben
- Vorgabe des Nutzers: `spec/specification.md` ist das Zielbild, auch in SPEC-043, SPEC-101 und SPEC-103. Ein fehlender
  Grenzhinweis ist kein Befund. Ein Befund ist eine Zusage, die die Regel nicht leistet, oder eine verfehlte
  Abnahmegrenze auf einem plausiblen Korpus
- Bewusst offen und nicht gezählt: T-9, S-8, R-10 und P-12
- Report `2026-12-28-spec-befunde-fba014f` mit den Befunden V-1 bis V-7
- `spec/lastenheft.md` — LH-FA-112, LH-QA-11, LH-QA-62
- `AGENTS.md` (Hard Rules)
- keine ADR und kein offener Slice vorhanden

---

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

Die Kennung W trennt diese Befunde von den früheren Reihen.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| W-1 | MEDIUM | Das Manifest beginnt die Folge der 50-ms-Abschnitte beim Einsatz des Nachhalls, Schritt 3 beginnt sie bei $d$. Setzt der Nachhall bei verrauschter Antwort erst 70 ms oder später nach dem Direktschall ein, bricht die Folge in Schritt 3 in der Lücke ab, und $K$ liegt vor dem Nachhall. Bei 80 ms treffen 106 von 334 identifizierbaren EDT-Werten, und 115 von 213 RT60-Werten sind falsch mit `valid`. | LH-FA-112, LH-QA-62 | `spec/specification.md` · „Die Folge beginnt beim“ gegen „Die Folge beginnt bei $d$“ | nein — Rechnung | Regel und Verfahren widersprechen sich |
| W-2 | LOW | Der Satz nimmt jeden ebenen Rest aus der Auswertung. Schritt 2 verlangt dafür mehr als 10 dB Abfall, und Schritt 3 erkennt den Rest nur, wenn er die letzten beiden Zehntel füllt. Ein ebener Rest von 120 bis 300 ms, 4 bis 7 dB unter dem Schnitt, ergibt 13 von 178 RT60-Werten falsch mit `valid`, ohne Rest 0 von 35. | LH-FA-112 Boundary | `spec/specification.md` · „Aufgefüllte Nullen und ein ebener Rest gehören damit nicht zur“ | nein — Rechnung | Regel und Verfahren widersprechen sich |
| W-3 | LOW | Der Satz nennt jedes Ergebnis den ähnlichsten Eintrag. Nach der Auswahlregel gewinnt unter den zulässigen Einträgen zuerst die kleinste Ordnung. Bei Ordnung 2 mit Fehler 1,8 · 10⁻³ und Ordnung 3 mit 1,0 · 10⁻³ gewinnt Ordnung 2, der ähnlichste Eintrag ist Ordnung 3. | LH-FA-87 | `spec/specification.md` · „Ein Ergebnis bezeichnet den“ gegen „Unter ihnen gewinnt die kleinste Ordnung“ | nein — Lesung | Regel und Verfahren widersprechen sich |
| W-4 | LOW | Der Satz nennt den gepinnten Stand als Vergleichsmaß. Das Skript vergleicht nur mit der `SHA256SUMS` im selben Verzeichnis. Eine Kopie mit geändertem Regelwerk, neu erzeugter Summenliste und dem Verzeichnisnamen `v9.9.9` besteht die Prüfung. | SPEC-101 | `spec/specification.md` · „Prüfumfang ist die Übereinstimmung mit dem gepinnten Stand“ | nein — Gegenprobe | Zusage weiter als die Prüfung |

**Neu oder Altbestand.** W-1: Schritt 3 ist Altbestand. Neu ist, dass das Manifest Räume mit spätem Einsatz als
identifizierbar zählt. Die vorige Fassung ließ den Abfall dort undefiniert (V-5). W-2 bis W-4 stehen in Sätzen dieses
Commits. Das Verhalten hinter W-2 ist Altbestand, und die vorige Fassung von W-3 hatte dieselbe Ungenauigkeit nur für
Filter außerhalb der Liste.

**Einstufung von W-1.** MEDIUM, weil gültige Fälle am Rand falsche Werte mit `valid` erhalten. Nicht HIGH, weil eine
Lücke über 50 ms ohne Reflexion und mit Rauschen nötig ist und das Lastenheft einen späten Einsatz nicht als
Pflichtbereich nennt. Als Vorverzögerung eines Hallgeräts kommt sie vor.

## Gegenrechnung zu W-1

Eigener Nachbau nach dem Text, 48 kHz, sechs Oktavbänder von 125 Hz bis 4 kHz, Butterworth dritter Ordnung. RT60 von
0,25 bis 2,5 s, Bassanhebung bis 1,6, DRR −10 bis 15 dB, 2 bis 6 Messpositionen, Abfall 35 bis 75 dB. Die Aufnahme
endet 0,1 bis 1 s nach dem Punkt, an dem der Nachhall das Rauschen erreicht. Gezählt sind Bandwerte.

| Korpus | RT60 getroffen | EDT getroffen | RT60 falsch mit `valid` |
|---|---|---|---|
| Rauschen, Einsatz bei 20, 40, 45, 50 oder 55 ms, je 60 Räume | alle 115 | alle 1520 | 0 von 1022 |
| Rauschen, Einsatz bei 60 ms, 60 Räume | 39 von 39 | 316 von 332 | 5 von 213 |
| Rauschen, Einsatz bei 70 ms, 60 Räume | 9 von 15 | 130 von 314 | 79 von 190 |
| Rauschen, Einsatz bei 80 ms, 60 Räume | 6 von 10 | 106 von 334 | 115 von 213 |
| Dieselben 60 Räume, Folge in Schritt 3 zur Diagnose ab dem Einsatz | 10 von 10 | 334 von 334 | 0 von 200 |
| Rauschen, 80 ms, zwei Reflexionen bis 30 ms, 60 Räume | 36 von 40 | 217 von 323 | 60 von 219 |
| Rauschen, 80 ms, sechs Reflexionen zwischen 3 und 80 ms, 80 Räume | 28 von 28 | 425 von 428 | 3 von 303 |
| Vollständig, verrauscht und geschnitten gemischt, 80 ms, 120 Räume | 232 von 245 | 432 von 599 | 78 von 407 |
| Gleiche Mischung, Einsatz verteilt von 1 bis 80 ms, 200 Räume | 491 von 492 | 886 von 962 | 37 von 761 |

Die Diagnosezeile belegt die Ursache und ist kein Lösungsvorschlag. Ein Korpus mit verteiltem Einsatz hält die 85 %.
Verfehlt werden sie, wenn die Lücke überwiegt.

## Abnahmegrenze LH-QA-62 bei Einsatz bis 20 ms

| Korpus, je 200 Räume | RT60 getroffen | EDT getroffen |
|---|---|---|
| Gemischt, Abfall 35 bis 75 dB, 2 bis 6 Positionen | 466 von 466 | 883 von 883 |
| Nur Rauschen, Abfall 52 bis 60 dB, kurze Aufnahmeenden | 195 von 195 | 778 von 778 |
| Nur Schnitt, Abfall 52 bis 60 dB | 30 von 30 | 772 von 772 |
| Gemischt, RT60 0,12 bis 0,3 s, Abfall 50 bis 75 dB | 605 von 605 | 434 von 434 |
| Nur Rauschen, Abfall 28 bis 36 dB, 2 bis 8 Positionen | keine identifizierbar | 117 von 117 |
| Nur Schnitt, Abfall 28 bis 36 dB, 2 bis 8 Positionen | keine identifizierbar | 19 von 19 |
| Starker Direktschall, DRR 10 bis 25 dB | 377 von 377 | 7 von 7 |

Die neue Definition hält die 85 % damit überall, wo zwischen Direktschall und Nachhall keine lange Lücke liegt. Der
Endpegel über 50 ms liegt über dem Pegel am Ende der Strecke. Die Definition ist dadurch strenger als die vorige.

## Status der Befunde V-1 bis V-7

| Nummer | Status | Grundlage |
|---|---|---|
| V-1 | behoben | Die Zusage zu Schwebungen ist entfallen |
| V-2 | teilweise | Die Zusage zum leisen Rest unter 100 ms ist entfallen. Die neue Fassung ist für ebene Reste zu weit, siehe W-2 |
| V-3 | behoben | Schritt 3 lässt die Antwort für beide Größen ausscheiden. Ohne verbleibende Antwort ist die Größe unbestimmt |
| V-4 | behoben | Eigene Zeile mit Vorrang in der Statustabelle, gleichlautend in SPEC-049 und SPEC-109. Die Grenze 0,12 s hält Abstand |
| V-5 | behoben | Einsatz, Pegelquelle, Fenster und Ende sind festgelegt. Die Festlegung legt W-1 offen |
| V-6 | behoben | Die Zusage verweist nur noch auf die beiden Bedingungen |
| V-7 | behoben | Alle sechs Stellen sind umformuliert. Neue Ungenauigkeiten in W-3 und W-4 |

## Widerspruchsfreiheit in LH-FA-112.a

| Gegenstand | Ergebnis |
|---|---|
| Ausscheiden und Statustabelle | Eindeutig. Antworten scheiden je Größe aus, das größte G der verbleibenden bestimmt den Status |
| Rechenwert unter 0,1 s | Eindeutig. Der Vorrang gilt auch vor `extrapolated` |
| Kontrollfall 112 | Vereinbar. RT60 1 s und G = −28 dB sind nicht betroffen |
| SPEC-003 | Vereinbar. `undetermined` trägt JSON-null und einen Grund |
| SPEC-049 und SPEC-109 | Vereinbar mit dem Fließtext |

## Werkzeugverträge

| Gegenstand | Ergebnis |
|---|---|
| SPEC-043 | Stimmt. `.d-check.yml` führt kein Muster für Strukturkennungen, der Reviewer-Skill führt die Prüfung |
| SPEC-101 | Stimmt bis auf W-4 |
| SPEC-103 | Stimmt. Direkter Aufruf, `sudo`, Zuweisung und Shell-String sperren. `sudo -u x`, `then`, `perl -e` und `find -exec` bleiben frei. Eine unlesbare Eingabe sperrt |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `spec/specification.md` · LH-FA-05.a und LH-FA-123.a | geänderte Zeilen gelesen, ohne Befund, nicht gerechnet |
| `spec/specification.md` · Streuungsprüfung der EDT | geprüft, ohne Befund |
| `spec/specification.md` · Formatierung der geänderten Zeilen | geprüft, ohne Befund. Längste Textzeile 108 Zeichen |
| `spec/specification.md` · AGENTS §3.7 und Zielbild-Vorgabe | geänderte Zeilen geprüft, ohne Befund |
| `spec/specification.md` · ARC-Kennungen im Diff | geprüft, ohne Befund |
| `spec/lastenheft.md`, `spec/architecture.md` | im Bereich nicht geändert |
| Reale Raumantworten, DRR-Toleranz, Resonanzen, Stereokanäle | nicht geprüft |
| Unveränderte Abschnitte der Spezifikation | nicht erneut geprüft |
| `make gates` | nicht ausgeführt, der Auftrag schließt den Lauf aus |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 3 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Regel und Verfahren widersprechen sich · Zusage weiter als die Prüfung

## Verdikt

**Merge-blockierend:** ja — allein wegen W-1. Manifest und Schritt 3 beginnen dieselbe Folge an verschiedenen Stellen,
und das Ergebnis sind falsche Werte mit `valid`. Das Verfahren steht so schon auf main, ein Merge verschlechtert es
nicht. Die LOW-Befunde blockieren nicht.

**Übergabe:** Findings gehen an den Implementer (Rückkante
Review → Plan bei Plan-Defekt); die **Finding-Klassen** gehen zusätzlich
in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst
ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell,
dieses Verdikt) — er wird über Läufe hinweg nicht wieder gelesen, und
muss es nicht. Der Report ersetzt keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat
(Modul 11; anderes Prüf-Artefakt, anderer Eingabe-Kontext).
