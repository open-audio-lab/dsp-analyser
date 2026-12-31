# Review-Report: slice-pegel-browsertest — 2026-12-31

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** `slice-pegel-browsertest`, Commit `36ba05a` (Diff `36ba05a~1..36ba05a`)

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

- Slice-Plan `slice-pegel-browsertest`
- [ADR-0009](../plan/adr/0009-automatischer-browsertest.md),
  dazu [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md),
  [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) und [ADR-0008](../plan/adr/0008-pnpm-als-paketmanager.md)
- LH-FA-156, LH-RB-02, SPEC-112, SPEC-119, SPEC-120
- `AGENTS.md` §3, besonders §3.1, §3.7 und §3.8
- Sensor-Seiten zu `make browser-check`, `make web-check` und `make pin-check`

---

## Findings

Form nach §Output-Schema des Reviewer-Skills, Quelle `v7.2.0` · `regelwerk/modul-10-review-harness.md`
§Ziel-Form: Reviewer-Skill. Die Belege zu den Proben stehen darunter.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Ein Abbruch beendet den Lauf nicht: Strg+C stoppt Playwright nicht, und nach SIGTERM an `browser.sh` laufen Programm und Browser weiter. Ein sofort neu gestarteter Lauf teilt sich dann `ergebnis.json` und den Arbeitsspeicher mit dem alten. | Kopf von `browser.sh` („Was der Lauf gestartet hat, endet mit ihm“), Sensor-Seite zu `make browser-check` („Mit ihm enden Programm und Browser“) | `tools/harness/browser.sh` · `timeout --kill-after=5 "$frist"` (Zeile 97), Zusage in Zeile 6–7 | nein — kein Gate bricht einen Lauf ab, Probe P-1 | Zusage im Skriptkopf gilt nicht beim Abbruch |
| F-2 | MEDIUM | Ausgelieferte Quellen können Dateien des Browsertests einbinden, ohne dass die Suche es meldet: `import.meta.glob` und ein `src` in `index.html` treffen den Ausdruck `einbindung` nicht. Mit `?raw` steht der Quelltext von `umgebung.ts` im Bündel, und `make web-check`, `make web-bundle-check` und `make test` sind grün. | `AGENTS.md` §3.8, Sensor-Seite zu `make web-check` („jede Einbindung zwischen dem Browsertest und den übrigen Quellen“), Plan §6 drittes Risiko | `tools/harness/web-suche.mjs` · `const einbindung =` (Zeile 46), Zusage in Zeile 6–7 | nein — die Gates bleiben grün, Probe P-2 | Umweg einer Prüfung fehlt in „Grenze“ |
| F-3 | MEDIUM | Meldungen einer Seite in einem eigenen Browserkontext gehen verloren. `umgebung.ts` hört nur auf den vorgegebenen `context`, ein Fall kann über `browser.newContext()` unbeobachtet bestehen. | [ADR-0009](../plan/adr/0009-automatischer-browsertest.md) („jede andere ist ein Befund“), `AGENTS.md` §3.8, Kommentar „und damit immer deren Pruefungen“ in `web-suche.mjs` Zeile 48–49 | `src/adapters/driving/web/ui/browsertest/umgebung.ts` · `context.on('console'` (Zeile 71–75) | nein — `make browser-check` bleibt grün, Probe P-3 | Umweg einer Prüfung fehlt in „Grenze“ |
| F-4 | LOW | Der Kommentar sagt zu, Namen und Zahl der Fälle würden gegen das Soll gehalten. Eine Sollliste besteht nicht: Ein entfernter Fall und ein Fall mit vorzeitigem `return` bleiben ohne Befund, und „Grenze“ nennt beides nicht. | `AGENTS.md` §3.7 und §3.8 | `src/adapters/driving/web/ui/browsertest/playwright.config.ts` · „hält Namen, Zahl und Ausgang der Fälle“ (Zeile 3–4) | nein — Probe P-3, Fall I | Kommentar sagt mehr zu als der Code |
| F-5 | LOW | `curl` und `mktemp` laufen ohne `rein`. Proxy-Variablen, `~/.curlrc` und `TMPDIR` des Aufrufers wirken damit bei `fetch`, einen anderen Inhalt hält die Prüfsumme auf. | `AGENTS.md` §3.7 | `tools/harness/browser.sh` · „Umgebungsvariablen des Aufrufers gelten nicht.“ (Zeile 7), `curl -fsSL` (Zeile 58) | nein — am Code gelesen | Kommentar sagt mehr zu als der Code |
| F-6 | LOW | Das Prüfprotokoll zeigt für `ip` „Ist: unlesbar“, weil `ip` die Option `--version` nicht kennt. Die Version des neuen Werkzeugs ist damit nicht belegt. | LH-RB-02 (Nachweis mit Soll und Ist), [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md) | `tools/harness/environment-inventory.txt` · „schaltet Loopback im Netzraum ein“ (letzte Zeile) | ja — Ausgabe von `make pin-check` | Ist-Wert im Protokoll unlesbar |
| F-7 | LOW | Die Seite nennt Node-Module und `@playwright/test` in beiden Dateien als zulässig. Der Code erlaubt Node-Module nur in `umgebung.ts`, dort nur zwei. | Maintainability | `harness/sensors/web-check.md` · „Node-Module und `@playwright/test` außerhalb der Dateien“ (Zeile 59) | ja — `make web-check`, Gegenprobe `node:net` in `playwright.config.ts` | Sensor-Seite ungenauer als der Code |
| F-8 | INFO | Vor den 120 Sekunden greift `globalTimeout` mit 90 Sekunden. Die Sensor-Seite nennt nur die äußere Frist. | Maintainability | `src/adapters/driving/web/ui/browsertest/playwright.config.ts` · `globalTimeout: 90_000` (Zeile 24) | nein | Sensor-Seite ungenauer als der Code |

## Belege

Alle Proben liefen in einer Kopie des Repos, die danach gelöscht wurde. Browserläufe über `make browser-check` ohne
neuen Bau von Full, einzelne Fehlerausgänge über `browser.sh` mit den Pins aus `web.mk`.

- **P-1, Abbruch.** Strg+C am Pseudoterminal rund 4 Sekunden nach Beginn der Fälle: Alle 20 Fälle liefen zu Ende,
  `make` endete erst 14,6 Sekunden nach dem Abbruch. SIGTERM an `browser.sh`: `make` endete nach 1,1 Sekunden,
  Playwright lief rund 30 Sekunden weiter und meldete am Ende „20 passed“. `timeout` legt ohne `--foreground` eine
  eigene Prozessgruppe an. Dass ein zweiter Lauf `ergebnis.json` teilt, ist aus dem festen Pfad gelesen, nicht
  ausgeführt.
- **P-2, Einbindung.** `import.meta.glob('../browsertest/umgebung.ts', { query: '?raw', eager: true })` in
  `src/main.ts`: `make web-check`, `make web-bundle`, `make web-bundle-check` und `make test` endeten mit 0, die
  Adresse `192.0.2.1` aus `umgebung.ts` stand im JavaScript des Bündels. Dieselbe Einbindung ohne `?raw` und
  ein Skript mit `src="/browsertest/start.pw.ts"` in `index.html` ließen `make web-check` ebenfalls grün. Dort
  scheiterte erst der Bau, weil Playwright das nicht installierte Paket `kerberos` nennt, nicht wegen einer Regel.
- **P-3, Meldungen.** Neun Fälle in vier Kombinationen. Gemeldet wurden in beiden Browsern: Konsole, Verstoß gegen die
  Content Security Policy durch Skript und Bild jeweils am Ende des Falls, abgelehntes Versprechen, Ausnahme und
  Verstoß unmittelbar vor `reload`, Meldung vor `page.close()`. Nicht gemeldet wurde `console.error` in einem eigenen
  Kontext (Fall F), viermal bestanden. Ein Fall mit `return` in Firefox (Fall I) bestand ebenfalls viermal.
- **P-4, Ausgänge.** Pin fehlt: 2. `ip` fehlt bei `check`: 2. `curl` fehlt bei `fetch`: 2. Andere Version im Pin: 1.
  Browser fehlt: 2 mit Abhilfe. `test.skip` an einem Fall: `browser-ergebnis.mjs` meldet vier Befunde, Ausgang 1.
  Ohne `--net`: „externes Netz“ scheitert mit „keine Antwort“ statt `ENETUNREACH`.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `tools/harness/browser.sh`, Holen | geprüft, ohne weiteren Befund: Vergleich vor `unzip`, Ablage durch Umbenennen, Pins ohne Prüfsumme abgelehnt. Falsche Prüfsumme und echter Abruf nicht selbst ausgeführt |
| `tools/harness/browser.sh`, Netzraum und Ausgänge | geprüft, ohne weiteren Befund (P-4) |
| `tools/harness/browser-ergebnis.mjs` und Gegenproben | geprüft, ohne Befund: nicht gelaufen, übersprungen, wiederholt, Fehlschlag erwartet und fehlende Kombination werden gemeldet |
| `tools/harness/web-suche.mjs`, übrige Regeln | geprüft, ohne weiteren Befund: `import`, `from` und `require` mit relativem Pfad, `node:` oder Paketnamen, dazu Ort und Name der Tests |
| `src/adapters/driving/web/ui/browsertest`, Zeitabhängigkeit | geprüft, ohne Befund: Gewartet wird auf Zustände, feste Zeiten sind nur Obergrenzen. Drei vollständige Läufe bestanden, keine Messung unter Last |
| `src/adapters/driving/web/ui`, Pakete und Lockfile | geprüft, ohne Befund: ein `package.json`, genaue Fassungen, Ausnahmen vom Mindestalter mit Fassung |
| `web.mk`, `repo.mk` | geprüft, ohne Befund: Gate in der Kette, `full-check` läuft vorher |
| `spec/specification.md` SPEC-120, `AGENTS.md`, `harness/README.md` | geprüft, ohne Befund |
| `README.md`, `README.de.md` | geprüft, ohne Befund. Die Angabe von 340 MB Download ist nicht nachgemessen |
| Kommentare nach `AGENTS.md` §3.7 | geprüft, ohne Befund zu Form und Klasse. Inhaltlich zu weite Zusagen stehen in F-1 bis F-5 |
| Suppression nach `AGENTS.md` §3.2 | geprüft, ohne Befund |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 3 |
| LOW | 4 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Zusage im Skriptkopf gilt nicht beim Abbruch · Umweg einer Prüfung fehlt in
„Grenze“ · Kommentar sagt mehr zu als der Code · Ist-Wert im Protokoll unlesbar · Sensor-Seite ungenauer als der Code

## Verdikt

**Merge-blockierend:** ja — F-1, F-2 und F-3 sind MEDIUM.

**Übergabe:** Die Findings gehen an den Implementer, die Finding-Klassen in die Slice-Closure §7. Die Prüfung gegen
die DoD ist Aufgabe des Verifiers.
