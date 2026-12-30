# Review-Report: ui-prototyp-ergonomie — 2026-12-30

**Review-Art:** Code — Bedienung des Prototyps unter `docs/ui/` gegen Prüfauftrag, Lastenheft und Spezifikation.

**Gegenstand:** Die **nicht committeten Änderungen** des Arbeitsbaums gegenüber Commit `3f7ac61` an
`docs/ui/prototyp.html`, `docs/ui/README.md`, `docs/ui/ergebnisse.svg`, `docs/ui/hypothesen.svg` und
`docs/ui/quellenvergleich.svg`, ohne Slice. SHA-256 des Prototyps beginnt mit `047f474c164479e3`, der README mit
`182df1c3398e072d`. Zeilenangaben gelten für diesen Stand.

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

- Prüfauftrag mit acht Punkten statt Slice-Plan. `docs/ui/` ist beschreibend, ohne Kennungen, Chronik und Planung
- `spec/lastenheft.md` — LH-FA-156 bis LH-FA-158, LH-QA-75
- `spec/specification.md` — SPEC-067 und SPEC-068, nur die Browserteile
- `AGENTS.md` (Hard Rules, besonders §3.7)
- `2026-12-29-ui-prototyp-c3ba019` und `2026-12-29-ui-projekt-fc699bb` als frühere Befunde
- keine ADR und kein offener Slice vorhanden
- Laut Auftrag nicht Gegenstand: Güte der Rechenverfahren und der Tastaturweg zur Zeitachse

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| E-1 | HIGH | Endet ein Auftrag bei getrennter Verbindung, während eine andere Ansicht offen ist, gibt der nächste Seitenwechsel „Ergebnisse“ frei, ohne das Ergebnis aufzubauen. Die Seite zeigt Kennung, Datei und Kurven des vorigen Auftrags, Export und Projektübernahme verwenden den neuen. Der Export zu Auftrag 43 (48 000 Frames) nannte `end_frame` 96 000 und `complete` | SPEC-067, LH-FA-156 | `docs/ui/prototyp.html` · `byId('navResult').disabled=!result;` (2184) und `else heldViews.push(view)` (3116) | nein, kein Gate | Ansicht und Export aus verschiedenen Aufträgen |
| E-2 | MEDIUM | Der Verbindungsverlust ist nur in „Analyse“ sichtbar. In den anderen Ansichten steht der Fortschritt in der Navigation ohne Hinweis still. Nach dem Ende nennt „Einrichten“ den Auftrag weiter „läuft“ und sperrt den Start, eine Meldung erscheint nicht | SPEC-068 (Verbindungsverlust markiert den Stand als veraltet) | `docs/ui/prototyp.html` · `byId('navRun').textContent='2 · Analyse'+(phase===2` (3169) | nein, kein Gate | Veralteter Stand ohne Kennzeichnung |
| E-3 | MEDIUM | Die Meldung zum Auftragsende steht am Seitenanfang und bleibt nach dem Scrollen unsichtbar. Ihre Unterkante lag bei 1280 × 864 in „Einrichten“ 372, in „Projekt“ 377 und in „Werkstatt“ 90 Pixel über dem Fenster, bei 360 × 800 in „Einrichten“ 1892 Pixel | LH-FA-156, Prüfauftrag Punkt 4 | `docs/ui/prototyp.html` · `<div id="jobNotice" class="between" hidden>` (498) | nein, kein Gate | Wirkung außerhalb des Sichtbereichs |
| E-4 | MEDIUM | „Befund anhören“ spielt einen Befund, den der Filter ausblendet. Bei „Messlücken“ enthält die Liste nur die Messlücke, zu hören ist „Chorus erkannt“. Bei „Nicht erkannt“ steht „Keine Befunde für diese Auswahl.“, die Schaltfläche bleibt aktiv, startet die Schleife [0,72000) und versetzt Cursor und Auswahl | LH-FA-157, SPEC-068 (Befundnavigation) | `docs/ui/prototyp.html` · `byId('listen').disabled=!e;` (1348) | nein, kein Gate | Aktion wirkt auf ausgeblendeten Eintrag |
| E-5 | LOW | Endet ein Syntheseauftrag bei offenem Register „Variantenvergleich“, bleibt dort „Beispiel · gefilterter Sägezahn“ mit dessen Rangliste stehen. Erst ein Registerwechsel zeigt „Auftrag 42“ | LH-FA-157, `docs/ui/README.md` | `docs/ui/prototyp.html` · `if(id==='hyp'&&!abPair)abChanged();` (2202) | nein, kein Gate | Ansicht nach Zustandswechsel nicht erneuert |
| E-6 | LOW | Das Auftragsende baut in „Werkstatt“ die Schnellzugriffe neu auf. Lag der Fokus darauf, fällt er auf das Dokument, die Tastaturbedienung beginnt am Seitenanfang | SPEC-068, Tastatur | `docs/ui/prototyp.html` · `readyTool();showShortcuts(currentTask)}` (2200) | nein, kein Gate | Fokus geht verloren |
| E-7 | LOW | Die haftende Wiedergabeleiste verdeckt den Fokus. Bei Umschalt+Tab von „Befund anhören“ lagen die Befundkarten bei y 4 bis 85, die Leiste reicht bis 56, Zeitraum und Urteil sind verdeckt. Beobachtet bei 1280 und 768 Pixeln Breite, der Abstand für Schaltflächen wirkt in der scrollbaren Liste nicht | SPEC-068, Tastatur | `docs/ui/prototyp.html` · `summary,#plot,.tablebox){scroll-margin-top:76px}` (404) | nein, kein Gate | Fokus verdeckt |
| E-8 | LOW | Bei 320 Pixeln ragt die Zeitangabe der Wiedergabeleiste aus dem Rahmen, die Seite scrollt waagerecht (321 Pixel, ab 10 s Dauer 325). Bei 320 × 560 beginnt die Zeitachse nach der Befundwahl erst bei y 586, entgegen der Zusage am Kommentar „ist der Anfang der Zeitachse im Fenster“ | SPEC-068 (ab 320 Pixeln) | `docs/ui/prototyp.html` · `.transport{flex-wrap:nowrap}` (399) und `function showPlot(){` (1363) | nein, kein Gate | Inhalt überragt schmales Fenster |
| E-9 | LOW | In „Projekt“ endet „In „Einrichten“ laden“ während eines Auftrags erst nach dem Lesen der Aufnahme mit „Es läuft bereits ein Auftrag.“ Die Schaltfläche ist nicht gesperrt. Ein Syntheseprofil lädt im selben Zustand, auch „Einrichten“ nimmt währenddessen neue Dateien an | LH-FA-158, Prüfauftrag Punkt 4 | `docs/ui/prototyp.html` · `if(running())throw Error('Es läuft bereits ein Auftrag.');` (6612) | nein, kein Gate | Gleiche Aktion je Eingabeart verschieden gesperrt |
| E-10 | LOW | Unter 720 Pixeln stehen die Effektfamilien und die Befundkarten in zwei Spalten, zuvor standen die Familien in einer. Die Spezifikation verlangt Eingaben und Aktionen von 320 bis unter 720 Pixeln einspaltig | SPEC-068 (schmales Fenster) | `docs/ui/prototyp.html` · `#loopFamilies{grid-template-columns:repeat(2,minmax(0,1fr))}` (257) | nein, kein Gate | Layout weicht von Spezifikation ab |
| E-11 | LOW | Nach einer abgelehnten Datei steht im Profil „Keine gültige Datei“ und darunter „Noch ungeprüft“. Die Prüfung ist zu diesem Zeitpunkt erfolgt | SPEC-068 (Medienangaben) | `docs/ui/prototyp.html` · `:'Noch ungeprüft';` (2409) | nein, kein Gate | Zustand falsch benannt |
| E-12 | INFO | Eine gültige Eingabe in einem zweiten Chorus-Regler löscht den Fehlertext des ersten. Dessen Feld bleibt mit 99 als ungültig markiert, der Grund fehlt. Der Vergleichsstand verhält sich ebenso | LH-FA-157 (Feld und Grenze) | `docs/ui/prototyp.html` · `byId('trialError').textContent='';draw();` (1208) | nein, kein Gate | Fehlergrund durch andere Eingabe gelöscht |
| E-13 | INFO | Die README sagt ohne Einschränkung, die Wiedergabeleiste bleibe beim Scrollen sichtbar. Sie haftet nur im Abschnitt „Zeitverlauf“. Bei 360 Pixeln Breite ist sie neben den Chorus-Reglern nicht zu sehen | Maintainability | `docs/ui/README.md` · `Die Wiedergabeleiste bleibt beim Scrollen sichtbar.` (50) | nein, kein Gate | Beschreibung weiter als Verhalten |
| E-14 | INFO | Endet der Auftrag bei offener Rückfrage „Sitzung beenden?“, steht dort weiter „läuft noch. Er wird abgebrochen“. Der Vergleichsstand verhält sich ebenso | SPEC-067 | `docs/ui/prototyp.html` · `byId('gateLoss').textContent=running()` | nein, kein Gate | Ansicht nach Zustandswechsel nicht erneuert |

E-1 ist HIGH, weil der Skill Ergebnisrevisionen und Abschluss zum kritischen Pfad zählt und der Fehler falsche Dateien
erzeugt. Der Zustand war im Vergleichsstand nur über die Zurück-Taste des Browsers erreichbar, weil die Navigation
gesperrt blieb. Jetzt liegt er auf dem vorgesehenen Bedienweg.

Alle Befunde sind in Chromium 117 ausgeführt. Nur gelesen ist die Ursache in E-7.

## Reproduktion

| ID | Schritte |
|---|---|
| E-1 | „Chorus-Beispiel öffnen“, „Einrichten“, eigene WAV-Datei mit 1 s wählen, starten, „Verbindungsverlust ausprobieren“, „FFT & IR“, Ende abwarten, „Einrichten“, „Ergebnisse“. Kopf nennt Auftrag 42 und `messung.wav`, das Exportmenü Auftrag 43. Ohne vorigen Auftrag bleibt der Kopf leer. Nach Abbruch von 43 bei getrennter Verbindung steht dort „Auftrag 42 · Abgeschlossen“ |
| E-2 | Starten, „Verbindungsverlust ausprobieren“, „Einrichten“, Ende abwarten |
| E-3 | Starten, andere Ansicht öffnen, nach unten scrollen, Ende abwarten |
| E-4 | „Chorus-Beispiel öffnen“, Filter „Messlücken“ oder „Nicht erkannt“, „Befund anhören“ |
| E-5 | Synthesizer wählen, starten, „Hypothesen“, „Variantenvergleich“, Ende abwarten |
| E-6 | Starten, „Werkstatt“, „Zeitachsen koppeln“, Fokus auf „Laufenden Auftrag 42 ansehen“, Ende abwarten |
| E-7 | „Chorus-Beispiel öffnen“, zu „Befund anhören“ am oberen Rand scrollen, Umschalt+Tab |
| E-8 | Fenster 320 × 560, „Chorus-Beispiel öffnen“, zweiten Befund wählen. Für 325 Pixel eine Datei mit 12 s bei Sekunde 11 |
| E-9 | Projekt mit Aufnahme und Profil anlegen, Auftrag starten, „Projekt“, „In „Einrichten“ laden“ |
| E-10 | Fenster 320 oder 360 Pixel breit, „Hypothesen“ |
| E-11 | „Eigene WAV-Datei“, Textdatei mit Endung `.wav` wählen |
| E-12 | „Chorus-Beispiel öffnen“, Rate 99, danach Tiefe 2 |
| E-13 | Fenster 360 × 800, „Chorus-Beispiel öffnen“, zu den Reglern scrollen |
| E-14 | Starten, „Sitzung beenden“, Ende abwarten |

## Ausgeführte Prüfungen ohne Befund

| Gegenstand | Ergebnis |
|---|---|
| Navigation im laufenden Auftrag | Zurück, Vorwärts und geänderter Hash ziehen den Nutzer nicht weg, `#ergebnisse` führt zur Analyse |
| Neuladen | Laufender Auftrag öffnet „Analyse“ unter gleicher Kennung, nach dem Ende bleibt die Ansicht |
| Abbruch | Rückfrage übersteht den Seitenwechsel, Abbruch mit Wechsel meldet den Teilstand, Abschluss während der Rückfrage öffnet „Ergebnisse“ |
| Sitzungsende im Auftrag | Auftrag, Ergebnis und Meldung sind danach entfernt |
| Datei ablegen im Auftrag | Neue Datei steht in „Einrichten“, das Ergebnis gehört zur gestarteten Datei |
| Export | Kennung, Umfang und Dateiname bei Auswahl richtig, Escape setzt den Fokus auf „Exportieren“, Sitzungsrückfrage bleibt unberührt |
| Befundwahl | Bei 360, 768 und 1280 Pixeln Breite Zeitachse im Fenster, Schleife 1,5 bis 1,7 s, Seitenwechsel beendet die Wiedergabe |
| 71 Befunde | Liste scrollt in sich, gewählter Befund sichtbar, kein Querscrollen |
| Chorus-Regler | Kurve bei 360 Pixeln zusammen mit allen Reglern sichtbar, folgt Zoom und Breite |
| Übernehmen beim Beispiel | Grund steht unter dem Kopf, die Ansicht bleibt |
| Register | Pfeiltasten, Pos1, Ende, Tab und Rückkehr richtig, verborgenes Register hält Schleife und Wiedergabe an |
| „Spuren vergleichen“ | Grund nennt fehlende Spuren und verschwindet mit dem Beispielpaar |
| Medienangaben | WAV mono und stereo, RAW, Testsignal und Synthese richtig |

## Stand früherer Befunde

| ID | Stand | Prüfung |
|---|---|---|
| N-1 | nicht zurückgekehrt | ausgeführt, Projektaufnahme bleibt nach Neuladen im Auftrag gesperrt |
| N-2 | nicht zurückgekehrt | ausgeführt, Tabelle öffnet sich bei allen vier Breiten im Fenster |
| N-3 | nicht zurückgekehrt | ausgeführt, Startleiste nennt den Ablehnungsgrund |
| N-4 | nicht zurückgekehrt | ausgeführt, 155 Schritte mit „Pfeil auf“ ohne verdeckte Mitte. Dieselbe Klasse an neuer Stelle in E-7 |
| N-5 bis N-11 | nicht erneut geprüft | Änderungen am Ablegen gelesen |
| F-1 bis F-14 | nicht erneut geprüft | Änderungen am Projektteil gelesen, sie berühren nur Übernahme und Ablegen |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `docs/ui/prototyp.html` | Unterschied ganz gelesen und ausgeführt, E-1 bis E-12 und E-14 |
| Kommentare im geänderten Quelltext, AGENTS §3.7 | gelesen, Klassen eingehalten. Die Zusage an `showPlot` siehe E-8 |
| `docs/ui/README.md` | Änderungen geprüft, E-13. Keine Kennung, Chronik oder Planung |
| `docs/ui/ergebnisse.svg`, `docs/ui/hypothesen.svg`, `docs/ui/quellenvergleich.svg` | gerendert, zwei mit der Ansicht verglichen, ohne Befund |

**Nicht geprüft:** Firefox, Screenreader (auch die Ansage der Meldung zum Auftragsende), Touchbedienung, echte
Dateidialoge, hörbarer Ton (nur Schleifengrenzen und Zustand der Wiedergabe), Browserzoom, voller Sitzungsspeicher,
Projektdateien über CLI und die Bilder außerhalb des Unterschieds.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 1 |
| MEDIUM | 3 |
| LOW | 7 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:**
Ansicht und Export aus verschiedenen Aufträgen ·
Veralteter Stand ohne Kennzeichnung ·
Wirkung außerhalb des Sichtbereichs ·
Aktion wirkt auf ausgeblendeten Eintrag ·
Ansicht nach Zustandswechsel nicht erneuert ·
Fokus geht verloren ·
Fokus verdeckt ·
Inhalt überragt schmales Fenster ·
Gleiche Aktion je Eingabeart verschieden gesperrt ·
Layout weicht von Spezifikation ab ·
Zustand falsch benannt ·
Fehlergrund durch andere Eingabe gelöscht ·
Beschreibung weiter als Verhalten

## Verdikt

**Merge-blockierend:** ja, wegen E-1 bis E-4.

**Übergabe:** Findings gehen an den Implementer (Rückkante
Review → Plan bei Plan-Defekt); die **Finding-Klassen** gehen zusätzlich
in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst
ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell,
dieses Verdikt) — er wird über Läufe hinweg nicht wieder gelesen, und
muss es nicht. Der Report ersetzt keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat
(Modul 11; anderes Prüf-Artefakt, anderer Eingabe-Kontext).
