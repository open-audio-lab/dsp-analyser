# ADR-0008: pnpm als Paketmanager der Web-Oberfläche

**Status:** Accepted

**Datum:** 2026-12-31

**Autor:** Dietmar Burkard (Entwurf mit Claude)

**Supersedes:** [ADR-0006](0006-technik-der-web-oberflaeche.md), nur den Absatz „Pakete“ und die Nennung von npm unter
„Konsequenzen“. Svelte, TypeScript, Vite, Ablage, Fremdcode, Inhalte und Content Security Policy gelten unverändert
weiter.

**Bezug:** [`LH-RB-02`](../../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build),
[`LH-FA-156`](../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
[ADR-0004](0004-pruefung-der-sollwerte.md), [ADR-0006](0006-technik-der-web-oberflaeche.md)

**Schärft:** [`LH-RB-02`](../../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build)

**Regeln:** Baseline-Regelwerk `modul-04-adrs.md` §Ziel-Form: ADR (MADR).

---

## Kontext

[ADR-0006](0006-technik-der-web-oberflaeche.md) legt npm als Paketmanager fest und verlangt feste Fassungen mit
Prüfsummen, keine Installationsskripte und kein Nachladen in den Gates. npm führt Installationsskripte ohne eigene
Angabe aus und macht auch Pakete erreichbar, die `package.json` nicht nennt. Beides fangen im Repo Aufrufparameter und
eigene Prüfungen ab.

pnpm liest dieselbe `package.json`. Es sperrt Installationsskripte und Quellen außerhalb der Registry von sich aus,
kennt ein Mindestalter für neue Fassungen und verlinkt nur die genannten Pakete. Seine Einstellungen liegen in einer
versionierten Datei. Homebrew, aus dem Go und Node auf dem Entwicklungsrechner stammen, führt pnpm als eigenes Paket.

## Entscheidung

Wir wählen **pnpm anstelle von npm**.

- **Werkzeug:** pnpm gehört wie Go und Node zu den Voraussetzungen des Hosts und ist nach
  [ADR-0004](0004-pruefung-der-sollwerte.md) gepinnt. Das Repo installiert es nicht. npm wird nicht verwendet und nicht
  gepinnt.
- **Pakete:** pnpm installiert genau die Fassungen aus `pnpm-lock.yaml` samt Prüfsummen. Das Lockfile ändert nur ein
  eigenes Make-Target, pnpm läuft nur über `make`. Die Gates laden nichts nach.
- **Einstellungen:** Sie stehen neben `package.json` in `pnpm-workspace.yaml`. Kein Paket darf ein Installationsskript
  ausführen. Eine Ausnahme nennt das Paket und den Grund.
- **Mindestalter:** Neue Fassungen gelten nach 14 Tagen. Direkte Pakete legt der Auftraggeber fest, sie und die von
  ihnen vorgeschriebenen Bausteine stehen bei Bedarf namentlich als Ausnahme in den Einstellungen.
- **Vor jedem Gate:** Installation und Lockfile werden verglichen. Eine Abweichung ist ein Befund.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — npm beibehalten | kommt mit Node, kein weiteres Werkzeug | Schutz hängt an Aufrufparametern und eigenen Prüfungen, nicht genannte Pakete sind erreichbar |
| B — Yarn | ebenfalls gleiche `package.json` | weiteres Werkzeug, hier ohne erkennbaren Vorteil gegenüber pnpm |
| C — Bun | sehr schnell | eigene Laufzeit neben Node, an der Vite und Vitest zusätzlich zu prüfen wären |
| D — Deno mit eigener Paketliste | kommt ohne `package.json` aus | andere Laufzeit, die Werkzeuge von Svelte sind auf Node ausgelegt |
| **E — pnpm** | strenge Vorgaben von sich aus, Einstellungen versioniert | weiteres Werkzeug mit eigenem Pin |

## Konsequenzen

- Positiv: Der Schutz vor Installationsskripten und fremden Quellen gilt ohne eigene Parameter.
- Positiv: Ein nicht genanntes Paket ist für die eigenen Quellen nicht erreichbar.
- Positiv: Ausnahmen vom Mindestalter stehen sichtbar in einer Datei.
- Negativ: `make gates` braucht neben Node auch pnpm, soweit es Installation und Lockfile vergleicht.
- Negativ: pnpm legt Pakete in einem gemeinsamen Speicher des Benutzers ab und verknüpft sie von dort. Eine Änderung
  an einer verknüpften Datei kann andere Projekte berühren.
- Negativ: Eine Aktualisierung von pnpm am Host färbt die Gates rot, bis Pin oder Installation nachgezogen ist.

## Fitness Function (falls maschinell prüfbar)

| Tooling | Regel | Make-Target |
|---|---|---|
| `pin-check` | Die Version von pnpm entspricht dem Pin. | `make pin-check` |
| Vergleich von Lockfile und Installation | Installiert ist genau der Stand aus `pnpm-lock.yaml`. | `make web-check`, `make web-bundle-check` |

## Re-Evaluierungs-Trigger

- pnpm führt Installationsskripte künftig ohne ausdrückliche Erlaubnis aus.
- Ein Werkzeug der Web-Oberfläche arbeitet mit der verlinkten Ablage von pnpm nicht zusammen.
- Ein zweites Paket mit eigener `package.json` kommt ins Repo.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-31 | Proposed | — |
| 2026-12-31 | Accepted | — |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
Spätere Korrekturen oder Schärfungen entstehen als neue ADR mit
`Supersedes` (Baseline-Regelwerk `modul-04-adrs.md`
§Hard Rule für Accepted-ADRs).
