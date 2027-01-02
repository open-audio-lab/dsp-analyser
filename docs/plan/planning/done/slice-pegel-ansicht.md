# Slice slice-pegel-ansicht: Datei im Browser messen und Werte lesen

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

**Ziel:** Der Nutzer wählt im Browser eine WAV-Datei, startet die Messung und liest RMS und Spitzenwert je Fenster in
einer Tabelle.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Kurve mit Zeitachse und Cursor — übernimmt `slice-pegel-kurve`.
- Ereignisstrom, Abbruch und Exportmenü — geplant in `wave-auftrag-im-browser`, dort entstehen die Schnittstellen
  dafür.
- Modulsuche und Parameterformular — geplant in `wave-spektrum-im-browser`. Mit einem Modul gibt es nichts zu suchen,
  die Vorschau zeigt seine wirksamen Vorgaben.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [x] Einrichten: Die Ansicht aus `slice-pegel-modulauswahl` erhält Dateiwahl und Dateiwechsel, Dateiangaben oder
  „Noch ungeprüft“ und Start. Vor dem Versand zeigt sie die Grenzen für Datei und Ergebnisablage aus dem
  Modulabruf. Eine abgelehnte Datei nennt Grund und nächsten Schritt.
- [x] Verlauf: Schrittnavigation, Phase, Fortschritt in Prozent aus dem abgefragten Status, Hinweis bei einer
  Aufnahme, deren Ergebnisse nicht ganz in die Ablage passen, Verbindungsverlust mit
  „Erneut verbinden“, Neuladen ohne zweiten Start, fehlgeschlagener Lauf mit Teilstand und „Neue Analyse“ folgen
  [`SPEC-068`](../../../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui).
- [x] Ergebnis: Eine Tabelle nennt Zeit, Kanal, Wert, Einheit und Status und ist per Tastatur bedienbar. Der
  Browsertest prüft die Referenzdatei mit den Werten aus
  [`SPEC-050`](../../../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl), Stille,
  eine leere und eine defekte Datei und Neuladen in beiden Browsern und Breiten.

### Abnahme und Closure

- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: `README.md`, `README.de.md`, `harness/README.md` §Safety and scope boundaries und Sensor-Seite des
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
| `src/adapters/driving/web/ui/src` | neu / update | Ansichten Einrichten, Analyse und Ergebnisse |
| `src/adapters/driving/web/dist` | update | Neu gebautes Bündel |
| Komponententests | neu | Zustände der Ansicht, Stille, Fehlertexte |
| Browsertest | update | Fälle zu [`LH-FA-156`](../../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse) und den Bedienproben aus [`SPEC-068`](../../../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui), soweit sie diese Ansichten betreffen |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-pegel-abruf` liegt in `done/`.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Die drei Ansichten passen nicht in eine Review-Sitzung. Dann
  wird das Verhalten bei Verbindungsverlust ein eigener Slice.
- `in-progress` → `open` (blockiert):
  [`SPEC-068`](../../../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui) verlangt für
  einen genannten Punkt eine Schnittstelle, die erst die Folgewelle liefert.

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

- Lange Aufnahmen liefern mehr Zeilen, als die Tabelle flüssig zeigt — **Ausgang:** entfallen. Die Tabelle zeigt je
  Seite 50 Messungen. Mit 84.376 Messungen auf 1688 Seiten dauerte ein Seitenwechsel in der Verifikation unter 0,1 s.
- Bei unbekannter Länge wirkt eine lange Messung wie ein Stillstand — **Ausgang:** entfallen. Statt eines Balkens steht
  dort die gemessene Zeit, sie wächst mit jeder Abfrage. Ein Komponententest prüft das, das gebaute Programm nicht.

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

- **Was hat funktioniert:** Die Prüfung am echten Programm bestätigte alle drei Liefer-Punkte: 48 selbst nachgerechnete
  Werte, 15 und 25 Minuten Stereo, Neuladen während Messung und Übertragung. Der Auftraggeber hat die Ansicht am
  2027-01-02 mit einer eigenen WAV-Datei gesehen und bestätigt.
- **Was ging anders als geplant:** Nach dem Duplizieren eines Tabs standen Werte einer Datei unter dem Namen einer
  anderen. Die Ansicht behandelte die Antwort 200 wie 202. Jetzt gilt 200 als Ablehnung. Drei Review-Runden waren nötig,
  weil die Korrektur selbst eine widersprüchliche Meldung brachte. Der Browsertest läuft mit drei statt zwei Browsern
  zugleich, damit er in seiner Frist bleibt.
- **Steering-Loop-Eintrag:** Neuer Sensor: `make browser-check` misst eine Datei vom Dateidialog bis zur Tabelle, auch
  mit zwei Tabs. Lehre: Eine Ansicht, die Werte einer Datei zuordnet, prüft jede Antwort darauf, ob sie zum eigenen
  Start gehört. Ein Erfolg nach Statuscode genügt dafür nicht.
- **Beobachtungs-Register (`../observations/`):** Neu ist `BEO-GES/startnummer-ohne-tab` (1×). Weitere Belege haben
  `BEO-GES/pruefung-laesst-umwege-offen` (19×, verkörpert) und `BEO-GES/rollbereich-ohne-namen` (2×).
- **Folge-Slices:** keine neuen.
- **Risiken aus §6:** beide entfallen, mit den dort genannten Gründen.
- **Bewusst offen:** „Einstellungen prüfen“ aus
  [`SPEC-068`](../../../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui) fehlt, weil es
  noch keine Parameterwahl gibt. Es gehört zum Parameterformular der Folgewelle. Bei 360 Pixeln sind Zeit und Wert einer
  Zeile nicht zugleich sichtbar. Der Abbruchgrund bei voller Ablage nennt rohe Bytezahlen.
- **Nicht geprüft:** Screenreader, unverändertes Firefox, arm64, Arbeitsspeicher des Browsers bei großen Ergebnissen.
  Unbekannte Länge, voller Datenträger und stockende Übertragung prüfen nur Komponententests, nicht das gebaute
  Programm.
- **Belege:** Reports `2027-01-02-slice-pegel-ansicht`, `-verifikation`, `-r2` und `-r3` unter `docs/reviews/`.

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
