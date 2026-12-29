# Review-Report: projektdatei-c6fd0f8 — 2026-12-29

**Review-Art:** Design — Nachprüfung der Befunde X-1 bis X-15.

**Gegenstand:** `8eb5dcd..c6fd0f8` unter `spec/` auf `projektdatei-entwurf`, ohne Slice

**Skill:** `.harness/skills/reviewer.md` @ `c6fd0f8` ·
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

- Nutzerauftrag statt Slice-Plan: X-1 bis X-15 beheben
- Entscheidungen des Nutzers, nicht geprüft: Priorität Muss, kein Pfad für Dateien außerhalb des Projektordners mit
  Anzeige „Pfad fehlt“, keine eigene Größen- oder Mengengrenze
- Report `2026-12-29-projektdatei-8eb5dcd` mit den Befunden X-1 bis X-15
- `spec/lastenheft.md` — LH-FA-03, LH-FA-54, LH-FA-158, LH-QA-05, LH-QA-77
- `spec/specification.md` — LH-FA-158.a, LH-FA-26.a, SPEC-001, SPEC-004, SPEC-044, SPEC-052, SPEC-067, SPEC-069,
  SPEC-110, SPEC-111
- `spec/architecture.md` — Tabellen in §1, §2 und §4, Ablauf zu LH-FA-158
- `AGENTS.md` (Hard Rules)
- keine ADR und kein offener Slice vorhanden

---

## Status der Befunde X-1 bis X-15

Zeilen gelten für `c6fd0f8`, ohne Dateiangabe in `spec/specification.md`.

| Nummer | Status | Grundlage |
|---|---|---|
| X-1 | behoben | Zeile 9560 führt `unchecked` ein. Lastenheft und Zeile 11885 binden die Prüfung an die Auswahl |
| X-2 | behoben | Zeilen 9555 und 9562 prüfen die zugeordnete Datei. Zeile 9595 enthält den Gegenfall |
| X-3 | behoben | Zeile 9575 bindet die Seeds, Zeile 11857 startet einen übernommenen Lauf über seine `id` |
| X-4 | teilweise | `resource_ids`, `raw_format` und die Pfadfreiheit sind geregelt. Im Browser fehlt der Weg, siehe Y-2 |
| X-5 | behoben | Zeile 10982 liefert Programmversion, Modulversionen und Seeds |
| X-6 | behoben | Zeilen 11893 bis 11896 regeln Ablageort und neue Pfade, `set --path` trägt sie nach |
| X-7 | teilweise | Links beim Eintragen und Öffnen sind geregelt. Die Bindung beim Start ist fehlerhaft, siehe Y-1 und Y-3 |
| X-8 | behoben | Zeilen 11851 bis 11870 ergänzen Befehle, Artwahl, mehrere Quellen und Ausgabeziel. Rest in Y-6 |
| X-9 | behoben | Zeilen 11872 bis 11881 ordnen Codes und Exitcodes zu. `unreadable` ergänzt den Zustand |
| X-10 | behoben | Zeilen 11788 bis 11802 legen Typen fest, Seeds stehen als Zeichenkette |
| X-11 | behoben | Zeilen 11905 bis 11910 halten Projekt und Zuordnung im Speicher des Tabs |
| X-12 | behoben | Port- und Zustandstabellen führen das Projekt. Die Übernahme liegt bei ARC-002 und ARC-003 |
| X-13 | behoben | Kopf nennt 0.4.0 vom 2026-12-29, LH-FA-03 reicht bis LH-FA-158 |
| X-14 | behoben | `a2` ist beschrieben, alle Felder sind Pflicht. Ein neuer Punkt steht in Y-5 |
| X-15 | behoben | Zeile 11889 verlangt die blockweise Berechnung |

## Findings

Das Schema ist das **§Output-Schema des Reviewer-Skills**.

### Y-1 — Prüfsumme über die Decoderbytes verwirft gültige Dateien

- `kategorie`: HIGH
- `quelle`: LH-FA-158 Happy Path, LH-FA-26
- `pfad`: `spec/specification.md` · „Größe und SHA-256-Wert aus denselben Bytes, die der Decoder liest“, Zeile 11835
- `befund`: Ein Decoder muss nicht alle Bytes lesen, etwa Metadaten hinter den Audiodaten. Der Eintrag bindet aber die
  ganze Datei. Gegenrechnung: Eine gültige WAV-Datei mit 72 Bytes und einem LIST-Block am Ende trägt ihre Audiodaten
  bis Byte 60. Größe und Prüfsumme über 60 Bytes weichen ab. Der unveränderte Lauf endet mit SPEC-016.
- `verifizierbar`: nein
- `klasse`: Verfahren verwirft gültigen Pflichtfall

### Y-2 — Profile mit Ressourcen sind im Browser nicht startbar

- `kategorie`: MEDIUM
- `quelle`: LH-FA-158, SPEC-067, SPEC-069
- `pfad`: `spec/specification.md` · „Danach ersetzt es die Angabe durch die `id`“, Zeile 11811
- `befund`: `config` nennt Ressourcen nur über ihre `id`, der Start setzt die Datei wieder ein. `POST /jobs` nimmt genau
  eine Datei an, und der Dienst kennt das Projekt nicht. „Lauf wiederholen“ sendet für einen CLI-Lauf mit Annahmenprofil
  eine für den Dienst unbekannte Kennung. SPEC-110 nennt weder einen Übertragungsweg noch eine Sperre mit Hinweis.
- `verifizierbar`: nein
- `klasse`: Pflichtzusage im Browser nicht erfüllbar

### Y-3 — Gleiche Zustände in CLI und Browser sind bei Links nicht erreichbar

- `kategorie`: MEDIUM
- `quelle`: LH-QA-77, SPEC-110
- `pfad`: `spec/specification.md` · „CLI und Browser liefern für dieselben Prüffälle dieselben Zustände“, Zeile 11918
- `befund`: Die Dateischnittstelle des Browsers teilt der Seite nicht mit, ob eine Datei ein Link ist und wohin er
  zeigt. Führt ein eingetragener Pfad über einen Link nach außen, meldet die CLI `unreadable`. Der Browser kann bei
  gleichem Inhalt nur `unchanged` melden, falls er die Datei liefert, sonst `missing`. Die Gegenprobe ist für diesen
  Fall nicht erfüllbar.
- `verifizierbar`: nein
- `klasse`: Pflichtzusage im Browser nicht erfüllbar

### Y-4 — Eintragen und Ändern im Browser fehlen

- `kategorie`: MEDIUM
- `quelle`: LH-FA-158
- `pfad`: `spec/specification.md` · „„Ins Projekt übernehmen“ steht nach erfolgreichem Lauf bereit“, Zeile 11898
- `befund`: Das Lastenheft verlangt das Ordnen über CLI und Web-GUI. Für den Browser fehlen Anlegen, Umbenennen,
  Notizen, Entfernen und das Eintragen eines Profils. Übernimmt der Nutzer einen Lauf, dessen Aufnahme oder Profil nicht
  im Projekt steht, fehlen die Pflichtkennungen. Ob die Seite beide Einträge anlegt oder ablehnt, ist offen. Die Lücke
  bestand schon in `8eb5dcd` und fehlte im ersten Report.
- `verifizierbar`: nein
- `klasse`: Bedienweg unvollständig

### Y-5 — Letzte Zeile des Kontrollfalls ohne Ausgangsstand

- `kategorie`: LOW
- `quelle`: Kontrollfall 158
- `pfad`: `spec/specification.md` · „Projekt im Browser öffnen, nichts ausgewählt“, Zeile 9596
- `befund`: Die beiden Zeilen davor führen `a1` ohne Pfad. Wer die Schritte nacheinander ausführt, erhält nach der
  Zustandstabelle `path_missing`. Das Soll `unchecked` gilt nur mit wieder eingetragenem Pfad.
- `verifizierbar`: nein
- `klasse`: Kontrollfall mit undefinierter Eingabe

### Y-6 — Dokumentart Hypothese ohne Ressourcenart

- `kategorie`: LOW
- `quelle`: SPEC-004, LH-FA-54
- `pfad`: `spec/specification.md` · „ein JSON-Dokument nach SPEC-004 als Ressource seiner Dokumentart“, Zeile 11861
- `befund`: SPEC-004 kennt vier Dokumentarten, auch die Hypothese. `kind` enthält sie nicht. `add` auf eine exportierte
  Hypothese hat damit kein festgelegtes Ergebnis.
- `verifizierbar`: nein
- `klasse`: Aufzählung unvollständig

### Y-7 — Anzeige „Pfad fehlt“ in der CLI nicht prüfbar

- `kategorie`: LOW
- `quelle`: LH-FA-158, SPEC-110
- `pfad`: `spec/specification.md` · „Zustand jedes Verweises als JSON ausgeben“, Zeile 11856
- `befund`: LH-FA-158.a verlangt den Hinweis „Pfad fehlt“ auch in der CLI. `check` gibt JSON aus, dessen Felder nicht
  festgelegt sind. Offen bleibt, ob der Hinweis dort, auf stderr oder gar nicht erscheint.
- `verifizierbar`: nein
- `klasse`: Ausgabeformat offen

### Y-8 — Portvertrag und Bibliothek

- `kategorie`: INFO
- `quelle`: SPEC-044, LH-FA-158
- `pfad`: `spec/architecture.md` · „Driving Adapter für CLI und Bibliothek“, Zeile 159
- `befund`: Die Sicht bietet die Projektverwaltung auch über die Bibliothek an, das Lastenheft nennt nur CLI und
  Web-GUI. Der Driven Port in SPEC-044 nennt das Prüfen der Dateiverweise nicht, das die Sicht ihm zuordnet.
- `verifizierbar`: nein
- `klasse`: Sicht und Vertrag nicht deckungsgleich

## Nachrechnung

| Gegenstand | Ergebnis |
|---|---|
| Kontrollfall 158, Prüfsummen zu `a1` und `a2` | stimmen, auch für die leere Datei |
| Kontrollfall 158, Zeilen 1 bis 6 gegen die Zustandstabelle | stimmen |
| Kontrollfall 158, Zeile 7 | stimmt nur mit eingetragenem Pfad, siehe Y-5 |
| JSON-Beispiel in SPEC-110 | gültig, `recordings` trägt alle Felder der Tabelle |
| WAV mit LIST-Block | 72 Bytes, Audiodaten enden bei 60, Prüfsummen verschieden, siehe Y-1 |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `spec/specification.md` · Code- und Exitcode-Tabelle gegen SPEC-052 | geprüft, ohne Befund |
| `spec/specification.md` · Konfliktregel bei `--adopt` gegen SPEC-111 und Gegenprobe | gelesen, ohne Befund |
| `spec/specification.md` · Neuladen und Statusfelder in SPEC-067 | gelesen, ohne Befund |
| `spec/lastenheft.md` · geänderte Zeilen, Nutzerentscheidungen | geprüft, ohne Befund |
| `spec/architecture.md` · Abhängigkeiten, Zustandsbesitzer, Übernahme | geprüft, nur Y-8 |
| Verhalten echter Browser, auch bei Links in Ordnern | nicht geprüft |
| Unveränderte Abschnitte außerhalb des Eingangs-Kontexts | nicht geprüft |
| `make gates` | nicht ausgeführt, nur `make docs-check` |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 1 |
| MEDIUM | 3 |
| LOW | 3 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** je Finding im Feld `klasse`. Zum wiederholten Mal: Pflichtzusage im Browser nicht
erfüllbar (X-1, Y-2, Y-3), Bedienweg unvollständig (X-8, Y-4), Kontrollfall mit undefinierter Eingabe (X-14, Y-5)

## Verdikt

**Merge-blockierend:** ja, wegen Y-1. 13 der 15 Befunde sind behoben, X-4 und X-7 teilweise.

**Übergabe:** Findings gehen an den Implementer (Rückkante
Review → Plan bei Plan-Defekt); die **Finding-Klassen** gehen zusätzlich
in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst
ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell,
dieses Verdikt) — er wird über Läufe hinweg nicht wieder gelesen, und
muss es nicht. Der Report ersetzt keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat
(Modul 11; anderes Prüf-Artefakt, anderer Eingabe-Kontext).
