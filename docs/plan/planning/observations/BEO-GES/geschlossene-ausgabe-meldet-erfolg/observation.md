# Beim Start geschlossene Standardausgabe endet mit Exitcode 0

**Sub-Area:** `*` (gesamtes Repo)

Ist die Standardausgabe beim Start geschlossen, öffnet die Go-Laufzeit dort `/dev/null`. Das Programm sieht keinen
Schreibfehler und meldet Erfolg, obwohl die Ausgabe verloren geht. Vor dem ersten Befehl mit Ergebnissen ist zu
entscheiden, ob das ein Ausgabefehler nach SPEC-052 ist.
