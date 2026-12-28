# Review-Report: spec-befunde-fba014f — 2026-12-28

**Review-Art:** Design — Spezifikation gegen Lastenheft.

**Gegenstand:** `6fb1274..fba014f` · drei Commits auf `spec-befunde-beheben`, ohne Slice

**Skill:** `.harness/skills/reviewer.md` @ `fba014f` ·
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

- Nutzerauftrag statt Slice-Plan: U-1 bis U-8 behandeln, danach Zusammenführung nach main
- Vorgabe des Nutzers: `spec/specification.md` ist das Zielbild. Schwächen eines Verfahrens und Verweise auf
  Berichte ohne geforderte Produktausgabe gehören nicht hinein. Ein fehlender Grenzhinweis ist kein Befund
- T-9, S-8 und R-10 bleiben Hinweise, P-12 bleibt beim Auftraggeber offen
- Report `2026-12-28-spec-befunde-6fb1274` mit den Befunden U-1 bis U-8
- `spec/lastenheft.md` — LH-FA-05, 112, 123 und LH-QA-02, 11, 62, 66
- `AGENTS.md` (Hard Rules)
- keine ADR und kein offener Slice vorhanden

---

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

Die Kennung V trennt diese Befunde von den früheren Reihen. V-1, V-3 und V-4 entstehen durch Änderungen in diesem
Bereich, V-5 und V-6 stehen in neuem Text. V-2 ist Altbestand aus `6fb1274`, V-7 überwiegend Altbestand des Zweigs.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| V-1 | LOW | Der Satz sagt ohne Einschränkung zu, dass Schwebungen im Bassausklang nicht als Schnitt gelten. Schritt 2 enthält dafür keine Ausnahme und meldet in 60 von 1600 vollständigen Antworten mit Bassmoden einen Schnitt. LOW, weil daraus kein falscher Wert entsteht: 3168 von 3200 Bandwerten bleiben `valid`, 23 werden hochgerechnet, 9 unbestimmt. | LH-FA-112 | `spec/specification.md` · „Schwebungen im Bassausklang gelten nicht als Schnitt“ | nein — Rechnung | Regel und Verfahren widersprechen sich |
| V-2 | LOW | Der Satz sagt zu, einen Schnitt auch vor einem leisen Rest zu erkennen. Bei 90 ms Rest, 11 bis 18 dB unter dem Schnitt nach 25 bis 30 dB, sind 89 von 1500 RT60-Bandwerten falsch mit `valid`, bei 60 ms 63. Ab 120 ms ist keiner falsch. Altbestand, LOW wie U-3. Beanstandet ist die Zusage, nicht der fehlende Hinweis. | LH-FA-112 Boundary | `spec/specification.md` · „Das erkennt einen Schnitt auch vor aufgefüllten Nullen oder einem leisen“ | nein — Rechnung | Regel und Verfahren widersprechen sich |
| V-3 | LOW | Das Ausscheiden hängt nur noch an G. Eine Antwort, deren erster Abschnitt in Schritt 3 nicht genügt, hat kein G, und Schritt 3 erklärt beide Werte für unbestimmt. Offen ist, ob eine solche Messposition unter acht nur ausscheidet oder den ganzen Raum unbestimmt macht. Die vorige Fassung nannte diesen Fall beim Ausscheiden. | LH-FA-112 | `spec/specification.md` · „der erste Abschnitt nicht, bleiben beide Werte unbestimmt“ gegen „Die übrigen scheiden für die jeweilige Größe aus“ | nein — Lesung | Regel und Verfahren widersprechen sich |
| V-4 | LOW | Der Auswertebereich für RT60 beginnt bei 0,1 s, aber kein Status gilt darunter. Nach der Statustabelle und SPEC-049 erhält ein Rechenwert von 0,08 s mit G unter −35 dB `valid`. Zwei Umsetzungen liefern `valid` oder `undetermined`. | LH-FA-112 | `spec/specification.md` · „Der Auswertebereich für RT60 beginnt bei“ | nein — Lesung | Regel ohne Statusfolge |
| V-5 | LOW | Der Abfall beginnt mit dem mittleren Pegel der ersten 10 ms ab a. Setzt der Nachhall erst später ein, hat er dort keinen Pegel, und der Abfall ist nicht definiert. Offen ist auch, ob Hüllkurve oder erzeugte Folge den Pegel liefert. LOW, weil beide Lesarten die Quote halten und das späte Einsetzen nur gut messbare Räume aus der Wertung nimmt. | LH-QA-62 | `spec/specification.md` · „dem mittleren Pegel der ersten 10 ms ab dem Ende“ | nein — Rechnung | Bezugsgröße nicht festgelegt |
| V-6 | LOW | Leise Abschnitte sollen erhalten bleiben, wenn ihre Pulse vor dem nächsten Puls abklingen. Sind sie dort auf 3 % gefallen, also um 30 dB, entfallen im Muster mit halb lautem und halb leisem Teil bei Pegel 0,4 alle 1200 leisen Beats. Bei 1 % bleiben alle. LOW, weil ein gemischter Korpus die Abnahmegrenze hält. | LH-FA-123, LH-QA-66 | `spec/specification.md` · „Grundpegel liegen und vor dem nächsten Puls abklingen“ | nein — Rechnung | Bezugsgröße nicht festgelegt |
| V-7 | LOW | Sechs weitere Stellen in den geänderten Zeilen des Zweigs beschreiben Schwächen statt Sollverhalten. Liste im nächsten Abschnitt. | Vorgabe des Nutzers zum Zielbild | `spec/specification.md` · „kann in einem einzelnen Fenster wie ein Klang“ und weitere | nein — Lesung | Verfahrensschwäche im Zielbild |

## Stellen gegen die Zielbild-Vorgabe

Geprüft sind alle Zeilen aus `git diff main..fba014f -- spec`. Die Zeilennummern gelten für `fba014f`.

| Zeile | Stelle | Grund |
|---|---|---|
| 437 | „Schmalbandiges Rauschen mit wenigen Peaks kann in einem einzelnen Fenster wie ein Klang aussehen.“ | Schwäche der Fensterregel als Begründung |
| 4828 | „Darunter erscheint er als der ähnlichste Eintrag.“ | Beschreibt eine Fehlzuordnung. Die Berichtspflicht im Folgesatz ist eine Produktausgabe und zulässig |
| 6393 | „Die EDT nutzt nur 10 dB Abfall und streut in schmalen Bändern stark.“ | Schwäche als Begründung |
| 11805 | SPEC-101 „Über neuere Veröffentlichungen sagt die Prüfung nichts.“ | Grenze eines Harness-Werkzeugs |
| 11807 | SPEC-103 „prüft der Hook nicht“ und „Ein Treffer in einem zitierten Text ist als Fehlalarm möglich.“ | Grenze und Schwäche eines Harness-Werkzeugs |
| 11803 | SPEC-043 „Strukturkennungen der Architektur im Text dieser Datei meldet es nicht“ | Grenze eines Harness-Werkzeugs |

Die drei Zeilen zu Harness-Werkzeugen beschreiben vorhandene Werkzeuge, nicht das Produkt. Ob die Vorgabe dort gilt,
entscheidet der Auftraggeber. Nicht aufgenommen sind Berichtspflichten mit Produktausgabe, die Mehrdeutigkeit bei
abwechselnder Schlagstärke (von LH-FA-123 gefordert) und die Voraussetzung einer Antwort ohne Ausblendung.

## Status der Befunde U-1 bis U-8

| Nummer | Status | Grundlage |
|---|---|---|
| U-1 | behoben | Bezug ist der Nachhall ohne Direktschall. Mit Direktschall bis 25 dB über dem Nachhall treffen alle identifizierbaren Werte. Randfrage in V-5 |
| U-2 | behoben | Grenze bei 30 dB. Schnitt nach 30,4 bis 31 dB mit knappem M ergibt bei 125 Hz 90 von 92, ab 31 dB alle |
| U-3 | Verfahren unverändert, nach Vorgabe im Report dokumentiert | Die verbliebene Zusage steht in V-2 |
| U-4 | Verfahren unverändert, Zusage eingeschränkt | Die Bedingung ist unscharf, siehe V-6 |
| U-5 | behoben | RT60 und EDT scheiden getrennt aus, Kanäle einzeln. Die Antwort mit G = −12 dB macht RT60 nicht mehr unbestimmt. Neue Randfrage in V-3 |
| U-6 | behoben | Die Zusage gilt bis 80 % Pausenanteil. Bis dahin steht in keinem von 320 Fällen ein Beat in der Pause |
| U-7 | behoben | Die Zusage gilt nur noch zwischen starken Einsätzen. Das folgt aus der Regel, in 80 Fällen entfällt kein Beat |
| U-8 | behoben | Geordnete Liste im Messprofil, Nummer der Messposition im Namen des DRR-Werts. SPEC-003 lässt beliebige Namen zu |

T-9, S-8 und R-10 bleiben Hinweise, P-12 bleibt beim Auftraggeber offen. Sie sind hier nicht gezählt.

## Abnahmegrenze LH-QA-62

Die Bedingungen nutzen nur Sollwert und Konstruktion, wie LH-QA-11 es verlangt. Der Nachbau rechnet bei 48 kHz mit
sechs Oktavbändern, RT60 von 0,25 bis 2,5 s bei 1 kHz und Bassanhebung bis 1,6. Je ein Drittel der Räume ist
vollständig, verrauscht oder geschnitten. Hinter dem Schnitt folgen nichts, Nullen oder Rauschen 20 bis 60 dB darunter.
Gezählt sind identifizierbare Bandwerte.

| Korpus | RT60 getroffen | EDT getroffen |
|---|---|---|
| Abfall 20 bis 75 dB, 4 bis 8 Positionen, DRR −10 bis 15 dB, 200 Räume | 645 von 645 | 878 von 878 |
| Starker Direktschall, DRR 10 bis 25 dB, 200 Räume | 681 von 681 | 434 von 434 |
| Nur Abfall 30 bis 36 dB, 200 Räume | 408 von 408 | 908 von 908 |
| Nur Abfall 55 bis 60 dB, 200 Räume | 987 von 987 | 1016 von 1016 |
| Ein bis zwei Positionen, Abfall 30 bis 75 dB, 200 Räume | 672 von 672 | 668 von 668 |
| Pegel aus der erzeugten Folge statt aus der Hüllkurve, 200 Räume | 667 von 667 | 902 von 902 |
| Einzelne frühe Reflexionen, später Nachhall ab 50 ms, 200 Räume | 338 von 338 | 417 von 417 |
| Spiegelquellen im Quaderraum, 150 Räume | 415 von 415 | 607 von 607 |
| Kleinstes zulässiges M, Schnitt nach 30,4 bis 31 dB, 100 Räume | 9 von 9 | 590 von 592 |
| Kleinstes zulässiges M, Rauschen, Abfall 31 bis 36 dB, 200 Räume | keine identifizierbar | 1169 von 1169 |

Schritt 3 hält in schmalen Bändern bei Schnitten um 30 dB das letzte Zehntel weiter in rund einem Fünftel der
Antworten für Rauschboden. G bleibt dabei unter −10 dB, die Antwort scheidet also nicht aus.

## Getrenntes Ausscheiden

Statustabelle, Kontrollfall 112, SPEC-003, SPEC-049 und SPEC-109 passen zum getrennten Ausscheiden, mit Ausnahme von
V-3 und V-4. In der Gegenprobe hat jede Messposition einen eigenen Schnitt oder Rauschpegel ab 12 dB und eine um bis
zu 15 % verschiedene Nachhallzeit. In 400 Räumen sind 5 von 2318 ausgegebenen RT60-Werten und 3 von 2095 EDT-Werten
falsch mit `valid`. Eine Häufung falscher gültiger Werte entsteht durch die neue Regel nicht.

## Weitere nachgerechnete Werte

| Gegenstand | Ergebnis |
|---|---|
| Schnittprobe | 20, 40 und 50 dB ergeben G von −12,29, −28,20 und −36,65 dB, bestätigt |
| Beispiele zur Streuungsprüfung | Fünf Antworten bei 1 s, drei bei 2 s, 0,57 s bei 1 kHz und 8,5 %, bestätigt |
| Umbau der Lesephasen in LH-FA-95.a | Höchstens 0,0033 dB Abweichung und mindestens 69,9 dB Dämpfung, die Zusage gilt |
| Pause von 4 s bei 120 BPM | Stille und 1 % Grundpegel ergeben F1 1,00 ohne Beat in der Pause |
| Mischkorpus zu LH-FA-123 | Ausklang der Einsatzkurve bis 40 ms 120 von 120 mit F1 ab 0,85, 40 bis 80 ms 60 von 60, 60 bis 120 ms 58 von 60, 80 bis 160 ms 54 von 60 |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `spec/specification.md` · LH-FA-05.a | geprüft, ohne Befund außer V-7. Die gestrichene Aussage hinterlässt keine neue Zusage. Rauschen nicht neu gerechnet, siehe Report `2026-12-28-spec-befunde-34e7ac6` |
| `spec/specification.md` · Kontrollfälle 112 und 123 | geprüft, ohne Befund |
| `spec/specification.md` · SPEC-003, SPEC-049, SPEC-109, Raumantwort zu LH-FA-157 | geprüft, ohne Befund außer V-3 und V-4 |
| `spec/specification.md` · ARC-Kennungen | geprüft, ohne Befund |
| `spec/` · Formatierung der geänderten Zeilen | geprüft, ohne Befund |
| `spec/` · AGENTS §3.7 in den geänderten Zeilen | geprüft, ohne Befund |
| `spec/lastenheft.md`, `spec/architecture.md` · Zielbild-Vorgabe | geänderte Zeilen geprüft, ohne Befund |
| `docs/reviews/` · eingecheckter Vorbericht | als Eingang gelesen, nicht erneut bewertet |
| Reale Raumantworten und Aufnahmen, DRR-Toleranz, Resonanzen | nicht geprüft |
| Stereodateien und Ausscheiden einzelner Kanäle | nur am Text geprüft, nicht gerechnet |
| Filterwahl, Laufzeit und Speicher | nicht geprüft |
| `make gates` | nicht ausgeführt, der Auftrag schließt den Lauf aus |
| Unveränderte Abschnitte der Spezifikation | nicht erneut vollständig geprüft |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 7 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Regel und Verfahren widersprechen sich · Regel ohne Statusfolge ·
Bezugsgröße nicht festgelegt · Verfahrensschwäche im Zielbild

## Verdikt

**Merge-blockierend:** nein — kein Befund ab MEDIUM. Die Abnahmegrenzen aus LH-QA-62 und LH-QA-66 halten auf allen
gerechneten Korpora. Die LOW-Befunde betreffen zu weit gefasste Sätze und Randfälle.

**Übergabe:** Findings gehen an den Implementer (Rückkante
Review → Plan bei Plan-Defekt); die **Finding-Klassen** gehen zusätzlich
in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst
ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell,
dieses Verdikt) — er wird über Läufe hinweg nicht wieder gelesen, und
muss es nicht. Der Report ersetzt keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat
(Modul 11; anderes Prüf-Artefakt, anderer Eingabe-Kontext).
