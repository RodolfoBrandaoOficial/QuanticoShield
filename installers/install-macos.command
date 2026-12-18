#!/usr/bin/env bash
# QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
# Instalador do QuanticoShield para macOS (launchd). Dê dois cliques ou rode no Terminal. Pede a senha de administrador.
set -euo pipefail
cd "$(dirname "$0")"
BIN=""
for c in ./qbshield ./bin/qbshield; do [ -f "$c" ] && BIN="$c" && break; done
[ -n "$BIN" ] || { echo "binário 'qbshield' não encontrado nesta pasta"; read -r -p "ENTER para fechar"; exit 1; }
# o macOS marca arquivos baixados como "em quarentena"; liberamos só este binário
xattr -d com.apple.quarantine "$BIN" 2>/dev/null || true
chmod +x "$BIN"
sudo mkdir -p /usr/local/qbshield /usr/local/bin
sudo install -m 0755 "$BIN" /usr/local/qbshield/qbshield
sudo ln -sf /usr/local/qbshield/qbshield /usr/local/bin/qbshield
echo "→ atualizando as bases de vírus…"
sudo env QBSHIELD_HOME=/var/lib/qbshield /usr/local/qbshield/qbshield update || echo "(o ClamAV exige o freshclam oficial: brew install clamav && sudo qbshield update --freshclam)"
sudo /usr/local/qbshield/qbshield service install
echo
echo "✔ QuanticoShield instalado. Painel:  qbshield ui   (janela de app: qbshield app)"
echo "  Para o serviço enxergar todas as pastas, em Ajustes do Sistema > Privacidade e Segurança > Acesso Total ao Disco, adicione /usr/local/qbshield/qbshield"
read -r -p "ENTER para fechar"
