# Política de segurança

## Reportar uma vulnerabilidade
Não abra issue pública. Envie os detalhes por e-mail para **rodolfogustavobrandao@outlook.com** (assunto: "QuanticoShield — segurança") com passos para reproduzir, versão e sistema. Respondemos em até 7 dias.

## Escopo
Painel web/API (autenticação, CSRF, CSP), atualizador, quarentena, leitura de assinaturas (arquivos malformados), SDKs.

## Boas práticas ao usar
- Mantenha o acesso remoto desligado, ou restrito por `remote_allow_cidrs`, firewall ou VPN.
- Trate `api.token` e `web.token` como senhas; rotacione com `qbshield token new`.
- Confira o fingerprint do certificado (`qbshield cert`).
- Baixe binários só das releases oficiais e valide `SHA256SUMS`.
