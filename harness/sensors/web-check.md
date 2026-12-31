# `make web-check` und `make web-bundle-check` — halten die Web-Oberfläche

## Vertrag

`make web-check` ist rot, wenn die Quellen unter `src/adapters/driving/web/ui` einen
ausgeschlossenen Namen enthalten, einen Typfehler oder eine Warnung von Svelte haben oder
ein Komponententest scheitert.

`make web-bundle-check` ist rot, wenn ein neuer Bau andere Dateien ergibt als das
eingecheckte Bündel unter `src/adapters/driving/web/dist`. Rot ist auch ein Bau, dessen
Module oder Dateien nicht aus `ui` stammen, etwa aus einem höher gelegenen `node_modules`,
oder zum Browsertest gehören.
Die Gegenproben dazu hält `tools/harness/web-bau.test.mjs`.

Beide sind rot, wenn `package.json`, Lockfile und installierte Pakete nicht zusammenpassen.
Sie laden nichts nach. Vorher laufen [`make environment-check`](environment-check.md) und
[`make pin-check`](pin-check.md), auch beim Einzelaufruf.

Festlegung: `SPEC-119` in [`spec/specification.md`](../../spec/specification.md) §7.
Gebundene Anforderung: `LH-FA-156`.

## Voraussetzung und Ablauf

Node und pnpm sind Voraussetzungen des Hosts, ihre Versionen stehen in `web.mk`. Das Inventar
führt beide als optional, weil reiner Go-Code sie nicht braucht. Fehlt eines, bricht
`make gates` in diesen Prüfungen ab.

| Schritt | Aufruf | Netz |
|---|---|---|
| Pakete nach einem Klon oder nach geändertem Lockfile installieren | `make web-install` | ja |
| Oberfläche geändert: Bündel neu bauen und mit einchecken | `make web-bundle` | nein |
| Paket in `package.json` geändert: Lockfile anpassen, dann installieren | `make web-lock web-install` | ja |

- pnpm läuft nur über diese Targets. Seine Einstellungen stehen in
  `src/adapters/driving/web/ui/pnpm-workspace.yaml`, die des Benutzers gelten nicht,
  auch nicht `~/.npmrc`. Zugelassen sind nur die Einstellungen aus der Liste in
  `tools/harness/web-installation.mjs`. Jede andere, etwa `overrides`, und eine Datei
  `.pnpmfile.*` sind ein Befund.
- Kein Paket führt ein Installationsskript aus. Verlangt eines danach, bricht die
  Installation ab.
- `make web-install` löscht `node_modules` und legt es neu an. Scheitert der Lauf, fehlen die
  Pakete, und die Prüfungen sind rot.
- `make web-lock` und `make web-install` lassen nur Fassungen zu, die mindestens 14 Tage
  veröffentlicht sind. Ausnahmen stehen mit genauer Fassung unter `minimumReleaseAgeExclude`.
  Wer ein Paket anhebt, passt sie an oder entfernt sie.
- `svelte-check` prüft Svelte-Dateien mit TypeScript 7 über `@sveltejs/ts-content-mapper`,
  eingetragen in `tsconfig.json`. Es nennt diese Unterstützung experimentell. Ohne den Eintrag
  bricht es ab.
- Jedes Paket im Lockfile stammt aus der npm-Registry und trägt eine Prüfsumme.

## Ausgeschlossene Namen

Die Liste steht in
[ADR-0006](../../docs/plan/adr/0006-technik-der-web-oberflaeche.md),
die Ausdrücke stehen in `tools/harness/web-suche.mjs`. Dazu kommen:

- `createRawSnippet`, weil es wie `{@html}` Text als HTML einsetzt
- jede Einbindung, die weder ein Paket aus `package.json` noch eine Datei unter `ui` nennt,
  in Skripten, CSS und `vite.config.ts`
- jedes Node-Modul und `@playwright/test`. Unter `ui/browsertest` darf `umgebung.ts`
  `@playwright/test`, `node:child_process` und `node:net` einbinden, `playwright.config.ts` nur
  `@playwright/test`
- jede Einbindung zwischen dem Browsertest und den übrigen Quellen. Den Browsertest im Bündel
  lehnt auch der Bau ab.
- `import.meta.glob`, weil die Suche seine Muster nicht auflöst
- `@import` in CSS. Ein Skript bindet CSS mit `import` ein.
- ein Stilblock innerhalb eines Elements, weil die Content Security Policy ihn sperrt. Die
  Suche erkennt ihn daran, dass er nicht am Zeilenanfang steht.
- `@ts-ignore`, `@ts-nocheck`, `@ts-expect-error`, `svelte-ignore`, `warningFilter`, `onwarn`
  und eine Datei `svelte.config.*`, weil sie Befunde unterdrücken können

Komponententests heißen `src/**/*.test.ts`, Browsertests `browsertest/*.pw.ts`. Eine Testdatei
mit anderem Namen oder Ort ist ein Befund, weil kein Testläufer sie fände. Die Tests im Browser
prüft `make web-check` nur auf Typfehler und diese Regeln.

`tools/harness/web-pruefungen.test.mjs` hält die Gegenproben dazu und läuft in
`make web-check` mit.

## Eingebettete Dateien

Full nimmt das Bündel mit `embed` auf. Die Go-Tests in
`src/adapters/driving/web/seite_test.go` laufen in `make test` ohne Node und sind rot, wenn

- HTML oder SVG des Bündels etwas außerhalb der Liste erlaubter Elemente und Attribute enthält,
- CSS eine Funktion wie `url()` oder eine Regel mit `@` enthält. Braucht eine Ansicht eine davon,
  wird sie im Test einzeln zugelassen,
- eine Datei nicht mit dem erwarteten Inhaltstyp, `nosniff` und der Content Security Policy
  ausgeliefert wird,
- der Lizenzhinweis von Svelte fehlt,
- der Zugang trotz fehlender Pflichtdatei startet.

Eine neue Dateiendung braucht ihren Inhaltstyp in `src/adapters/driving/web/seite.go`.

## Grenze — was das Grün nicht abdeckt

1. **Verhalten im echten Browser.** Die Komponententests laufen in einer nachgebildeten Seite.
   Das echte prüft [`make browser-check`](browser-check.md).
2. **Zusammengesetzte Namen.** Die Suche liest Text und nur Dateien unter `ui`. Ein Treffer in
   einem Kommentar zählt mit. Nicht erkannt werden `style`
   als Kurzform `{style}` oder in gespreizten Attributen, ein Stilblock am Zeilenanfang in
   einem Element und eine Einbindung mit Kommentar vor dem Namen.
3. **Inhalt der installierten Pakete.** Verglichen werden Lockfile und Fassungen. Die
   Prüfsummen prüft pnpm beim Holen. Eine spätere Änderung an einer Datei fällt nicht auf.
4. **Pakete anderer Plattformen.** Fehlt ein Paket mit Angabe zur Plattform, ist das kein
   Befund. Braucht es der Rechner selbst, scheitert der Bau.
5. **Neue ausgelieferte Bibliothek.** Kein Gate meldet sie. `dist/lizenzen.txt` nennt jedes
   Paket, dessen Code im Bündel steht, das Review prüft die Änderung.
6. **Ausgelassene Tests.** `skip` in einem Komponententest ist kein Befund.
7. **Gelockerte Einstellungen.** Eine schwächere `tsconfig.json` oder `vite.config.ts` meldet
   kein Gate, das prüft das Review.
8. **Adressen im JavaScript des Bündels.** Die Laufzeit von Svelte enthält selbst welche als
   Text. Fremde Verbindungen sperrt der Browser über die Content Security Policy.

## Ausgänge

| Exit | Bedeutung |
|---|---|
| 0 | Kein Befund |
| ungleich 0 | Befund, fehlendes Werkzeug oder unpassende Installation, die Meldung nennt die Abhilfe |

## Bindung

[ADR-0006](../../docs/plan/adr/0006-technik-der-web-oberflaeche.md) ·
[ADR-0008](../../docs/plan/adr/0008-pnpm-als-paketmanager.md) · `SPEC-119` · `LH-FA-156`
