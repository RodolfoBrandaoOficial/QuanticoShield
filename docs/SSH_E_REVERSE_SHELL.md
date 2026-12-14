# SSH e reverse shell — o que o QuanticoShield procura

> 🌐 **Português** · [English](en/SSH_REVERSE_SHELL.md) · [Español](es/SSH_REVERSE_SHELL.md)

## Reverse shell (processo ligado para fora)
`qbshield net` e `qbshield proc` marcam como **CRÍTICO**:
- `bash`, `sh`, `nc`, `ncat`, `socat`, `cmd`, `powershell` com conexão ESTABLISHED para IP público;
- linhas de comando com `/dev/tcp/`, `bash -i`, `nc -e`, `socat ... exec`, `python -c 'import socket…'`, `perl -e 'use Socket'`, `curl|sh`, `TCPClient` (PowerShell), `-EncodedCommand` longo;
- interpretadores (`python`, `perl`, `php`, `curl`, `wget`…) rodando como usuário web e conectando para fora.

## Túnel SSH reverso
`ssh -R`/`autossh -R`/`-o RemoteForward` abre uma porta no servidor remoto apontando para esta máquina — é a forma mais comum de deixar uma porta dos fundos. Regras:
- **CRÍTICO**: roda como usuário web ou de pasta temporária;
- **AVISO**: qualquer outro `-R` ativo (confirme se é seu);
- **INFO**: `-L`/`-D` (túnel de saída).

## Servidor SSH
`PermitRootLogin yes`, `PasswordAuthentication yes`, `PermitEmptyPasswords yes`, `GatewayPorts`, `AllowTcpForwarding`, `PermitTunnel`; `authorized_keys` gravável por outros (`chmod 700 ~/.ssh && chmod 600 ~/.ssh/authorized_keys`), alterada nos últimos N dias (`--days`) ou com `command=` suspeito; força bruta (≥20 senhas erradas do mesmo IP) e logins aceitos, inclusive de IPs em listas de reputação.

## Falsos positivos
Use `allow_ips`, `allow_outbound_processes` e `allow_listen_ports` em `config.json` (ou Configurações no painel) para IPs/serviços conhecidos. Cloudflare não entra na contagem de flood.
