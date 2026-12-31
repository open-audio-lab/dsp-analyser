# Review-Report: wave-fundament-und-adr-0006, dritter Lauf — 2026-12-31

**Review-Art:** Plan und Design — Nachprüfung von Y-1 bis Y-8, vollständige Prüfung der neu geschriebenen ADR und
des neuen Slice, Folgefehler in den übrigen Plänen.

**Gegenstand:** nicht committeter Arbeitsbaum auf `main` über `f42ce29`: `wave-fundament` mit sieben Slices,
Roadmap,
[ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md),
[ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) (nur Zeitpunkte) und
ADR-Index. Vorlauf: `docs/reviews/2026-12-31-wave-fundament-und-adr-0006-r2.md`.

**Skill:** `.harness/skills/reviewer.md` @ `cf010e7` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-31

> **Zitier-Form** *(dieser Block bleibt stehen — er ist Norm, kein
> Ausfüll-Hinweis; die `<Platzhalter>` darin sind Formbeispiele)*. Dieser
> Report friert ein; was er zitiert, bewegt sich
> weiter. Deshalb: **Kennung, nicht Adresse** — `slice-<Kennung>` statt seines
> Lifecycle-Pfads, `make <target>` statt eines Links auf die Sensor-Datei, eine
> Baseline-Stelle als **Tag + Pfad in Inline-Code** statt als Link
> (`v<X.Y.Z>` · `regelwerk/<datei>.md` §<Abschnitt>). Der vendored Baum trägt
> genau einen Tag; der Sprung löscht den alten, und ein Link darauf färbt beim
> nächsten Bump ein Artefakt rot, das niemand mehr anfassen darf. Ein `pfad`-Feld
> auf den **geprüften Gegenstand** ist davon nicht betroffen — es zitiert den
> Stand des Laufs und darf ihn festhalten (`v<X.Y.Z>` ·
> `regelwerk/grundlagen-harness-dateien.md` §harness/README.md als
> Einstiegspunkt — diese Zeile ist selbst ein Beispiel der Form).

**Eingangs-Kontext** (die Verträge, gegen die geprüft wurde — ohne
diese Liste ist der Lauf nicht reproduzierbar):

- LH-FA-156, LH-RB-01 bis LH-RB-04, SPEC-067, SPEC-068, SPEC-099, SPEC-103, SPEC-112, `AGENTS.md` §3
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) bis [ADR-0005](../plan/adr/0005-solid-nahes-lint-profil.md)
- Quelltext und Dokumentation von Svelte 5.64.0, Vite 8.4.6, SvelteKit 3.7.0, svelte-check 4.8.2, Vitest 5.1.2 und
  create-vite 9.4.2, die aktuellen Fassungen vom 2026-12-31

---

## Status der Befunde aus dem Vorlauf

| ID | Status | Beleg |
|---|---|---|
| Y-1 | behoben | [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) · Option C nennt „ein einzelnes gepinntes Programm ohne Node“. Der falsche Trigger ist entfallen |
| Y-2 | behoben | `slice-fundament-importregeln` · „eine verbotene Kante je Zeile beider“ |
| Y-3 | behoben | `slice-fundament-core` · „Testdateien unter `src/bootstrap`“ und „ein nicht gelistetes Fremdmodul“ |
| Y-4 | behoben | `slice-fundament-web-sitzung` · Bindefehler, bestehende Sitzung und alle drei Nachträge in SPEC-067 stehen in der DoD |
| Y-5 | behoben | `slice-fundament-startseite` · „gilt mit Test auch für die ausgelieferten Dateien“ |
| Y-6 | behoben | [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) · „rechnet“ „nach der Formel in“ SPEC-068 |
| Y-7 | behoben | Roadmap · „vor dem Abschluss des Pegelmoduls“, Zeitpunkte in [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) angepasst |
| Y-8 | behoben | `slice-fundament-web-sitzung` · „mit dem Hinweis, dass die Seite noch fehlt“ |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| Z-1 | LOW | Die Aussage zum ausgelieferten Fremdcode stimmt mit den Vorgaben von Vite nicht. Vite fügt jedem Einstieg über `index.html` ein eigenes Skript für das Vorladen hinzu, solange es nicht abgeschaltet ist. Nach dem folgenden Satz der ADR bräuchte dieser Code eine eigene ADR. Nach der Annahme ist der Wortlaut fest | [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) §Entscheidung, Vite-Doku `build.modulePreload` | `docs/plan/adr/0006-technik-der-web-oberflaeche.md` · „Ausgeliefert wird neben eigenem Code nur die Laufzeit von Svelte“ | nein | Regel widerspricht Werkzeugvorgabe |
| Z-2 | LOW | Feste Stilattribute und `css="injected"` in Komponenten verletzen die Content Security Policy, keine Fitness Function erkennt sie. Der Go-Test liest nur HTML und CSS, die Komponente liegt aber als Text im JavaScript. In der Gegenprobe galt das feste Stilattribut in Chromium trotz Meldung, in Firefox nicht. `slice-fundament-startseite` führt es als Risiko und prüft von Hand, für spätere Ansichten gibt es keine Prüfung | [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) „Skripte und Stile stehen nur in eigenen Dateien“ | `docs/plan/adr/0006-technik-der-web-oberflaeche.md` · „Die eigenen Quellen enthalten keinen der ausgeschlossenen Namen“ | nein; Gegenprobe 1 | Regel ohne Prüfung |
| Z-3 | LOW | Es fehlt der Weg, auf dem das Lockfile entsteht und aktualisiert wird. Das vorgesehene Target installiert nur, was schon darin steht, und nur dieses Target darf Netz brauchen. Den direkten Aufruf von npm sperrt der Command-Guard. Die ADR verlangt, jede Aktualisierung zu prüfen, ohne dass ein Weg dafür geplant ist | [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) §Entscheidung „Pakete“, SPEC-103 | `docs/plan/planning/in-progress/slice-fundament-web-werkzeuge.md` · „Nur dieses Target braucht Netz“ | nein | DoD nicht wörtlich erfüllbar |
| Z-4 | LOW | Die ADR verlangt, dass der Slice jedes weitere Paket für Bau und Prüfung mit Zweck nennt. Der Slice nennt keines. Komponententests mit Vitest brauchen eine nachgebildete Seite, etwa jsdom, das nach Svelte-Doku eigens zu installieren ist | [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) „nennt der Slice mit Zweck“ | `docs/plan/planning/in-progress/slice-fundament-web-werkzeuge.md` · „Quellen, `package.json`, Lockfile“ | nein | Pflichtangabe fehlt |
| Z-5 | LOW | Der Slice darf nach `slice-fundament-importregeln` starten, also vor `slice-fundament-core`. Dann entsteht mit der Svelte-Komponente Produktcode vor dem Slice, den die Welle als ersten nennt. Die Aussage „Vorher entsteht nur Testcode“ gilt nur für Go | `wave-fundament` §1 | `docs/plan/planning/wave-fundament.md` · „Vorher entsteht nur Testcode“ und `docs/plan/planning/in-progress/slice-fundament-web-werkzeuge.md` · „`slice-fundament-importregeln` liegt in `done/`“ | nein | Reihenfolge widerspricht Wellenziel |
| Z-6 | LOW | Das Bündel verteilt die Laufzeit von Svelte unter MIT-Lizenz, deren Hinweis jeder Kopie beizulegen ist. Weder ADR noch Slices nennen ihn. Vite erzeugt die Datei nur auf Wunsch und legt sie unter `.vite/` ab. `embed` lässt Namen mit führendem Punkt in einem Verzeichnis aus | Lizenz von Svelte, Vite-Doku `build.license` | `docs/plan/adr/0006-technik-der-web-oberflaeche.md` · „Ausgeliefert wird neben eigenem Code nur die Laufzeit von Svelte“ | nein | Folgepflicht fehlt |
| Z-7 | INFO | Drei Hinweise. svelte-check 4.8.2 lässt TypeScript 7.1 zu, das Risiko im Slice ist nach heutigem Stand entfallen. „Das Go-Modul lässt sich ohne Node bauen“ ist erst nach der Einbettung in `slice-fundament-startseite` aussagekräftig, dort steht die Probe nicht. Der Command-Guard sperrt npm und npx schon, `node` nicht | Maintainability | `docs/plan/planning/in-progress/slice-fundament-web-werkzeuge.md` · „eine ältere Hauptversion von TypeScript“ | nein | Hinweis |

## Beurteilung der ADR

- **Svelte:** Die Laufzeit setzt feste Vorlagen über `innerHTML` ein, Nutztexte nicht. Quelltext und Gegenprobe
  bestätigen das.
- **Content Security Policy:** Sie verträgt sich mit Svelte, solange Z-2 beachtet wird. Berechnete Stile,
  Übergänge, Ereignisse und Stile in eigener Datei wirkten in beiden Browsern.
- **Vite:** Ressourcen bis 4 KiB bettet es als Vorgabe ein, `build.assetsInlineLimit` mit 0 schaltet das ab. Die
  Vorgabe der ADR ist damit erfüllbar.
- **SvelteKit:** Das Contra trifft zu. Kit trägt Prüfsummen für sein Startskript bei vorab erzeugten Seiten selbst in
  ein `meta`-Element ein. Dort wirkt `frame-ancestors` nicht, und die Kopfzeile von Go bräuchte dieselbe Freigabe.
- **npm:** Svelte, Vite, das Svelte-Plugin, svelte-check, Vitest und TypeScript führen selbst kein
  Installationsskript. Node 22.18.0 erfüllt die Vorgaben dieser Pakete. Mittelbare Pakete sind nicht geprüft.
- **Alternativen:** fair dargestellt. Komponententests gehören nicht zur Vite-Vorlage für Svelte, die Typprüfung
  schon. Das ändert die Abwägung nicht.
- **Widersprüche:** keiner zu SPEC-067, SPEC-068, LH-RB-02, LH-RB-03 und den angenommenen ADRs. Die Regel zum
  Paketmanager in `AGENTS.md` §3.1 zieht der Slice nach.

## Beurteilung von slice-fundament-web-werkzeuge

Der Slice hält drei Liefer-Punkte und ist einzeln lieferbar. Er ist neben `slice-fundament-core` der größte der
Welle, die Teilung ist als Rückführung benannt. Die Ausnahmen für `node_modules` decken git, Go, `a-check` und
`d-check` ab. Die `ignore`-Direktive in `go.mod` ist dokumentiert.

## Gegenproben

Alle Läufe außerhalb des Repos. Pakete kamen als Archive mit geprüfter Prüfsumme, ohne Paketmanager.

| Nr. | Fall | Ergebnis |
|---|---|---|
| 1 | Komponente mit dem Compiler von Svelte 5.64.0 übersetzt, Laufzeit ungebündelt, Content Security Policy der ADR als Kopfzeile, Chromium 159 und Firefox 162 | Berechneter Stil, Übergang, Klick und Stil in eigener Datei wirken. Text mit `<img onerror>` bleibt Text. `eval` gesperrt. `css="injected"` wirkt in keinem Browser. Festes Stilattribut: Meldung in beiden, wirksam nur in Chromium |
| 2 | Dieselbe Komponente in zwei Verzeichnissen übersetzt | gleiche Klassennamen, wenn der Pfad zur Projektwurzel gleich ist, sonst andere |
| 3 | `a-check` v0.27.0 mit `coverage: fail`, Go-Datei in `node_modules` | ohne Ausnahme `layer-unassigned`, Exitcode 1. Mit Ausnahme Exitcode 0 |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `docs/plan/planning/` | Befunde Z-3 bis Z-5 und Z-7. Roadmap, `slice-fundament-geruest`, `slice-fundament-importregeln`, `slice-fundament-linter`, `slice-fundament-core`, `slice-fundament-web-sitzung` und `slice-fundament-startseite` geprüft, ohne eigenen Befund |
| `docs/plan/adr/` | Befunde Z-1, Z-2 und Z-6. [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) und ADR-Index geprüft, ohne Befund |
| `spec/`, `harness/`, `AGENTS.md` | unverändert, nur als Maßstab gelesen |

Nicht geprüft: ein Bau mit Vite und seine Wiederholbarkeit, auch zwischen amd64 und arm64, Läufe von svelte-check,
Vitest und npm, mittelbare Pakete, Verhalten von Go. Die Aussage, dass der Auftraggeber Svelte in anderen Projekten
einsetzt, ist aus dem Repo nicht belegbar.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 0 |
| LOW | 6 |
| INFO | 1 |

Alle acht Befunde des Vorlaufs sind behoben.

**Finding-Klassen dieses Laufs:** Regel widerspricht Werkzeugvorgabe · Regel ohne Prüfung · DoD nicht wörtlich
erfüllbar · Pflichtangabe fehlt · Reihenfolge widerspricht Wellenziel · Folgepflicht fehlt

## Verdikt

**[ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) annehmbar:** ja. Z-1, Z-2 und Z-6 betreffen ihren
Wortlaut, der nach der Annahme fest ist, und gehören deshalb vorher erledigt.

**Welle startklar:** ja, sobald die ADR angenommen ist. Z-3 bis Z-5 sind vor dem Start von
`slice-fundament-web-werkzeuge` zu klären, nicht vor dem Start der Welle.

**Merge-blockierend:** nein.

**Übergabe:** Z-1, Z-2 und Z-6 gehen an den Architect, Z-3 bis Z-5 an den Planner. Der Report ist ein Lauf-Beleg und
ersetzt keine Verifikation gegen die Anforderungen.
