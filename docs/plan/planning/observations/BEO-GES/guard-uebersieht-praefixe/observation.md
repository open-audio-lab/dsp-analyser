# Der Command-Guard übersieht Werkzeuge hinter einem Präfix

**Sub-Area:** `*` (gesamtes Repo)

Hinter `timeout`, `systemd-run`, `nohup` und hinter Präfixen mit eigenen Optionen lässt der Guard gesperrte Werkzeuge
durch. Schwere Befehle beginnen in diesem Repo fast immer so. Den Hook schreibt `ai-harness-init` bei jedem Lauf neu,
die Änderung gehört deshalb dorthin: <https://github.com/pt9912/ai-harness-init/issues/3>.
