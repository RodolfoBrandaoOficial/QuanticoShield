<!-- QuanticoBit.com — hecho por Rodolfo Brandão (RodolfoBrandaoOficial) · gratuito -->
# SSH y reverse shell — qué busca QuanticoShield

> 🌐 [Português](../SSH_E_REVERSE_SHELL.md) · [English](../en/SSH_REVERSE_SHELL.md) · **Español**

## Reverse shell (proceso conectado hacia afuera)
`qbshield net` y `qbshield proc` marcan como **CRÍTICO**:
- `bash`, `sh`, `nc`, `ncat`, `socat`, `cmd`, `powershell` con conexión ESTABLISHED hacia una IP pública;
- líneas de comando con `/dev/tcp/`, `bash -i`, `nc -e`, `socat ... exec`, `python -c 'import socket…'`, `perl -e 'use Socket'`, `curl|sh`, `TCPClient` (PowerShell), `-EncodedCommand` largo;
- intérpretes (`python`, `perl`, `php`, `curl`, `wget`…) ejecutándose como usuario web y conectando hacia afuera.

## Túnel SSH inverso
`ssh -R`/`autossh -R`/`-o RemoteForward` abre un puerto en el servidor remoto apuntando a esta máquina — es la forma más común de dejar una puerta trasera. Reglas:
- **CRÍTICO**: se ejecuta como usuario web o desde una carpeta temporal;
- **AVISO**: cualquier otro `-R` activo (confirma que es tuyo);
- **INFO**: `-L`/`-D` (túnel de salida).

## Servidor SSH
`PermitRootLogin yes`, `PasswordAuthentication yes`, `PermitEmptyPasswords yes`, `GatewayPorts`, `AllowTcpForwarding`, `PermitTunnel`; `authorized_keys` escribible por otros (`chmod 700 ~/.ssh && chmod 600 ~/.ssh/authorized_keys`), modificado en los últimos N días (`--days`) o con un `command=` sospechoso; fuerza bruta (≥20 contraseñas incorrectas desde la misma IP) e inicios de sesión aceptados, incluso desde IP en listas de reputación.

## Falsos positivos
Usa `allow_ips`, `allow_outbound_processes` y `allow_listen_ports` en `config.json` (o Configuración en el panel) para IP/servicios conocidos. Cloudflare no cuenta en el recuento de flood.
