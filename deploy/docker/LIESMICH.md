# OpenWacht mit Docker

Die Zentrale von OpenWacht läuft mit Docker für sich allein: die Zentrale, der Trap-Dienst und eine eigene
PostgreSQL, eine Datei `compose.yaml`, eigene Volumes. Kein gemeinsamer Stack mit anderen Programmen, keine gemeinsame
Datenbank. Auf der Kommandozeile nur drei Schritte, alles Weitere im Browser. *English below.*

## Voraussetzungen

- Linux mit Docker Engine ab 25 und Docker Compose ab 2.23 (wegen `configs` mit Inhalt). Debian 13:
  `apt install docker.io docker-compose`. Ohne Internet: Offline-Paket (unten).
- Freie Ports auf dem Docker-Host: 8443 (Oberfläche), 8444 (Agents), 162/udp (SNMP-Traps). Alle drei lassen sich ändern.
- Die Abbilder `localhost/openwacht-zentrale:<version>` und `postgres:17.7` sind geladen oder ladbar
  (`docker load -i openwacht-zentrale_<version>_amd64.oci.tar`).

## Installieren

```sh
mkdir openwacht && cd openwacht    # compose.yaml hier hineinlegen
docker compose up -d
docker compose logs zentrale       # Einmal-Link zur Einrichtung
```

Beim ersten Start erzeugt der Datenbank-Container alle Passwörter und den Hauptschlüssel selbst (Volume `geheim`,
Dateien mit Rechten 0400). Sie stehen weder in `compose.yaml` noch in einer `.env`-Datei. Die Datenbank ist nach außen
nicht erreichbar. Der Trap-Dienst läuft in einem eigenen Container unter eigenem Konto und mit eigener Datenbankrolle;
er kennt nur den daraus abgeleiteten Trap-Schlüssel, nicht den Hauptschlüssel.

Im Log steht ein Link wie `https://<Adresse des Docker-Hosts>:8443/einrichtung#…`. Den Teil in spitzen Klammern durch
Namen oder Adresse des Docker-Hosts ersetzen (oder vorher `OPENWACHT_NAMEN` setzen, siehe unten) und im Browser
öffnen. Der Browser warnt vor dem vorläufigen Zertifikat: nur weiter, wenn er denselben SHA-256-Fingerabdruck zeigt
wie das Log. Der Einrichtungsassistent fragt wie bei der Installation unter Debian (Handbuch Kapitel 1) nach
Hauptmandant und erstem Admin samt Zwei-Faktor, Adresse und HTTPS (eigene Wurzel oder eigenes Zertifikat),
Netzfreigabe, Zeitzone und Mail. Danach gilt die Adresse mit dem Port des Docker-Hosts, etwa
`https://wacht.firma.local:8443`. Neuer Link, falls er abgelaufen ist: `docker compose restart zentrale`.

Alles Weitere in der Oberfläche unter **Einstellungen › Installation**: Adresse und Zertifikat, **Betriebsart** (hinter
einem Reverse Proxy), **eigene Wurzeln** für ausgehende Verbindungen (Mail, ntfy, Webhook, Verzeichnis, Firmen-Login
aus der eigenen PKI; im Container gibt es kein Zertifikatsverzeichnis des Systems, öffentliche Wurzeln sind eingebaut)
und **Sicherung**. Heikle Änderungen verlangen den aktuellen Code aus der Authenticator-App und stehen im Audit-Log.

Agents registrieren sich am Agent-Port des Docker-Hosts (`https://<Docker-Host>:8444`); den Einzeiler und die Pakete
gibt es wie gewohnt unter Hosts › Host hinzufügen und auf der Seite Downloads (die Downloads sind im Abbild).

## Einstellungen in compose.yaml

Nur, wenn die Vorgaben nicht passen. Entweder oben in `compose.yaml` ändern oder eine Datei `.env` daneben (nur diese
Werte, nie Passwörter):

| Variable | Vorgabe | Bedeutung |
| --- | --- | --- |
| `OPENWACHT_PORT` | `8443` | Port der Oberfläche (HTTPS) auf dem Docker-Host |
| `OPENWACHT_AGENT_PORT` | `8444` | Port für die Agents (TLS mit Client-Zertifikaten; nie hinter einen Proxy) |
| `OPENWACHT_TRAP_PORT` | `162` | Port für SNMP-Traps (UDP) |
| `OPENWACHT_PROXY_PORT` | `127.0.0.1:8080` | Port für einen Reverse Proxy (HTTP, nur vom Docker-Host erreichbar) |
| `OPENWACHT_NAMEN` | leer | Name(n) des Docker-Hosts für den Link, z. B. `wacht.firma.local,10.0.0.5` |
| `TZ` | `Europe/Berlin` | Zeitzone für den Zeitplan der Sicherung |

Mehrere Programme der Familie auf einem Docker-Host: je Programm ein eigener Ordner mit eigener `compose.yaml` und
eigenen Ports. Sie sprechen nur über ihre Schnittstellen (HTTPS, Webhooks) miteinander.

**Ping, Ports, SNMP und Traps** gehen im Container ohne Sonderrechte: Docker setzt dort
`net.ipv4.ping_group_range` und `net.ipv4.ip_unprivileged_port_start=0`. Traps kommen mit der Adresse des Absenders
an; nur Traps, die der Docker-Host selbst schickt, tragen die Adresse des Gateways des Docker-Netzes.

**Hinter einem Reverse Proxy:** In der Oberfläche unter Einstellungen › Installation › Betriebsart auf „Ein Reverse
Proxy davor“ stellen und die öffentliche Adresse eintragen. Im Container lauscht die Zentrale dann auf Port 8080; der
Proxy erreicht sie über `OPENWACHT_PROXY_PORT`. Als vertrauten Proxy die Adresse eintragen, von der der Proxy kommt
(bei einem Proxy auf dem Docker-Host meist das Gateway des Docker-Netzes, z. B. `172.18.0.1`). Agent-Port und Traps
bleiben direkt. Kommt man nicht mehr hinein:
`docker compose exec zentrale openwacht-zentrale betriebsart-zuruecksetzen && docker compose restart zentrale`.

**Agent-CA wechseln** (Handbuch Kapitel 14) geht im Container mit denselben drei Schritten:
`docker compose exec zentrale openwacht-zentrale agent-ca -neu`, später `-umstellen` und `-alte-entfernen`, nach jedem
Schritt `docker compose restart zentrale`. Ohne Option zeigt `agent-ca` den Stand.

## Sichern und Zurückspielen

Gesichert wird im Datenbank-Container (dort gibt es `pg_dump` in passender Version), in das Volume `sicherung`.
Einstellen im Browser unter Einstellungen › Installation › Sicherung: täglich zur Uhrzeit (Vorgabe 02:30), Anzahl
(Vorgabe 14), Hauptschlüssel mitsichern (Vorgabe an), „Jetzt sichern“. Vor jedem Update mit neuen Migrationen sichert
die Zentrale von selbst und migriert erst, wenn die Sicherung fertig ist (die letzten drei bleiben).

Eine Sicherung sind bis zu drei Dateien: `openwacht-<Zeit>-<Art>-<Nr>.dump` (pg_dump), `.sha256` und `.schluessel`.
**Wer das Volume `sicherung` hat, hat mit dem Schlüssel alles.** Es auf eigenen Speicher legen (in `compose.yaml` statt
`sicherung:/sicherung` einen Ordner wie `/srv/sicherung/openwacht:/sicherung`) und schützen, oder den Schlüssel
getrennt aufbewahren und das Mitsichern abschalten. Den Schlüssel selbst holen:
`docker compose exec db cat /geheim/db/schluessel`.

Zurückspielen:

```sh
docker compose stop zentrale traps
docker compose exec db sh /werkzeug/zurueckspielen.sh                   # Liste
docker compose exec db sh /werkzeug/zurueckspielen.sh <datei>.dump
docker compose up -d
```

Das Skript prüft die Prüfsumme, benennt die bisherige Datenbank in `openwacht_vor_<Zeit>` um (sie bleibt, bis man sie
löscht) und spielt die Sicherung ein. Liegt ein anderer Hauptschlüssel bei, übernimmt es ihn (der alte bleibt als
`schluessel.vor-<Zeit>`) und leitet den Trap-Schlüssel neu ab.

## Aktualisieren

Neues Abbild laden (`docker load -i openwacht-zentrale_<neu>_amd64.oci.tar` oder Offline-Paket), in `compose.yaml` die
Versionsnummer bei `image: localhost/openwacht-zentrale:` ändern (zweimal: Zentrale und Trap-Dienst), dann
`docker compose up -d`. Stehen Migrationen an, sichert die Zentrale vorher und migriert dann; der Trap-Dienst wartet,
bis das Schema passt. Schlägt die Sicherung fehl, migriert sie nicht und beendet sich mit der Meldung im Log. Zurück
zur alten Version: alte Versionsnummer eintragen und die Sicherung „vor dem Update“ zurückspielen. Das Update über die
Seite Einstellungen › Update gibt es nur unter Debian; die Agent-Updates kommen mit dem Abbild.

## Umstieg von der Compose-Datei bis 1.0.17 (Passwörter in .env)

Bis 1.0.17 lag `deploy/docker/compose.yaml` mit Passwörtern in `.env`, Abbild auf `debian:13-slim` und ohne
Trap-Empfang bei. Umstieg in einen neuen Ordner, der alte bleibt bis zum Schluss unangetastet:

```sh
# 1. Im alten Ordner: Datenbank und Hauptschlüssel herausholen
cd alt
docker compose stop zentrale
docker compose exec -T postgres pg_dump -U postgres -Fc openwacht > ../umstieg.dump
docker compose cp zentrale:/var/lib/openwacht/schluessel ../umstieg.schluessel
docker compose down                         # Volumes bleiben

# 2. Neuer Ordner mit der neuen compose.yaml, nur die Datenbank starten
cd .. && mkdir openwacht && cp compose.yaml openwacht/ && cd openwacht
docker compose up -d db
docker compose cp ../umstieg.dump db:/sicherung/openwacht-umstieg.dump
docker compose cp ../umstieg.schluessel db:/sicherung/openwacht-umstieg.schluessel
docker compose exec db sh /werkzeug/zurueckspielen.sh openwacht-umstieg.dump

# 3. Alles starten: Migrationen laufen, Adresse, HTTPS und Agents bleiben
docker compose up -d
```

Die Ports nach außen dazu passend setzen (`.env` mit `OPENWACHT_PORT=443`, wenn die alte Zentrale auf 443 lief), damit
Browser und Agents ihre Adressen behalten. Danach den Hauptschlüssel aus `umstieg.schluessel` sicher aufbewahren und
die Dateien löschen; den alten Ordner samt Volumes erst entfernen, wenn alles läuft
(`docker compose down -v` im alten Ordner). Die Passwörter der alten `.env` braucht man danach nicht mehr.

## Ohne Internet (Offline-Paket)

Auf einem Rechner mit Internet und Docker, im Repository:

```sh
go run ./tools/build -ziele alle
sh deploy/docker/offline-paket.sh -dist dist/linux -mit-docker
```

Ergebnis: `dist/linux/openwacht-docker-offline_<version>_amd64.tar` und `.tar.sha256`. Die Prüfsumme über einen
zweiten Weg übermitteln. Auf dem Server (Debian 13, ohne Internet):

```sh
sha256sum -c openwacht-docker-offline_<version>_amd64.tar.sha256
tar xf openwacht-docker-offline_<version>_amd64.tar
sudo sh openwacht-docker-offline_<version>_amd64/laden.sh      # prüft, installiert Docker bei Bedarf, lädt, legt /opt/openwacht an
cd /opt/openwacht && sudo docker compose up -d && sudo docker compose logs zentrale
```

`laden.sh` prüft jede Datei gegen `SHA256SUMS` und lehnt fremde Dateien ab. Für ein Update dasselbe mit dem neuen
Paket: Es sichert die alte `compose.yaml` als `compose.yaml.vor-<version>` und legt die neue hin; dann `docker compose up -d`.

## Notfall

- Ausgesperrt durch die Betriebsart: siehe oben.
- Sperre oder zweiter Faktor eines Kontos: `docker compose exec zentrale openwacht-zentrale entsperren -email …` bzw.
  `zweifaktor-zuruecksetzen -email …` (mit `OPENWACHT_DB_EIGENTUEMER`, im Container aus `/geheim/app/eigentuemer`).
- Protokoll: `docker compose logs -f zentrale traps db`.

## Geprüft und ungeprüft (Stand 1.0.18)

Geprüft mit `tools/probe/docker.sh` (Docker 29, Compose 5) mit einem Ersatz-Abbild für PostgreSQL 16 aus
Ubuntu-Paketen: Start ohne Internet, Link und Fingerabdruck, Einrichtung mit eigener Wurzel, Agent-Port, Rechte der
Geheimnisse, Härtung beider Container, ein SNMPv2-Trap über den Port des Docker-Hosts bis ins Trap-Protokoll, Sichern
und Zurückspielen, Betriebsart „Reverse Proxy“ mit Neustart im Container und Notausgang, Update mit Sicherung vorher;
Umstieg von einer nachgebauten alten Compose-Datei; Offline-Paket bauen und prüfen. **Ungeprüft:** das echte Abbild
`postgres:17.7` (prüft die CI auf GitHub), die alte Compose-Datei mit dem echten Abbild auf `debian:13-slim`,
Docker-Pakete aus dem Debian-13-Spiegel und `laden.sh` auf einem Debian 13 ohne Docker, Docker Desktop unter Windows,
Podman, arm64.

---

# OpenWacht with Docker (English)

The OpenWacht central server runs on its own: the server, the trap service and its own PostgreSQL, one
`compose.yaml`, its own volumes. Three steps on the command line, everything else in the browser.

```sh
mkdir openwacht && cd openwacht    # put compose.yaml here
docker compose up -d
docker compose logs zentrale       # one-time setup link
```

On first start the database container generates all passwords and the master key itself (volume `geheim`, files with
mode 0400); they are never in `compose.yaml` or a `.env` file, and the database is not published. The trap service
runs in its own container with its own account and database role and only knows the derived trap key. Open the link
from the log, replacing the part in angle brackets with the name or address of the Docker host (or set
`OPENWACHT_NAMEN` beforehand). Continue only if the browser shows the same SHA-256 fingerprint as the log. The setup
wizard asks the same as on Debian (handbook chapter 1).

Everything else is in Einstellungen › Installation (Settings › Installation): address and certificate, operating mode
(behind a reverse proxy: the server then listens on port 8080 in the container, published as `OPENWACHT_PROXY_PORT`;
agent port and traps stay direct), own root certificates for outgoing connections, and **backup**. Sensitive changes
need the current code from the authenticator app and are logged.

Settings in `compose.yaml` or a `.env` file next to it (never passwords): `OPENWACHT_PORT` (8443), `OPENWACHT_AGENT_PORT`
(8444), `OPENWACHT_TRAP_PORT` (162/udp), `OPENWACHT_PROXY_PORT` (127.0.0.1:8080), `OPENWACHT_NAMEN`, `TZ`. Ping, ports,
SNMP and traps work without extra capabilities. Several programs of the family on one host: one folder and own ports
each.

**Backup** runs in the database container into the volume `sicherung`, scheduled in the browser; before every update
with new migrations the server backs up first and only then migrates. Whoever has the volume and the key has
everything: protect it, or keep the key separately. **Restore:** `docker compose stop zentrale traps`,
`docker compose exec db sh /werkzeug/zurueckspielen.sh <file>.dump`, `docker compose up -d`. **Update:** load the new
image, change the version after `image: localhost/openwacht-zentrale:` (twice), `docker compose up -d`.
**Moving from the compose file up to 1.0.17** (passwords in `.env`): `pg_dump` and the master key from the old setup,
copy both into the volume `sicherung` of the new one and restore them with `zurueckspielen.sh` (commands above).
**Offline:** build `sh deploy/docker/offline-paket.sh -dist dist/linux -mit-docker` on a machine with internet, then
on the server `sudo sh <package>/laden.sh` and `docker compose up -d` in `/opt/openwacht`. **Locked out by the
operating mode:** `docker compose exec zentrale openwacht-zentrale betriebsart-zuruecksetzen`, then
`docker compose restart zentrale`. **Agent CA change** (handbook chapter 14): `docker compose exec zentrale
openwacht-zentrale agent-ca -neu`, later `-umstellen` and `-alte-entfernen`, each followed by
`docker compose restart zentrale`.

Untested: the real `postgres:17.7` image (checked by CI), the old compose file with the real `debian:13-slim` image,
Docker packages from the Debian 13 mirror, Docker Desktop on Windows, Podman, arm64.
