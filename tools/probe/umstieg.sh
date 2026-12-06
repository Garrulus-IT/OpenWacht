#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-only
#
# Probe des Umstiegs von der Compose-Datei bis 1.0.17 (Passwörter in .env,
# Abbild auf debian:13-slim, Befehl dienst) auf deploy/docker/compose.yaml,
# genau nach deploy/docker/LIESMICH.md, Abschnitt „Umstieg“:
#
#   A  alter Aufbau aus `git show <alt>:deploy/docker/…` mit .env, Einrichtung
#      im Browser (über die Schnittstelle), Daten anlegen.
#   B  pg_dump und Hauptschlüssel aus dem alten Aufbau, neuer Ordner, nur die
#      Datenbank starten, beides nach /sicherung, zurueckspielen.sh.
#   C  alles starten: Migrationen, gleiche Adresse und Wurzel, Anmeldung mit
#      dem alten Konto samt zweitem Faktor, Daten da, gleiche Agent-CA.
#
# Das alte Abbild baut auf debian:13-slim (hier nicht ladbar); die Probe baut
# es aus der alten Zentrale und den Wurzeln des Systems mit `docker import`
# nach (gleicher Inhalt wie das alte Abbild: Programm, Konto 65532,
# /var/lib/openwacht, Wurzeln, Befehl dienst; ohne Downloads).
#
# Aufruf im Repository (Ports 443 und 8444 auf dem Docker-Host frei):
#   sh tools/probe/umstieg.sh <alte Zentrale linux/amd64> <neues .oci.tar> [alter-stand]
set -eu
altbin=${1:?alte Zentrale fehlt}
abbild=${2:?neues .oci.tar fehlt}
alt=${3:-origin/main}
repo=$(pwd)
arbeit=$(mktemp -d)
owapi="python3 $repo/tools/probe/owapi.py"
export no_proxy="127.0.0.1,localhost${no_proxy:+,$no_proxy}" NO_PROXY="127.0.0.1,localhost${NO_PROXY:+,$NO_PROXY}"
schritt() { printf '\n=== %s\n' "$*"; }
dca() { (cd "$arbeit/alt" && docker compose "$@"); }
dcn() { (cd "$arbeit/openwacht" && docker compose "$@"); }
aufraeumen() {
	dca down -v >/dev/null 2>&1 || true
	dcn down -v >/dev/null 2>&1 || true
	rm -rf "$arbeit"
}
trap aufraeumen EXIT

schritt "A: alter Aufbau mit .env ($alt)"
mkdir -p "$arbeit/alt" "$arbeit/bild/usr/bin" "$arbeit/bild/etc/ssl/certs" "$arbeit/bild/var/lib/openwacht" "$arbeit/bild/tmp"
cp "$altbin" "$arbeit/bild/usr/bin/openwacht-zentrale"
chmod 0755 "$arbeit/bild/usr/bin/openwacht-zentrale"
cp /etc/ssl/certs/ca-certificates.crt "$arbeit/bild/etc/ssl/certs/"
printf 'root:x:0:0:root:/root:/sbin/nologin\nopenwacht:x:65532:65532:OpenWacht:/var/lib/openwacht:/sbin/nologin\n' >"$arbeit/bild/etc/passwd"
printf 'root:x:0:\nopenwacht:x:65532:\n' >"$arbeit/bild/etc/group"
chown 65532:65532 "$arbeit/bild/var/lib/openwacht" && chmod 0700 "$arbeit/bild/var/lib/openwacht"
chmod 1777 "$arbeit/bild/tmp"
tar -C "$arbeit/bild" -c . | docker import -c 'USER 65532:65532' -c 'ENV OPENWACHT_DATEN=/var/lib/openwacht HOME=/var/lib/openwacht' \
	-c 'VOLUME /var/lib/openwacht' -c 'ENTRYPOINT ["/usr/bin/openwacht-zentrale"]' -c 'CMD ["dienst"]' - openwacht-zentrale:alt-probe >/dev/null
for f in compose.yaml postgres-init.sh; do git -C "$repo" show "$alt:deploy/docker/$f" >"$arbeit/alt/$f"; done
pgalt=$(sed -n 's/^    image: \(postgres:[^ ]*\)$/\1/p' "$arbeit/alt/compose.yaml" | head -1)
docker image inspect "$pgalt" >/dev/null 2>&1 || docker tag "${PROBE_PG_ABBILD:-postgres:17.7}" "$pgalt"
cat >"$arbeit/alt/.env" <<EOF
OPENWACHT_VERSION=alt-probe
OPENWACHT_PG_ADMIN=$(head -c 18 /dev/urandom | base64 | tr -dc A-Za-z0-9)
OPENWACHT_PG_EIGENTUEMER=$(head -c 18 /dev/urandom | base64 | tr -dc A-Za-z0-9)
OPENWACHT_PG_ZENTRALE=$(head -c 18 /dev/urandom | base64 | tr -dc A-Za-z0-9)
EOF
dca up -d --pull never
i=0
until dca logs zentrale 2>/dev/null | grep -q '/einrichtung#'; do
	i=$((i + 1)); [ $i -lt 120 ] || { dca logs; exit 1; }; sleep 1
done
token=$(dca logs zentrale | sed -n 's|.*/einrichtung#||p' | head -1)
mkdir -p "$arbeit/konto"
adresse=$($owapi einrichten https://127.0.0.1 "$token" 127.0.0.1 "$arbeit/konto")
echo "alter Aufbau eingerichtet: $adresse"
psql_alt() { dca exec -T postgres psql -U postgres -X -q -At -v ON_ERROR_STOP=1 -d openwacht "$@"; }
psql_alt -c "UPDATE openwacht.tenants SET name = 'Daten aus dem alten Aufbau' WHERE parent_id IS NULL"
agentca_vorher=$(echo | openssl s_client -connect 127.0.0.1:8444 2>/dev/null | openssl x509 -noout -issuer)
wurzel_vorher=$(openssl x509 -in "$arbeit/konto/wurzel.pem" -noout -fingerprint -sha256)

schritt "B: pg_dump und Hauptschlüssel holen, neuer Ordner, zurückspielen"
dca stop zentrale
dca exec -T postgres pg_dump -U postgres -Fc openwacht >"$arbeit/umstieg.dump"
dca cp zentrale:/var/lib/openwacht/schluessel "$arbeit/umstieg.schluessel"
dca down
docker load -i "$abbild" | tail -1
mkdir -p "$arbeit/openwacht"
cp deploy/docker/compose.yaml "$arbeit/openwacht/"
if [ -n "${PROBE_PG_ABBILD:-}" ]; then
	printf 'services:\n  db:\n    image: %s\n' "$PROBE_PG_ABBILD" >"$arbeit/openwacht/compose.override.yaml"
fi
printf 'OPENWACHT_PORT=443\nOPENWACHT_NAMEN=127.0.0.1\n' >"$arbeit/openwacht/.env"
dcn up -d db
i=0
until dcn exec -T db pg_isready -q -U postgres -d openwacht 2>/dev/null; do
	i=$((i + 1)); [ $i -lt 120 ] || { dcn logs db; exit 1; }; sleep 1
done
dcn cp "$arbeit/umstieg.dump" db:/sicherung/openwacht-umstieg.dump
dcn cp "$arbeit/umstieg.schluessel" db:/sicherung/openwacht-umstieg.schluessel
dcn exec -T db sh /werkzeug/zurueckspielen.sh openwacht-umstieg.dump

schritt "C: alles starten"
dcn up -d --pull never
gesund() { curl -sf --cacert "$arbeit/konto/wurzel.pem" https://127.0.0.1/api/v1/gesund >/dev/null 2>&1; }
i=0
until gesund; do i=$((i + 1)); [ $i -lt 180 ] || { dcn logs zentrale | tail -30; exit 1; }; sleep 1; done
psql_neu() { dcn exec -T db gosu postgres psql -X -q -At -v ON_ERROR_STOP=1 -d openwacht "$@"; }
[ "$(psql_neu -c "SELECT name FROM openwacht.tenants WHERE parent_id IS NULL")" = "Daten aus dem alten Aufbau" ]
curl -sf --cacert "$arbeit/konto/wurzel.pem" https://127.0.0.1/openwacht-wurzel.crt | openssl x509 -noout -fingerprint -sha256 |
	grep -qF "$wurzel_vorher" || { echo "andere Wurzel"; exit 1; }
[ "$(echo | openssl s_client -connect 127.0.0.1:8444 2>/dev/null | openssl x509 -noout -issuer)" = "$agentca_vorher" ] ||
	{ echo "andere Agent-CA"; exit 1; }
$owapi get https://127.0.0.1 "$arbeit/konto" /api/v1/einstellungen/betriebsart | grep -q '"container": true'
i=0
until [ "$(psql_neu -c "SELECT coalesce(seen_at > now() - interval '2 minutes', false) FROM openwacht.trap_service_state")" = t ]; do
	i=$((i + 1)); [ $i -lt 120 ] || { dcn logs traps | tail -20; exit 1; }; sleep 1
done
if grep -rq 'OPENWACHT_PG_\|POSTGRES_PASSWORD:' "$arbeit/openwacht/compose.yaml" "$arbeit/openwacht/.env"; then echo "Passwort im neuen Ordner"; exit 1; fi
echo "Umstieg: gleiche Adresse, Wurzel und Agent-CA, Anmeldung mit altem Konto, Daten da, Trap-Dienst läuft"

printf '\nAlle Schritte der Umstiegs-Probe bestanden.\n'
