#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-only
#
# Rollen und Datenbank von OpenWacht, beim ersten Start des
# Datenbank-Containers (nur solange das Datenverzeichnis leer ist). Rollen
# wie unter systemd (deploy/linux/postgresql): Eigentümer (Schema,
# Migrationen), Zentrale (in openwacht_app, mit Row-Level Security) und
# Trap-Dienst (in openwacht_traps, nur die Funktionen traps_*), mit
# Passwörtern statt Peer-Anmeldung, scram-sha-256.
set -eu
psql -v ON_ERROR_STOP=1 --username postgres -d postgres \
	-v eig="$(cat /geheim/db/eigentuemer)" -v zen="$(cat /geheim/db/zentrale)" -v trp="$(cat /geheim/db/trapdienst)" <<'SQL'
SET password_encryption = 'scram-sha-256';
CREATE ROLE openwacht_app NOLOGIN;
CREATE ROLE openwacht_traps NOLOGIN;
CREATE ROLE openwacht_owner LOGIN PASSWORD :'eig';
CREATE ROLE openwacht_zentrale LOGIN PASSWORD :'zen' IN ROLE openwacht_app;
CREATE ROLE openwacht_trapdienst LOGIN PASSWORD :'trp' IN ROLE openwacht_traps;
CREATE DATABASE openwacht OWNER openwacht_owner ENCODING 'UTF8' TEMPLATE template0;
REVOKE ALL ON DATABASE openwacht FROM PUBLIC;
GRANT CONNECT ON DATABASE openwacht TO openwacht_owner, openwacht_zentrale, openwacht_trapdienst;
SQL
