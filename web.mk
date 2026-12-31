# web.mk — Pins von Node und npm und die Targets der Web-Oberflaeche, eingebunden von repo.mk.
#
# ZUSAGE: Beide Versionen stehen nur hier, make pin-check vergleicht sie mit dem Ist.
# Netz brauchen nur web-lock und web-install.
#
# ABGRENZUNG: Node und npm sind Voraussetzungen des Hosts wie Go. Die Fassungen der Pakete
# stehen in src/adapters/driving/web/ui/package.json und package-lock.json.
NODE_VERSION := 26.15.1
NPM_VERSION := 11.21.3

.PHONY: web-lock web-install web-bundle web-check web-bundle-check
web-lock web-install web-bundle web-check web-bundle-check: environment-check pin-check

web-lock: ## Lockfile der Web-Oberflaeche erzeugen oder an package.json anpassen (Netz) — kein Gate
	@bash tools/harness/web.sh lock

web-install: ## Pakete genau nach Lockfile installieren, ohne Installationsskripte (Netz) — kein Gate
	@bash tools/harness/web.sh install

web-bundle: ## Web-Oberflaeche nach src/adapters/driving/web/dist bauen — kein Gate
	@bash tools/harness/web.sh bundle

web-check: ## Web-Oberflaeche: Textsuche, Typen und Komponententests — IN gates
	@bash tools/harness/web.sh check

web-bundle-check: ## Web-Oberflaeche neu bauen und mit dem eingecheckten Buendel vergleichen — IN gates
	@bash tools/harness/web.sh bundle-check
