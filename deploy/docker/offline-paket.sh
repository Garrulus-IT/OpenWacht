#!/bin/sh
# SPDX-License-Identifier: AGPL-3.0-only
# OpenWacht mit Docker: Offline-Paket bauen.
#
# Läuft auf einem Rechner MIT Internet und Docker. Packt alles, was ein Server
# ohne Internet (Debian 13) für OpenWacht mit Docker braucht, in eine Datei:
#
#   - das Abbild der Zentrale (dist/linux/openwacht-zentrale_<version>_<arch>.oci.tar,
#     geprüft gegen dist/linux/SHA256SUMS; es enthält auch den Trap-Dienst und
#     die Downloads für Agents und Desktop-App),
#   - das Abbild von PostgreSQL aus compose.yaml (docker save),
#   - compose.yaml, LIESMICH.md, laden.sh und SHA256SUMS,
#   - mit -mit-docker zusätzlich Docker selbst als Debian-Pakete samt
#     Abhängigkeiten (docker.io, docker-compose) aus dem Debian-13-Spiegel.
#
# Aufruf (aus dem Wurzelordner des Repositorys):
#
#   go run ./tools/build -ziele alle
#   sh deploy/docker/offline-paket.sh -dist dist/linux [-mit-docker]
#
# Optionen:
#   -dist <ordner>    Ordner mit dem .oci.tar und SHA256SUMS (Standard: dist/linux)
#   -arch <arch>      amd64 (Standard) oder arm64
#   -aus <ordner>     Ausgabeordner (Standard: wie -dist)
#   -mit-docker       Docker-Pakete für Debian 13 mitnehmen
#   -quellen <datei>  eigene sources.list für -mit-docker (z. B. Spiegel im Firmennetz)
#   -docker-pakete "<liste>"  Paketnamen für -mit-docker (Standard: "docker.io docker-compose")
#   -pg-abbild <name> anderes PostgreSQL-Abbild (nur für Proben)
#
# Ergebnis: <aus>/openwacht-docker-offline_<version>_<arch>.tar und dieselbe
# Datei mit .sha256 (über einen zweiten Weg vergleichen).
set -eu

dist=dist/linux
arch=amd64
aus=
mitdocker=
quellen=
dockerpakete="docker.io docker-compose"
pgabbild=
hier=$(dirname "$0")

fehler() {
	echo "offline-paket: $*" >&2
	exit 1
}
while [ $# -gt 0 ]; do
	case "$1" in
	-dist) dist=${2:?}; shift 2 ;;
	-arch) arch=${2:?}; shift 2 ;;
	-aus) aus=${2:?}; shift 2 ;;
	-mit-docker) mitdocker=1; shift ;;
	-quellen) quellen=${2:?}; shift 2 ;;
	-docker-pakete) dockerpakete=${2:?}; shift 2 ;;
	-pg-abbild) pgabbild=${2:?}; shift 2 ;;
	-h | -hilfe | --help) sed -n '2,32p' "$0"; exit 0 ;;
	*) fehler "unbekannte Option $1" ;;
	esac
done
[ -n "$aus" ] || aus=$dist
case "$arch" in amd64 | arm64) ;; *) fehler "Architektur $arch wird nicht unterstützt (amd64, arm64)" ;; esac
command -v docker >/dev/null 2>&1 || fehler "docker fehlt"

# 1. Abbild der Zentrale finden und prüfen.
[ -f "$dist/SHA256SUMS" ] || fehler "$dist/SHA256SUMS fehlt (erst go run ./tools/build)"
oci=
for f in "$dist"/openwacht-zentrale_*_"$arch".oci.tar; do
	[ -f "$f" ] || continue
	[ -z "$oci" ] || fehler "mehr als ein Abbild für $arch in $dist"
	oci=$f
done
[ -n "$oci" ] || fehler "kein openwacht-zentrale_*_$arch.oci.tar in $dist"
ociname=$(basename "$oci")
version=${ociname#openwacht-zentrale_}
version=${version%_"$arch".oci.tar}
case "$version" in *[!0-9A-Za-z.+~-]* | "") fehler "ungültige Version in $ociname" ;; esac
(cd "$dist" && awk -v n="$ociname" '$2 == n' SHA256SUMS | sha256sum -c --strict --quiet -) ||
	fehler "Prüfsumme von $ociname passt nicht zu $dist/SHA256SUMS"
grep -q "image: localhost/openwacht-zentrale:$version\$" "$hier/compose.yaml" ||
	fehler "compose.yaml nennt nicht Version $version (go run ./tools/build -compose)"

name=openwacht-docker-offline_${version}_${arch}
arbeit=$(mktemp -d)
trap 'rm -rf "$arbeit"' EXIT INT TERM
paket=$arbeit/$name
mkdir -p "$paket"

# 2. PostgreSQL-Abbild holen und sichern, genau in der Version aus compose.yaml.
pg=$(sed -n 's/^    image: \(postgres:[^ ]*\)$/\1/p' "$hier/compose.yaml" | head -1)
[ -n "$pg" ] || fehler "PostgreSQL-Abbild in compose.yaml nicht gefunden"
quelle=${pgabbild:-$pg}
echo "== PostgreSQL-Abbild $quelle"
docker image inspect "$quelle" >/dev/null 2>&1 || docker pull --platform "linux/$arch" "$quelle"
if [ "$quelle" != "$pg" ]; then
	docker tag "$quelle" "$pg"
fi
pgdatei=$(echo "$pg" | tr ':/' '__').tar
docker save -o "$paket/$pgdatei" "$pg"
cp "$oci" "$paket/$ociname"
cp "$hier/compose.yaml" "$hier/LIESMICH.md" "$paket/"
cp "$hier/laden.sh" "$paket/laden.sh"
printf '%s %s %s\n' "$version" "$arch" "$pg" >"$paket/ZIEL"

# 3. Docker selbst als Debian-Pakete (optional).
if [ -n "$mitdocker" ]; then
	for p in apt-get apt-ftparchive; do
		command -v "$p" >/dev/null 2>&1 || fehler "$p fehlt (Debian: apt install apt-utils)"
	done
	apt=$arbeit/apt
	mkdir -p "$apt/lists/partial" "$apt/cache/archives/partial" "$apt/leer" "$paket/pakete"
	: >"$apt/status"
	if [ -n "$quellen" ]; then
		cp "$quellen" "$apt/sources.list"
	else
		schluessel=/usr/share/keyrings/debian-archive-keyring.gpg
		[ -f "$schluessel" ] || fehler "$schluessel fehlt (apt install debian-archive-keyring)"
		cat >"$apt/sources.list" <<EOS
deb [signed-by=$schluessel] http://deb.debian.org/debian trixie main
deb [signed-by=$schluessel] http://deb.debian.org/debian trixie-updates main
deb [signed-by=$schluessel] http://security.debian.org/debian-security trixie-security main
EOS
	fi
	set -- -q \
		-o "Dir::State=$apt" -o "Dir::State::status=$apt/status" \
		-o "Dir::State::Lists=$apt/lists" -o "Dir::Cache=$apt/cache" \
		-o "Dir::Etc::SourceList=$apt/sources.list" -o "Dir::Etc::SourceParts=$apt/leer" \
		-o "Dir::Etc::Preferences=$apt/leer/keine" -o "Dir::Etc::PreferencesParts=$apt/leer" \
		-o "APT::Architecture=$arch" -o "APT::Architectures::=$arch" \
		-o "Debug::NoLocking=1" -o "APT::Sandbox::User=$(id -un)" \
		-o "Acquire::Languages=none" -o "APT::Install-Recommends=0"
	echo "== Docker-Pakete herunterladen: $dockerpakete"
	apt-get "$@" update
	# shellcheck disable=SC2086
	apt-get "$@" -y --download-only install $dockerpakete
	cp "$apt/cache/archives"/*.deb "$paket/pakete/"
	(cd "$paket/pakete" && apt-ftparchive -q packages . >Packages)
	# shellcheck disable=SC2086
	printf '%s\n' $dockerpakete >"$paket/pakete/LISTE"
fi

# 4. Prüfsummen und Archiv.
(cd "$paket" && find . -type f | sed 's|^\./||' | LC_ALL=C sort | xargs sha256sum >"$arbeit/SHA256SUMS" && mv "$arbeit/SHA256SUMS" SHA256SUMS)
mkdir -p "$aus"
tar -C "$arbeit" --sort=name --owner=0 --group=0 --numeric-owner --mode='u+rwX,go+rX,go-w' -cf "$aus/$name.tar" "$name"
(cd "$aus" && sha256sum "$name.tar" >"$name.tar.sha256")
echo "== Fertig: $aus/$name.tar"
cat "$aus/$name.tar.sha256"
