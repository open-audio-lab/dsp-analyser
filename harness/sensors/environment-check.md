# `make environment-check` — prüft, ob die Umgebung die deklarierte ist

## Vertrag

Rot heißt: Ein Werkzeug des Inventars fehlt, weicht vom Soll ab oder besteht
seine Fähigkeitsprobe nicht. Das ist ein **Umgebungs-Befund**, kein Befund über
Dokumente oder Code. Der Check steht als **erster** in der Kette von
`make gates`. Bei `make -j` laufen die Checks parallel.

Festlegung: `SPEC-099` in [`spec/specification.md`](../../spec/specification.md) §7.
Gebundene Anforderungen: `LH-QA-78`, dieser Check ist mit [`make pin-check`](pin-check.md) ihre
Messmethode, und `LH-RB-02`.

## Inventar und Soll

**Inventar:** `tools/harness/environment-inventory.txt` — je Zeile Werkzeug,
Prüfform, Pflichtgrad, Soll, Kontext und Grund. Pflicht sind bash ab 4.0, git,
GNU make, sha256sum, d-check, Go, a-check und
golangci-lint.

**Woher das Soll kommt:** Das Inventar trägt den Wert selbst (`manifest:`). Bei Go
ist er aus `go.mod` abgeschrieben (`abgeleitet:`) und wird genau verglichen. Für
d-check steht der Digest in `d-check.mk`, der Check prüft nur die Anwesenheit.
Den Digest prüft `make dcheck-fetch` beim Holen. Für a-check gilt dasselbe mit
`a-check.mk` und `make acheck-fetch`. golangci-lint ist wie Go am Host installiert,
seine Version ist aus `golangci-lint.mk` abgeschrieben.

Stehen Inventar und Pin auseinander, meldet das [`make pin-check`](pin-check.md).

**Ausführungsort:** nur Host. Soll-Herkunft und Ausführungsort sind als
[`MR-001`](../conventions.md#mr-001) deklariert.

## Grenze — was das Grün nicht abdeckt

1. **Drift zwischen zwei Läufen.** Der Check stellt die Umgebung zum Zeitpunkt
   des Laufs fest.
2. **Werkzeuge außerhalb des Inventars.** Das Inventar ist handgepflegt. Die
   Skripte nutzen weitere Werkzeuge, etwa awk und grep, die es nicht nennt.
3. **Version von d-check und a-check.** Dieser Check prüft nur die Anwesenheit, die
   Version prüft `make pin-check`.
4. **Native Bibliotheken.** Das Inventar führt keine. Der Pin einer Bibliothek
   kommt mit dem Adapter, der sie verwendet.
5. **Zusätzlich Vorhandenes.** Weitere Werkzeuge am Host bleiben unbemerkt.

## Ausgabe und Ausgänge

| Exit | Bedeutung |
|---|---|
| 0 | Jedes Pflicht-Werkzeug trägt sein Soll. Ein fehlender `optional`-Eintrag erzeugt eine Warnzeile |
| 1 | Umgebungs-Befund, je Werkzeug eine Zeile mit Werkzeug, Soll und Ist |
| 2 | Inventar unlesbar, leer oder fehlerhaft, oder bash unter 4.0 |

`make` meldet jeden Ausgang ungleich null als eigenen Fehler.

## Sperren

- **a-check fehlt beim direkten Aufruf des Skripts** — die Ablage
  `.harness/state/bin` steht nur über `make` im `PATH`. Abhilfe: das Target
  verwenden.
- **Bash zu alt** — der Guard steht als erster Befehl des Skripts und nutzt nur
  Builtins. Abhilfe: eine neuere Bash in den `PATH` stellen.

## Bindung

`SPEC-099` · `LH-QA-78` · `LH-RB-02` · Soll-Quelle und Ausführungsort: `MR-001`.
