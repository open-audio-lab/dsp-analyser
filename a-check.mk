# a-check.mk — Pin des Importpruefers a-check, eingebunden von repo.mk.
#
# ZUSAGE: Version und Digest stehen nur hier. Beide stammen aus den Release-Notes von
# a-check und werden zusammen geaendert. make pin-check vergleicht die Version mit der
# Ausgabe des Binarys, make acheck-fetch den Digest beim Holen.
A_CHECK_IMAGE := ghcr.io/pt9912/a-check:v0.27.0
A_CHECK_DIGEST := sha256:3e490399622771e8e8cb16f57f8ddd9d2103986f9223991c3ab62873a7b00665
A_CHECK_CARRIER := .harness/state/bin/a-check

.PHONY: acheck-fetch arch-check
acheck-fetch: ## a-check nach .harness/state/bin/ holen (ohne Docker, Netz an diesem Aufruf) — kein Gate
	@A_CHECK_IMAGE="$(A_CHECK_IMAGE)" A_CHECK_DIGEST="$(A_CHECK_DIGEST)" A_CHECK_CARRIER="$(A_CHECK_CARRIER)" bash tools/harness/acheck-fetch.sh

arch-check: environment-check pin-check ## Importe gegen die Schichten der Architektur pruefen — IN gates
	@[ -x "$(A_CHECK_CARRIER)" ] || { echo "arch-check: $(A_CHECK_CARRIER) fehlt, Abhilfe: make acheck-fetch" >&2; exit 2; }
	@"$(A_CHECK_CARRIER)" .
