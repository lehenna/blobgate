#!/bin/sh
# Prueba install.sh con un Docker simulado: no necesita Docker ni cambia nada.
#   sh deploy/test-install.sh [intérprete]
SH=${1:-sh}; SRC=$(cd "$(dirname "$0")/.." && pwd); W=$(mktemp -d); T=$W; fails=0
mkdir "$T/bin"
cat >"$T/bin/docker" <<'END'
#!/bin/sh
# Docker simulado con estado en $FD. Registra cada llamada en $FD/log.
a="$*"; echo "$a" >>"$FD/log"
mk() { mkdir -p "$FD/$1"; : >"$FD/$1/$2"; }
off() { mv "$FD/$1/$2" "$FD/gone-$1-$2"; }
case $a in
"info") [ ! -f "$FD/nodocker" ] ;;
"pull "*) [ ! -f "$FD/failpull" ] ;;
"info "*) cat "$FD/info" ;;
"compose version") [ -f "$FD/compose" ] ;;
"network ls"*driver=overlay*) printf 'ingress\nportainer_net\nproxy_net\n' ;;
"network ls"*) printf 'bridge\nweb_default\nnpm_default\n' ;;
"network inspect --format {{.Attachable}} "*) case $a in *proxy_net) [ ! -f "$FD/noattach" ] && echo true || echo false ;; *) echo false ;; esac ;;
"network inspect --format"*) echo '10.0.1.0/24 fd00::/64 ' ;;
"network inspect proxy_net"|"network inspect npm_default") ;;
"network create"*) for n; do :; done; mk network "$n" ;;
"secret create"*) v=$(cat); mkdir -p "$FD/secret"; printf %s "$v" >"$FD/secret/$3" ;;
"secret rm"*) off secret "$3" ;;
*" inspect "*--format*) case $1 in container) [ -f "$FD/unhealthy" ] && echo starting || echo healthy ;; image) echo sha256:abcdef0123456789ff ;; service) cat "$FD/upd" 2>/dev/null || true ;; esac ;;
"secret inspect"*|"volume inspect"*|"network inspect"*|"service inspect"*|"container inspect"*) [ -f "$FD/$1/$3" ] ;;
"build"*) [ ! -f "$FD/failbuild" ] ;;
"tag "*) ;;
"stack deploy"*) env | grep -E '^(DATABASE_SECRET|NETWORK|BIND|NODE|BLOBGATE_)' | sort >"$FD/env"; mk service blobgate_blobgate; mk volume blobgate_data; [ ! -f "$FD/failstart" ] ;;
"stack rm"*) off service blobgate_blobgate ;;
"compose "*" up -d") cp .env "$FD/env"; mk container blobgate; mk volume blobgate_data ;;
"run --rm "*migrate) [ ! -f "$FD/failcopy" ] ;;
"run "*) env | grep -E '^(DATABASE_SECRET|NETWORK|BIND|NODE|BLOBGATE_)' | sort >"$FD/env"; mk container blobgate; mk volume blobgate_data ;;
"stop "*) ;;
"rm "*) off container "$2" ;;
"ps -q"*swarm*) [ ! -f "$FD/service/blobgate_blobgate" ] || echo c1 ;;
"ps -q"*) [ ! -f "$FD/container/blobgate" ] || echo c2 ;;
"exec "*healthcheck) [ ! -f "$FD/unhealthy" ] ;;
"service ps"*|"service logs"*|"logs "*) echo "[registro simulado]" ;;
*) echo "NO SIMULADO: $a" >&2; exit 99 ;;
esac
END
printf '#!/bin/sh\necho 100.90.1.2\n' >"$T/bin/tailscale"
printf '#!/bin/sh\necho "203.0.113.9 192.168.1.10 100.90.1.2 172.18.0.1 fe80::1"\n' >"$T/bin/hostname"
printf '#!/bin/sh\n' >"$T/bin/ss"
cat >"$T/bin/curl" <<'END'
#!/bin/sh
# GitHub simulado: la última versión está en $FD/latest y los archivos, en $SRC.
case $* in
*releases/latest*) [ -f "$FD/latest" ] && printf 'https://github.com/lehenna/blobgate/releases/tag/%s' "$(cat "$FD/latest")" ;;
"-fsSL https://raw.githubusercontent.com/lehenna/blobgate/v"*)
	path=${2#*/blobgate/v}; echo "$2" >>"$FD/log"
	case $path in */VERSION) echo "${path%%/*}" >"$4" ;; *) cp "$SRC/${path#*/}" "$4" ;; esac ;;
*) echo "NO SIMULADO: curl $*" >&2; exit 99 ;;
esac
END
chmod +x "$T"/bin/*

export BLOBGATE_WAIT=0 BLOBGATE_NO_TTY=1 SRC
new() { n=$1; P="$W/$n/p"; FD="$W/$n/fd"; mkdir -p "$P/deploy" "$FD"; export FD; cp "$SRC/install.sh" "$SRC/Dockerfile" "$SRC/VERSION" "$P"; cp "$SRC"/deploy/*.yml "$P/deploy"; echo "$2" >"$FD/info"; [ "$3" != compose ] || : >"$FD/compose"; }
run() { (cd / && printf "$1" | PATH="$T/bin:$PATH" $SH "$P/install.sh") >"$W/$n/out" 2>&1; rc=$?; ! grep -q 'NO SIMULADO\|not found\|unbound\|parameter not set' "$W/$n/out" || bad "salida con errores"; }
# Como "curl ... | sh -c": sin ningún archivo del proyecto alrededor.
remote() { P="$W/$n/dir"; (cd / && printf "$1" | PATH="$T/bin:$PATH" BLOBGATE_DIR="$P" $SH -c "$(cat "$SRC/install.sh")") >"$W/$n/out" 2>&1; rc=$?; ! grep -q 'NO SIMULADO\|not found\|unbound\|parameter not set' "$W/$n/out" || bad "salida con errores"; }
bad() { echo "FALLO [$SH/$n] $*"; fails=$((fails+1)); }
is() { [ "$1" = "$2" ] || bad "$3: '$1' != '$2'"; }
has() { grep -qF -- "$2" "$1" || bad "falta en $(basename "$1"): $2"; }
no() { ! grep -qF -- "$2" "$1" || bad "sobra en $(basename "$1"): $2"; }
O() { echo "$W/$n/out"; }
key() { sed -n "s/^BLOBGATE_MASTER_KEY='\(.*\)'/\1/p" "$P/.env"; }
M='active true node1'; I='inactive false '

new swarm "$M"; run '1\nhttps://blob.ejemplo.com/\n\n\n\n\ny\n'
is $rc 0 rc; has "$P/.env" "MODE='swarm'"; no "$P/.env" MASTER_KEY; has "$FD/env" NETWORK=proxy_net; has "$FD/env" NODE=node1; has "$FD/env" BLOBGATE_PUBLIC_URL=https://blob.ejemplo.com; has "$FD/env" 'BLOBGATE_TRUSTED_PROXIES=10.0.1.0/24,fd00::/64'; has "$FD/log" 'stack deploy --resolve-image never -c deploy/swarm.yml blobgate'
K=$(cat "$FD/secret/blobgate_master_key"); A=$(cat "$FD/secret/blobgate_admin_password")
is ${#K} 44 'largo clave'; is ${#A} 24 'largo pass'; has "$(O)" "$K"; has "$(O)" "$A"; no "$FD/log" "$K"; no "$FD/log" "$A"
run '1\n'; is $rc 0 'rc actualizar'; is "$(cat "$FD/secret/blobgate_master_key")" "$K" 'clave intacta'; no "$(O)" "$K"
run "2\n2\n1\n3\n\n\n\n\n\n$K\ny\n"; is $rc 0 'rc swarm->docker'; has "$FD/log" 'stack rm blobgate'; has "$P/.env" "MODE='docker'"; is "$(key)" "$K" clave; has "$FD/log" '-p 100.90.1.2:2562:2562 -p 100.90.1.2:2563:2563'
run '3\ny\n'; is $rc 0 'rc desinstalar'; [ -f "$FD/volume/blobgate_data" ] || bad 'borró datos'; [ ! -f "$FD/container/blobgate" ] || bad 'sigue el contenedor'
run '1\n'; is $rc 0 'rc reinstalar'; has "$(O)" 'Install it again'

new compose "$I" compose; run '2\n2\n4\n\n\n9090\n9090\n9090\n9091\n\ncorta\ncontraseña segura $x\nmal\ncontraseña segura $x\ncontraseña segura $x\ny\n'
is $rc 0 rc; has "$P/.env" "MODE='compose'"; has "$P/.env" "BIND='192.168.1.10'"; has "$P/.env" "BLOBGATE_PUBLIC_URL='http://192.168.1.10:9090'"; has "$FD/env" "BLOBGATE_ADMIN_PASSWORD='contraseña segura \$x'"; has "$P/.env" "BLOBGATE_ADMIN_PASSWORD=''"; has "$FD/log" 'compose --env-file .env -p blobgate -f deploy/compose.yml -f deploy/compose.panel-port.yml -f deploy/compose.api-port.yml up -d'; has "$P/.env" "BLOBGATE_TRUSTED_PROXIES=''"; has "$FD/log" 'network create blobgate'
K=$(key); echo "$M" >"$FD/info"; run '2\n1\nblob.ejemplo.com\n\n\n\ny\n'; is $rc 0 'rc compose->swarm'; is "$(cat "$FD/secret/blobgate_master_key")" "$K" 'clave migrada'; has "$(O)" "$K"

new npm "$I" compose; run '1\nmal dominio\nsolo\nblob.ejemplo.com\n\n\n\n\ny\n'
is $rc 0 rc; has "$P/.env" "NETWORK='npm_default'"; has "$P/.env" "BIND=''"; no "$FD/log" -port.yml; has "$P/.env" 'https://blob.ejemplo.com'
new hostproxy "$M" compose; run '1\nblob.ejemplo.com\n4\n\nn\n\n\n\n\ny\n'
is $rc 0 rc; has "$P/.env" "BIND='127.0.0.1'"; has "$P/.env" "MODE='compose'"; has "$P/.env" 'https://blob.ejemplo.com'; has "$P/.env" "10.0.1.0/24"
new local "$I"; run '3\n4\n\nn\n\n\n\n\ny\n'
is $rc 0 rc; has "$P/.env" "MODE='docker'"; has "$FD/log" 'run -d --name blobgate'; has "$FD/env" BLOBGATE_PUBLIC_URL=http://127.0.0.1:2562; no "$FD/log" "$(key)"
new publica "$I" compose; run '2\n3\n999.1.1.1\n203.0.113.9\nn\n203.0.113.9\ny\n4\n\n\n\n\n\n\ny\n'; is $rc 0 rc; has "$P/.env" "BIND='203.0.113.9'"
new tailscale "$M" compose; run '2\n1\n\n\n\n\n\n\n\ny\n'
is $rc 0 rc; has "$P/.env" "MODE='compose'"; has "$P/.env" "NETWORK='proxy_net'"; has "$P/.env" "OPEN_API='no'"; has "$P/.env" "BIND='100.90.1.2'"; has "$P/.env" "BLOBGATE_TRUSTED_PROXIES=''"; has "$FD/log" 'compose.panel-port.yml up'; no "$FD/log" api-port; no "$FD/log" 'network create'; has "$(O)" 'http://blobgate:2563'; no "$(O)" '100.90.1.2:2563'
run '1\n'; is $rc 0 'rc actualizar'; no "$FD/log" api-port
new tailscalerun "$M"; run '2\n1\n\ny\n\n\n\n\n\n\ny\n'; is $rc 0 rc; has "$FD/log" '--network proxy_net -p 100.90.1.2:2562:2562 -p 100.90.1.2:2563:2563'
new noattach "$M"; : >"$FD/noattach"; run '2\n1\n1\n\n\n\n\n\n\ny\n'; is $rc 0 rc; has "$(O)" 'portainer_net proxy_net'; has "$FD/log" 'network create --driver overlay --attachable blobgate_net'; no "$FD/log" ':2563:2563'
new worker 'active false n2' compose; run '3\n4\n\nn\n\n\n\n\ny\n'; is $rc 0 rc; has "$(O)" worker
new cancela "$M"; run '1\nblob.ejemplo.com\n\n\n\n\nn\n'; is $rc 1 rc; [ ! -f "$P/.env" ] || bad 'dejó .env'; no "$FD/log" build; no "$FD/log" create
new eof "$M"; run '1\n'; is $rc 1 rc
new failbuild "$M"; : >"$FD/failbuild"; run '1\nblob.ejemplo.com\n\n\n\n\ny\n'; is $rc 1 rc; no "$FD/log" 'secret create'
new failstart "$M"; : >"$FD/failstart"; run '1\nblob.ejemplo.com\n\n\n\n\ny\n'; [ $rc -ne 0 ] || bad 'rc 0'; has "$(O)" "$(cat "$FD/secret/blobgate_master_key")"
new enfermo "$I" compose; : >"$FD/unhealthy"; run '3\n4\n\nn\n\n\n\n\ny\n'; is $rc 1 rc; has "$(O)" 'registro simulado'; is "$(grep -c 'Master key: save it' "$(O)")" 1 'clave una vez'; no "$P/.env" "ADMIN_PASSWORD=''"; mv "$FD/unhealthy" "$FD/sano"; run '1\n'; is $rc 0 'rc reintento'; has "$P/.env" "ADMIN_PASSWORD=''"
new swarmenfermo "$M"; : >"$FD/unhealthy"; run '1\nblob.ejemplo.com\n\n\n\n\ny\n'; is $rc 1 rc; has "$(O)" 'Not responding'; no "$(O)" 'is running'; mv "$FD/unhealthy" "$FD/sano"; run '1\n'; is $rc 0 'rc reintento'
new ajeno "$I" compose; mkdir "$FD/container"; : >"$FD/container/blobgate"; run '3\n4\n\nn\n\n\n\n\ny\n'; is $rc 1 rc; [ -f "$FD/container/blobgate" ] || bad 'borró ajeno'
new stackajeno "$M"; mkdir "$FD/service"; : >"$FD/service/blobgate_blobgate"; run ''; is $rc 1 rc
new datos "$I" compose; mkdir "$FD/volume"; : >"$FD/volume/blobgate_data"; run '3\n4\n\nn\n\n\n\ncorta\n0123456789012345678901234567890123456789\ny\n'; is $rc 0 rc; is "$(key)" 0123456789012345678901234567890123456789 clave
new manual "$I" compose; echo 'BLOBGATE_MASTER_KEY=abcdefghijklmnopqrstuvwxyz0123456789' >"$P/.env"; run '3\n4\n\nn\n\n\n\n\ny\n'; is $rc 0 rc; is "$(key)" abcdefghijklmnopqrstuvwxyz0123456789 clave; [ -f "$P/.env.bak" ] || bad 'sin copia'
new curl "$M"; echo v1.2.3 >"$FD/latest"; remote '1\nblob.ejemplo.com\n\n\n\n\ny\n'
is $rc 0 rc; has "$FD/log" 'pull ghcr.io/lehenna/blobgate:1.2.3'; no "$FD/log" 'build'; has "$FD/env" BLOBGATE_IMAGE=ghcr.io/lehenna/blobgate:1.2.3; has "$P/.env" "MODE='swarm'"; is "$(cat "$P/VERSION")" 1.2.3 version; has "$(O)" "sh $P/install.sh"; [ ! -f "$P/Dockerfile" ] || bad 'copió el código'
echo v1.3.0 >"$FD/latest"; run '1\n'; is $rc 0 'rc actualizar'; has "$(O)" 'Update to version 1.3.0'; has "$FD/env" BLOBGATE_IMAGE=ghcr.io/lehenna/blobgate:1.3.0; is "$(find "$P" -name '*.new' | wc -l | tr -d ' ')" 0 temporales
mv "$FD/latest" "$FD/offline"; run '1\n'; is $rc 0 'rc sin conexión'; has "$(O)" 'continuing with the one already'; has "$FD/env" blobgate:1.3.0
new curlfijo "$I" compose; export BLOBGATE_VERSION=0.9.0; remote '3\n4\n\nn\n\n\n\n\ny\n'; unset BLOBGATE_VERSION; is $rc 0 rc; has "$FD/log" 'pull ghcr.io/lehenna/blobgate:0.9.0'
new curlbuild "$I" compose; echo v1.2.3 >"$FD/latest"; : >"$FD/failpull"; remote '3\n4\n\nn\n\n\n\n\ny\n'; is $rc 0 rc; has "$FD/log" 'build -t ghcr.io/lehenna/blobgate:1.2.3 --build-arg VERSION=1.2.3 https://github.com/lehenna/blobgate.git#v1.2.3'
new curlnada "$I"; remote ''; is $rc 1 rc; has "$(O)" 'No published version'
new nodocker "$I"; : >"$FD/nodocker"; remote ''; is $rc 1 rc; has "$(O)" sudo; [ ! -d "$P" ] || bad 'creó la carpeta'
new nodo "$M"; run '1\nblob.ejemplo.com\n\n\n\n\ny\n'; echo 'active true node2' >"$FD/info"; run '1\n'; is $rc 1 rc; has "$(O)" 'another Swarm node'
# CDN: activo por defecto, abierto en el servidor solo si toca, y se puede quitar.
new cdn "$I" compose; run '3\n4\n\n\n\n\n\n\n\ny\n'; is $rc 0 rc; has "$P/.env" "BLOBGATE_CDN_ADDR='0.0.0.0:2564'"; has "$P/.env" "OPEN_CDN='yes'"; has "$FD/log" 'compose.cdn-port.yml up -d'; has "$(O)" 'http://127.0.0.1:2564'
run '2\n3\n4\nn\n\n\n\ny\n'; is $rc 0 'rc desactivar'; has "$P/.env" "BLOBGATE_CDN_ADDR='off'"; has "$P/.env" "OPEN_CDN='no'"; no "$(O)" 'http://blobgate:2564'
: >"$FD/log"; run '1\n'; is $rc 0 'rc actualizar'; has "$P/.env" "BLOBGATE_CDN_ADDR='off'"; no "$FD/log" cdn-port
new cdnrun "$I"; run '3\n4\n\n\n\n9090\n9090\n9091\n\n\ny\n'; is $rc 0 rc; has "$FD/log" '-p 127.0.0.1:2562:2562 -p 127.0.0.1:9090:2563 -p 127.0.0.1:9091:2564'; has "$(O)" 'ports must be different'; has "$FD/env" BLOBGATE_CDN_ADDR=0.0.0.0:2564
new cdnprivado "$I" compose; run '2\n1\n4\n\n\n\n\n\n\ny\n'; is $rc 0 rc; has "$P/.env" "OPEN_CDN='no'"; no "$FD/log" cdn-port; has "$(O)" 'http://blobgate:2564'
new cdnantes "$I" compose; run '3\n4\n\nn\n\n\n\n\ny\n'; sed -i.bak '/CDN/d' "$P/.env"; : >"$FD/log"; run '1\n'; is $rc 0 'rc instalación anterior'; has "$P/.env" "BLOBGATE_CDN_ADDR='0.0.0.0:2564'"; no "$FD/log" cdn-port
# PostgreSQL propio: la dirección, con contraseña, no queda en .env de Swarm ni en el registro.
U='postgres://app:secreta@db:5432/blobgate'
new pg "$M"; run "1\nblob.ejemplo.com\n\n\n2\n$U\nn\n\ny\n"; is $rc 0 rc; has "$P/.env" "DATABASE='postgres'"; no "$P/.env" secreta; no "$FD/log" secreta; has "$FD/log" '-c deploy/swarm.yml -c deploy/swarm.postgres.yml blobgate'; has "$FD/env" DATABASE_SECRET=blobgate_database_url_
run '1\n'; is $rc 0 'rc actualizar'; has "$FD/log" 'swarm.postgres.yml'
new pgcopia "$I" compose; run '3\n4\n\nn\n\n\n\n\ny\n'; : >"$FD/log"
export BLOBGATE_DATABASE_URL="$U"; run '2\n3\n4\nn\n\n\n\ny\n\ny\n'; unset BLOBGATE_DATABASE_URL
is $rc 0 'rc a postgres'; has "$FD/log" 'run --rm --network blobgate -v blobgate_data:/data -e BLOBGATE_MIGRATE_TO'; has "$P/.env" "BLOBGATE_DATABASE_URL='$U'"; no "$FD/log" secreta
new pgfalla "$I" compose; run '3\n4\n\nn\n\n\n\n\ny\n'; : >"$FD/failcopy"
export BLOBGATE_DATABASE_URL="$U"; run '2\n3\n4\nn\n\n\n\ny\n\ny\n'; unset BLOBGATE_DATABASE_URL
is $rc 1 'rc copia fallida'; has "$P/.env" "DATABASE='sqlite'"; has "$(O)" 'nothing was changed'
if [ $fails -gt 0 ]; then echo "[$SH] $fails fallos. Detalles en $W"; exit 1; fi
rm -r "${W:?}"
echo "[$SH] instalador correcto"
