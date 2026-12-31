# web.mk — Pins von Node und pnpm und die Targets der Web-Oberflaeche, eingebunden von repo.mk.
#
# ZUSAGE: Beide Versionen stehen nur hier, make pin-check vergleicht sie mit dem Ist.
# Netz brauchen nur web-lock, web-install und browser-fetch.
#
# ABGRENZUNG: Node und pnpm sind Voraussetzungen des Hosts wie Go. Die Fassungen der Pakete
# stehen in src/adapters/driving/web/ui/package.json und pnpm-lock.yaml, die Einstellungen von
# pnpm daneben in pnpm-workspace.yaml.
NODE_VERSION := 26.15.1
PNPM_VERSION := 12.31.0

# Browser des Browsertests (ADR-0009). Version und Baunummer gehoeren zur Fassung von
# @playwright/test, make browser-check haelt sie gegen dessen Angaben.
CHROMIUM_VERSION := 161.0.8219.4
CHROMIUM_ARCHIV := https://cdn.playwright.dev/builds/cft/161.0.8219.4/linux64/chrome-linux64.zip
CHROMIUM_SHA256 := bab3d35844e4db61a3393fef2347fb6c8f41d2e8a5eaafb2aa87e4696684d859
FIREFOX_VERSION := 162.0.1
FIREFOX_ARCHIV := https://cdn.playwright.dev/dbazure/download/playwright/builds/firefox/1589/firefox-ubuntu-24.04.zip
FIREFOX_SHA256 := 9f77ed29d3605342ea3af5d9a39b900ca6d187ab56bd7dd2f0fcbbadc7d06324

.PHONY: web-lock web-install web-bundle web-check web-bundle-check browser-fetch browser-check
web-lock web-install web-bundle web-check web-bundle-check browser-check: environment-check pin-check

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

browser-fetch browser-check: export CHROMIUM_PIN := $(CHROMIUM_VERSION) $(CHROMIUM_SHA256) $(CHROMIUM_ARCHIV)
browser-fetch browser-check: export FIREFOX_PIN := $(FIREFOX_VERSION) $(FIREFOX_SHA256) $(FIREFOX_ARCHIV)

browser-fetch: ## Browser des Browsertests holen und gegen die Pruefsummen halten (Netz) — kein Gate
	@bash tools/harness/browser.sh fetch

# full-check baut das Programm, das der Test startet.
browser-check: full-check ## Web-Oberflaeche in Chromium und Firefox ohne externes Netz — IN gates
	@bash tools/harness/browser.sh check
