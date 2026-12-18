#!/usr/bin/env bash
# QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
# Instalador do QuanticoShield para Linux (systemd). Rode DENTRO da pasta extraída:  sudo ./install-linux.sh
# Instala em /opt/qbshield, cria o comando `qbshield`, registra o serviço (tempo real + atualização automática).
set -euo pipefail
[ "$(id -u)" = 0 ] || { echo "execute com sudo:  sudo ./install-linux.sh"; exit 1; }
cd "$(dirname "$0")"
BIN=""
for c in ./qbshield ./bin/qbshield; do [ -x "$c" ] && BIN="$c" && break; done
[ -n "$BIN" ] || { echo "binário 'qbshield' não encontrado nesta pasta"; exit 1; }
command -v systemctl >/dev/null || { echo "systemd não encontrado; rode 'qbshield daemon' no seu gerenciador de processos"; exit 1; }
install -d -m 0755 /opt/qbshield
install -m 0755 "$BIN" /opt/qbshield/qbshield
ln -sf /opt/qbshield/qbshield /usr/local/bin/qbshield
echo "→ atualizando as bases de vírus (pode demorar na primeira vez)…"
QBSHIELD_HOME=/var/lib/qbshield /opt/qbshield/qbshield update || echo "(algumas fontes falharam; o serviço tenta de novo sozinho)"
/opt/qbshield/qbshield service install
# atalho no menu de aplicativos (abre o app; a proteção continua em segundo plano ao fechar a janela)
mkdir -p /usr/share/applications /usr/share/icons/hicolor/256x256/apps
[ -f "$(dirname "$0")/macos/QBShield.png" ] && cp "$(dirname "$0")/macos/QBShield.png" /usr/share/icons/hicolor/256x256/apps/qbshield.png || true
cat > /usr/share/applications/qbshield.desktop <<'DESK'
[Desktop Entry]
Type=Application
Name=QuanticoShield
Comment=Antivirus e auditoria - QuanticoBit.com
Exec=/opt/qbshield/qbshield app
Icon=qbshield
Terminal=false
Categories=Utility;Security;
Actions=Painel;

[Desktop Action Painel]
Name=Painel rápido (saúde do computador)
Exec=/opt/qbshield/qbshield app --no-tray --popover
DESK
echo
echo "✔ QuanticoShield instalado. Painel:  qbshield ui     (2FA: qbshield 2fa setup)"
echo "  Desinstalar:  sudo /opt/qbshield/qbshield service uninstall && sudo rm -rf /opt/qbshield /usr/local/bin/qbshield"
