#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-only
#
# Start des Datenbank-Containers von OpenWacht (läuft als root, unter tini).
#
#  1. Beim ersten Start Passwörter (40 Zeichen) und den Hauptschlüssel
#     (32 Byte, Base64) zufällig erzeugen. Sie liegen nur im Volume „geheim“:
#     /geheim/db    für PostgreSQL (Rechte 0400, Konto postgres),
#     /geheim/app   für die Zentrale (Rechte 0400, Konto 65532),
#     /geheim/traps für den Trap-Dienst (Rechte 0400, Konto 65533): sein
#                   Passwort und der Trap-Schlüssel, nicht der Hauptschlüssel.
#     Nichts davon steht in compose.yaml oder in einer .env-Datei.
#  2. Den Trap-Schlüssel bei jedem Start aus dem Hauptschlüssel ableiten
#     (trapschluessel.sh), damit er nach dem Zurückspielen einer Sicherung
#     mit anderem Hauptschlüssel wieder passt.
#  3. PostgreSQL über den Einstieg des Abbilds starten (Superuser-Passwort aus
#     der Datei, Rollen beim ersten Start aus /docker-entrypoint-initdb.d).
#  4. Daneben die Sicherungsschleife (sicherung.sh); Datenbank und pg_dump
#     nur als Konto postgres.
set -eu
G=/geheim
umask 077
mkdir -p "$G/db" "$G/app" "$G/traps" /sicherung
neu() {
	[ -s "$1" ] || { tr -dc 'A-Za-z0-9' </dev/urandom | head -c 40 >"$1.neu" && mv "$1.neu" "$1"; }
}
for n in superuser eigentuemer zentrale trapdienst; do neu "$G/db/$n"; done
if [ ! -s "$G/app/schluessel" ]; then
	head -c 32 /dev/urandom | base64 >"$G/app/schluessel.neu" && mv "$G/app/schluessel.neu" "$G/app/schluessel"
	echo "Hauptschlüssel neu erzeugt. Er liegt im Volume 'geheim'; die Sicherung nimmt ihn mit (abschaltbar im Browser)."
fi
for n in eigentuemer zentrale; do cat "$G/db/$n" >"$G/app/$n"; done
cat "$G/db/trapdienst" >"$G/traps/dienst"
sh /werkzeug/trapschluessel.sh "$G/app/schluessel" >"$G/traps/schluessel.neu" && mv "$G/traps/schluessel.neu" "$G/traps/schluessel"
cat "$G/app/schluessel" >"$G/db/schluessel"
PGU=$(id -u postgres)
PGG=$(id -g postgres)
chown -R "$PGU:$PGG" "$G/db" /sicherung
chown -R 65532:65532 "$G/app"
chown -R 65533:65533 "$G/traps"
chmod 0400 "$G"/db/* "$G"/app/* "$G"/traps/*
chmod 0500 "$G/db" "$G/app" "$G/traps"
chmod 0711 "$G"
chmod 0700 /sicherung
export POSTGRES_PASSWORD_FILE="$G/db/superuser"

docker-entrypoint.sh postgres "$@" &
PG=$!
trap 'kill -INT "$PG" 2>/dev/null' TERM INT
sh /werkzeug/sicherung.sh &
SL=$!
while :; do
	st=0
	wait "$PG" || st=$?
	kill -0 "$PG" 2>/dev/null || break
done
kill "$SL" 2>/dev/null || true
exit "$st"
