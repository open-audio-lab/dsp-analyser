# Welle wave-pegel-im-browser: Pegel einer WAV-Datei im Browser

**Lifecycle:** Diese Datei entsteht bei der **Eröffnung** der Welle und liegt
flach unter `docs/plan/planning/`; bei Closure wandert sie per `git mv` nach
`done/` (neben ihre `wave-<Kennung>-results.md`). Der Zustand ist die
Verzeichnis-Position — kein Status-Feld. **Geplante Wellen bekommen noch keine
Datei:** Sie stehen in der Roadmap unter *Nächste Wellen* und nirgends sonst —
zwei Positionen, nicht drei.

**Zielmeilenstein:** kein Meilenstein-Bezug.

**Verantwortlich:** Dietmar Burkard. **Datum:** 2026-12-31.

---

## 1. Welle-Ziel

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wann Arbeit eine Welle braucht.

Der Nutzer öffnet eine lokale WAV-Datei im Browser und sieht ihren Pegel über der Zeit. Die Werte stimmen mit dem
Referenzauftrag aus
[`SPEC-050`](../../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl) überein. Damit
entsteht der erste durchgehende Weg von der Datei über den Kern bis zur Ansicht
([`LH-FA-01`](../../../spec/lastenheft.md#lh-fa-01--audiodateien-analysieren),
[`LH-FA-04`](../../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen),
[`LH-FA-156`](../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse)).

Zuerst entsteht der Browsertest, damit jede Änderung an der Oberfläche von Beginn an in beiden Browsern geprüft wird.
Direkt nach dem Pegelmodul zeigt die Oberfläche dessen Vorgaben. Danach entsteht der Weg der Datei bis zum Ergebnis.

## 2. Trigger (Welle startet)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Regeln — ein Trigger ist **beobachtbar** dann, wenn ein *anderer*
Mensch ohne Rückfrage sagen kann, ob er eingetreten ist; ein Datum darf erwähnt
werden, aber nie Trigger sein. Und der **Start**-Trigger ist **kein Ergebnis
dieser Welle**: Steht er in der Slice-Liste unten, ist er falsch platziert.

- Welle `wave-fundament` liegt in `done/`.
- [ADR-0009](../adr/0009-automatischer-browsertest.md) ist `Accepted`.

## 3. Closure-Trigger (Welle schließt)

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wann Arbeit eine Welle braucht — der Trigger muss das *Mehr* gegenüber den
einzelnen Slice-DoDs benennen; kann er das nicht, liegt keine Welle vor.

- Alle Slices aus §4 liegen in `done/`.
- In einem frischen Klon läuft `make gates` einschließlich Browsertest grün. Pakete, Werkzeuge und Browser sind über
  ihre Targets geholt.
- Das in diesem Klon gebaute Full-Programm zeigt die Referenzdatei aus
  [`SPEC-050`](../../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl) in Chromium
  und Firefox mit den dortigen Sollwerten, ohne externes Netz. Die Datei ist außerhalb des Go-Codes erzeugt.
- Eine Aufnahme von mindestens zehn Minuten in Stereo mit 48 kHz durchläuft denselben Weg. Dauer und höchster
  Arbeitsspeicher sind gemessen und stehen in der Closure-Notiz, die Grenze für die Grundanalyse aus
  [`SPEC-026`](../../../spec/specification.md#spec-026--betriebsgrenzen) ist eingehalten.
- Nach Strg+C während dieser langen Messung liegen keine hochgeladenen Dateien mehr im Auftragsbereich.
- Über [ADR-0003](../adr/0003-wiederholbare-berechnung.md) ist entschieden.
- `BEO-GES/arm64-nur-gebaut` trägt einen Ausgang: ein Folge-Slice für einen Testlauf auf arm64 oder eine begründete
  Grenze. Der dritte Beleg entsteht voraussichtlich mit dem ersten Rechencode dieser Welle.
- Die Closure-Notiz liegt in `wave-pegel-im-browser-results.md`.

## 4. Slices in dieser Welle

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Lifecycle als State Machine — der Zustand eines Slice ist sein
Lifecycle-Verzeichnis und wird hier **nicht** gespiegelt.

| Slice | Titel | Bezug |
|---|---|---|
| [slice-pegel-browsertest](done/slice-pegel-browsertest.md) | Browsertest als Gate | [`LH-FA-156`](../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse), [ADR-0009](../adr/0009-automatischer-browsertest.md) |
| [slice-pegel-audioblock](done/slice-pegel-audioblock.md) | Audioblock mit geprüftem Zahlenformat | [`LH-FA-27`](../../../spec/lastenheft.md#lh-fa-27--einheitlicher-audio-datenvertrag), [ADR-0003](../adr/0003-wiederholbare-berechnung.md) |
| [slice-pegel-modul](done/slice-pegel-modul.md) | Pegelmodul mit Vertragstest | [`LH-FA-04`](../../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen), [`LH-QA-06`](../../../spec/lastenheft.md#lh-qa-06--wartbarkeit) |
| [slice-pegel-modulauswahl](done/slice-pegel-modulauswahl.md) | Pegelmodul im Browser zeigen | [`LH-FA-03`](../../../spec/lastenheft.md#lh-fa-03--analysemodule-auswählen-und-erweitern), [`LH-FA-156`](../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse) |
| [slice-pegel-ergebnisziel](done/slice-pegel-ergebnisziel.md) | Messwerte bestätigt ablegen | [`LH-FA-08`](../../../spec/lastenheft.md#lh-fa-08--ergebnisse-bereitstellen), [`LH-QA-13`](../../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz) |
| [slice-pegel-planung](done/slice-pegel-planung.md) | Messauftrag planen | [`LH-FA-03`](../../../spec/lastenheft.md#lh-fa-03--analysemodule-auswählen-und-erweitern), [`LH-QA-05`](../../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit) |
| [slice-pegel-lauf](done/slice-pegel-lauf.md) | Messauftrag ausführen und abrufen | [`LH-FA-03`](../../../spec/lastenheft.md#lh-fa-03--analysemodule-auswählen-und-erweitern), [`LH-QA-05`](../../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit) |
| [slice-pegel-lesebetrieb](done/slice-pegel-lesebetrieb.md) | Messung aus einer Quelle lesen | [`LH-FA-01`](../../../spec/lastenheft.md#lh-fa-01--audiodateien-analysieren) |
| [slice-pegel-wav](done/slice-pegel-wav.md) | WAV-Dateien messen | [`LH-FA-01`](../../../spec/lastenheft.md#lh-fa-01--audiodateien-analysieren), [`LH-FA-26`](../../../spec/lastenheft.md#lh-fa-26--audio-dateiformate) |
| [slice-pegel-upload](done/slice-pegel-upload.md) | Mediendatei privat entgegennehmen | [`LH-FA-156`](../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse), [`LH-QA-13`](../../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz) |
| [slice-pegel-auftrag](done/slice-pegel-auftrag.md) | Datei über den Webzugang einreichen | [`LH-FA-156`](../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse), [`LH-QA-13`](../../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz) |
| [slice-pegel-abruf](done/slice-pegel-abruf.md) | Status und Ergebnis abrufen | [`LH-FA-156`](../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse), [`LH-QA-13`](../../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz) |
| [slice-pegel-ansicht](done/slice-pegel-ansicht.md) | Datei im Browser messen und Werte lesen | [`LH-FA-156`](../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse), [`LH-FA-04`](../../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen) |
| [slice-pegel-start-ohne-code](done/slice-pegel-start-ohne-code.md) | Web-Start ohne Startcode | [`LH-FA-156`](../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse), [`LH-QA-13`](../../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz) |
| [slice-pegel-testdateien](in-progress/slice-pegel-testdateien.md) | WAV-Testdateien im Repo | [`LH-FA-156`](../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse), [ADR-0009](../adr/0009-automatischer-browsertest.md) |
| [slice-pegel-kurve](open/slice-pegel-kurve.md) | Pegel über der Zeit als Kurve | [`LH-FA-156`](../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse), [`LH-FA-24`](../../../spec/lastenheft.md#lh-fa-24--visualisierung) |

Die Reihenfolge der Tabelle ist die Reihenfolge der Umsetzung.

## 5. Abhängigkeiten

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Struktur: fünf Abschnitte.

- Blockiert: Welle `wave-auftrag-im-browser`, weil sie Auftragsablauf, API und Ansicht erweitert.
- Wird blockiert von: keiner offenen Welle.

## 6. Out-of-Scope für diese Welle

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Wellen-Closure-Prozedur, Eröffnung Schritt 1 — Out-of-Scope gehört zur
Zielsetzung: Was nicht ausdrücklich ausgeschlossen ist, dehnt die Welle, bis
der Closure-Trigger unerreichbar wird.

- Ereignisstrom, Abbruch in der Oberfläche, Export und Dateianalyse über die CLI: `wave-auftrag-im-browser`.
- Frequenzspektrum aus [`LH-FA-04`](../../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen),
  Zählmodul aus [`SPEC-059`](../../../spec/specification.md#spec-059--deterministische-wiederholung-und-modultests),
  Modulsuche, Parameterformular, Zoom und Spurwahl: `wave-spektrum-im-browser`.
- FLAC, MP3 und PCM RAW aus [`LH-FA-26`](../../../spec/lastenheft.md#lh-fa-26--audio-dateiformate):
  `wave-dateiformate`.
- Chorus-Vergleich und die vollständige Abnahme von
  [`LH-FA-156`](../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse) und
  [`LH-QA-75`](../../../spec/lastenheft.md#lh-qa-75--gleichwertigkeit-und-isolation-der-lokalen-web-gui):
  `wave-chorus-vergleich`.
- Eine CI: Der Nachweis bleibt der lokale Lauf von `make gates`.

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-traceability.md`
§Herkunfts-Anker für Steering-Loop-Regeln — dort die **Ruheort-Regel**: Die
beiden Zeiger unten sind so zu schreiben, wie sie vom Ruheort `done/` auflösen,
nicht vom Schreibort.

- Ergebnis: `wave-pegel-im-browser-results.md`, Geschwister im Ruheort
- Zähler: Beobachtungs-Register `observations/`, eine Ebene über dem Ruheort
