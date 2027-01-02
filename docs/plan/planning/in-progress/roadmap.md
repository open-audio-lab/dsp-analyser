# Roadmap

**Format-Regel:** Die Roadmap ist eine Reihenfolge von **Wellen**,
keine Reihenfolge von Terminen (siehe
Baseline-Regelwerk `modul-06-roadmap.md`).
Termine werden — falls überhaupt — als Konsequenz der Wellen-Schätzung
gezeigt, nicht als Treiber.

---

## Offene Wellen

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Struktur: fünf Abschnitte — *Offene Wellen* ist **derivativ**: Der
Zustand sind die flachen Welle-Dateien; woran gearbeitet wird, sagt das
`Welle:`-Feld der Slices in `in-progress/`. Ziel, Trigger und
Closure-Kriterien stehen in der Welle-Datei, nicht hier.

- [wave-pegel-im-browser](../wave-pegel-im-browser.md)

In Arbeit: [slice-pegel-start-ohne-code](../done/slice-pegel-start-ohne-code.md).

## Nächste Wellen

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Struktur: fünf Abschnitte, Bullet *Nächste Wellen* — die geordnete
Vorschau: je Zeile Welle, Trigger als beobachtbare Bedingung, wichtigste Slices
und geschätzter Aufwand (S/M/L, kein Termin).

| Welle | Trigger | Wichtigste Slices | Geschätzter Aufwand |
|---|---|---|---|
| `wave-auftrag-im-browser` | `wave-pegel-im-browser` liegt in `done/` | Fortschritt über den Ereignisstrom und Abbruch in der Ansicht, Dateianalyse über die CLI, auch für WAV fortlaufend von der Standardeingabe, und Export als JSON, JSONL und CSV ([`LH-FA-08`](../../../../spec/lastenheft.md#lh-fa-08--ergebnisse-bereitstellen)), Vergleich zwischen CLI und Browser für WAV | L |
| `wave-spektrum-im-browser` | `wave-auftrag-im-browser` liegt in `done/` | Frequenzspektrum als zweites Modul ([`LH-FA-04`](../../../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen)), Zählmodul aus [`SPEC-059`](../../../../spec/specification.md#spec-059--deterministische-wiederholung-und-modultests) als Nachweis der Erweiterbarkeit ([`LH-QA-06`](../../../../spec/lastenheft.md#lh-qa-06--wartbarkeit)), Modulsuche und Parameterformular, Zoom, Ausschnitt und Spurwahl ([`LH-FA-24`](../../../../spec/lastenheft.md#lh-fa-24--visualisierung)) | L |
| `wave-dateiformate` | `wave-spektrum-im-browser` liegt in `done/` | FLAC, MP3 und PCM RAW mit Formular für die Metadaten ([`LH-FA-26`](../../../../spec/lastenheft.md#lh-fa-26--audio-dateiformate)), Vergleich zwischen CLI und Browser für jedes Format | L |
| `wave-chorus-vergleich` | `wave-dateiformate` liegt in `done/` | Chorus-Parameter schätzen ([`LH-FA-07`](../../../../spec/lastenheft.md#lh-fa-07--chorus-parameter-schätzen)), Vergleich mit der Simulation in der Ansicht ([`LH-FA-24`](../../../../spec/lastenheft.md#lh-fa-24--visualisierung)), vollständige Abnahme der Web-Oberfläche ([`LH-FA-156`](../../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse), [`LH-QA-75`](../../../../spec/lastenheft.md#lh-qa-75--gleichwertigkeit-und-isolation-der-lokalen-web-gui)) | L |

## Meilensteine

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Welle ≠ Meilenstein ≠ Release.

| Meilenstein | Welle(n) | Trigger | Status |
|---|---|---|---|
| — | — | keiner festgelegt | — |

## Abhängigkeitsgraph

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Struktur: fünf Abschnitte, Bullet *Nächste Wellen* — die Abhängigkeit
steht als beobachtbare Bedingung in der `Trigger`-Spalte **und** als gerichtete
Kante hier; eine Welle, die ohne fertige Vorgängerin nicht starten kann, ist
eine Phantom-Welle.

```mermaid
flowchart LR
    W1[wave-fundament]
    W2[wave-pegel-im-browser]
    W3[wave-auftrag-im-browser]
    W4[wave-spektrum-im-browser]
    W5[wave-dateiformate]
    W6[wave-chorus-vergleich]

    W1 --> W2
    W2 --> W3
    W3 --> W4
    W4 --> W5
    W5 --> W6
```

## Abgeschlossene Wellen

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Struktur: fünf Abschnitte.

| Welle | Abschluss | Closure-Notiz |
|---|---|---|
| `wave-fundament` | 2026-12-31 | [wave-fundament-results](../done/wave-fundament-results.md) |

## Historische Trigger-Verschiebungen

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Struktur: fünf Abschnitte, Bullet *Historische Trigger-Verschiebungen*
— das Drift-Log: jede Umplanung mit Datum, Änderung, Grund. Leer heißt starre
Roadmap, jede Zeile voll heißt treibende.

| Datum | Was wurde geändert? | Warum? |
|---|---|---|
| 2026-12-31 | Spektrum aus `wave-auftrag-im-browser` nach `wave-spektrum-im-browser` verschoben, `wave-dateiformate` und `wave-chorus-vergleich` ergänzt | Die Welle war zu groß, und mehrere verschobene Punkte hatten keine Zeile |
