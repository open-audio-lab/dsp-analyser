# Verifikation: slice-fundament-web-werkzeuge — 2026-12-31

**Gegenstand:** `slice-fundament-web-werkzeuge`, Commit `55f10de` auf `main`, Umsetzung `590e75a^..55f10de`

**Rolle:** Verifier, geprüft gegen DoD, Plan, Spezifikation und ADR · **Modell:** claude-opus-5-6

**Bezug:** [vierter Review-Report](2026-12-31-slice-fundament-web-werkzeuge-r4.md),
[LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
[LH-RB-02](../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build),
[ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md), [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md),
[ADR-0008](../plan/adr/0008-pnpm-als-paketmanager.md), SPEC-112 und SPEC-119

**Umgebung:** linux/amd64, Node 26.15.1, pnpm 12.31.0. Alle Proben liefen in zwei Kopien außerhalb des Arbeitsbaums,
einer vollständigen und einem Klon ohne `node_modules`. Der Klon hatte ein eigenes HOME und damit einen eigenen Speicher
von pnpm.

## Ergebnis

Die drei Liefer-Punkte und das Doku-Update sind erfüllt. Z-1, Z-3 und Z-4 sind behoben. Z-2 ist für die Angaben auf der
geprüften Liste behoben, die Zusage dazu reicht aber weiter als die Prüfung (F-1, LOW). Kein Befund verhindert den
Abschluss.

## Liefer-Punkte und Doku

| Punkt | Urteil | Beleg |
|---|---|---|
| 1: Pins, Installation, Lockfile | erfüllt | Tabelle „Pins und Installation“ |
| 2: Prüfungen und Diagnose | erfüllt | Tabelle „Gegenproben der Gates“ |
| 3: Bündel | erfüllt | `make web-bundle` in beiden Kopien, mit verschieden tiefen Pfaden und getrennten Installationen: vier Dateien mit gleichen Prüfsummen, gleich dem eingecheckten Bündel |
| Doku-Update | erfüllt | `AGENTS.md` §3.1 nennt Node, pnpm und die zulässigen Aufrufe. `harness/README.md` §Sensors führt alle fünf Targets, die Sensor-Seite besteht, SPEC-119 steht in §7 |
| `make gates` | grün | Exitcode 0 in der Kopie. Der Nachweis im Repo nennt `55f10de` |
| Review | erfüllt | Vier Reports. Die Behebungen in `55f10de` hat kein Reviewer gesehen, sie sind hier geprüft |

### Pins und Installation

| Probe | Ergebnis |
|---|---|
| Anderer Pin für Node, anderer für pnpm, Pin doppelt | `make pin-check` je 2, mit Soll und Ist oder „2 Treffer“ |
| Anderer Pin für pnpm, `make web-check` | 2, endet vor der Web-Prüfung |
| `make web-install` im Klon mit leerem Speicher | 0, 91 Pakete geholt, danach beide Web-Gates ohne Netz 0 |
| `make web-lock` mit und ohne Lockfile, je mit und ohne `node_modules` | je 0, Lockfile unverändert |
| `make web-install` ohne Lockfile | 2, `node_modules` bleibt erhalten |
| Prüfsumme im Lockfile geändert | `make web-install` 2, `ERR_PNPM_TARBALL_INTEGRITY` |
| Ausnahme vom Mindestalter für `svelte` entfernt | `make web-install` 2, `ERR_PNPM_MINIMUM_RELEASE_AGE_VIOLATION` |
| Paket mit Installationsskript ergänzt (`esbuild` 0.25.0) | `make web-lock` 0, `make web-install` 2 mit `ERR_PNPM_IGNORED_BUILDS` |
| Dasselbe ohne `strictDepBuilds` | `make web-install` 0, das Skript lief nicht: `bin/esbuild` hat 9 kB. Zur Kontrolle mit Erlaubnis: 10 MB |

### Gegenproben der Gates

Bis auf die letzte Zeile liefen alle Proben ohne Netz über `unshare -rn`. Der unveränderte Stand ergibt für beide
Gates 0.

| Probe | Ergebnis |
|---|---|
| Falscher Typ in einer `.ts`-Datei und in `App.svelte`, Bild ohne Alternativtext | `make web-check` je 2 |
| Anderer Text in der Überschrift | `make web-check` 2, der Komponententest scheitert |
| `{@html name}` und `eval("1")` | `make web-check` je 2, mit Datei und Zeile |
| Quelle geändert, `index.html` im Bündel geändert, Datei im Bündel ergänzt, Datei entfernt | `make web-bundle-check` je 2 |
| `node_modules` fehlt, Lockfile geändert, `package.json` geändert | beide Gates je 2, die Meldung nennt `make web-install` oder `make web-lock` |
| Fassung eines installierten Pakets geändert | `make web-check` 2, mit Soll und Ist |
| Node oder pnpm nicht im Pfad | beide Gates je 2 mit Diagnose. `make build` bleibt 0, wie für reinen Go-Code vorgesehen |

## Hinweise des vierten Reviews

| ID | Status | Beleg |
|---|---|---|
| Z-1 | behoben | Nicht erreichbare Registry in `~/.npmrc` und unter `~/.config/pnpm`, leerer Speicher: `make web-install` und `make web-lock` je 0, Lockfile unverändert. Zur Kontrolle gehen mit `web.sh` und `pnpm-workspace.yaml` aus `474aaee` die Anfragen an diese Registry. Eine `.npmrc` in `ui` oder an der Wurzel lenkt `make web-lock` ebenfalls nicht um |
| Z-2 | teilweise behoben | `overrides` färbt beide Web-Gates, `make web-lock` und `make web-install` rot. `make web-check` erkennt es auch in Anführungszeichen und in einer Zeile, dazu `packageExtensions`, `patchedDependencies`, `catalog` und `configDependencies`. Rest siehe F-1 |
| Z-3 | behoben | `docs/plan/planning/wave-fundament.md` nennt Go, Node und pnpm |
| Z-4 | behoben | Nach dem Abbruch wegen eines Installationsskripts fehlt `node_modules`, die Meldung nennt die Abhilfe und `make web-check` ist rot. Wird der Lauf von außen beendet, bleiben Teile liegen, `make web-check` war in drei Versuchen jedes Mal rot. Ein neuer Lauf stellt alles her |

## Befunde

| ID | Kategorie | Befund | Stelle |
|---|---|---|---|
| F-1 | LOW | Die Sensor-Seite sagt zu, dass Angaben in `pnpm-workspace.yaml`, die Fassungen ändern, ein Befund sind. `web-installation.mjs` sagt zu, dass die Datei keine Fassungen ändert. Geprüft wird nur eine feste Liste von Namen. Nicht erkannt werden `ignoredOptionalDependencies`, das Pakete aus dem Lockfile entfernt, und `overrides :` mit Leerzeichen vor dem Doppelpunkt, das pnpm anwendet. Eine Datei `.pnpmfile.cjs` in `ui` ändert Fassungen ebenso. In allen drei Fällen bleiben `make web-lock`, `make web-install` und beide Gates grün | `harness/sensors/web-check.md` · „andere Angaben, die Fassungen ändern“ |
| F-2 | INFO | `make web-check` ändert die Installation: `svelte-check` überschreibt in `svelte/types/index.d.ts` die Deklaration für `*.svelte` mit Leerzeichen. Der gemeinsame Speicher bleibt unberührt, weil pnpm kopiert. An `packageImportMethod: copy` hängt dieser Schutz | `src/adapters/driving/web/ui/pnpm-workspace.yaml` |
| F-3 | INFO | `harness/README.md` bindet beide Web-Gates nur an ADR 6. ADR 8 nennt sie als Prüfung von Lockfile und Installation, die Sensor-Seite führt beide | `harness/README.md` §Sensors |

Zu F-1: Ist das Lockfile noch nicht angepasst, bleibt `make web-check` bei `.pnpmfile.cjs` grün, `make web-install`
bricht ab. Danach steht die Änderung sichtbar im Lockfile. Abhilfe ist eine Liste erlaubter Angaben samt Verbot
von `.pnpmfile.*` oder eine engere Zusage mit genannter Grenze.

## Entscheidungen, Spezifikation und Plan

| Gegenstand | Ergebnis |
|---|---|
| [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md), SPEC-112 | Für Node und pnpm eine Pin-Stelle, Vergleich mit dem Ist, Protokoll mit Soll und Ist. Ein fehlendes optionales Werkzeug ist kein Befund |
| [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) | Orte, strenge Typprüfung, Ausschlüsse und Lizenzhinweis stimmen. Der Lizenzhinweis nennt als Fremdcode nur Svelte. Die vier Prüfungen an Quellen und Bündel bestehen, die Go-Tests zu eingebetteten Dateien gehören zu `slice-fundament-startseite` |
| [ADR-0008](../plan/adr/0008-pnpm-als-paketmanager.md) | Prüfsummen, gesperrte Skripte, Mindestalter und Vergleich vor jedem Gate sind belegt. npm ist nicht gepinnt |
| SPEC-119 | Alle Sätze belegt |
| Plan §3 | Alle Zeilen umgesetzt, die direkten Pakete stimmen mit `package.json` überein. Nicht genannt sind `tools/harness/lint.sh` und `src/bootstrap/importziel_test.go`, beide nehmen nur `node_modules` aus. Das passt zum Zweck der letzten Planzeile |
| Abgrenzung §1 | Eingehalten: keine Einbettung, kein Browsertest, weder ESLint noch Prettier |

## Nicht geprüft

- linux/arm64. Ob das Bündel dort gleich ausfällt, bleibt als Risiko aus §6 offen.
- Bauten auf verschiedenen Rechnern, geprüft sind verschiedene Verzeichnisse auf einem.
- Verhalten im echten Browser und Inhalt der fremden Pakete.
- Jeder einzelne Ausschluss der Textsuche am Target. Zwei sind dort erprobt, die übrigen halten die mitlaufenden Tests.
- Weitere Einstellungen von pnpm, die Fassungen ändern, über die in F-1 genannten hinaus.

## Vor dem Schließen zu tun

1. Über F-1 entscheiden: beheben oder die Grenze nennen. F-2 und F-3 verlangen keine Aktion.
2. Diesen Bericht committen, Ausgänge der beiden Risiken setzen, Register fortschreiben.
3. §7 mit Lerneintrag füllen, DoD-Punkte abhaken, `make gates` auf `main`, dann der reine Move nach `done/`.
