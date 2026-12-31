# `make pin-check` — hält die Sollwerte der Umgebung gegen ihre Pins

## Vertrag

Rot heißt: Das Soll im Inventar, der Pin an seiner Stelle und die Version des
installierten Werkzeugs stimmen nicht überein, oder ein Pin ist nicht lesbar.
Das ist ein **Umgebungs-Befund**, kein Befund über Dokumente oder Code.

Festlegung: `SPEC-112` in [`spec/specification.md`](../../spec/specification.md) §7.
Gebundene Anforderungen: `LH-QA-78`, dieser Check ist mit
[`make environment-check`](environment-check.md) ihre Messmethode, und `LH-RB-02`.

## Eingaben

- `tools/harness/environment-inventory.txt` — das Inventar von
  [`make environment-check`](environment-check.md).
- `tools/harness/pin-sources.txt` — je Zeile Werkzeug, Datei und Ausdruck, der
  den Pin liest. Sie nennt d-check mit `d-check.mk`, Go mit `go.mod` und
  a-check mit `a-check.mk` und golangci-lint mit `golangci-lint.mk`.

Soll-Herkunft und Ausführungsort: [`MR-001`](../conventions.md#mr-001). Wert statt
Pin-Stelle im Inventar: [`MR-002`](../conventions.md#mr-002).

## Grenze — was das Grün nicht abdeckt

1. **Werkzeuge ohne Pin-Stelle.** Sie stehen nur im Protokoll, mit dem Zusatz
   `Urteil: environment-check`. Ob sie ihr Soll tragen, entscheidet dieser Check.
2. **Gleiche Version, anderer Inhalt.** Verglichen wird die gemeldete Version.
   Die Prüfsummen von d-check und a-check prüfen `make dcheck-fetch` und
   `make acheck-fetch` beim Holen.
3. **Native Bibliotheken.** Die Liste führt keine. Die Zeile kommt mit dem Adapter,
   der sie braucht.
4. **Pins, die niemand einträgt.** Ein Werkzeug mit Pin, dessen Soll im Inventar
   nicht `abgeleitet:` lautet, fällt ohne Zeile in der Liste nicht auf.
5. **Überschriebener Pin.** Der Pin wird in der Datei gelesen, die die Liste
   nennt. Eine Überschreibung von `DCHECK_IMAGE` in `repo.mk` oder beim Aufruf
   sieht das Gate nicht. Der Pin von d-check wird deshalb in `d-check.mk` geändert.
6. **Versionsform.** Gelesen wird die erste Zahl mit mindestens einem Punkt. Eine
   Version ohne Punkt ist unlesbar und damit bei einer Pin-Stelle ein Befund.
7. **Mindestversion mit Pin-Stelle.** Der Vergleich mit dem Pin ist immer genau.
   Eine neuere Installation ist dann ein Befund, auch bei der Prüfform
   `Mindestversion`.

## Ausgabe und Ausgänge

Jeder Lauf gibt je Werkzeug des Inventars eine Zeile mit Werkzeug, Soll und Ist
aus. Das ist das Prüfprotokoll nach `LH-RB-02` und der Beleg nach `LH-QA-78`.

| Exit | Bedeutung |
|---|---|
| 0 | Alle Pin-Stellen stimmen mit Inventar und Ist überein |
| 1 | Befund, je Fall eine Zeile mit Werkzeug und Ursache |
| 2 | Inventar oder Liste unlesbar, leer oder fehlerhaft, oder bash unter 4.0 |

`make` meldet jeden Ausgang ungleich null als eigenen Fehler.

## Bindung

[ADR-0004](../../docs/plan/adr/0004-pruefung-der-sollwerte.md) · `SPEC-112` · `LH-QA-78` · `LH-RB-02`
