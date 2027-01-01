# Slice slice-pegel-planung: Messauftrag planen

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
[`LH-QA-05`](../../../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit),
[`LH-QA-13`](../../../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz),
[ADR-0001](../../adr/0001-schichten-und-go-pakete.md)

**Berührte Spec-Stellen:** [`SPEC-001`](../../../../spec/specification.md#spec-001--modulprofil-und-auftrag),
[`SPEC-011`](../../../../spec/specification.md#4-fehler-codes-und-logging-felder),
[`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
[`SPEC-067`](../../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156)
(Ressourcennachweis), [`SPEC-070`](../../../../spec/specification.md#3-defaults-und-konstanten) · ARC-003 (Architektur
§1 und §2)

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

**Ziel:** Ein Aufrufer erhält vor dem Start einen gebundenen Plan oder eine begründete Ablehnung.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Start und Lauf — übernimmt `slice-pegel-lauf`.
- Öffnen der Quelle — übernimmt `slice-pegel-lesebetrieb`. Hier nennt der Aufrufer das Quellprofil.
- Ressourcen, Projektdatei und Seeds — kein Modul dieser Welle verwendet sie.
- Auflösen von Abhängigkeiten zwischen Modulen — kein Modul dieser Welle hat welche. Die Planung lehnt ein solches
  Modul ab.
- Anzeige des Hinweises bei langen Aufnahmen — übernehmen `slice-pegel-abruf` und `slice-pegel-ansicht`.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [x] Der Driving Port „Auftrag planen“ folgt
  [`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering) und
  bindet Module, wirksame Vorgaben und Versionen. Unbekannte und doppelte Module und ungültige Parameter enden mit
  [`SPEC-011`](../../../../spec/specification.md#4-fehler-codes-und-logging-felder) vor dem Start.
- [x] Das Quellprofil mit Rate, Kanälen und Länge, falls bekannt, erhält die Planung vom Aufrufer. Einen Medienport
  verwendet sie nicht. Ein Profil außerhalb der Modulgrenzen lehnt sie ab.
- [x] Aus Länge, Fenster und Kanälen folgt die erwartete Zahl der Messungen. Passen sie nicht in den Platz der
  Ablage nach [`SPEC-070`](../../../../spec/specification.md#3-defaults-und-konstanten), den der Aufrufer nennt, trägt
  der Plan einen Hinweis mit der Länge, deren Ergebnisse hineinpassen. Bei unbekannter Länge greift die Grenze im
  Lauf.

### Abnahme und Closure

- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: Umgang mit langen Aufnahmen in der Spezifikation. Sonst keins, die Planung hat noch keinen Aufrufer
  außerhalb der Tests.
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
| `src/hexagon/model` | update | Auftrag, Quellprofil und Plan. Der Plan eines Moduls nennt die Zahl seiner Ausgaben je Länge, der Vertragstest für Module prüft sie |
| `src/hexagon/services/analyse/pegel` | update | Zahl der Messungen je Länge |
| `spec/specification.md` | update | Hinweis statt Ablehnung bei langen Aufnahmen |
| `src/hexagon/ports/driving` | update | Port für die Planung |
| `src/hexagon/services/planung` | update | Prüfung und Bindung (ARC-003) |
| Testdateien | neu | [`LH-FA-03`](../../../../spec/lastenheft.md#lh-fa-03--analysemodule-auswählen-und-erweitern): unbekanntes und doppeltes Modul, ungültige Parameter. [`SPEC-070`](../../../../spec/specification.md#3-defaults-und-konstanten): erwartete Messungen genau an und über der Grenze |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-pegel-ergebnisziel` liegt in `done/`. Der Umgang mit
langen Aufnahmen ist mit dem Auftraggeber entschieden (2027-01-01): Der Auftrag startet mit Hinweis und liefert ein
Teilergebnis bis zur Grenze.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Bindung und Ressourcennachweis passen nicht in eine
  Review-Sitzung. Dann wird der Ressourcennachweis ein eigener Slice.
- `in-progress` → `open` (blockiert):
  [`SPEC-001`](../../../../spec/specification.md#spec-001--modulprofil-und-auftrag) und
  [`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering)
  widersprechen sich beim Inhalt des Plans.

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

- Die erwartete Zahl der Messungen weicht vom Lauf ab, und ein geplanter Auftrag überschreitet die Grenze doch —
  **Ausgang:** entfallen. Beim Pegelmodul stimmen Plan und Lauf ohne Lücke genau überein, geprüft samt Ablage an der
  Grenze und einen Frame darüber. Mit Lücken greift die Grenze im Lauf
- Die Planung nimmt Verhalten späterer Module vorweg — **Ausgang:** weiter offen. Jedes Modul nennt einen Umfang, den
  der Vertragstest nur bei kurzen Läufen prüft. Register: `BEO-GES/umfang-langer-laeufe-ungeprueft`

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

- **Was hat funktioniert:** Die Planung braucht weder Medienport noch Ergebnisport. Der Aufrufer nennt Quellprofil und
  Platz, damit bleibt sie ohne Zustand und wiederholbar.
- **Was ging anders als geplant:** Der bestehende Stand zählt nicht gegen den neuen Auftrag, weil dieser ihn bei der
  Annahme ersetzt. Der Modulvertrag erhielt die Angabe `Umfang`, damit die Planung keine Fenster kennen muss.
- **Steering-Loop-Eintrag:** Regel geschärft: Eine Angabe, die für beliebige Längen gilt, braucht im Modul einen
  eigenen Test bei großer Länge, der Vertragstest allein genügt nicht. Der Eintrag ist gezählt, nicht verkörpert.
  Erweiterter Sensor: Vertragstest für Module in `make test`.
- **Beobachtungs-Register (`../observations/`):** Neu ist `BEO-GES/umfang-langer-laeufe-ungeprueft`. Einen weiteren
  Beleg hat `BEO-GES/pruefung-laesst-umwege-offen` (12×).
- **Folge-Slices:** keine neuen. `slice-pegel-auftrag` entfernt den ersetzten Stand vor dem neuen Lauf,
  `slice-pegel-abruf` und `slice-pegel-ansicht` nennen den Hinweis.
- **Risiken aus §6:** eines weiter offen im Register, eines entfallen.
- **Nicht geprüft:** Ausführung auf arm64, gleichzeitige Aufrufe der Planung und Aufnahmen mit Lücken. Die Korrekturen
  nach der Nachprüfung decken die Gates, ein weiteres Review gab es dazu nicht.
- **Belege:** Reports `2027-01-01-slice-pegel-planung`, `-verifikation` und `-r2` unter `docs/reviews/`.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Vorgelagert — Sub-Area-Wahl prüfen:** `harness/conventions.md` führt genau eine Sub-Area, den Default für das
gesamte Repo. Dieser Slice legt keine weitere an.

**Vorgelagert — offene Beobachtungen sichten:** Register durchgegangen. Die Erweiterung des Vertragstests
für Module fällt unter `BEO-GES/pruefung-laesst-umwege-offen` und `BEO-GES/pruefung-sperrt-zulaessigen-code`. Sie
besteht deshalb auch mit einem Modul, dessen Ausgaben vom Signal abhängen. `BEO-GES/zaehlung-unter-speicherbedarf`
bleibt unberührt, die Planung rechnet mit derselben Zählweise wie die Ablage.

**Modus:** alle berührten Sub-Areas GF.
