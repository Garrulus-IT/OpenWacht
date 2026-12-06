#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-only
#
# Trap-Schlüssel aus dem Hauptschlüssel ableiten, wie
# `openwacht-zentrale trapschluessel`: HMAC-SHA256 über „openwacht traps v1“
# mit dem Hauptschlüssel (32 Byte, Base64) als Schlüssel, Ausgabe Base64.
#
#   sh trapschluessel.sh <datei mit dem Hauptschlüssel>
#
# Nur mit sh, base64, od, sha256sum und cut (im Datenbank-Container gibt es
# das Programm der Zentrale nicht). Der Trap-Dienst bekommt so nur diesen
# Schlüssel, nie den Hauptschlüssel. Ein Test prüft das Ergebnis gegen Go.
#
# Die Bytes stehen als Oktal-Escapes im Format von printf; nur so gibt sh
# Binärdaten (auch Null-Bytes) weiter. Die Variablen enthalten nur Escapes,
# die das Skript selbst erzeugt.
# shellcheck disable=SC2059
set -eu
[ $# -eq 1 ] || { echo "Aufruf: sh trapschluessel.sh <hauptschluessel>" >&2; exit 2; }
ipad=""
opad=""
n=0
for b in $(base64 -d <"$1" | od -An -v -tu1); do
	ipad="$ipad$(printf '\\%03o' $((b ^ 54)))"
	opad="$opad$(printf '\\%03o' $((b ^ 92)))"
	n=$((n + 1))
done
[ "$n" -eq 32 ] || { echo "Hauptschlüssel hat $n statt 32 Byte" >&2; exit 1; }
while [ "$n" -lt 64 ]; do
	ipad="$ipad\\066"
	opad="$opad\\134"
	n=$((n + 1))
done
oktal() {
	h=$1
	o=""
	while [ -n "$h" ]; do
		rest=${h#??}
		o="$o$(printf '\\%03o' $((0x${h%"$rest"})))"
		h=$rest
	done
	printf '%s' "$o"
}
innen=$( { printf "$ipad"; printf '%s' "openwacht traps v1"; } | sha256sum | cut -c1-64)
aussen=$( { printf "$opad"; printf "$(oktal "$innen")"; } | sha256sum | cut -c1-64)
printf "$(oktal "$aussen")" | base64
