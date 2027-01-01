# Slice slice-pegel-auftrag: Datei über den Webzugang einreichen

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

**Berührte Spec-Stellen:** [`SPEC-011`](../../../../spec/specification.md#4-fehler-codes-und-logging-felder),
[`SPEC-050`](../../../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl),
[`SPEC-052`](../../../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port),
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

**Ziel:** Eine angemeldete Browsersitzung reicht über die lokale API eine WAV-Datei ein und startet genau eine
Messung.

**Ausdrücklich NICHT in diesem Slice** — je Punkt mit Begründung:

- Status und Ergebnis unter `/api/jobs/{id}` — übernimmt `slice-pegel-abruf`. Hier prüft der Test den Lauf über den
  Port.
- Ereignisstrom unter `/events` — geplant in `wave-auftrag-im-browser`. Bis dahin fragt die Ansicht den Status ab.
- Abbruch durch den Nutzer unter `/cancel` — ebenfalls dort. Das Programmende mit Strg+C bricht einen Lauf schon hier
  ab.
- Export unter `/export` — ebenfalls dort, zusammen mit dem Vergleich zwischen CLI und Browser.
- RAW-Metadaten und Ressourcen im Auftrag — RAW entsteht in `wave-dateiformate`, Ressourcen mit dem ersten Modul, das
  eine verlangt. Die Planung lehnt beide mit 422 ab.

## 2. Definition of Done

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Ziel-Form: Slice — **≤ 3 Liefer-Punkte**; mehr heißt: der Slice ist zu groß und
gehört zurück zur Zerlegung. Gezählt wird nur, was mit dem Umfang wächst —
alles unter *Abnahme und Closure* zählt nicht mit.

### Liefer-Punkte

- [x] `GET /api/jobs` und `POST /api/jobs` folgen
  [`SPEC-067`](../../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156).
  Der Referenzauftrag aus
  [`SPEC-050`](../../../../spec/specification.md#spec-050--referenzauftrag-für-wav-pegelmessung-und-jsonl) startet
  genau einen Lauf. Eine wiederholte Startnummer erzeugt auch bei gleichzeitigen Anfragen keinen zweiten Lauf.
- [x] Vor der Annahme enden ohne Kernstart: fehlende Sitzung (401), fremde Herkunft (403), fehlendes Feld (400),
  ungültiges Profil oder Medium (422), zu große Datei (413), falsche oder belegte Startnummer (409).
- [x] Strg+C während Upload und Messung bricht die Arbeit ab, entfernt die Dateien und endet mit Exitcode 0. Nach der
  letzten Nutzung ist die Eingabedatei auch im laufenden Programm entfernt.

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
| `src/adapters/driving/web` | update | Routen, Startnummern, Zuordnung der Fehler |
| `src/hexagon` | update | Ersetzen eines Auftrags: Lauf und Ergebnisstand des alten Auftrags entfernen, dafür ein Port |
| `src/bootstrap/full` | update | Bindet Dienste, WAV-Leser und Ergebnisziel an den Webzugang, Abbruch beim Programmende |
| `src/adapters/driving/web/ui` | update | Form von `last_job` im Auftragsstand. Ein Browserfall belegt, dass die Antwort auch während einer laufenden Übertragung ankommt |
| Testdateien | neu | [`LH-FA-156`](../../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse): Referenzauftrag, Neuladen, jede genannte Fehlerzeile. [`LH-QA-13`](../../../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz): keine Nutzdaten in Ausgaben |

## 4. Trigger

Regeln dieser Sektion: Baseline-Regelwerk `modul-05-planning-harness.md`
§Trigger je Lifecycle-Übergang und WIP-Limit.

**Start** (`next` → `in-progress`): `slice-pegel-upload` liegt in `done/`.

**Rückführungen:**

- `in-progress` → `next` (zu groß, zurück zur Zerlegung): Annahme und Programmende passen nicht in eine
  Review-Sitzung. Dann wird das Aufräumen beim Programmende ein eigener Slice.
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

- Zwei gleichzeitige Starts belegen denselben Platz — **Ausgang:** entfallen. Die Startnummer wird vor der Übertragung
  reserviert. Review und Verifikation sandten viele gleichzeitige Starts, je Nummer begann höchstens ein Lauf.
- Die Messung startet, bevor die Datei vollständig geprüft ist — **Ausgang:** entfallen. Der Kern erhält die Datei erst,
  wenn das Formular vollständig gelesen ist, und öffnet und plant sie vor der Antwort 202.
- Die Bytegrenze zählt nur den Dateiteil, und jedes Byte des Formulars beginnt die Frist neu. Ein großes oder endloses
  Formular vor oder nach der Datei belegt den Platz ohne Grenze. Ein Stillstand im Kopf eines Teils endet mit 400
  statt 408 — **Ausgang:** entfallen. Alles außer der Datei ist auf 64 KiB begrenzt, und ein Test bricht das Formular an
  jeder Stelle ab.
- Lehnt der Server eine große Datei mitten in der Übertragung ab, trennt er nach kurzer Wartezeit. Ein Browser, der
  noch sendet, zeigt dann womöglich nur einen Verbindungsfehler statt 413, 408 oder 507 — **Ausgang:** entfallen. Der
  Server sendet die Ablehnung sofort und verwirft den Rest bis zur Dateigrenze. Der Browsertest liest eine Ablehnung in
  Chromium und Firefox, während die Seite 64 MB sendet.
- Der letzte Stand bleibt nach der Annahme in der Ablage und lässt dem neuen Lauf kaum Platz. Die Planung rechnet den
  ersetzten Stand als frei, er muss deshalb weichen, bevor der neue beginnt — **Ausgang:** entfallen. Der Kern
  ersetzt den beendeten Lauf in einem Schritt, Tests prüfen das mit voller Ablage.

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

- **Was hat funktioniert:** Die Startnummer wird vor der Übertragung reserviert, damit entscheidet eine Stelle über
  Wiederholung und Belegung. Ein Test, der das Formular an jeder Bytestelle abbricht, widerlegte eine Annahme über
  `mime/multipart`: Das Paket meldet einen Lesefehler in Kopfzeilen als Formfehler. Der Zähler merkt sich ihn deshalb.
- **Was ging anders als geplant:** Das Ersetzen des beendeten Laufs brauchte Änderungen im Kern und in der Ablage, nicht
  nur im Webadapter. Review und Verifikation fanden unabhängig voneinander denselben Fehler: Wurde eine Übertragung nach
  Strg+C noch fertig, startete ein Lauf mit 202. Jetzt antwortet der Server mit 503 ohne Start.
- **Steering-Loop-Eintrag:** Spec-Lücken benannt und vor dem Code geschlossen: Formulargrenze, Ablehnung während der
  Übertragung und Ersetzen des letzten Stands, unter anderem in
  [`SPEC-067`](../../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156).
  Neue Sensoren: Abbruch an jeder Bytestelle in `make test` und eine Ablehnung während des Sendens in
  `make browser-check`. Lehre: Eine Prüfung auf das Programmende gehört hinter jeden Schritt, der warten kann, und der
  Test dazu setzt die Arbeit nach dem Signal fort, statt sie stehen zu lassen.
- **Beobachtungs-Register (`../observations/`):** Neu ist `BEO-GES/probenkopien-fuellen-datentraeger` (1×). Einen
  weiteren Beleg hat `BEO-GES/pruefung-laesst-umwege-offen` (17×, verkörpert).
- **Folge-Slices:** keine neuen. `slice-pegel-abruf` übernimmt in §6 zwei Risiken aus dem Review: den kurz fehlenden
  Ergebnisstand beim Ersetzen und 409 unmittelbar nach dem Ende einer Messung.
- **Risiken aus §6:** alle fünf entfallen, mit den dort genannten Gründen.
- **Nicht geprüft:** Ausführung auf arm64, Ende mit SIGTERM oder geschlossenem Terminal bei laufendem Auftrag, 500, 503
  und 507 am gebauten Programm, die Frist von 30 s in voller Länge. `TestFullAuftrag` prüft die Messwerte nicht, die
  Verifikation hat sie einmal mit eigener Probe verglichen. Einige Gegenproben wurden nur durch die Zeitgrenze rot, weil
  der Lauf hing. `TestLoeschfehler` setzt einen Nutzer ohne Root-Rechte voraus. Die Startnummer `+26` gilt als 26. Nach
  der Nachprüfung änderte sich nur noch ein Kommentar in `auftraege.go`.
- **Belege:** Reports `2027-01-01-slice-pegel-auftrag`, `-verifikation` und `-r2` unter `docs/reviews/`.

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
