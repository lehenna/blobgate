#!/bin/sh
# Compila la demo del panel y la publica dentro de la web, en /demo/.
set -eu
site=$(cd "$(dirname "$0")/.." && pwd)
(cd "$site/../web" && pnpm build:demo)
rm -rf "$site/dist/demo"
cp -r "$site/../web/dist-demo" "$site/dist/demo"
