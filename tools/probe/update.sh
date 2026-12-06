#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-only
#
# Update-Probe einer Installation ohne Docker auf diesen Stand (ab 1.0.18):
#
#   A  alten Stand (Vorgabe origin/main) aus einem Worktree bauen, Datenbank
#      anlegen, Zentrale mit HTTPS der Zentrale starten, Einrichtung über die
#      Einrichtungsseite wie im Browser (eigene Wurzel), Daten anlegen.
#   B  neuen Stand: migrieren (Betriebsart, Sicherung im Container), starten
#      mit denselben Optionen: dieselbe Wurzel, Anmeldung geht, Daten da.
#   C  Betriebsart im Browser auf „Reverse Proxy“: Die Zentrale beendet sich
#      mit 75 für den Neustart (wie unter systemd), startet hinter dem Proxy;
#      Notausgang betriebsart-zuruecksetzen, danach wieder HTTPS.
#   D  ältere Installation hinter einem Reverse Proxy per Startoptionen
#      (-basis-url, -adresse auf Loopback): läuft nach dem Update unverändert,
#      die Seite zeigt „aus Startoptionen“.
#
# Ohne systemd: Die Zentrale lauscht mit -adresse auf einem Port statt auf dem
# Socket von systemd (der Weg über openwacht-zentrale.socket ist in der
# Installations-Probe und in den Tests).
#
# Aufruf im Repository (PostgreSQL wie für die Tests, Rolle openwacht_app
# vorhanden oder anlegbar):
#   PROBE_PG="host=127.0.0.1 port=54329 user=postgres" sh tools/probe/update.sh [alter-stand]
set -eu
alt=${1:-origin/main}
repo=$(pwd)
pg=${PROBE_PG:-host=127.0.0.1 port=54329 user=postgres}
port=${PROBE_PORT:-19443}
arbeit=$(mktemp -d)
owapi="python3 $repo/tools/probe/owapi.py"
export no_proxy="127.0.0.1,localhost${no_proxy:+,$no_proxy}" NO_PROXY="127.0.0.1,localhost${NO_PROXY:+,$NO_PROXY}"
schritt() { printf '\n=== %s\n' "$*"; }
pid=
stoppe() {
	if [ -n "$pid" ]; then
		kill "$pid" 2>/dev/null || true
		wait "$pid" 2>/dev/null || true
		pid=
	fi
}
aufraeumen() {
	stoppe
	git -C "$repo" worktree remove --force "$arbeit/alt" >/dev/null 2>&1 || true
	psql "$pg dbname=postgres" -q -c "DROP DATABASE IF EXISTS uprobe WITH (FORCE)" >/dev/null 2>&1 || true
	rm -rf "$arbeit"
}
trap aufraeumen EXIT

schritt "A: alter Stand $alt"
git -C "$repo" worktree add -q --detach "$arbeit/alt" "$alt"
(cd "$arbeit/alt/web" && npm ci --silent >/dev/null 2>&1 && npm run --silent build >/dev/null 2>&1)
v=github.com/garrulus-it/openwacht/internal/version.Version
(cd "$arbeit/alt" && go build -ldflags "-X $v=$(cat VERSION)" -o "$arbeit/zentrale-alt" ./cmd/zentrale)
(cd "$repo" && go build -ldflags "-X $v=$(cat VERSION)" -o "$arbeit/zentrale-neu" ./cmd/zentrale)
echo "alt: $("$arbeit/zentrale-alt" -version)  neu: $("$arbeit/zentrale-neu" -version)"
psql "$pg dbname=postgres" -q -v ON_ERROR_STOP=1 <<'SQL'
DROP DATABASE IF EXISTS uprobe WITH (FORCE);
DO $$ BEGIN
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'openwacht_app') THEN CREATE ROLE openwacht_app NOLOGIN; END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'openwacht_traps') THEN CREATE ROLE openwacht_traps NOLOGIN; END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'uprobe_owner') THEN CREATE ROLE uprobe_owner LOGIN; END IF;
  IF NOT EXISTS (SELECT 1 FROM pg_roles WHERE rolname = 'uprobe_app') THEN CREATE ROLE uprobe_app LOGIN IN ROLE openwacht_app; END IF;
END $$;
CREATE DATABASE uprobe OWNER uprobe_owner;
SQL
export OPENWACHT_DB_EIGENTUEMER="$pg user=uprobe_owner dbname=uprobe" OPENWACHT_DB="$pg user=uprobe_app dbname=uprobe"
"$arbeit/zentrale-alt" schluessel >"$arbeit/schluessel" && chmod 0600 "$arbeit/schluessel"
"$arbeit/zentrale-alt" migrieren
starte() { # $1 = Programm, Rest = Optionen
	p=$1
	shift
	"$p" starten -schluessel "$arbeit/schluessel" "$@" >>"$arbeit/log" 2>&1 &
	pid=$!
}
https_ok() { curl -sf --cacert "$arbeit/wurzel.pem" "https://127.0.0.1:$port/api/v1/gesund" >/dev/null 2>&1; }
warte() { # $1 = Befehl
	i=0
	until eval "$1"; do
		i=$((i + 1)); [ $i -lt 120 ] || { tail -30 "$arbeit/log"; exit 1; }; sleep 0.5
	done
}
starte "$arbeit/zentrale-alt" -adresse "0.0.0.0:$port"
sleep 1
"$arbeit/zentrale-alt" einrichtungslink >"$arbeit/link" 2>&1 || true
token=$(sed -n 's|.*/einrichtung#||p' "$arbeit/link" | head -1)
[ -n "$token" ] || { cat "$arbeit/link" "$arbeit/log"; exit 1; }
warte "curl -sk https://127.0.0.1:$port/api/v1/gesund >/dev/null"
$owapi einrichten "https://127.0.0.1:$port" "$token" 127.0.0.1 "$arbeit" >/dev/null
# Bis 1.0.17 stand die IP-Adresse im CN; OpenSSL (curl) lehnt das gegen die
# Name Constraints der Wurzel ab. Der neue Stand erneuert es beim Start.
warte "curl -skf https://127.0.0.1:$port/api/v1/gesund >/dev/null"
psql "$OPENWACHT_DB_EIGENTUEMER" -q -c "UPDATE openwacht.tenants SET name = 'Daten vom alten Stand' WHERE parent_id IS NULL"
wurzel_vorher=$(openssl x509 -in "$arbeit/wurzel.pem" -noout -fingerprint -sha256)
stoppe
echo "alter Stand eingerichtet, HTTPS mit eigener Wurzel"

schritt "B: Update auf den neuen Stand"
"$arbeit/zentrale-neu" migrieren
[ "$(psql "$OPENWACHT_DB_EIGENTUEMER" -At -c "SELECT to_regclass('openwacht.container_sicherung') IS NOT NULL AND
	EXISTS (SELECT 1 FROM information_schema.columns WHERE table_schema = 'openwacht' AND table_name = 'settings' AND column_name = 'proxy_url')")" = t ]
starte "$arbeit/zentrale-neu" -adresse "0.0.0.0:$port"
warte https_ok
echo | openssl s_client -connect "127.0.0.1:$port" 2>/dev/null | openssl x509 -noout -subject | grep -qv '127.0.0.1' ||
	{ echo "Serverzertifikat nicht erneuert (IP im CN)"; exit 1; }
curl -sf "https://127.0.0.1:$port/openwacht-wurzel.crt" --cacert "$arbeit/wurzel.pem" | openssl x509 -noout -fingerprint -sha256 |
	grep -qF "$wurzel_vorher" || { echo "andere Wurzel nach dem Update"; exit 1; }
$owapi get "https://127.0.0.1:$port" "$arbeit" /api/v1/einstellungen/betriebsart | tee "$arbeit/betrieb.json" | grep -q '"art": "eigenes-https"'
[ "$(psql "$OPENWACHT_DB_EIGENTUEMER" -At -c "SELECT name FROM openwacht.tenants WHERE parent_id IS NULL")" = "Daten vom alten Stand" ]
echo "Update: dieselbe Wurzel, Anmeldung geht, Daten da, Betriebsart HTTPS der Zentrale"

schritt "C: Betriebsart im Browser, Neustart wie unter systemd, Notausgang"
stoppe
INVOCATION_ID=probe starte "$arbeit/zentrale-neu" -adresse "0.0.0.0:$port"
warte https_ok
$owapi betriebsart "https://127.0.0.1:$port" "$arbeit" "https://wacht.probe.example" 127.0.0.1 | grep -q '"neustart": true'
set +e
wait "$pid"
rc=$?
set -e
pid=
[ "$rc" = 75 ] || { echo "Exit-Code $rc statt 75"; tail -20 "$arbeit/log"; exit 1; }
starte "$arbeit/zentrale-neu"
warte "curl -sf http://127.0.0.1:8080/api/v1/gesund >/dev/null"
if https_ok; then echo "HTTPS läuft hinter dem Proxy weiter"; exit 1; fi
curl -sf -H 'X-Forwarded-For: 203.0.113.9' http://127.0.0.1:8080/ | grep -q '<div id="app"'
echo "hinter dem Proxy auf 127.0.0.1:8080"
stoppe
"$arbeit/zentrale-neu" betriebsart-zuruecksetzen | grep -q zurückgesetzt
starte "$arbeit/zentrale-neu" -adresse "0.0.0.0:$port"
warte https_ok
echo "Notausgang: wieder HTTPS der Zentrale"
stoppe

schritt "D: ältere Installation hinter einem Proxy per Startoptionen"
starte "$arbeit/zentrale-neu" -adresse 127.0.0.1:18080 -basis-url https://alt.probe.example -proxy 127.0.0.1/32
warte "curl -sf http://127.0.0.1:18080/api/v1/gesund >/dev/null"
stoppe
echo "Startoptionen gelten unverändert"

printf '\nAlle Schritte der Update-Probe bestanden.\n'
