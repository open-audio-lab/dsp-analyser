# Review-Report: ui-prototyp-klangbausteine — 2026-12-30

**Review-Art:** Code — Bedienung des Prototyps unter `docs/ui/` gegen Prüfauftrag, Lastenheft und Spezifikation.

**Gegenstand:** Commit `11b58f2` gegenüber `51d241c` an `docs/ui/prototyp.html`, `docs/ui/README.md` und
`docs/ui/funktionsabgleich.md`, ohne Slice. SHA-256 des Prototyps beginnt mit `e66fe4d26754cf17`, der README mit
`75e3bba306e22642`. Zeilenangaben gelten für diesen Stand.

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

- Prüfauftrag mit vier Punkten statt Slice-Plan. `docs/ui/` ist beschreibend, ohne Kennungen, Chronik und Planung
- `spec/lastenheft.md` — LH-FA-23, 26, 58, 59, 60, 62, 65, 66, 69, 70, 85, 100, 104, 114, 137, 147, 156 und 157
- `spec/specification.md` — SPEC-068 und SPEC-069, dazu LH-FA-65.a, LH-FA-69.a und LH-FA-104.a in Auszügen
- `AGENTS.md` (Hard Rules, besonders §3.7)
- `2026-12-30-ui-prototyp-ergonomie` und `2026-12-30-ui-prototyp-ergonomie-r2` als frühere Befunde
- keine ADR und kein offener Slice vorhanden
- Laut Auftrag nicht Gegenstand: fehlende Berechnung und fehlendes Dekodieren

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| K-1 | MEDIUM | Befunde eines Moduls mit gleichem Zeitbereich liegen in der Zeitachse deckungsgleich übereinander, sichtbar ist nur der letzte. Bei „THD und Intermodulation“ verdeckt das grüne „Rauschboden −92 dBFS“ das unbestimmte „Prüfton unbekannt“ vollständig, bei „Chorus-Stereobreite“ verdeckt „Nassanteil 32 %“ den Hinweis „Nur ein Kanal“. Auch die Wahl des verdeckten Befunds in der Liste holt ihn nicht hervor, ein Klick in die Spur wählt immer den obersten. Im Vorgängerstand überlappte bei denselben Modulen keine Beschriftung | SPEC-068 (überlappende Befunde, Befundnavigation), LH-FA-23, 100, 137, 147 | `docs/ui/prototyp.html` · `body+=rect(x,y+25,w>5?w-2:3,27,color);` (1891) mit den Befunden ab `docs/ui/prototyp.html` · `0-2000 - Kein Clipping` (4844) | nein, kein Gate | Befund in der Zeitachse verdeckt |
| K-2 | MEDIUM | „ADSR in den Synthesizer übernehmen“ überträgt mehr, als die Schaltfläche nennt. LFO-Rate, Generator und die gewählte Stufe werden mit den Werten der Aufgabe überschrieben. Eine eingestellte LFO-Rate von 7 Hz wurde 2 Hz, Stufe 1 mit 900 ms und 80 % wurde 250 ms und 50 %, geändert war in der Aufgabe nur Attack. Der Hinweis verspricht „Nur die genannten Einstellungen“, eine Rückmeldung fehlt | SPEC-069 (Übernahme nur nach expliziter Wahl), LH-FA-65 | `docs/ui/prototyp.html` · `bindTool("Modulation erzeugen",'ADSR in den Synthesizer übernehmen'` (5234) | nein, kein Gate | Übernahme überschreibt nicht genannte Werte |
| K-3 | MEDIUM | Mehrere in den Beschreibungen genannte Eingaben haben weiterhin keinen Bedienweg in Klangbaustein und zugehöriger Aufgabe. LH-FA-58: Stimmungsverhältnis und Bandbegrenzung des Rauschens. LH-FA-59: kaskadierte Operatoren. LH-FA-62: Wahl des Samples und Hüllkurve. LH-FA-65: LFO-Phase, Tempobezug, Loop, Trigger und Retrigger, außerdem enden Attack und Decay bei 500 ms und Release bei 900 ms statt bei 10 s. LH-FA-69: Stimmung, Ziel und Verlauf der Parameterautomation, zudem lässt sich trotz des Titels „MIDI-Ereignisse“ nur ein Ereignis halten, eine Folge aus Note, CC und Pitch Bend also nicht. Der Funktionsabgleich nennt diese Lücken nicht | Prüfauftrag Punkt 1, genannte LH-FA | `docs/ui/prototyp.html` · `{task:"Automation",title:'MIDI-Ereignisse',skip:0}` (4567) und `docs/ui/prototyp.html` · `Automation\|L\|MIDI-Kanal` (4465) | nein, kein Gate | Bedienweg deckt Beschreibung nicht |
| K-4 | LOW | Felder ohne Bezug zur gewählten Art bleiben bedienbar und ungekennzeichnet. Bei FM stehen AM-Tiefe und PM-Index offen, bei „Pitch Bend“ Note, Velocity und Controllerwert, beim LFO die Stufen. Im Modus „Sample“ nennt der Baustein „Mittlere Überlappung 0,8 Körner gleichzeitig“, obwohl keine Körner entstehen | Maintainability, SPEC-068 | `docs/ui/prototyp.html` · `note:v=>['Mittlere Überlappung'` (4563) | nein, kein Gate | Wirkungsloses Feld ohne Kennzeichnung |
| K-5 | LOW | Ein nicht übernommener Eintrag geht beim Wechsel der Nummer ohne Hinweis verloren. In der Modulationsmatrix waren Quelle, Ziel und Tiefe nach Eingabe von Verbindung 2 weg. Auch eine offene Änderung an einem vorhandenen Eintrag ist nicht erkennbar, die Liste zeigt 2,5, das Feld 3,5 | SPEC-069 (Entwurf erhalten), LH-FA-66 | `docs/ui/prototyp.html` · `const row=e.entries.get(n)??e.fresh?.(n)` (4614) | nein, kein Gate | Entwurf geht ohne Hinweis verloren |
| K-6 | LOW | Die Aufgabe „Teiltöne formen“ behält beim Wechsel auf Teilton 3 den Frequenzfaktor 1. Die Übernahme legt „Teilton 3 · Frequenzfaktor 1“ an, einen zweiten Grundton. Im Klangbaustein ist die Vorgabe für Teilton 3 der Faktor 3 | LH-FA-60 | `docs/ui/prototyp.html` · `Teilton:1,1,32;Frequenzfaktor:1,0.1,64` (4456) | nein, kein Gate | Vorgabe je Ansicht verschieden |
| K-7 | LOW | Der Kommentar sagt zu, dass alle anderen gültigen Eingaben sofort gelten. Ist ein Feld ungültig, gilt im ganzen Baustein keine weitere Änderung. Bei Phase 400 wurde die gültige Verstimmung 12 nicht übernommen und fehlte in der Zusammenfassung. Bei zwei Fehlern ist nur der erste markiert. Dass der letzte gültige Stand weiter gilt, sagt die Meldung nicht | AGENTS §3.7 (Zusage), SPEC-068 | `docs/ui/prototyp.html` · `// Eingaben je Eintrag gelten erst nach „übernehmen“, alle anderen gültigen Eingaben sofort.` (4578) | nein, kein Gate | Kommentar verspricht mehr als der Code |
| K-8 | LOW | Eine MP3- oder FLAC-Aufnahme im Projekt endet bei „In „Einrichten“ laden“ mit „Ungültiger WAV-Header.“ Die neue Rückmeldung erscheint nur beim Weg über „Einrichten“. Eine FLAC-Datei ohne Endung erhält beim Ablegen ebenfalls die WAV-Meldung | Prüfauftrag Punkt 2, LH-FA-26 | `docs/ui/prototyp.html` · `return {name:entry.name,...decodeWav(data),file,` (6821) | nein, kein Gate | Gleiche Datei je Weg verschieden gemeldet |
| K-9 | LOW | Die Modulsuche findet die neuen Messgrößen nicht. „LUFS“, „Clippingquote“, „Rauschboden“, „Balance“ und „Bandenergie“ ergeben keinen Treffer, „Nassanteil“ nur „Delay“. Beim Kompressor sind Hold, Knie und RMS auffindbar. Auch der Text „Liefert: …“ nennt die ergänzten Größen nicht | LH-FA-156, SPEC-069 (Suche nach Parametern) | `docs/ui/prototyp.html` · `terms:taskName+' '+searchTerms[taskName]` (4864) | nein, kein Gate | Neuer Inhalt nicht auffindbar |
| K-10 | INFO | Werden eine MP3- und eine WAV-Datei zusammen abgelegt, wählt der Prototyp die erste und meldet die ladbare WAV-Datei als „Nicht übernommen“ | LH-FA-156 | `docs/ui/prototyp.html` · `const first=files.find(audio)??files[0];` (7032) | nein, kein Gate | Ladbare Datei übergangen |
| K-11 | INFO | „MP3 erkannt“ beruht allein auf der Endung. Eine leere Datei `leer.mp3` erhält dieselbe Rückmeldung | LH-FA-26 | `docs/ui/prototyp.html` · `const packed=file.name.match(` (2541) | nein, kein Gate | Zustand weiter benannt als geprüft |
| K-12 | INFO | „Synth + Filter ausprobieren“ setzt den Synthesizer zurück, die Klangbausteine behalten ihre Werte. „Synth zurücksetzen“ setzt beide zurück | Maintainability | `docs/ui/prototyp.html` · `resetModule(blocks[0]);harmonics(1); formFields.get('engine')` (3059) | nein, kein Gate | Zurücksetzen je Weg verschieden |

Alle Befunde sind in Chromium 117 ausgeführt. In K-3 ist das Fehlen der Felder an der Feldliste geprüft.
K-10 und die Meldung im Projekt aus K-8 beruhen auf Code, den der Commit nicht geändert hat.

## Reproduktion

| ID | Schritte |
|---|---|
| K-1 | Beispieldatei, Module „THD und Intermodulation“ und „Chorus-Stereobreite“ wählen, starten, Zeitachse mit der Befundliste vergleichen, „Prüfton unbekannt“ wählen |
| K-2 | Synthesizer, „LFO, freie Hüllkurve und Schrittfolge“, Rate 7, Stufe 1 mit 900 ms und 80 % übernehmen. „Werkstatt“, „Modulation erzeugen“, Attack 80, prüfen, bestätigen, „ADSR in den Synthesizer übernehmen“ |
| K-3 | Synthesizer, alle Klangbausteine öffnen. Für die Ereignisfolge „MIDI-Ereignisse“ |
| K-4 | „AM, FM, PM und Ringmodulation“ auf FM stellen, „Sample und Körner“ im Modus „Sample“ lesen |
| K-5 | „Modulationsmatrix“, Quelle „Velocity“, Ziel „Resonanz“, Tiefe −50, Verbindung 2 eingeben, zurück auf 1 |
| K-6 | „Werkstatt“, „Teiltöne formen“, Teilton 3, prüfen, bestätigen, übernehmen |
| K-7 | „Phase, Verstimmung und Rauschen“, Phase 400, Verstimmung 12 |
| K-8 | Projekt anlegen, MP3-Datei ablegen, Profil hinzufügen, „In „Einrichten“ laden“ |
| K-9 | „Einrichten“, „Modul suchen“, „LUFS“ |
| K-10 | MP3- und WAV-Datei gemeinsam ablegen, MP3 zuerst |
| K-11 | Leere Datei mit Endung `.mp3` wählen |
| K-12 | Phase 90 eintragen, „Synth + Filter ausprobieren“ |

## Ausgeführte Prüfungen ohne Befund

| Gegenstand | Ergebnis |
|---|---|
| Darstellung bei 1280 × 864, 768 × 1024 und 360 × 800 | Kein Querscrollen und kein Überstand bei geöffneten Klangbausteinen, in den Ergebnissen kein Querscrollen |
| Tastatur | 83 Schritte mit Tab durch alle Bausteine je Breite, kein verdeckter Fokus. Listeneintrag und „Entfernen“ setzen den Fokus passend |
| Grenzen und Meldungen | Leeres Feld, Dezimalzahl, Teilton 33, Verbindung 33, LFO-Rate 0,001, Pitch Bend 8192, Schleife außerhalb und Start nach Ende nennen Feld und Grenze oder Regel |
| Berechnete Angaben | Modulationsindex 5 bei 100 Hz Hub und 20 Hz, Überlappung 0,8 bei 40 ms und 20 Körnern |
| Übernahme aus der Werkstatt | Alle neun Aufgaben übertragen ihre bestätigten Werte, Rückweg genannt. Einschränkungen siehe K-2 und K-6 |
| Zurücksetzen | Je Baustein, „Synth zurücksetzen“ und Quellenwechsel wie beschrieben |
| FLAC und MP3 | Dialog, Ablegen, Großschreibung, Wechsel von und zu WAV, RAW und Beispieldatei, schneller Dateiwechsel und Ablegen im Lauf. Beim Ablegen gilt die geladene Datei weiter |
| Live-Aufnahme und Signalrouting | Hinweis nennt Betriebsart, Zugang und Ersatzweg, Schaltfläche führt zur Dateiwahl oder zum Filter |
| Tracking | −100 bis 200 % entspricht k von −1 bis 2 |
| Ältere Projektdatei | Im Vorgängerstand gespeichert, zwei Profile mit je 46 Modulen, öffnet ohne Einwand. Das Syntheseprofil lädt und läuft |
| Auftrag aus dem Vorgängerstand | Aus dem Sitzungsspeicher wiederhergestellt, Zustand richtig |
| Auftrag und Profil | Enthalten keine Werte der Klangbausteine |
| Zahlen und Feldlisten | 156 Aufgaben, 15 Bereiche, 396 Felder, 83 Übergaben. Alle 156 Zeilen des Funktionsabgleichs stimmen mit den Feldern überein |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `docs/ui/prototyp.html` | Unterschied ganz gelesen und ausgeführt, K-1 bis K-12 |
| Kommentare im geänderten Quelltext, AGENTS §3.7 | gelesen, Klassen eingehalten. Falsche Zusage siehe K-7 |
| `docs/ui/README.md` | Änderungen gelesen, Zahlen geprüft, ohne Befund. Keine Kennung, Chronik oder Planung |
| `docs/ui/funktionsabgleich.md` | Änderungen gelesen, Feldlisten geprüft. Fehlende Angaben siehe K-3 |
| Satz zur gesperrten Werkstatt | berichtigt, stimmt mit dem Verhalten überein |

**Nicht geprüft:** Firefox, Screenreader, Touchbedienung, echte Dateidialoge, hörbarer Ton, Browserzoom, Breiten unter
360 Pixeln, die unveränderten Bilder und der Stand der Befunde G-1 bis G-6.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 3 |
| LOW | 6 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:**
Befund in der Zeitachse verdeckt ·
Übernahme überschreibt nicht genannte Werte ·
Bedienweg deckt Beschreibung nicht ·
Wirkungsloses Feld ohne Kennzeichnung ·
Entwurf geht ohne Hinweis verloren ·
Vorgabe je Ansicht verschieden ·
Kommentar verspricht mehr als der Code ·
Gleiche Datei je Weg verschieden gemeldet ·
Neuer Inhalt nicht auffindbar ·
Ladbare Datei übergangen ·
Zustand weiter benannt als geprüft ·
Zurücksetzen je Weg verschieden

## Verdikt

**Merge-blockierend:** ja, wegen K-1 bis K-3.

**Übergabe:** Findings gehen an den Implementer (Rückkante
Review → Plan bei Plan-Defekt); die **Finding-Klassen** gehen zusätzlich
in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst
ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell,
dieses Verdikt) — er wird über Läufe hinweg nicht wieder gelesen, und
muss es nicht. Der Report ersetzt keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat
(Modul 11; anderes Prüf-Artefakt, anderer Eingabe-Kontext).
