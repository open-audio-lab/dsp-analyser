# Ein erneuter Bootstrap-Lauf verwirft Anpassungen des Repos

**Sub-Area:** `*` (gesamtes Repo)

`ai-harness-init` schreibt seine Dateien bei jedem Lauf neu. Anpassungen des Repos an diesen Dateien gehen dabei
verloren, darunter Zeilen im Umgebungs-Inventar und Texte im Command-Guard.
