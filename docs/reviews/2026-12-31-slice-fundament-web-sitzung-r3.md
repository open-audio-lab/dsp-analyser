# Review-Report: slice-fundament-web-sitzung, dritter Lauf — 2026-12-31

**Review-Art:** Code — Nachprüfung der Befunde S-1 bis S-5 und Prüfung der Behebung gegen Plan, Entscheidungen, harte
Regeln und Konventionen, dazu rohe Anfragen an weiterverwendete Verbindungen und Läufe der Tests unter Last.

**Gegenstand:** `slice-fundament-web-sitzung`, Diff `43d8e17..7712402`

**Skill:** `.harness/skills/reviewer.md` @ `cf010e7` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-31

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

- Reports des ersten und zweiten Laufs zu `slice-fundament-web-sitzung`, Bericht der Verifikation mit F-1, F-2 und F-4
- Plan `slice-fundament-web-sitzung`
- [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md), [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
  [LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz)
- SPEC-017, SPEC-067, SPEC-117
- `AGENTS.md` (Hard Rules)
- Quelltext von `net/http` aus Go 1.27.5 zum Schreiben der Kopfzeilen und Verwerfen von Rümpfen

---

## Stand der Befunde aus dem zweiten Lauf

| ID | Stand | Beleg |
|---|---|---|
| S-1 | behoben | Fall 2. Nach defektem Nachsatz folgt eine Antwort und das Verbindungsende. Das gilt auch für HTTP/1.0 mit `Transfer-Encoding` (F-1 der Verifikation) |
| S-2 | behoben | Fall 4. Betriebsmeldungen tragen `SPEC-117 LISTEN_FAILED`, die Fehlertabelle nennt die Störung im Betrieb |
| S-3 | behoben | Fall 2. Jede Antwort auf eine Anfrage mit Inhalt kündigt das Ende mit `Connection: close` an |
| S-4 | angenommen | INFO, der Kommentar des Tests sagt nicht mehr zu |
| S-5 | offen, vorgemerkt | INFO, kommt laut Implementer in die Closure-Notiz |

Der Kommentar in `annahme.go` stimmt für alle geprüften Wege. `Connection: close` lässt `net/http` das Lesen vor der
Antwort überspringen. Einen Inhalt, den `ContentLength` mit 0 meldet, gibt es nach dem Quelltext nur unter HTTP/1.0.
Dort schließt der Zugang immer. Das Lesen des Codes in `/session` geschieht im Handler, der Kommentar spricht von
`net/http`.

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| T-1 | INFO | `TestBetriebsmeldung` wartet ohne Frist auf die Bereitmeldung. Scheitert das Binden, hängt der Test bis zum Zeitlimit von Go (10 min), statt den Fehler zu nennen. Dasselbe Muster war F-4 der Verifikation. Aus dem Quelltext abgeleitet, nicht ausgeführt | Maintainability | `src/adapters/driving/web/web_test.go:676` · „strings.TrimPrefix(<-bereit, "http://")“ | nein | Test wartet ohne Frist |

## Erprobung

Kopie von `7712402` außerhalb des Arbeitsbaums, linux/amd64, Go 1.27.5. Rohe Anfragen gingen über TCP an das gebaute
Programm am Pseudoterminal.

| Nr. | Fall | Ergebnis |
|---|---|---|
| 1 | Unveränderter Stand: `make full-check`, `make test`, `make arch-check`, `make lint`, `make docs-check-host` | je 0 |
| 2 | 20 Formen mit Inhalt oder unter HTTP/1.0, dahinter eine Anfrage mit gültigem Token: mit Länge, verspätet, über 256 KiB, 100 MiB, in Stücken, defektes Stück, defekter Nachsatz, Länge und Kodierung zugleich, `Expect`, GET, HEAD und OPTIONS mit Inhalt, HTTP/1.9 | je **eine** Antwort mit `Connection: close`, dann Verbindungsende. Fehlt der Inhalt, kommt die Ablehnung sofort, das Ende nach 5 s |
| 3 | HTTP/1.1 ohne Inhalt oder mit Länge 0, dahinter weitere Anfragen | Verbindung wird weiterverwendet, jede Anfrage einzeln geprüft |
| 4 | Einzeln geändert: Bedingung nur mit Länge, Bedingung nur mit HTTP/1.0, Bindung an alle Adressen bei gleicher Anzeige, Meldung ohne Code, Meldungen verworfen, Terminalprüfung an Standardeingabe | je 2, die neuen Tests greifen |
| 5 | Web-Tests in zufälliger Reihenfolge: mit 1 % einer CPU, dreimal mit 10 %, dreimal mit Race-Detektor. Die neuen und die Tests mit `Setrlimit` zusätzlich zwanzigmal | je 0 |

**Tests mit `Setrlimit`:** Sie stören andere Tests nicht. Die Grenze gilt nur für den Prozess des Pakets `web`. Beide
Tests laufen nacheinander, und `TestLesefrist` als einziger paralleler Test läuft erst, wenn alle übrigen fertig sind.
Beide setzen die Grenze vor jeder Auswertung zurück. Das Ergebnis hängt nicht davon ab, wie viele Dateinummern
belegt sind, weil die Grenze 0 jede neue ablehnt. Ein später ergänzter Test mit `t.Parallel()` ändert daran nichts,
solange die beiden selbst nicht parallel laufen.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driving/web` | S-1 bis S-3 behoben, kein Weg an den Prüfungen vorbei. Befund T-1 |
| `src/bootstrap` | Terminalprüfung durch Test gedeckt, ohne Befund |
| `spec/` | SPEC-117 stimmt mit dem Verhalten überein, ohne Befund |
| `docs/reviews/` | Report des zweiten Laufs und Bericht der Verifikation abgelegt, ohne Befund |
| Harte Regeln | Keine Suppression, keine gelockerte Schwelle, Kommentare ohne Befund |

Nicht geprüft: Verhalten in einem echten Browser, Ausführung auf linux/arm64, `make gates` als Gesamtlauf und
`make core-check`, Meldung bei einem Absturz im Handler. Die Erfüllung der DoD prüft der Verifier.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 0 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Test wartet ohne Frist

## Verdikt

**Merge-blockierend:** nein.

**Übergabe:** T-1 verlangt keine Aktion. S-5 gehört in die Closure-Notiz. Der Slice geht an den Verifier zur Nachprüfung
von F-1, F-2 und F-4. Der Report ist ein Lauf-Beleg und ersetzt keine Verifikation gegen die DoD.
