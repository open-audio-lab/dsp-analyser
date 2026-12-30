# Review-Report: ui-prototyp-klangbausteine, zweiter Lauf — 2026-12-30

**Review-Art:** Code — Nachprüfung der Befunde K-1 bis K-12 und Prüfung der Korrekturen unter `docs/ui/`.

**Gegenstand:** Die **nicht committeten Änderungen** des Arbeitsbaums gegenüber Commit `11b58f2` an
`docs/ui/prototyp.html`, `docs/ui/README.md` und `docs/ui/funktionsabgleich.md`, ohne Slice. SHA-256 des Prototyps
beginnt mit `518686736a3c532c`, der README mit `e8a8ad885385a2f6`, des Funktionsabgleichs mit `19f3af57f877011c`.
Zeilenangaben gelten für diesen Stand.

**Skill:** `.harness/skills/reviewer.md` @ `cf010e7` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-30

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

- `2026-12-30-ui-prototyp-klangbausteine` mit den Befunden K-1 bis K-12
- `spec/lastenheft.md` — die dort genannten LH-FA
- `spec/specification.md` — SPEC-068 und SPEC-069
- `AGENTS.md` (Hard Rules, besonders §3.7)
- keine ADR und kein offener Slice vorhanden
- Laut Auftrag nicht Gegenstand: fehlende Berechnung, auch für Sample- und ADSR-Zeiten bis 10 s

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| L-1 | MEDIUM | Ein Klick auf einen Befund in der Zeitachse wählt ihn nur halb. Rahmen und „Befund anhören“ wechseln, Liste und Beschreibung bleiben beim vorigen Befund. Nach Klick auf „Prüfton unbekannt“ steht dort weiter „Chorus erkannt“, zu hören ist [0,96000). Mit Filter „Treffer“ lässt sich so auch ein ausgeblendeter Befund wählen und abspielen, damit kehrt das Verhalten aus E-4 zurück. Beobachtet bei allen drei Breiten, bei jedem Klick auf einen anderen Befund an der Cursorstelle | SPEC-068 (Befundnavigation), LH-FA-157 | `docs/ui/prototyp.html` · `if(hit)active=hit.index;` (2111) | nein, kein Gate | Aktion wirkt auf nicht angezeigten Eintrag |
| L-2 | LOW | Wechselt der gewählte Befund durch die Cursorposition, folgt der Rahmen in der Zeitachse nicht. Nach „Chorus erkannt“ und Frame 80 000 nennen Liste und Beschreibung „Prüfton unbekannt“, der Rahmen steht noch um „Chorus erkannt“. Er folgt erst beim nächsten Neuzeichnen | SPEC-068 | `docs/ui/prototyp.html` · `if(next!==active){active=next;highlight()}` (1372) | nein, kein Gate | Ansichten zeigen verschiedenen Stand |
| L-3 | MEDIUM | Eine Rücknahme in der Werkstatt kommt im Klangbaustein nicht an. Übertragen werden nur Abweichungen von der Vorgabe. Nach Übernahme von Rauschen „Rosa“ und Phase 90, danach „Aus“ und 0, stehen im Baustein weiter „Rosa“ und 90. Beim Kompressor bleibt „RMS“ mit weichem Knie, obwohl „Peak“ und „Hart“ bestätigt und übernommen sind. Ein Hinweis auf den abweichenden Stand fehlt | SPEC-069 (Übernahme), LH-FA-58, LH-FA-104 | `docs/ui/prototyp.html` · `const differs=i=>seen[i]&&(!e.skip\|\|values[i]!==fields[i].initial)` (4709) | nein, kein Gate | Übernahme lässt bestätigten Wert aus |
| L-4 | LOW | Die Übernahme von „Modulation“ legt immer einen weiteren Operator an. Wer nur FM mit 200 Hz Hub bestätigt, erhält „Operator 2 · Modulator · 5 Hz · 50 %“. Die Aufgabe bietet keine Wahl ohne diesen Operator, die Zweioszillator-Modulation lässt sich nicht übertragen | LH-FA-59 | `docs/ui/prototyp.html` · `Operator:2,2,8;Operatorziel:Modulator` (4472) | nein, kein Gate | Übernahme legt ungewollten Eintrag an |
| L-5 | LOW | Bei ungültiger Nummer landen Eingaben beim zuletzt gültigen Eintrag. Mit Verbindung 33 und Tiefe 77 meldet die Matrix „Noch nicht übernommen · Verbindung 1“ und zeigt die 77 nach der Rückkehr dort als offene Änderung | LH-FA-66, SPEC-069 | `docs/ui/prototyp.html` · `if(e.perAt.includes(i))keepDraft(e);` (4751) | nein, kein Gate | Eingabe falschem Eintrag zugeordnet |
| L-6 | LOW | War „Geladene Audiodatei“ gewählt und die Datei wird durch eine FLAC-Datei ersetzt, meldet der Baustein „Es gilt weiter der vorherige Stand“, führt aber weiter „Geändert · … · Sample Geladene Audiodatei“. Diese Datei gibt es nicht mehr | SPEC-068 | `docs/ui/prototyp.html` · `+' Es gilt weiter der vorherige Stand.'` (4645) | nein, kein Gate | Meldung widerspricht Zustand |
| L-7 | INFO | Eine Textdatei in UTF-16 mit Endung `.wav` erhält „MP3 erkannt“, wenn ihr erstes Zeichen zur Rahmenprüfung passt, hier „T“ | LH-FA-26 | `docs/ui/prototyp.html` · `const frame=a===255&&(b&224)===224` (2526) | nein, kein Gate | Zustand weiter benannt als geprüft |

Alle Befunde sind in Chromium 117 ausgeführt.

## Reproduktion

| ID | Schritte |
|---|---|
| L-1 | Beispieldatei, Module „Chorus erkennen“ und „THD und Intermodulation“, starten, in der Zeitachse auf „Prüfton unbekannt“ klicken, Liste vergleichen, „Befund anhören“. Danach mit Filter „Treffer“ |
| L-2 | Wie L-1, „Chorus erkannt“ in der Liste wählen, Cursor-Frame 80 000 eingeben |
| L-3 | „Werkstatt“, „Oszillator einstellen“, Rauschen „Rosa“, Phase 90, bestätigen, übernehmen. Zurück, „Aus“ und 0, bestätigen, übernehmen. „Kompression“ mit „RMS“ und „Weich“ ebenso |
| L-4 | „Werkstatt“, „Modulation“, FM mit Hub 200, bestätigen, übernehmen |
| L-5 | „Modulationsmatrix“, Verbindung 33, Tiefe 77, Verbindung 4, Verbindung 1 |
| L-6 | WAV-Datei laden, Synthesizer, „Sample und Körner“ mit „Geladene Audiodatei“, FLAC-Datei wählen, Synthesizer |
| L-7 | UTF-16-Text mit Byte-Order-Mark, erstes Zeichen „T“, als `utf16.wav` wählen |

## Stand von K-1 bis K-12

| ID | Stand | Prüfung | Beobachtung |
|---|---|---|---|
| K-1 | teilweise | ausgeführt | Zeitgleiche Befunde stehen in eigenen Zeilen, 15 Befunde ohne Überdeckung, auch gezoomt. Wahl in der Liste zeigt einen Rahmen. Wahl per Klick siehe L-1 |
| K-2 | behoben | ausgeführt | LFO-Rate 7 Hz und Stufe 1 bleiben, nur Attack geht mit. Der Hinweis nennt mitgehende Werte. Folge siehe L-3 |
| K-3 | behoben | ausgeführt | Alle genannten Eingaben sind bedienbar. Eine Folge aus Note-on, CC 74, Pitch Bend und Parameterautomation lässt sich anlegen. Zeiten bis 10 s stehen als „ADSR bis 10 s“ bereit |
| K-4 | behoben | ausgeführt | Nur zutreffende Felder erscheinen, im Klangbaustein und in der Werkstatt. Überlappung nur bei „Granular“ |
| K-5 | behoben | ausgeführt | Offene Eingaben bleiben je Nummer erhalten und werden genannt, auch ungültige. Rand siehe L-5 |
| K-6 | behoben | ausgeführt | Faktor folgt der Nummer, ein eigener Wert 6,5 bleibt |
| K-7 | behoben | ausgeführt | Verstimmung 12 gilt trotz Phase 400, beide Fehler sind markiert, der geltende Wert wird genannt. Rand siehe L-6 |
| K-8 | behoben | ausgeführt | Projekt, Vergleichsdatei und Datei ohne Endung melden „MP3 erkannt“ oder „FLAC erkannt“ |
| K-9 | behoben | ausgeführt | Alle fünf Begriffe führen zum richtigen Modul, „Nassanteil“ auch zu „Chorus-Stereobreite“ |
| K-10 | behoben | ausgeführt | WAV wird geladen, MP3 als „Nicht übernommen“ genannt |
| K-11 | behoben | ausgeführt | Leere MP3-Datei wird abgewiesen, FLAC mit Endung `.wav` erkannt, WAV mit Endung `.mp3` geladen. Rest siehe L-7 |
| K-12 | behoben | ausgeführt | Klangbausteine werden mit zurückgesetzt |

## Ausgeführte Prüfungen ohne Befund

| Gegenstand | Ergebnis |
|---|---|
| Werkstattaufgaben | Alle 156 mit ihren Vorgaben geprüft und bestätigt, jede zeigt ihren Bericht |
| Bedingte Felder | Alle Bezeichnungen und Werte der Regeln existieren. Ein verborgener ungültiger Wert fällt auf die Vorgabe zurück und sperrt nicht |
| Zahlen und Feldlisten | 156 Aufgaben, 15 Bereiche, 421 Felder, 83 Übergaben. Alle 156 Zeilen des Funktionsabgleichs stimmen mit den Feldern überein |
| Darstellung der Klangbausteine | Kein Querscrollen bei 1280 × 864, 768 × 1024 und 360 × 800 |
| Tastatur | 73 Schritte mit Tab durch die Klangbausteine je Breite, kein verdeckter Fokus |
| Dateien | ID3, MPEG-Rahmen, FLAC über 6,5 MB, Ogg, AAC, RAW, Text und schneller Dateiwechsel richtig gemeldet. Beim Ablegen gilt die geladene Datei weiter |
| Ältere Projektdatei | Öffnet ohne Einwand, beide Profile ausführbar |
| Modulsuche | „Filter“, „Delay“, „Chorus“, „Hall“ und weitere Begriffe finden die erwarteten Module |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `docs/ui/prototyp.html` | Unterschied ganz gelesen und ausgeführt, L-1 bis L-7 |
| Kommentare im geänderten Quelltext, AGENTS §3.7 | gelesen, ohne Befund |
| `docs/ui/README.md`, `docs/ui/funktionsabgleich.md` | Änderungen gelesen, Zahlen geprüft, ohne Befund. Keine Kennung, Chronik oder Planung |

**Nicht geprüft:** Firefox, Screenreader, Touchbedienung, echte Dateidialoge, hörbarer Ton (nur Auswahl und Zustand),
Browserzoom, Breiten unter 360 Pixeln, die unveränderten Bilder und die Befunde G-1 bis G-6. Die Dateiproben liefen nur
bei 1280 × 864, die Übernahmen bei 1280 × 864 und 360 × 800.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 2 |
| LOW | 4 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:**
Aktion wirkt auf nicht angezeigten Eintrag ·
Ansichten zeigen verschiedenen Stand ·
Übernahme lässt bestätigten Wert aus ·
Übernahme legt ungewollten Eintrag an ·
Eingabe falschem Eintrag zugeordnet ·
Meldung widerspricht Zustand ·
Zustand weiter benannt als geprüft

## Verdikt

**Merge-blockierend:** ja, wegen L-1 und L-3.

**Übergabe:** Findings gehen an den Implementer (Rückkante
Review → Plan bei Plan-Defekt); die **Finding-Klassen** gehen zusätzlich
in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst
ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell,
dieses Verdikt) — er wird über Läufe hinweg nicht wieder gelesen, und
muss es nicht. Der Report ersetzt keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat
(Modul 11; anderes Prüf-Artefakt, anderer Eingabe-Kontext).
