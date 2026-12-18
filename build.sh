#!/usr/bin/env bash
# QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
# Compila o QuanticoShield para todos os sistemas. Só precisa do Go (1.22+); sem CGO e sem dependências externas.
set -euo pipefail
VERSION="${VERSION:-1.6.2}"
cd "$(dirname "$0")"
rm -rf dist && mkdir -p dist/bin
LDFLAGS="-s -w -X quanticobit.com/qbshield/internal/core.Version=${VERSION}"
TARGETS="linux/amd64 linux/arm64 linux/arm linux/386 linux/riscv64 windows/amd64 windows/386 windows/arm64 darwin/amd64 darwin/arm64 freebsd/amd64 freebsd/arm64 openbsd/amd64"
go vet ./... && go test ./...
for t in $TARGETS; do
  os="${t%/*}"; arch="${t#*/}"
  name="qbshield-${VERSION}-${os}-${arch}"
  dir="dist/bin/${name}"; mkdir -p "$dir"
  ext=""; [ "$os" = "windows" ] && ext=".exe"
  echo "→ $t"
  CGO_ENABLED=0 GOOS="$os" GOARCH="$arch" GOARM=7 go build -trimpath -ldflags "$LDFLAGS" -o "${dir}/qbshield${ext}" ./cmd/qbshield
  cp README.md LICENSE "$dir/" 2>/dev/null || true; mkdir -p "$dir/sdk" "$dir/examples"; cp -r sdk/python "$dir/sdk/" ; cp examples/* "$dir/examples/"
  cp -r docs "$dir/docs"; rm -rf "$dir/docs/img"; cp Dockerfile docker-compose.yml "$dir/"
  case "$os" in
    windows) cp installers/install-windows.ps1 installers/instalar-windows.bat installers/qbshield.iss "$dir/" ;;
    darwin)  cp installers/install-macos.command "$dir/" ;;
    linux)   cp installers/install-linux.sh "$dir/"; mkdir -p "$dir/macos"; cp installers/macos/QBShield.png "$dir/macos/" ;;
  esac
  if [ "$os" = "linux" ] && { [ "$arch" = amd64 ] || [ "$arch" = arm64 ]; } && command -v dpkg-deb >/dev/null; then
    # pacote .deb (Debian/Ubuntu): instala em /opt/qbshield e registra o serviço no pós-instalação
    d="dist/deb-${arch}"; mkdir -p "$d/DEBIAN" "$d/opt/qbshield" "$d/usr/local/bin"
    cp "${dir}/qbshield" "$d/opt/qbshield/qbshield"; chmod 0755 "$d/opt/qbshield/qbshield"; ln -sf /opt/qbshield/qbshield "$d/usr/local/bin/qbshield"; ln -sf /opt/qbshield/qbshield "$d/usr/local/bin/quanticoshield"
    mkdir -p "$d/usr/share/applications" "$d/usr/share/icons/hicolor/256x256/apps"
    cp installers/macos/QBShield.png "$d/usr/share/icons/hicolor/256x256/apps/qbshield.png"
    printf '[Desktop Entry]\nType=Application\nName=QuanticoShield\nComment=Antivirus e auditoria - QuanticoBit.com\nExec=/opt/qbshield/qbshield app\nIcon=qbshield\nTerminal=false\nCategories=Utility;Security;\nStartupWMClass=QuanticoShield\nActions=Painel;\n\n[Desktop Action Painel]\nName=Painel rápido (saúde do computador)\nExec=/opt/qbshield/qbshield app --no-tray --popover\n' > "$d/usr/share/applications/qbshield.desktop"
    printf 'Package: qbshield\nVersion: %s\nSection: utils\nPriority: optional\nArchitecture: %s\nMaintainer: QuanticoBit <contato@quanticobit.com>\nHomepage: https://quanticobit.com\nDescription: QuanticoShield - antivirus, monitor de rede/SSH e auditoria\n Feito por Rodolfo Brandao (QuanticoBit.com). Gratuito.\n' "$VERSION" "$arch" > "$d/DEBIAN/control"
    printf '#!/bin/sh\nset -e\n/opt/qbshield/qbshield service install || true\n' > "$d/DEBIAN/postinst"
    printf '#!/bin/sh\n[ "$1" = remove ] && /opt/qbshield/qbshield service uninstall || true\n' > "$d/DEBIAN/prerm"
    chmod 0755 "$d/DEBIAN/postinst" "$d/DEBIAN/prerm"
    dpkg-deb --root-owner-group -b "$d" "dist/qbshield_${VERSION}_${arch}.deb" >/dev/null
  fi
  if [ "$os" = "windows" ]; then
    # aplicativo: QuanticoShield.exe sem janela de console (duplo clique abre o app) + instalador por usuário
    CGO_ENABLED=0 GOOS=windows GOARCH="$arch" go build -trimpath -ldflags "$LDFLAGS -H=windowsgui" -o "${dir}/QuanticoShield.exe" ./cmd/qbshield
    cp installers/windows-app/* "$dir/"; cp installers/icons/QuanticoShield.ico "$dir/"
  fi
  if [ "$os" = "windows" ]; then (cd dist/bin && zip -qr "../${name}.zip" "$name"); else tar -C dist/bin -czf "dist/${name}.tar.gz" "$name"; fi
done
# Linux: pacote do APLICATIVO (instala só para o usuário, sem sudo)
for arch in amd64 arm64; do
  b="dist/bin/qbshield-${VERSION}-linux-${arch}/qbshield"
  if [ -f "$b" ]; then
    a="dist/linuxapp/QuanticoShield-${VERSION}-linux-${arch}"; mkdir -p "$a"
    cp "$b" "$a/qbshield"; cp installers/linux-app/install-app.sh "$a/"; cp installers/macos/QBShield.png "$a/QuanticoShield.png"
    printf 'QuanticoShield - QuanticoBit.com\nInstalar (sem sudo):  ./install-app.sh\nRemover:  ./install-app.sh --remover\nO app roda em segundo plano; fechar a janela nao para a protecao.\n' > "$a/LEIA-ME.txt"
    tar -C dist/linuxapp -czf "dist/QuanticoShield-${VERSION}-linux-${arch}-app.tar.gz" "QuanticoShield-${VERSION}-linux-${arch}"
  fi
done
# macOS: "QuanticoShield.app" (Intel + Apple Silicon) + .app.zip + .dmg
AMD="dist/bin/qbshield-${VERSION}-darwin-amd64/qbshield"; ARM="dist/bin/qbshield-${VERSION}-darwin-arm64/qbshield"
if [ -f "$AMD" ] && [ -f "$ARM" ]; then
  installers/make-macos-app.sh "$VERSION" "$AMD" "$ARM" dist/macapp
  (cd dist/macapp && zip -qry "../QuanticoShield-${VERSION}-macOS-app.zip" "QuanticoShield.app")
  if python3 -c "import pycdlib" 2>/dev/null; then
    python3 installers/dmg_iso.py dist/macapp installers/macos/LEIA-ME.txt "dist/QuanticoShield-${VERSION}-macOS.dmg" "QuanticoShield ${VERSION}" || echo "(DMG não gerado)"
  else
    echo "(pip install pycdlib para gerar o .dmg no Linux; no macOS/GitHub Actions o DMG real é gerado com hdiutil)"
  fi
fi
(cd dist && (sha256sum *.zip *.tar.gz *.deb *.dmg 2>/dev/null || shasum -a 256 *.zip *.tar.gz) > SHA256SUMS)
echo "pronto em dist/"
