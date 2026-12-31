# golangci-lint.mk — Pin des Linters, eingebunden von repo.mk.
#
# ZUSAGE: Version und Pruefsumme stehen nur hier und werden zusammen geaendert. Die Pruefsumme
# gilt dem Quellmodul, sum.golang.org fuehrt sie unter github.com/golangci/golangci-lint/v2.
# make pin-check vergleicht die Version, make lint die Pruefsumme.
#
# ABGRENZUNG: Das Programm ist eine Voraussetzung des Hosts wie Go (ADR-0007).
GOLANGCI_LINT_VERSION := 2.15.0
GOLANGCI_LINT_MODSUM := h1:w94zf8HAYI7hm3164kwKsvZRuqXvY+YxeFoTbu1OLg8=

.PHONY: lint
lint: environment-check pin-check ## Go-Code gegen das Lint-Profil pruefen — IN gates
	@GOLANGCI_LINT_MODSUM="$(GOLANGCI_LINT_MODSUM)" bash tools/harness/lint.sh
