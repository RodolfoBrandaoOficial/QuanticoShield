<!-- QuanticoBit.com — made by Rodolfo Brandão (RodolfoBrandaoOficial) · free of charge -->
# Installation

> 🌐 [Português](../INSTALACAO.md) · **English** · [Español](../es/INSTALL.md)

## Linux / FreeBSD / OpenBSD
```bash
tar xzf qbshield-1.6.2-linux-amd64.tar.gz && cd qbshield-1.6.2-linux-amd64
sudo install -m 0755 qbshield /usr/local/bin/qbshield
sudo qbshield update
sudo qbshield service install      # systemd (Linux)
qbshield ui                        # web panel
```
## macOS
```bash
tar xzf qbshield-1.6.2-darwin-arm64.tar.gz
sudo install -m 0755 qbshield-*/qbshield /usr/local/bin/qbshield
# the binary is not notarized: the first time, right-click > Open, or: xattr -d com.apple.quarantine /usr/local/bin/qbshield
sudo qbshield service install      # launchd
```
## Windows (PowerShell as Administrator)
```powershell
Expand-Archive qbshield-1.6.2-windows-amd64.zip .
.\qbshield-1.6.2-windows-amd64\qbshield.exe update
.\qbshield-1.6.2-windows-amd64\qbshield.exe service install   # scheduled task at startup
.\qbshield-1.6.2-windows-amd64\qbshield.exe ui
```
SmartScreen/Defender may warn because the binary has no code-signing certificate.

## Verify the download
`sha256sum -c SHA256SUMS`

## Schedule without the service (cron)
```
0 3 * * *  /usr/local/bin/qbshield update
30 3 * * * /usr/local/bin/qbshield scan /www/wwwroot --quarantine --json > /var/log/qbshield-scan.json
```

## ClamAV databases (important)
ClamAV's network refuses (HTTP 403) downloads from any program other than `freshclam`. So:
```bash
# macOS:  brew install clamav        Debian/Ubuntu:  sudo apt install clamav-freshclam
qbshield update --freshclam          # downloads main/daily/bytecode.cvd through the official freshclam + YARA/IPs
```
The other sources (YARA, IP lists) are downloaded by QuanticoShield itself.

## sudo and the data folder
With `sudo`, QuanticoShield uses `/var/lib/qbshield`; without it, it uses your user folder (macOS: `~/Library/Application Support/qbshield`). Use the same mode for `update` and `scan`, or pin it with `QBSHIELD_HOME=/path`.

## Installers
Windows: `instalar-windows.bat` · macOS: `install-macos.command` · Linux: `install-linux.sh` or the `.deb`. All of them register the service with real-time protection and automatic updates on. Details: [UPDATES.md](UPDATES.md).
