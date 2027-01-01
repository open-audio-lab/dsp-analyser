# Slice slice-pegel-abruf: Status und Ergebnis abrufen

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
[`LH-RB-03`](../../../../spec/lastenheft.md#lh-rb-03--lokale-verarbeitung),
[ADR-0001](../../adr/0001-schichten-und-go-pakete.md), [ADR-0002](../../adr/0002-trennung-von-core-und-full.md)

**Berührte Spec-Stellen:** [`SPEC-012`](../../../../spec/specification.md#4-fehler-codes-und-logging-felder),
[`SPEC-014`](../../../../spec/specification.md#4-fehler-codes-und-logging-felder),
[`SPEC-050`](../../../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl),
[`SPEC-067`](../../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
[`SPEC-070`](../../../../spec/specification.md#3-defaults-und-konstanten) · ARC-019 (Architektur §1)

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

**Ziel:** Eine angemeldete Browsersitzung verfolgt ihren Auftrag und holt das Ergebnis ab.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Ereignisstrom unter `/events`, Abbruch unter `/cancel` und Export unter `/export` — geplant in
  `wave-auftrag-im-browser`. Bis dahin fragt die Ansicht den Status ab.
- Annahme der Datei — liefert `slice-pegel-auftrag`.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [x] `GET /api/jobs/{id}` und `GET /api/jobs/{id}/result` folgen
  [`SPEC-067`](../../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156).
  Der Referenzauftrag liefert die Werte aus
  [`SPEC-050`](../../../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl), auch nach
  dem Neuladen.
- [x] Nach der Annahme stimmen: unbekannter oder ersetzter Auftrag (404), laufender Auftrag (409), Teilstand (200),
  erreichte Ablagegrenze ([`SPEC-014`](../../../../spec/specification.md#4-fehler-codes-und-logging-felder)) und
  Decoderfehler ([`SPEC-012`](../../../../spec/specification.md#4-fehler-codes-und-logging-felder)) im Status.
- [x] Der Status nennt Phase, übernommene und erwartete Frames, den Hinweis des Plans bei langen Aufnahmen,
  Modulversionen und die Programmversion. Sie stammt aus den Angaben, die Go beim Bau in das Programm schreibt.

### Abnahme und Closure

- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: Spezifikation nur bei geklärten Lücken.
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
| `src/adapters/driving/web` | update | Routen für Status und Ergebnis, Zuordnung der Fehler |
| `src/bootstrap/full` | update | Programmversion aus dem Bau an den Webzugang |
| Testdateien | neu | [`LH-FA-156`](../../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse): Referenzauftrag, Neuladen, jede genannte Fehlerzeile. [`LH-QA-13`](../../../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz): keine Nutzdaten in Ausgaben |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-pegel-auftrag` liegt in `done/`.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Status und Ergebnis passen nicht in eine Review-Sitzung.
  Dann wird das Ergebnis ein eigener Slice.
- `in-progress` → `open` (blockiert): Eine Lücke in
  [`SPEC-067`](../../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156)
  verlangt eine Entscheidung des Auftraggebers.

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

- Ein großes Ergebnis wird als eine Antwort im Speicher aufgebaut — **Ausgang:** entfallen. Der Server sendet die
  Datensätze fortlaufend über einen kleinen Puffer. Ein Abruf, der nicht gelesen wird, endet mit der Annahme des
  nächsten Auftrags. `TestStockenderAbruf` prüft beides.
- Der Bau ohne Angaben aus dem Repo liefert keine aussagekräftige Programmversion — **Ausgang:** entfallen.
  `make full-check` trägt den Commit ein und prüft ihn. Ein Bau ohne Repo nennt `(devel)`, das legt die Spezifikation
  so fest.
- Während ein Auftrag den vorigen ersetzt, nennt `last_job` für kurze Zeit einen Lauf, dessen Ergebnis schon entfernt
  ist. Ein Abruf erhält dann 404 — **Ausgang:** entfallen. Die Spezifikation legt das Verhalten fest, die Ansicht liest
  den Auftragsstand dann erneut.
- Der Platz bleibt nach dem Ende der Messung belegt, bis die Datei gelöscht ist. Ein Start unmittelbar nach dem
  gemeldeten Endzustand erhält dann 409 — **Ausgang:** entfallen. Der Status meldet das Ende erst, wenn der Platz frei
  ist. `TestEndeNachFreigabe` prüft die Reihenfolge, 400 Starts unmittelbar nach dem Ende ergaben kein 409.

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

- **Was hat funktioniert:** Status und Ergebnis lesen denselben bestätigten Stand unter einem Schloss. Review und
  Verifikation fanden daran keinen Fehler: rund 660.000 Datensätze entsprachen dem Schema, und bei Läufen, die einander
  ersetzten, gab es weder ein Datenrennen noch eine fallende Statusnummer.
- **Was ging anders als geplant:** Ein Abruf, den die Gegenseite nicht las, hielt sein ersetztes Ergebnis ohne Frist im
  Speicher. Im Versuch des Reviewers wuchs das Programm auf 633 MB. Jetzt beendet das Ersetzen solche Abrufe. Das
  Programm aus `make full-check` nannte nur `(devel)`, weil der Bau den Quellstand abschaltete. Der Test hatte ihn für
  sich selbst eingeschaltet und merkte es deshalb nicht.
- **Steering-Loop-Eintrag:** Spec-Lücken benannt und geschlossen: Felder des Status, Form des Ergebnisabrufs, Zeitpunkt
  des gemeldeten Endes und Abbruch laufender Abrufe in
  [`SPEC-067`](../../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156).
  Neuer Sensor: `make full-check` prüft den Commit im Programm. Lehre: Ein Test, der das Programm anders baut als
  `make`, prüft ein anderes Programm. Und was ein Abruf festhält, braucht ein Ende, das nicht von der Gegenseite
  abhängt.
- **Beobachtungs-Register (`../observations/`):** Weitere Belege haben `BEO-GES/pruefung-laesst-umwege-offen`
  (18×, verkörpert) und `BEO-GES/formatierung-ohne-gate` (4×, Entscheidung bei der Closure der Welle).
- **Folge-Slices:** keine neuen.
- **Risiken aus §6:** alle vier entfallen, mit den dort genannten Gründen.
- **Nicht geprüft:** Ausführung auf arm64, echte Browser beim Abruf und beim Abbruch eines Abrufs, Bau in einem
  Arbeitsbaum von `git worktree`, Ausfall der Ergebnisablage im Lauf. Abbruch, unbekannte Länge und Modulfehler prüfen
  nur Tests des Webadapters, nicht das gebaute Programm. Nach der Nachprüfung kamen `TestVerbindungNachAbruf` und die
  Beschreibung der Commit-Prüfung hinzu. Beides hat kein unabhängiger Agent mehr gelesen, der Test wurde in zwei
  Gegenproben rot.
- **Belege:** Reports `2027-01-01-slice-pegel-abruf`, `-verifikation` und `-r2` unter `docs/reviews/`.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Vorgelagert — Sub-Area-Wahl prüfen:** `harness/conventions.md` führt genau eine Sub-Area, den Default für das
gesamte Repo. Dieser Slice legt keine weitere an.

**Vorgelagert — offene Beobachtungen sichten:** Register durchgegangen. `BEO-GES/geschlossene-ausgabe-meldet-erfolg`
(2×) betrifft Ausgaben des Programms. Dieser Slice fügt keine hinzu.

**Modus:** alle berührten Sub-Areas GF.
