# Review-Report: spec-befunde-cf010e7 — 2026-12-28

**Review-Art:** Design — Spezifikation gegen Lastenheft, Harness-Dokumente gegen Regelwerk und Skripte.

**Gegenstand:** `7cc9415..cf010e7` · vier Commits auf `spec-befunde-beheben`, ohne Slice

**Skill:** `.harness/skills/reviewer.md` @ `cf010e7` ·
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

- Nutzerauftrag statt Slice-Plan: N-1 bis N-16 beheben, `README.md` englisch und `README.de.md` deutsch
- Report `2026-12-27-spec-befunde-7cc9415` mit den Befunden N-1 bis N-16
- `spec/lastenheft.md` — LH-FA-05, 10, 37, 38, 78 bis 83, 87, 112, 123, 157 und LH-QA-02, 11, 18, 27, 51, 66, 76
- `AGENTS.md` (Hard Rules), `harness/conventions.md`
- keine ADR zugeordnet

---

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

Die Kennung P trennt diese Befunde von F-1 bis F-69 und N-1 bis N-16.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| P-1 | HIGH | Die Grundtonauswahl meldet bei obertonreichen Einzeltönen zusätzliche Töne. Ein Sägezahn mit 110 Hz ergibt 110 und 220 Hz (Score 0,05419 gegen 0,05541 für 110 Hz allein), ein Ton mit zweitem Teilton bei −1 dB ebenfalls die Oktave. Ein Korpus aus Tönen mit einem Formanten erreicht F1 0,74, gemischt mit Sinustönen 0,84 statt 0,90. | LH-FA-05, LH-QA-02, LH-QA-11 | `spec/specification.md` · „Der Faktor drei lässt Obertöne bis“ und „Zahl aktiver Grundtöne auf höchstens vier und die zulässigen Ordnungen“ | nein — Rechnung | Prüfregel verwirft gültigen Fall |
| P-2 | HIGH | Der Filterfit verweist auf den Schritt aus LH-FA-37.a. Dessen einziger genannter Anfangsschritt ist ¼ der Breite. Bleiben die ersten drei Durchgänge erfolglos, endet die Suche bei 1/16 der Breite und verfeinert das Startraster nicht. Von 313 Filtern der eigenen Liste gelingen 240 (77 %) statt 85 %. Suchband und Schrittweite für diesen Fit fehlen im Text. | LH-FA-87, LH-QA-51 | `spec/specification.md` · „Schritt aus LH-FA-37.a arbeitet nur auf der vorab gültigen Maske“ gegen „erreicht mit eigener Ordnung einen Fehler unter“ | nein — Rechnung | Vorgeschriebenes Verfahren verfehlt Abnahmegrenze |
| P-3 | MEDIUM | Die feste Filterliste deckt die in LH-QA-51 genannten Profile nicht ab. Die lineare Dioden-Leiter mit Rückführung 2 oder 8 erhält Ordnung drei statt vier ohne Hinweis. Hochpass-Kaskaden gleicher Pole der Ordnungen drei und vier sowie der Allpass erster Ordnung bleiben unbestimmt. MEDIUM, weil ihr Anteil am Korpus offen ist. | LH-FA-79, LH-FA-81, LH-QA-51 | `spec/specification.md` · „Der Fit prüft diese feste Liste“ | nein — Rechnung | Vorgeschriebenes Verfahren verfehlt Abnahmegrenze |
| P-4 | MEDIUM | Die neue Startschwelle 0,25 bezieht sich auf den stärksten Einsatz des Abschnitts. Bei 120 BPM mit einem vierfach stärkeren letzten Schlag bleibt das Tempo offen. Ist die erste Hälfte 14 dB leiser, sinkt Beat-F1 auf 0,655. MEDIUM, weil das Lastenheft die Dynamik des Korpus nicht festlegt. | LH-FA-123, LH-QA-66 | `spec/specification.md` · „Ein Pfad beginnt mit Wert null an einem lokalen Maximum“ | nein — Rechnung | Vorgeschriebenes Verfahren verfehlt Abnahmegrenze |
| P-5 | MEDIUM | Altbestand im geänderten Abschnitt: Der Pulspfad läuft durch Pausen weiter. In einer Pause von 4 s setzt er acht zusätzliche Beats, obwohl der Text dort keine zulässt. Eine Regel zum Trennen des Pfads fehlt. | LH-FA-123 | `spec/specification.md` · „Stille setzt keine Beats“ und „Das Tempo einer Pause bleibt unbesetzt“ | nein — Rechnung | Regel und Verfahren widersprechen sich |
| P-6 | MEDIUM | Wann der Status `extrapolated` gilt, bleibt offen. Schon die reguläre RT60-Schätzung aus −5 bis −35 dB gilt im Text als Hochrechnung, bei unvollständigem Intervall ist der Wert unbestimmt. Für „erlaubte Hochrechnung“ fehlt eine Bedingung. Zwei textgetreue Umsetzungen liefern für dieselbe Impulsantwort `valid` oder `extrapolated`. | LH-FA-112, LH-FA-08 | `spec/specification.md` · „Eine erlaubte Hochrechnung trägt den Status“ gegen „Der Bericht kennzeichnet die Hochrechnung“ | nein | Statusregel mehrdeutig |
| P-7 | LOW | Zeilenumbrüche in Tabellenzellen zerlegen die Zeile zu SPEC-099 und die Zeile zu `modul-14-docker-harness.md`. Der Schaden aus N-10 ist damit an zwei neuen Stellen entstanden. | Maintainability | `spec/specification.md` · „die benannte Probe. Das Soll stammt aus dem Manifest“ und `harness/conventions.md` · „fährt es am Host“ | nein — `make docs-check` ist grün | Formatierungsschaden |
| P-8 | LOW | SPEC-103 sagt eine Sperre an der Befehlsposition jedes Segments auch hinter Präfixen zu. Der Hook lässt `go build` nach `sudo -u x`, `env -i`, `nice -n 5` und nach `then` durch. Das Skriptverhalten ist Altbestand. | LH-RB-02, Hard Rule 3.1 | `spec/specification.md` · „an der Befehlsposition jedes Kommandosegments“ | nein — Hook-Aufruf mit Testeingabe | Werkzeugzusage weicht vom Skript ab |
| P-9 | LOW | SPEC-014 nennt die Längengrenze nicht mehr. Für einen Strom unbekannter Länge, der im Lauf 4 GiB überschreitet, fehlt damit ein Fehlercode. | LH-FA-02 | `spec/specification.md` · „Im Lauf erreichte Zeit-, Speicher-, Such- oder Stimmengrenze“ gegen „Für unbekannte Eingabelängen zählt der Adapter“ | nein | Offener Fehlerfall |
| P-10 | INFO | Bei 120 BPM und abwechselnd 0,4 und 1,0 starken Schlägen gewinnt 60 BPM. Nach der Wertformel der Teilungsprobe liegt das Solltempo 12,5 % darunter, die Meldung „mehrdeutig“ entfällt bei der Grenze von 10 %. | LH-FA-123 | `spec/specification.md` · „Liegt dieser höchstens 10 % unter dem des“ | nein — Rechnung | Mehrdeutigkeit nicht gemeldet |
| P-11 | INFO | Die Kontrollrechnungen mit 1200 Spektren, 160 Filtern und 70 Einsatzfolgen nennen weder Seed noch Generator und liegen nicht im Repo. Ein ähnlicher eigener Korpus ergibt bei drei und vier Tönen F1 0,969 statt mindestens 0,98. | Maintainability | `spec/specification.md` · „Die Kontrollrechnung verwendet 1200 zufällige Linienspektren“ | nein | Beleg nicht reproduzierbar |
| P-12 | INFO | Vergleichs-, Raum- und Fehlermaße rechnet nun der Browser neben dem Go-Kern. Eine ADR zu dieser zweiten Umsetzung besteht nicht. Zuständig ist der Architect. | LH-FA-157 | `spec/architecture.md` · „Merkliste rechnen im Browser“ | nein | Entscheidung ohne ADR |

## Status der Befunde N-1 bis N-16

| Nummer | Status | Grundlage |
|---|---|---|
| N-1 | teilweise | Unbestimmt ist erreichbar, die genannten Fälle stimmen bei auskonvergiertem Fit. Offen sind P-2 und P-3 |
| N-2 | teilweise | Der Sinus-Dreiklang stimmt, obertonreiche Einzeltöne nicht, siehe P-1 |
| N-3 | behoben | 120 BPM gewinnt mit Achteln von 5 % und 40 %. Neu ist P-4 |
| N-4 | behoben | Status in Tabelle, JSON-Schema und SPEC-049. Die Anwendungsbedingung fehlt, siehe P-6 |
| N-5 | behoben | Vorschau, Vergleich, Raumantwort und Fehlermaße haben Ablauf und Herkunft |
| N-6 | behoben | Alle Fundstellen von SPEC-011, 012 und 014 verglichen, Rest in P-9 |
| N-7 | behoben | Schritt ist in LH-FA-37.a, LH-FA-38.a und SPEC-066 ein Durchgang |
| N-8 | behoben | `go`, `gofmt`, `go install` und voller Pfad werden gesperrt, Rest in P-8 |
| N-9 | behoben | SPEC-105, Exitcode 1 und `failed` |
| N-10 | behoben | Zeile zu SPEC-049 ist ganz, neue Stellen in P-7 |
| N-11 | behoben | Lesen vor Fortschreiben an beiden Stellen |
| N-12 | behoben | Aussagen stimmen mit `.d-check.yml` und `d-check.mk` überein |
| N-13 | behoben | `harness/README.md` nennt die Gate-Rolle und die abweichende Werkzeugtabelle |
| N-14 | behoben | Sensor-Datei ausgefüllt, Hinweis im Skill entfernt |
| N-15 | behoben | 75 Ziele als LH-QA-01 bis LH-QA-75 benannt |
| N-16 | behoben | Schreibweise entspricht dem Skript |

Aus dem ersten Report sind F-8, F-25 und F-38 behoben. F-1 bleibt wegen P-1 und F-24 wegen P-2 und P-3 teilweise
behoben.

## Nachgerechnete Werte

| Gegenstand | Ergebnis |
|---|---|
| Grundtonproben | 0,01361, 0,02722, 0,03923, 0,36101 und 0,20127 bestätigt |
| Grundtonkorpora | Je 200 Linienspektren, 1 bis 4 Töne, Pegelabstand bis 12 dB, vollständige Teilmengensuche. Sinus und 12 Teiltöne 0,976, Sägezahn 0,939, gemischte Wellenformen 0,970, Formanttöne 0,738, Formanttöne mit Sinus 0,837 |
| Formanttöne | Amplitude 1/j, ein Formant von 6 bis 12 dB zwischen 500 und 2000 Hz, höchstens 25 Teiltöne |
| Einzeltöne im Sägezahnkorpus | 50 Treffer und 38 Fehlalarme, F1 0,725 |
| Filter, Annahmen | Bilineare Modelle bei 48 kHz, Suchband 20 Hz bis 20 kHz, 120 Stützstellen, Rauschen null, −60 oder −50 dB |
| Filter, auskonvergiert | 245 von 245 richtig, Auswahlprobe bestätigt |
| Filter, Anfangsschritt ¼ | 240 von 313 richtig, 61 unbestimmt, 12 falsch. Beispiel ohne Rauschen: Bandpass 1040 Hz mit Güte 3 hat Restfehler 2,4 · 10⁻² |
| Filter, Anfangsschritt ⅛ Oktave | 308 von 315 richtig. Der Ausgang hängt damit an der fehlenden Festlegung |
| Dioden-Leiter 1000 Hz | Rückführung 2: Restfehler 8,2 · 10⁻⁵, Rückführung 8: 6,1 · 10⁻⁴, beide als Leiter dritter Ordnung |
| Hochpass-Kaskade | Ordnung drei 3,5 · 10⁻³, Ordnung vier 1,3 · 10⁻² |
| Pulspfad | 120 BPM, Hop 480, Grundpegel 1 %, 39 Schläge. Der Umschlag liegt zwischen 3,5- und 4-facher Stärke |
| Teilungsprobe | 0,975 gegen 0,525 und Gleichstand bei 0,5 aus der Formel bestätigt |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `spec/specification.md` · SPEC-003 mit JSON-Schema, SPEC-027 | geprüft, ohne Befund außer P-6 |
| `spec/specification.md` · SPEC-007, SPEC-009, SPEC-066, LH-FA-37.a, LH-FA-38.a | Zählung geprüft, ohne Befund |
| `spec/specification.md` · SPEC-105 bis SPEC-108 gegen Fließtext | geprüft, genannte Werte stimmen überein |
| `spec/specification.md` · SPEC-067 bis SPEC-069 gegen LH-FA-157 und Architektur | die Werkstatt betreffende Teile geprüft, ohne Befund außer P-12 |
| `spec/specification.md`, `spec/lastenheft.md` · ARC-Kennungen | geprüft, ohne Befund |
| `spec/architecture.md` · geänderter Abschnitt | geprüft, ohne Befund außer P-12 |
| `README.md` und `README.de.md` | inhaltlich gleich, Ist-Aussagen gegen Repo-Dateien geprüft, ohne Befund |
| `AGENTS.md`, `harness/README.md`, `.harness/skills/reviewer.md` · Änderungen | geprüft, ohne Befund |
| `harness/sensors/environment-check.md` gegen Skript und Inventar | Exitcodes 0, 1 und 2 mit Testinventaren bestätigt, ohne Befund |
| `tools/harness/blocked/` | geprüft, ohne Befund |
| `docs/ui/funktionsabgleich.md` | geänderter Absatz geprüft, Prototyp nicht bedient |
| `make docs-check` | grün |
| `make gates` | nicht ausgeführt, der Lauf schreibt den Gate-Nachweis |
| Unveränderte Abschnitte der Spezifikation | nicht erneut vollständig geprüft |
| Spektralschätzung aus Audio, reale Aufnahmen, Laufzeit und Speicher | nicht geprüft |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 2 |
| MEDIUM | 4 |
| LOW | 3 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Prüfregel verwirft gültigen Fall ·
Vorgeschriebenes Verfahren verfehlt Abnahmegrenze · Regel und Verfahren widersprechen sich ·
Statusregel mehrdeutig · Formatierungsschaden · Werkzeugzusage weicht vom Skript ab · Offener Fehlerfall ·
Mehrdeutigkeit nicht gemeldet · Beleg nicht reproduzierbar · Entscheidung ohne ADR

## Verdikt

**Merge-blockierend:** ja — P-1 und P-2 verfehlen gültige Pflichtfälle der Abnahme, P-3 bis P-6 lassen
Verträge unvollständig oder widersprüchlich.

**Übergabe:** Findings gehen an den Implementer (Rückkante
Review → Plan bei Plan-Defekt); die **Finding-Klassen** gehen zusätzlich
in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst
ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell,
dieses Verdikt) — er wird über Läufe hinweg nicht wieder gelesen, und
muss es nicht. Der Report ersetzt keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat
(Modul 11; anderes Prüf-Artefakt, anderer Eingabe-Kontext).
