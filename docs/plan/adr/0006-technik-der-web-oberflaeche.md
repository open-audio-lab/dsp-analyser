# ADR-0006: Web-Oberfläche mit Svelte, TypeScript und Vite

**Status:** Accepted

**Datum:** 2026-12-31

**Autor:** Dietmar Burkard (Entwurf mit Claude)

**Bezug:** [`LH-FA-156`](../../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse),
[`LH-FA-157`](../../../spec/lastenheft.md#lh-fa-157--erweiterte-werkstatt-in-der-lokalen-web-gui),
[`LH-QA-13`](../../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz),
[`LH-RB-02`](../../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build),
[`LH-RB-03`](../../../spec/lastenheft.md#lh-rb-03--lokale-verarbeitung),
[ADR-0002](0002-trennung-von-core-und-full.md), [ADR-0004](0004-pruefung-der-sollwerte.md),
[ADR-0005](0005-solid-nahes-lint-profil.md)

**Schärft:**
[`SPEC-067`](../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
[`SPEC-068`](../../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui),
[Architektur §1, Komponenten-Übersicht](../../../spec/architecture.md#1-komponenten-übersicht) (ARC-019)

**Regeln:** Baseline-Regelwerk `modul-04-adrs.md` §Ziel-Form: ADR (MADR).

---

## Kontext

Der Full-Build liefert eine lokale Oberfläche im Browser. Alle Dateien kommen aus dem Programm, fremde Skripte,
Schriften und Dienste sind ausgeschlossen. Offen ist, womit die Oberfläche geschrieben wird und wie ihre Dateien
in das Programm gelangen.

Die Abnahme verwendet je einen Lauf in Chromium und Firefox. Vier Umstände prägen die Wahl:

- Die Ansichten teilen viel Zustand: Module, Parameter, laufender Auftrag, Zeitachse und Spuren. Der klickbare
  Prototyp kommt ohne Framework auf über 7000 Zeilen in einer Datei und setzt Inhalte über `innerHTML` ein.
- Jedes Werkzeug für den Build ist nach
  [`LH-RB-02`](../../../spec/lastenheft.md#lh-rb-02--zielplattform-und-build) zu pinnen und am Host zu prüfen.
  `make environment-check` und `make pin-check` leisten das auch für Node und einen Paketmanager.
- Der Auftraggeber setzt Svelte bereits in anderen Projekten ein.
- Dateianalyse und Messwerte rechnet das Go-Programm. Die Chorus-Simulation der Ergebnisansicht zeichnet eine
  Modellkurve aus drei Reglern, einen Endpunkt sieht
  [`SPEC-067`](../../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156)
  dafür nicht vor. Die Werkstatt nach
  [`LH-FA-157`](../../../spec/lastenheft.md#lh-fa-157--erweiterte-werkstatt-in-der-lokalen-web-gui) und die
  Projektprüfung nach [`LH-FA-158`](../../../spec/lastenheft.md#lh-fa-158--lokale-projektdatei) rechnen und
  prüfen später ebenfalls im Browser.

## Entscheidung

Wir wählen **Svelte mit TypeScript, gebaut mit Vite und eingebettet in das Go-Programm, ohne SvelteKit**.

- **Ort:** Die Quellen liegen unter `src/adapters/driving/web/ui`, das gebaute Bündel unter
  `src/adapters/driving/web/dist`. Das Paket des Web-Adapters nimmt nur das Bündel mit `embed` auf.
- **Bündel im Repo:** Das Bündel ist eingecheckt, damit sich das Go-Modul ohne Node bauen lässt. Ein Gate baut
  es neu und vergleicht. Von Hand wird es nicht geändert.
- **Pakete:** npm installiert genau die Fassungen des Lockfiles samt Prüfsummen und ohne Installationsskripte
  der Pakete. Das Lockfile ändert nur ein eigenes Make-Target, npm läuft nur über `make`. Die Gates laden nichts
  nach. Node und npm sind nach [ADR-0004](0004-pruefung-der-sollwerte.md) gepinnt. Zur Laufzeit braucht das
  Programm beide nicht.
- **Fremdcode:** Ausgeliefert werden neben eigenem Code nur die Laufzeit von Svelte und die Hilfsfunktionen, die
  Vite selbst einfügt. Jede weitere Bibliothek, deren Code im Bündel landet, braucht eine eigene ADR. Ein
  weiteres Paket, das nur beim Bauen oder Prüfen läuft, nennt der Slice mit Zweck.
- **Typen:** TypeScript prüft streng. Die Nachrichten der API haben eigene Typen an einer Stelle.
- **Inhalte:** Texte und Messwerte gelangen über Ausdrücke von Svelte in die Seite, Zeichnungen als SVG oder
  Canvas. In den eigenen Quellen ausgeschlossen sind `{@html}`, `innerHTML`, `outerHTML`, `insertAdjacentHTML`,
  `setHTMLUnsafe`, `createContextualFragment`, `DOMParser`, `srcdoc`, `document.write`, `eval` und der
  Konstruktor `Function`. Ausgeschlossen sind auch feste Stilattribute `style="…"` und die Option
  `css="injected"`, weil die Content Security Policy sie sperrt. Berechnete Stile über die Direktive `style:`
  sind zulässig. Die Laufzeit von Svelte setzt ihre festen Vorlagen selbst über `innerHTML` ein, Nutztexte
  gehören nicht dazu.
- **Content Security Policy:** Ausgangspunkt ist `default-src 'none'`. Skripte, Stile, Bilder und Verbindungen
  sind auf `'self'` begrenzt, `base-uri`, `form-action` und `frame-ancestors` auf `'none'`. Skripte und Stile
  stehen nur in eigenen Dateien, Vite bettet keine Ressource als `data:` ein. Eine weitere Quelle, etwa `blob:`
  für die Hörprobe, kommt mit der Ansicht, die sie braucht.
- **Auslieferung:** Der Adapter setzt den Inhaltstyp je Dateiendung selbst und sendet
  `X-Content-Type-Options: nosniff`. Damit hängt er nicht von den Typtabellen des Rechners ab.
- **Rechnen:** Messwerte kommen vom Go-Programm. Die Oberfläche rechnet sie für die Anzeige um. Die Modellkurve
  der Chorus-Simulation nach [`LH-FA-24.a`](../../../spec/specification.md#lh-fa-24a--visualisierung) rechnet
  die Oberfläche nach der Formel in
  [`SPEC-068`](../../../spec/specification.md#spec-068--bedienung-und-ansichten-der-lokalen-web-gui). Sie hat
  ein eigenes Modul, das keine Messwerte schreibt und nichts an den Export gibt. Über Hörprobe, Klangvorschau,
  Quellenvergleich, Messansicht und Projektprüfung entscheidet diese ADR nicht, dafür gilt der
  Re-Evaluierungs-Trigger.

## Verglichene Alternativen

| Option | Pro | Contra |
|---|---|---|
| A — Keine Festlegung, Prototyp unverändert ausliefern | sofort viele Ansichten sichtbar | zeigt Beispieldaten statt Messwerten, Skript in der Seite verträgt sich nicht mit der Content Security Policy, eine Datei für alles ist schwer zu prüfen |
| B — JavaScript ohne Framework und Build-Schritt | kein weiteres Werkzeug, Quelltext und Auslieferung sind gleich | keine Typprüfung, Zustand und Aktualisierung der Ansichten sind selbst zu schreiben |
| C — TypeScript ohne Framework, nur mit dem Übersetzer | ein einzelnes gepinntes Programm ohne Node, Ausgabe nah am Quelltext, keine fremden Pakete | Zustand und Aktualisierung der Ansichten sind selbst zu schreiben, Komponententests brauchen ein weiteres Werkzeug |
| D — SvelteKit mit statischer Ausgabe | Routing und Projektaufbau sind vorgegeben | Routing, Server-Rendering und Endpunkte bleiben ungenutzt, weil Go der Server ist. Das Startskript steht in der HTML-Datei und braucht eine Freigabe in der Content Security Policy |
| E — Oberfläche in Go als WebAssembly | gleiche Rechenwege in Browser und Kern | große Datei, umständlicher Zugriff auf die Seite, lockert die Content Security Policy für WebAssembly |
| **F — Svelte mit TypeScript und Vite** | Zustand und Anzeige bleiben von selbst gleich, Typprüfung und Komponententests gehören zum üblichen Aufbau | Node, npm und viele fremde Pakete beim Bauen, ausgelieferter Code weicht vom Quelltext ab |

Option C ist die Rückfallstufe, falls der Aufwand für fremde Pakete den Nutzen übersteigt.

## Konsequenzen

- Positiv: Tippfehler in Feldnamen und falsche Typen färben `make gates` rot.
- Positiv: Komponenten lassen sich ohne Browser automatisch prüfen.
- Positiv: Wer nur Go-Code baut, braucht kein Node.
- Negativ: `make gates` braucht Node, npm und die installierten Pakete.
- Negativ: Fremde Pakete laufen beim Bauen auf dem Entwicklungsrechner. Lockfile, Prüfsummen und gesperrte
  Installationsskripte verringern das Risiko, schließen es aber nicht aus. Jede Aktualisierung ist zu prüfen.
- Negativ: Fehler im Browser zeigen auf das Bündel, nicht auf die Quellen.
- Negativ: Jede Änderung der Oberfläche ändert auch das Bündel. Zwei Zweige, die beide daran arbeiten, geraten
  dort in Konflikt. Gelöst wird er durch einen neuen Bau.
- Negativ: Der Code des Prototyps lässt sich nicht unverändert übernehmen. Aufbau und Bedienung bleiben Vorlage.
- Folgepflicht: Das Bündel enthält den Lizenzhinweis jedes Pakets, dessen Code es ausliefert. Er liegt in einer
  Datei, die `embed` aufnimmt, also nicht in einem Verzeichnis mit führendem Punkt.
- Folgepflicht: Vor der ersten Ansicht mit Auftragsformular legt eine weitere ADR den automatischen Browsertest
  samt Werkzeug und Pin fest. Bis dahin ist das Verhalten im echten Browser von Hand zu prüfen und zu
  protokollieren.

## Fitness Function (falls maschinell prüfbar)

| Tooling | Regel | Make-Target |
|---|---|---|
| `svelte-check` | Die Quellen sind ohne Typfehler und ohne Warnung. | besteht nicht, entsteht mit der ersten Komponente |
| Vitest | Die Komponententests bestehen. | besteht nicht, entsteht mit der ersten Komponente |
| Textsuche | Die eigenen Quellen enthalten keinen der ausgeschlossenen Namen, kein festes Stilattribut und kein `css="injected"`. | besteht nicht, entsteht mit der ersten Komponente |
| Bau mit Vergleich | Ein neuer Bau ergibt genau die Dateien des eingecheckten Bündels. | besteht nicht, entsteht mit der ersten Komponente |
| Go-Test | HTML und CSS des Bündels verweisen auf keine Adresse außerhalb des Servers. HTML enthält keine Skripte, Stile oder Ereignisattribute im Text. | besteht nicht, entsteht mit der ersten eingebetteten Datei |
| Go-Test | Der Lizenzhinweis von Svelte ist eingebettet und abrufbar. | besteht nicht, entsteht mit der ersten eingebetteten Datei |
| Go-Test | Jede ausgelieferte Datei trägt den erwarteten Inhaltstyp, `nosniff` und die Content Security Policy. | besteht nicht, entsteht mit der ersten eingebetteten Datei |
| Auswertung von `go list -deps` | Core erreicht den Web-Adapter nicht, siehe [ADR-0002](0002-trennung-von-core-und-full.md). | besteht nicht, entsteht mit dem ersten Produktcode |

Die Suche nach ausgeschlossenen Namen ist eine Textsuche. Einen Aufruf über zusammengesetzte Namen erkennt sie
nicht. Adressen im JavaScript des Bündels prüft kein Gate, weil die Laufzeit von Svelte selbst welche als Text
enthält. `eval`, fremde Skripte und fremde Verbindungen sperrt der Browser über die Content Security Policy.

## Re-Evaluierungs-Trigger

- Die erste Ansicht soll Audiosignale im Browser berechnen oder Projektdateien dort prüfen. Die
  Chorus-Simulation gehört nicht dazu. Dann ist zu entscheiden, ob TypeScript, gemeinsamer Go-Code als
  WebAssembly oder das Go-Programm rechnet.
- Eine Ansicht braucht eine weitere ausgelieferte Bibliothek.
- Derselbe Quellstand ergibt auf zwei Rechnern verschiedene Bündel.
- Eine neue Hauptversion von Svelte verlangt eine Umstellung der Quellen.

## Geschichte

| Datum | Ereignis | Verweis |
|---|---|---|
| 2026-12-31 | Proposed | — |
| 2026-12-31 | Accepted | — |

Nach `Accepted` wird diese Datei **nicht mehr inhaltlich überschrieben**.
Spätere Korrekturen oder Schärfungen entstehen als neue ADR mit
`Supersedes` (Baseline-Regelwerk `modul-04-adrs.md`
§Hard Rule für Accepted-ADRs).
