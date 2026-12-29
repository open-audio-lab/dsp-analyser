# Review-Report: ui-projekt-fc699bb — 2026-12-29

**Review-Art:** Code — lokale Projektdatei im Prototyp unter `docs/ui/` gegen Lastenheft und Spezifikation.

**Gegenstand:** Die **nicht committeten Änderungen** des Arbeitsbaums gegenüber Commit `fc699bb` an
`docs/ui/prototyp.html`, `docs/ui/README.md` und `docs/ui/*.svg`, ohne Slice. SHA-256 des Prototyps beginnt mit
`dc16aa26cf4c33ab`, der README mit `f74381479f694569`, des neuen Bildes `projekt.svg` mit `f6962fdd0e1d84c9`.
Zeilenangaben gelten für diesen Stand.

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
- `spec/lastenheft.md` — LH-FA-158, LH-QA-77
- `spec/specification.md` — LH-FA-158.a und SPEC-110, nur die Browserteile
- `AGENTS.md` (Hard Rules, besonders §3.7)
- keine ADR und kein offener Slice vorhanden
- `2026-12-29-ui-prototyp-87bd761` als Formvorlage
- Laut README bewusst nicht umgesetzt: RAW eintragen, weitere Dateien eintragen, Zufallswerte

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Das Formular „Projekt anlegen“ ersetzt ein geändertes Projekt ohne Rückfrage. Die Rückfrage prüft nur beim Klick auf „Neues Projekt“. Danach bleibt das Formular offen und das Projekt bedienbar. Im Versuch ging eine danach eingetragene Aufnahme verloren | SPEC-110, LH-QA-77 | `docs/ui/prototyp.html` · `byId('projectCreate').onsubmit` (5594) | nein, kein Gate | Rückfrage vor statt bei dem Ersetzen |
| F-2 | MEDIUM | Während einer laufenden Prüfung bleibt dasselbe Formular aktiv. Wird beim Eintragen einer großen Datei ein neues Projekt angelegt, landet die Aufnahme im neuen Projekt | SPEC-110 | `docs/ui/prototyp.html` · `const lock=on` (5291) | nein, kein Gate | Asynchroner Vorgang ohne Bindung an das Projekt |
| F-3 | MEDIUM | Der in der README beschriebene Weg endet gesperrt. Eine über „Einrichten“ übernommene Aufnahme hat keinen Pfad. Nach dem Öffnen und der Ordnerauswahl bleibt sie „Pfad fehlt“, „Lauf wiederholen“ meldet „Start gesperrt“. „Mit Pfad eintragen“ legt einen zweiten Eintrag an, der Lauf hängt weiter am ersten | LH-FA-158, SPEC-110 | `docs/ui/README.md` · `Nach „Projekt öffnen“ den Projektordner oder einzelne` und `docs/ui/prototyp.html` · `r.path===path)` (5365) | nein, kein Gate | Anleitung führt nicht zum genannten Ergebnis |
| F-4 | MEDIUM | Die Ordnerauswahl prüft einzeln zugeordnete Dateien nicht erneut, meldet aber „Geprüft“. Nach Ändern und nach Löschen der Datei auf dem Datenträger lautete die Meldung weiter „Geprüft · Unverändert 1“ | LH-FA-158.a, LH-QA-77 | `docs/ui/prototyp.html` · `if(ref.path===null` (5329) | nein, kein Gate | Alter Zustand als neue Prüfung gemeldet |
| F-5 | MEDIUM | „Notiz“ öffnet mehrzeilige Notizen in einem einzeiligen Feld. „Übernehmen“ ohne jede Eingabe macht aus zwei Zeilen „Zeile 1Zeile 2“ | LH-QA-77, SPEC-110 | `docs/ui/prototyp.html` · `function editRow` (5502) | nein, kein Gate | Eingabefeld verändert vorhandenen Wert |
| F-6 | MEDIUM | Eine offene Eingabe für Name oder Notiz geht ohne Hinweis verloren, sobald die Ansicht neu entsteht, etwa bei „Projekt speichern“ oder beim Seitenwechsel. Die Datei enthält den Text nicht, das Projekt gilt als gespeichert | LH-FA-158, Maintainability | `docs/ui/prototyp.html` · `function editRow` (5502) | nein, kein Gate | Neuzeichnen verwirft offene Eingabe |
| F-7 | MEDIUM | Ganze Zahlen über 2⁵³ in `config` ändern sich beim Speichern ohne Meldung. Aus `"seed": 9007199254740993` wurde `9007199254740992`. Die README sagt zu, dass fremde Profile erhalten bleiben | LH-QA-77 | `docs/ui/prototyp.html` · `try{value=JSON.parse(text)}` (5184) | nein, kein Gate | Zahlenwert im Rundlauf verändert |
| F-8 | LOW | Ändert sich eine gewählte Datei, zeigt „Lauf vorbereiten“ in Chromium „Nicht lesbar“ statt „Verändert“. Der Start in „Einrichten“ meldet umgekehrt jeden Lesefehler als „Verändert“ | LH-FA-158.a | `docs/ui/prototyp.html` · `const state=!data` (5411) und `state:'changed'});` (5448) | nein, kein Gate | Zustand falsch benannt |
| F-9 | LOW | Beim Öffnen gilt `raw_format: {}` als zulässig, die Zeile zeigt „RAW mit Formatangaben“. Die Pflichtangaben prüft niemand | SPEC-110 | `docs/ui/prototyp.html` · `raw_format:v=>` (5150) | nein, kein Gate | Pflichtangabe ungeprüft |
| F-10 | LOW | „Einrichten“ bleibt an ein ersetztes Projekt gebunden. Nach dem Öffnen von Q steht dort weiter „Aus Projekt P“. Trägt Q dieselbe Kennung `a1`, markiert ein gescheiterter Start die fremde Aufnahme als „Verändert“. Der Hinweis nennt das Profil auch nach geänderten Werten | LH-FA-158.a | `docs/ui/prototyp.html` · `byId('projectOrigin').textContent=` (5433) und `state:'changed'});` (5448) | nein, kein Gate | Herkunft überdauert Projektwechsel |
| F-11 | LOW | Vor dem Einlesen einer Projektdatei besteht keine Größengrenze. Eine versehentlich gewählte große Datei wird ganz in den Speicher geladen | SPEC-110 | `docs/ui/prototyp.html` · `try{value=JSON.parse(text)}` (5184) | nein, kein Gate | Ressourcenbedarf ungeprüft |
| F-12 | LOW | Nach „Mit Pfad eintragen“ der letzten freien Datei liegt der Fokus auf dem Dokument, weil die Schaltfläche verschwindet. Die Tastaturbedienung beginnt wieder am Seitenanfang | SPEC-068, Tastatur | `docs/ui/prototyp.html` · `if(back&&!byId('project').hidden` (5299) | nein, kein Gate | Fokus geht verloren |
| F-13 | INFO | Ein leerer Projektordner bewirkt nichts, die Verweise bleiben „Noch nicht geprüft“ statt „Fehlt“. Beobachtet über die Browsersteuerung, nicht im Dialog | LH-FA-158.a | `docs/ui/prototyp.html` · `if(chosen.length)action` (5586) | nein, kein Gate | Leere Auswahl ohne Rückmeldung |
| F-14 | INFO | Doppelte JSON-Schlüssel nimmt das Öffnen an, der letzte Wert gilt. Die Spezifikation nennt dazu keine Regel | SPEC-110 | `docs/ui/prototyp.html` · `try{value=JSON.parse(text)}` (5184) | nein, kein Gate | Doppelter Schlüssel ohne Hinweis |

Kein Befund berührt die Quelldateien. Der Prototyp schreibt nur Downloads.

## Ausgeführte Prüfungen ohne Befund

| Gegenstand | Ergebnis |
|---|---|
| SHA-256 | 13 Längen von 0 bis 100 003 Byte in zufälligen Teilen gleich der Browserfunktion |
| Kontrollfall 158 | Unverändert, verändert bei gleicher Größe, fehlend, anderer Name, ohne Pfad und ungeprüft richtig |
| Unzulässige Dateien | Doppelte Kennung, `..`, zwei absolute Pfade, Version, leerer Name, unbekanntes Feld, Kennung, Größe |
| Bindung beim Start | Nach der Vorbereitung geänderte Datei auf dem Datenträger verhindert den Start |
| Neuladen im laufenden Auftrag | Projekt und Auftrag bleiben, Verweis ungeprüft, Lauf danach mit derselben Aufnahme übernommen |
| Zuordnen mehrerer Dateien | Aufnahme und heruntergeladenes Ergebnis über den Inhalt gefunden, Wiederholen danach möglich |
| Sitzungsspeicher zu klein | Hinweis im Projekt erscheint |
| 1000 Aufnahmen | Öffnen und Anzeigen in 60 ms unter virtueller Browserzeit, daher nur als Funktionsprobe gewertet |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `docs/ui/prototyp.html` | geprüft, F-1 bis F-14 |
| `docs/ui/README.md` | geprüft, F-3 und die Zusage zu F-7. Keine Kennung, Chronik oder Planung |
| `docs/ui/projekt.svg` | Text gelesen, stimmt mit README und Ansicht überein, ohne Befund |
| Übrige `docs/ui/*.svg` | Unterschied in `einrichten.svg` gelesen, sonst nur Umfang des Unterschieds, ohne Befund |
| Kommentare im geänderten Quelltext, AGENTS §3.7 | gelesen, ohne Befund |

**Nur gelesen:** F-11, Rückgängig, Entfernen mit Sperren, WAV-, CSV- und JSONL-Export nach dem Umbau,
Profilübernahme aus der Synthese, Warnung vor dem Schließen.

**Nicht geprüft:** Firefox, echte Dateidialoge, abgebrochene Downloads, Screenreader, schmale Fenster, Darstellung der
Bilder, Dateien über 40 MB, gleichzeitiger Speicherbedarf von großem Projekt und langem Auftrag, Austausch mit der CLI.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 7 |
| LOW | 5 |
| INFO | 2 |

**Finding-Klassen dieses Laufs:** Rückfrage vor statt bei dem Ersetzen ·
Asynchroner Vorgang ohne Bindung an das Projekt · Anleitung führt nicht zum genannten Ergebnis ·
Alter Zustand als neue Prüfung gemeldet · Eingabefeld verändert vorhandenen Wert ·
Neuzeichnen verwirft offene Eingabe · Zahlenwert im Rundlauf verändert · Zustand falsch benannt ·
Pflichtangabe ungeprüft · Herkunft überdauert Projektwechsel · Ressourcenbedarf ungeprüft · Fokus geht verloren ·
Leere Auswahl ohne Rückmeldung · Doppelter Schlüssel ohne Hinweis

## Verdikt

**Merge-blockierend:** ja, wegen F-1 bis F-7.

**Übergabe:** Findings gehen an den Implementer (Rückkante
Review → Plan bei Plan-Defekt); die **Finding-Klassen** gehen zusätzlich
in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst
ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell,
dieses Verdikt) — er wird über Läufe hinweg nicht wieder gelesen, und
muss es nicht. Der Report ersetzt keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat
(Modul 11; anderes Prüf-Artefakt, anderer Eingabe-Kontext).
