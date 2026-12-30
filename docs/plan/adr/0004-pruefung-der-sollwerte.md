# ADR-0004: Eigenes Gate für die Sollwerte der Umgebung

**Status:** Accepted

**Datum:** 2026-12-30

**Autor:** Dietmar Burkard (Entwurf mit Claude)

**Bezug:** [`LH-RB-02`](../../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build),
[`LH-QA-11`](../../../spec/lastenheft.md#lh-qa-11--verbindliche-referenzbedingungen)

**Schärft:** [`SPEC-112`](../../../spec/specification.md#7-festlegungen-der-harness-werkzeuge)

**Regeln:** Baseline-Regelwerk `modul-04-adrs.md` §Ziel-Form: ADR (MADR).

---

## Kontext

Die Umgebung ist festgelegt, wenn ihre Versionen gepinnt sind, und belegt, wenn eine Prüfung Soll und Ist
vergleicht. `make environment-check` vergleicht das Ist mit dem Umgebungs-Inventar. Drei Punkte deckt dieser
Vergleich nicht ab:

- Ein abgeleitetes Soll steht im Inventar als Abschrift des Pins. Weicht sie vom Pin ab, bleibt das unbemerkt.
- d-check trägt seinen Pin in `d-check.mk`. Geprüft wird nur, ob das Programm vorhanden ist.
- Bei Erfolg erscheint nur eine Summe. Das Lastenheft verlangt ein Prüfprotokoll mit Soll und Ist.

Skript und Inventar von `make environment-check` schreibt das Werkzeug `ai-harness-init` bei jedem Lauf neu.
Änderungen des Repos daran gingen verloren.

## Entscheidung

Wir wählen **ein eigenes Gate `make pin-check` mit einer Liste der Pin-Stellen, das dem Repo gehört**.

- `tools/harness/pin-sources.txt` nennt je Werkzeug die Datei und den Ausdruck, der den Pin liest.
- Das Gate liest den Pin an seiner Stelle und vergleicht ihn als ganze Zeichenkette mit dem Soll im Inventar
  und mit der Version des installierten Werkzeugs.
- `repo.mk` setzt `GOTOOLCHAIN=local` für alle Targets, das Skript setzt es zusätzlich für den Einzellauf. Go
  meldet und verwendet damit die installierte Fassung und wechselt nicht auf die in `go.mod` genannte. Das gilt
  auch für `make environment-check`, dessen Skript die Variable nicht selbst setzt. Der Aufruf
  `make GOTOOLCHAIN=auto` übersteuert `repo.mk`. `make pin-check` vergleicht auch dann die installierte Fassung.
- Ein abgeleitetes Soll ohne Zeile in der Liste und eine Zeile ohne lesbaren Pin sind Befunde.
- Das Gate gibt bei jedem Lauf je Werkzeug des Inventars Soll und Ist aus. Ohne Pin-Stelle verweist die Zeile
  auf das Urteil von `make environment-check`.
- `make environment-check` bleibt unverändert und entscheidet weiter über Werkzeuge ohne Pin-Stelle.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — Kein weiteres Gate | kein Aufwand | die drei Lücken bleiben, der Nachweis nach `LH-RB-02` fehlt |
| B — Modul `pinsync` in d-check | vorhanden, nur Konfiguration, byte-genauer Vergleich | vergleicht nur Dateien miteinander, startet kein Werkzeug und liefert kein Protokoll, braucht je Pin zwei Stellen |
| C — `environment-check.sh` erweitern | ein Skript für alles | `ai-harness-init` überschreibt die Änderung beim nächsten Lauf |
| **D — Eigenes Gate** | schließt die drei Lücken, übersteht jeden Lauf von `ai-harness-init` | ein weiteres Skript, liest das Inventar ein zweites Mal |

## Konsequenzen

- Positiv: Ein Pin wird an einer Stelle geändert, eine vergessene Abschrift macht den Lauf rot.
- Positiv: Der Lauf liefert das Prüfprotokoll nach `LH-RB-02`.
- Negativ: Ändert `ai-harness-init` die Spaltenform des Inventars, endet das Gate mit Exitcode 2 und ist
  anzupassen.
- Negativ: Verglichen wird die gemeldete Version. Ein ausgetauschtes Programm, das dieselbe Version meldet,
  fällt nicht auf. Die Prüfsumme von d-check prüft `make dcheck-fetch` beim Holen.
- Negativ: `make environment-check` liest eine Vorabversion wie 1.28rc1 als 1.28 und meldet sie als Abweichung.
  Gepinnt werden deshalb nur veröffentlichte Versionen.
- Folgepflicht: Der erste Produktcode trägt Go mit der Pin-Stelle `go.mod` in die Liste ein. Dass Go
  dabei nicht umschaltet, ist an einer echten Installation zu erproben.
- Folgepflicht: Eine native Bibliothek kommt mit dem Adapter hinzu, der sie verwendet, und braucht eine eigene
  Versionsabfrage.

## Fitness Function (falls maschinell prüfbar)

| Tooling | Regel | Make-Target |
|---|---|---|
| `tools/harness/pin-check.sh` | Soll im Inventar, Pin-Stelle und Ist stimmen überein. | `make pin-check` |

**Gegenproben** vom 2026-12-30 an Kopien von Skript, Inventar und Liste mit einem Probewerkzeug. Bash 3.2 und 4.0
liefen als echte Fassungen in einem Container. Eine Go-Installation war nicht beteiligt:

| Fall | Exitcode |
|---|---|
| Unveränderter Stand | 0 |
| Abgeleitetes Soll, Pin und Ist gleich | 0 |
| d-check meldet 0.93.0 statt 0.94.0 | 1 |
| d-check fehlt | 1 |
| Soll im Inventar weicht vom Pin ab | 1 |
| Ist 1.27.30 bei Pin 1.27.3 | 1 |
| Ist 1.28rc1 bei Pin 1.28 | 1 |
| Datei der Pin-Stelle fehlt | 1 |
| Abgeleitetes Soll ohne Zeile in der Liste | 1 |
| Ausdruck trifft zwei Zeilen | 1 |
| Zeile in der Liste ohne Werkzeug im Inventar | 1 |
| Werkzeug wechselt ohne `GOTOOLCHAIN=local` auf den Pin | 1 |
| Dasselbe Werkzeug in `make environment-check` | 1 |
| Optionales Werkzeug fehlt | 0 |
| Optionales Werkzeug mit unlesbarer Version | 1 |
| Optionales Werkzeug mit falscher Version | 1 |
| Werkzeug liest die Standardeingabe, danach folgt ein Befund | 1 |
| Version mit angehängtem Komma | 0 |
| Bash 4.0, unveränderter Stand | 0 |
| Bash 4.0, d-check meldet 0.93.0 | 1 |
| Bash 3.2 | 2, mit Diagnose |
| Unbekannter Pflichtgrad, unbekannte Prüfform, unbekannte Soll-Quelle | je 2 |
| Leerer Werkzeugname, doppeltes Werkzeug, vier statt sechs Spalten | je 2 |
| Soll mit vorangestelltem `v` | 2 |
| Leeres Inventar | 2 |
| Ausdruck ohne Fanggruppe | 2 |
| Ungültiger Ausdruck | 2 |
| Leere Liste | 2 |

## Re-Evaluierungs-Trigger

- `make environment-check` vergleicht selbst mit den Pin-Stellen und gibt bei Erfolg Soll und Ist aus.
- Die Umgebung wird an einem zweiten Ort geprüft, etwa in einer CI.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-30 | Proposed | — |
| 2026-12-30 | Accepted | — |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
Spätere Korrekturen oder Schärfungen entstehen als neue ADR mit
`Supersedes` (Baseline-Regelwerk `modul-04-adrs.md`
§Hard Rule für Accepted-ADRs).
