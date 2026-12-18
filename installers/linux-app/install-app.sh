#!/usr/bin/env bash
# QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
# Instala o QuanticoShield como aplicativo SÓ para o seu usuário (sem sudo): menu de aplicativos + ícone.
#   ./install-app.sh            instala
#   ./install-app.sh --remover  desinstala
set -euo pipefail
cd "$(dirname "$0")"
D="${XDG_DATA_HOME:-$HOME/.local/share}"
APPDIR="$D/QuanticoShield"; BINLINK="$HOME/.local/bin/qbshield"
DESK="$D/applications/quanticoshield.desktop"; ICON="$D/icons/hicolor/256x256/apps/quanticoshield.png"
if [ "${1:-}" = "--remover" ]; then
  [ -x "$APPDIR/qbshield" ] && { "$APPDIR/qbshield" app --stop || true; "$APPDIR/qbshield" app --autostart off || true; }
  rm -f "$DESK" "$ICON" "$BINLINK" "$HOME/.config/autostart/quanticoshield.desktop"
  rm -rf "$APPDIR"
  echo "QuanticoShield removido. (Configurações e quarentena ficam em ~/.config/qbshield.)"; exit 0
fi
[ -f ./qbshield ] || { echo "binário 'qbshield' não encontrado nesta pasta"; exit 1; }
mkdir -p "$APPDIR" "$(dirname "$DESK")" "$(dirname "$ICON")" "$HOME/.local/bin"
install -m 0755 ./qbshield "$APPDIR/qbshield"
[ -f ./QuanticoShield.png ] && cp ./QuanticoShield.png "$ICON"
ln -sf "$APPDIR/qbshield" "$BINLINK"
cat > "$DESK" <<DESKTOP
[Desktop Entry]
Type=Application
Name=QuanticoShield
Comment=Antivírus e auditoria - QuanticoBit.com
Exec="$APPDIR/qbshield" app
Icon=quanticoshield
Terminal=false
Categories=Utility;Security;
StartupWMClass=QuanticoShield
Actions=Painel;

[Desktop Action Painel]
Name=Painel rápido (saúde do computador)
Exec="$APPDIR/qbshield" app --no-tray --popover
DESKTOP
command -v update-desktop-database >/dev/null && update-desktop-database "$(dirname "$DESK")" 2>/dev/null || true
read -r -p "Abrir o QuanticoShield em segundo plano ao entrar no sistema? [s/N] " r
[[ "${r:-n}" =~ ^[sSyY] ]] && "$APPDIR/qbshield" app --autostart on || true
echo "✔ Instalado. Abra \"QuanticoShield\" no menu de aplicativos (ou: qbshield app)."
echo "  Fechar a janela NÃO para a proteção. Encerrar de vez: qbshield app --stop"
echo "  (Se ~/.local/bin não estiver no PATH, use o menu ou $APPDIR/qbshield.)"
