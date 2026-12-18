#!/usr/bin/env bash
# QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
# Monta "QuanticoShield.app" (Intel + Apple Silicon) e, no macOS, o .dmg com atalho para Aplicativos.
#   installers/make-macos-app.sh <versao> <binario-amd64> <binario-arm64> <pasta-de-saida>
# Funciona no Linux (gera só o .app) e no macOS (gera também o .dmg real com hdiutil + assinatura ad-hoc).
set -euo pipefail
VER="${1:?versão}"; AMD="${2:?binário darwin/amd64}"; ARM="${3:?binário darwin/arm64}"; OUT="${4:?pasta de saída}"
HERE="$(cd "$(dirname "$0")" && pwd)"
APP="$OUT/QuanticoShield.app"
mkdir -p "$OUT"
[ -d "$APP" ] && mv "$APP" "$APP.old.$$"   # nunca apaga nada em massa; o antigo fica com outro nome
mkdir -p "$APP/Contents/MacOS" "$APP/Contents/Resources"
sed "s/@VERSION@/$VER/g" "$HERE/macos/Info.plist.in" > "$APP/Contents/Info.plist"
cp "$HERE/macos/QBShield.icns" "$APP/Contents/Resources/"
install -m 0755 "$HERE/macos/launcher.sh" "$APP/Contents/MacOS/QuanticoShield"
install -m 0755 "$AMD" "$APP/Contents/MacOS/qbshield-amd64"
install -m 0755 "$ARM" "$APP/Contents/MacOS/qbshield-arm64"
echo "✔ $APP"
if [ "$(uname -s)" = "Darwin" ]; then
  codesign --force --deep -s - "$APP" 2>/dev/null && echo "✔ assinatura ad-hoc" || echo "(sem codesign)"
  S="$OUT/dmg-staging.$$"; mkdir -p "$S"
  cp -R "$APP" "$S/"; ln -s /Applications "$S/Applications"; cp "$HERE/macos/LEIA-ME.txt" "$S/"; install -m 0755 "$HERE/macos/Autorizar QuanticoShield.command" "$S/"
  hdiutil create -volname "QuanticoShield $VER" -srcfolder "$S" -ov -format UDZO "$OUT/QuanticoShield-$VER-macOS.dmg" >/dev/null
  echo "✔ $OUT/QuanticoShield-$VER-macOS.dmg"
fi
