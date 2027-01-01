# Slice slice-pegel-lauf: Messauftrag ausführen und abrufen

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
[ADR-0001](../../adr/0001-schichten-und-go-pakete.md), [ADR-0002](../../adr/0002-trennung-von-core-und-full.md),
[ADR-0003](../../adr/0003-wiederholbare-berechnung.md)

**Berührte Spec-Stellen:** [`SPEC-001`](../../../../spec/specification.md#spec-001--modulprofil-und-auftrag),
[`SPEC-033`](../../../../spec/specification.md#spec-033--blockübergaben-und-modulbindung),
[`SPEC-037`](../../../../spec/specification.md#spec-037--pcm-freigabe-und-modulzustände),
[`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering),
[`SPEC-050`](../../../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl),
[`SPEC-052`](../../../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port),
[`SPEC-059`](../../../../spec/specification.md#spec-059--deterministische-wiederholung-und-modultests) · ARC-003,
ARC-004, ARC-005 und ARC-011 (Architektur §1 und §2)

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

**Ziel:** Ein Aufrufer startet eine geplante Pegelmessung, übergibt Samples, beobachtet den Lauf und liest das
bestätigte Ergebnis.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Profile und Planung — liefern `slice-pegel-modulauswahl` und `slice-pegel-planung`.
- Reset eines Laufs — jeder neue Auftrag dieser Welle legt einen neuen Lauf an. Der Reset entsteht mit dem ersten
  Aufrufer, der ihn braucht.
- Öffentliche Go-Bibliothek — die Ports verwenden Tests und Verdrahtung. Eine zugesagte Schnittstelle nach
  [`SPEC-022`](../../../../spec/specification.md#spec-022--bibliothek-und-cli) ist ein anderer Vorgang.
- Lesen aus einer Quelle und Lücken — übernimmt `slice-pegel-lesebetrieb`. Erst dort meldet eine Quelle Lücken.
- Entfernen eines Ergebnisstands und beendeter Läufe — übernimmt `slice-pegel-auftrag`, der einen alten Auftrag durch
  einen neuen ersetzt.
- Aufruf aus einem Programm — übernimmt `slice-pegel-auftrag`. Hier verbinden Tests die Dienste.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [x] Start, „PCM übergeben“, „Lauf beobachten“, „Ergebnis lesen“, Abschluss und Abbruch folgen
  [`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering).
- [x] Der Referenzauftrag aus
  [`SPEC-050`](../../../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl) ergibt
  genau zwei Messungen und einen Abschluss, bei Wiederholungen mit `GOMAXPROCS` 1, 3 und 4 nach
  [`SPEC-059`](../../../../spec/specification.md#spec-059--deterministische-wiederholung-und-modultests) gleich.
- [x] Rückstau, Schreibfehler, erreichte Grenze, nicht endliche Samples und Abbruch ergeben die Zustände aus
  [`SPEC-052`](../../../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port). Der
  bestätigte Teilstand bleibt lesbar und ist als unvollständig gekennzeichnet.

### Abnahme und Closure

- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: keine öffentliche Schnittstelle berührt.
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
| `src/hexagon/ports/driving` und `src/hexagon/model` | update | Ports für Lauf, PCM und Ergebnis, dazu der Laufstatus |
| `src/hexagon/services` | neu | Steuerung, Zeitaufbereitung und Ergebnisse, je Komponente ein Paket nach [ADR-0001](../../adr/0001-schichten-und-go-pakete.md). Ihre Tests verwenden Attrappen im eigenen Paket |
| `src/hexagon/ports/driven` und `src/adapters/driven/speicher` | update | Port „Ergebnisstand anlegen“, die Ablage erfüllt ihn bereits |
| `src/bootstrap` | update | Tests, die Dienste und Ergebnisziel verbinden, weil `make arch-check` auch Testdateien wertet. Erlaubnisliste von Core nur bei Bedarf nach [ADR-0002](../../adr/0002-trennung-von-core-und-full.md) |
| Testdateien | neu | [`LH-FA-04`](../../../../spec/lastenheft.md#lh-fa-04--akustische-grundmerkmale-bestimmen): Referenzauftrag. [`SPEC-052`](../../../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port): Zustandstabelle |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-pegel-planung` liegt in `done/`. Architektur §2 und §4 stimmen darin
überein, ob ARC-004 die ARC-006 direkt aufruft. Der Planner bereitet diese Klärung als eigenen Vorgang vor, der
Auftraggeber entscheidet.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Lauf und Abruf passen nicht in eine Review-Sitzung. Dann
  werden Beobachten und Ergebnisabruf ein eigener Slice.
- `in-progress` → `open` (blockiert): Architektur und
  [`SPEC-044`](../../../../spec/specification.md#spec-044--hexagonale-portverträge-für-analyse-und-rendering)
  widersprechen sich an einer weiteren Stelle.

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

- Der Slice führt drei Dienste zugleich ein und wird zu groß — **Ausgang:** entfallen. Lücken, Entfernen alter Stände
  und Aufruf aus einem Programm liegen in anderen Slices, der Rest passte in ein Review
- Die Dienste nehmen Verhalten späterer Module vorweg, das noch keiner braucht — **Ausgang:** weiter offen. Mehrere
  Module und Modulfehler verlangt die Spezifikation, belegt sind sie nur mit einem Probemodul. Register:
  `BEO-GES/mehrere-module-nur-mit-attrappen`
- Abbruch und Abschluss treffen gleichzeitig ein und ergeben zwei Endzustände — **Ausgang:** entfallen. Eine Sperre je
  Lauf lässt das erste Ende gelten, geprüft mit gleichzeitigen Aufrufen und einmal von Hand auf Datenrennen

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

- **Was hat funktioniert:** Die Steuerung rechnet in Schritten bis zur nächsten fälligen Ausgabe. Bei Rückstau bleibt so
  höchstens ein Schritt zurück, und das Ergebnis hängt nicht von der Blockteilung ab.
- **Was ging anders als geplant:** Architektur §2 erhielt die Verbindung von ARC-004 zu ARC-006, entschieden vom
  Auftraggeber vor dem Start. Die Spezifikation regelte das Ende durch Grenze, Modulfehler oder Zielausfall nicht
  vollständig. Die erste Ergänzung widersprach
  [`SPEC-030`](../../../../spec/specification.md#spec-030--auftragsgrenzen-und-ablauf), das Review fand
  es. Jetzt liefern die übrigen Module nach einem Modulfehler ihren Teilstand.
- **Steering-Loop-Eintrag:** Spec-Lücke benannt und geschlossen: Ende eines Laufs in
  [`SPEC-052`](../../../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port) und ein Code
  für gescheiterte Module. Regel geschärft: Eine Ergänzung der Spezifikation wird vor der Umsetzung gegen alle Stellen
  gelesen, die dasselbe Ereignis regeln. Der Eintrag ist gezählt, nicht verkörpert. Erweiterter Sensor: Vertragstest
  für Ergebnisziele in `make test` prüft das Anlegen eines Stands.
- **Beobachtungs-Register (`../observations/`):** Neu ist `BEO-GES/mehrere-module-nur-mit-attrappen`. Weitere Belege
  haben `BEO-GES/pruefung-laesst-umwege-offen` (13×) und `BEO-GES/datenrennen-ungeprueft` (2×).
- **Folge-Slices:** keine neuen. `slice-pegel-lesebetrieb` bringt Quelle und Lücken, `slice-pegel-auftrag` das Entfernen
  alter Stände und den Aufruf aus dem Programm.
- **Risiken aus §6:** eines weiter offen im Register, zwei entfallen.
- **Nicht geprüft:** Ausführung auf arm64, Aufträge mit paralleler Berechnung, Wartezeit eines Abbruchs bei starker
  Überdeckung. Während die Module ihre letzten Ausgaben rechnen, nennt die Beobachtung noch `analysis`. Die Korrekturen
  nach der Nachprüfung decken Tests und Gates, ein weiteres Review gab es dazu nicht.
- **Belege:** Reports `2027-01-01-slice-pegel-lauf`, `-verifikation` und `-r2` unter `docs/reviews/`.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Vorgelagert — Sub-Area-Wahl prüfen:** `harness/conventions.md` führt genau eine Sub-Area, den Default für das
gesamte Repo. Dieser Slice legt keine weitere an.

**Vorgelagert — offene Beobachtungen sichten:** Register durchgegangen. `BEO-GES/architektur-abschnitte-uneinig` (1×)
ist Startbedingung. `BEO-GES/arm64-nur-gebaut` (2×) gilt auch hier.

**Modus:** alle berührten Sub-Areas GF.
