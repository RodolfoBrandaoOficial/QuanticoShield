<!-- QuanticoBit.com — hecho por Rodolfo Brandão (RodolfoBrandaoOficial) · gratuito -->
# Instalación

> 🌐 [Português](../INSTALACAO.md) · [English](../en/INSTALL.md) · **Español**

## Linux / FreeBSD / OpenBSD
```bash
tar xzf qbshield-1.5.3-linux-amd64.tar.gz && cd qbshield-1.5.3-linux-amd64
sudo install -m 0755 qbshield /usr/local/bin/qbshield
sudo qbshield update
sudo qbshield service install      # systemd (Linux)
qbshield ui                        # panel web
```
## macOS
```bash
tar xzf qbshield-1.5.3-darwin-arm64.tar.gz
sudo install -m 0755 qbshield-*/qbshield /usr/local/bin/qbshield
# el binario no está notarizado: la primera vez, clic derecho > Abrir, o: xattr -d com.apple.quarantine /usr/local/bin/qbshield
sudo qbshield service install      # launchd
```
## Windows (PowerShell como administrador)
```powershell
Expand-Archive qbshield-1.5.3-windows-amd64.zip .
.\qbshield-1.5.3-windows-amd64\qbshield.exe update
.\qbshield-1.5.3-windows-amd64\qbshield.exe service install   # tarea programada al iniciar
.\qbshield-1.5.3-windows-amd64\qbshield.exe ui
```
SmartScreen/Defender puede avisar porque el binario no tiene certificado de firma de código.

## Verificar la descarga
`sha256sum -c SHA256SUMS`

## Programar sin el servicio (cron)
```
0 3 * * *  /usr/local/bin/qbshield update
30 3 * * * /usr/local/bin/qbshield scan /www/wwwroot --quarantine --json > /var/log/qbshield-scan.json
```

## Bases de ClamAV (importante)
La red de ClamAV rechaza (HTTP 403) las descargas hechas por programas distintos de `freshclam`. Por eso:
```bash
# macOS:  brew install clamav        Debian/Ubuntu:  sudo apt install clamav-freshclam
qbshield update --freshclam          # descarga main/daily/bytecode.cvd con el freshclam oficial + YARA/IPs
```
Las demás fuentes (YARA, listas de IP) las descarga el propio QuanticoShield.

## sudo y la carpeta de datos
Con `sudo`, QuanticoShield usa `/var/lib/qbshield`; sin `sudo`, usa la carpeta de tu usuario (macOS: `~/Library/Application Support/qbshield`). Usa el mismo modo para `update` y `scan`, o fíjalo con `QBSHIELD_HOME=/ruta`.

## Instaladores
Windows: `instalar-windows.bat` · macOS: `install-macos.command` · Linux: `install-linux.sh` o el `.deb`. Todos registran el servicio con protección en tiempo real y actualización automática activadas. Detalles: [UPDATES.md](UPDATES.md).
