# Review-Report: wave-fundament-und-adr-0006, zweiter Lauf — 2026-12-31

**Review-Art:** Plan und Design — Nachprüfung von X-1 bis X-23 und erneute Prüfung des ganzen Gegenstands.

**Gegenstand:** nicht committeter Arbeitsbaum auf `main` über `f42ce29`: `wave-fundament`,
`slice-fundament-geruest`, `slice-fundament-importregeln`, `slice-fundament-linter`, `slice-fundament-core`,
`slice-fundament-web-sitzung`, `slice-fundament-startseite`, Roadmap,
[ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) und ADR-Index.
Vorlauf: `docs/reviews/2026-12-31-wave-fundament-und-adr-0006.md`.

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

- wie im Vorlauf, dazu LH-FA-24.a. `spec/`, `AGENTS.md`, `harness/` und die ADRs 1 bis 5 sind unverändert
- Begründungen des Auftraggebers zu X-1, X-3, X-4, X-9, X-16 und X-22, eigenständig beurteilt

---

## Status der Befunde aus dem Vorlauf

| ID | Status | Beleg |
|---|---|---|
| X-1 | behoben | `slice-fundament-geruest` · „Dieser Slice enthält deshalb nur Testcode“. Der erste Produktcode entsteht in `slice-fundament-core`, dessen Start Importregeln und Linter in `done/` verlangt. Die Core-Prüfung kommt im selben Slice. Der Wortlaut der ADRs ist erfüllt |
| X-2 | behoben | `slice-fundament-core` · „entsteht nach“ mit Verweis auf `slice-fundament-web-sitzung`, dort „entsteht in Full“ |
| X-3 | anders gelöst, vertretbar | Beide Teile halten drei Liefer-Punkte und zwei Schichten. Die drei Prüfungen stehen in der DoD von `slice-fundament-startseite`. Hinweis Y-8 |
| X-4 | behoben | `slice-fundament-web-sitzung` · alle sechs Regeln stehen in Liefer-Punkt 2 und 3. Der Abbruch ohne Terminal passt zu „interaktiven Terminal“ in SPEC-067. Reste in Y-4 und Y-5 |
| X-5 | behoben | `slice-fundament-importregeln` · „setzt `coverage: fail`“ und „dazu ein Paket ohne Schicht“ |
| X-6 | behoben | Roadmap · „WAV lesen mit Ratengrenze am Eingang“ |
| X-7 | behoben | Roadmap · „Audioblock mit allen Feldern aus“ SPEC-002 |
| X-8 | behoben | [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) · „Die Modellkurve der“ und „Die Chorus-Simulation gehört nicht dazu“ (Umbruch im Original). Rest in Y-6 |
| X-9 | anders gelöst, vertretbar | Roadmap · „Mit der Erprobung der Typprüfung ist über“. Typprüfung und Entscheidung liegen jetzt in der Welle mit dem ersten Rechencode. Rest in Y-7 |
| X-10 | behoben | `slice-fundament-core` · `src/adapters/driving/cli` mit Erweiterung für Full |
| X-11 | behoben | `slice-fundament-core` · „Bau und Tests von Core laufen mit `CGO_ENABLED=0`“ |
| X-12 | behoben | `slice-fundament-startseite` nennt SPEC-068 und grenzt „Einrichten“ ab |
| X-13 | behoben | `slice-fundament-core` · „Exitcode 2 nach“ |
| X-14 | behoben | `slice-fundament-core` nennt SPEC-023, SPEC-052, ARC-002, ARC-012, Sensor-Seite und Werkzeugtabelle |
| X-15 | behoben | `slice-fundament-geruest` · Doku-Update nennt beide Sensor-Dateien, `harness/README.md` und beide README |
| X-16 | behoben | `wave-fundament` · „Alle Slices aus §4“, „Go ist in der gepinnten Version installiert“, ADR zur Oberfläche als Startbedingung |
| X-17 | behoben | `slice-fundament-geruest` · „bleibt es bei der installierten, lädt nichts nach“ |
| X-18 | teilweise | Option C ist ergänzt, ihr Gegenargument ist sachlich falsch, siehe Y-1 |
| X-19 | behoben | [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) · „Für den“ Browsertest „gilt das nicht“, dazu ein Trigger |
| X-20 | behoben | [ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) · alle vier Namen stehen in der Verbotsliste |
| X-21 | behoben | Roadmap · „Vertragstest des Ports“ und „Dateianalyse über die CLI“ |
| X-22 | behoben | Reihe mit a-check v0.27.0 wiederholt, Gegenprobe 1 |
| X-23 | unverändert | Hinweis ohne erwartete Aktion |

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| Y-1 | MEDIUM | Das Gegenargument zu Option C trifft nicht zu. TypeScript 7.1.2 liegt je Plattform als eine statisch gelinkte Datei vor. Sie prüfte in der Gegenprobe JavaScript mit Typangaben in Kommentaren ohne Node, ohne Paketmanager und ohne Netz und meldete einen Tippfehler im Feldnamen. Zu pinnen ist damit ein Programm wie bei golangci-lint. Auf derselben Annahme beruht der Trigger zu Node. Nach der Annahme stünde die Abwägung gegen den Hauptnachteil der gewählten Option fest auf einer falschen Aussage | `v7.2.0` · `regelwerk/modul-04-adrs.md` §Kernidee und §Ziel-Form: ADR (MADR) | `docs/plan/adr/0006-technik-der-web-oberflaeche.md` · „ein Typprüfer samt Laufzeit ist zu pinnen“ und „Der Browsertest bringt Node oder eine vergleichbare Laufzeit ohnehin mit“ | nein; Gegenproben 2 und 3 | Abwägung auf falscher Tatsache |
| Y-2 | LOW | „Je Zeile der Tabelle eine verbotene Kante“ ist für `src/bootstrap` nicht erfüllbar, weil dort jede projektinterne Abhängigkeit zulässig ist. Architektur §2 führt außerdem zwei Tabellen. Ob die Kanten zwischen den Diensten eine Gegenprobe brauchen, bleibt offen, die ADR verlangt ihre Prüfbarkeit ausdrücklich | [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md) „damit auch die Kanten zwischen den Diensten prüfbar sind“ | `docs/plan/planning/done/slice-fundament-importregeln.md` · „je Zeile der Tabelle eine verbotene“ | nein | DoD nicht wörtlich erfüllbar |
| Y-3 | LOW | Der Plan nennt keinen Ort für die beiden Core-Prüfungen. Liegen sie als Go-Programm außerhalb der Schichten, färbt `coverage: fail` den Lauf rot. Es fehlt auch die Gegenprobe für ein nicht gelistetes Fremdmodul, das die Fitness Function neben den Adaptern nennt | [ADR-0002](../plan/adr/0002-trennung-von-core-und-full.md) §Fitness Function | `docs/plan/planning/done/slice-fundament-core.md` · „Erlaubnisliste und Prüfungen“ | nein; Gegenprobe 4 | Plan der Prüfung unvollständig |
| Y-4 | LOW | Der Slice legt Verhalten fest, das SPEC-067 nicht enthält, und trägt nur einen Teil davon nach. Es fehlen der Status 403 bei fehlendem Origin, der Exitcode ohne Terminal und die Angabe, welcher Datenstrom als Terminal zählt. Ohne Prüfung bleiben der Bindefehler aus SPEC-067 und die Probe aus SPEC-068, dass die Sitzung nach erneutem Code gültig bleibt | SPEC-052, SPEC-067, SPEC-068 | `docs/plan/planning/in-progress/slice-fundament-web-sitzung.md` · „dazu das Verhalten ohne Terminal in SPEC-067“ | nein | Festlegung nicht in der Spezifikation |
| Y-5 | LOW | Host, `no-store` und fehlende CORS-Freigabe gelten nach SPEC-067 auch für die Seite. Geprüft werden sie im Slice davor, in dem es noch keine statischen Routen gibt. Die DoD der Startseite wiederholt sie nicht, eine am Schutz vorbei registrierte Dateiroute fiele nicht auf | SPEC-067 „auf allen Routen“ | `docs/plan/planning/open/slice-fundament-startseite.md` · „Go-Tests ihrer Fitness Function laufen in `make gates`“ | nein | Prüfung vor dem Prüfling |
| Y-6 | LOW | Die Modellkurve hängt nach SPEC-068 zusätzlich von Phase und Beginn des Referenzintervalls ab, beide übernimmt die Ansicht aus dem Befund. Die ADR nennt nur Grundverzögerung, Tiefe und Rate. Sie schärft SPEC-068 damit enger als deren Formel | SPEC-068 §Chorus-Vergleich | `docs/plan/adr/0006-technik-der-web-oberflaeche.md` · „aus Grundverzögerung, Tiefe und Rate“ | nein | ADR verkürzt Spezifikation |
| Y-7 | LOW | „Vor dem Abschluss der Welle“ lässt zu, dass das Pegelmodul in `done/` liegt, bevor das Zahlenformat entschieden ist. Die ADR datiert ihre Prüfungen außerdem auf den ersten Produktcode, der nach dem neuen Schnitt schon in `slice-fundament-core` entsteht. Darunter ist die Prüfung auf `GOAMD64=v1` | [ADR-0003](../plan/adr/0003-wiederholbare-berechnung.md) §Fitness Function | `docs/plan/planning/in-progress/roadmap.md` · „vor dem Abschluss der Welle“ | nein | Vorbedingung zu spät gebunden |
| Y-8 | INFO | Nach `slice-fundament-web-sitzung` nennt das Programm eine Adresse, unter der keine Seite liegt, das README beschreibt den Befehl schon. Der Schnitt folgt eher der Schicht als dem Nutzen. Der Slice liefert aber eine eigenständig prüfbare Vertrauensgrenze und benennt die Lücke als Risiko | `v7.2.0` · `regelwerk/modul-05-planning-harness.md` §Ziel-Form: Slice | `docs/plan/planning/in-progress/slice-fundament-web-sitzung.md` · „Bis dahin liefert der Server keine Seite aus“ | nein | Hinweis |

## Beurteilung der Abweichungen

- **Reihenfolge (X-1):** trägt. Das Gerüst bringt Go-Pin und Targets vor dem Produktcode, das erfüllt die Pflicht
  früher als verlangt.
- **Schnitt der Oberfläche (X-3):** trägt, siehe Y-8. Der Sicherheitsteil passt so in eine eigene Review-Sitzung.
- **Kein Terminal (X-4):** trägt. Eine Umleitung in eine Datei legte den Startcode sonst in einem Log ab. Die
  Festlegung gehört vollständig in SPEC-067, siehe Y-4.
- **Zahlenformat (X-9):** trägt mit dem Vorbehalt aus Y-7. Die Entscheidung nach der Erprobung ist nachvollziehbar.
- **Startbedingung (X-16):** trägt. Die Closure hängt damit an keiner offenen Entscheidung mehr.

## Gegenproben

Alle Läufe außerhalb des Repos.

| Nr. | Fall | Ergebnis |
|---|---|---|
| 1 | Reihe der Importformen mit a-check v0.27.0, Skript des Auftraggebers, Binary prüfsummengleich zu dem im Vorlauf selbst bezogenen | 23.484 Schreibweisen, 301 zulässig, keine zulässige übersehen |
| 2 | `tsc` 7.1.2 für Linux amd64, Prüfsumme des Pakets stimmt, `PATH` leer, ohne Netz, Tippfehler in einem Feldnamen | statisch gelinkte ELF-Datei, Fehler TS2551 mit Zeile, Exitcode 2 |
| 3 | derselbe Aufruf, Feldname berichtigt | kein Fehler, Exitcode 0 |
| 4 | Go-Programm unter `tools/harness/` bei `coverage: fail` | `layer-unassigned`, Exitcode 1 |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `docs/plan/planning/` | Befunde Y-2 bis Y-5, Y-7, Y-8. `wave-fundament`, `slice-fundament-geruest` und `slice-fundament-linter` geprüft, ohne Befund |
| `docs/plan/adr/` | Befunde Y-1 und Y-6. Der ADR-Index ist geprüft, ohne Befund |
| `spec/`, `harness/`, `AGENTS.md` | unverändert, nur als Maßstab gelesen |

Start- und Closure-Trigger, Referenzrichtung, Vorlagentreue und die Bezüge der Dateien untereinander sind geprüft,
ohne Befund. Alle Slices halten drei Liefer-Punkte und höchstens zwei Schichten. `slice-fundament-core` bleibt an der
Grenze, die Teilung ist mit richtiger Reihenfolge benannt.

Nicht geprüft: Verhalten von Go, darunter der Bau eines Moduls nur mit Testcode und die Typprüfung ohne Fremdmodul,
sowie das Verhalten der Browser. `tsc` lief nur an einer Probedatei auf amd64.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 6 |
| INFO | 1 |

Von 23 Befunden des Vorlaufs sind 19 behoben, 2 vertretbar anders gelöst, 1 ist teilweise behoben, 1 Hinweis bleibt
ohne erwartete Aktion.

**Finding-Klassen dieses Laufs:** Abwägung auf falscher Tatsache · DoD nicht wörtlich erfüllbar · Plan der Prüfung
unvollständig · Festlegung nicht in der Spezifikation · Prüfung vor dem Prüfling · ADR verkürzt Spezifikation ·
Vorbedingung zu spät gebunden

## Verdikt

**[ADR-0006](../plan/adr/0006-technik-der-web-oberflaeche.md) annehmbar:** noch nicht, Y-1 steht dagegen. Ob danach
Option F oder C gewählt wird, entscheidet der Auftraggeber.

**Welle startklar:** noch nicht, allein weil ihre Startbedingung die Annahme dieser ADR ist. Die Pläne selbst tragen
keinen blockierenden Befund.

**Merge-blockierend:** ja — Y-1, nur für die Annahme der ADR.

**Übergabe:** Findings gehen an den Planner, Y-1 an den Architect. Der Report ist ein Lauf-Beleg und ersetzt keine
Verifikation gegen die Anforderungen.
