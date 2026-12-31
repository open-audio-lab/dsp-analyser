#!/usr/bin/env bash
# acheck-fetch — holt das Binary von a-check ohne Docker aus seinem Image.
#
# ZUSAGE: Abgelegt wird nur ein Binary, dessen Kette vom gepinnten Digest ueber Index und
# Manifest bis zur Schicht geprueft ist. Bei jeder Abweichung bleibt die Ablage unveraendert.
#
# KOPPLUNG: Image, Digest und Ablage setzt das Rezept in a-check.mk. Der Ablauf folgt
# tools/harness/dcheck-fetch.sh, das ai-harness-init schreibt.
#
# GRENZE: Registry ist ghcr.io, Host ist Linux auf amd64 oder arm64.
#
# AUSGAENGE: 0 abgelegt · 1 Pruefsumme weicht ab oder das Image enthaelt kein lesbares a-check ·
# 2 Aufruf, Host, Netz, Ablage oder Antwort der Registry ungeeignet.
set -euo pipefail

ende() {
	printf 'acheck-fetch: %s Nichts abgelegt.\n' "$2" >&2
	exit "$1"
}

image="${A_CHECK_IMAGE:-}"
digest="${A_CHECK_DIGEST:-}"
ablage="${A_CHECK_CARRIER:-.harness/state/bin/a-check}"

for w in curl sha256sum tar; do
	command -v "$w" >/dev/null 2>&1 || ende 2 "$w fehlt am Host."
done
[[ $image =~ ^ghcr\.io/([a-z0-9._/-]+):v[0-9][^[:space:]]*$ ]] || ende 2 "A_CHECK_IMAGE '$image' hat nicht die Form ghcr.io/<repo>:v<version>."
repo="${BASH_REMATCH[1]}"
[[ $digest =~ ^sha256:[0-9a-f]{64}$ ]] || ende 2 "A_CHECK_DIGEST '$digest' hat nicht die Form sha256:<64 Hexziffern>."
[ "$(uname -s)" = "Linux" ] || ende 2 "Der Host ist kein Linux."
case "$(uname -m)" in
x86_64 | amd64) arch="amd64" ;;
aarch64 | arm64) arch="arm64" ;;
*) ende 2 "Die Architektur $(uname -m) wird nicht unterstuetzt." ;;
esac

tmp="$(mktemp -d "${TMPDIR:-/tmp}/acheck-fetch.XXXXXXXX")"
neu=""
trap 'rm -rf "$tmp"; [ -z "$neu" ] || rm -f "$neu"' EXIT

# hole <pfad> <digest> <datei> — laedt ein Objekt und prueft seine Bytes gegen den Digest.
hole() {
	local ist
	curl -fsSL --max-time 120 -H "Authorization: Bearer $token" -H "Accept: $medien" \
		-o "$3" "https://ghcr.io/v2/$repo/$1/$2" || ende 2 "Abruf von $1 $2 gescheitert."
	ist="$(sha256sum "$3")"
	[ "sha256:${ist%% *}" = "$2" ] || ende 1 "Pruefsumme von $1 weicht ab: Soll $2, Ist sha256:${ist%% *}."
}

medien='application/vnd.oci.image.index.v1+json, application/vnd.docker.distribution.manifest.list.v2+json, application/vnd.oci.image.manifest.v1+json, application/vnd.docker.distribution.manifest.v2+json'
token="$(curl -fsS --max-time 60 "https://ghcr.io/token?scope=repository:$repo:pull" | sed -n 's/.*"token":"\([^"]*\)".*/\1/p')" \
	|| ende 2 "Abruf des Tokens gescheitert."
[ -n "$token" ] || ende 2 "Die Registry gibt kein Token aus."

hole manifests "$digest" "$tmp/index.json"
manifest="$(tr -d '[:space:]' <"$tmp/index.json" \
	| grep -oE '"digest":"sha256:[0-9a-f]{64}","size":[0-9]+,"platform":\{"architecture":"'"$arch"'","os":"linux"' \
	| grep -oE 'sha256:[0-9a-f]{64}' | head -n1 || true)"
[ -n "$manifest" ] || ende 2 "Der Index nennt kein Manifest fuer linux/$arch."

hole manifests "$manifest" "$tmp/manifest.json"
schichten="$(tr -d '[:space:]' <"$tmp/manifest.json" \
	| grep -oE '"mediaType":"[^"]*image\.(layer|rootfs)[^"]*","digest":"sha256:[0-9a-f]{64}"' \
	| grep -oE 'sha256:[0-9a-f]{64}' || true)"
[ -n "$schichten" ] || ende 2 "Das Manifest nennt keine Schicht."

for s in $schichten; do
	hole blobs "$s" "$tmp/schicht"
	eintrag="$(tar -tf "$tmp/schicht" | grep -E '(^|/)a-check$' | head -n1 || true)"
	[ -n "$eintrag" ] || continue
	mkdir -p "$(dirname "$ablage")" || ende 2 "Das Verzeichnis fuer $ablage laesst sich nicht anlegen."
	neu="$(mktemp "$ablage.XXXXXXXX")" || ende 2 "In das Verzeichnis von $ablage laesst sich nicht schreiben."
	tar -xOf "$tmp/schicht" "$eintrag" >"$neu" || ende 1 "Der Eintrag $eintrag laesst sich nicht entpacken."
	[ -s "$neu" ] || ende 1 "Der Eintrag $eintrag ist leer."
	chmod 0755 "$neu"
	mv -f "$neu" "$ablage"
	neu=""
	printf 'acheck-fetch: %s abgelegt unter %s, geprueft gegen %s\n' "$image" "$ablage" "$digest"
	exit 0
done
ende 1 "Keine Schicht enthaelt a-check."
