# Review-Report: spec-specification-a664db6 — 2026-12-27

**Review-Art:** Design — Spezifikation gegen Lastenheft, Regelwerk und Vorlage der Spezifikation.

**Gegenstand:** `a664db6` · `spec/specification.md`, gesamter Stand ohne Slice

**Skill:** `.harness/skills/reviewer.md` @ `a664db6` ·
**Modell:** claude-opus-5-6 · **Datum:** 2026-12-27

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

- `spec/lastenheft.md` — LH-FA-01 bis LH-FA-156 mit den zugeordneten LH-QA-Verträgen
- `v7.2.0` · `regelwerk/modul-03-spec.md` §Ziel-Form: Spezifikation
- `v7.2.0` · `regelwerk/grundlagen-referenz-richtung.md`
- `v7.2.0` · `templates/spec/specification.template.md`
- `harness/conventions.md`
- `AGENTS.md` (Hard Rules)
- kein Slice-Plan und keine ADR zugeordnet

---

## Findings

Jedes Finding folgt dem **§Output-Schema des Reviewer-Skills** — der
verbindlichen Single Source of Truth. Die Spalten unten sind nur
**gespiegelt** (Bequemlichkeit beim Ausfüllen), nicht neu definiert; bei
Abweichung gilt der Skill bzw. dessen Quelle
`v7.2.0` · `regelwerk/modul-10-review-harness.md` §Ziel-Form: Reviewer-Skill.

| ID | Kategorie | Befund | Quelle | Pfad | Verifizierbar | Klasse |
|---|---|---|---|---|---|---|
| F-1 | HIGH | Der Median über sechs Ordnungen ist null, sobald höchstens zwei Teiltöne besetzt sind. Reine Sinustöne ergeben im Prüfprofil immer „kein Ton“ (Score 1,00 gegen 1,01), obwohl der Korpus Sinussignale verlangt. | LH-FA-05, LH-QA-11 | `spec/specification.md` · Z. 402 · „Unbesetzte erwartete Positionen zählen mit null“ | nein — Rechnung | Prüfregel verwirft gültigen Fall |
| F-2 | HIGH | Die FM-Phase wird als linksseitige Rechtecksumme fortgeschrieben und weicht vom analytischen Integral ab. Bei 1000/500 Hz und Index 5 ist E = 0,023 (Faktor 1) und 0,0014 (Faktor 4), zulässig ist 0,001. | LH-FA-58, LH-FA-59, LH-QA-32 | `spec/specification.md` · Z. 2813 · „p[n+1] =“ und Z. 2885 · „summiert die Abweichung in Hz vor“ | nein — Rechnung | Vorgeschriebenes Verfahren verfehlt Abnahmegrenze |
| F-3 | HIGH | Der Reparaturkontext endet am nächsten gesperrten Intervall und braucht 20 ms je Seite. Ein an der Schwelle 0,8 geclippter Sinus mit 440 Hz hat dazwischen nur 0,67 ms und bleibt daher unrepariert. | LH-FA-144, LH-QA-29 | `spec/specification.md` · Z. 8177 · „an weiteren gesperrten Intervallen“ | nein — Rechnung | Vorgeschriebenes Verfahren verfehlt Abnahmegrenze |
| F-4 | HIGH | Bei Gleichstand wählt das Prüfprofil das tiefere Ziel. Lastenheft, Regeltext und Kontrollfall 120 verlangen ohne Vorgabe die Originalhöhe. | LH-FA-120 | `spec/specification.md` · Z. 6568 · „sonst das tiefere“ | nein | Widerspruch Regel gegen Kontrollfall |
| F-5 | HIGH | Die Spezifikation beschreibt Synthesizer, Stimmenverwaltung, Messansichten und eine Hörprobe im Browser. Das Lastenheft schließt Patch-Editor und Messlabor im Browser aus, und die Hörprobe steht laut Text vor der Entscheidung über den Lieferumfang. | LH-FA-156 Out-of-Scope, `v7.2.0` · `regelwerk/modul-03-spec.md` §Ziel-Form: Spezifikation | `spec/specification.md` · Z. 10684 · „Entwurfsvariante für Hörprobe und Befundnavigation“ und Z. 10743 · „Erweiterte Bedienproben im lokalen Prototyp“ sowie SPEC-069 | nein | Spezifikation erweitert Lastenheft |
| F-6 | MEDIUM | 39 Zeilen des Formelverzeichnisses tragen `#ERROR!` oder `#NAME?` als Linktext. Der Schaden kam mit `3e5869d`, der Stand `026d138` ist intakt. Leser finden die jeweils erste Formel nicht mehr. | Maintainability | `spec/specification.md` · Z. 28 ff. · „#ERROR!“ | nein — `make docs-check` ist grün | Formatierungsschaden |
| F-7 | MEDIUM | Die Technik verweist auf eine Kennung der Sicht. SPEC-043 sagt eine Prüfung der Referenzrichtung im Fließtext zu, das Gate meldet diesen Verweis aber nicht. | `v7.2.0` · `regelwerk/grundlagen-referenz-richtung.md` §Referenz-Richtung | `spec/specification.md` · Z. 7817 · „bei ARC-018“ | nein — Gate-Lücke | Abwärtsverweis im Spec-Stratum |
| F-8 | MEDIUM | Der Ergebnisdatensatz hat kein Feld für den Kanal und nennt `completion_status` nicht. JSON-Werte für Detektionsurteile und für die Arten Detektion, Hypothese, Schätzung und Lücke fehlen. Zwei Implementierer erzeugen dadurch unverträgliche Ausgaben im Schema 1.0. | LH-FA-08, LH-FA-29, LH-QA-10 | `spec/specification.md` · SPEC-003 · „erkannt, nicht erkannt oder unbestimmt“, SPEC-051 · „Für diesen Auftrag“ | nein | Unvollständiges Austauschschema |
| F-9 | MEDIUM | §6 „Externe Verträge“ enthält auch Algorithmen, Prüfprotokolle und die Web-GUI (SPEC-022 bis SPEC-069). §3 führt nur sechs Werte, Festwerte wie 64 MiB oder die Exitcodes stehen im Fließtext. Eine ADR kann sie nicht einzeln schärfen, und Versionen externer Bibliotheken oder von ALSA fehlen in §6. | `v7.2.0` · `templates/spec/specification.template.md` §3, §6 | `spec/specification.md` · Z. 9176 · „## 6. Externe Verträge“ | nein | Abweichung von der Ziel-Form |
| F-10 | MEDIUM | Die Übernahme der Messwerte kopiert Rate, Tiefe und Grundverzögerung, nicht die geschätzte Phase. Die Simulation hat keinen Phasenterm. Ein Befund mit Phase ungleich null zeigt trotz exakter Schätzung eine Differenz. | LH-FA-24, LH-FA-156 | `spec/specification.md` · SPEC-068 · „kopiert Rate, Tiefe und Grundverzögerung“ | nein | Unvollständige Parameterübernahme |
| F-11 | MEDIUM | Der Teilstand eines abgebrochenen Laufs soll zugänglich bleiben. Der Ergebnisabruf liefert ohne gültige Abschlussrevision 409. Ob der Teilstand per Ergebnisroute kommt und was der Export dann antwortet, bleibt offen. | LH-FA-156 | `spec/specification.md` · SPEC-067 · „Noch keine gültige Abschlussrevision“ | nein | Offener Fehlerfall |
| F-12 | MEDIUM | Dasselbe quadratische Profil ist einmal mit und einmal ohne Einzelgewicht definiert. Bei zwei Skalen Abweichung und Gewicht 0,25 weicht J um 0,03 ab. | LH-FA-44, LH-FA-47, LH-QA-24 | `spec/specification.md` · Z. 2225 · „Gewicht w ergibt im quadratischen Profil“ gegen Z. 2370 | nein | Doppelte Definition |
| F-13 | MEDIUM | Bei unbekannter Verlustdauer verlangt der Regeltext einen Abbruch, der Kontrollfall einen neuen Abschnitt. SPEC-030 verlangt ebenfalls den Abbruch. | LH-FA-10 | `spec/specification.md` · Z. 676 · „eröffnet der Dienst einen neuen Abschnitt“ gegen Z. 647 | nein | Widerspruch Regel gegen Kontrollfall |
| F-14 | MEDIUM | Offen ist, ob der Zähler für drei erfolglose Schritte Einzelproben oder ganze Koordinatendurchgänge zählt. Bei Einzelproben endet die Suche meist direkt nach der ersten Halbierung. | LH-FA-37, LH-FA-38, LH-QA-17 | `spec/specification.md` · Z. 1912 · „jede vollständige neue Zielauswertung“ | nein | Zählregel mehrdeutig |
| F-15 | MEDIUM | Innerhalb der 1-%-Gruppe sortiert die Kennung, ausgegeben werden die ersten fünf. Bei sechs gleichwertigen Kandidaten kann das Kostenminimum fehlen. | LH-FA-51, LH-QA-25 | `spec/specification.md` · Z. 2541 · „höchstens die ersten fünf“ | nein | Rangregel verdrängt Bestwert |
| F-16 | MEDIUM | Ein identisches Duplikat nach Abschluss ist einmal wirkungslos und einmal ein Fehler. Eine erneute Zustellung nach verlorener Bestätigung wird unterschiedlich bewertet. | LH-FA-08 | `spec/specification.md` · Z. 567 · „identisches Duplikat bleibt wirkungslos“ gegen SPEC-059 · „auch wenn beide Werte gleich sind“ | nein | Widerspruch zwischen Verträgen |
| F-17 | MEDIUM | Bei zu wenigen Beobachtungen bleibt die Lücke offen oder es greift eine Rückfallregel, die nirgends definiert ist. | LH-FA-50 | `spec/specification.md` · Z. 2502 · „Rückfallregel des Maskenprofils“ gegen Z. 2489 | nein | Verweis auf undefinierte Regel |
| F-18 | MEDIUM | Der Pflichtbereich der FM führt zu negativen Momentanfrequenzen. Rücklauf, Begrenzung oder Ablehnung ist nicht festgelegt. | LH-FA-59, LH-QA-32 | `spec/specification.md` · Z. 2846 · „sofern das Quellprofil Rücklauf erlaubt“ | nein | Offener Grenzfall |
| F-19 | MEDIUM | Der Steuerwert wird 48 Frames gehalten. Ein LFO mit 5 Hz und ±1 Oktave weicht dadurch bis 2,15 % ab, zulässig sind 0,5 %. Welches Profil für diese Messung gilt, bleibt offen. | LH-FA-85, LH-QA-36, LH-QA-49 | `spec/specification.md` · Z. 4438 · „Hop von 48 externen Frames“ | nein — Rechnung | Vorgeschriebenes Verfahren verfehlt Abnahmegrenze |
| F-20 | MEDIUM | Die Probe für die Ladder-Modelle rechnet ohne Vorverzerrung mit dem Endzustand, das Verfahren in LH-FA-84.a mit Tangens und Mittelpunkt. Beide liefern verschiedene Sollwerte. | LH-FA-80, LH-FA-84, LH-QA-34 | `spec/specification.md` · Z. 3933 · „impliziten Mittelpunkt“ gegen Z. 4123 | nein | Doppelte Definition |
| F-21 | MEDIUM | Mono-Legato ist Pflicht und nur in einem Halbsatz genannt. Hüllkurvenneustart, Notenvorrang und Rückfall auf gehaltene Tasten fehlen. | LH-FA-68 | `spec/specification.md` · Z. 3352 · „Mono-Legato übernimmt die Stimme“ | nein | Pflichtinhalt fehlt |
| F-22 | MEDIUM | Für die weiche und die glatte Kennlinie fehlen Formel, Normierung und Verhalten außerhalb ±1. Die Abnahme verlangt trotzdem E ≤ 0,001. | LH-FA-77, LH-QA-35 | `spec/specification.md` · Z. 3803 · „hart oder weich begrenzende“ | nein | Pflichtinhalt fehlt |
| F-23 | MEDIUM | Sollantwort und Pole der Ordnungen zwei bis vier sind nur für den Tiefpass angegeben. Die Normierung bei DC ist beim Hochpass eine Division durch null. | LH-FA-79, LH-QA-45 | `spec/specification.md` · Z. 3885 · „digitalen Butterworth-Tiefpass“ | nein | Pflichtinhalt fehlt |
| F-24 | MEDIUM | Der Fit nennt Mittelpunktfrequenz und Gain, aber keine Auswahl von Typ, Ordnung und Güte. Die Abnahme verlangt Modus und Ordnung exakt. | LH-FA-87, LH-QA-51 | `spec/specification.md` · Z. 4634 · „Die Mittelpunktfrequenz variiert logarithmisch“ | nein | Pflichtinhalt fehlt |
| F-25 | MEDIUM | Der Pfadwert summiert nichtnegative Einsatzstärken ohne Normierung auf die Pulszahl. Schon 1 % Grundpegel lässt bei 120 BPM das doppelte Tempo gewinnen. | LH-FA-123, LH-QA-66 | `spec/specification.md` · Z. 6673 · „V(n,d)=o_n“ | nein — Rechnung | Vorgeschriebenes Verfahren verfehlt Abnahmegrenze |
| F-26 | MEDIUM | Offen ist, ob Attack und Release auf Pegel oder Gain wirken. Beim Sprung von −40 auf −6 dBFS liegen die Lesarten 10,4 ms auseinander, zulässig sind 2 ms. | LH-FA-104, LH-QA-60 | `spec/specification.md` · Z. 5753 · „übernimmt der Detektor sofort“ | nein — Rechnung | Bezugsgröße mehrdeutig |
| F-27 | MEDIUM | Das Profil nennt Flächennormierung, die Bandformel hat Spitzenwert eins. Die Koeffizienten unterscheiden sich weit über 1e−4. | LH-FA-99 | `spec/specification.md` · Z. 5518 · „Flächennormierung“ gegen Z. 5536 | nein | Doppelte Definition |
| F-28 | MEDIUM | Die Kanallaufzeit nutzt den größten Korrelationsbetrag, die Gegenprobe das vorzeichenbehaftete Maximum. Bei invertiertem Kanal nennen sie verschiedene Lags. | LH-FA-114 | `spec/specification.md` · Z. 6253 · „Die Laufzeit folgt LH-FA-111.a“ gegen Z. 6273 | nein | Widerspruch Regel gegen Gegenprobe |
| F-29 | MEDIUM | Der im Lastenheft bei Lieferung geforderte Oktavenbereich fehlt in der gesamten Spezifikation, ebenso der separate Ereignisexport. | LH-FA-135 | `spec/specification.md` · Z. 7117 · „Arpeggiator · Kann“ | nein | Pflichtinhalt fehlt |
| F-30 | MEDIUM | WSOLA- und PSOLA-Alternative sowie 5/4 und 7/8 fehlen ohne Hinweis. Eine vereinbarte Auslassung ist damit nicht erkennbar. | LH-FA-117, LH-FA-118, LH-FA-124 | `spec/specification.md` · Z. 6704 · „2/4, 3/4, 4/4 und 6/8“ | nein | Soll-Inhalt ohne Vermerk ausgelassen |
| F-31 | MEDIUM | Der Kern liegt an der Zielnyquist bei −6 dB. Ab welcher Frequenz die geforderten 60 dB gelten, steht nirgends. | LH-FA-95 | `spec/specification.md` · Z. 5343 · „c = min(1, Ausgangsrate / Eingangsrate)“ | nein | Messbereich fehlt |
| F-32 | MEDIUM | Überlappende Schadensintervalle werden nach einer Priorität zugeordnet, die nicht definiert ist. SPEC-049 verlangt bei widersprüchlichen Marken einen Fehler. | LH-FA-143, LH-FA-144 | `spec/specification.md` · Z. 8230 · „nach der festgelegten Priorität“ | nein | Verweis auf undefinierte Regel |
| F-33 | MEDIUM | Der Bezugsmedian läuft mit. Nach einem Pegelsprung entstehen höchstens vier Kandidatenfenster, Wind braucht neun. | LH-FA-145 | `spec/specification.md` · Z. 8240 · „Median der acht vorherigen gültigen Tieftonfenster“ | nein — Rechnung | Prüfregel verwirft gültigen Fall |
| F-34 | MEDIUM | Die Leistung ist auf die Fensterenergie bezogen, der Boden steht in FS². Je nach Lesart steigt derselbe Plosiv um 0,4 oder 20 dB. | LH-FA-145 | `spec/specification.md` · Z. 8241 · „auf die gesamte Fensterenergie“ | nein | Bezugsgröße mehrdeutig |
| F-35 | MEDIUM | Die Dauer der Überblendung hat keine Obergrenze. Das Lastenheft begrenzt die Wechselzeit auf einen Block. | LH-FA-151, LH-QA-73 | `spec/specification.md` · Z. 8809 · „bis zum vollständigen Wechsel“ | nein | Lastenheftgrenze fehlt |
| F-36 | MEDIUM | Gefordert sind 60 positive und 20 weitere Fälle. Das Lastenheft nennt 60 Fälle, „darunter 20“ negative, ist mit „außerhalb des positiven Korpus“ aber selbst auslegbar. | LH-QA-71 | `spec/specification.md` · Z. 8632 · „20 weitere Negativ- oder Zweifelsfälle“ | nein | Auslegung nicht ausgewiesen |
| F-37 | LOW | Der Quotient ist 0,75. Prozentzeichen oder Faktor 100 fehlen. | LH-FA-12 | `spec/specification.md` · Z. 9960 · „1{,}5/2=75“ | nein | Formatierungsschaden |
| F-38 | LOW | Fehlercodes werden für unpassende Fälle benutzt, etwa SPEC-011 für PCM nach Laufende und SPEC-015 für eine verletzte 10-ms-Grenze. Für beschädigte Eingaben ist kein Exitcode zugeordnet. | Maintainability | `spec/specification.md` · SPEC-052 · „Null Verbrauch und SPEC-011“, SPEC-046 | nein | Fehlercode unpassend |
| F-39 | LOW | Der Kopf enthält die Zeile „Rolle“ der Vorlage nicht. SPEC-043 steht außerhalb der Folge, und nach SPEC-069 folgt SPEC-099, das ein Harness-Skript fest nennt. | `v7.2.0` · `templates/spec/specification.template.md` Kopf und §2 | `spec/specification.md` · Z. 3, Z. 11151, Z. 11158 | nein | Abweichung von der Ziel-Form |
| F-40 | LOW | §7 beschreibt zwei Werkzeuge. Commit-Hook, Stop-Hook, Befehlssperre und Baseline-Prüfung haben keine Festlegung. | `v7.2.0` · `regelwerk/grundlagen-referenz-richtung.md` §Spec-Straten | `spec/specification.md` · Z. 11149 · „Festlegungen der Harness-Werkzeuge“ | nein | Pflichtinhalt fehlt |
| F-41 | LOW | Die Übersteuerung wird einmal vor und einmal nach der Rundung geprüft. | LH-FA-31 | `spec/specification.md` · Z. 1647 · „Das obere Ende wird vor der Rundung auf“ gegen Z. 1641 · „prüft der Export den gerundeten Code“ | nein | Doppelte Definition |
| F-42 | LOW | Die Plateauregel wählt einmal die Mitte und einmal den ersten Index. | LH-FA-04 | `spec/specification.md` · Z. 341 · „mittleren Bin mit Abrundung“ gegen SPEC-061 | nein | Doppelte Definition |
| F-43 | LOW | Die Maskenformel kennt keinen Restanspruch, der spätere Text schon. | LH-FA-14 | `spec/specification.md` · Z. 896 · „einschließlich Restanspruch“ | nein | Doppelte Definition |
| F-44 | LOW | Ausstehende Ausgaben werden beim Reset einmal dem alten Auftrag zugeordnet und einmal verworfen. | LH-FA-09 | `spec/specification.md` · Z. 597 · „Ausstehende Ausgaben der alten Kennung gehören zum alten Auftrag“ gegen Z. 607 · „verwirft auch die offenen Ergebnisse“ | nein | Widerspruch zwischen Verträgen |
| F-45 | LOW | SPEC-046 regelt keinen Restfaktor, SPEC-047 keine Ranggruppen. | LH-FA-40, LH-FA-51 | `spec/specification.md` · Z. 2062 · „SPEC-046 vor dem ersten gerenderten Ersatzframe“ gegen Z. 2540 · „Ranggruppen nach SPEC-047“ | nein | Falscher Querverweis |
| F-46 | LOW | Der Begriff „Temperierung“ ist nirgends erklärt. | LH-FA-49 | `spec/specification.md` · Z. 2469 · „Temperierung der Quell- und Effektprobe“ | nein | Undefinierter Begriff |
| F-47 | LOW | Der Strom 0,10016675 passt nicht zu den zuvor gebundenen Werten Iₛ = 0,5 und V = 2. Sie ergeben 0,05002084. | LH-FA-81 | `spec/specification.md` · Z. 3993 · „0,10016675“ | nein — Rechnung | Kontrollwert ohne Parameter |
| F-48 | LOW | Der Radius aus T₆₀ steht in LH-FA-64.a, nicht in LH-FA-129.a. | LH-FA-63 | `spec/specification.md` · Z. 3102 · „den Radius gemäß LH-FA-129.a“ | nein | Falscher Querverweis |
| F-49 | LOW | SPEC-045 enthält keine Regel für eine Division bei Nullenergie. | Maintainability | `spec/specification.md` · Z. 3711 · „entfällt die lokale Division gemäß SPEC-045“ | nein | Falscher Querverweis |
| F-50 | LOW | Einmal wird die Phasenlaufzeit abgezogen, einmal die Gruppenlaufzeit. | LH-FA-63 | `spec/specification.md` · Z. 3109 · „Er zieht die Phasenlaufzeit“ gegen Z. 3125 · „zusätzlichen Gruppenlaufzeit“ | nein | Widerspruch Regel gegen Kontrollfall |
| F-51 | LOW | Die Drift startet bei null, der Sollwert gilt für den eingeschwungenen Zustand. Eine Einschwingzeit fehlt. | LH-FA-70, LH-QA-35 | `spec/specification.md` · Z. 3500 · „Der Anfangswert der Drift ist null“ | nein | Messbereich fehlt |
| F-52 | LOW | Die Matrixformel lässt Skalierung und Offset weg, die der Text und der Kontrollfall verwenden. | LH-FA-66 | `spec/specification.md` · Z. 3272 · `\sum_i d_i P_i(x_i)` | nein | Doppelte Definition |
| F-53 | LOW | Der Absatz „Dauerprobe“ steht zweimal wortgleich. | Maintainability | `spec/specification.md` · Z. 4315 · `**Dauerprobe.**` gegen Z. 4322 · `**Dauerprobe.**` | nein | Formatierungsschaden |
| F-54 | LOW | Der Fall Glide null fehlt. | LH-FA-133 | `spec/specification.md` · Z. 7058 · „Glide“ | nein | Offener Grenzfall |
| F-55 | LOW | Bei voller Belegung ist einmal Ablehnung und einmal Stimmenersatz vorgesehen. | LH-FA-68, LH-FA-133 | `spec/specification.md` · Z. 7078 · „Planentscheidung aus SPEC-048“ gegen Z. 3351 · „Bei voller Belegung ersetzt“ | nein | Widerspruch zwischen Verträgen |
| F-56 | LOW | Exakt auf der Schließschwelle unterscheiden sich Regel und Kontrollfall. | LH-FA-105 | `spec/specification.md` · Z. 5798 · „unter der Schließschwelle“ gegen Z. 5811 · „schließt bei höchstens“ | nein | Offener Grenzfall |
| F-57 | LOW | Grenze und Fehlercode für zu lange Impulsantworten fehlen. | LH-FA-93 | `spec/specification.md` · Z. 5027 · „der Rest bei EOF einmal ausgegeben“ | nein | Pflichtinhalt fehlt |
| F-58 | LOW | Die Ablehnung ungültiger Zeitfaktoren fehlt. | LH-FA-117 | `spec/specification.md` · Z. 6426 · „Faktor eins nutzt den direkten Pfad“ | nein | Offener Fehlerfall |
| F-59 | LOW | Ein Kriterium zur Trennung harmonischer und inharmonischer Teiltöne fehlt. | LH-FA-97 | `spec/specification.md` · Z. 5410 · „Eine Zuordnung mit Kosten für Frequenz-“ | nein | Pflichtinhalt fehlt |
| F-60 | LOW | Die Attack-Formel hebt auch ohne erkannten Einsatz an. | LH-FA-107 | `spec/specification.md` · Z. 5868 · `g=1+a\max(u,0)` | nein | Bedingung fehlt in Formel |
| F-61 | LOW | Die Rundungsregel für halbe Frames ist nicht eindeutig. | LH-FA-118 | `spec/specification.md` · Z. 6485 · `\mathrm{round}(Nd)` | nein | Rundung an Zeitgrenzen |
| F-62 | LOW | Der Satz zu den drei Modusvorschlägen ist nicht verständlich. | LH-FA-126 | `spec/specification.md` · Z. 6785 · „höchstens gleichrangig“ | nein | Unverständlicher Satz |
| F-63 | LOW | Bei einem stummen Kanal gilt die Balance als unbestimmt, nach der Formel ist sie −1. | LH-FA-114 | `spec/specification.md` · Z. 6286 · „Eine stumme rechte Spur“ gegen Z. 6250 · `p_E=\frac{B-A}{A+B}` | nein | Widerspruch Regel gegen Kontrollfall |
| F-64 | LOW | Der Satz bricht ab, gemeint ist 512. Die Faktorregel gehört zu Schritt 1. Im Stand `1b667d7` war der Text intakt. | LH-FA-136 | `spec/specification.md` · Z. 7174 · „Die Fenstersumme beträgt 51“ | nein | Formatierungsschaden |
| F-65 | LOW | „Perfekt“ verlangt exakt null Restenergie. Das Ergebnis hängt vom Zahlenformat ab. | LH-FA-140 | `spec/specification.md` · Z. 7390 · „bei Residualenergie null der obere Grenzwert“ | nein | Toleranz fehlt |
| F-66 | LOW | Der Status von SDR bei stummer Ausgabe und von SNR ohne Störspur bleibt offen. | LH-FA-140 | `spec/specification.md` · Z. 7388 · „Die Auswertung prüft zuerst die Referenzenergie“ | nein | Offener Grenzfall |
| F-67 | LOW | Die Paarung von Einsätzen nennt kein Zeitfenster. | LH-FA-139 | `spec/specification.md` · Z. 7332 · „Für eindeutig gepaarte Einsätze“ | nein | Messbereich fehlt |
| F-68 | LOW | SPEC-057 regelt musikalische Ereignisse, keinen Abgleich von Störereignissen. | LH-FA-154 | `spec/specification.md` · Z. 8969 · „eindeutiger Paarabgleich nach SPEC-057“ | nein | Falscher Querverweis |
| F-69 | INFO | `harness/conventions.md` und der Reviewer-Skill enthalten noch Platzhalter. Baseline-Stand, Modus und repo-eigene HIGH-Regeln sind nicht deklariert. | `harness/conventions.md` §Baseline | `harness/conventions.md` und `.harness/skills/reviewer.md` · Platzhalter der Vorlage | nein | Vorlage nicht ausgefüllt |

## Negativbefunde

| Bereich | Ergebnis |
|---|---|
| Abdeckung der 235 Lastenheft-Kennungen | geprüft, ohne Befund |
| Eindeutigkeit der Überschriften und SPEC-Kennungen | geprüft, ohne Befund |
| Verweise auf ADR, Slice und Welle | geprüft, ohne Befund |
| §8 Historie | geprüft, ohne Befund |
| Referenzdatei und Sollwerte in SPEC-050 | geprüft, ohne Befund |
| Zahlenwerte der Kontrollfälle | überwiegend nachgerechnet, Befunde nur F-37 und F-47 |
| Normtexte (ITU-R BS.1770, EBU R128, SMF) | nicht geprüft |
| Erreichbare Quoten auf Korpora, Laufzeit und Speicherbedarf | nicht geprüft |
| `spec/architecture.md` | nicht geprüft, außer ARC-018 zu F-7 |

## Summary

| Kategorie | Anzahl |
|---|---|
| HIGH | 5 |
| MEDIUM | 31 |
| LOW | 32 |
| INFO | 1 |

**Finding-Klassen dieses Laufs:** Prüfregel verwirft gültigen Fall ·
Vorgeschriebenes Verfahren verfehlt Abnahmegrenze · Widerspruch Regel gegen Kontrollfall ·
Spezifikation erweitert Lastenheft · Formatierungsschaden · Abwärtsverweis im Spec-Stratum ·
Unvollständiges Austauschschema · Abweichung von der Ziel-Form · Unvollständige Parameterübernahme ·
Offener Fehlerfall · Doppelte Definition · Zählregel mehrdeutig · Rangregel verdrängt Bestwert ·
Widerspruch zwischen Verträgen · Verweis auf undefinierte Regel · Offener Grenzfall · Pflichtinhalt fehlt ·
Bezugsgröße mehrdeutig · Widerspruch Regel gegen Gegenprobe · Soll-Inhalt ohne Vermerk ausgelassen ·
Messbereich fehlt · Lastenheftgrenze fehlt · Auslegung nicht ausgewiesen · Fehlercode unpassend ·
Falscher Querverweis · Undefinierter Begriff · Kontrollwert ohne Parameter · Bedingung fehlt in Formel ·
Rundung an Zeitgrenzen · Unverständlicher Satz · Toleranz fehlt · Vorlage nicht ausgefüllt

## Verdikt

**Merge-blockierend:** ja — F-1 bis F-5 widersprechen dem Lastenheft oder machen dessen Abnahme
unerreichbar, F-6 bis F-36 lassen Verträge offen oder widersprüchlich.

**Übergabe:** Findings gehen an den Implementer (Rückkante
Review → Plan bei Plan-Defekt); die **Finding-Klassen** gehen zusätzlich
in die Slice-Closure §7 und von dort in den Zähler. Dieser Report selbst
ist ein **Lauf-Beleg** (Audit: dieser Diff, dieser Skill, dieses Modell,
dieses Verdikt) — er wird über Läufe hinweg nicht wieder gelesen, und
muss es nicht. Der Report ersetzt keine
Verifikation — DoD-/Spec-Konformität prüft der Verifier separat
(Modul 11; anderes Prüf-Artefakt, anderer Eingabe-Kontext).
