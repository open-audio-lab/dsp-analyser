# Review-Report: slice-fundament-web-werkzeuge — 2026-12-31

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen, harte Regeln und Konventionen, dazu Proben, die die neuen
Prüfungen umgehen oder den Bau von außen beeinflussen sollen.

**Gegenstand:** `slice-fundament-web-werkzeuge`, Commit `590e75a`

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

- Plan `slice-fundament-web-werkzeuge`, zur Abgrenzung `slice-fundament-startseite`
- [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md), [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md)
- [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
  [LH-RB-02](../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build),
  [LH-RB-03](../../spec/lastenheft.md#lh-rb-03--lokale-verarbeitung)
- SPEC-112, SPEC-119
- `AGENTS.md` (Hard Rules, besonders §3.1, §3.2, §3.6, §3.7)
- Vorgabe des Auftraggebers, nicht geprüft: Svelte 5.64.0 und Node über brew

---

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| W-1 | HIGH | Der Kommentar beschreibt im Konjunktiv, was ohne die Angabe geschähe. Der Skill führt diese Form als HIGH. Auf Bau und Prüfungen wirkt sie sich nicht aus | `AGENTS.md` §3.7 | `src/adapters/driving/web/ui/vite.config.ts:14` · „dort läge die Datei ohne diese Angabe“ | nein | Kommentar trägt keine der Kommentar-Klassen |
| W-2 | MEDIUM | Der Bau liest Dateien oberhalb des Repos. Ein Paket aus einem `node_modules` im Elternverzeichnis landet im Bündel, obwohl es weder in `package.json` noch im Lockfile steht. Liegt weiter oben eine `pnpm-workspace.yaml`, ändert eine PostCSS-Konfiguration dort das CSS. Nach `make web-bundle` sind beide Gates auf diesem Rechner grün, ein anderer Klon ist rot. Der Kommentar sagt das Gegenteil zu | [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) (Pakete), [LH-RB-02](../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build), `AGENTS.md` §3.7 | `src/adapters/driving/web/ui/vite.config.ts:6` · „Das Bündel hängt nur von den Quellen ab“ | ja; Fälle 4 und 5 | Bau hängt von Dateien außerhalb des Repos ab |
| W-3 | MEDIUM | Vitest führt nur `src/**/*.test.ts` aus. Ein scheiternder Test in `App.spec.ts` oder `B.test.js` läuft nicht, `make web-check` bleibt ohne Hinweis grün. Die Sensor-Seite nennt nur `skip` als Grenze | [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) (Fitness Function), SPEC-119 | `src/adapters/driving/web/ui/vite.config.ts` · „include: ['src/**/*.test.ts']“ | ja; Fall 6 | Prüfung deckt weniger ab, als ihre Doku zusagt |
| W-4 | MEDIUM | Die Textsuche lässt Wege offen, Text als HTML einzusetzen. `document["write"](…)` und `contentDocument?.write(…)` gehen durch, obwohl `document.write` ausgeschlossen ist. `createRawSnippet` von Svelte setzt wie `{@html}` eine Zeichenkette als HTML ein und fehlt in Suche, Sensor-Seite und Entscheidung. Setzt eine spätere Ansicht so einen Dateinamen ein, bleibt `make gates` grün. Heute verwendet keine Quelle diese Wege | [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) (Inhalte) | `tools/harness/web-suche.mjs` · „['document.write',“ | ja; Fall 7 | Prüfung deckt weniger ab, als ihre Doku zusagt |
| W-5 | LOW | Die Zusage „ohne Warnung“ lässt sich in der Konfiguration abschalten. Mit `warningFilter` in `vite.config.ts` oder einer `svelte.config.js` bleibt ein Bild ohne `alt` ohne Befund. Die Suche kennt nur `svelte-ignore`, die Sensor-Seite nennt den Weg nicht | SPEC-119, [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) | `tools/harness/web.sh` · „--fail-on-warnings“ | ja; Fall 8 | Prüfung deckt weniger ab, als ihre Doku zusagt |
| W-6 | LOW | Vite kopiert Dateien aus `ui/public` unverändert ins Bündel, die Typprüfung liest dort nichts. Ein Skript mit Syntaxfehler, eingebunden über `index.html`, wird mit grünen Gates ausgeliefert. Heute besteht das Verzeichnis nicht | SPEC-119 | `src/adapters/driving/web/ui/tsconfig.json` · „"include": ["src", "vite.config.ts"]“ | ja; Fall 9 | Prüfung deckt weniger ab, als ihre Doku zusagt |
| W-7 | LOW | Verglichen werden Fassung und Prüfsumme, nicht der Name des Pakets. Ein Eintrag `node_modules/svelte`, dessen Quelle auf ein anderes Paket der Registry zeigt, ist ohne Befund. Auch `overrides` in `package.json` ohne passendes Lockfile fällt nicht auf. Kopf und Sensor-Seite nennen beides nicht als Grenze | `AGENTS.md` §3.7 | `tools/harness/web-installation.mjs` · „haelt package.json, Lockfile und installierte Pakete gegeneinander“ | ja; Fall 10 | Kommentar sagt mehr zu als der Code |
| W-8 | LOW | Node ist für reinen Go-Code nur entbehrlich, wenn es fehlt. Ist eine andere Fassung installiert, endet schon `make build` mit einem Befund von `make pin-check`. Beide Übersichten und die Sensor-Seite nennen das nicht | [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) (Konsequenzen) | `README.de.md` · „Node ist dafür nicht nötig“ | ja; Fall 11 | Aussage widerspricht Verhalten |
| W-9 | INFO | Die Stilsuche meldet `style={x}`, aber nicht die gleichwertige Kurzform `{style}`, kein `style` in gespreizten Attributen und kein `<style>` innerhalb eines Elements. Das eingebettete `<style>` steht als Text in der Vorlage, die geplante Content Security Policy lässt es nicht zu. Auffallen würde das erst im Browser | [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) (Inhalte) | `tools/harness/web-suche.mjs` · „Stilattribut, zulaessig ist style:“ | ja; Fall 7 | Prüfung deckt weniger ab, als ihre Doku zusagt |

## Erprobung

Kopien von `590e75a` außerhalb des Arbeitsbaums, linux/amd64, Node 26.15.1, npm 11.21.3. Die Web-Targets liefen in einem
Netz-Namensraum ohne Verbindung, nur `make web-lock` und `make web-install` mit Netz.

| Nr. | Fall | Ergebnis |
|---|---|---|
| 1 | Unveränderter Stand: `make web-check`, `make web-bundle-check` ohne Netz, dazu `make arch-check`, `make build`, `make test`, `make lint`, `make docs-check-host` | je 0 |
| 2 | Zweite Kopie in tieferem Pfad mit Leerzeichen, ohne Pakete: `make web-check`, dann `make web-lock`, `make web-install`, beide Web-Gates | erst 2 mit Abhilfe, danach je 0, Lockfile und Bündel unverändert |
| 3 | `NODE_OPTIONS` und `NODE_ENV` des Aufrufers, `.env`-Dateien in `ui`, beide Web-Gates mit `-j4` | wirkungslos, 0 |
| 4 | Paket `evil` nur im Elternverzeichnis der Kopie, Import in `main.ts`, `make web-bundle` | beide Gates 0, Code im Bündel, `lizenzen.txt` nennt `evil` (W-2) |
| 5 | `pnpm-workspace.yaml` und `postcss.config.cjs` im Elternverzeichnis | eingechecktes Bündel rot, nach `make web-bundle` beide Gates 0 mit geändertem CSS (W-2). Ohne `pnpm-workspace.yaml` wirkungslos |
| 6 | Scheiternder Test als `App.test.ts`, `App.spec.ts`, `B.test.js`, dazu `test.only` | 2, 0, 0, 2 (W-3) |
| 7 | `document["write"]`, `contentDocument?.write`, `createRawSnippet`, `{style}`, gespreiztes `style`, `<style>` im Element, je mit neuem Bündel | je 0, Code im Bündel (W-4, W-9) |
| 8 | Bild ohne `alt`: allein, mit `warningFilter` in `vite.config.ts`, mit `svelte.config.js` in `ui`, mit derselben Datei oberhalb des Repos | 2, 0, 0, 2 (W-5) |
| 9 | `public/x.js` mit Syntaxfehler, eingebunden in `index.html` | 0 (W-6) |
| 10 | Quelle von `svelte` im Lockfile auf anderes Paket geändert, `overrides` ergänzt | je 0 (W-7) |
| 11 | Pin von Node um eine Stelle geändert, `make build` | 2, „Soll 26.15.0, Ist 26.15.1“ (W-8) |
| 12 | Bündel: Datei fehlt, zusätzliche Datei, Inhalt geändert, symbolischer Link, Verzeichnis fehlt. Quelle geändert, Datei eines Pakets geändert | je 2 |
| 13 | Installation: Vermerk fehlt, zusätzliches Paket, Verzeichnis ohne `package.json`, andere Fassung in `package.json`, Programm von Rolldown für die Plattform fehlt | je 2, kein Nachladen |
| 14 | Typfehler in `src`. `strict` abgeschaltet mit Typfehler. Name in `App.svelte` geändert, Test unverändert | je 2 |

Außer W-2 fand sich kein äußerer Einfluss auf das Bündel: Umgebungsvariablen, `.env`-Dateien und der Pfad der
Kopie ändern es nicht.

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `web.mk`, `repo.mk`, Inventar und Pin-Liste | Pins an einer Stelle, Prüfform passt zu SPEC-112, ohne Befund |
| `tools/harness` | Vergleich des Bündels ohne Umgehung gefunden. Befunde W-4, W-5, W-7, W-9 |
| `src/adapters/driving/web/ui` | Lockfile vollständig mit Registry und Prüfsumme. Befunde W-1, W-2, W-3, W-6 |
| `src/adapters/driving/web/dist` | Entspricht einem neuen Bau in zwei Verzeichnissen, Lizenz von Svelte enthalten, ohne Befund |
| Ausnahmen für `node_modules` in `go.mod`, `.a-check.yml`, `.d-check.yml`, `lint.sh` und Importtest | Gleicher Pfad an allen Stellen, keine Lockerung für eigenen Code, ohne Befund |
| `spec/specification.md`, `harness/`, `AGENTS.md` | SPEC-119 und Targets stimmen mit dem Ablauf überein. Lücken der Sensor-Seite in W-3 bis W-8 |
| `README.md`, `README.de.md` | Befund W-8 |

Nicht geprüft: Bau auf linux/arm64, `make gates` als Gesamtlauf, `make core-check` und `make full-check`, Verhalten im
Browser, Inhalt der fremden Pakete, `make web-lock` ohne vorhandenes Lockfile samt Mindestalter, eine `.npmrc` in `ui`
und die Installation eines untergeschobenen Pakets nach W-7. Die Erfüllung der DoD prüft der Verifier.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 1 |
| MEDIUM | 3 |
| LOW | 4 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Kommentar trägt keine der Kommentar-Klassen · Bau hängt von Dateien außerhalb des
Repos ab · Prüfung deckt weniger ab, als ihre Doku zusagt · Kommentar sagt mehr zu als der Code · Aussage widerspricht
Verhalten

Die Klasse „Prüfung deckt weniger ab, als ihre Doku zusagt“ entspricht der Beobachtung
`BEO-GES/pruefung-laesst-umwege-offen`.

## Verdikt

**Merge-blockierend:** ja, wegen W-1 bis W-4.

**Übergabe:** Die Findings gehen an den Implementer, die Klassen in die Closure-Notiz. `createRawSnippet` aus W-4 fehlt
auch in der angenommenen Entscheidung, die nach `AGENTS.md` §3.5 nicht überschrieben wird. Der Report ist ein Lauf-Beleg
und ersetzt keine Verifikation gegen die DoD.
