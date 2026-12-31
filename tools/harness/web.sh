#!/usr/bin/env bash
# web — Lockfile, Installation, Pruefungen und Bau der Web-Oberflaeche.
#
# ZUSAGE: check, bundle und bundle-check laden nichts aus dem Netz. Sie starten erst, wenn die
# installierten Pakete zum Lockfile passen. Kein Aufruf fuehrt Installationsskripte der Pakete
# aus. Umgebungsvariablen und pnpm-Einstellungen des Aufrufers gelten nicht.
#
# KOPPLUNG: Der Aufruf kommt aus web.mk, das vorher Node und pnpm gegen die Pins prueft.
#
# GRENZE: Verglichen werden Lockfile und Fassungen der installierten Pakete, nicht der Inhalt
# ihrer Dateien.
#
# AUSGAENGE: 0 ohne Befund · 1 Befund · 2 Aufruf, Werkzeug oder Installation fehlt oder passt nicht ·
# sonst der Ausgang des gestarteten Werkzeugs.
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/../.."
wurzel="$PWD"
ui="$wurzel/src/adapters/driving/web/ui"
dist="$wurzel/src/adapters/driving/web/dist"

for w in node pnpm; do
	command -v "$w" >/dev/null || {
		printf 'web: %s fehlt, die Version steht in web.mk\n' "$w" >&2
		exit 2
	}
done

rein() {
	env -i PATH="$PATH" HOME="$HOME" TMPDIR="${TMPDIR:-/tmp}" LC_ALL=C.UTF-8 TZ=UTC CI=1 "$@"
}

# pnpm findet weder sein Konfigurationsverzeichnis noch ~/.npmrc. Damit gelten nur die
# Einstellungen in pnpm-workspace.yaml.
paketmanager() {
	(cd "$ui" && rein PNPM_CONFIG_HOME=/nonexistent/pnpm PNPM_CONFIG_NPMRC_AUTH_FILE=/nonexistent/npmrc \
		pnpm install "$@")
}

werkzeug() {
	(cd "$ui" && rein node "node_modules/$1" "${@:2}")
}

installation() {
	rein node "$wurzel/tools/harness/web-installation.mjs" "$ui" || exit 2
}

baue() {
	werkzeug vite/bin/vite.js build --logLevel warn --outDir "$1" --emptyOutDir
}

case "${1:-}" in
lock)
	paketmanager --lockfile-only --no-frozen-lockfile
	rein node "$wurzel/tools/harness/web-installation.mjs" --lockfile "$ui" || exit 2
	;;
install)
	rein node "$wurzel/tools/harness/web-installation.mjs" --lockfile "$ui" || exit 2
	# pnpm ueberspringt eine Installation, die es fuer aktuell haelt.
	rm -rf -- "$ui/node_modules"
	paketmanager --frozen-lockfile || {
		rm -rf -- "$ui/node_modules"
		printf 'web: Installation gescheitert, die Pakete fehlen jetzt, Abhilfe: Ursache beheben, dann make web-install\n' >&2
		exit 2
	}
	installation
	;;
bundle)
	installation
	baue "$dist"
	;;
check)
	installation
	rein node --test "$wurzel/tools/harness/web-pruefungen.test.mjs"
	rein node "$wurzel/tools/harness/web-suche.mjs" "$ui"
	werkzeug svelte-check/bin/svelte-check --tsconfig ./tsconfig.json --fail-on-warnings
	werkzeug typescript/bin/tsc -p browsertest
	werkzeug vitest/vitest.mjs run
	;;
bundle-check)
	installation
	rein node --test "$wurzel/tools/harness/web-bau.test.mjs"
	neu="$(mktemp -d)"
	trap 'rm -rf -- "$neu"' EXIT
	baue "$neu/dist"
	diff -rq --no-dereference "$dist" "$neu/dist" >&2 || {
		printf 'web: BEFUND Das eingecheckte Buendel passt nicht zu den Quellen, Abhilfe: make web-bundle\n' >&2
		exit 1
	}
	;;
*)
	printf 'web: unbekannter Aufruf, erwartet lock, install, bundle, check oder bundle-check\n' >&2
	exit 2
	;;
esac
