# Review-Report: slice-fundament-web-werkzeuge, zweiter Lauf — 2026-12-31

**Review-Art:** Code — Nachprüfung der Befunde W-1 bis W-9 und Prüfung der Behebung gegen Plan, Entscheidungen, harte
Regeln und Konventionen, dazu Proben an der neuen Sperre im Bau.

**Gegenstand:** `slice-fundament-web-werkzeuge`, Diff `590e75a..0e9a034`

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

- Report des ersten Laufs zu `slice-fundament-web-werkzeuge`
- Plan `slice-fundament-web-werkzeuge`
- [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md), [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md)
- [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
  [LH-RB-02](../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build)
- SPEC-112, SPEC-119
- `AGENTS.md` (Hard Rules)
- Quelltext der Laufzeit von Svelte 5.64.0 zum Setzen von Stilen

---

## Stand der Befunde aus dem ersten Lauf

| ID | Stand | Beleg |
|---|---|---|
| W-1 | behoben | Der Kommentar nennt den Zustand und die Kopplung an `embed` |
| W-2 | teilweise | Importe, CSS aus Skripten, Bilder und PostCSS von außerhalb sind abgedeckt (Fälle 2 bis 4). Zwei Wege bleiben, siehe X-1 |
| W-3 | behoben | Fall 6. Es gilt die Vorgabe von Vitest, die Sensor-Seite nennt die Namensform |
| W-4 | behoben | Fall 6. `createRawSnippet` ist über Suche und Sensor-Seite ausgeschlossen |
| W-5 | behoben | Fall 6. Weitere Lockerungen in `vite.config.ts` und `tsconfig.json` nennt die Sensor-Seite als Grenze |
| W-6 | behoben | Fall 6. `public` wird nicht mehr ausgeliefert |
| W-7 | behoben | Fall 6. Adresse aus Name und Fassung, `overrides` ist ein Befund |
| W-8 | behoben | Beide Übersichten nennen fehlende und abweichende Versionen getrennt |
| W-9 | teilweise | `{style}` wird gemeldet, gespreizte Attribute sind als Grenze genannt. Zu Begründung und Stilblock siehe X-3 und X-4 |

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| X-1 | MEDIUM | Der Bau nimmt weiter Inhalte von außerhalb auf. In CSS-Modulen laden `composes: … from` und `@value … from` eine fremde Datei ohne `@import`, ihr Inhalt steht im Bündel. Ein Plugin, das `vite.config.ts` aus einem `node_modules` weiter oben importiert, verändert das Bündel ebenfalls. In allen Fällen sind beide Gates nach `make web-bundle` grün. Der Kommentar sagt zu, dass `web-suche.mjs` nachgeladenes CSS ausschließt, die Sensor-Seite nennt keinen der Wege | [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) (Pakete), [LH-RB-02](../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build), `AGENTS.md` §3.7 | `src/adapters/driving/web/ui/vite.config.ts` · „erscheint hier nicht, web-suche.mjs schließt es aus“ | ja; Fall 5 | Bau hängt von Dateien außerhalb des Repos ab |
| X-2 | MEDIUM | Die Sperre `nurEigeneDateien` hat keine Gegenprobe. Wird sie wirkungslos, bleiben beide Gates grün, etwa wenn eine neue Fassung von Vite Module oder `originalFileNames` anders meldet. Die Sensor-Seite sagt das Rot fest zu | SPEC-119, Plan §2 („Je Prüfung wird eine Gegenprobe rot“) | `harness/sensors/web-check.md` · „Rot ist auch ein Bau, dessen“ | ja; Fall 7 | Fehlender Negativtest bei neuem Vertrag |
| X-3 | LOW | Die Begründung zu `{style}` trifft nicht zu: Die Laufzeit setzt den Wert über `element.style.cssText`, das sperrt die Content Security Policy nicht. Die Suche meldet außerdem `title={style}` und `let { style } = $props()` als Stilattribut, die Sensor-Seite spricht nur vom Attribut | `AGENTS.md` §3.7 | `harness/sensors/web-check.md` · „`{style}` als Attribut und ein Stilblock“ | ja; Fall 8 | Aussage widerspricht Verhalten |
| X-4 | LOW | Ein Stilblock innerhalb eines Elements bleibt ohne Befund, wenn er am Zeilenanfang steht. Er landet als Text in der Vorlage, und die Content Security Policy sperrt ihn erst im Browser. Die Sensor-Seite nennt ihn ohne Einschränkung ausgeschlossen | [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) (Inhalte) | `tools/harness/web-suche.mjs` · „['Stilblock in einem Element',“ | ja; Fall 8 | Prüfung deckt weniger ab, als ihre Doku zusagt |

## Erprobung

Kopie von `0e9a034` außerhalb des Arbeitsbaums, linux/amd64, Node 26.15.1, ohne Netz. „Oberhalb“ meint das
Elternverzeichnis der Kopie. Bei den Fällen 2, 3 und 5 lief vorher `make web-bundle`.

| Nr. | Fall | Ergebnis |
|---|---|---|
| 1 | Unveränderter Stand: `make web-check`, `make web-bundle-check`, `make arch-check`, `make docs-check-host` | je 0 |
| 2 | Paket oberhalb, als Import und als CSS aus einem Skript. Import einer Datei neben `ui` | Bau bricht ab |
| 3 | Fremdes Bild über `url()` und über `new URL()`, auch bei gleichem Inhalt wie eine eigene Datei | Bau bricht ab |
| 4 | `pnpm-workspace.yaml` und PostCSS-Konfiguration oberhalb | wirkungslos, 0 |
| 5 | `composes … from` und `@value … from` auf CSS neben `ui`, Plugin aus einem Paket oberhalb in `vite.config.ts` | je 0, Inhalt im Bündel (X-1) |
| 6 | Scheiternde Tests in `App.spec.ts` und `B.test.js`, drei Wege aus W-4, `warningFilter`, `svelte.config.js`, Archiv eines anderen Pakets, `overrides`, Bild ohne `alt` | je 2. `public/x.js` fehlt im Bündel |
| 7 | Sperre im Plugin wirkungslos gemacht | beide Gates 0 (X-2) |
| 8 | Stilblock im Element am Zeilenanfang. `let { style } = $props()` mit `title={style}` | 0 (X-4). 2 mit zwei Meldungen „Stilattribut“ (X-3) |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driving/web/ui` | Sperre greift für Module und Bilder. Befund X-1 |
| `src/adapters/driving/web/dist` | Unverändert und gleich einem neuen Bau, ohne Befund |
| `tools/harness` | Archivadresse passt für alle Einträge des Lockfiles, ohne Befund. Suche: X-3, X-4 |
| `harness/sensors/web-check.md` | Befunde X-1 bis X-4, übrige Aussagen stimmen mit dem Verhalten überein |
| `README.md`, `README.de.md` | Beide Sprachen gleich, ohne Befund. Der Fall „Node fehlt“ ist nur am Quelltext von `make pin-check` und `make environment-check` geprüft |
| `docs/reviews/` | Report des ersten Laufs abgelegt, ohne Befund |
| Harte Regeln | Keine Suppression, keine gelockerte Schwelle, angenommene Entscheidung unverändert |

Nicht geprüft: linux/arm64, Verhalten im Browser, `make gates` als Gesamtlauf, `make build`, `make test`, `make lint`,
`make core-check` und `make full-check` (kein Go-Code geändert), `make web-lock` und `make web-install` nach der
Änderung, CSS-Präprozessoren und ein Lauf ohne installiertes Node. Die Erfüllung der DoD prüft der Verifier.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 2 |
| LOW | 2 |
| INFO | 0 |

**Finding-Klassen dieses Laufs:** Bau hängt von Dateien außerhalb des Repos ab · Fehlender Negativtest bei neuem
Vertrag · Aussage widerspricht Verhalten · Prüfung deckt weniger ab, als ihre Doku zusagt

## Verdikt

**Merge-blockierend:** ja, wegen X-1 und X-2.

**Übergabe:** Die Findings gehen an den Implementer, die Klassen in die Closure-Notiz. Der Report ist ein Lauf-Beleg und
ersetzt keine Verifikation gegen die DoD.
