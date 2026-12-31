# Slice slice-pegel-browsertest: Browsertest als Gate

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [wave-pegel-im-browser](../wave-pegel-im-browser.md)

**Bezug:** [`LH-FA-156`](../../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
[`LH-QA-13`](../../../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz),
[`LH-RB-02`](../../../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build),
[`LH-RB-03`](../../../../spec/lastenheft.md#lh-rb-03--lokale-verarbeitung),
[ADR-0004](../../adr/0004-pruefung-der-sollwerte.md), [ADR-0008](../../adr/0008-pnpm-als-paketmanager.md),
[ADR-0009](../../adr/0009-automatischer-browsertest.md)

**Berührte Spec-Stellen:**
[`SPEC-067`](../../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
[`SPEC-068`](../../../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui) (Bedienproben) ·
Werkzeugtabelle in Spezifikation §7

**Verantwortlich:** Dietmar Burkard, Zweig `main`

**Autor:** Dietmar Burkard (Entwurf mit Claude). **Datum:** 2026-12-31.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Jede Änderung der Oberfläche wird in Chromium und Firefox ohne externes Netz automatisch geprüft.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Ansichten mit Datei und Pegel — entstehen in `slice-pegel-ansicht`, der ihre Fälle ergänzt.
- Lauf mit unverändertem Firefox — gehört nach [ADR-0009](../../adr/0009-automatischer-browsertest.md) zur Abnahme
  nach [`LH-QA-75`](../../../../spec/lastenheft.md#lh-qa-75--gleichwertigkeit-und-isolation-der-lokalen-web-gui),
  nicht zum Gate.
- Prüfung mit einem Screenreader — braucht einen Menschen und bleibt außerhalb des Gates.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [x] Ein Make-Target holt die Browser zur gepinnten Playwright-Version und entpackt nur Archive mit dem SHA-256-Wert
  aus dem Repo.
- [x] Der Browsertest läuft in `make gates` und prüft die vorhandene Startseite nach der Entscheidung in
  [ADR-0009](../../adr/0009-automatischer-browsertest.md): Full-Programm, eigener Netzraum, zwei Browser, Breiten 1280
  und 360, Tastatur, Rollen, Fokus und Meldungen.
- [x] Je Zusage ist ein Verstoß und ein Umweg rot gesehen, darunter fehlender Browser, falsche Version, falsche
  Prüfsumme, offenes Netz, unerwartete Meldung und ein übersprungener Test.

### Abnahme und Closure

- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: `harness/README.md` §Sensors, eine Seite unter `harness/sensors/`, `AGENTS.md` §3.1,
  Werkzeugtabelle in der Spezifikation, beide READMEs.
- [x] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [x] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine
  weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung
  angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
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
| `src/adapters/driving/web/ui` | update | Paket `@playwright/test`, für die Typprüfung der Tests `@types/node`, Lockfile, Konfiguration und Testdateien. Ein zweites `package.json` entsteht nicht, siehe Re-Evaluierungs-Trigger in [ADR-0008](../../adr/0008-pnpm-als-paketmanager.md) |
| `tools/harness` | neu / update | Holen mit Prüfsumme, Lauf im Netzraum. Die Textsuche der Web-Quellen erhält für die Testdateien eine eigene Liste erlaubter Node-Module |
| `vite.config.ts` und `tsconfig.json` der Oberfläche | update | Eigenes Verzeichnis und Suchmuster je Testläufer, damit Vitest die Browsertests nicht mitnimmt. Die Typprüfung erfasst beide |
| `web.mk`, `Makefile` oder `repo.mk` | update | Pins der Browser, Targets, Aufnahme in `make gates` |
| `tools/harness/environment-inventory.txt` | update | `script`, `unshare` und `ip` als Voraussetzungen nach [ADR-0004](../../adr/0004-pruefung-der-sollwerte.md) |
| Testdateien der Startseite | neu | Fälle zu [`LH-FA-156`](../../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse): Zugang mit falschem, richtigem und verbrauchtem Code, Neuladen, Programmende |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): [ADR-0009](../../adr/0009-automatischer-browsertest.md) ist `Accepted`. Kein
anderer Slice liegt in `in-progress/`.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Holen und Testlauf passen nicht in eine Review-Sitzung. Dann
  wird das Holen der Browser ein eigener Slice.
- `in-progress` → `open` (blockiert): Ein Netzraum ohne Administratorrechte ist auf dem Entwicklungsrechner nicht mehr
  möglich.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Liefer-Punkte erfüllt, Verstöße und Umwege im Review-Report, `make gates` auf `main` grün. Der Lerneintrag steht in
§7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Der Lauf verlängert `make gates` um etwa 20 s und braucht rund 1,5 GB Arbeitsspeicher — **Ausgang:** entfallen,
  der Lauf dauert rund 20 s bei höchstens 1,3 GB, weil nur zwei Fälle zugleich laufen
- Ein Test besteht nur manchmal, weil er auf eine Zeit statt auf einen Zustand wartet — **Ausgang:** entfallen,
  gewartet wird auf Zustände. Das zu frühe Programmende ist behoben, 48 von 48 Läufen bestanden
- Die gesonderte Liste für Testdateien öffnet in der Textsuche einen Umweg für ausgelieferte Quellen —
  **Ausgang:** entfallen, Suche und Bau lehnen den Browsertest im Bündel ab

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

- **Was hat funktioniert:** Das Vorgehen aus der Probe zur ADR trug ohne Umbau. Alle Gegenproben liefen in Kopien über
  `make`, das Repo blieb unberührt.
- **Was ging anders als geplant:** Vier gleichzeitige Fälle überschritten 1,5 GB, jetzt laufen zwei. Die Typprüfung der
  Tests brauchte zusätzlich `@types/node`. Review und Verifikation fanden vier Lücken, die grün geblieben waren:
  weiterlaufende Browser nach einem Abbruch, Testquelltext im Bündel, übersehene Meldungen und eine Breite, die nur mit
  sich selbst verglichen wurde.
- **Steering-Loop-Eintrag:** Regel geschärft: Soll und Ist einer Prüfung stammen aus verschiedenen Quellen. Der Eintrag
  ist gezählt, nicht verkörpert. Neuer Sensor: `make browser-check`.
- **Beobachtungs-Register (`../observations/`):** `BEO-GES/browserverhalten-von-hand` ist bis auf den Screenreader
  verkörpert. `BEO-GES/pruefung-laesst-umwege-offen` hat den siebten Beleg, den ersten nach der Regel in `AGENTS.md`
  §3.8, die Closure der Welle prüft deren Wirkung. Neu ist `BEO-GES/guard-uebersieht-praefixe`.
- **Folge-Slices:** keine neuen. `slice-pegel-ansicht` und `slice-pegel-kurve` ergänzen die Fallliste.
- **Risiken aus §6:** drei entfallen.
- **Grenze der Prüfung:** Nach der Nachprüfung sind deren kleine Reste N-1 bis N-4 und N-6 behoben, ein Review dazu gibt
  es nicht. N-5 ist angenommen: Ein Abbruch von `make browser-fetch` mit SIGTERM wirkt erst, wenn `curl` endet.
- **Belege:** Reports `2026-12-31-slice-pegel-browsertest`, `-verifikation` und `-nachpruefung` unter `docs/reviews/`.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Vorgelagert — Sub-Area-Wahl prüfen:** `harness/conventions.md` führt genau eine Sub-Area, den Default für das
gesamte Repo. Dieser Slice legt keine weitere an.

**Vorgelagert — offene Beobachtungen sichten:** Register durchgegangen. `BEO-GES/browserverhalten-von-hand` (1×) löst
dieser Slice für die Browser, der Screenreader bleibt offen. `BEO-GES/probe-trifft-echten-bestand` (1×) gilt für die
Gegenproben, `BEO-GES/bootstrap-verwirft-repo-anpassungen` (2×) für das Inventar.

**Modus:** alle berührten Sub-Areas GF.
