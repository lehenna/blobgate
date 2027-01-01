#!/bin/sh
# Tests install.sh with a real Docker: Compose, Swarm and internal API.
# It creates containers and turns Swarm on, so it only runs in CI.
set -eu
[ "${CI:-}" = true ] || { echo 'CI only: it changes the Docker of this machine.' >&2; exit 1; }
cd "$(dirname "$0")/.."
PASSWORD='test pässword $1'

install() { # answers to the installer, one per argument
	printf '%s\n' "$@" | sh install.sh
}
login() {
	curl -fsS -H 'Content-Type: application/json' -d "{\"username\":\"admin\",\"password\":\"$PASSWORD\"}" http://127.0.0.1:2562/api/login
}
# Swarm's DNS may take a moment to reach a freshly created container.
from_network() {
	docker run --rm --network "$1" alpine sh -c 'for i in 1 2 3 4 5; do wget -qO- http://blobgate:2563/healthz && exit 0; sleep 1; done; exit 1'
}
must_fail() { if "$@" >/dev/null 2>&1; then echo "Should have failed: $*" >&2; exit 1; fi; }

echo '::group::Compose, from the server only'
# Network for apps: none; CDN on and open; panel, API and CDN ports.
install 3 '' '' '' '' '' '' '' "$PASSWORD" "$PASSWORD" y
login
curl -fsS http://127.0.0.1:2563/healthz
from_network blobgate
must_fail grep -F "$PASSWORD" .env
KEY=$(sed -n "s/^BLOBGATE_MASTER_KEY='\(.*\)'/\1/p" .env)
echo '::endgroup::'

echo '::group::Update, uninstall and install again'
install 1
install 3 y
must_fail docker container inspect blobgate
install 1
login
echo '::endgroup::'

echo '::group::Switch to Swarm with a domain'
docker swarm init --advertise-addr 127.0.0.1
install 2 1 blobgate.example.com 1 '' '' y
from_network proxy_net
must_fail curl -fsS -m 3 http://127.0.0.1:2562/
install 1
echo '::endgroup::'

echo '::group::Panel on an IP and internal API on the Swarm network'
install 2 3 1 n '' '' '' '' '' "$KEY" y
login
from_network proxy_net
must_fail curl -fsS -m 3 http://127.0.0.1:2563/healthz
echo '::endgroup::'
echo 'Installer OK with a real Docker.'
