# Review-Report: slice-fundament-web-werkzeuge, vierter Lauf — 2026-12-31

**Review-Art:** Code — Prüfung der Umstellung auf pnpm und TypeScript 7 gegen Plan, Entscheidungen, harte Regeln und
Konventionen, dazu Proben an Installation, Lockfile und Typprüfung.

**Gegenstand:** `slice-fundament-web-werkzeuge`, Diff `d262eed..474aaee`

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

- Reports des ersten bis dritten Laufs zu `slice-fundament-web-werkzeuge`
- Plan `slice-fundament-web-werkzeuge`, Plan der Welle `wave-fundament`
- [ADR-0004](../plan/adr/0004-pruefung-der-sollwerte.md), [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md),
  [ADR-0008](../plan/adr/0008-pnpm-als-paketmanager.md)
- [LH-RB-02](../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build)
- SPEC-112, SPEC-119
- `AGENTS.md` (Hard Rules, besonders §3.1 und §3.7)
- Vorgaben des Auftraggebers, nicht geprüft: pnpm, TypeScript 7 und die Fassungen der direkten Pakete
- Maßstab aus dem Auftrag: Versehen abfangen, nicht absichtliche Verschleierung

---

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| Z-1 | LOW | Die Datei `~/.npmrc` des Benutzers gilt weiter: Eine Registry darin verwenden `make web-install` und `make web-lock`. Nur das Verzeichnis `~/.config/pnpm` bleibt ohne Wirkung. `web.sh`, `pnpm-workspace.yaml` und die Sensor-Seite sagen zu, dass Einstellungen des Benutzers nicht gelten. Ein Lockfile, das über einen Spiegel entsteht, wird als Befund gemeldet | `AGENTS.md` §3.7 | `tools/harness/web.sh` · „gelten nur die Einstellungen in pnpm-workspace.yaml“ | ja; Fälle 5 und 6 | Kommentar sagt mehr zu als der Code |
| Z-2 | LOW | Eine Änderung in `pnpm-workspace.yaml`, die ins Lockfile gehört, fällt den Gates nicht auf. Mit ergänzten `overrides` und altem Lockfile bleibt `make web-check` grün. Verglichen wird nur `package.json`, die Sensor-Seite nennt das nicht als Grenze | [ADR-0008](../plan/adr/0008-pnpm-als-paketmanager.md) (Vor jedem Gate) | `harness/sensors/web-check.md` · „Verglichen werden Lockfile und Fassungen“ | ja; Fall 7 | Prüfung deckt weniger ab, als ihre Doku zusagt |
| Z-3 | LOW | Die Bedingung zum Abschluss der Welle verlangt noch npm in der gepinnten Version. npm ist nicht mehr gepinnt, pnpm fehlt dort | [ADR-0008](../plan/adr/0008-pnpm-als-paketmanager.md) (Werkzeug) | `docs/plan/planning/wave-fundament.md:47` · „Go, Node und npm sind in der gepinnten Version“ | nein | Aussage widerspricht Verhalten |
| Z-4 | INFO | `make web-install` löscht `node_modules` vor dem Holen. Scheitert das Holen, fehlt danach jede Installation, bis ein Lauf mit Netz gelingt. Bricht pnpm dagegen wegen eines Installationsskripts ab, liegen die Pakete schon da und `make web-check` ist danach grün | Maintainability | `tools/harness/web.sh` · „pnpm ueberspringt eine Installation, die es fuer aktuell haelt“ | ja; Fälle 5 und 9 | Zwischenstand nach Abbruch |

## Typprüfung mit TypeScript 7

`svelte-check` meldet alle erprobten Fehlerarten: falsche Typen in `.ts`, `.js`, `vite.config.ts` und Tests, im Skript
und in der Vorlage einer Komponente, unbenutzte und unbekannte Namen, falsche, fehlende und überzählige Eigenschaften
einer Komponente, fehlende Komponentendateien. Auch die Warnungen von Svelte bleiben rot. Ohne `contentMappers` bricht
es ab, wie die Sensor-Seite sagt.

## Ausnahmen vom Mindestalter

Die nachgeschlagenen Ausnahmen sind heute nötig: Ihre Fassungen sind zwischen dem 17. und dem 30. Dezember 2026
veröffentlicht. `vitest` und `jsdom` sind älter als 14 Tage und stehen zu Recht nicht in der Liste. Ohne die Ausnahme
für `svelte` bricht `make web-install` ab. Die Muster für `@rolldown/binding-*` und `@typescript/typescript-*` sind
nicht einzeln nachgeschlagen.

## Erprobung

Kopie von `474aaee` außerhalb des Arbeitsbaums, linux/amd64, Node 26.15.1, pnpm 12.31.0. Die Web-Gates liefen ohne
Netz, außer in den Fällen 2 und 9.

| Nr. | Fall | Ergebnis |
|---|---|---|
| 1 | Unveränderter Stand: beide Web-Gates, `make arch-check`, `make docs-check-host` | je 0 |
| 2 | `make web-install` mit Netz, danach beide Web-Gates | je 0 |
| 3 | `make web-lock` mit und ohne vorhandenes Lockfile | je 0, Lockfile unverändert |
| 4 | Typprüfung: Fehler und Warnungen in sieben Läufen, dazu `tsconfig.json` ohne `contentMappers` | je 2 |
| 5 | `~/.npmrc` mit nicht erreichbarer Registry, `make web-install`. Dieselbe Registry nur unter `~/.config/pnpm`, `make web-lock` | Anfragen gehen an diese Registry, nach dem Abbruch fehlt `node_modules`. Ohne Wirkung, 0 |
| 6 | `~/.npmrc` mit lokalem Spiegel der Registry, `make web-lock` ohne Lockfile | 2, „die Quelle ist nicht die Registry“ |
| 7 | `overrides` in `pnpm-workspace.yaml` ergänzt. Fassung im Lockfile geändert. `package.json` geändert | 0 (Z-2), 2, 2 |
| 8 | Ausnahme für `svelte` entfernt, `make web-install` | 2, `MINIMUM_RELEASE_AGE_VIOLATION` |
| 9 | Paket mit Installationsskript ergänzt: `make web-lock`, `make web-install`, `make web-check` | 0, 2 mit `IGNORED_BUILDS`, 0 (Z-4) |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `tools/harness/web-installation.mjs` | Liest das vorliegende Lockfile richtig, eine andere Version des Formats wird rot. Gegenproben decken Quelle, Fassung, Name und fremde Pakete ab. Grenze Z-2 |
| `tools/harness/web.sh`, `web.mk` | Reihenfolge und Ausgänge stimmen. Befund Z-1, Hinweis Z-4 |
| Inventar und Pin-Liste | pnpm mit einer Pin-Stelle, npm entfernt, ohne Befund |
| `src/adapters/driving/web/ui` | Sperre für Installationsskripte und Mindestalter wirken. Zusage zu Einstellungen des Aufrufers siehe Z-1 |
| `src/adapters/driving/web/dist` | Entspricht einem neuen Bau, ohne Befund |
| `AGENTS.md` §3.1, `README.md`, `README.de.md`, Slice-Plan, ADR-Index | Passen zur Entscheidung, ohne Befund |
| `harness/sensors/web-check.md` | Befunde Z-1 und Z-2 |
| `docs/plan/planning/wave-fundament.md` | Befund Z-3 |
| Harte Regeln | Keine Suppression, keine gelockerte Schwelle, frühere Entscheidungen unverändert |

Nicht geprüft: linux/arm64, Verhalten im Browser, `make gates` als Gesamtlauf und die übrigen Go-Gates (kein Go-Code
geändert), eine `.npmrc` in `ui`, ein Lauf ohne installiertes pnpm oder Node, Inhalt der fremden Pakete. Die Erfüllung
der DoD prüft der Verifier.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 3 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Kommentar sagt mehr zu als der Code · Prüfung deckt weniger ab, als ihre Doku zusagt ·
Aussage widerspricht Verhalten · Zwischenstand nach Abbruch

## Verdikt

**Merge-blockierend:** nein.

**Übergabe:** Z-1 bis Z-3 gehen an den Implementer, Z-4 verlangt keine Aktion. Danach geht der Slice an den Verifier.
Der Report ist ein Lauf-Beleg und ersetzt keine Verifikation gegen die DoD.
