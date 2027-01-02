# Slice slice-pegel-start-ohne-code: Web-Start ohne Startcode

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
[`LH-QA-13`](../../../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz)

**Berührte Spec-Stellen:**
[`SPEC-067`](../../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
[`SPEC-068`](../../../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui) · ARC-019
(Architektur §1)

**Verantwortlich:** Dietmar Burkard, Zweig `main`

**Autor:** Dietmar Burkard (Entwurf mit Claude). **Datum:** 2027-01-02.

---

## 1. Ziel und Abgrenzung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — Schnitt nach Lieferwert, nicht nach Schichten; jeder Slice
ist einzeln lieferbar. **§1 nennt Ziel und Abgrenzung** (Out-of-Scope-Disziplin
des Lastenhefts, auf den Slice-Plan angewandt); die vier Klassen des
Ausschlusses stehen in **eben diesem Abschnitt** des Baseline-Regelwerks,
zusammen mit der Begründungs-Pflicht je Punkt.

**Ziel:** Der Nutzer startet `dsp-analyser web --ohne-startcode` und arbeitet nach dem Öffnen der Adresse sofort.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Den Browser selbst öffnen — anderer Vorgang: Dafür muss das Programm wissen, welcher Browser gemeint ist.
- Ein fester Port — anderer Vorgang. Die Adresse wechselt weiter mit jedem Start.
- Zugriff von anderen Geräten — schließt das Lastenheft aus, das Programm bindet weiter nur an 127.0.0.1.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [x] Kommandozeile: `--ohne-startcode` startet ohne Code und auch ohne Terminal. Ein Hinweis nennt, wer damit Zugriff
  hat. Ohne die Option bleibt der Ablauf gleich. Andere, doppelte und falsch geschriebene Argumente enden mit
  Exitcode 2.
- [x] Zugang: Die Seite öffnet die Sitzung ohne Eingabe, auch in weiteren Tabs, die einander nicht aussperren. Fremde
  Herkunft und fremder Host bleiben ausgeschlossen
  ([`LH-QA-13`](../../../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz)).
- [x] Der Browsertest prüft den Start ohne Code in beiden Browsern und Breiten.

### Abnahme und Closure

- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: Lastenheft, Spezifikation, Architektur, `README.md`, `README.de.md` und Sensor-Seite des
  Browsertests.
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
| `spec/lastenheft.md`, `spec/specification.md`, `spec/architecture.md` | update | Option und ihre Grenze, freigegeben vom Auftraggeber am 2027-01-02 |
| `src/adapters/driving/cli`, `src/bootstrap/full` | update | Argument, Hinweis, Verdrahtung |
| `src/adapters/driving/web` | update | Auskunft über den Zugang, gemeinsames Token ohne Code |
| `src/adapters/driving/web/ui/src`, `dist` | update | Öffnen ohne Eingabe, neu gebautes Bündel |
| Go-, Komponenten- und Browsertests | update | Mit und ohne Code, Abwehr fremder Herkunft nach [`LH-FA-156`](../../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse) |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-pegel-ansicht` liegt in `done/`.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Die Option braucht mehr als eine
  Änderung am Zugang, etwa einen festen Port.
- `in-progress` → `open` (blockiert): Der Auftraggeber zieht die Änderung am Lastenheft zurück.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Liefer-Punkte erfüllt, Review und Verifikation ohne blockierenden Befund, `make gates` auf `main` grün. Der Lerneintrag
steht in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Ohne Code liest jeder Nutzer desselben Rechners Aufträge und Ergebnisse — **Ausgang:** entfallen als Risiko. Der
  Auftraggeber hat die Option so freigegeben, das Lastenheft nennt die Folge, und das Programm weist bei jedem Start
  darauf hin. Ohne die Option gilt weiter der Startcode.
- Die Prüfung auf fremde Herkunft trägt den Schutz vor fremden Webseiten dann allein — **Ausgang:** entfallen. Review
  und Verifikation versuchten den Zugriff mit fremder Webseite, fremdem Host, anderem Port und Einbettung in Chromium
  und Firefox, keiner gelang. Ein Go-Test hält die Abwehr.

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

- **Was hat funktioniert:** Ohne Code erhalten alle Tabs dasselbe Token. So blieb die Prüfung von Host, Herkunft und
  Token für beide Startarten gleich, und der Ablauf mit Code änderte sich nicht.
- **Was ging anders als geplant:** Ein Tab mit dem Token eines früheren Programmlaufs zeigte trotz der Option das
  Codeformular. Die Seite fragt jetzt nach einer Ablehnung einmal nach und öffnet eine neue Sitzung.
- **Steering-Loop-Eintrag:** Sensor ergänzt: `make browser-check` startet das Programm auch mit `--ohne-startcode`.
  Lehre: Holt sich eine Ansicht einen verlorenen Zustand selbst zurück, verdeckt das den Fehler, der ihn verlor. Ein
  Test vergleicht dann den Zustand selbst und nicht nur die Anzeige.
- **Beobachtungs-Register (`../observations/`):** Einen weiteren Beleg hat `BEO-GES/pruefung-laesst-umwege-offen` (20×,
  verkörpert). `BEO-GES/startnummer-ohne-tab` bleibt bei 1×, ein neuer Fall trat nicht auf.
- **Folge-Slices:** keine neuen. `slice-pegel-testdateien` war schon geplant.
- **Risiken aus §6:** beide entfallen, mit den dort genannten Gründen.
- **Bewusst offen:** Startet das Programm neu und erhält zufällig denselben Port, verschwinden gewählte Datei und alte
  Ergebnisse in einem offenen Tab ohne Hinweis. Scheitert nach einer Ablehnung auch die Nachfrage, rät die Seite zum
  Neustart, obwohl Neuladen genügen kann. Schließt das Terminal, endet das Programm auch unter `nohup`.
- **Nicht geprüft:** Zugriff durch einen zweiten Nutzer oder ein zweites Gerät, echter Neustart auf demselben Port,
  arm64, unverändertes Firefox.
- **Belege:** Reports `2027-01-02-slice-pegel-start-ohne-code`, `-verifikation` und `-r2` unter `docs/reviews/`.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Vorgelagert — Sub-Area-Wahl prüfen:** `harness/conventions.md` führt genau eine Sub-Area, den Default für das
gesamte Repo. Dieser Slice legt keine weitere an.

**Vorgelagert — offene Beobachtungen sichten:** Register durchgegangen. `BEO-GES/startnummer-ohne-tab`
(1×): Ohne Code arbeiten leichter mehrere Tabs nebeneinander, der beschriebene Fall wird häufiger.

**Modus:** alle berührten Sub-Areas GF.
