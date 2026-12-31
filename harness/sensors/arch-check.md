# `make arch-check` — hält die Importe gegen die Schichten der Architektur

## Vertrag

Rot heißt: Eine Go-Datei importiert eine Schicht, die ihr
[`spec/architecture.md`](../../spec/architecture.md) §2 nicht erlaubt, sie
importiert als Adapter einen anderen Adapter, auch derselben Gruppe, oder sie liegt
in keiner Schicht. Gemeinsamer Code zweier Adapter gehört in Modell oder Ports. Vorher laufen
[`make environment-check`](environment-check.md) und
[`make pin-check`](pin-check.md), auch beim Einzelaufruf.

Festlegung: `SPEC-114` in [`spec/specification.md`](../../spec/specification.md) §7.
Gebundene Anforderung: `LH-QA-06`.

## Eingaben

- `.a-check.yml` — Schichten und zulässige Kanten. Was dort fehlt, ist verboten.
- Alle Go-Dateien des Repos, auch Testdateien. Ausgenommen sind die Ablagen der
  Werkzeuge unter `.harness/`, `.tmp/` und `.claude/worktrees/`.
- `a-check` unter `.harness/state/bin/`. `make acheck-fetch` holt es ohne Docker
  und prüft es gegen den Digest in `a-check.mk`. Nur dieser Aufruf braucht Netz.

**Dienste:** Jede Komponente von ARC-003 bis ARC-011 hat ihr eigenes Paket unter
`src/hexagon/services`. Ports verwenden nur Planung, Auftragssteuerung und
Ergebnisse, weil Architektur §2 nur ihnen welche zuordnet.

**Neuer Dienst:** zuerst die Komponente in der Architektur, dann Schicht und Kanten
in `.a-check.yml`. Bis dahin ist sein Paket ein Befund.

## Schreibweise und Ziel der Importe

`a-check` liest Importe als Text und übersieht einige zulässige Schreibweisen von
Go. Der Test `src/bootstrap/importform_test.go` in `make test` lässt deshalb nur
Formen zu, die `a-check` erkennt.

Ein Ziel ohne Schicht meldet `a-check` nicht. `src/bootstrap/importziel_test.go` hält
deshalb jeden projektinternen Import unter `src/` und weist dort symbolische Links ab.
Erst alle Prüfungen zusammen decken die Regel ab.

## Grenze — was das Grün nicht abdeckt

1. **Übereinstimmung mit der Architektur.** `.a-check.yml` ist eine Abschrift der
   Tabellen. Eine Änderung nur an einer der beiden Stellen meldet kein Gate.
2. **Einzelne Ports.** Geprüft wird die Portgruppe. Ob ein Dienst nur die Ports
   verwendet, die ihm die Architektur zuordnet, prüft das Review.
3. **Verdrahtung.** `src/bootstrap` darf jede Schicht importieren. Ob dort Fachlogik
   liegt, prüft das Review.
4. **Fremde Module und Standardbibliothek.** Geprüft werden nur Importe innerhalb des
   Projekts. Ein Umweg über `replace` auf ein lokales Verzeichnis in `go.mod` fällt nur
   im Review auf.
5. **Aufrufe über Reflexion und Code, der erst beim Bauen entsteht.** Geprüft wird, was
   als Go-Datei im Repo liegt, auch erzeugte Dateien.

## Ausgabe und Ausgänge

| Exit | Bedeutung |
|---|---|
| 0 | Kein Befund |
| 1 | Befund, je Fall eine Zeile mit Datei, Zeile und Regel |
| 2 | `.a-check.yml` fehlt oder ist fehlerhaft, oder das Programm fehlt in der Ablage |

`make` meldet jeden Ausgang ungleich null als eigenen Fehler.

## Bindung

[ADR-0001](../../docs/plan/adr/0001-schichten-und-go-pakete.md) · `SPEC-114` · `LH-QA-06`
