<!-- QuanticoBit.com — made by Rodolfo Brandão (RodolfoBrandaoOficial) · free of charge -->
# SSH and reverse shell — what QuanticoShield looks for

> 🌐 [Português](../SSH_E_REVERSE_SHELL.md) · **English** · [Español](../es/SSH_REVERSE_SHELL.md)

## Reverse shell (process connected outward)
`qbshield net` and `qbshield proc` flag as **CRITICAL**:
- `bash`, `sh`, `nc`, `ncat`, `socat`, `cmd`, `powershell` with an ESTABLISHED connection to a public IP;
- command lines with `/dev/tcp/`, `bash -i`, `nc -e`, `socat ... exec`, `python -c 'import socket…'`, `perl -e 'use Socket'`, `curl|sh`, `TCPClient` (PowerShell), long `-EncodedCommand`;
- interpreters (`python`, `perl`, `php`, `curl`, `wget`…) running as the web user and connecting outward.

## Reverse SSH tunnel
`ssh -R`/`autossh -R`/`-o RemoteForward` opens a port on the remote server pointing back at this machine — the most common way to leave a back door. Rules:
- **CRITICAL**: runs as the web user or from a temporary folder;
- **WARNING**: any other active `-R` (confirm it is yours);
- **INFO**: `-L`/`-D` (outbound tunnel).

## SSH server
`PermitRootLogin yes`, `PasswordAuthentication yes`, `PermitEmptyPasswords yes`, `GatewayPorts`, `AllowTcpForwarding`, `PermitTunnel`; `authorized_keys` writable by others (`chmod 700 ~/.ssh && chmod 600 ~/.ssh/authorized_keys`), changed in the last N days (`--days`) or with a suspicious `command=`; brute force (≥20 wrong passwords from the same IP) and accepted logins, including from IPs on reputation lists.

## False positives
Use `allow_ips`, `allow_outbound_processes` and `allow_listen_ports` in `config.json` (or Settings in the panel) for known IPs/services. Cloudflare is not counted toward the flood count.
