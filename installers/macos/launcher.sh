#!/bin/bash
# QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
# Abre o QuanticoShield. A proteção roda em segundo plano; fechar a janela não interrompe nada.
D="$(cd "$(dirname "$0")" && pwd)"
case "$(uname -m)" in
  arm64) B="$D/qbshield-arm64" ;;
  *)     B="$D/qbshield-amd64" ;;
esac
exec "$B" app
