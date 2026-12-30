# MR-002 — Abgeleitetes Soll steht als Wert im Inventar

- **Datum:** 2026-12-30
- **Geltungsbereich:** Zeilen mit `abgeleitet:` in `tools/harness/environment-inventory.txt`
- **Ersetzt-Baseline-Regel:** [`modul-14-docker-harness.md` §Inventar, Stufen, Kontext][regel]
- **Adaption:** Das Feld *Soll* trägt beim Ableiten den Wert, nicht die Pin-Stelle. Die Pin-Stelle steht in
  `tools/harness/pin-sources.txt`, und `make pin-check` meldet jede Abweichung zwischen beiden.
- **Begründung:** `make environment-check` liest den Wert aus dem Inventar. Skript und Inventarform schreibt
  `ai-harness-init`, eine Änderung des Repos ginge beim nächsten Lauf verloren.
- **Auflösungs-Trigger:** `make environment-check` liest das Soll selbst an der Pin-Stelle.

[regel]: ../../.harness/baseline/v7.2.0/regelwerk/modul-14-docker-harness.md#inventar-stufen-kontext
