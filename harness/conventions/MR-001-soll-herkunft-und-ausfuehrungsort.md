# MR-001 — Soll-Herkunft und Ausführungsort der Umgebungsprüfung

- **Datum:** 2026-12-30
- **Geltungsbereich:** `tools/harness/environment-inventory.txt`, `tools/harness/pin-sources.txt`,
  `make environment-check` und `make pin-check`
- **Ersetzt-Baseline-Regel:** [`modul-14-docker-harness.md` §Woher das Soll kommt][regel]
- **Adaption:** Die Baseline lässt die Wahl offen, dieses Repo wählt die Mischform. Wo eine Pin-Stelle
  besteht, gilt ihr Wert, und `make pin-check` vergleicht das Inventar damit. Für Werkzeuge ohne Pin-Stelle
  trägt das Inventar das Soll selbst. Beide Prüfungen laufen nur am Host.
- **Begründung:** bash, git, make und sha256sum bringt der Host mit, das Repo kann ihre Version nur fordern.
  d-check und Go legt es fest. Build, Tests und Gates laufen nach `LH-RB-02` am Host, ein weiterer
  Ausführungsort besteht nicht.
- **Auflösungs-Trigger:** Ein zweiter Ausführungsort kommt hinzu, etwa eine CI, oder die Baseline gibt einen
  Weg vor.

[regel]: ../../.harness/baseline/v7.2.0/regelwerk/modul-14-docker-harness.md#woher-das-soll-kommt
