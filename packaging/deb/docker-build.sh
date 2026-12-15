#!/bin/bash
# Roda dentro de um ubuntu:22.04 (ver make package-deb), com o repositório em /src somente leitura.
set -euo pipefail
export DEBIAN_FRONTEND=noninteractive
apt-get update -qq >/dev/null
apt-get install -y -qq --no-install-recommends build-essential pkg-config git ca-certificates \
  libgtk-3-dev libwebkit2gtk-4.1-dev dpkg-dev >/dev/null
cp -r /src /w && cd /w && rm -rf build/bin frontend/dist frontend/node_modules dist
export GOFLAGS=-buildvcs=false
bash packaging/deb/build-deb.sh
cp dist/*.deb /out/
