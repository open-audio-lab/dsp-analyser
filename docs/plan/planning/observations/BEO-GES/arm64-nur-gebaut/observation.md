# Auf arm64 ist nur der Bau geprüft

**Sub-Area:** `*` (gesamtes Repo)

Die Gates bauen Core und Full für Linux arm64, starten dort aber weder Programm noch Tests. Verhalten, das von der
Plattform abhängt, etwa die Erkennung des Terminals, ist nur auf amd64 belegt.
