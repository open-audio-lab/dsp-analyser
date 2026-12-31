#!/usr/bin/env bash
# lint — prueft Herkunft, Direktiven und Schema und startet dann golangci-lint.
#
# ZUSAGE: Der Linter startet nur, wenn die Pruefsumme seines Quellmoduls zum Pin passt, kein
# Kommentar im Go-Code Befunde unterdrueckt oder ihn als erzeugt kennzeichnet und .golangci.yml
# dem Schema entspricht.
#
# KOPPLUNG: Die Pruefsumme setzt das Rezept in golangci-lint.mk. Die Version vergleicht vorher
# make pin-check. Die ausgenommenen Verzeichnisse entsprechen exclude in .a-check.yml.
#
# GRENZE: Die Pruefsumme nennt das Programm selbst, ein absichtlich veraendertes faellt nicht auf.
#
# AUSGAENGE: 0 ohne Befund · 1 Befund · 2 Aufruf ungeeignet, Go-Datei unlesbar, .golangci.yml
# fehlerhaft oder Go-Sprachversion des Linters zu alt · sonst der Ausgang von golangci-lint.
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

# Was golangci-lint oder seine Linter dazu bringt, Befunde wegzulassen: ihre Direktiven, ein
# umgeschriebener Dateiname (//line) und die Kennzeichnung als erzeugte Datei.
muster='//[/[:space:]]*(nolint([^[:alnum:]_-]|$)|revive:(disable|enable)|(gocyclo|gocognit|iface):ignore|lint:(file-)?ignore|permit:|@contextcheck)'
muster+='|/[/*]line[[:space:]]|(code generated|created by cgo).*do not edit'

liste="$(find . \( -path ./.git -o -path ./.harness -o -path ./.tmp -o -path ./.claude/worktrees \
	-o -path ./src/adapters/driving/web/ui/node_modules \) -prune \
	-o \( -type f -o -type l \) -name '*.go' -print)" || exit 2
if [ -n "$liste" ]; then
	mapfile -t dateien <<<"$liste"
	rc=0
	grep -HniE -- "$muster" "${dateien[@]}" >&2 || rc=$?
	case "$rc" in
	0)
		printf 'lint: BEFUND Unterdrueckung im Quelltext, Ausnahmen gehoeren mit Grund in %s\n' "$profil" >&2
		exit 1
		;;
	1) ;;
	*) exit 2 ;;
	esac
fi

golangci-lint config verify --config "$profil" || exit 2
golangci-lint run --config "$profil" ./...
