#!/bin/sh
# Prueba install.sh con Docker de verdad: Compose, Swarm y API interna.
# Crea contenedores y activa Swarm, así que solo se ejecuta en CI.
set -eu
[ "${CI:-}" = true ] || { echo 'Solo para CI: cambia el Docker de esta máquina.' >&2; exit 1; }
cd "$(dirname "$0")/.."
PASSWORD='clave de prueba $1'

install() { # respuestas del asistente, una por argumento
	printf '%s\n' "$@" | sh install.sh
}
login() {
	curl -fsS -H 'Content-Type: application/json' -d "{\"username\":\"admin\",\"password\":\"$PASSWORD\"}" http://127.0.0.1:2562/api/login
}
# El DNS de Swarm puede tardar un instante en llegar a un contenedor recién creado.
from_network() {
	docker run --rm --network "$1" alpine sh -c 'for i in 1 2 3 4 5; do wget -qO- http://blobgate:2563/healthz && exit 0; sleep 1; done; exit 1'
}
must_fail() { if "$@" >/dev/null 2>&1; then echo "Debía fallar: $*" >&2; exit 1; fi; }

echo '::group::Compose, solo desde el servidor'
# Red para las apps: ninguna; CDN encendido y abierto; puertos del panel, la API y el CDN.
install 3 '' '' '' '' '' '' '' "$PASSWORD" "$PASSWORD" y
login
curl -fsS http://127.0.0.1:2563/healthz
from_network blobgate
must_fail grep -F "$PASSWORD" .env
KEY=$(sed -n "s/^BLOBGATE_MASTER_KEY='\(.*\)'/\1/p" .env)
echo '::endgroup::'

echo '::group::Actualizar, desinstalar y volver a instalar'
install 1
install 3 y
must_fail docker container inspect blobgate
install 1
login
echo '::endgroup::'

echo '::group::Cambiar a Swarm con dominio'
docker swarm init --advertise-addr 127.0.0.1
install 2 1 blobgate.ejemplo.com 1 '' '' y
from_network proxy_net
must_fail curl -fsS -m 3 http://127.0.0.1:2562/
install 1
echo '::endgroup::'

echo '::group::Panel en una IP y API interna en la red de Swarm'
install 2 3 1 n '' '' '' '' '' "$KEY" y
login
from_network proxy_net
must_fail curl -fsS -m 3 http://127.0.0.1:2563/healthz
echo '::endgroup::'
echo 'Instalador correcto con Docker real.'
