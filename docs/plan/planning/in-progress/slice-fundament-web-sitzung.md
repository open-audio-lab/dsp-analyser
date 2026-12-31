# Slice slice-fundament-web-sitzung: Geschützter lokaler Web-Server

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
[`LH-RB-04`](../../../../spec/lastenheft.md#lh-rb-04--build-varianten),
[ADR-0002](../../adr/0002-trennung-von-core-und-full.md)

**Berührte Spec-Stellen:**
[`SPEC-067`](../../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156)
· [`SPEC-022`](../../../../spec/specification.md#spec-022--bibliothek-und-cli) · ARC-019 (Architektur §1)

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

**Ziel:** Der Full-Befehl `dsp-analyser web` startet einen Server auf dem eigenen Rechner, der nur mit Startcode
und Sitzung Auskunft gibt.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Die Seite — übernimmt `slice-fundament-startseite` zusammen mit den Prüfungen der ausgelieferten Dateien aus
  [ADR-0006](../../adr/0006-technik-der-web-oberflaeche.md). Bis dahin liefert der Server keine Seite aus.
- `GET /api/modules` und Aufträge — brauchen Ports und Dienste und folgen in der nächsten Welle.
- Ereignisstrom, Abbruch und Export — setzen einen laufenden Auftrag voraus.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [x] `dsp-analyser web` entsteht in Full, bindet nur 127.0.0.1 und gibt nach dem Binden die Adresse aus. Core
  kennt den Befehl nicht. Den Startcode schreibt er nur auf Standardfehler und nur an ein interaktives Terminal.
  Ist Standardfehler kein Terminal, endet der Befehl mit Diagnose und Exitcode 2, bevor er einen Port bindet.
  Ein Bindefehler nennt die Ursache und endet mit Fehler. Strg+C beendet Listener und Sitzung.
- [x] Codeaustausch nach
  [`SPEC-067`](../../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156):
  falscher und wiederholter Code 401, eine bestehende Sitzung bleibt dabei gültig. Von zwei gleichzeitigen
  Versuchen gelingt genau einer, `POST /session` ohne Origin oder mit fremdem Origin 403.
- [x] Schutz aller Routen nach
  [`SPEC-067`](../../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156):
  fremder Host oder falscher Port 403, auch außerhalb von `/api`. Fehlendes oder altes Token 401, fremder Origin
  mit gültigem Token 403. `GET /api/jobs` liefert mit Token den leeren Stand. Antworten tragen
  `Cache-Control: no-store` und keine CORS-Freigabe. Code und Token fehlen in URL und Logs.

### Abnahme und Closure

- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: `README.md` und `README.de.md` zum Befehl mit dem Hinweis, dass die Seite noch fehlt. In
  SPEC-067 der Status 403 bei fehlendem Origin, der Ausgabestrom des Startcodes und das Ende ohne Terminal mit
  Exitcode 2.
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
| `src/adapters/driving/web` | neu | HTTP-Adapter und Sitzung (ARC-019) |
| `src/bootstrap/full` samt `cmd/dsp-analyser` | neu | Verdrahtung und Startprogramm von Full nach [ADR-0002](../../adr/0002-trennung-von-core-und-full.md), ergänzt den Befehl `web` |
| Testdateien des Adapters | neu | Jeder Fall der Liefer-Punkte 2 und 3 nach [`SPEC-067`](../../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) zu [`LH-FA-156`](../../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse) |
| `repo.mk` | update | Bau und Tests von Full |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-fundament-core` liegt in `done/`.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Codeaustausch und Schutz der Routen passen nicht in
  eine Review-Sitzung.
- `in-progress` → `open` (blockiert): Eine Regel aus
  [`SPEC-067`](../../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156)
  lässt sich mit der Standardbibliothek nicht umsetzen. Ein Fremdmodul braucht zuerst eine ADR.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Liefer-Punkte erfüllt, Fälle als Tests verlinkt, `make gates` auf `main` grün. Der Lerneintrag steht in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Ohne Seite lässt sich der Zugang nur mit Tests und einem HTTP-Werkzeug zeigen —
  **Ausgang:** eingetreten, die Bedienung im Browser liefert `slice-fundament-startseite`
- Die Erkennung eines interaktiven Terminals kann ohne Fremdmodul je Zielplattform verschieden ausfallen —
  **Ausgang:** weiter offen, `BEO-GES/arm64-nur-gebaut`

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

- **Was hat funktioniert:** Die Standardbibliothek genügt für Zugang, Sitzung und Terminalerkennung. Kein Review und
  keine Verifikation fand einen Weg an Host-, Origin- oder Sitzungsprüfung vorbei.
- **Was ging anders als geplant:** Halb gesendete Anfragen konnten den Server blockieren. Die erste Abhilfe mit
  Vollduplex ließ Reste defekter Anfragen als neue Anfrage gelten. Jetzt schließt der Server die Verbindung nach jeder
  Anfrage mit Inhalt. Für Fehler beim Binden kam SPEC-117 dazu, für den Bau von Full das Target `make full-check`.
- **Steering-Loop-Eintrag:** Sensor geschärft: Zu jeder Schutzzusage gehört eine Gegenprobe, die genau diese Zusage
  entfernt. Vier Zusagen waren sonst ohne Test geblieben. Der Eintrag ist gezählt, nicht verkörpert.
- **Beobachtungs-Register (`../observations/`):** `BEO-GES/pruefung-laesst-umwege-offen` hat den vierten Beleg und
  geht in die Closure der Welle, `BEO-GES/geschlossene-ausgabe-meldet-erfolg` den zweiten. Neu sind
  `BEO-GES/arm64-nur-gebaut` und `BEO-GES/lesefrist-zu-kurz-fuer-upload`.
- **Folge-Slices:** keine neuen. Die Seite liefert `slice-fundament-startseite`.
- **Risiken aus §6:** eines eingetreten, eines weiter offen im Register.
- **Grenze der Tests:** Das Schloss beim Codeaustausch und der Entzug eines vergebenen Tokens am Ende sind durch
  Review und Gegenprobe belegt, nicht durch einen dauerhaften Test.
- **Belege:** Reports `2026-12-31-slice-fundament-web-sitzung`, `-r2`, `-r3`, `-verifikation` und `-verifikation-r2`
  unter `docs/reviews/`.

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
