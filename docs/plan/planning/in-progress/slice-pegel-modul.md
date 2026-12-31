# Slice slice-pegel-modul: Pegelmodul mit Vertragstest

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
[`LH-FA-04`](../../../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen),
[`LH-QA-05`](../../../../spec/lastenheft.md#lh-qa-05--reproduzierbarkeit),
[`LH-QA-06`](../../../../spec/lastenheft.md#lh-qa-06--wartbarkeit),
[ADR-0001](../../adr/0001-schichten-und-go-pakete.md), [ADR-0003](../../adr/0003-wiederholbare-berechnung.md),
[ADR-0005](../../adr/0005-solid-nahes-lint-profil.md)

**Berührte Spec-Stellen:** [`SPEC-001`](../../../../spec/specification.md#spec-001--modulprofil-und-auftrag),
[`SPEC-033`](../../../../spec/specification.md#spec-033--blockübergaben-und-modulbindung),
[`SPEC-050`](../../../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl) (Fenster und
Sollwerte) · ARC-006 und ARC-007 (Architektur §1 und §2)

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

**Ziel:** Das Modul `level` misst RMS- und Spitzenpegel je Kanal und Fenster mit den Sollwerten des Referenzauftrags.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Profilabfrage, Planung und Lauf — übernehmen `slice-pegel-modulauswahl`, `slice-pegel-planung` und
  `slice-pegel-lauf`. Hier ruft der Vertragstest das Modul direkt auf.
- Frequenzspektrum aus [`LH-FA-04`](../../../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen) — ein
  eigenes Modul, geplant in `wave-spektrum-im-browser`.
- Zählmodul aus [`SPEC-059`](../../../../spec/specification.md#spec-059--deterministische-wiederholung-und-modultests)
  — belegt die Erweiterbarkeit zusammen mit dem zweiten Modul, dem Spektrum, in `wave-spektrum-im-browser`.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [x] Das Modul liefert die Sollwerte aus
  [`SPEC-050`](../../../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl). Bei Stille
  ist der lineare Pegel null, und der Wert in dBFS fehlt mit Grund. Sinusreferenzen liegen in der Toleranz aus
  [`LH-FA-04`](../../../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen).
- [x] Die Aufteilungen 63, 961 und 1 sowie 1025 einzelne Frames ergeben dieselben Fenster und Werte. Eine Lücke trennt
  die Historie.
- [x] Ein wiederverwendbarer Vertragstest prüft ein Modul gegen Profil und Operationen aus
  [`SPEC-033`](../../../../spec/specification.md#spec-033--blockübergaben-und-modulbindung). Ein absichtlich
  fehlerhaftes Modul je Operation wird gemeldet.

### Abnahme und Closure

- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: `harness/README.md` §Safety and scope boundaries, weil der Produktcode dann eine Messung enthält.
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
| `src/hexagon/services/operatoren` | neu | Effektivwert und Spitzenwert in float64 (ARC-006) |
| `src/hexagon/services/analyse` | neu | Modul `level` mit Profil, Fenstern und Zustand je Lauf (ARC-007) |
| `src/hexagon/model` | update | Modulprofil, Messwert mit Einheit, Status und Grund, Modulvertrag. Der Vertragstest liegt nach [ADR-0005](../../adr/0005-solid-nahes-lint-profil.md) in einem Paket darunter |
| `.golangci.yml` | update | Eintrag für den Modulvertrag, wie [ADR-0005](../../adr/0005-solid-nahes-lint-profil.md) ihn vorsieht. Das Paket des Vertragstests hält die Schwellen ein und braucht keine Ausnahme |
| `spec/specification.md` | update | Fenster an Lücke und Abbruch in [`SPEC-050`](../../../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl), Vorgaben und Grenzen der Fenster in SPEC-121. Beides war offen |
| Testdateien | neu | [`LH-FA-04`](../../../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen): Sinus, Stille, nicht endliche Werte. [`SPEC-050`](../../../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl): Sollwerte unabhängig aus den Integercodes berechnet |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-pegel-audioblock` liegt in `done/`.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Modul und Vertragstest passen nicht in eine Review-Sitzung.
  Dann wird der Vertragstest ein eigener Slice.
- `in-progress` → `open` (blockiert): [ADR-0003](../../adr/0003-wiederholbare-berechnung.md) wird abgelehnt oder
  geändert, bevor das Modul fertig ist.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Liefer-Punkte erfüllt, über [ADR-0003](../../adr/0003-wiederholbare-berechnung.md) ist entschieden und der Status
eingetragen, `make gates` auf `main` grün. Der Lerneintrag steht in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Ergebnisse auf arm64 sind nur gebaut, nicht gerechnet — **Ausgang:** weiter offen. Register:
  `BEO-GES/arm64-nur-gebaut`, mit diesem Slice zum dritten Mal belegt
- Der Vertragstest passt nur zum Pegelmodul und nicht zum nächsten Modul — **Ausgang:** entfallen, er nimmt auch einen
  Zähler, ein signalabhängiges Modul und ein Modul ohne Fund an. Was er nicht kennt, steht unter „GRENZE“ im Paket.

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

- **Was hat funktioniert:** Der Rechenweg des Moduls hielt allen unabhängigen Nachrechnungen stand, auch mit
  pseudozufälligen Blöcken, Lücken und Fenstern. Ein zweites Modul als Prüfling zeigte früh, was der Vertrag verlangt.
- **Was ging anders als geplant:** Der Vertragstest brauchte drei Runden. Die erste Fassung ließ Verstöße durch und
  lehnte zugleich zulässige Module ab. Offene Fragen zu Fenstern an Lücke und Abbruch und zu den Grenzen der Länge
  verlangten Ergänzungen der Spezifikation.
- **Steering-Loop-Eintrag:** Regel geschärft: Ein Vertragstest verwendet keine Angabe des Prüflings als Maß, ohne sie
  selbst zu prüfen, und besteht neben Verstößen auch zulässige Module anderer Bauart. Der Eintrag ist gezählt, nicht
  verkörpert. Neuer Sensor: Vertragstest für Analysemodule in `make test`.
- **Beobachtungs-Register (`../observations/`):** Neu ist `BEO-GES/arbeitsdatei-eingecheckt`. Weitere Belege haben
  `BEO-GES/arm64-nur-gebaut` (3×), `BEO-GES/pruefung-sperrt-zulaessigen-code` (2×) und
  `BEO-GES/pruefung-laesst-umwege-offen` (9×). Der erste davon verlangt bei der Closure der Welle einen Ausgang.
- **Folge-Slices:** keine neuen.
- **Risiken aus §6:** eines weiter offen im Register, eines entfallen.
- **Offene fachliche Frage:** Liegen Lücken dichter als eine Fensterlänge, entsteht keine Messung und kein Hinweis auf
  die nicht ausgewerteten Frames. Das entspricht der Spezifikation, über einen Hinweis entscheidet der Auftraggeber.
- **Belege:** Reports `2026-12-31-slice-pegel-modul`, `-verifikation`, `-r2`, `-verifikation-r2` und `-r3` unter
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

**Vorgelagert — offene Beobachtungen sichten:** Register durchgegangen. `BEO-GES/arm64-nur-gebaut` (2×) trifft den
ersten Rechencode. Ein dritter Beleg verlangt bei der Closure der Welle einen Ausgang.

**Modus:** alle berührten Sub-Areas GF.
