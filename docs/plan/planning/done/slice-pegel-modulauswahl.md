# Slice slice-pegel-modulauswahl: Pegelmodul im Browser zeigen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [wave-pegel-im-browser](../wave-pegel-im-browser.md)

**Bezug:** [`LH-FA-03`](../../../../spec/lastenheft.md#lh-fa-03--analysemodule-auswählen-und-erweitern),
[`LH-FA-156`](../../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
[ADR-0001](../../adr/0001-schichten-und-go-pakete.md), [ADR-0006](../../adr/0006-technik-der-web-oberflaeche.md),
[ADR-0009](../../adr/0009-automatischer-browsertest.md)

**Berührte Spec-Stellen:** [`SPEC-001`](../../../../spec/specification.md#spec-001--modulprofil-und-auftrag),
[`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
[`SPEC-067`](../../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
[`SPEC-068`](../../../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui) · ARC-003 und
ARC-019 (Architektur §1)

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

**Ziel:** Nach dem Entsperren sieht der Nutzer das Pegelmodul mit seinen Vorgaben und den geltenden Grenzen, geliefert
vom Go-Programm.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Dateiwahl und Start — brauchen Upload, Auftrag und Abruf, übernimmt `slice-pegel-ansicht`. Bis dahin zeigt die
  Ansicht keine Bedienelemente ohne Wirkung.
- Planung eines Auftrags — übernimmt `slice-pegel-planung`.
- Modulsuche und Parameterformular — geplant in `wave-spektrum-im-browser`.
- Grenzen für Dateigröße und Ergebnisablage im Modulabruf — gelten erst, wenn ein Bauteil sie durchsetzt. Sie ergänzen
  `slice-pegel-upload` und `slice-pegel-ergebnisziel`. Hier stehen die Grenzen der Module.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [x] Der Driving Port „Profile abfragen“ folgt
  [`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering) und
  liefert die gebundenen Module mit Parametern, Einheiten, Vorgaben und Grenzen aus
  [`SPEC-001`](../../../../spec/specification.md#spec-001--modulprofil-und-auftrag) in fester Reihenfolge.
- [x] `GET /api/modules` folgt
  [`SPEC-067`](../../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156)
  einschließlich Profilversion und wirksamer Grenzen. Ohne gültige Sitzung endet der Abruf mit 401.
- [x] Die Ansicht „Einrichten“ zeigt Modul, Vorgaben und Grenzen nach
  [`SPEC-068`](../../../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui). Der
  Browsertest prüft sie in beiden Browsern und Breiten, dazu eine verlorene Sitzung und ein beendetes Programm.

### Abnahme und Closure

- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: `README.md`, `README.de.md` und `harness/README.md` §Safety and scope boundaries zum neuen Stand
  der Oberfläche, Sensor-Seite des Browsertests.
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
| `spec/specification.md` | update | Feldnamen der Antwort in [`SPEC-067`](../../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156), Anzeigenamen in [`SPEC-001`](../../../../spec/specification.md#spec-001--modulprofil-und-auftrag), weil die Ansicht sie zeigt |
| `src/hexagon/model/modul` | update | Anzeigenamen für Modul und Parameter, geprüft im Vertragstest |
| `src/hexagon/services/analyse/pegel` | update | Anzeigenamen des Pegelmoduls |
| `src/hexagon/ports/driving` | neu | Port für Profile |
| `src/hexagon/services/planung` | neu | Profilabfrage aus dem gebundenen Angebot (ARC-003) |
| `src/adapters/driving/web` | update | Route `GET /api/modules`, `Betreiben` erhält den Port über den Typ `Zugang` |
| `src/adapters/driving/web/ui/src` | neu / update | Ansicht „Einrichten“ |
| `src/adapters/driving/web/dist` | update | Neu gebautes Bündel |
| `src/bootstrap/full` | update | Bindet Modul und Dienst an den Webzugang |
| Browsertest | update | Fälle aus dem dritten Liefer-Punkt |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-pegel-modul` liegt in `done/`.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Port, Route und Ansicht passen nicht in eine Review-Sitzung.
  Dann wird die Route mit dem Port ein eigener Slice.
- `in-progress` → `open` (blockiert):
  [`SPEC-068`](../../../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui) verlangt für
  die Ansicht eine Angabe, die das Modulprofil nicht führt.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Liefer-Punkte erfüllt, der Auftraggeber hat die Ansicht gesehen, `make gates` auf `main` grün. Der Lerneintrag steht
in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Die Form der Profilantwort passt nur zum Pegelmodul und nicht zum nächsten Modul — **Ausgang:** weiter offen.
  Register: `BEO-GES/profil-ohne-ratenabhaengige-grenzen`
- Die Ansicht wirkt ohne Dateiwahl unfertig — **Ausgang:** entfallen, der Auftraggeber hat die Ansicht am 2027-01-01
  in dieser Form bestätigt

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

- **Was hat funktioniert:** Profil, Port, Route und Ansicht passten in eine Review-Sitzung. Der Browserfall liest die
  Angaben aus dem gebauten Programm und wird bei einer falschen Angabe in allen vier Kombinationen rot.
- **Was ging anders als geplant:** Anzeigenamen für Modul und Parameter fehlten im Profil und kamen mit Spezifikation
  und Vertragstest dazu. Wörter der Tabelle zerfielen bei 360 Pixeln, die Tabelle hat deshalb einen eigenen
  Scrollbereich.
- **Steering-Loop-Eintrag:** Regel geschärft: Ein Browserfall wartet auf die Wirkung der Handlung, nicht auf Text, der
  schon vorher auf der Seite steht. Der Eintrag ist gezählt, nicht verkörpert. Benannte Spec-Lücke: Das Profil führt
  kein Feld für Grenzen, die von der Abtastrate abhängen.
- **Beobachtungs-Register (`../observations/`):** Neu sind `BEO-GES/profil-ohne-ratenabhaengige-grenzen`,
  `BEO-GES/formatierung-ohne-gate` und `BEO-GES/rollbereich-ohne-namen`. Weitere Belege haben
  `BEO-GES/pruefung-sperrt-zulaessigen-code` (3×) und `BEO-GES/pruefung-laesst-umwege-offen` (10×). Der erste davon
  verlangt bei der Closure der Welle einen Ausgang.
- **Folge-Slices:** keine neuen. Die Grenzen für Datei und Ergebnisablage ergänzen `slice-pegel-upload` und
  `slice-pegel-ergebnisziel`.
- **Risiken aus §6:** eines weiter offen im Register, eines entfallen.
- **Nicht geprüft:** Ausführung auf arm64, Screenreader und ein unverändertes Firefox. Die Korrekturen zu N-1 bis N-3
  der Nachprüfung decken die Gates, ein weiteres Review gab es dazu nicht.
- **Belege:** Reports `2026-12-31-slice-pegel-modulauswahl`, `-verifikation`, `-r2` und `-verifikation-r2` unter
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

**Vorgelagert — offene Beobachtungen sichten:** Register durchgegangen. `BEO-GES/browserverhalten-von-hand` ist bis
auf den Screenreader verkörpert. Die übrigen Einträge betreffen diesen Slice nicht.

**Modus:** alle berührten Sub-Areas GF.
