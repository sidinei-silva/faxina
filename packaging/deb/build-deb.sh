#!/bin/bash
# Gera dist/faxina_<versão>_amd64.deb a partir do diretório atual (raiz do repositório).
# Exige Go, npm, libgtk-3-dev, libwebkit2gtk-4.1-dev e dpkg-dev.
set -euo pipefail
VERSION=${VERSION:?defina VERSION, ex.: 0.1.0}
make dist VERSION="$VERSION"

stage=$(mktemp -d)
trap 'rm -rf "$stage"' EXIT
install -Dm755 build/bin/faxina "$stage/usr/bin/faxina"
install -Dm644 packaging/faxina.desktop "$stage/usr/share/applications/faxina.desktop"
install -Dm644 build/appicon.png "$stage/usr/share/pixmaps/faxina.png"

# Dependências de bibliotecas calculadas a partir do binário.
work=$(mktemp -d)
mkdir -p "$work/debian"
printf 'Source: faxina\n\nPackage: faxina\nArchitecture: amd64\n' > "$work/debian/control"
depends=$(cd "$work" && dpkg-shlibdeps -O -e "$stage/usr/bin/faxina" 2>/dev/null | sed 's/^shlibs:Depends=//')
rm -rf "$work"

mkdir -p "$stage/DEBIAN"
cat > "$stage/DEBIAN/control" <<CONTROL
Package: faxina
Version: $VERSION
Section: utils
Priority: optional
Architecture: amd64
Maintainer: Sidinei Silva <sidinei-silva@users.noreply.github.com>
Depends: $depends
Recommends: pkexec | policykit-1
Suggests: docker.io | docker-ce, snapd
Homepage: https://github.com/sidinei-silva/faxina
Installed-Size: $(du -sk "$stage/usr" | cut -f1)
Description: mostra o que ocupa o disco e limpa só o que é seguro
 App desktop que varre a pasta pessoal, o Docker e os pacotes do sistema,
 classifica cada item como Removível, Candidato, Em uso ou Protegido e
 limpa apenas o que você confirmar, revalidando cada item antes.
CONTROL

mkdir -p dist
dpkg-deb --root-owner-group --build "$stage" "dist/faxina_${VERSION}_amd64.deb"
echo "dist/faxina_${VERSION}_amd64.deb"
