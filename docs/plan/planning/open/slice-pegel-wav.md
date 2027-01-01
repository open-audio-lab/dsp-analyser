# Slice slice-pegel-wav: WAV-Dateien messen

**Lifecycle:** Der Zustand dieses Slice ist das Verzeichnis, in dem diese
Datei liegt — eines von `open/`, `next/`, `in-progress/`, `done/`. Er
wechselt nur durch `git mv`, siehe
Baseline-Regelwerk `modul-05-planning-harness.md` §Lifecycle als State Machine.
Übernimmt ein anderer Slice den Gegenstand oder entfällt er, geht diese Datei
aus `open/` oder `next/` nach `done/` — §7 nennt in der Zeile `Gegenstand:`
Kennung oder Grund, die Liefer-Punkte der DoD bleiben leer
(§Ein Slice, dessen Gegenstand ein anderer übernimmt).

**Welle:** [wave-pegel-im-browser](../wave-pegel-im-browser.md)

**Bezug:** [`LH-FA-01`](../../../../spec/lastenheft.md#lh-fa-01--audiodateien-analysieren),
[`LH-FA-26`](../../../../spec/lastenheft.md#lh-fa-26--audio-dateiformate),
[`LH-FA-27`](../../../../spec/lastenheft.md#lh-fa-27--einheitlicher-audio-datenvertrag),
[`LH-QA-07`](../../../../spec/lastenheft.md#lh-qa-07--robustheit-und-speicherbedarf),
[ADR-0001](../../adr/0001-schichten-und-go-pakete.md), [ADR-0002](../../adr/0002-trennung-von-core-und-full.md)

**Berührte Spec-Stellen:** [`SPEC-012`](../../../../spec/specification.md#4-fehler-codes-und-logging-felder),
[`SPEC-026`](../../../../spec/specification.md#spec-026--betriebsgrenzen),
[`SPEC-039`](../../../../spec/specification.md#spec-039--schutz-und-freigabe-am-eingang),
[`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
[`SPEC-050`](../../../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl),
[`SPEC-089`](../../../../spec/specification.md#6-externe-verträge) · ARC-013 (Architektur §1 und §3)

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

**Ziel:** Eine lokale WAV-Datei ergibt dieselben Pegel wie ihre direkt übergebenen Samples.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- FLAC, MP3 und PCM RAW aus [`LH-FA-26`](../../../../spec/lastenheft.md#lh-fa-26--audio-dateiformate) — jedes braucht
  einen eigenen Decoder mit eigener Prüfung, geplant in `wave-dateiformate`.
- Dateianalyse über die Kommandozeile — geplant in `wave-auftrag-im-browser` zusammen mit dem Vergleich zwischen CLI
  und Browser.
- Umrechnung der Abtastrate — die Pegelmessung arbeitet mit der Rate der Datei.
- Dateien mit drei bis acht Kanälen —
  [`LH-FA-27`](../../../../spec/lastenheft.md#lh-fa-27--einheitlicher-audio-datenvertrag) führt sie als Soll. Der
  Leser lehnt sie mit [`SPEC-012`](../../../../spec/specification.md#4-fehler-codes-und-logging-felder) und der
  Kanalzahl ab.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [ ] Der Leser verarbeitet den Mindestumfang für WAV aus
  [`LH-FA-26`](../../../../spec/lastenheft.md#lh-fa-26--audio-dateiformate): PCM mit 16, 24 und 32 Bit sowie Float32,
  Mono und Stereo, auch mit dem Formatfeld WAVE Extensible nach
  [`SPEC-089`](../../../../spec/specification.md#6-externe-verträge), bei 8, 16, 44,1, 48, 96 und 192 kHz. Er besteht
  den Vertragstest des Ports, und die Referenzdatei ergibt die Werte aus
  [`SPEC-050`](../../../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl).
- [ ] Vor dem Lesen der Samples gelten die Grenzen für Größe, Kanäle und Rate aus
  [`SPEC-026`](../../../../spec/specification.md#spec-026--betriebsgrenzen) und
  [`LH-FA-27`](../../../../spec/lastenheft.md#lh-fa-27--einheitlicher-audio-datenvertrag). Keine Reservierung richtet
  sich ungeprüft nach Angaben des Headers.
- [ ] Eine leere Datei ergibt nur den Abschluss, Kontrollfall 01 zu
  [`LH-FA-01`](../../../../spec/lastenheft.md#lh-fa-01--audiodateien-analysieren) stimmt. Beschädigte, abgeschnittene
  und nicht unterstützte Dateien enden mit Format und Position, auch im Fuzz-Test ohne Absturz.

### Abnahme und Closure

- [ ] `make gates` grün.
- [ ] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [ ] Doku-Update: keine öffentliche Schnittstelle berührt.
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
| `src/adapters/driven` | neu | WAV-Leser (ARC-013) ohne Fremdmodul |
| `src/bootstrap/full` | update | Tests, die Leser und Dienst verbinden, und die Referenzdatei. Dateiformate gehören nach [`LH-RB-04`](../../../../spec/lastenheft.md#lh-rb-04--build-varianten) zu Full, Core bleibt nach [ADR-0002](../../adr/0002-trennung-von-core-und-full.md) unverändert. Im Programm bindet den Leser erst `slice-pegel-auftrag`, der ihn verwendet |
| `spec/specification.md` | update | Regeln zum WAV-Container in LH-FA-26.a |
| `repo.mk`, `harness/README.md` | update | Target für den Fuzz-Test, Werkzeug ohne Gate-Rolle |
| Testdateien | neu | [`LH-FA-01`](../../../../spec/lastenheft.md#lh-fa-01--audiodateien-analysieren) und [`LH-FA-26`](../../../../spec/lastenheft.md#lh-fa-26--audio-dateiformate): Referenzdatei, je Sampleformat und Rate ein Fall, leere und defekte Datei, veränderte Header |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-pegel-lesebetrieb` liegt in `done/`.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Alle Sampleformate zusammen passen nicht in eine
  Review-Sitzung. Dann werden 32 Bit und Float32 ein eigener Slice.
- `in-progress` → `open` (blockiert): Eine verbreitete WAV-Variante ist in
  [`LH-FA-26`](../../../../spec/lastenheft.md#lh-fa-26--audio-dateiformate) nicht eindeutig geregelt.

## 5. Closure-Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Closure- und Lerneintrag-Regeln — zwei beobachtbare Kriterien **und** ein
Lerneintrag; ohne ihn ist der Slice nur abgelegt.

Liefer-Punkte erfüllt, Sollwerte aus einer unabhängig erzeugten Datei, `make gates` auf `main` grün. Der Lerneintrag
steht in §7.

## 6. Risiken und offene Punkte

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Offene Risiken werden bei Closure aufgelöst — **jedes** Risiko bekommt genau
**einen** Ausgang, und kein Slice geht nach `done/`, während eines ohne Ausgang
dasteht.

- Ein manipulierter Header löst eine große Reservierung oder eine lange Schleife aus — **Ausgang:** offen bis zur
  Closure
- WAV-Varianten mit zusätzlichen Abschnitten werden zu Unrecht abgelehnt — **Ausgang:** offen bis zur Closure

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

**Vorgelagert — offene Beobachtungen sichten:** Register durchgegangen. `BEO-GES/arm64-nur-gebaut` (2×) gilt auch
hier. `BEO-GES/spezifikation-ergaenzung-widerspricht-bestand` (2×) gilt für die Regeln zum WAV-Container, sie sind vor
der Umsetzung gegen alle Stellen zu Dateiende, Formatfehlern und Grenzen gelesen.
`BEO-GES/pruefung-sperrt-zulaessigen-code` betrifft den Vertragstest, den hier die erste echte Quelle durchläuft.

**Modus:** alle berührten Sub-Areas GF.
