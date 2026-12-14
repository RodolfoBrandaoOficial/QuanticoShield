<!-- QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente -->
# Autenticação em dois fatores (2FA)

> 🌐 **Português** · [English](en/TWO_FACTOR.md) · [Español](es/TWO_FACTOR.md)

TOTP (RFC 6238; SHA-1, 6 dígitos, 30 s), compatível com Google Authenticator, Microsoft Authenticator, Authy, 1Password e Bitwarden.

## Ativar
- **Painel**: Configurações → *Ativar 2FA* → digite a chave no app → confirme com o código → **guarde os 8 códigos de recuperação** (aparecem uma vez).
- **Terminal**: `qbshield 2fa setup`.

## Como funciona
O link com token (`/?t=…`) é o 1.º fator; com 2FA ativo o painel pede também o código de 6 dígitos (cookie `qb_2fa` HttpOnly, 12 h). Cada código vale uma vez (anti-replay), há bloqueio após 8 erros em 10 min, e os códigos de recuperação ficam guardados só como SHA-256.
O token de API/SDK (cabeçalho `Authorization: Bearer`) **não** pede 2FA — é um segredo de máquina; proteja com `remote_allow_cidrs`/firewall.

## Perdeu o celular? (redefinir pelo terminal)
```bash
qbshield 2fa reset      # desativa o 2FA (exige acesso à máquina); depois rode: qbshield 2fa setup
qbshield 2fa recovery   # gera novos códigos de recuperação
qbshield 2fa status
```
O painel web **não** tem "redefinir sem código" de propósito: quem controla o terminal da máquina já é o administrador.
