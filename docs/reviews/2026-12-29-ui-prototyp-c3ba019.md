# Review-Report: ui-prototyp-c3ba019 — 2026-12-29

**Review-Art:** Code — Bedienung des Prototyps unter `docs/ui/` gegen Lastenheft und Spezifikation, mit Nachprüfung
eines früheren Reports.

**Gegenstand:** Commit `c3ba019`, `docs/ui/prototyp.html` und `docs/ui/README.md`, ohne Slice. Zusätzlich der Stand der
Befunde F-1 bis F-14 aus `2026-12-29-ui-projekt-fc699bb`. Zeilenangaben gelten für diesen Commit.

**Skill:** `.harness/skills/reviewer.md` @ `cf010e7` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-29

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
- `spec/lastenheft.md` — LH-FA-156 bis LH-FA-158, LH-QA-77
- `spec/specification.md` — LH-FA-158.a und SPEC-110, nur die Browserteile
- `AGENTS.md` (Hard Rules, besonders §3.7)
- keine ADR und kein offener Slice vorhanden
- Laut Auftrag nicht Gegenstand: Güte der Rechenverfahren und in der README genannte Grenzen

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | MEDIUM | Nach dem Neuladen startet „Einrichten“ eine Aufnahme aus dem Projekt, ohne sie zu lesen. Die wiederhergestellte Eingabe trägt die Kennung der Aufnahme, aber keine Datei. Im Versuch lief der Auftrag trotz gelöschter Datei („Noch nicht geprüft“) und trotz Zustand „Verändert“, der Lauf ließ sich danach zu `a1` übernehmen. Ohne Neuladen und über „In „Einrichten“ laden“ war derselbe Start gesperrt | LH-FA-158, LH-FA-158.a | `docs/ui/prototyp.html` · `if(saved.cfg.kind==='file')localInput=saved.input` (2380) und `!input.file)return startJob()` (5523) | nein, kein Gate | Wiederhergestellter Zustand umgeht Prüfung |
| N-2 | MEDIUM | „Als Tabelle“ steht über der Zeitachse, die Tabelle öffnet sich rund 980 Pixel tiefer (390 Pixel breites Fenster: 1210). Bei 1280 × 1000 und 1920 × 1080 lag sie nach dem Klick außerhalb des Fensters. Ein Hinweis fehlt, ein zweiter Klick schließt sie wieder | LH-FA-157, Maintainability | `docs/ui/prototyp.html` · `<button id="tableMode"` (573) und `function setTable(on)` (1730) | nein, kein Gate | Wirkung außerhalb des Sichtbereichs |
| N-3 | MEDIUM | Bei schmalem Fenster nennt die Startleiste nicht den Ablehnungsgrund. Nach einer defekten WAV-Datei und nach „Start gesperrt“ wegen geänderter Aufnahme steht dort „Bitte eine gültige WAV-Datei auswählen.“ Der Grund stand im Profil bei y 2087 und y 1647, Fensterhöhe 800 | LH-FA-156 (getrennt prüfbare Fehler) | `docs/ui/prototyp.html` · `byId('quickInfo').textContent=data.error` (2067), `byId('validation').textContent=err.message` (2123) | nein, kein Gate | Fehlergrund an sichtbarer Stelle durch allgemeinen Text ersetzt |
| N-4 | MEDIUM | In der Aufgabenliste verschwindet der Fokus beim Weg nach oben unter der haftenden Bereichsüberschrift. Bei 155 Schritten mit „Pfeil auf“ war die fokussierte Schaltfläche 19-mal ganz und 17-mal teilweise verdeckt. Die Eingabetaste öffnet dann eine nicht sichtbare Aufgabe | LH-FA-157, Tastatur | `docs/ui/prototyp.html` · `#choices h3{position:sticky` (305) und `byId('choices').onkeydown` (5762) | nein, kein Gate | Fokus verdeckt |
| N-5 | LOW | Abgelegte Dateien gehen teils ohne Hinweis unter. Von zwei WAV-Dateien gilt die erste, von Projektdatei und WAV nur die Projektdatei, auch die Sperre während einer Projektprüfung meldet nichts. Eine abgelegte MP3-Datei oder ein Ordner entfernt die bereits geladene WAV-Datei | LH-FA-156, Maintainability | `docs/ui/prototyp.html` · `if(running()||projectWork)return` (5697) und `loadWav(files[0])` (5701) | nein, kein Gate | Eingabe ohne Rückmeldung verworfen |
| N-6 | LOW | Auf der Projektseite trägt das Ablegen jede Datei als Aufnahme ein. Im Versuch standen `bild.png` und `lied.mp3` als Aufnahmen im Projekt. Die Dateiauswahl derselben Seite filtert auf Audiodateien | LH-FA-158 | `docs/ui/prototyp.html` · `return addRecordings(files.map(file=>({file,path:null})))` (5700) | nein, kein Gate | Ablegen prüft weniger als Auswählen |
| N-7 | LOW | Die Startleiste verdeckt Fokus oder lässt ihn verlieren. Bei 320 × 560 lagen „Synth + Filter ausprobieren“ und mit zweizeiligem Fehlertext elf Bedienelemente mit der Mitte unter der bis zu 125 Pixel hohen Leiste. Liegt der Fokus auf der Leiste und „Analyse starten“ kommt durch Scrollen ins Bild, fällt er auf das Dokument | LH-FA-156, Tastatur | `docs/ui/prototyp.html` · `scroll-margin-bottom:80px` (371) und `new IntersectionObserver` (5761) | nein, kein Gate | Fokus verdeckt |
| N-8 | LOW | Die README nennt beim Neuladen nur noch Entwürfe als verloren. Ohne Auftrag gehen alle Eingaben in „Einrichten“ verloren, nach einem Auftrag die seither geänderten, einschließlich einer neu gewählten Datei. Der Browser fragt dabei nicht nach | Maintainability | `docs/ui/README.md` · `Beim Neuladen gehen Entwürfe verloren` (80) | nein, kein Gate | Beschreibung unvollständig |
| N-9 | LOW | Der Kommentar zum Ablegen enthält neben der Zusage einen Satz im Konjunktiv über die verworfene Alternative. Wegen der Zusage im ersten Satz nicht HIGH | AGENTS §3.7 | `docs/ui/prototyp.html` · `Der Browser würde sie sonst anstelle der Seite anzeigen.` (5687) | nein, kein Gate | Kommentar beschreibt verworfene Alternative |
| N-10 | INFO | Der Name der Aufgabenliste sagt „Auswahl mit Pfeiltasten“, die Tasten bewegen nur den Fokus. Die README beschreibt es richtig. Nach Tab und Umschalt+Tab steht der Fokus auf der gewählten statt auf der zuletzt erreichten Aufgabe | LH-FA-157 | `docs/ui/prototyp.html` · `aria-label="Aufgaben, Auswahl mit Pfeiltasten"` (708) | nein, kein Gate | Beschriftung weicht von Wirkung ab |
| N-11 | INFO | Die Zahlenprüfung erfasst nur die Schreibweise ohne Punkt und Exponent. `9007199254740993.0` und `9007199254740993e0` nimmt das Öffnen an und ändert sie beim Speichern | LH-QA-77 | `docs/ui/prototyp.html` · `else if(/^-?\d+$/.test(t)` (5227) | nein, kein Gate | Zahlenwert im Rundlauf verändert |

N-1 bis N-8, N-10 und N-11 sind in Chromium nachgestellt, N-9 ist gelesen.

## Stand der früheren Befunde

| ID | Stand | Prüfung | Beobachtung |
|---|---|---|---|
| F-1 | behoben | ausgeführt | Rückfrage erscheint beim Anlegen erneut, „Projekt behalten“ erhält beide Aufnahmen |
| F-2 | behoben | ausgeführt | Formular während der Prüfung gesperrt, 60-MB-Datei landet im richtigen Projekt, Ablegen bleibt wirkungslos |
| F-3 | behoben | ausgeführt | Übernehmen, speichern, öffnen, Ordner wählen, Pfad nachtragen, Lauf wiederholen gelingt mit demselben Eintrag |
| F-4 | behoben | ausgeführt | Geänderte Einzeldatei nach der Ordnerauswahl nicht mehr „Unverändert“, sondern „Nicht lesbar“ |
| F-5 | behoben | ausgeführt | Zweizeilige Notiz bleibt nach „Übernehmen“ gleich |
| F-6 | behoben | ausgeführt | Entwurf übersteht Seitenwechsel und Ablegen, „Projekt speichern“ schreibt ihn in die Datei |
| F-7 | behoben | ausgeführt | Zahl wird mit Feldpfad abgelehnt. Andere Schreibweisen siehe N-11 |
| F-8 | teilweise | ausgeführt | Startmeldung nennt beide Möglichkeiten. Der Zustand einer geänderten Einzeldatei lautet in Chromium weiter „Nicht lesbar“ |
| F-9 | behoben | ausgeführt | Leeres Objekt, fehlende, unbekannte und unzulässige Angaben werden mit Feldpfad abgelehnt |
| F-10 | behoben | ausgeführt | Nach dem Öffnen von Q verschwindet der Hinweis, der gescheiterte Start lässt `a1` in Q unberührt |
| F-11 | teilweise | gelesen | Dateien ohne `{` am Anfang werden nach 4096 Byte abgelehnt. Für große JSON-Dateien besteht keine Grenze |
| F-12 | behoben | ausgeführt | Fokus steht danach auf „Aufnahme hinzufügen“ |
| F-13 | behoben | ausgeführt | Leerer Ordner ergibt „Fehlt“. Nur über die Browsersteuerung geprüft |
| F-14 | behoben | ausgeführt | Mehrfacher Schlüssel wird abgelehnt, auch in `config` und mit Escape-Schreibweise |

## Ausgeführte Prüfungen ohne Befund

| Gegenstand | Ergebnis |
|---|---|
| Neuladen mit additivem Synthesizer | Teiltöne, Module und Werte gleich, Chorus kehrt mit der Beispieldatei zurück |
| Neuladen nach Abbruch | Kennung, Status und Meldung gleich |
| Ablegen im laufenden Auftrag | Ohne Wirkung, der Auftrag läuft weiter |
| Ablegen einer Projektdatei bei Änderungen | Rückfrage erscheint, Fokus auf „Projekt behalten“ |
| Ablegen auf dem Dateifeld | Datei wird einmal geladen |
| Mehrfache Schlüssel | Gleiche Schlüssel in verschiedenen Objekten und Schlüsseltext in Werten bleiben zulässig |
| Startleiste | Kein Flackern beim Scrollen, bei 390 und 768 Pixeln Breite kein verdeckter Fokus, kein Querscrollen |
| Auftrag nur mit Tonerkennung | Messwertfeld zeigt Ausschnitt und Töne, die Pegelzeile fehlt richtig |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `docs/ui/prototyp.html` | Änderungen des Commits und Projektteil geprüft, N-1 bis N-7 und N-9 bis N-11 |
| `docs/ui/README.md` | Änderungen und Abschnitt Projektdatei geprüft, N-8. Keine Kennung, Chronik oder Planung |
| `docs/ui/*.svg`, `docs/ui/funktionsabgleich.md` | nicht im Commit, nicht geprüft |

**Nur gelesen:** F-11, N-9 und in N-5 die fehlende Meldung während einer Projektprüfung.

**Nicht geprüft:** Firefox, Screenreader, Touchbedienung, echte Dateidialoge, Ziehen aus einem Dateimanager (das
Ablegen lief über die Browsersteuerung), voller Sitzungsspeicher, Projektdateien über 60 MB, Browserzoom.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 4 |
| LOW | 5 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:**
Wiederhergestellter Zustand umgeht Prüfung ·
Wirkung außerhalb des Sichtbereichs ·
Fehlergrund an sichtbarer Stelle durch allgemeinen Text ersetzt ·
Fokus verdeckt ·
Eingabe ohne Rückmeldung verworfen ·
Ablegen prüft weniger als Auswählen ·
Beschreibung unvollständig ·
Kommentar beschreibt verworfene Alternative ·
Beschriftung weicht von Wirkung ab ·
Zahlenwert im Rundlauf verändert

## Verdikt

**Merge-blockierend:** ja, wegen N-1 bis N-4.

**Übergabe:** Findings gehen an den Implementer (Rückkante
Review → Plan bei Plan-Defekt); die **Finding-Klassen** gehen zusätzlich
in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst
ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell,
dieses Verdikt) — er wird über Läufe hinweg nicht wieder gelesen, und
muss es nicht. Der Report ersetzt keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat
(Modul 11; anderes Prüf-Artefakt, anderer Eingabe-Kontext).
