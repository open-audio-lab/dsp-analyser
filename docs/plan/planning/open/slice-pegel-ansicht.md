# Slice slice-pegel-ansicht: Pegel über der Zeit im Browser

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [wave-pegel-im-browser](../wave-pegel-im-browser.md)

**Bezug:** [`LH-FA-04`](../../../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen),
[`LH-FA-156`](../../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
[ADR-0006](../../adr/0006-technik-der-web-oberflaeche.md), [ADR-0009](../../adr/0009-automatischer-browsertest.md)

**Berührte Spec-Stellen:**
[`SPEC-050`](../../../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl),
[`SPEC-067`](../../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
[`SPEC-068`](../../../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui) · ARC-019
(Architektur §1)

**Verantwortlich:** —

**Autor:** Dietmar Burkard (Entwurf mit Claude). **Datum:** 2026-12-31.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Der Nutzer wählt im Browser eine WAV-Datei, startet die Messung und sieht RMS und Spitzenwert über der Zeit.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Fortschrittsbalken, Abbruch und Exportmenü — geplant in `wave-auftrag-im-browser`, dort entstehen die Schnittstellen
  dafür.
- Zoom, Ausschnitt und weitere Spuren aus
  [`SPEC-068`](../../../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui) — brauchen
  mehr als eine Spur, um nützlich zu sein. Diese Ansicht zeigt die ganze Aufnahme.
- Modulsuche und Parameterformular — mit einem Modul gibt es nichts auszuwählen. Die Vorschau zeigt die wirksamen
  Vorgaben.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [ ] Dateiwahl, Vorschau der wirksamen Werte, Start und Ergebnis folgen
  [`SPEC-068`](../../../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui), soweit §1
  nichts ausnimmt. Ungültige Eingaben und abgelehnte Dateien nennen Grund und nächsten Schritt.
- [ ] Die Pegelspur zeigt je Kanal RMS und Peak mit Zeitachse und Einheit. Der Cursor nennt Zeit und Werte, auch per
  Tastatur. Stille erscheint als solche und nicht als Zahl in dBFS.
- [ ] Der Browsertest deckt Auswahl, Start, Ergebnis, Neuladen und eine defekte Datei in beiden Browsern und Breiten
  ab. Die Werte des Referenzauftrags stimmen mit
  [`SPEC-050`](../../../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl) überein.

### Abnahme und Closure

- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Doku-Update: `README.md`, `README.de.md`, `harness/README.md` §Safety and scope boundaries und Sensor-Seite des
  Browsertests.
- [ ] Closure-Notiz mit Steering-Loop-Lerneintrag.
- [ ] Beobachtungs-Register (`../observations/`) fortgeschrieben — neues Verzeichnis `BEO-<KUERZEL>/<slug>/` oder eine
  weitere Datei in dessen `evidence/`; **kein Zaehler wird gesetzt**, er folgt aus den Dateien. Keine Beobachtung
  angefallen ist ebenfalls eine Antwort und wird in §7 notiert.
- [ ] Jedes Risiko aus §6 trägt einen Ausgang (eingetreten / entfallen / weiter offen).
- [ ] Die drei Paarungen (Anker · Folge-Slice · Register) sind getragen — im Repo **ohne** Wellen-Betrieb hier
  geprüft, im Repo **mit** Wellen von der nächsten Welle-Closure (auch für Slices ohne Wellen-Zugehörigkeit).

## 3. Plan (vor Code)

Regeln dieser Sektion: Baseline-Regelwerk `grundlagen-bootstrap.md`
§Was ist eine Sub-Area? — diese Liste liefert die **Pfad-Kandidaten** für §8,
nicht die Antwort: Pfad-Berührung ist nicht hinreichend, und eine
Aussagen-Berührung steht hier gar nicht.

| Datei / Komponente | Änderungs-Art | Begründung |
|---|---|---|
| `src/adapters/driving/web/ui/src` | neu / update | Ansichten für Auswahl, Lauf und Ergebnis, Pegelspur als SVG oder Canvas nach [ADR-0006](../../adr/0006-technik-der-web-oberflaeche.md) |
| `src/adapters/driving/web/dist` | update | Neu gebautes Bündel |
| Komponententests | neu | Zuordnung von Frame zu Spalte, Stille, Lücke, Fehlertexte |
| Browsertest | update | Fälle zu [`LH-FA-156`](../../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse) und den Bedienproben aus [`SPEC-068`](../../../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui), soweit sie diese Ansicht betreffen |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-pegel-auftrag` liegt in `done/`.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Formular und Pegelspur passen nicht in eine Review-Sitzung.
  Dann wird die Pegelspur ein eigener Slice.
- `in-progress` → `open` (blockiert): Die Darstellung verlangt eine ausgelieferte Bibliothek. Dafür wäre nach
  [ADR-0006](../../adr/0006-technik-der-web-oberflaeche.md) zuerst eine ADR nötig.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Liefer-Punkte erfüllt, der Auftraggeber hat die Ansicht mit einer eigenen WAV-Datei gesehen, `make gates` auf `main`
grün. Der Lerneintrag steht in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Lange Aufnahmen liefern mehr Messungen, als die Ansicht flüssig zeichnet — **Ausgang:** offen bis zur Closure
- Die Kurve ist ohne Sehen nicht erfassbar, die Werte brauchen einen zweiten Weg — **Ausgang:** offen bis zur Closure
- Ohne Fortschrittsanzeige wirkt eine lange Messung wie ein Stillstand — **Ausgang:** offen bis zur Closure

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

Wird bei der Closure gefüllt.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Vorgelagert — Sub-Area-Wahl prüfen:** `harness/conventions.md` führt genau eine Sub-Area, den Default für das
gesamte Repo. Dieser Slice legt keine weitere an.

**Vorgelagert — offene Beobachtungen sichten:** Register durchgegangen. `BEO-GES/browserverhalten-von-hand` (1×): Der
Screenreader bleibt ungeprüft. `BEO-GES/typpruefung-experimentell` (1×) gilt für jede neue Svelte-Datei.

**Modus:** alle berührten Sub-Areas GF.
