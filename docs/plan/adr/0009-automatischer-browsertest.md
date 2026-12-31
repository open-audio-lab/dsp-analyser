# ADR-0009: Automatischer Browsertest mit Playwright

**Status:** Accepted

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

Wir wählen **Playwright mit den Browsern, die zur gepinnten Playwright-Version gehören**.

- **Werkzeug:** Verwendet wird das Paket `@playwright/test`. Es läuft nur beim Prüfen und kommt nach
  [ADR-0008](0008-pnpm-als-paketmanager.md) über `package.json` und Lockfile. Das Programm `playwright-cli` dient dem
  Ausprobieren, gehört nicht zum Prüfweg und ist nicht gepinnt.
- **Browser:** Der Chromium-Lauf verwendet Chrome for Testing, der Firefox-Lauf den von Playwright angepassten Bau.
  Beide Versionen gibt die Playwright-Version vor. Neue Browser kommen nur zusammen mit ihr ins Repo.
- **Bezug:** Ein eigenes Make-Target holt beide Archive in ein Verzeichnis, das Git ignoriert. Version und SHA-256-Wert
  stehen je Browser im Repo. Ein Archiv mit anderem Wert wird nicht entpackt. Der Download von Playwright wird
  nicht verwendet, weil er nur die Dateigröße vergleicht.
- **Herkunft der Prüfsummen:** Das Repo bildet sie beim Festlegen der Version selbst. Sie belegen, dass jeder Klon
  dieselben Archive verwendet, nicht dass das erste Archiv unverfälscht war.
- **Prüfling:** Getestet wird das gebaute Full-Programm, gestartet über seine Kommandozeile. Kein Testserver und keine
  nachgebildete API stehen dazwischen. Es läuft an einem Pseudoterminal, weil es den Startcode nur an einem Terminal
  ausgibt. Das Pseudoterminal stellt `script` aus util-linux bereit.
- **Netz:** Programm und Browser laufen in einem eigenen Netzraum, der nur Loopback enthält. Der Test weist vorab nach,
  dass eine Adresse außerhalb nicht erreichbar ist. Die Sandbox von Chromium bleibt eingeschaltet.
- **Umfang je Browser:** Breiten 1280 und 360, reine Tastaturbedienung, Rollen, Beschriftungen und Fokus, keine
  unerwartete Meldung der Seite und kein Verstoß gegen die Content Security Policy. Erwartete Meldungen stehen in einer
  Liste, jede andere ist ein Befund.
- **Gate:** Der Lauf gehört zu `make gates`. Er lädt nichts nach. Fehlt ein Browser oder weicht seine Version ab, ist
  das ein Befund und kein übersprungener Test. Beide Browser laufen mit begrenzter Laufzeit.
- **Wiederholung:** Ein gescheiterter Test wird nicht automatisch wiederholt. Gewartet wird auf einen Zustand der
  Seite, nicht auf eine feste Zeit.
- **Abnahme:** Die Abnahme nach
  [`LH-QA-75`](../../../spec/lastenheft.md#lh-qa-75--gleichwertigkeit-und-isolation-der-lokalen-web-gui) enthält
  zusätzlich einen Lauf mit einem unveränderten Firefox von Mozilla. Das Gate ersetzt weder diese Abnahme noch die
  Prüfung mit einem Screenreader.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — Weiter von Hand | kein weiteres Werkzeug | jede Änderung verlangt zwei Läufe, ein vergessener Lauf fällt nicht auf |
| B — Puppeteer | steuert unverändertes Firefox auf dokumentiertem Weg, keine Treiber | kein eigener Testläufer. In Firefox fehlt der Zugriff auf den Baum für Hilfstechnik |
| C — Selenium mit ChromeDriver und geckodriver | standardisiertes Protokoll, unveränderte Browser | zwei Treiber sind zusätzlich zu pinnen und müssen zum Browser passen |
| D — Eigener kleiner WebDriver-Client | kein fremdes Paket | dieselben Treiber wie bei C, Warten, Eingaben und Fehlerausgabe sind selbst zu schreiben und zu pflegen |
| E — Browsermodus von Vitest | gleiche Testsprache wie die Komponententests | prüft Komponenten auf einer Testseite, nicht das ausgelieferte Programm. Braucht für echte Browser selbst Playwright oder WebdriverIO |
| F — Playwright mit unverändertem Firefox über den Kanal `moz-firefox` | Vorteile von G mit dem Browser, den Mozilla veröffentlicht | der Kanal ist in Version 1.66.1 nicht dokumentiert, Playwright überspringt dafür Hunderte eigene Tests |
| **G — Playwright mit seinen eigenen Browsern** | dokumentierter Weg, Testläufer, Wartelogik und Fehleraufzeichnung sind enthalten, Rollen, Beschriftungen und Fokus sind in beiden Browsern prüfbar | Firefox ist verändert. Eine Prüfsumme der Archive ist selbst zu bilden |

Option B ist die Rückfallstufe.

## Konsequenzen

- Positiv: Fehler, die nur ein echter Browser zeigt, färben `make gates` rot.
- Positiv: Fehlende Beschriftungen, falsche Rollen und verlorener Fokus fallen ohne Screenreader auf.
- Positiv: Version und Prüfsumme des Browsers stehen im Repo, eine Aktualisierung ist eine sichtbare Änderung.
- Negativ: Ein Fehler, den nur das unveränderte Firefox zeigt, fällt erst bei der Abnahme auf.
- Negativ: Eine neue Playwright-Version verlangt neue Archive und neue Prüfsummen.
- Negativ: Nach einem Klon sind einmal mehrere hundert Megabyte zu laden.
- Negativ: `make gates` dauert länger und braucht mehr Arbeitsspeicher.
- Negativ: Die Browser brauchen Systembibliotheken, die dieser Pin nicht erfasst. Fehlt eine, startet der Browser
  nicht, und das Gate ist rot.
- Negativ: Netzraum und Sandbox setzen voraus, dass der Rechner sie ohne Administratorrechte zulässt. Sonst ist das
  Gate rot.
- Negativ: `script`, `unshare` und `ip` werden Voraussetzungen des Hosts und kommen nach
  [ADR-0004](0004-pruefung-der-sollwerte.md) ins Inventar.
- Folgepflicht: Vor der Übergabe zeigt je Browser ein absichtlicher Fehler, dass das Gate rot wird, auch bei fehlendem
  Browser und bei falscher Prüfsumme.
- Folgepflicht: Die Sensor-Seite nennt, was der Lauf nicht prüft, darunter unverändertes Firefox, Screenreader, arm64
  und sichtbare Fenster.

## Fitness Function (falls maschinell prüfbar)

| Tooling | Regel | Make-Target |
|---|---|---|
| Browsertest mit Playwright | Die Fallliste besteht in beiden Browsern und beiden Breiten ohne externes Netz. | besteht nicht, entsteht mit dem Browsertest |
| Prüfung beim Holen | Das Archiv trägt den festgelegten SHA-256-Wert. | besteht nicht, entsteht mit dem Browsertest |
| Prüfung vor dem Lauf | Der gestartete Browser meldet die Version, die zur gepinnten Playwright-Version gehört. | besteht nicht, entsteht mit dem Browsertest |

## Re-Evaluierungs-Trigger

- Playwright dokumentiert die Steuerung eines unveränderten Firefox.
- Die Abnahme mit unverändertem Firefox zeigt einen Fehler, den das Gate nicht gemeldet hat.
- Ein Fall aus den Bedienproben lässt sich mit Playwright in einem der beiden Browser nicht prüfen.
- Playwright stellt keine Browser mehr für Linux amd64 bereit.
- Der Browsertest dauert länger als alle übrigen Gates zusammen.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-31 | Proposed | — |
| 2026-12-31 | Accepted | — |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
Spätere Korrekturen oder Schärfungen entstehen als neue ADR mit
`Supersedes` (Baseline-Regelwerk `modul-04-adrs.md`
§Hard Rule für Accepted-ADRs).
