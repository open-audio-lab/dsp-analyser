# ADR-0009: Automatischer Browsertest mit Puppeteer

**Status:** Proposed

**Datum:** 2026-12-31

**Autor:** Dietmar Burkard (Entwurf mit Claude)

**Bezug:** [`LH-FA-156`](../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
[`LH-QA-13`](../../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz),
[`LH-QA-75`](../../../spec/lastenheft.md#lh-qa-75--gleichwertigkeit-und-isolation-der-lokalen-web-gui),
[`LH-RB-02`](../../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build),
[ADR-0004](0004-pruefung-der-sollwerte.md), [ADR-0006](0006-technik-der-web-oberflaeche.md),
[ADR-0008](0008-pnpm-als-paketmanager.md)

**Schärft:** [`SPEC-068`](../../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui),
Bedienproben zu LH-QA-75, und [`LH-RB-02`](../../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build)

**Regeln:** Baseline-Regelwerk `modul-04-adrs.md` §Ziel-Form: ADR (MADR).

---

## Kontext

Die Komponententests laufen in einer nachgebildeten Seite. Content Security Policy, Tastaturfokus, Layout, Neuladen und
die Verbindung zum Go-Programm zeigt erst ein echter Browser. Diese Läufe sind bisher nach jeder Änderung von Hand
anzustoßen. [ADR-0006](0006-technik-der-web-oberflaeche.md) verlangt vor der ersten Ansicht mit Auftragsformular eine
Entscheidung über Werkzeug und Pin.

[`SPEC-068`](../../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui) verlangt Chromium und
Firefox unter Linux amd64, Breiten von 1280 und 360 CSS-Pixeln, reine Tastaturbedienung und vorab festgelegte
Browserversionen. [`LH-QA-75`](../../../spec/lastenheft.md#lh-qa-75--gleichwertigkeit-und-isolation-der-lokalen-web-gui)
verlangt den Full-Build und ein gesperrtes externes Netz.

Ein installierter Browser aktualisiert sich auf vielen Systemen selbst. Als gepinntes Prüfmittel taugt er deshalb nicht.

## Entscheidung

Wir wählen **Puppeteer mit unveränderten, gepinnten Archiven von Chrome for Testing und Firefox**.

- **Werkzeug:** Verwendet wird das Paket `puppeteer-core`. Es läuft nur beim Prüfen und kommt nach
  [ADR-0008](0008-pnpm-als-paketmanager.md) über `package.json` und Lockfile. Es lädt beim Installieren keinen Browser.
- **Browser:** Chrome for Testing dient als Chromium-Lauf, Firefox als Firefox-Lauf. Ein eigenes Make-Target holt beide
  Archive von Google und Mozilla in ein Verzeichnis, das Git ignoriert. Version und SHA-256-Wert stehen je
  Browser im Repo. Ein Archiv mit anderem Wert wird nicht entpackt.
- **Herkunft der Prüfsummen:** Für Firefox gilt der Wert aus der veröffentlichten Liste von Mozilla. Für Chrome for
  Testing bildet das Repo den Wert beim Festlegen der Version selbst, weil Google dort keinen SHA-256-Wert nennt.
- **Prüfling:** Getestet wird das gebaute Full-Programm, gestartet über seine Kommandozeile. Kein Testserver und keine
  nachgebildete API stehen dazwischen.
- **Netz:** Programm und Browser laufen in einem eigenen Netzraum, der nur Loopback enthält. Der Test weist vorab nach,
  dass eine Adresse außerhalb nicht erreichbar ist.
- **Umfang je Browser:** Breiten 1280 und 360, reine Tastaturbedienung, keine unerwartete Meldung der Seite und kein
  Verstoß gegen die Content Security Policy. Erwartete Meldungen stehen in einer Liste, jede andere ist ein Befund.
- **Gate:** Der Lauf gehört zu `make gates`. Er lädt nichts nach. Fehlt ein Browser oder weicht seine Version ab, ist
  das ein Befund und kein übersprungener Test. Beide Browser laufen mit begrenzter Laufzeit.
- **Wiederholung:** Ein gescheiterter Test wird nicht automatisch wiederholt. Gewartet wird auf einen Zustand der
  Seite, nicht auf eine feste Zeit.

Der Lauf ersetzt weder die Prüfung mit einem Screenreader noch die Abnahme nach
[`LH-QA-75`](../../../spec/lastenheft.md#lh-qa-75--gleichwertigkeit-und-isolation-der-lokalen-web-gui).

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — Weiter von Hand | kein weiteres Werkzeug | jede Änderung verlangt zwei Läufe, ein vergessener Lauf fällt nicht auf |
| B — Playwright | Testläufer, Wartelogik und Fehleraufzeichnung sind enthalten, Zugriff auf den Baum für Hilfstechnik | der dokumentierte Weg verwendet ein eigenes, verändertes Firefox. Der Kanal `moz-firefox` startet in Version 1.66.1 ein unverändertes, ist aber nicht dokumentiert. Der eigene Download vergleicht nur die Größe, die Archive wären wie bei F selbst zu holen |
| C — Selenium mit ChromeDriver und geckodriver | standardisiertes Protokoll, unveränderte Browser | zwei Treiber sind zusätzlich zu pinnen und müssen zum Browser passen |
| D — Eigener kleiner WebDriver-Client | kein fremdes Paket | dieselben Treiber wie bei C, Warten, Eingaben und Fehlerausgabe sind selbst zu schreiben und zu pflegen |
| E — Browsermodus von Vitest | gleiche Testsprache wie die Komponententests | prüft Komponenten auf einer Testseite, nicht das ausgelieferte Programm. Braucht für echte Browser selbst B oder WebdriverIO |
| **F — Puppeteer** | eine Schnittstelle für beide unveränderten Browser, für Firefox dokumentiert, keine Treiber | kein eigener Testläufer. In Firefox fehlen der Baum für Hilfstechnik und einzelne Funktionen |

Option C ist die Rückfallstufe. Die Archive der Browser und die Fallliste bleiben dabei verwendbar.

## Konsequenzen

- Positiv: Fehler, die nur ein echter Browser zeigt, färben `make gates` rot.
- Positiv: Geprüft werden dieselben Browser, die Google und Mozilla veröffentlichen.
- Positiv: Version und Prüfsumme des Browsers stehen im Repo, eine Aktualisierung ist eine sichtbare Änderung.
- Negativ: Nach einem Klon sind einmal mehrere hundert Megabyte zu laden.
- Negativ: `make gates` dauert länger und braucht mehr Arbeitsspeicher.
- Negativ: Die Browser brauchen Systembibliotheken, die dieser Pin nicht erfasst. Fehlt eine, startet der Browser
  nicht, und das Gate ist rot.
- Negativ: Der eigene Netzraum setzt voraus, dass der Rechner ihn ohne Administratorrechte zulässt. Muss dafür die
  Sandbox des Browsers entfallen, lädt er trotzdem nur die eigene Seite, und das externe Netz bleibt gesperrt.
- Negativ: Gepinnte Browser veralten. Sie dienen nur dem Test und öffnen keine fremden Seiten.
- Folgepflicht: Vor der Übergabe zeigt je Browser ein absichtlicher Fehler, dass das Gate rot wird, auch bei fehlendem
  Browser und bei falscher Prüfsumme.
- Folgepflicht: Die Sensor-Seite nennt, was der Lauf nicht prüft, darunter Screenreader, arm64 und sichtbare Fenster.

## Fitness Function (falls maschinell prüfbar)

| Tooling | Regel | Make-Target |
|---|---|---|
| Browsertest mit Puppeteer | Die Fallliste besteht in beiden Browsern und beiden Breiten ohne externes Netz. | besteht nicht, entsteht mit dem Browsertest |
| Prüfung beim Holen | Das Archiv trägt den festgelegten SHA-256-Wert. | besteht nicht, entsteht mit dem Browsertest |
| Prüfung vor dem Lauf | Der gestartete Browser meldet die festgelegte Version. | besteht nicht, entsteht mit dem Browsertest |

## Re-Evaluierungs-Trigger

- Ein Fall aus den Bedienproben lässt sich mit Puppeteer in Firefox nicht prüfen.
- Playwright dokumentiert die Steuerung eines unveränderten Firefox.
- Google oder Mozilla stellt die Archive für Linux amd64 ein.
- Der Browsertest dauert länger als alle übrigen Gates zusammen.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-31 | Proposed | — |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
Spätere Korrekturen oder Schärfungen entstehen als neue ADR mit
`Supersedes` (Baseline-Regelwerk `modul-04-adrs.md`
§Hard Rule für Accepted-ADRs).
