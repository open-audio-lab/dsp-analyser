# `make web-check` und `make web-bundle-check` — halten die Web-Oberfläche

## Vertrag

`make web-check` ist rot, wenn die Quellen unter `src/adapters/driving/web/ui` einen
ausgeschlossenen Namen enthalten, einen Typfehler oder eine Warnung von Svelte haben oder
ein Komponententest scheitert.

`make web-bundle-check` ist rot, wenn ein neuer Bau andere Dateien ergibt als das
eingecheckte Bündel unter `src/adapters/driving/web/dist`. Rot ist auch ein Bau, dessen
Module oder Dateien nicht aus `ui` stammen, etwa aus einem höher gelegenen `node_modules`.

Beide sind rot, wenn `package.json`, Lockfile und installierte Pakete nicht zusammenpassen.
Sie laden nichts nach. Vorher laufen [`make environment-check`](environment-check.md) und
[`make pin-check`](pin-check.md), auch beim Einzelaufruf.

Festlegung: `SPEC-119` in [`spec/specification.md`](../../spec/specification.md) §7.
Gebundene Anforderung: `LH-FA-156`.

## Voraussetzung und Ablauf

Node und npm sind Voraussetzungen des Hosts, ihre Versionen stehen in `web.mk`. Das Inventar
führt beide als optional, weil reiner Go-Code sie nicht braucht. Fehlt eines, bricht
`make gates` in diesen Prüfungen ab.

| Schritt | Aufruf | Netz |
|---|---|---|
| Pakete nach einem Klon oder nach geändertem Lockfile installieren | `make web-install` | ja |
| Oberfläche geändert: Bündel neu bauen und mit einchecken | `make web-bundle` | nein |
| Paket in `package.json` geändert: Lockfile anpassen, dann installieren | `make web-lock web-install` | ja |

- npm läuft nur über diese Targets und führt keine Installationsskripte der Pakete aus.
- Die Fassungen der direkten Pakete legt `package.json` fest. Für deren Abhängigkeiten wählt
  `make web-lock` nur Fassungen, die mindestens 14 Tage veröffentlicht sind. Vorhandene
  Einträge bleiben, solange sie passen. Ohne Lockfile wählt npm alle neu.
- Jeder Eintrag im Lockfile zeigt auf das Archiv seines Namens und seiner Fassung in der
  npm-Registry und trägt eine Prüfsumme. `overrides` in `package.json` ist ein Befund.

## Ausgeschlossene Namen

Die Liste steht in
[ADR-0006](../../docs/plan/adr/0006-technik-der-web-oberflaeche.md),
die Ausdrücke stehen in `tools/harness/web-suche.mjs`. Dazu kommen:

- `createRawSnippet`, weil es wie `{@html}` Text als HTML einsetzt
- `@import` in CSS, weil der Bau die Herkunft solcher Dateien nicht prüft. Ein Skript bindet
  CSS mit `import` ein.
- `{style}` als Attribut und ein Stilblock innerhalb eines Elements, weil die Content
  Security Policy beide sperrt. Der Stilblock einer Komponente steht am Zeilenanfang.
- `@ts-ignore`, `@ts-nocheck`, `@ts-expect-error`, `svelte-ignore`, `warningFilter`, `onwarn`
  und eine Datei `svelte.config.*`, weil sie Befunde unterdrücken können

`tools/harness/web-pruefungen.test.mjs` hält die Gegenproben dazu und läuft in
`make web-check` mit.

## Grenze — was das Grün nicht abdeckt

1. **Verhalten im echten Browser.** Die Komponententests laufen in einer nachgebildeten Seite.
2. **Zusammengesetzte Namen.** Die Suche liest Text und nur Dateien unter `ui`. Ein Treffer in
   einem Kommentar zählt mit. `style` in gespreizten Attributen erkennt sie nicht.
3. **Inhalt der installierten Pakete.** Verglichen werden Fassung und die Prüfsumme, die npm
   bei der Installation geprüft und vermerkt hat. Eine spätere Änderung an einer Datei fällt
   nicht auf.
4. **Pakete anderer Plattformen.** Ein fehlendes optionales Paket ist kein Befund. Braucht es
   der Rechner selbst, scheitert der Bau.
5. **Neue ausgelieferte Bibliothek.** Kein Gate meldet sie. `dist/lizenzen.txt` nennt jedes
   Paket, dessen Code im Bündel steht, das Review prüft die Änderung.
6. **Nicht gelaufene Tests.** `skip` ist kein Befund. Als Test gelten Dateien mit `.test.` oder
   `.spec.` vor der Endung.
7. **Gelockerte Einstellungen.** Eine schwächere `tsconfig.json` oder `vite.config.ts` meldet
   kein Gate, das prüft das Review.

## Ausgänge

| Exit | Bedeutung |
|---|---|
| 0 | Kein Befund |
| ungleich 0 | Befund, fehlendes Werkzeug oder unpassende Installation, die Meldung nennt die Abhilfe |

## Bindung

[ADR-0006](../../docs/plan/adr/0006-technik-der-web-oberflaeche.md) · `SPEC-119` · `LH-FA-156`
