# Verifikation: slice-pegel-modulauswahl — 2026-12-31, zweiter Lauf

**Gegenstand:** `slice-pegel-modulauswahl`, Commit `d528e5f` auf `main`, Diff `cc37af6..d528e5f`

**Rolle:** Verifier, Nachprüfung der Befunde V-1 bis V-7 aus
`2026-12-31-slice-pegel-modulauswahl-verifikation.md` · **Modell:** claude-opus-5-6

**Bezug:** [LH-FA-03](../../spec/lastenheft.md#lh-fa-03--analysemodule-auswählen-und-erweitern),
[LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
[ADR-0009](../plan/adr/0009-automatischer-browsertest.md),
[SPEC-001](../../spec/specification.md#spec-001--modulprofil-und-auftrag),
[SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
[SPEC-068](../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui)

**Umgebung:** linux/amd64, neue Kopie außerhalb des Arbeitsbaums mit 2 GB Speichergrenze, alle Läufe über `make`.
Die Review-Reports wurden nicht gelesen.

## Ergebnis

Alle sieben Befunde sind behoben. Liefer-Punkt 3 und das Doku-Update sind damit erfüllt. Neu ist ein Hinweis ohne
Einfluss auf die DoD (N-1).

| Punkt | Urteil | Beleg |
|---|---|---|
| 1: Port „Profile abfragen“ | erfüllt | Port und Dienst unverändert. Der Vertragstest verlangt zusätzlich eindeutige Anzeigenamen und Bedingungen, die mindestens zwei Parameter mit Namen nennen |
| 2: `GET /api/modules` | erfüllt | Route und Antwort unverändert, Tests grün. Die Abfrage mit curl wurde nicht wiederholt |
| 3: Ansicht „Einrichten“ | erfüllt | Ansicht, verlorene Sitzung und beendetes Programm in beiden Browsern und Breiten, jeder der drei Fälle ist bei passender Änderung rot gesehen |
| Doku-Update | erfüllt | Die Sensor-Seite nennt Wirkungsnachweis, Umbruchprüfung, `page.route` und `beende`. Die übrigen drei Dateien stimmen weiterhin |
| `make gates` | grün | In der Kopie am unveränderten Stand, 26 Komponententests und 32 Browserfälle. Der Nachweis im Repo nennt ebenfalls `d528e5f` |
| Closure-Notiz, Register, Risiken, Paarungen, Ansicht durch den Auftraggeber | offen | Stehen noch aus, kein Mangel |

## Stand der Befunde

| ID | Kategorie | Stand | Beleg |
|---|---|---|---|
| V-1 | MEDIUM | behoben | Mit wirkungslosem Knopf „Erneut verbinden“ scheitert der Fall in allen vier Kombinationen an der ausbleibenden Anfrage |
| V-2 | LOW | behoben | `harness/sensors/browser-check.md:57` bis `:61` |
| V-3 | LOW | behoben | Tabelle ohne Umbruch im Wort und mit eigenem Scrollbereich. Bildschirmfotos bei 1280 und 360 CSS-Pixeln angesehen |
| V-4 | LOW | behoben | `TestAnzeige` hält Schlüssel, Namen, Einheit, Grenzen, Ganzzahligkeit und Bedingung |
| V-5 | LOW | behoben | Leerzeichen ergänzt. Ein Formatierer gehört weiterhin nicht zum Lint-Profil |
| V-6 | INFO | behoben | Ohne die Zeile „Benötigt“ ist `make web-check` rot |
| V-7 | INFO | behoben | SPEC-067 nimmt Block- und Samplefähigkeit, Beobachtungsbedarf und Latenz ausdrücklich von der Antwort aus |

## Mutationen

| Änderung | Target | Ergebnis |
|---|---|---|
| „Erneut verbinden“ ohne Wirkung | `make browser-check` | rot in vier Kombinationen |
| `overflow-wrap: anywhere` wieder eingesetzt | `make browser-check` | rot bei 360 in beiden Browsern, nennt „Einstellung“, „Fensterlänge“, „Schrittweite“ |
| Umweg: `word-break: break-all` am Modulkasten | `make browser-check` | rot bei 360 in beiden Browsern |
| `integer` falsch | `make test` | rot in `TestAnzeige` |
| Anzeigenamen vertauscht | `make test` | rot in `TestAnzeige` |
| Schlüssel statt Namen vertauscht | `make test` | rot in `TestAnzeige` |
| Bedingung braucht nur einen Namen | `make test` | rot in `TestVerstoesse` |
| Zeile „Benötigt“ entfernt | `make web-check` | rot |

**Scrollbereich.** Mit einer auf 30rem verbreiterten Tabelle bleibt die Seite bei 360 CSS-Pixeln in ihrer Breite. Der
Bereich ist in Chromium und Firefox mit Tab erreichbar und mit der Pfeiltaste verschiebbar. Am ausgelieferten Stand
passt die Tabelle ohne Scrollen.

**Übrige Änderungen.** Plan §3 nennt jetzt das Pegelpaket und den Typ `Zugang`. Die Pläne `slice-pegel-upload` und
`slice-pegel-ergebnisziel` übernehmen die Felder für ihre Grenzen. Die Ausschlüsse aus §1 gelten weiter.

## Neue Befunde

HIGH, MEDIUM, LOW: keine.

| ID | Kategorie | Befund | Pfad | Vorschlag |
|---|---|---|---|---|
| N-1 | INFO | „Jeder Fall ruft es selbst auf“ lässt sich als Ist-Aussage lesen. Drei von acht Fällen rufen `erwartePassendeBreite` nicht auf, alle in `start.pw.ts` | `harness/sensors/browser-check.md:60` | Etwa: „Es läuft nur, wo ein Fall es aufruft.“ |

## Nicht geprüft

- Ausführung auf arm64, unverändertes Firefox, Screenreader und Breiten außer 1280 und 360 CSS-Pixeln
- Ende des Programms bei offener Ansicht ohne weitere Eingabe
- `make gates` im Hauptrepo. Ausgeführt wurde der Lauf in der Kopie
- Behebung der Befunde aus dem Review, Aussagen der Commit-Nachrichten und die Closure-Punkte
