# Der Vertragstest prüft den Umfang eines Moduls nur bei kurzen Läufen

**Sub-Area:** `*` (gesamtes Repo)

Die Planung verlässt sich auf die Zahl der Ausgaben, die ein Modul je Länge nennt. Der Vertragstest vergleicht sie mit
kurzen Läufen und zwei Signalen. Gibt ein Modul bei langen Aufnahmen oder bei anderen Signalen zu wenig an, fehlt der
Hinweis vor dem Start. Jedes neue Modul braucht dafür einen eigenen Test.
