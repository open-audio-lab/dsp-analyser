# Slice slice-pegel-upload: Mediendatei privat entgegennehmen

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
[ADR-0001](../../adr/0001-schichten-und-go-pakete.md)

**Berührte Spec-Stellen:** [`SPEC-024`](../../../../spec/specification.md#spec-024--lokale-datenhaltung),
[`SPEC-026`](../../../../spec/specification.md#spec-026--betriebsgrenzen),
[`SPEC-067`](../../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156) ·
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

**Ziel:** Der Webzugang nimmt eine Datei stückweise und begrenzt entgegen und lässt keine private Aufnahme auf der
Platte zurück.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Route `POST /api/jobs` und Start der Messung — übernimmt `slice-pegel-auftrag`. Hier ruft ein Test die Annahme mit
  echter HTTP-Anfrage auf, das Programm bietet noch keinen Upload an.
- Weitere Dateiteile zu `resource_ids` — kein Modul dieser Welle braucht eine Ressource. Sie entstehen mit dem ersten
  Modul, das eine verlangt.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [x] Die Datei liegt unter eigener Kennung in einem privaten Verzeichnis und wird beim Empfang gezählt. Über der
  Bytegrenze aus [`SPEC-026`](../../../../spec/specification.md#spec-026--betriebsgrenzen) endet die Annahme mit 413,
  der Teilinhalt ist entfernt.
- [x] Eine stockende Übertragung endet nach einer Frist, eine langsame, aber fortlaufende nicht. Abbruch der
  Verbindung entfernt den Teilinhalt.
- [x] Nach einem Absturz entfernt der nächste Start verwaiste Dateien nach Prüfung von Besitzmarke und exklusiver
  Sperre nach [`SPEC-024`](../../../../spec/specification.md#spec-024--lokale-datenhaltung). Dateien eines zweiten
  laufenden Programms und fremde Dateien bleiben unberührt.

### Abnahme und Closure

- [x] `make gates` grün.
- [x] Review durchgeführt, Report unter `docs/reviews/` liegt vor
      (`.harness/skills/reviewer.md`) — Rollenwechsel nach Schritt 8 des
      Minimal Agent Workflow (`AGENTS.md` §6), kein Self-Review (Modul 8).
- [x] Doku-Update: Spezifikation und `harness/README.md` nennen Auftragsbereich, Frist und das Feld im Modulabruf.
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
| `src/adapters/driving/web` | update | Annahme der Datei mit eigener Lesefrist, Auftragsbereich, Aufräumen. Der Modulabruf nennt die Bytegrenze einer Datei, ihr Feld kommt in die Tabelle zum Modulabruf der Spezifikation |
| `src/bootstrap/full` | update | Aufräumen beim Start |
| Testdateien | neu | [`LH-QA-13`](../../../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz): Dateirechte, Grenze, Verbindungsabbruch, erzwungenes Programmende, zwei Programme, symbolischer Link im Auftragsbereich |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-pegel-wav` liegt in `done/`. Ort des Auftragsbereichs und Frist der
Übertragung stehen in der Spezifikation.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Annahme und Aufräumen passen nicht in eine Review-Sitzung.
  Dann wird das Aufräumen nach einem Absturz ein eigener Slice.
- `in-progress` → `open` (blockiert): Das Dateisystem des Auftragsbereichs bietet keine verlässliche exklusive Sperre.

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

- Das Aufräumen löscht Dateien, die nicht dem Programm gehören — **Ausgang:** entfallen für lokale
  Dateisysteme. Entfernt wird nur, was Name, Besitzer, Marke und freie Sperre ausweisen. Proben mit gleichzeitigen
  Starts und Abstürzen verloren keine Datei. Netzlaufwerke stehen unter `BEO-GES/netzlaufwerk-nicht-erprobt`.
- Die längere Lesefrist hält Verbindungen offen und erleichtert das Blockieren des Zugangs — **Ausgang:** entfallen für
  diesen Slice. Keine Route verwendet die Frist, alle anderen Anfragen behalten fünf Sekunden. Für die Route steht das
  Risiko in §6 von `slice-pegel-auftrag`.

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

- **Was hat funktioniert:** Jeder Lauf hat ein eigenes Verzeichnis mit gesperrter Marke. Das Aufräumen braucht dadurch
  keine Absprache zwischen Programmen. Die Verifikation prüfte das echte Programm mit SIGKILL, genau 4 GiB und vollem
  Datenträger.
- **Was ging anders als geplant:** Auch SIGTERM und das Schließen des Terminals beenden jetzt geordnet, sonst bliebe
  der Auftragsbereich bei einem häufigen Bedienschritt liegen. Ohne sicheren Auftragsbereich startet `web` nicht.
- **Steering-Loop-Eintrag:** Spec-Lücke benannt und geschlossen: Ort, Besitzmarke und Aufräumen in
  [`SPEC-024`](../../../../spec/specification.md#spec-024--lokale-datenhaltung), Frist und Status 408 und 507 in
  [`SPEC-067`](../../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156).
  Neuer Sensor: Programmtest mit SIGKILL und zwei laufenden Programmen in `make test`. Lehre: Ein Test, der das Programm
  startet, setzt jedes Verzeichnis, in das es schreibt.
- **Nachtrag zum Testclient:** `TestSpeicherfehler` war im Gate-Lauf nach dem Move einmal rot. Der Client kündigte das
  Ende der Verbindung an, `net/http` trennte deshalb sofort, und die Antwort ging manchmal verloren. Der Client sendet
  jetzt wie ein Browser. 150 Wiederholungen bestanden, vorher schlugen 2 von 150 fehl.
- **Beobachtungs-Register (`../observations/`):** Neu ist `BEO-GES/netzlaufwerk-nicht-erprobt` (1×). Weitere Belege
  haben `BEO-GES/spezifikation-ergaenzung-widerspricht-bestand` (4×), `BEO-GES/pruefung-laesst-umwege-offen` (16×),
  `BEO-GES/formatierung-ohne-gate` (3×) und `BEO-GES/probe-trifft-echten-bestand` (2×). Gestrichen ist
  `BEO-GES/lesefrist-zu-kurz-fuer-upload`. Über Regeln zu den offenen Einträgen ab 3× entscheidet die Closure der Welle.
- **Folge-Slices:** keine neuen. `slice-pegel-auftrag` verbindet die Annahme mit `POST /api/jobs` und begrenzt das
  Formular um die Datei.
- **Risiken aus §6:** beide entfallen, mit den dort genannten Grenzen.
- **Nicht geprüft:** NFS und andere Netzlaufwerke, Ausführung auf arm64, Stromausfall, Upload aus einem echten Browser.
  Nach einem Stromausfall kann eine leere Marke das Aufräumen verhindern. Einen Test zum Besitzer eines
  Laufverzeichnisses gibt es nicht, die Verifikation hat ihn mit einer eigenen Probe geprüft. Nach der Nachprüfung kamen
  ein Test zum relativen Pfad und eine genauere Formulierung zur Sperre hinzu, ohne weiteres Review.
- **Belege:** Reports `2027-01-01-slice-pegel-upload`, `-verifikation` und `-r2` unter `docs/reviews/`.

## 8. Sub-Area-Prüfungen und Modus-Begründung

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Sub-Area-Modus-Begründung — dort die **zwei vorgelagerten
Schritte** (sie stehen in jedem Slice-Plan, unabhängig von Modus und
Slice-Typ) und die **vier Pflichtkriterien** (Konventionen-Dichte ·
Phase-Reife · Evidenz-/Diskrepanz-Risiko · Reconciliation-Aufwand), vier und
nicht mehr.

**Vorgelagert — Sub-Area-Wahl prüfen:** `harness/conventions.md` führt genau eine Sub-Area, den Default für das
gesamte Repo. Dieser Slice legt keine weitere an.

**Vorgelagert — offene Beobachtungen sichten:** Register durchgegangen. `BEO-GES/lesefrist-zu-kurz-fuer-upload` (1×)
löst dieser Slice. `BEO-GES/probe-trifft-echten-bestand` (1×) gilt für die Proben zum Löschen.

**Modus:** alle berührten Sub-Areas GF.
