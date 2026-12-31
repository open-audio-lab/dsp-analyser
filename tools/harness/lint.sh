#!/usr/bin/env bash
# lint — prueft Herkunft, Direktiven und Schema und startet dann golangci-lint.
#
# ZUSAGE: Der Linter startet nur, wenn die Pruefsumme seines Quellmoduls zum Pin passt, kein
# Kommentar im Go-Code Befunde unterdrueckt und .golangci.yml dem Schema entspricht.
#
# KOPPLUNG: Die Pruefsumme setzt das Rezept in golangci-lint.mk. Die Version vergleicht vorher
# make pin-check. Die ausgenommenen Verzeichnisse entsprechen exclude in .a-check.yml.
#
# GRENZE: Die Pruefsumme nennt das Programm selbst, ein absichtlich veraendertes faellt nicht auf.
#
# AUSGAENGE: 0 ohne Befund · 1 Befund · 2 Aufruf ungeeignet oder .golangci.yml fehlerhaft ·
# sonst der Ausgang von golangci-lint, etwa 3 bei einer zu alten Go-Sprachversion.
set -euo pipefail

soll="${GOLANGCI_LINT_MODSUM:-}"
profil=".golangci.yml"

[[ $soll =~ ^h1:[A-Za-z0-9+/]{43}=$ ]] || {
	printf "lint: GOLANGCI_LINT_MODSUM '%s' hat nicht die Form h1:<Pruefsumme>.\n" "$soll" >&2
	exit 2
}
[ -r "$profil" ] || {
	printf 'lint: %s fehlt.\n' "$profil" >&2
	exit 2
}

ausgabe="$(golangci-lint version </dev/null)"
ist="keine"
[[ $ausgabe =~ mod\ sum:\ \"(h1:[^\"]+)\" ]] && ist="${BASH_REMATCH[1]}"
if [ "$ist" != "$soll" ]; then
	printf 'lint: BEFUND Pruefsumme des Quellmoduls — Soll %s, Ist %s\n' "$soll" "$ist" >&2
	exit 1
fi

# Diese Direktiven werten golangci-lint und seine Linter aus.
direktive='//[/[:space:]]*(nolint|(revive|gocyclo|gocognit|iface|lint):|permit:|@contextcheck)'
rc=0
treffer="$(find . \( -path ./.git -o -path ./.harness -o -path ./.tmp -o -path ./.claude/worktrees \) -prune \
	-o -type f -name '*.go' -exec grep -HniE "$direktive" {} +)" || rc=$?
if [ -n "$treffer" ]; then
	printf '%s\n' "$treffer" >&2
	printf 'lint: BEFUND Unterdrueckung im Quelltext, Ausnahmen gehoeren mit Grund in %s\n' "$profil" >&2
	exit 1
fi
# find meldet 1, wenn grep nichts findet.
[ "$rc" -le 1 ] || exit 2

golangci-lint config verify --config "$profil" || exit 2
golangci-lint run --config "$profil" ./...
