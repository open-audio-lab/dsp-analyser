#!/usr/bin/env bash
# web — Lockfile, Installation, Pruefungen und Bau der Web-Oberflaeche.
#
# ZUSAGE: check, bundle und bundle-check laden nichts aus dem Netz. Sie starten erst, wenn die
# installierten Pakete zum Lockfile passen. Kein Aufruf fuehrt Installationsskripte der Pakete
# aus. Umgebungsvariablen und npm-Konfiguration des Aufrufers gelten nicht.
#
# KOPPLUNG: Der Aufruf kommt aus web.mk, das vorher Node und npm gegen die Pins prueft.
#
# GRENZE: Verglichen werden Fassungen und Pruefsummen, die npm bei der Installation vermerkt hat,
# nicht der Inhalt der installierten Dateien.
#
# AUSGAENGE: 0 ohne Befund · 1 Befund · 2 Aufruf, Werkzeug oder Installation fehlt oder passt nicht ·
# sonst der Ausgang des gestarteten Werkzeugs.
set -euo pipefail

cd "$(dirname "${BASH_SOURCE[0]}")/../.."
wurzel="$PWD"
ui="$wurzel/src/adapters/driving/web/ui"
dist="$wurzel/src/adapters/driving/web/dist"

for w in node npm; do
	command -v "$w" >/dev/null || {
		printf 'web: %s fehlt, die Version steht in web.mk\n' "$w" >&2
		exit 2
	}
done

rein() {
	env -i PATH="$PATH" HOME="$HOME" TMPDIR="${TMPDIR:-/tmp}" LC_ALL=C.UTF-8 TZ=UTC CI=1 "$@"
}

paketmanager() {
	(cd "$ui" && rein npm "$@" --ignore-scripts --no-audit --no-fund --no-update-notifier \
		--userconfig=/dev/null --globalconfig=/nonexistent/npmrc --registry=https://registry.npmjs.org/)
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
	# Die Fassung eines direkten Pakets legt package.json fest. Fuer alle weiteren waehlt npm nur
	# Fassungen, die mindestens 14 Tage alt sind. Vorhandene Eintraege behaelt npm, solange sie
	# passen, ohne package-lock.json waehlt npm alle neu.
	direkt="$(rein node -p 'Object.keys(JSON.parse(fs.readFileSync(process.argv[1])).devDependencies).join()' "$ui/package.json")"
	paketmanager install --package-lock-only --min-release-age=14 --min-release-age-exclude="$direkt"
	rein node "$wurzel/tools/harness/web-installation.mjs" --lockfile "$ui" || exit 2
	;;
install)
	rein node "$wurzel/tools/harness/web-installation.mjs" --lockfile "$ui" || exit 2
	paketmanager ci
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
