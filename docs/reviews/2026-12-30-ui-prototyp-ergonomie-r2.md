# Review-Report: ui-prototyp-ergonomie, Folgelauf — 2026-12-30

**Review-Art:** Code — Nachprüfung der Korrekturen am Prototyp unter `docs/ui/` gegen Prüfauftrag, Lastenheft und
Spezifikation.

**Gegenstand:** Die **nicht committeten Änderungen** des Arbeitsbaums gegenüber Commit `3f7ac61` an
`docs/ui/prototyp.html` und `docs/ui/README.md` nach dem Report `2026-12-30-ui-prototyp-ergonomie`, ohne Slice.
SHA-256 des Prototyps beginnt mit `a74ca20a956b6ebc`, der README mit `b09a23598de411a8`. Die Bilder sind seit dem
ersten Lauf unverändert. Zeilenangaben gelten für diesen Stand.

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

- Prüfauftrag statt Slice-Plan. `docs/ui/` ist beschreibend, ohne Kennungen, Chronik und Planung
- `2026-12-30-ui-prototyp-ergonomie` mit E-1 bis E-14
- `2026-12-29-ui-prototyp-c3ba019` und `2026-12-29-ui-projekt-fc699bb` für die Stichprobe
- `spec/lastenheft.md` — LH-FA-156 bis LH-FA-158
- `spec/specification.md` — SPEC-067 und SPEC-068, nur die Browserteile
- `AGENTS.md` (Hard Rules, besonders §3.7)
- keine ADR und kein offener Slice vorhanden

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| G-1 | MEDIUM | Endet ein Auftrag bei getrennter Verbindung, sagt „Sitzung beenden?“ „Es ist kein Ergebnis vorhanden.“ Nach „Erneut verbinden“ wäre das vollständige Ergebnis da. Wer der Rückfrage folgt, verwirft es ohne Warnung | SPEC-067, LH-FA-156 | `docs/ui/prototyp.html` · `:'Es ist kein Ergebnis vorhanden.';` (2926) | nein, kein Gate | Rückfrage nennt Verlust nicht |
| G-2 | LOW | „Ausblenden“ springt an den Seitenanfang, weil der Fokus auf die Navigation wechselt. In „Einrichten“ ging der Bildlauf von 708 auf 0, bei 360 Pixeln Breite von 1008 auf 0. „Erneut verbinden“ in der Meldung wirkt bei laufendem Auftrag ebenso (500 auf 0) | Prüfauftrag Punkt 4, Maintainability | `docs/ui/prototyp.html` · `byId(result?'navResult':'navRun').focus()` (6916) und `byId('navRun').focus()}` (3148) | nein, kein Gate | Bildlauf springt nach Bedienung |
| G-3 | LOW | Bei gefilterten Befunden sperrt die laufende Wiedergabe „Befund anhören“ an der Befundgrenze. Lag der Fokus darauf, fällt er auf das Dokument | SPEC-068, Tastatur | `docs/ui/prototyp.html` · `byId('listen').disabled=!e;` (1359) | nein, kein Gate | Fokus geht verloren |
| G-4 | LOW | Rest von E-5: Liegt der Fokus in der Rangliste, bleibt beim Auftragsende der alte Bezug „Beispiel · gefilterter Sägezahn“ ohne Hinweis stehen. „Modell und Rest zeigen“ verwendet danach das Beispiel statt des Auftrags | LH-FA-157, `docs/ui/README.md` | `docs/ui/prototyp.html` · `.contains(document.activeElement))compareSources();` (2219) | nein, kein Gate | Ansicht nach Zustandswechsel nicht erneuert |
| G-5 | INFO | Bei getrennter Verbindung nennt die Meldung den Stand veraltet und die Navigation bleibt gesperrt, das Laufprotokoll in „Werkstatt“ zeigt aber bereits „96 000 Frames · Abgeschlossen“ | SPEC-068 | `docs/ui/prototyp.html` · `for(const event of job?.events` (3050) | nein, kein Gate | Ansichten zeigen verschiedenen Stand |
| G-6 | INFO | Steht die Seite am Anfang, verschiebt die erscheinende Meldung den Inhalt um 76 Pixel nach unten (1280 × 864, „Stimmen“). Ein Klick in diesem Moment kann ein anderes Element treffen | Maintainability | `docs/ui/prototyp.html` · `#jobNotice{position:sticky;top:0;` (413) | nein, kein Gate | Inhalt verschiebt sich ohne Eingabe |

Alle Befunde sind in Chromium 117 ausgeführt. In G-6 ist der Fehlklick eine Folgerung, gemessen ist die Verschiebung.

## Reproduktion

| ID | Schritte |
|---|---|
| G-1 | Starten, „Verbindungsverlust ausprobieren“, „FFT & IR“, Ende abwarten, „Sitzung beenden“ |
| G-2 | Starten, „Einrichten“, nach unten scrollen, Ende abwarten, „Ausblenden“. Für den zweiten Fall Verbindung trennen, „Einrichten“, scrollen, „Erneut verbinden“ |
| G-3 | „Chorus-Beispiel öffnen“, Filter „Messlücken“, „Auswahl löschen“, ab Frame 80 000 abspielen, Fokus auf „Befund anhören“, Frame 81 600 abwarten |
| G-4 | Synthesizer wählen, starten, „Hypothesen“, „Variantenvergleich“, Fokus auf „Modell und Rest zeigen“, Ende abwarten, Eingabetaste |
| G-5 | Starten, Verbindung trennen, Ende in „Werkstatt“ abwarten, „Werkstatt“ erneut wählen, Laufprotokoll öffnen |
| G-6 | Starten, „Stimmen“, ohne Scrollen das Ende abwarten |

## Stand von E-1 bis E-14

| ID | Stand | Prüfung | Beobachtung |
|---|---|---|---|
| E-1 | behoben | ausgeführt | „Ergebnisse“ bleibt bis zum Verbinden gesperrt, auch über den Hash. Danach nennen Kopf und Export Auftrag 43, `end_frame` 48 000. Abbruch bei getrennter Verbindung zeigt den Teilstand von 43 |
| E-2 | behoben | ausgeführt | Navigation zeigt „getrennt“, eine Meldung bietet „Erneut verbinden“, die Startsperre nennt den Grund |
| E-3 | behoben | ausgeführt | Meldung in drei Ansichten bei 1280, 360 und 320 Pixeln nach dem Scrollen sichtbar. Folge siehe G-2 |
| E-4 | behoben | ausgeführt | Bei ausgeblendetem Befund gesperrt mit Text, Cursor und Auswahl bleiben. Folge siehe G-3 |
| E-5 | teilweise | ausgeführt | Rangliste erneuert sich, außer bei Fokus darin, siehe G-4 |
| E-6 | behoben | ausgeführt | Fokus steht auf der neuen Schaltfläche |
| E-7 | behoben | ausgeführt | Je 45 Schritte Tab und Umschalt+Tab bei vier Breiten ohne verdeckten Fokus |
| E-8 | behoben | ausgeführt | Bei 320 Pixeln kein Querscrollen, auch mit 12 s Dauer. Zeitachse nach der Befundwahl bei y 381 von 560 |
| E-9 | behoben | ausgeführt | Aufnahme lädt im Lauf und bei getrennter Verbindung, Start bis zum Abschluss gesperrt, danach richtig |
| E-10 | behoben | ausgeführt | Befundkarten und Effektfamilien bei 320 und 360 Pixeln einspaltig |
| E-11 | behoben | ausgeführt | Nach Ablehnung steht „Möglich sind Mono oder Stereo mit 48 kHz“ |
| E-12 | behoben | ausgeführt | Fehlertexte je Regler, „Messwerte übernehmen“ räumt sie ab |
| E-13 | behoben | gelesen | README beschränkt die Aussage auf den Zeitverlauf |
| E-14 | behoben | ausgeführt | Text wechselt beim Abschluss. Getrennter Fall siehe G-1 |

## Stichprobe früherer Befunde

| ID | Stand | Beobachtung |
|---|---|---|
| N-5 | nicht zurückgekehrt | Zweite Datei wird genannt, MP3 lässt die geladene WAV-Datei bestehen, auch im Lauf |
| N-6 | nicht zurückgekehrt | `bild.png` wird mit Grund abgewiesen |
| N-7 | nicht zurückgekehrt | Erste Schritte bei 320 × 560 frei, Fokus wechselt von der Leiste auf „Analyse starten“ |
| N-8 | nicht zurückgekehrt | Verhalten wie in der README beschrieben |
| F-1 | nicht zurückgekehrt | Rückfrage erscheint beim Klick und beim Anlegen |
| F-2 | nicht zurückgekehrt | Projektaktionen während der Prüfung gesperrt, 45-MB-Datei landet auch nach Seitenwechsel im richtigen Projekt |
| F-3 | nicht zurückgekehrt | Speichern, öffnen, zuordnen und wiederholen mit demselben Eintrag, ein zweiter Lauf lässt sich übernehmen |
| F-6 | nicht zurückgekehrt | Offene Notiz übersteht Auftragsende und Seitenwechsel, „Projekt speichern“ schreibt sie |
| F-10 | nicht zurückgekehrt | Hinweis auf die Herkunft verschwindet nach dem Projektwechsel |

## Ausgeführte Prüfungen ohne Befund

| Gegenstand | Ergebnis |
|---|---|
| Getrennt und Neuladen | Vor und nach dem Ende richtig, gleiche Kennung, Ergebnis danach zugänglich |
| Getrennt und Sitzungsende | Auftrag und Meldung entfernt, nächster Start läuft |
| Meldung ausgeblendet | Kehrt bei getrennter Verbindung mit der nächsten Ansicht zurück |
| Haftende Leisten bei 320 und 360 Pixeln | Meldung mit Startleiste und Projektmeldung ohne verdeckten Fokus in „Einrichten“, „Projekt“, „Werkstatt“, „Stimmen“ und „Hypothesen“ |
| Befund während der Wiedergabe | Ohne Filter 0, 1, 2 an den Grenzen. Mit „Messlücken“ nur zwischen 72 000 und 81 600 gewählt, Schleife bleibt im Bereich |

Die Audio-Uhr stand in dieser Umgebung still. Die Wiedergabeproben ersetzen sie durch die Systemuhr.
Unmittelbar nach einem Seitenwechsel lag „Aufgabe auswählen“ bei 320 × 560 einmalig unter der Startleiste. Mit 400 ms
Abstand trat das nicht auf, daher kein Befund.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `docs/ui/prototyp.html` | Korrekturen gelesen und ausgeführt, G-1 bis G-6 |
| Kommentare im geänderten Quelltext, AGENTS §3.7 | gelesen, ohne Befund |
| `docs/ui/README.md` | Änderungen gelesen, ohne Befund. Keine Kennung, Chronik oder Planung |
| `docs/ui/*.svg` | seit dem ersten Lauf unverändert, nicht erneut geprüft |

**Nicht geprüft:** Firefox, Screenreader (auch die Ansage der Meldung), Touchbedienung, echte Dateidialoge, hörbarer
Ton, Browserzoom, voller Sitzungsspeicher sowie N-9 bis N-11 und die übrigen Befunde der F-Reihe.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 3 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:**
Rückfrage nennt Verlust nicht ·
Bildlauf springt nach Bedienung ·
Fokus geht verloren ·
Ansicht nach Zustandswechsel nicht erneuert ·
Ansichten zeigen verschiedenen Stand ·
Inhalt verschiebt sich ohne Eingabe

## Verdikt

**Merge-blockierend:** ja, wegen G-1. E-1 bis E-4 blockieren nicht mehr.

**Übergabe:** Findings gehen an den Implementer (Rückkante
Review → Plan bei Plan-Defekt); die **Finding-Klassen** gehen zusätzlich
in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst
ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell,
dieses Verdikt) — er wird über Läufe hinweg nicht wieder gelesen, und
muss es nicht. Der Report ersetzt keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat
(Modul 11; anderes Prüf-Artefakt, anderer Eingabe-Kontext).
