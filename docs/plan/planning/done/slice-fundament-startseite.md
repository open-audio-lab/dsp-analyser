# Slice slice-fundament-startseite: Startseite im Browser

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
Zugang), [`LH-QA-13`](../../../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz),
[`LH-RB-03`](../../../../spec/lastenheft.md#lh-rb-03--lokale-verarbeitung),
[ADR-0006](../../adr/0006-technik-der-web-oberflaeche.md)

**Berührte Spec-Stellen:**
[`SPEC-067`](../../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156)
· [`SPEC-068`](../../../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui) ·
ARC-019 (Architektur §1)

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

**Ziel:** Der Nutzer öffnet die ausgegebene Adresse im Browser und entsperrt die Oberfläche mit dem Startcode.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Ansicht „Einrichten“ mit Dateiwahl und Modulen — folgt in der nächsten Welle mit echten Modulen dahinter. Bis
  dahin sagt die Seite nach dem Entsperren, dass diese Fassung noch keine Analyse enthält.
- Übernahme des ganzen Prototyps — Ansichten kommen erst mit echten Daten. Der Prototyp gibt Aufbau und
  Bedienung vor.
- Automatischer Browsertest — braucht nach [ADR-0006](../../adr/0006-technik-der-web-oberflaeche.md) eine eigene
  ADR und ist Startbedingung der nächsten Welle.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [x] Die Ansicht „Sitzung öffnen“ folgt
  [`SPEC-068`](../../../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui):
  beschriftetes Feld, Einfügen und Absenden mit Enter, bei falschem Code Fokus und Korrekturmeldung. Nach dem
  Neuladen im selben Tab bleibt sie entsperrt, bei ungültigem Token nennt sie den Neustart.
- [x] Das gebaute Bündel ist nach [ADR-0006](../../adr/0006-technik-der-web-oberflaeche.md) eingebettet. Die
  Go-Tests der Fitness Function laufen in `make gates`, je Regel wird eine Gegenprobe rot. Der Schutz aus
  `slice-fundament-web-sitzung` gilt mit Test auch für die ausgelieferten Dateien. Fehlt eine Pflichtdatei,
  startet der Server nicht. Full lässt sich ohne Node bauen.
- [x] Ein Lauf in Chromium und Firefox mit gesperrtem externem Netz ist mit Schritten, Browserversionen und
  Ergebnis protokolliert, bei 1280 und 360 CSS-Pixeln Breite und nur mit der Tastatur.

### Abnahme und Closure

- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: `README.md` und `README.de.md` zum Start der Oberfläche, `harness/README.md` §Sensors zu den
  Prüfungen der eingebetteten Dateien.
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
| `src/adapters/driving/web/ui` | update | Ansicht „Sitzung öffnen“ als Svelte-Komponente mit Komponententests |
| `src/adapters/driving/web/dist` | update | Gebautes Bündel der Ansicht |
| `src/adapters/driving/web` | update | Einbettung, Inhaltstypen und Content Security Policy nach [ADR-0006](../../adr/0006-technik-der-web-oberflaeche.md) |
| Testdateien des Adapters | neu | Prüfungen aus [ADR-0006](../../adr/0006-technik-der-web-oberflaeche.md), Nachweis zu [`LH-QA-13`](../../../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz) |
| `spec/specification.md` | update | SPEC-067 und SPEC-117 nennen den Start ohne Pflichtressource, im Review ergänzt |
| Protokoll des Browserlaufs unter `docs/reviews/` | neu | Nachweis zu [`LH-FA-156`](../../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse), Start und Zugang |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-fundament-web-sitzung` und `slice-fundament-web-werkzeuge` liegen in
`done/`.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Seite und Prüfungen passen nicht in eine
  Review-Sitzung.
- `in-progress` → `open` (blockiert): Eine Vorgabe aus [ADR-0006](../../adr/0006-technik-der-web-oberflaeche.md)
  verträgt sich nicht mit einem der beiden Browser. Dann ist zuerst über eine Folge-ADR zu entscheiden.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Liefer-Punkte erfüllt, Browserlauf protokolliert, `make gates` auf `main` grün. Der Lerneintrag steht in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Komponententests laufen in einer nachgebildeten Seite. Das Verhalten im echten Browser ist nur von Hand
  geprüft, bis der automatische Browsertest entschieden ist —
  **Ausgang:** weiter offen, `BEO-GES/browserverhalten-von-hand`
- Ein Verstoß gegen die Content Security Policy kann in einem Browser sichtbar sein und im anderen nur in der
  Konsole stehen. Der Browserlauf muss die Konsole auf Meldungen prüfen — **Ausgang:** entfallen,
  der Lauf liest die Konsole beider Browser, und eine Gegenprobe zeigt, dass er Verstöße erkennt
- Chromium liegt auf dem Entwicklungsrechner als Snap vor und kann in seinem Zugriff eingeschränkt sein —
  **Ausgang:** entfallen, der Lauf verwendet die Dateien des Snaps ohne dessen Startprogramm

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

- **Was hat funktioniert:** Die Ansicht läuft in Chromium und Firefox ohne Meldung der Content Security Policy. Der
  Lauf ist als Skript wiederholbar, die Verifikation kam unabhängig zum selben Ergebnis.
- **Was ging anders als geplant:** Das Review verlangte eine Frist für ausbleibende Antworten und eine Angabe in
  SPEC-067 und SPEC-117, wie der Start ohne Pflichtressource endet. Das Verhalten nach dem Entsperren bekam einen
  eigenen Zustand „laden“.
- **Steering-Loop-Eintrag:** Regel geschärft: Ein Test prüft die Zusage am Einstieg, den das Programm verwendet, nicht
  an der Hilfsfunktion dahinter. Der Eintrag ist gezählt, nicht verkörpert.
- **Beobachtungs-Register (`../observations/`):** `BEO-GES/pruefung-laesst-umwege-offen` hat den sechsten Beleg und
  geht in die Closure der Welle. Neu sind `BEO-GES/browserverhalten-von-hand` und
  `BEO-GES/probe-trifft-echten-bestand`.
- **Folge-Slices:** keine neuen. Der automatische Browsertest braucht nach
  [ADR-0006](../../adr/0006-technik-der-web-oberflaeche.md) eine eigene ADR vor der nächsten Welle.
- **Risiken aus §6:** eines weiter offen im Register, zwei entfallen.
- **Grenze der Prüfung:** Nach der Verifikation änderten sich noch ein Meldungstext und drei Doku-Stellen. Gates und
  Browserlauf sind danach wiederholt, ein Review dazu gibt es nicht.
- **Belege:** Reports `2026-12-31-slice-fundament-startseite`, `-r2`, `-browserlauf` und `-verifikation` unter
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
