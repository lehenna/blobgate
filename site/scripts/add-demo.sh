#!/bin/sh
# Builds the panel demo and publishes it inside the website, under /demo/.
set -eu
site=$(cd "$(dirname "$0")/.." && pwd)
(cd "$site/../web" && pnpm build:demo)
rm -rf "$site/dist/demo"
cp -r "$site/../web/dist-demo" "$site/dist/demo"
