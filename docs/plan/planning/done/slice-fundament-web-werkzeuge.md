# Slice slice-fundament-web-werkzeuge: Svelte-Werkzeuge mit geprüftem Bündel

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [wave-fundament](../wave-fundament.md)

**Bezug:** [`LH-FA-156`](../../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse) (Start und
Zugang), [`LH-RB-02`](../../../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build),
[`LH-RB-03`](../../../../spec/lastenheft.md#lh-rb-03--lokale-verarbeitung),
[ADR-0004](../../adr/0004-pruefung-der-sollwerte.md), [ADR-0006](../../adr/0006-technik-der-web-oberflaeche.md),
[ADR-0008](../../adr/0008-pnpm-als-paketmanager.md)

**Berührte Spec-Stellen:** SPEC-112 (Spezifikation §7) · ARC-019 (Architektur §1)

**Verantwortlich:** Dietmar Burkard mit Claude, Zweig `main`

**Autor:** Dietmar Burkard (Entwurf mit Claude). **Datum:** 2026-12-31.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Ein Entwickler baut und prüft die Svelte-Oberfläche über `make`, und ein veraltetes Bündel färbt
`make gates` rot.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Ansicht „Sitzung öffnen“ und Einbettung in das Programm — übernimmt `slice-fundament-startseite`. Hier genügt
  eine Komponente mit dem Namen des Programms.
- Test im echten Browser — braucht nach [ADR-0006](../../adr/0006-technik-der-web-oberflaeche.md) eine eigene
  ADR.
- ESLint und Prettier — bringen viele weitere Pakete mit. Die Regeln aus
  [ADR-0006](../../adr/0006-technik-der-web-oberflaeche.md) prüfen `svelte-check` und eine Textsuche.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [x] Node und pnpm sind mit Prüfform `Anwesenheit` im Inventar und mit je einer Pin-Stelle in der Pin-Liste
  geführt, `make pin-check` wird bei anderer Version rot. Ein Target installiert genau die Pakete des Lockfiles,
  ein zweites erzeugt und aktualisiert das Lockfile. Beide führen keine Installationsskripte aus, nur sie
  brauchen Netz.
- [x] Typprüfung, Komponententests und die Textsuche nach den Ausschlüssen aus
  [ADR-0006](../../adr/0006-technik-der-web-oberflaeche.md) laufen in `make gates`. Je Prüfung wird eine
  Gegenprobe rot. Fehlt die Installation oder passt sie nicht zum Lockfile, endet der Lauf mit Diagnose statt
  mit einem Download.
- [x] Das gebaute Bündel liegt im Repo. Ein Gate baut neu und meldet jede Abweichung. Zwei Läufe in
  verschiedenen Verzeichnissen liefern dieselben Dateien.

### Abnahme und Closure

- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: `AGENTS.md` §3.1 zum Paketmanager, `harness/README.md` §Sensors, eine Seite unter
  `harness/sensors/` und die Werkzeugtabelle in `spec/specification.md` §7.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/`
  oder eine weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine
  Beobachtung angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [x] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier
  geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/adapters/driving/web/ui` | neu | Quellen, `package.json`, Lockfile und Konfiguration von pnpm, Vite, Svelte und TypeScript nach [ADR-0006](../../adr/0006-technik-der-web-oberflaeche.md) und [ADR-0008](../../adr/0008-pnpm-als-paketmanager.md) |
| Direkte Pakete in `package.json` | neu | `svelte` als Laufzeit und Compiler, `vite` und `@sveltejs/vite-plugin-svelte` für den Bau, `typescript`, `svelte-check` und `@sveltejs/ts-content-mapper` für die Typprüfung, `vitest` für Komponententests, `jsdom` für die nachgebildete Seite darin |
| `src/adapters/driving/web/dist` | neu | Gebautes Bündel |
| Pin-Stellen für Node und pnpm, Inventar und Pin-Liste | neu und update | Die Prüfform `exakt` ruft den Unterbefehl `version` auf, den Node nicht kennt. Mit `Anwesenheit` vergleicht `make pin-check` die Ausgabe von `--version` |
| `repo.mk` | update | Targets für Lockfile, Installation, Prüfungen, Bau und Abgleich |
| `.gitignore`, `go.mod`, `.a-check.yml` und `.d-check.yml` | neu und update | `node_modules` ausnehmen. Einzelne Pakete enthalten Go-Dateien, die `a-check` sonst als Paket ohne Schicht meldet |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-fundament-importregeln` liegt in `done/`.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Werkzeuge und Abgleich des Bündels passen nicht in
  eine Review-Sitzung. Dann entsteht der Abgleich als eigener Slice.
- `in-progress` → `open` (blockiert): Der Bau liefert auch mit gepinnten Paketen in zwei Läufen verschiedene
  Dateien. Dann ist die Ablage des Bündels in [ADR-0006](../../adr/0006-technik-der-web-oberflaeche.md) neu zu
  entscheiden.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Liefer-Punkte erfüllt, Gegenproben im Review-Report, `make gates` auf `main` grün. Der Lerneintrag steht in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Das Bündel kann sich zwischen amd64 und arm64 unterscheiden, weil Vite je Plattform eigene Programme mitbringt
  — **Ausgang:** weiter offen, `BEO-GES/arm64-nur-gebaut`
- Node stammt auf dem Entwicklungsrechner aus einem Paketmanager. Dessen Aktualisierung färbt die Gates rot, bis
  Pin oder Installation nachgezogen ist — **Ausgang:** weiter offen, `BEO-GES/paketmanager-hebt-werkzeug-an`

## 7. Closure-Notiz

Regeln dieser Sektion: Baseline-Regelwerk `modul-06-roadmap.md`
§Das Beobachtungs-Register (vorhandene `BEO-<KUERZEL>/<slug>` **zitieren** statt neu
formulieren — sonst zählt das Register zwei Namen getrennt) ·
`grundlagen-traceability.md` §Herkunfts-Anker für Steering-Loop-Regeln (das
Feld `liegt in` steht **nur**, wenn mit diesem Slice wirklich etwas verkörpert
wurde; Feld und Zielort auf **einer** Zeile, Sektionsangabe innerhalb der
Backticks). Ging der Gegenstand an einen anderen Slice oder entfiel er, trägt
diese Sektion die Zeile `Gegenstand:` mit Kennung oder Grund und jedes Risiko
aus §6 seinen Ausgang; die Liefer-Punkte der DoD bleiben leer
(`modul-05-planning-harness.md` §Ein Slice, dessen Gegenstand ein anderer
übernimmt).

- **Was hat funktioniert:** Zwei Bauten an verschiedenen Orten mit getrennten Installationen ergeben dasselbe Bündel.
  Die Prüfungen laufen ohne Netz.
- **Was ging anders als geplant:** Der Slice begann mit npm und TypeScript 6. Der Auftraggeber hat auf pnpm
  ([ADR-0008](../../adr/0008-pnpm-als-paketmanager.md)), TypeScript 7 und die neuesten Fassungen umgestellt. Der Bau
  konnte Dateien von außerhalb der Quellen aufnehmen, das sperren jetzt der Bau selbst und die Textsuche.
- **Steering-Loop-Eintrag:** Sensor geschärft: Eine Prüfung nennt das Erlaubte statt des Verbotenen. Verbotslisten
  für Einbindungen und Einstellungen von pnpm ließen mehrfach neue Wege offen, die Erlaubnislisten nicht. Der Eintrag
  ist gezählt, nicht verkörpert.
- **Beobachtungs-Register (`../observations/`):** `BEO-GES/pruefung-laesst-umwege-offen` hat den fünften Beleg und
  geht in die Closure der Welle. `BEO-GES/paketmanager-hebt-werkzeug-an` und `BEO-GES/arm64-nur-gebaut` haben den
  zweiten. Neu ist `BEO-GES/typpruefung-experimentell`.
- **Folge-Slices:** keine neuen. Die Einbettung liefert `slice-fundament-startseite`.
- **Risiken aus §6:** beide weiter offen im Register.
- **Grenze der Prüfung:** Die Erlaubnisliste für Einstellungen von pnpm entstand nach der Verifikation. Sie ist durch
  mitlaufende Tests und Gegenproben belegt, nicht durch ein weiteres Review.
- **Belege:** Reports `2026-12-31-slice-fundament-web-werkzeuge`, `-r2`, `-r3`, `-r4` und `-verifikation` unter
  `docs/reviews/`.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Vorgelagert — Sub-Area-Wahl prüfen:** `harness/conventions.md` führt genau eine Sub-Area, den Default für das
gesamte Repo. Dieser Slice legt keine weitere an.

**Vorgelagert — offene Beobachtungen sichten:** Register durchgegangen. Die Einträge
`BEO-GES/bootstrap-verwirft-repo-anpassungen` und `BEO-GES/paketmanager-hebt-werkzeug-an` betreffen jeden Slice,
der das Inventar oder die Pin-Liste ändert.

**Modus:** alle berührten Sub-Areas GF.
