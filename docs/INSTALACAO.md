# Instalação

> 🌐 **Português** · [English](en/INSTALL.md) · [Español](es/INSTALL.md)

## Linux / FreeBSD / OpenBSD
```bash
tar xzf qbshield-1.0.2-linux-amd64.tar.gz && cd qbshield-1.0.2-linux-amd64
sudo install -m 0755 qbshield /usr/local/bin/qbshield
sudo qbshield update
sudo qbshield service install      # systemd (Linux)
qbshield ui                        # painel
```
## macOS
```bash
tar xzf qbshield-1.0.2-darwin-arm64.tar.gz
sudo install -m 0755 qbshield-*/qbshield /usr/local/bin/qbshield
# o binário não é assinado: na primeira vez, clique com o botão direito > Abrir, ou: xattr -d com.apple.quarantine /usr/local/bin/qbshield
sudo qbshield service install      # launchd
```
## Windows (PowerShell como Administrador)
```powershell
Expand-Archive qbshield-1.0.2-windows-amd64.zip .
.\qbshield-1.0.2-windows-amd64\qbshield.exe update
.\qbshield-1.0.2-windows-amd64\qbshield.exe service install   # tarefa agendada na inicialização
.\qbshield-1.0.2-windows-amd64\qbshield.exe ui
```
O SmartScreen/Defender pode avisar por o binário não ter assinatura de código.

## Verificar o download
`sha256sum -c SHA256SUMS`

## Agendar sem serviço (cron)
```
0 3 * * *  /usr/local/bin/qbshield update
30 3 * * * /usr/local/bin/qbshield scan /www/wwwroot --quarantine --json > /var/log/qbshield-scan.json
```

## Bases do ClamAV (importante)
A rede do ClamAV recusa (HTTP 403) downloads feitos por programas que não sejam o `freshclam`. Por isso:
```bash
# macOS:  brew install clamav        Debian/Ubuntu:  sudo apt install clamav-freshclam
qbshield update --freshclam          # baixa main/daily/bytecode.cvd pelo freshclam oficial + YARA/IPs
```
As demais fontes (YARA, listas de IP) são baixadas pelo próprio QuanticoShield.

## sudo e a pasta de dados
Com `sudo` o QuanticoShield usa `/var/lib/qbshield`; sem `sudo`, usa a pasta do seu usuário (macOS: `~/Library/Application Support/qbshield`). Use o mesmo modo para `update` e `scan`, ou fixe com `QBSHIELD_HOME=/caminho`.


## Instaladores
Windows: `instalar-windows.bat` · macOS: `install-macos.command` · Linux: `install-linux.sh` ou `.deb`. Todos registram o serviço com tempo real e atualização automática ligados. Detalhes: [ATUALIZACAO.md](ATUALIZACAO.md).
