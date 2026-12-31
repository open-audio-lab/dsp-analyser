# Review-Report: slice-pegel-browsertest, Nachprüfung — 2026-12-31

**Review-Art:** Code — Nachprüfung der Behebungen, dazu neue Fehler durch sie.

**Gegenstand:** `slice-pegel-browsertest`, Commits `9d8ca0d` und `6b9acea`, Diff `6babee7..6b9acea` ohne
`docs/reviews`. Vorlauf: `docs/reviews/2026-12-31-slice-pegel-browsertest.md` (F-1 bis F-8) und
`docs/reviews/2026-12-31-slice-pegel-browsertest-verifikation.md` (V-1 bis V-7).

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

- Slice-Plan `slice-pegel-browsertest`, beide Vorläufe
- [ADR-0009](../plan/adr/0009-automatischer-browsertest.md), LH-FA-156, LH-RB-02, SPEC-119, SPEC-120
- `AGENTS.md` §3, besonders §3.7 und §3.8
- Sensor-Seiten zu `make browser-check` und `make web-check`

---

## Stand der Befunde aus den Vorläufen

| ID | Stand | Beleg |
|---|---|---|
| F-1 | behoben | Eigene Probe: Nach Strg+C am Pseudoterminal, SIGTERM und SIGHUP an `browser.sh` endete `make` nach 2,2 bis 2,3 s mit 130, 143 und 129, kein Prozess blieb übrig. `ergebnis.json` liegt je Lauf in einem eigenen Verzeichnis |
| F-2 | teilweise | Eigene Probe: `import.meta.glob` meldet die Suche, Skript und Verweis in `index.html`, `new URL` und `url()` in CSS lehnt der Bau ab. Grün bleibt `new URL` mit `?inline`, siehe N-1 |
| F-3 | behoben | Eigene Probe: `console.error` in einem eigenen Kontext ist rot in allen vier Kombinationen, ob der Kontext geschlossen wird oder offen bleibt |
| F-4 | behoben | Kommentar nennt Projekte und Ausgang, „Grenze“ 4 nennt entfernte und leere Fälle |
| F-5 | behoben | Der Skriptkopf beschränkt die Zusage auf `check` und nennt den Proxy bei `fetch` |
| F-6 | behoben | `make pin-check` nennt für `ip` das Ist 6.1.0 |
| F-7 | behoben | Die Seite nennt je Datei die zulässigen Einbindungen, passend zu `nurDort` |
| F-8 | behoben | Die Sensor-Seite nennt 90 und 120 Sekunden |
| V-1 | behoben | Eigene Probe: Alle Projekte auf 1280 Pixel gesetzt ergibt 10 rote Fälle mit „Breite der Seite“. `test.use({ viewport })` ist bei 360 rot |
| V-2 | behoben | Eigene Probe: Ein Fall, der nur die Seite lädt, bestand in 48 von 48 Läufen. Die Verifikation sah vorher 14 von 48 rot |
| V-3 | behoben | `.skip`, `.fixme`, `.fail`, `.only` und ein selbst gestarteter Browser sind Befunde der Suche, vorzeitiges Ende und späte Meldung stehen in „Grenze“ 4. Andere Umwege siehe N-2 |
| V-4 | behoben | Der Ausdruck trifft nur das eingebettete Skript. Ein Stilattribut im CSP-Fall ist in allen vier Kombinationen rot, siehe auch N-6 |
| V-5 | behoben | Eigene Probe mit ersetztem `curl` und kleinem Archiv: Ein Verzeichnis ohne Programm wird ersetzt. Bei falscher Prüfsumme bleibt es unverändert, kein Rest in der Ablage |
| V-6 | behoben | Plan §3 nennt `@types/node` |
| V-7 | behoben | Die Meldung nennt „im Test als skipped vorgesehen, verlangt ist passed“ |

## Findings

Form nach §Output-Schema des Reviewer-Skills, Quelle `v7.2.0` · `regelwerk/modul-10-review-harness.md`
§Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| N-1 | LOW | `new URL('../browsertest/umgebung.ts?inline', import.meta.url)` in `src/main.ts` bringt den Testquelltext als `data:` ins Bündel. `make web-check`, `make web-bundle`, `make web-bundle-check` und `make test` endeten mit 0, die Sensor-Seite sagt für beide Prüfungen Rot zu. | `AGENTS.md` §3.8, Rest von F-2 | `src/adapters/driving/web/ui/vite.config.ts` · `const fremd =` | nein — die Gates bleiben grün | Umweg einer Prüfung fehlt in „Grenze“ |
| N-2 | LOW | Zwei Umwege in einer Falldatei bleiben grün und fehlen in „Grenze“: `test.use` ersetzt die Prüfung `meldungen` durch eine leere, danach besteht ein Fall mit `console.error` in allen vier Kombinationen. `test.step["skip"]` meldet die Suche nicht, sie erkennt nur die Schreibweise mit Punkt. | `AGENTS.md` §3.8 | `tools/harness/web-suche.mjs` · `const faelle =` | nein — die Gates bleiben grün | Umweg einer Prüfung fehlt in „Grenze“ |
| N-3 | LOW | „Eine noch ladende Seite meldete sonst das beendete Programm“ beschreibt im Konjunktiv die verworfene Reihenfolge statt der geltenden Zusage. | `AGENTS.md` §3.7 | `src/adapters/driving/web/ui/browsertest/umgebung.ts` · „meldete sonst das beendete Programm“ (Zeile 80) | nein | Kommentar beschreibt die verworfene Alternative |
| N-4 | INFO | Seiten in einem eigenen Kontext prüft `breite` nicht, 700 Pixel bestanden. `programm` schließt sie auch nicht vor dem Programmende. Ein falsches Rot wie in V-2 trat dort in 40 Läufen nicht auf. | SPEC-120, Maintainability | `src/adapters/driving/web/ui/browsertest/umgebung.ts` · `for (const seite of context.pages())` (Zeile 83) | nein | Prüfung gilt nur dem vorgegebenen Kontext |
| N-5 | INFO | SIGTERM an `browser.sh` wirkt bei `fetch` erst nach dem Ende von `curl`, also nach bis zu 900 Sekunden je Archiv. Zugesagt ist das Ende nur für `check`. | Maintainability | `tools/harness/browser.sh` · `trap 'abbruch 143' TERM` (Zeile 60) | nein | Signal wirkt verzögert |
| N-6 | INFO | Der CSP-Fall sucht mit `^` ohne `m` in den verbundenen Meldungen. Geht eine andere Meldung voraus, scheitert er nach 5 Sekunden an der Wartezeit statt mit der eigentlichen Ursache. | Maintainability | `src/adapters/driving/web/ui/browsertest/start.pw.ts` · `meldungen.alle.join` | nein | Fehlermeldung nennt nicht die Ursache |

**Einstufung.** N-1 ist LOW statt MEDIUM wie F-2: Alle Wege, die ausführbaren Code des Browsertests einbinden, sind
jetzt rot, übrig ist Text in einer Schreibweise, die nur absichtlich entsteht. N-3 ist LOW, weil der zweite Satz
desselben Kommentars eine Zusage trägt und kein Versagen zu erzählen ist.

## Belege

Die Proben liefen in einer Kopie des Repos, die danach gelöscht wurde. Browserläufe über `make browser-check` ohne
neuen Bau von Full.

- **Unverändert:** 20 von 20 Fällen in 21,0 s.
- **Meldungen beim Schließen der Seiten:** Konsole und Verstoß gegen die Content Security Policy als letzte Handlung
  eines Falls sind in allen vier Kombinationen rot. Eine Meldung aus `pagehide` ist in Chromium rot, in Firefox grün.
  Sie entsteht nach dem Ende des Falls und fällt unter „Grenze“ 4.
- **CSS mit `?inline`:** Suche und Bau bleiben grün, `make test` lehnt das Bündel wegen `url()` ab.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `tools/harness/browser.sh`, Signale, `wait`, Ausgänge | geprüft, ohne weiteren Befund. Der Ausgang des Laufs bleibt erhalten, ein zweites Signal beim Aufräumen wird ignoriert (am Code gelesen) |
| `tools/harness/browser.sh`, Ersetzen der Ablage | geprüft, ohne Befund: Gelöscht wird erst nach Prüfsumme und Entpacken. Echter Abruf nicht ausgeführt |
| `umgebung.ts`, Schließen der Seiten | geprüft, ohne Befund zu verlorenen Meldungen innerhalb eines Falls |
| `vite.config.ts` und `tools/harness/web-bau.test.mjs` | geprüft, ohne weiteren Befund, keine falschen Treffer am vorhandenen Bündel |
| `tools/harness/web-suche.mjs`, falsche Treffer | geprüft, ohne Befund an den vorhandenen Quellen. Wörter wie „connected“ in einem Fall wären ein Treffer, die Sensor-Seite nennt Textsuche und Kommentare als Grenze |
| `tools/harness/browser-ergebnis.mjs`, `tools/harness/pin-check.sh` | geprüft, ohne Befund |
| Sensor-Seiten und Plan | geprüft, ohne weiteren Befund |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 3 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Umweg einer Prüfung fehlt in „Grenze“ · Kommentar beschreibt die verworfene
Alternative · Prüfung gilt nur dem vorgegebenen Kontext · Signal wirkt verzögert · Fehlermeldung nennt nicht die
Ursache

## Verdikt

**Merge-blockierend:** nein — kein HIGH und kein MEDIUM offen.

**Übergabe:** N-1 bis N-3 gehen an den Implementer zur Behebung oder begründeten Annahme, die Finding-Klassen in die
Slice-Closure §7. „Umweg einer Prüfung fehlt in ‚Grenze‘“ trat in beiden Reviews auf.
