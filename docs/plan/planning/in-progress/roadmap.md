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

- [wave-fundament](../wave-fundament.md)

In Arbeit: [slice-fundament-web-werkzeuge](../done/slice-fundament-web-werkzeuge.md)

## Nächste Wellen

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Struktur: fünf Abschnitte, Bullet *Nächste Wellen* — die geordnete
Vorschau: je Zeile Welle, Trigger als beobachtbare Bedingung, wichtigste Slices
und geschätzter Aufwand (S/M/L, kein Termin).

| Welle | Trigger | Wichtigste Slices | Geschätzter Aufwand |
|---|---|---|---|
| `wave-pegel-im-browser` | `wave-fundament` liegt in `done/`, der automatische Browsertest ist in einer ADR entschieden | Audioblock mit allen Feldern aus [`SPEC-002`](../../../../spec/specification.md#spec-002--audioblock), Pegelmodul mit Vertragstest ([`LH-FA-04`](../../../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen)) und Typprüfung zum Rechnen in Float32, WAV lesen mit Ratengrenze am Eingang und Vertragstest des Ports ([`LH-FA-01`](../../../../spec/lastenheft.md#lh-fa-01--audiodateien-analysieren)), Datei im Browser analysieren und Pegel über der Zeit zeigen ([`LH-FA-156`](../../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse)). Mit der Erprobung der Typprüfung ist über [ADR-0003](../../adr/0003-wiederholbare-berechnung.md) zu entscheiden, vor dem Abschluss des Pegelmoduls | L |
| `wave-auftrag-im-browser` | `wave-pegel-im-browser` liegt in `done/` | Fortschritt und Abbruch, Dateianalyse über die CLI ([`LH-FA-08`](../../../../spec/lastenheft.md#lh-fa-08--ergebnisse-bereitstellen)), Export mit Vergleich zwischen CLI und Browser ([`LH-QA-75`](../../../../spec/lastenheft.md#lh-qa-75--gleichwertigkeit-und-isolation-der-lokalen-web-gui)), Spektrum ([`LH-FA-04`](../../../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen)) | L |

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

    W1 --> W2
    W2 --> W3
```

## Abgeschlossene Wellen

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Struktur: fünf Abschnitte.

| Welle | Abschluss | Closure-Notiz |
|---|---|---|
| — | — | keine |

## Historische Trigger-Verschiebungen

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Roadmap-Struktur: fünf Abschnitte, Bullet *Historische Trigger-Verschiebungen*
— das Drift-Log: jede Umplanung mit Datum, Änderung, Grund. Leer heißt starre
Roadmap, jede Zeile voll heißt treibende.

| Datum | Was wurde geändert? | Warum? |
|---|---|---|
| — | keine | — |
