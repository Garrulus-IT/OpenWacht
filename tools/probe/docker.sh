#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-only
#
# Probe des Betriebs mit Docker (deploy/docker/compose.yaml), so wie ihn ein
# Betreiber erlebt, ohne Internet:
#
#   A  Abbild laden, `docker compose up -d --pull never`, Einmal-Link aus dem
#      Log, Fingerabdruck des vorläufigen Zertifikats, Einrichtung über die
#      Schnittstelle der Einrichtungsseite (wie im Browser), danach HTTPS mit
#      der eigenen Wurzel auf dem Port des Docker-Hosts; Agent-Port mit TLS.
#   B  Geheimnisse und Härtung: Rechte 0400, Konten 65532 (Zentrale) und
#      65533 (Trap-Dienst), der Trap-Dienst ohne Hauptschlüssel, nichts in
#      compose.yaml, Datenbank nicht veröffentlicht, Container ohne root, mit
#      schreibgeschützter Wurzel und ohne Capabilities.
#   C  Traps: Gerät mit SNMP und Traps über die Schnittstelle anlegen,
#      SNMPv2-Trap an den Port des Docker-Hosts, Eintrag im Trap-Protokoll.
#   D  Sicherung: Auftrag wie „Jetzt sichern“, Datei, Prüfsumme, Schlüssel.
#   E  Zurückspielen: Daten ändern, Sicherung einspielen, alter Stand ist da.
#   F  Betriebsart: im Browser auf „hinter einem Reverse Proxy“ stellen, die
#      Zentrale startet im Container neu und antwortet auf dem Proxy-Port;
#      Notausgang `betriebsart-zuruecksetzen`, danach wieder HTTPS. Agent-CA
#      im Container: `agent-ca` zeigt den Stand, `agent-ca -neu` legt die
#      zweite CA an (Eigentümer und Hauptschlüssel aus dem Volume `geheim`).
#   G  Update: Abbild mit einer zusätzlichen Migration (in einer Kopie des
#      Repositorys gebaut), Version in compose.yaml tauschen, `up -d`: vorher
#      automatische Sicherung, dann Migration, Daten bleiben.
#
# Aufruf (als root oder mit Docker-Rechten, im Repository):
#   sh tools/probe/docker.sh dist/linux/openwacht-zentrale_<ver>_amd64.oci.tar
# Umgebung: PROBE_PG_ABBILD (Vorgabe: das aus compose.yaml), PROBE_PORT
# (18443; dazu +1 Agent-Port, +2 Proxy-Port, +3 Traps), PROBE_OHNE_UPDATE=1.
set -eu
abbild=${1:?Pfad zum .oci.tar fehlt}
repo=$(pwd)
ver=$(cat VERSION)
port=${PROBE_PORT:-18443}
aport=$((port + 1))
pport=$((port + 2))
tport=$((port + 3))
ordner=$(mktemp -d)
owapi="python3 $repo/tools/probe/owapi.py"
schritt() { printf '\n=== %s\n' "$*"; }
dc() { (cd "$ordner" && docker compose "$@"); }
aufraeumen() { dc down -v >/dev/null 2>&1 || true; rm -rf "$ordner"; }
trap aufraeumen EXIT
export no_proxy="127.0.0.1,localhost${no_proxy:+,$no_proxy}" NO_PROXY="127.0.0.1,localhost${NO_PROXY:+,$NO_PROXY}"

schritt "A: Abbild laden, Ordner mit compose.yaml, Start ohne Internet"
docker load -i "$abbild" | tail -1
cp deploy/docker/compose.yaml "$ordner/"
if [ -n "${PROBE_PG_ABBILD:-}" ]; then
	printf 'services:\n  db:\n    image: %s\n' "$PROBE_PG_ABBILD" >"$ordner/compose.override.yaml"
fi
export OPENWACHT_PORT="$port" OPENWACHT_AGENT_PORT="$aport" OPENWACHT_PROXY_PORT="127.0.0.1:$pport" OPENWACHT_TRAP_PORT="$tport" OPENWACHT_NAMEN=127.0.0.1
dc up -d --pull never
i=0
until dc logs zentrale 2>/dev/null | grep -q '/einrichtung#'; do
	i=$((i + 1)); [ $i -lt 120 ] || { dc logs; exit 1; }; sleep 1
done
dc logs zentrale >"$ordner/link.log"
token=$(sed -n 's|.*/einrichtung#||p' "$ordner/link.log" | head -1)
fp=$(sed -n 's/^.*    \([0-9A-F][0-9A-F]:[0-9A-F:]*\)$/\1/p' "$ordner/link.log" | head -1)
grep -q "https://127.0.0.1:$port/einrichtung#" "$ordner/link.log" || { cat "$ordner/link.log"; exit 1; }
i=0
until echo | openssl s_client -connect "127.0.0.1:$port" 2>/dev/null | openssl x509 -noout -fingerprint -sha256 2>/dev/null | grep -q "=$fp$"; do
	i=$((i + 1)); [ $i -lt 30 ] || { echo "Fingerabdruck passt nicht"; exit 1; }; sleep 1
done
echo "Fingerabdruck des vorläufigen Zertifikats stimmt: $fp"
adresse=$($owapi einrichten "https://127.0.0.1:$port" "$token" 127.0.0.1 "$ordner")
[ "$adresse" = "https://127.0.0.1:$port" ] || { echo "Adresse $adresse statt https://127.0.0.1:$port"; exit 1; }
gesund() { curl -sf --cacert "$ordner/wurzel.pem" "https://127.0.0.1:$port/api/v1/gesund" >/dev/null 2>&1; }
i=0
until gesund; do i=$((i + 1)); [ $i -lt 60 ] || { dc logs zentrale | tail -20; exit 1; }; sleep 0.5; done
echo "Zentrale antwortet mit dem Zertifikat der eigenen Wurzel auf Port $port"
curl -sf --cacert "$ordner/wurzel.pem" "https://127.0.0.1:$port/" | grep -q '<div id="app"'
echo | openssl s_client -connect "127.0.0.1:$aport" 2>/dev/null | openssl x509 -noout -issuer | grep -q 'OpenWacht' || { echo "Agent-Port ohne TLS der Agent-CA"; exit 1; }
echo "Agent-Port $aport antwortet mit dem Zertifikat der Agent-CA"

schritt "B: Geheimnisse und Härtung"
dc exec -T db sh -c 'stat -c "%a %u %n" /geheim/db/* /geheim/app/* /geheim/traps/*' | tee "$ordner/rechte"
if grep -v '^400 ' "$ordner/rechte"; then echo "Rechte nicht 0400"; exit 1; fi
grep -q " 65532 /geheim/app/schluessel" "$ordner/rechte"
grep -q " 65533 /geheim/traps/schluessel" "$ordner/rechte"
if dc exec -T db test -e /geheim/traps/eigentuemer || dc exec -T db sh -c 'cmp -s /geheim/traps/schluessel /geheim/app/schluessel'; then
	echo "Trap-Dienst hat mehr als sein Passwort und den Trap-Schlüssel"; exit 1
fi
for n in superuser eigentuemer zentrale trapdienst schluessel; do
	wert=$(dc exec -T db cat "/geheim/db/$n")
	if grep -qF "$wert" "$ordner"/compose*.yaml; then echo "Geheimnis $n steht in compose.yaml"; exit 1; fi
done
if grep -q 'POSTGRES_PASSWORD:' "$ordner/compose.yaml"; then echo "Passwort als Umgebungsvariable"; exit 1; fi
[ "$(docker inspect -f '{{len .HostConfig.PortBindings}}' "$(dc ps -q db)")" = 0 ] || { echo "Datenbank nach außen veröffentlicht"; exit 1; }
[ "$(docker inspect -f '{{.HostConfig.ReadonlyRootfs}} {{.Config.User}} {{.HostConfig.CapDrop}}' "$(dc ps -q zentrale)")" = "true 65532:65532 [ALL]" ]
[ "$(docker inspect -f '{{.HostConfig.ReadonlyRootfs}} {{.Config.User}} {{.HostConfig.CapDrop}}' "$(dc ps -q traps)")" = "true 65533:65533 [ALL]" ]
echo "Zentrale (65532) und Trap-Dienst (65533): schreibgeschützt, ohne root, ohne Capabilities"
psql_db() { dc exec -T db gosu postgres psql -X -q -At -v ON_ERROR_STOP=1 -d openwacht "$@"; }
[ "$(psql_db -c "SELECT count(*) FROM openwacht.tenants")" = 1 ]

schritt "C: Traps über den Port des Docker-Hosts"
i=0
until [ "$(psql_db -c "SELECT seen_at > now() - interval '2 minutes' FROM openwacht.trap_service_state")" = t ]; do
	i=$((i + 1)); [ $i -lt 90 ] || { dc logs traps | tail -20; exit 1; }; sleep 1
done
echo "Trap-Dienst meldet sich in der Datenbank (eigene Rolle)"
# Aus Sicht des Containers kommt ein Trap vom Docker-Host selbst vom Gateway
# des Netzes der Compose-Datei.
gw=$(docker network inspect -f '{{range .IPAM.Config}}{{.Gateway}}{{end}}' "$(docker inspect -f '{{range $k, $v := .NetworkSettings.Networks}}{{$k}}{{end}}' "$(dc ps -q traps)")")
$owapi trap "https://127.0.0.1:$port" "$ordner" "$gw" 127.0.0.1 "$tport"

schritt "D: Sicherung wie Jetzt sichern"
psql_db -c "UPDATE openwacht.tenants SET name = 'Stand vor der Sicherung' WHERE parent_id IS NULL"
id=$(psql_db -c "INSERT INTO openwacht.container_sicherung_lauf (art) VALUES ('hand') RETURNING id")
warte_lauf() {
	i=0
	until [ "$(psql_db -c "SELECT status FROM openwacht.container_sicherung_lauf WHERE id = $1")" = fertig ]; do
		i=$((i + 1)); [ $i -lt 90 ] || { psql_db -c "SELECT * FROM openwacht.container_sicherung_lauf"; dc logs db | tail; exit 1; }; sleep 1
	done
}
warte_lauf "$id"
datei=$(psql_db -c "SELECT datei FROM openwacht.container_sicherung_lauf WHERE id = $id")
dc exec -T db sh -c "cd /sicherung && ls -l && sha256sum -c ${datei%.dump}.sha256 && test -f ${datei%.dump}.schluessel"
dc exec -T db sh -c "cmp /sicherung/${datei%.dump}.schluessel /geheim/db/schluessel"
echo "Sicherung $datei mit Prüfsumme und Schlüssel"
[ "$(psql_db -c "SELECT lebenszeichen > now() - interval '1 minute' FROM openwacht.container_sicherung")" = t ]

schritt "E: Zurückspielen"
psql_db -c "UPDATE openwacht.tenants SET name = 'Stand nach der Sicherung' WHERE parent_id IS NULL"
dc stop zentrale traps
if dc exec -T db sh /werkzeug/zurueckspielen.sh nicht-da.dump; then echo "fehlende Datei angenommen"; exit 1; fi
dc exec -T db sh /werkzeug/zurueckspielen.sh "$datei"
dc up -d --pull never
[ "$(psql_db -c "SELECT name FROM openwacht.tenants WHERE parent_id IS NULL")" = "Stand vor der Sicherung" ]
i=0
until gesund; do i=$((i + 1)); [ $i -lt 90 ] || { dc logs zentrale | tail -20; exit 1; }; sleep 0.5; done
echo "Alter Stand zurück, Zentrale läuft wieder"

schritt "F: Betriebsart im Browser, Neustart im Container, Notausgang"
$owapi betriebsart "https://127.0.0.1:$port" "$ordner" "https://wacht.probe.example" 172.16.0.0/12 | grep -q '"neustart": true'
i=0
until curl -sf "http://127.0.0.1:$pport/api/v1/gesund" >/dev/null 2>&1; do
	i=$((i + 1)); [ $i -lt 60 ] || { dc logs zentrale | tail -20; exit 1; }; sleep 0.5
done
if gesund; then echo "HTTPS der Zentrale läuft hinter dem Proxy weiter"; exit 1; fi
[ "$(docker inspect -f '{{.RestartCount}}' "$(dc ps -q zentrale)")" = 0 ] || { echo "Container neu gestartet statt im Prozess"; exit 1; }
echo "Hinter dem Proxy: HTTP auf $pport, im selben Prozess neu gestartet"
dc exec -T zentrale openwacht-zentrale betriebsart-zuruecksetzen | tee "$ordner/notausgang"
grep -q 'docker compose restart zentrale' "$ordner/notausgang"
dc restart zentrale
i=0
until gesund; do i=$((i + 1)); [ $i -lt 90 ] || { dc logs zentrale | tail -20; exit 1; }; sleep 0.5; done
[ "$(psql_db -c "SELECT count(*) FROM openwacht.audit_log WHERE action = 'installation.betriebsart_zurueckgesetzt'")" = 1 ]
echo "Notausgang: wieder HTTPS der Zentrale auf $port"
dc exec -T zentrale openwacht-zentrale agent-ca >"$ordner/agentca" || { cat "$ordner/agentca"; exit 1; }
dc exec -T zentrale openwacht-zentrale agent-ca -neu | tee "$ordner/agentca-neu"
grep -q 'Neue Agent-CA angelegt' "$ordner/agentca-neu"
grep -q 'docker compose restart zentrale' "$ordner/agentca-neu"
[ "$(psql_db -c "SELECT count(*) FROM openwacht.agent_ca")" = 2 ] || { echo "Agent-CA: zweite CA fehlt"; exit 1; }
echo "Agent-CA im Container: Stand gelesen, zweite CA angelegt"

if [ "${PROBE_OHNE_UPDATE:-}" = 1 ]; then
	printf '\nSchritte A bis F der Docker-Probe bestanden (Update übersprungen).\n'
	exit 0
fi
schritt "G: Update mit neuer Migration, vorher Sicherung von selbst"
kopie=$(mktemp -d)
git -C "$repo" ls-files -z --cached --others --exclude-standard | (cd "$repo" && xargs -0 cp --parents -t "$kopie")
cp -r "$repo/internal/webui/dist" "$kopie/internal/webui/" 2>/dev/null || true
n=$(find "$kopie/internal/db/migrations" -name '*.sql' | sed -n 's|.*/0*\([0-9][0-9]*\)_.*|\1|p' | sort -n | tail -1)
neu=$(printf "%04d" $((n + 1)))
printf -- '-- Nur für die Probe.\nCREATE TABLE openwacht.probe_update (x integer);\n' >"$kopie/internal/db/migrations/${neu}_probe_update.sql"
(cd "$kopie" && go run ./tools/build -ohne-web -ziele linux/amd64 -version "$ver-probe" -out "$kopie/dist" >/dev/null)
docker load -i "$kopie/dist/linux/openwacht-zentrale_${ver}-probe_amd64.oci.tar" | tail -1
rm -rf "$kopie"
sed -i "s|localhost/openwacht-zentrale:$ver|localhost/openwacht-zentrale:$ver-probe|" "$ordner/compose.yaml"
vorher=$(psql_db -c "SELECT count(*) FROM openwacht.container_sicherung_lauf WHERE art = 'vor-update'")
dc up -d --pull never
i=0
until [ "$(psql_db -c "SELECT to_regclass('openwacht.probe_update') IS NOT NULL")" = t ]; do
	i=$((i + 1)); [ $i -lt 180 ] || { dc logs zentrale | tail -20; exit 1; }; sleep 1
done
[ "$(psql_db -c "SELECT count(*) FROM openwacht.container_sicherung_lauf WHERE art = 'vor-update' AND status = 'fertig'")" -gt "$vorher" ]
psql_db -c "SELECT art, status, datei, von_version, nach_version FROM openwacht.container_sicherung_lauf WHERE art = 'vor-update'"
[ "$(psql_db -c "SELECT name FROM openwacht.tenants WHERE parent_id IS NULL")" = "Stand vor der Sicherung" ]
i=0
until gesund; do i=$((i + 1)); [ $i -lt 90 ] || { dc logs zentrale | tail -20; exit 1; }; sleep 0.5; done
# Der Trap-Dienst wartet auf das neue Schema und startet dann; nicht sofort.
i=0
until dc logs traps 2>/dev/null | grep -q "Trap-Dienst gestartet"; do
	i=$((i + 1)); [ $i -lt 90 ] || { dc logs traps | tail -20; exit 1; }; sleep 1
done
echo "Update: Sicherung vor dem Update, Migration $neu eingespielt, Daten unverändert"

printf '\nAlle Schritte der Docker-Probe bestanden.\n'
