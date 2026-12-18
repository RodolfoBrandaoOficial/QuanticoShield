#!/usr/bin/env bash
# QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
# Marca o QuanticoShield como aplicativo confiável neste Mac (resolve "não pode ser verificado" e erros de permissão).
# Dê dois cliques. Pede a senha de administrador só para o codesign/spctl.
APP="/Applications/QuanticoShield.app"
[ -d "$APP" ] || APP="$(cd "$(dirname "$0")" && pwd)/QuanticoShield.app"
[ -d "$APP" ] || { echo "QuanticoShield.app não encontrado. Arraste-o para Aplicativos primeiro."; read -r -p "ENTER para fechar"; exit 1; }
echo "→ removendo a marca de quarentena…"
xattr -dr com.apple.quarantine "$APP" 2>/dev/null || sudo xattr -dr com.apple.quarantine "$APP"
echo "→ assinando localmente (ad-hoc)…"
sudo codesign --force --deep --sign - "$APP" 2>/dev/null && echo "   ok" || echo "   (sem codesign; sem problema)"
echo "→ registrando como aplicativo confiável…"
sudo spctl --add --label "QuanticoShield" "$APP" 2>/dev/null && echo "   ok" || echo "   (spctl não aceitou; o passo anterior já basta)"
echo
echo "✔ Pronto. Para o app enxergar TODAS as pastas, conceda 'Acesso Total ao Disco' (o macOS não permite por comando):"
echo "  vou abrir a tela certa; clique no + e escolha QuanticoShield."
open "x-apple.systempreferences:com.apple.preference.security?Privacy_AllFiles" 2>/dev/null || true
open "$APP"
read -r -p "ENTER para fechar"
