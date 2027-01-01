# Review-Report: slice-pegel-upload — 2027-01-01

**Review-Art:** Code — geprüft gegen Plan, Entscheidungen und Hard Rules, nicht gegen die DoD.

**Gegenstand:** Diff `8a19960..ed04c7c` mit Spezifikation (`f75f99b`) und Umsetzung (`ed04c7c`)

**Skill:** `.harness/skills/reviewer.md` @ `cf010e7` ·
**Modell:** claude-opus-5-6 · **Datum:** 2027-01-01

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

- Slice-Plan `slice-pegel-upload`, dazu `slice-pegel-auftrag` als Nachfolger
- Festlegung des Auftraggebers: Ablage unter `~/.cache/dsp-analyser`, Frist von 30 s ohne Daten
- [ADR-0001](../plan/adr/0001-schichten-und-go-pakete.md)
- [LH-FA-156](../../spec/lastenheft.md#lh-fa-156--lokale-web-gui-zur-dateianalyse) und
  [LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz)
- [SPEC-024](../../spec/specification.md#spec-024--lokale-datenhaltung),
  [SPEC-026](../../spec/specification.md#spec-026--betriebsgrenzen),
  [SPEC-039](../../spec/specification.md#spec-039--schutz-und-freigabe-am-eingang),
  [SPEC-052](../../spec/specification.md#spec-052--rückstau-abschluss-und-abbruch-am-driving-port) (Exitcodes),
  [SPEC-064](../../spec/specification.md#spec-064--schutzprüfung-vor-verarbeitung-nach-lh-qa-13),
  [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156),
  SPEC-117 und SPEC-124
- Architektur §3, §4 zur lokalen Websitzung und §6 zu ARC-019
- `AGENTS.md` §3
- Beobachtungen `BEO-GES/lesefrist-zu-kurz-fuer-upload`, `BEO-GES/probe-trifft-echten-bestand`,
  `BEO-GES/spezifikation-ergaenzung-widerspricht-bestand` und `BEO-GES/pruefung-laesst-umwege-offen`
- Report zu `slice-pegel-wav`

---

## Findings

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | MEDIUM | Liegt das Home-Verzeichnis auf NFS, gelingt das Aufräumen nie. (a) Das Aufräumen öffnet die Marke nur lesend und verlangt die exklusive Sperre. Linux setzt `flock` auf NFS als `fcntl`-Sperre um, und die verlangt eine zum Schreiben geöffnete Datei (`flock(2)`, Abschnitt NFS details). Fall: Das Programm stürzt während eines Uploads ab. Jeder weitere Start meldet SPEC-117, die Aufnahme bleibt dauerhaft liegen. (b) Beim geordneten Ende entfernt der Lauf die Marke, während er sie offen hält. Ein NFS-Client benennt sie dann in `.nfs…` um, das Entfernen des Verzeichnisses scheitert, und Strg+C endet mit Exitcode 1. Zurück bleibt ein Verzeichnis ohne Marke, das kein Start mehr anfasst. Eine Grenze für Dateisysteme nennt die Spezifikation nicht. | [SPEC-024](../../spec/specification.md#spec-024--lokale-datenhaltung), Plan §4 (Rückführung zur Sperre) | `src/adapters/driving/web/bereich.go` · „marke, err := wurzel.Open(markenname)“, „if err := entferneDatei(wurzel, markenname); err != nil“ | nein — kein NFS vorhanden, Sperre ersatzweise in P-2, Umbenennen aus bekanntem Verhalten von NFS | Aufräumen hängt an Eigenschaft des Dateisystems |
| F-2 | LOW | Scheitert das Entfernen beim geordneten Ende, liefert `Betreiben` einen Fehler, und die CLI endet mit SPEC-117 und Exitcode 1. SPEC-067 nennt für dieses Ende Exitcode 0 ohne Ausnahme, SPEC-024 regelt nur das Scheitern beim Start. Auch die Zeile zu SPEC-117 führt das gescheiterte Aufräumen nicht, obwohl SPEC-024 diesen Code dafür vorschreibt. | [SPEC-067](../../spec/specification.md#spec-067--lokale-browsersitzung-und-auftragssteuerung-nach-lh-fa-156), SPEC-117 | `spec/specification.md:11204` · „Es endet mit Exitcode 0“ (über den Zeilenumbruch), `spec/specification.md:12181` · „ist im Betrieb gestört oder bricht ab“, `src/adapters/driving/web/web.go` · „return errors.Join(err, dateien.schliesse())“ | ja — Probe P-2 | Zwei Stellen der Spezifikation uneinig über Inhalt |
| F-3 | LOW | Sechs Zusagen hält kein Test, der vorliegende Code ist jeweils richtig. (a) Die Marke erscheint erst mit bestehender Sperre: Legt der Lauf sie gleich unter ihrem Namen an, bleibt auch `TestGleichzeitigeStarts` grün. Genau das schützt ein startendes Programm vor dem Aufräumen. (b) Begrenztes Speichern: Schreibt die Annahme erst alles und vergleicht danach mit der Grenze, bleibt alles grün. (c) Der Besitzer eines Laufverzeichnisses. Ein Test braucht dafür einen zweiten Nutzer. (d) Das Entfernen eines nur halb eingerichteten Verzeichnisses. (e) Antworten 400 und 408 ohne Fehlertext, geprüft ist nur 507. (f) Geordnetes Ende mit SIGTERM, das der neue Satz in SPEC-067 zusagt. | `AGENTS.md` §3.8, Plan §3, [LH-QA-13](../../spec/lastenheft.md#lh-qa-13--sicherheit-und-datenschutz) | `src/adapters/driving/web/bereich.go` · „rohmarke = markenname“, „!angaben.IsDir() \|\| !eigen(angaben)“, „entferneDatei(b.ablage, b.name), b.gibFrei()“, `src/adapters/driving/web/upload.go` · „io.LimitReader(inhalt, grenze)“, „Übertragung ist unvollständig“, `src/bootstrap/full/full.go` · „syscall.SIGTERM, syscall.SIGHUP“ | ja — Probe P-3 | Test hält neue Zusage nur zum Teil |
| F-4 | LOW | Der Kommentar begründet die Prüfung mit einem Konjunktiv über den Fall ohne sie. Die Zusage davor ist vollständig, deshalb nicht HIGH. | `AGENTS.md` §3.7 | `src/adapters/driving/web/bereich.go` · „sonst könnten sie Verzeichnisse unterschieben“ | nein — gelesen | Kommentar beschreibt die verworfene Alternative |
| F-5 | INFO | Für `slice-pegel-auftrag`: Grenze und Frist gelten verschiedenen Bytes. Die Grenze zählt nur den Dateiteil, die Frist beginnt bei jedem Byte des Formulars neu. Ein Vorspann von 10 MiB vor dem ersten Teil wird bei einer Grenze von 10 Bytes mit 200 angenommen. Ein endloser Vorspann hielte den einzigen Platz ohne Ende, ohne Nutzbytes zu liefern. Nötig ist dafür eine gültige Sitzung. Die Reihenfolge aus `mitFrist`, Formular, `empfange` und `lehneUploadAb` steht bisher nur in einer Testdatei. | SPEC-067 (Frist der Übertragung), SPEC-124 | `src/adapters/driving/web/upload.go` · „r.Body = fristleser“, `src/adapters/driving/web/export_test.go` · „func (b Bereich) Annahme“ | ja — Probe P-2 | Grenze zählt nur einen Teil der Anfrage |
| F-6 | INFO | Einige Reste räumt kein Start auf: ein Verzeichnis mit `besitzmarke.neu` nach einem Absturz beim Einrichten und ein leeres nach einem Absturz zwischen Marke und Verzeichnis. Beide enthalten keine Aufnahme. Nach einem Stromausfall kurz nach dem Start kann die Marke leer sein, weil sie nicht auf den Datenträger erzwungen wird. Dann bleibt auch eine Aufnahme liegen. SPEC-024 sagt das Aufräumen nur für den Prozessabsturz zu. | SPEC-024 | `src/adapters/driving/web/bereich.go` · „b.marke.WriteString(markeninhalt)“, „b.wurzel.Rename(rohmarke, markenname)“ | zum Teil — `besitzmarke.neu` in P-2, Stromausfall gelesen | Rest ohne Merkmal bleibt liegen |
| F-7 | INFO | Ein relativer Pfad in `XDG_CACHE_HOME` verhindert den Start mit SPEC-117. Die Spezifikation nennt nur den Fall mit und ohne Angabe. | SPEC-024 | `src/bootstrap/full/full.go` · „os.UserCacheDir()“, `spec/specification.md:9831` · „oder ohne diese Angabe in“ | ja — gelesen, nicht ausgeführt | Randfall einer Umgebungsangabe |

## Aufräumen: Fremdes und laufende Programme

Auf einem lokalen Dateisystem fand sich kein Weg, auf dem das Aufräumen Fremdes oder Dateien eines laufenden Programms
trifft.

- **Anlegen:** Bis zum Umbenennen fehlt die Marke, ein anderer Start übergeht das Verzeichnis. Danach ist sie gesperrt.
- **Sperren:** Die Sperre gehört zur offenen Datei und übersteht das Umbenennen. Die Datei bleibt bis zum Ende offen,
  Kindprozesse erben sie nicht.
- **Entfernen:** Öffnet ein Start die Marke, kurz bevor ein anderer sie entfernt, erhält er danach die Sperre auf einer
  Datei ohne Namen. Er findet nichts mehr, fehlende Einträge sind kein Fehler. Der Name wird nicht neu vergeben.
- **Links:** Alle Zugriffe laufen über `os.Root`. Links als Laufverzeichnis, Marke oder Aufnahme bleiben stehen.
  Zwischen Prüfung und Öffnen kann nur derselbe Nutzer etwas austauschen.
- **Ende während einer Übertragung:** Anlegen und Leeren schließen einander aus. Eine offene Übertragung schreibt in
  eine Datei ohne Namen.

## Ergänzungen der Spezifikation

Die neuen Sätze sind gegen alle Fundstellen in `spec/` zu temporären Dateien, Ablage, Upload, Abbruch, Serverende,
Terminal, Exitcodes und SPEC-117 gelesen, dazu gegen SPEC-023, SPEC-026, SPEC-039, SPEC-052, SPEC-064 und Architektur
§3, §4 und §6. Uneinig sind sie nur in F-2. 413, 408 und 507 stehen sonst nirgends mit anderem Ergebnis, das Feld
`input_file_bytes` ist neu und überall gleich benannt.

## Belege

Die Proben liefen in einer Kopie von `ed04c7c` über `make test`, dort auf das Paket begrenzt, und `make race-check`, mit
eigenem `XDG_CACHE_HOME`. Die Kopie ist gelöscht, unter `~/.cache/dsp-analyser` entstand nichts.

- **P-1, Wettläufe.** 40 Runden mit je 20 abgestürzten Läufen und 16 gleichzeitigen Starts: keine Datei eines laufenden
  Programms verloren, kein Fehler, kein Rest. `make race-check` grün.
- **P-2, Einzelfälle.**

  | Fall | Ergebnis |
  |---|---|
  | `fcntl`-Schreibsperre auf einer nur lesend geöffneten Datei | „bad file descriptor“, `flock` auf ext4 gelingt (F-1) |
  | Laufverzeichnis beim Ende ohne Schreibrecht | Fehler aus `schliesse`, damit Exitcode 1 (F-2) |
  | Verzeichnis mit Aufnahme und `.nfs0001` statt Marke | bleibt beim nächsten Start ohne Meldung stehen (F-1) |
  | Verzeichnis nur mit `besitzmarke.neu` | bleibt stehen (F-6) |
  | Formular mit 10 MiB Vorspann, Grenze 10 Bytes | 200 (F-5) |

- **P-3, Verstöße im Code.** 18 Änderungen einzeln.

  | Ergebnis | Änderung |
  |---|---|
  | rot | Dateirechte, Räumen ohne Sperre, Anlegen ohne Schloss, Marke trotz fremder Einträge entfernt, Marke als Link, Link als Aufnahme, ohne Frist, kein Aufräumen am Ende, keines beim Start, Fehler dabei verschwiegen, SIGHUP nicht behandelt |
  | grün | Marke ohne vorherige Sperre (drei Läufe), alles speichern und danach vergleichen, Besitzer nicht geprüft, halb eingerichtetes Verzeichnis bleibt, Fehlertext in 400 und 408 (zwei Änderungen), SIGTERM nicht behandelt |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| `src/adapters/driving/web` | geprüft, ohne weiteren Befund als F-1 bis F-6: Bytegrenze auf das Byte genau, auch ohne Längenangabe. Teilinhalt nach Grenze, Stillstand, Trennung und Schreibfehler entfernt. Antworten nennen weder Pfad noch Dateinamen. Diagnosen nennen nur den Ort der Ablage und Laufnamen. Importiert nur Driving Ports |
| `src/adapters/driven/medien` | geprüft, ohne Befund: nur die Grenze exportiert, Wert und Vergleich unverändert |
| `src/bootstrap/full` und `src/bootstrap` | geprüft, ohne weiteren Befund als F-2, F-3 und F-7: Die Signale sind vor dem Anlegen des Bereichs gebunden. Die Tests verwenden ein eigenes Cache-Verzeichnis |
| `tools/harness` | gelesen, nicht geändert: Der Browsertest setzt `HOME` auf sein Arbeitsverzeichnis und berührt den echten Cache nicht |
| `spec/specification.md` | geprüft, ohne weiteren Befund als F-1, F-2 und F-7: keine `ARC-*`-Kennung, Historie ergänzt, Ablageort und Frist wie vom Auftraggeber festgelegt |
| `harness/README.md` | geprüft, ohne Befund: Aussage zum Auftragsbereich und zur fehlenden Route trifft zu |
| `docs/plan/planning` | geprüft, ohne Befund: reine Verschiebungen als eigene Commits, Zustandsfelder ohne Chronik |

**Nicht geprüft:** `make gates` und `make lint`, arm64, NFS, SMB und andere Netzdateisysteme, ein wirklich voller
Datenträger, eine Datei mit 4 GiB, Stromausfall, Verzeichnisse eines zweiten Nutzers, die Frist von 30 s in voller
Länge, Verhalten echter Browser bei 413 und 408, Erfüllung der DoD.

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 0 |
| MEDIUM | 1 |
| LOW | 3 |
| INFO | 3 |

**Finding-Klassen dieses Laufs:** Aufräumen hängt an Eigenschaft des Dateisystems · Zwei Stellen der Spezifikation
uneinig über Inhalt · Test hält neue Zusage nur zum Teil · Kommentar beschreibt die verworfene Alternative · Grenze
zählt nur einen Teil der Anfrage · Rest ohne Merkmal bleibt liegen · Randfall einer Umgebungsangabe

„Zwei Stellen der Spezifikation uneinig über Inhalt“ und „Test hält neue Zusage nur zum Teil“ traten schon in den
Reviews zu `slice-pegel-lesebetrieb` und `slice-pegel-wav` auf. F-2 gehört zu
`BEO-GES/spezifikation-ergaenzung-widerspricht-bestand`, F-3 zu `BEO-GES/pruefung-laesst-umwege-offen`.

## Verdikt

**Merge-blockierend:** ja, wegen F-1. Ob NFS unterstützt oder als Grenze genannt wird, ist offen. Auf lokalen
Dateisystemen fand sich nach einem Prozessabsturz keine liegen gebliebene Aufnahme und kein Zugriff auf Fremdes.

**Übergabe:** Findings gehen an den Implementer, F-1, F-2 und F-7 zusätzlich als offene Fragen zur Spezifikation an den
Planner, F-5 an `slice-pegel-auftrag`. Die Finding-Klassen gehen in die Slice-Closure §7. Der Report ersetzt keine
Verifikation gegen die DoD.
