#!/bin/sh
# Blobgate installer. All it needs is Docker:
#
#   sh -c "$(curl -fsSL https://raw.githubusercontent.com/lehenna/blobgate/main/install.sh)"
#
# It is kept in /opt/blobgate (or ~/blobgate if you are not root; BLOBGATE_DIR
# changes it). Run its install.sh again to update, change the settings or
# uninstall. Inside a copy of the repository, it builds the image from that copy
# instead of downloading it.
set -eu
export MSYS_NO_PATHCONV=1 # Git Bash: do not translate container paths

REPO=lehenna/blobgate
NAME=blobgate
VOLUME=blobgate_data
SERVICE=${NAME}_blobgate
DOCS=https://github.com/$REPO/blob/main/docs

# ---------------------------------------------------------------- Output

if [ -t 1 ] && [ -z "${NO_COLOR:-}" ]; then
	B=$(printf '\033[1m') D=$(printf '\033[2m') G=$(printf '\033[32m')
	Y=$(printf '\033[33m') R=$(printf '\033[31m') N=$(printf '\033[0m')
else
	B='' D='' G='' Y='' R='' N=''
fi

say() { printf '%s\n' "$*"; }
step() { printf '\n%s%s%s\n' "$B" "$*" "$N"; }
ok() { printf '%s✓%s %s\n' "$G" "$N" "$*"; }
warn() { printf '%s!%s %s\n' "$Y" "$N" "$*"; }
die() {
	printf '\n%s✗ %s%s\n' "$R" "$*" "$N" >&2
	exit 1
}

# Answers are left in REPLY.
input() { IFS= read -r REPLY || die 'Installation canceled.'; }

ask() { # question, default value
	if [ -n "$2" ]; then printf '%s %s[%s]%s: ' "$1" "$D" "$2" "$N"; else printf '%s: ' "$1"; fi
	input
	[ -n "$REPLY" ] || REPLY=$2
}

ask_secret() { # question
	printf '%s: ' "$1"
	if [ -t 0 ]; then
		trap 'stty echo; exit 130' INT TERM
		stty -echo
		input
		stty echo
		trap - INT TERM
		say
	else
		input
	fi
}

confirm() { # question, y|n by default
	while :; do
		if [ "$2" = y ]; then ask "$1 (Y/n)" ''; else ask "$1 (y/N)" ''; fi
		case ${REPLY:-$2} in
		[yY]*) return 0 ;;
		[nN]*) return 1 ;;
		esac
	done
}

choose() { # question, default option, options...
	step "$1"
	default=$2
	shift 2
	i=0
	for option; do
		i=$((i + 1))
		say "  $i) $option"
	done
	while :; do
		ask 'Choose' "$default"
		case $REPLY in
		'' | *[!0-9]* | ????*) ;;
		*) [ "$REPLY" -ge 1 ] && [ "$REPLY" -le $# ] && return 0 ;;
		esac
		warn "Enter a number from 1 to $#."
	done
}

# ------------------------------------------------------------ Settings

reset_config() {
	unset BLOBGATE_IMAGE BLOBGATE_MASTER_KEY BLOBGATE_ADMIN_PASSWORD
	MODE='' NETWORK='' BIND='' PANEL_PORT=2562 API_PORT=2563 OPEN_API=yes NODE='' CDN_PORT=2564 OPEN_CDN=no
	BLOBGATE_CDN_ADDR=0.0.0.0:2564 BLOBGATE_PUBLIC_URL='' BLOBGATE_TRUSTED_PROXIES='' BLOBGATE_MAX_UPLOADS=16
	BLOBGATE_IMAGE='' BLOBGATE_MASTER_KEY='' BLOBGATE_ADMIN_PASSWORD=''
	DATABASE=sqlite DATABASE_SECRET=''
	# It can be given on the command line to skip typing it.
	GIVEN_DATABASE_URL=${BLOBGATE_DATABASE_URL:-} BLOBGATE_DATABASE_URL=''
}

# Works both for Docker Compose and to be read by this script.
save_config() {
	old_umask=$(umask)
	umask 077
	cat >.env.tmp <<END
# Created by install.sh. Contains secrets: do not share it or commit it to git.
MODE='$MODE'
NETWORK='$NETWORK'
BIND='$BIND'
PANEL_PORT='$PANEL_PORT'
API_PORT='$API_PORT'
OPEN_API='$OPEN_API'
CDN_PORT='$CDN_PORT'
OPEN_CDN='$OPEN_CDN'
NODE='$NODE'
BLOBGATE_IMAGE='$BLOBGATE_IMAGE'
BLOBGATE_PUBLIC_URL='$BLOBGATE_PUBLIC_URL'
BLOBGATE_CDN_ADDR='$BLOBGATE_CDN_ADDR'
BLOBGATE_TRUSTED_PROXIES='$BLOBGATE_TRUSTED_PROXIES'
BLOBGATE_MAX_UPLOADS='$BLOBGATE_MAX_UPLOADS'
DATABASE='$DATABASE'
DATABASE_SECRET='$DATABASE_SECRET'
END
	# In Swarm, Docker keeps the secrets.
	if [ "$MODE" != swarm ]; then
		cat >>.env.tmp <<END
BLOBGATE_MASTER_KEY='$BLOBGATE_MASTER_KEY'
BLOBGATE_ADMIN_PASSWORD='$BLOBGATE_ADMIN_PASSWORD'
BLOBGATE_DATABASE_URL='$BLOBGATE_DATABASE_URL'
END
	fi
	mv .env.tmp .env
	umask "$old_umask"
}

random() { head -c "$1" /dev/urandom | base64 | tr -d '\n' | tr '+/' '-_'; }

exists() { docker "$1" inspect "$2" >/dev/null 2>&1; } # volume|secret|network|service|container, name

# --------------------------------------------------------------- Download

latest_release() {
	url=$(curl -fsSLI -o /dev/null -w '%{url_effective}' "https://github.com/$REPO/releases/latest" 2>/dev/null) || return 0
	case ${url##*/} in v[0-9]*) printf %s "${url##*/}" ;; esac
}

# Puts the files of the published version in this folder and continues with its
# installer. Returns without changes if offline and a version is already here.
download() {
	command -v curl >/dev/null 2>&1 || die 'curl is needed to download Blobgate.'
	release=${BLOBGATE_VERSION:-}
	if [ -n "$release" ]; then release=v${release#v}; else release=$(latest_release); fi
	if [ -z "$release" ]; then
		[ -f VERSION ] && [ -f deploy/swarm.yml ] || die "No published version found at https://github.com/$REPO/releases. Check the connection."
		warn 'Could not check for a new version: continuing with the one already downloaded.'
		return 0
	fi
	say "Downloading Blobgate ${release#v} to $PWD"
	files='install.sh VERSION deploy/swarm.yml deploy/swarm.postgres.yml deploy/compose.yml deploy/compose.panel-port.yml deploy/compose.api-port.yml deploy/compose.cdn-port.yml'
	mkdir -p deploy
	for file in $files; do
		curl -fsSL "https://raw.githubusercontent.com/$REPO/$release/$file" -o "$file.new" || die "Could not download $file from version $release."
	done
	for file in $files; do mv "$file.new" "$file"; done
	export BLOBGATE_RELEASE="$release"
	# With "curl | sh" the input is the script itself: answers come from the terminal.
	if [ ! -t 0 ] && [ -z "${BLOBGATE_NO_TTY:-}" ] && (: </dev/tty) 2>/dev/null; then
		exec sh ./install.sh </dev/tty
	fi
	exec sh ./install.sh
}

# Decides where Blobgate comes from and moves to its folder.
locate() {
	FROM_SOURCE=no
	case $0 in *install.sh) here=$(cd "$(dirname "$0")" && pwd) ;; *) here='' ;; esac
	if [ -n "$here" ] && [ -f "$here/deploy/swarm.yml" ]; then
		cd "$here"
		if [ -f Dockerfile ]; then FROM_SOURCE=yes; fi
	else
		if [ "$(id -u)" = 0 ]; then dir=/opt/blobgate; else dir=$HOME/blobgate; fi
		dir=${BLOBGATE_DIR:-$dir}
		mkdir -p "$dir" 2>/dev/null && cd "$dir" || die "Could not create the folder $dir."
	fi
	[ $FROM_SOURCE = yes ] || [ -n "${BLOBGATE_RELEASE:-}" ] || download
	RELEASE=$(cat VERSION)
	AGAIN="sh $PWD/install.sh"
	[ -z "${SUDO_USER:-}" ] || AGAIN="sudo $AGAIN"
}

# --------------------------------------------------------------- Detection

check_docker() {
	command -v docker >/dev/null 2>&1 || die 'Docker was not found. Install it from https://docs.docker.com/engine/install/ and run this installer again.'
	if ! docker info >/dev/null 2>&1; then
		docker info 2>&1 | tail -n 3 >&2 || true
		die 'Docker is not responding. Check that it is running and that your user can use it; otherwise, repeat the same command with sudo in front.'
	fi
}

detect() {
	info=$(docker info --format '{{.Swarm.LocalNodeState}} {{.Swarm.ControlAvailable}} {{.Swarm.NodeID}}')
	# shellcheck disable=SC2086
	set -- $info
	SWARM=no NODE_ID=''
	case "${1:-} ${2:-}" in
	'active true') SWARM=manager NODE_ID=${3:-} ;;
	active*) SWARM=worker ;;
	esac
	if docker compose version >/dev/null 2>&1; then CONTAINER_MODE=compose; else CONTAINER_MODE=docker; fi

	case $SWARM in
	manager) ok 'Docker Swarm detected (this server is a manager).' ;;
	worker) warn 'This server is a Swarm worker: a regular container will be installed here. For a stack, run the installer on a manager.' ;;
	*) if [ $CONTAINER_MODE = compose ]; then ok 'Docker with Compose detected.'; else ok 'Docker detected (without Compose, which is not needed).'; fi ;;
	esac
}

# ---------------------------------------------------------------- Questions

configure() {
	choose 'How will you reach the panel?' 1 \
		'With a domain and HTTPS, through a proxy (Nginx Proxy Manager, Traefik, Caddy...)' \
		'Over the private network or Tailscale, with the server IP' \
		'Only from this server (127.0.0.1)'
	NETWORK=$NAME BIND='' OPEN_API=yes OPEN_CDN=no BLOBGATE_TRUSTED_PROXIES='' NODE=''
	MODE=$CONTAINER_MODE
	case $REPLY in
	1) ask_proxy ;;
	2) ask_private ;;
	3)
		BIND=127.0.0.1
		ask_apps_network
		ask_cdn
		ask_ports
		BLOBGATE_PUBLIC_URL=http://$BIND:$PANEL_PORT
		;;
	esac
	if [ -n "$BIND" ] && [ $SWARM = manager ]; then
		say "${D}A regular container will be used: Swarm cannot publish ports on a single IP.$N"
	fi
	[ "$MODE" != swarm ] || NODE=$NODE_ID
}

ask_proxy() {
	while :; do
		ask 'Panel domain (for example, blobgate.mydomain.com)' "$(printf %s "$BLOBGATE_PUBLIC_URL" | sed -n 's|^https://||p')"
		domain=$(printf %s "$REPLY" | sed 's|^https\{0,1\}://||; s|/*$||')
		case $domain in
		'' | *[!A-Za-z0-9.:-]* | .* | -*) warn 'Enter only the domain.' ;;
		*.*) break ;;
		*) warn 'Enter the full domain.' ;;
		esac
	done
	BLOBGATE_PUBLIC_URL=https://$domain
	ask_network
	if [ -n "$NETWORK" ]; then
		[ $SWARM != manager ] || MODE=swarm
		ask_cdn
		return 0
	fi
	# Proxy installed on the server itself, outside Docker.
	NETWORK=$NAME BIND=127.0.0.1
	ask_cdn
	ask_ports
}

cdn_on() { [ "$BLOBGATE_CDN_ADDR" != off ]; }

# The CDN always listens inside Docker; opening it on the server is separate.
ask_cdn() {
	default=y
	cdn_on || default=n
	if ! confirm 'Turn on the CDN (public downloads of the folders you choose in the panel)?' $default; then
		BLOBGATE_CDN_ADDR=off
		return 0
	fi
	BLOBGATE_CDN_ADDR=0.0.0.0:2564
	[ -n "$BIND" ] || return 0
	# On the server itself nothing is exposed; on any other IP, only if asked.
	default=n
	[ "$BIND" != 127.0.0.1 ] || default=y
	! confirm "Also open the CDN on $BIND, outside Docker?" $default || OPEN_CDN=yes
}

# Overlay networks on a manager; bridge networks elsewhere.
list_networks() {
	if [ $SWARM = manager ]; then driver=overlay; else driver=bridge; fi
	networks=$(docker network ls --filter "driver=$driver" --format '{{.Name}}' | grep -vxE "ingress|bridge|docker_gwbridge|$NAME" || true)
}

# With the panel on an IP, the API can be left only to the containers of a network.
ask_apps_network() {
	list_networks
	default='' i=0 excluded=''
	set --
	for net in $networks; do
		# A regular container can only join "attachable" overlay networks.
		if [ $SWARM = manager ] && [ "$(docker network inspect --format '{{.Attachable}}' "$net")" != true ]; then
			excluded="$excluded $net"
			continue
		fi
		i=$((i + 1))
		set -- "$@" "$net"
		case $net in *proxy* | *npm* | *traefik* | *caddy*) [ -n "$default" ] || default=$i ;; esac
	done
	if [ -n "$excluded" ]; then
		say
		warn "These do not accept regular containers (not attachable):$excluded"
		say '  What to do: '"$DOCS"'/installation.md#non-attachable-network'
	fi
	choose 'Which Docker network are the apps that will use the API in?' "${default:-$(($# + 2))}" "$@" \
		'Create a new network (blobgate_net)' \
		"None: only use Blobgate's own network"
	if [ "$REPLY" -le $# ]; then
		shift $((REPLY - 1))
		NETWORK=$1
	elif [ "$REPLY" -eq $(($# + 1)) ]; then
		NETWORK=blobgate_net
	else
		return 0
	fi
	confirm "Also open the API on $BIND, outside Docker?" n || OPEN_API=no
}

ask_network() {
	list_networks
	default='' i=0
	set --
	for net in $networks; do
		i=$((i + 1))
		set -- "$@" "$net"
		case $net in *proxy* | *npm* | *traefik* | *caddy*) [ -n "$default" ] || default=$i ;; esac
	done
	[ $# -gt 0 ] || default=1
	choose 'Which Docker network is your proxy in?' "$default" "$@" \
		'Create a new network (proxy_net)' \
		'None: the proxy is installed directly on the server'
	if [ "$REPLY" -le $# ]; then
		shift $((REPLY - 1))
		NETWORK=$1
	elif [ "$REPLY" -eq $(($# + 1)) ]; then
		NETWORK=proxy_net
	else
		NETWORK=''
	fi
}

is_ipv4() {
	printf %s "$1" | grep -Eq '^((25[0-5]|2[0-4][0-9]|1?[0-9]?[0-9])\.){3}(25[0-5]|2[0-4][0-9]|1?[0-9]?[0-9])$'
}

is_private() { # RFC 1918, Tailscale (100.64.0.0/10) and localhost
	printf %s "$1" | grep -Eq '^(10\.|127\.|192\.168\.|172\.(1[6-9]|2[0-9]|3[01])\.|100\.(6[4-9]|[7-9][0-9]|1[01][0-9]|12[0-7])\.)'
}

ask_private() {
	ts=$(tailscale ip -4 2>/dev/null | head -n 1 || true)
	ips=$ts
	for ip in $(hostname -I 2>/dev/null || true); do
		# 172.x usually belongs to Docker's internal networks.
		case $ip in "$ts" | 172.* | *:*) continue ;; esac
		! is_private "$ip" || ips="$ips $ip"
	done
	set --
	for ip in $ips; do
		if [ "$ip" = "$ts" ]; then set -- "$@" "$ip (Tailscale)"; else set -- "$@" "$ip"; fi
	done
	BIND=''
	if [ $# -gt 0 ]; then
		choose 'Which IP should it listen on?' 1 "$@" 'Enter another one'
		if [ "$REPLY" -le $# ]; then
			shift $((REPLY - 1))
			BIND=${1%% *}
		fi
	fi
	while [ -z "$BIND" ]; do
		ask 'IP of this server in the private network' ''
		if ! is_ipv4 "$REPLY"; then
			warn 'Enter an IPv4, for example 192.168.1.10.'
		elif is_private "$REPLY"; then
			BIND=$REPLY
		else
			warn "$REPLY is not a private IP: passwords would travel unencrypted over the internet, and Docker publishes ports even if UFW blocks them."
			ip=$REPLY
			! confirm 'Use it anyway?' n || BIND=$ip
		fi
	done
	ask_apps_network
	ask_cdn
	ask_ports
	BLOBGATE_PUBLIC_URL=http://$BIND:$PANEL_PORT
}

ask_ports() {
	taken=''
	ask_free_port 'Panel port' "$PANEL_PORT"
	PANEL_PORT=$REPLY
	if [ $OPEN_API = yes ]; then
		ask_free_port 'API port' "$API_PORT"
		API_PORT=$REPLY
	fi
	if [ $OPEN_CDN = yes ]; then
		ask_free_port 'CDN port' "$CDN_PORT"
		CDN_PORT=$REPLY
	fi
}

# A port not chosen before for another service.
ask_free_port() {
	while :; do
		ask_port "$1" "$2"
		case " $taken " in
		*" $REPLY "*) warn 'The ports must be different.' ;;
		*) break ;;
		esac
	done
	taken="$taken $REPLY"
}

ask_port() {
	while :; do
		ask "$1" "$2"
		case $REPLY in
		'' | *[!0-9]* | ??????* | 0*) warn 'Enter a port between 1 and 65535.' ;;
		*)
			if [ "$REPLY" -gt 65535 ]; then
				warn 'Enter a port between 1 and 65535.'
			elif port_busy "$REPLY"; then
				warn "Port $REPLY is already in use."
			else
				return 0
			fi
			;;
		esac
	done
}

port_busy() {
	# The ports of the current installation become free when it changes.
	case " $CURRENT_PORTS " in *" $1 "*) return 1 ;; esac
	command -v ss >/dev/null 2>&1 && ss -ltnH 2>/dev/null | awk '{print $4}' | grep -Eq ":$1\$"
}

# ---------------------------------------------------------------- Database

ask_database() {
	default=1
	if [ "$DATABASE" = postgres ] || [ -n "$GIVEN_DATABASE_URL" ]; then default=2; fi
	choose 'Where should Blobgate keep its settings and users?' $default \
		'SQLite, inside Blobgate (nothing else to set up)' \
		'A PostgreSQL that you manage (replicas and backups are up to you)'
	if [ "$REPLY" = 1 ]; then
		[ "$OLD_DATABASE" != postgres ] || confirm 'SQLite will not have what you changed since you moved to PostgreSQL. Continue?' n || die 'Installation canceled. Nothing was changed.'
		DATABASE=sqlite BLOBGATE_DATABASE_URL='' DATABASE_SECRET=''
		return 0
	fi
	DATABASE=postgres
	ask_database_url
	# The data of this server can move along; the SQLite file is kept as it was.
	COPY_DATA=no
	[ "$OLD_DATABASE" = sqlite ] && exists volume $VOLUME || return 0
	! confirm 'Copy the current data to PostgreSQL? (the database must be empty)' y || COPY_DATA=yes
}

ask_database_url() {
	stored=no
	[ "$MODE" != swarm ] || [ -z "$DATABASE_SECRET" ] || ! exists secret "$DATABASE_SECRET" || stored=yes
	[ -z "$BLOBGATE_DATABASE_URL" ] || stored=yes
	url=$GIVEN_DATABASE_URL
	while :; do
		if [ -z "$url" ]; then
			if [ $stored = yes ]; then hint=' (Enter keeps the current one)'; else hint=''; fi
			ask_secret "Connection URL, like postgres://user:password@host:5432/blobgate$hint"
			url=$REPLY
			[ -n "$url" ] || [ $stored = no ] || return 0
		fi
		case $url in
		postgres://* | postgresql://*) ! valid_secret "$url" || break ;;
		*) warn 'It starts with postgres://' ;;
		esac
		url=''
	done
	BLOBGATE_DATABASE_URL=$url
	# Swarm secrets cannot be changed: each URL gets its own.
	DATABASE_SECRET=blobgate_database_url_$(printf %s "$url" | cksum | cut -d' ' -f1)
}

database_secret() {
	[ "$DATABASE" = postgres ] || return 0
	exists secret "$DATABASE_SECRET" || printf %s "$BLOBGATE_DATABASE_URL" | docker secret create "$DATABASE_SECRET" - >/dev/null
}

# Runs before switching: if it fails, the current installation keeps working.
copy_data() {
	[ "$COPY_DATA" = yes ] || return 0
	step 'Copying the data to PostgreSQL'
	BLOBGATE_MIGRATE_TO=$BLOBGATE_DATABASE_URL
	export BLOBGATE_MIGRATE_TO
	docker run --rm --network "$NETWORK" -v $VOLUME:/data -e BLOBGATE_MIGRATE_TO "$BLOBGATE_IMAGE" migrate ||
		die "Could not copy the data, so nothing was changed. The database must be empty and reachable from the $NETWORK network."
	unset BLOBGATE_MIGRATE_TO
}

# ----------------------------------------------------------------- Secrets

SHOW_KEY=no SHOW_PASSWORD=no NEW_NETWORK=no

prepare_secrets() {
	have_data=no
	! exists volume $VOLUME || have_data=yes
	# A database used by another installation needs the key it was created with.
	if [ $have_data = no ] && [ "$DATABASE" = postgres ] && [ -z "$BLOBGATE_MASTER_KEY" ] &&
		! { [ "$MODE" = swarm ] && exists secret blobgate_master_key; }; then
		! confirm 'Does that database already hold Blobgate data?' n || have_data=yes
	fi

	if [ "$MODE" = swarm ] && exists secret blobgate_master_key; then
		ok 'Using the master key already stored in Swarm.'
	elif [ -z "$BLOBGATE_MASTER_KEY" ]; then
		if [ $have_data = yes ]; then
			step 'This server already has Blobgate data'
			say 'Opening it requires the master key it was created with.'
			while :; do
				ask_secret 'Master key'
				BLOBGATE_MASTER_KEY=$REPLY
				if [ ${#REPLY} -lt 32 ]; then
					warn 'The key has at least 32 characters.'
				elif valid_secret "$REPLY"; then
					break
				fi
			done
		else
			BLOBGATE_MASTER_KEY=$(random 32)
			SHOW_KEY=yes
		fi
	fi

	if [ $have_data = no ] && [ -z "$BLOBGATE_ADMIN_PASSWORD" ]; then
		step 'Password of the admin user'
		while :; do
			ask_secret 'Enter one with 12 characters or more, or press Enter to generate it'
			if [ -z "$REPLY" ]; then
				BLOBGATE_ADMIN_PASSWORD=$(random 18)
				SHOW_PASSWORD=yes
				break
			fi
			password=$REPLY
			if [ "$(printf %s "$password" | wc -c)" -lt 12 ] || [ "$(printf %s "$password" | wc -c)" -gt 72 ]; then
				warn 'It must have between 12 and 72 characters.'
			elif valid_secret "$password"; then
				ask_secret 'Repeat it'
				if [ "$REPLY" = "$password" ]; then
					BLOBGATE_ADMIN_PASSWORD=$password
					break
				fi
				warn 'They do not match.'
			fi
		done
	fi
}

valid_secret() { # stored between single quotes in .env
	case $1 in
	*\'* | *\\*)
		warn 'It cannot contain single quotes or backslashes.'
		return 1
		;;
	esac
}

swarm_secrets() {
	if ! exists secret blobgate_master_key; then
		printf %s "$BLOBGATE_MASTER_KEY" | docker secret create blobgate_master_key - >/dev/null
		SHOW_KEY=yes # Docker does not allow reading it again
	fi
	# Only matters on the first start: one left by another installation is replaced.
	if [ -n "$BLOBGATE_ADMIN_PASSWORD" ] && exists secret blobgate_admin_password; then
		docker secret rm blobgate_admin_password >/dev/null
	fi
	if ! exists secret blobgate_admin_password; then
		printf %s "${BLOBGATE_ADMIN_PASSWORD:-unused}" | docker secret create blobgate_admin_password - >/dev/null
	fi
}

# --------------------------------------------------------------- Deployment

get_image() {
	if [ $FROM_SOURCE = yes ]; then
		build
		return
	fi
	BLOBGATE_IMAGE=ghcr.io/$REPO:$RELEASE
	step 'Downloading the image'
	if docker pull "$BLOBGATE_IMAGE"; then return 0; fi
	warn 'Could not download it. Building it on this server; this takes a few minutes.'
	docker build -t "$BLOBGATE_IMAGE" --build-arg "VERSION=$RELEASE" "https://github.com/$REPO.git#v$RELEASE" ||
		die 'Could not build the image. Nothing was changed in the service.'
}

build() {
	step 'Building the image (the first time takes a few minutes)'
	docker build -t $NAME:latest --build-arg "VERSION=$RELEASE" . || die 'Could not build the image. Nothing was changed in the service.'
	# One tag per version: if it does not change, Swarm does not update the service.
	id=$(docker image inspect --format '{{.Id}}' $NAME:latest)
	id=${id#sha256:}
	BLOBGATE_IMAGE=$NAME:$(printf %.12s "$id")
	docker tag $NAME:latest "$BLOBGATE_IMAGE"
	ok "Image $BLOBGATE_IMAGE"
}

prepare_network() {
	if ! exists network "$NETWORK"; then
		if [ $SWARM = manager ] && [ "$NETWORK" != $NAME ]; then
			docker network create --driver overlay --attachable "$NETWORK" >/dev/null
		else
			docker network create "$NETWORK" >/dev/null
		fi
		ok "Network $NETWORK created."
		NEW_NETWORK=yes
	fi
	# With a proxy, the visitor IP it sends from that network is accepted.
	case $BLOBGATE_PUBLIC_URL in
	https://*)
		BLOBGATE_TRUSTED_PROXIES=$(docker network inspect --format '{{range .IPAM.Config}}{{.Subnet}} {{end}}' "$NETWORK" | tr -s ' ' ',' | sed 's/^,//; s/,$//')
		;;
	esac
}

compose() {
	if [ -n "$BIND" ]; then
		[ $OPEN_CDN = no ] || ! cdn_on || set -- -f deploy/compose.cdn-port.yml "$@"
		[ $OPEN_API = no ] || set -- -f deploy/compose.api-port.yml "$@"
		set -- -f deploy/compose.panel-port.yml "$@"
	fi
	docker compose --env-file .env -p $NAME -f deploy/compose.yml "$@"
}

start() {
	step 'Starting'
	export NETWORK BIND PANEL_PORT API_PORT CDN_PORT NODE DATABASE_SECRET BLOBGATE_IMAGE BLOBGATE_CDN_ADDR BLOBGATE_PUBLIC_URL BLOBGATE_TRUSTED_PROXIES BLOBGATE_MAX_UPLOADS
	case $MODE in
	swarm)
		swarm_secrets
		database_secret
		set -- -c deploy/swarm.yml
		[ "$DATABASE" != postgres ] || set -- "$@" -c deploy/swarm.postgres.yml
		docker stack deploy --resolve-image never "$@" $NAME
		;;
	compose) compose up -d ;;
	docker)
		remove_container
		export BLOBGATE_MASTER_KEY BLOBGATE_ADMIN_PASSWORD BLOBGATE_DATABASE_URL
		set --
		if [ -n "$BIND" ]; then
			set -- -p "$BIND:$PANEL_PORT:2562"
			[ $OPEN_API = no ] || set -- "$@" -p "$BIND:$API_PORT:2563"
			[ $OPEN_CDN = no ] || ! cdn_on || set -- "$@" -p "$BIND:$CDN_PORT:2564"
		fi
		docker run -d --name $NAME --restart unless-stopped --stop-timeout 30 \
			--network "$NETWORK" "$@" -v $VOLUME:/data \
			-e BLOBGATE_MASTER_KEY -e BLOBGATE_ADMIN_PASSWORD -e BLOBGATE_PUBLIC_URL -e BLOBGATE_CDN_ADDR \
			-e BLOBGATE_TRUSTED_PROXIES -e BLOBGATE_MAX_UPLOADS -e BLOBGATE_DATABASE_URL \
			--read-only --cap-drop ALL --security-opt no-new-privileges:true \
			"$BLOBGATE_IMAGE" >/dev/null
		;;
	esac
}

container() {
	if [ "$MODE" = swarm ]; then
		docker ps -q --filter "label=com.docker.swarm.service.name=$SERVICE" --filter "ancestor=$BLOBGATE_IMAGE" | head -n 1
	else
		docker ps -q --filter "name=^$NAME\$" | head -n 1
	fi
}

# Swarm only adds the service to the network's DNS once Docker marks it healthy.
is_ready() { # container
	if [ "$MODE" = swarm ]; then
		[ "$(docker container inspect --format '{{.State.Health.Status}}' "$1" 2>/dev/null)" = healthy ]
	else
		docker exec "$1" /blobgate healthcheck >/dev/null 2>&1
	fi
}

wait_ready() {
	printf 'Waiting for a response'
	tries=0
	while [ $tries -lt 45 ]; do
		sleep "${BLOBGATE_WAIT:-2}"
		tries=$((tries + 1))
		printf .
		if [ "$MODE" = swarm ]; then
			state=$(docker service inspect --format '{{if .UpdateStatus}}{{.UpdateStatus.State}}{{end}}' $SERVICE 2>/dev/null || true)
			case $state in
			updating) continue ;;
			paused | rollback*) break ;;
			esac
		fi
		c=$(container)
		if [ -n "$c" ] && is_ready "$c"; then
			say
			ok 'Blobgate is running.'
			return 0
		fi
	done
	say
	warn 'Not responding. These are its last messages:'
	if [ "$MODE" = swarm ]; then
		docker service ps --no-trunc --format '{{.CurrentState}} {{.Error}}' $SERVICE | head -n 3 || true
		docker service logs --raw --tail 20 $SERVICE 2>&1 || true
	else
		docker logs --tail 20 $NAME 2>&1 || true
	fi
	die 'The installation did not finish correctly. Fix the problem and run again: '"$AGAIN"
}

installed() {
	if [ "$OLD_MODE" = swarm ]; then exists service $SERVICE; else exists container $NAME; fi
}

remove_container() {
	exists container $NAME || return 0
	docker stop -t 30 $NAME >/dev/null
	docker rm $NAME >/dev/null
}

stop() { # stops the installation of the given mode; keeps the data
	case $1 in
	swarm)
		docker stack rm $NAME
		# Two processes must not open the same database.
		tries=0
		while [ -n "$(docker ps -q --filter "label=com.docker.swarm.service.name=$SERVICE")" ]; do
			tries=$((tries + 1))
			[ $tries -lt 60 ] || die 'The previous service is not stopping.'
			sleep "${BLOBGATE_WAIT:-2}"
		done
		;;
	*) remove_container ;;
	esac
}

# ------------------------------------------------------------------- Summary

show_secrets() { # only once
	if [ $SHOW_KEY = yes ]; then
		step 'Master key: save it now in your password manager'
		say "  $BLOBGATE_MASTER_KEY"
		say '  Without it, the S3 credentials in a backup cannot be recovered.'
		SHOW_KEY=no
	fi
	if [ $SHOW_PASSWORD = yes ]; then
		step 'Admin password'
		say "  $BLOBGATE_ADMIN_PASSWORD"
		SHOW_PASSWORD=no
	fi
}

finish() {
	show_secrets
	step 'Done'
	say "  Panel    $BLOBGATE_PUBLIC_URL   (user: admin)"
	[ -z "$BIND" ] || [ $OPEN_API = no ] || say "  API      http://$BIND:$API_PORT"
	say "  API      http://blobgate:2563   (for containers in the $NETWORK network)"
	if cdn_on; then
		[ -z "$BIND" ] || [ $OPEN_CDN = no ] || say "  CDN      http://$BIND:$CDN_PORT"
		say "  CDN      http://blobgate:2564   (for your proxy)"
	fi
	case $BLOBGATE_PUBLIC_URL in
	https://*)
		if [ -n "$BIND" ]; then target="$BIND:$PANEL_PORT"; else target='blobgate, port 2562'; fi
		step 'One step left: point your proxy to the panel'
		say "  Target: http://$target   With HTTPS and no upload size limit."
		[ $NEW_NETWORK = no ] || [ -n "$BIND" ] || say "  First connect the proxy container to the $NETWORK network."
		say '  Nginx Proxy Manager and other examples: '"$DOCS"'/installation.md#proxy'
		;;
	esac
	say
	say "To update, change something or uninstall: ${B}$AGAIN$N"
}

# ----------------------------------------------------------------- Main

deploy() {
	get_image
	prepare_network
	copy_data
	[ -z "$OLD_MODE" ] || [ "$OLD_MODE" = "$MODE" ] || ! installed || stop "$OLD_MODE"
	save_config
	# Whatever happens from here on, the generated key is shown.
	trap show_secrets EXIT
	trap 'exit 130' INT TERM
	start
	wait_ready
	if [ "$MODE" != swarm ] && [ -n "$BLOBGATE_ADMIN_PASSWORD" ]; then
		# Already stored, hashed, in the database.
		password=$BLOBGATE_ADMIN_PASSWORD
		BLOBGATE_ADMIN_PASSWORD=''
		save_config
		BLOBGATE_ADMIN_PASSWORD=$password
	fi
	finish
}

main() {
	case ${1:-} in
	'') ;;
	*)
		say 'Usage: sh install.sh'
		exit 0
		;;
	esac
	check_docker
	locate
	printf '\n%s   ▄▄▄▄▄\n  █▀   ▀█   %sBlobgate%s\n%s  █  ▄  █%s   S3 files for your apps, under lock and key.\n%s  █ ▐█▌ █%s\n\n' "$Y" "$N$B" "$N" "$Y" "$N" "$Y" "$N"

	reset_config
	if [ -f .env ]; then
		# shellcheck disable=SC1091
		. ./.env
		[ -n "$MODE" ] || { cp .env .env.bak && chmod 600 .env.bak; } # written by hand
	fi
	detect
	OLD_MODE=$MODE CURRENT_PORTS='' COPY_DATA=no OLD_DATABASE=''
	[ -z "$OLD_MODE" ] || OLD_DATABASE=$DATABASE

	if [ -n "$OLD_MODE" ]; then
		[ -z "$BIND" ] || CURRENT_PORTS="$PANEL_PORT $API_PORT"
		[ -z "$BIND" ] || [ $OPEN_CDN = no ] || CURRENT_PORTS="$CURRENT_PORTS $CDN_PORT"
		if [ "$OLD_MODE" = swarm ]; then
			[ $SWARM = manager ] || die 'Blobgate was installed in Swarm, but this server is no longer a manager.'
			[ "$NODE" = "$NODE_ID" ] || die 'Blobgate is on another Swarm node. Run the installer there: its data is on that server.'
		fi
		title="Blobgate is already installed ($OLD_MODE)" first="Update to version $RELEASE"
		if ! installed; then title='Blobgate is uninstalled, but its settings are kept' first='Install it again'; fi
		choose "$title. What do you want to do?" 1 "$first" 'Change the settings' 'Uninstall' 'Exit'
		case $REPLY in
		1)
			prepare_secrets
			deploy
			return
			;;
		3)
			confirm 'Blobgate will stop. The data and the key are kept. Continue?' n || return 0
			! installed || stop "$OLD_MODE"
			ok 'Blobgate uninstalled.'
			say "The data is still in the $VOLUME volume. To install it again: $AGAIN"
			say "To delete everything, with no way back: $DOCS/operations.md#uninstall"
			return
			;;
		4) return ;;
		esac
	elif [ $SWARM = manager ] && exists service $SERVICE; then
		die 'There is already a "blobgate" stack that was not installed from this folder. Update it the way you deployed it, or remove it first (docker stack rm blobgate).'
	fi

	configure
	if [ -z "$OLD_MODE" ] && exists container $NAME; then
		die 'There is already a "blobgate" container that was not installed from this folder. Remove it first if you no longer use it.'
	fi
	ask_database
	prepare_secrets

	step 'Summary'
	case $MODE in
	swarm) say "  Mode     Docker Swarm (stack $NAME)" ;;
	compose) say '  Mode     Docker Compose' ;;
	docker) say '  Mode     Docker container' ;;
	esac
	say "  Panel    $BLOBGATE_PUBLIC_URL"
	say "  Network  $NETWORK"
	if [ "$DATABASE" = postgres ]; then say '  Data     your PostgreSQL'; else say '  Data     SQLite'; fi
	if [ -n "$BIND" ]; then
		if [ $OPEN_API = yes ]; then
			say "  Ports    $BIND:$PANEL_PORT (panel) and $BIND:$API_PORT (API)"
		else
			say "  Ports    $BIND:$PANEL_PORT (panel). The API, only inside the $NETWORK network"
		fi
	else
		say '  Ports    none opened on the server'
	fi
	if ! cdn_on; then
		say '  CDN      off'
	elif [ $OPEN_CDN = yes ]; then
		say "  CDN      on, port $BIND:$CDN_PORT"
	else
		say "  CDN      on, only inside the $NETWORK network"
	fi
	say
	confirm 'Install?' y || die 'Installation canceled. Nothing was changed.'
	deploy
}

main "$@"
