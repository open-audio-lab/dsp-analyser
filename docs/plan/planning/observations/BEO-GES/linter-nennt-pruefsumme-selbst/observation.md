# golangci-lint nennt die Prüfsumme seines Quellmoduls selbst

**Sub-Area:** `*` (gesamtes Repo)

`make lint` vergleicht eine Angabe des Programms mit dem Pin. Ein absichtlich verändertes Programm kann die richtige
Prüfsumme nennen und nichts prüfen.
