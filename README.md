<p align="center"><img src="docs/img/banner.png" alt="QuanticoShield — by QuanticoBit" width="100%"></p>

<p align="center">🌐 <a href="README.pt.md">Português</a> · <b>English</b> · <a href="README.es.md">Español</a></p>

<p align="center">
  <b>Antivirus, server auditor and SSH / reverse shell monitor in pure Go.</b><br>
  CLI · TUI · web panel and app window · remote API and SDKs · Docker · Linux, Windows, macOS and BSD<br>
  <i>Free · made by Rodolfo Brandão — <a href="https://quanticobit.com">QuanticoBit.com</a></i>
</p>

<p align="center">
  <a href="https://github.com/RodolfoBrandaoOficial/QuanticoShield/actions"><img alt="CI" src="https://img.shields.io/badge/CI-GitHub%20Actions-2b1d6e"></a>
  <img alt="Go" src="https://img.shields.io/badge/Go-1.22%2B-00ADD8">
  <img alt="Dependencies" src="https://img.shields.io/badge/dependencies-zero-4be28b">
  <img alt="Platforms" src="https://img.shields.io/badge/platforms-linux%20%7C%20windows%20%7C%20macos%20%7C%20bsd-5a4a99">
  <img alt="Languages" src="https://img.shields.io/badge/docs-PT%20%7C%20EN%20%7C%20ES-green">
</p>

> By [**QuanticoBit**](https://www.quanticobit.com) · [rodolfobrandao.com.br](https://rodolfobrandao.com.br)

---

> **About this project.** Conceived, directed and published by **Rodolfo Brandão ([@RodolfoBrandaoOficial](https://github.com/RodolfoBrandaoOficial) · QuanticoBit)**. The code was developed with **AI assistance (Claude, by Anthropic)** under his direction, with **automated tests and a security review** (see [SECURITY.md](SECURITY.md)). Released **free of charge**. Every source file carries the QuanticoBit.com signature.
>
> ℹ️ The app interface is in Brazilian Portuguese; the documentation is available in Portuguese, English and Spanish.

## Contents
[Why it exists](#why-it-exists) · [Screenshots](#screenshots) · [Install](#install-with-service-real-time-and-automatic-updates) · [Quick start](#quick-start) · [Features](#features) · [What it detects](#what-it-detects) · [Virus databases](#virus-databases-and-licenses) · [Remote management, SDK and Docker](#remote-management-sdk-and-docker) · [Security](#security-of-quanticoshield-itself) · [Build](#build) · [Limitations](#limitations-please-read) · [Contributing](#contributing) · [Support the project](#support-the-project-pix)

Website: **[shield.quanticobit.com](https://shield.quanticobit.com)** · site source in [`site/`](site/)

📚 **Documentation in English:** [Installation](docs/en/INSTALL.md) · [App](docs/en/APP.md) · [Windows](docs/en/WINDOWS.md) · [Intruder Guardian](docs/en/GUARDIAN.md) · [Updates](docs/en/UPDATES.md) · [Publishing](docs/en/PUBLISHING.md) · [Tools](docs/en/TOOLS.md) · [2FA](docs/en/TWO_FACTOR.md) · [SSH and reverse shell](docs/en/SSH_REVERSE_SHELL.md) · [Report](docs/en/REPORT.md) · [Docker](docs/en/DOCKER.md) · [API](docs/en/API.md) · [Native app](docs/en/NATIVE_APP.md) · [Donate](docs/en/DONATE.md)

## Why it exists
Hosting servers (Apache/Nginx + PHP, aaPanel, cPanel…) get infected by webshells, miners and reverse SSH tunnels that desktop antivirus products do not see. QuanticoShield brings together, **in one tool**, file scanning (ClamAV + YARA + heuristics) and system auditing (connections, processes, SSH, persistence), with a friendly interface and everything in **a single static binary with no dependencies**.

## Application
`qbshield app` (or the shortcut/Launchpad) opens the app window; protection keeps running in the background when you close it and, when you reopen it, everything continues where it left off. App packages for **macOS** (`.dmg` → Applications), **Windows** (`QuanticoShield.exe` + installer without administrator) and **Linux** (`install-app.sh`, no sudo). Sounds, a 3D animation during the scan and a real-time **Intruder Guardian**. A colour-coded tray icon (green/yellow/red/grey) shows the protection status, and minimizing on Windows sends the window to the tray. Details in [docs/en/APP.md](docs/en/APP.md) and [docs/en/GUARDIAN.md](docs/en/GUARDIAN.md).

## Screenshots
Panel with a rounded window, a fixed round action button at the bottom, animated illustrations and the **bubble Space Lens**. (The interface text is in Portuguese.)

<p align="center">
  <img src="docs/img/ui-bandeja.png" width="36%" alt="Tray quick panel">
</p>

<p align="center">
  <img src="docs/img/ui-desempenho.png" width="32%" alt="Performance overview">
  <img src="docs/img/ui-memoria.png" width="32%" alt="Memory clean">
  <img src="docs/img/ui-personalizar.png" width="32%" alt="Customize">
</p>

<p align="center">
  <img src="docs/img/ui-pastas-contaminadas.png" width="98%" alt="Folders with several infected items">
</p>
<p align="center">
  <img src="docs/img/ui-analise-ao-vivo.png" width="49%" alt="Live Smart Scan with 3D globe">
  <img src="docs/img/ui-analise.png" width="49%" alt="Smart Scan result">
  <img src="docs/img/ui-analise-alerta.png" width="49%" alt="Threat alert">
</p>
<p align="center">
  <img src="docs/img/ui-varredura.png" width="49%" alt="Malware scan">
  <img src="docs/img/ui-auditoria.png" width="49%" alt="System audit">
</p>
<p align="center">
  <img src="docs/img/ui-rede.png" width="49%" alt="Network and connections">
  <img src="docs/img/ui-quarentena.png" width="49%" alt="Encrypted quarantine">
</p>
<p align="center">
  <img src="docs/img/ui-assistente.png" width="49%" alt="Assistant: system health">
  <img src="docs/img/ui-limpeza.png" width="49%" alt="System cleanup">
</p>
<p align="center">
  <img src="docs/img/ui-lupa.png" width="49%" alt="Space lens">
  <img src="docs/img/ui-fundo-bau.png" width="49%" alt="Chest bottom">
</p>
<p align="center">
  <img src="docs/img/ui-desinstalador.png" width="49%" alt="Uninstaller">
  <img src="docs/img/ui-atualizador.png" width="49%" alt="Updater">
</p>
<p align="center">
  <img src="docs/img/ui-extensoes.png" width="49%" alt="Browser extensions">
  <img src="docs/img/ui-otimizacao.png" width="49%" alt="Optimization (startup)">
</p>
<p align="center">
  <img src="docs/img/ui-privacidade.png" width="49%" alt="Privacy">
  <img src="docs/img/ui-triturador.png" width="49%" alt="File shredder">
</p>
<p align="center">
  <img src="docs/img/ui-configuracoes.png" width="49%" alt="Settings and 2FA">
  <img src="docs/img/ui-2fa-login.png" width="49%" alt="Two-factor login">
</p>
<p align="center"><img src="docs/img/ui-guardiao.png" width="70%" alt="Intruder Guardian: real-time alerts"></p>
<p align="center"><img src="docs/img/tui.png" width="48%" alt="Terminal (TUI)"> <img src="docs/img/tui-analise.png" width="48%" alt="Smart Scan in the terminal"></p>

## Install (with service, real time and automatic updates)
| System | How |
|---|---|
| **Windows** | extract the `.zip` → right-click `instalar-windows.bat` → *Run*. (To build a `Setup.exe` use `installers/qbshield.iss` in Inno Setup.) Installs to `Program Files\QBShield`, creates a Start Menu shortcut and registers the service. |
| **macOS (app)** | open the `.dmg`, drag to Applications and double-click *Autorizar QuanticoShield.command* (or follow the steps in [docs/en/APP.md](docs/en/APP.md)). |
| **macOS (service)** | extract the `.tar.gz` → double-click `install-macos.command` (asks for the administrator password). |
| **Windows (app, no admin)** | extract `...-windows-amd64.zip` (or `-arm64` for ARM PCs, `-386` for 32-bit) → `Instalar-QuanticoShield.bat`. Default antivirus on Windows: see [docs/en/WINDOWS.md](docs/en/WINDOWS.md). |
| **Linux (app, no sudo)** | extract `QuanticoShield-<v>-linux-<arch>-app.tar.gz` → `./install-app.sh`. |
| **Linux** | `sudo ./install-linux.sh`, or `sudo dpkg -i qbshield_*_amd64.deb` (Debian/Ubuntu). |
| **Docker** | `docker compose up -d` — see [docs/en/DOCKER.md](docs/en/DOCKER.md). |

The service keeps **real time** on, updates the **databases every 6 h** and **the program itself every 24 h** (from GitHub Releases, with SHA-256 verification and an optional Ed25519 signature — [docs/en/UPDATES.md](docs/en/UPDATES.md)).

## Quick start
```bash
# 1. download the virus databases (YARA, malicious IPs + ClamAV via the official freshclam)
qbshield update --freshclam      # (install first: brew install clamav / apt install clamav-freshclam)

# 2. scan
qbshield scan --quick                     # risky folders
qbshield scan --full                      # whole disk
qbshield scan /www/wwwroot --quarantine   # isolates confirmed malware

# 3. system: connections, reverse shell, SSH, processes, persistence
sudo qbshield audit

# 4. interfaces
qbshield tui          # terminal
qbshield ui           # web panel at http://127.0.0.1:8765 (link with token printed in the terminal)

# 5. as a service (real time + scheduler + panel)
sudo qbshield service install
```
Detailed installation: [docs/en/INSTALL.md](docs/en/INSTALL.md). Exit codes: `0` clean · `1` suspicious/warning · `2` infected/critical · `3` error.

## Features
| | |
|---|---|
| **4 ways to use it** | CLI for scripts/cron, terminal TUI, local web panel and **app window** (`qbshield app`) |
| **Assistant (no AI)** | health score 0–100, prioritized recommendations, comparison with the previous analysis and a forecast of when the disk fills up — local rules and statistics, nothing leaves the machine |
| **Maintenance tools** | system junk, Mail attachments, trash, **space lens**, **chest bottom**, **uninstaller** (with leftovers on macOS), updater, browser extensions, startup optimization, privacy, **shredder** and maintenance — [docs/en/TOOLS.md](docs/en/TOOLS.md) |
| **2FA (TOTP)** | Google/Microsoft Authenticator, Authy, 1Password…; recovery codes; reset from the terminal — [docs/en/TWO_FACTOR.md](docs/en/TWO_FACTOR.md) |
| **Themes, sorting and report** | colour picker 🎨 (green, blue, purple…), lists sortable by size/name/date, an *About* screen and a **`.log` report** of what was found (`qbshield report`) — [docs/en/REPORT.md](docs/en/REPORT.md) |
| **Performance & health** | memory (normal and forced clean), processes, battery health/cycles, system errors, uptime, and a Customize screen for the sidebar, tray cards and alert thresholds — see [docs/en/PERFORMANCE.md](docs/en/PERFORMANCE.md) |
| **Status tray icon** | green = protected · yellow = attention · red = pending threat · grey = stopped; on Windows, minimizing sends the app to the tray |
| **Intruder Guardian** | real-time alerts for a new open port, new SSH key/user, reverse shell, SSH brute force, changes to critical files and persistence — [docs/en/GUARDIAN.md](docs/en/GUARDIAN.md) |
| **Live analysis + sounds** | lightning scan, what is being checked right now, a 3D globe and sounds for each action (toggle) |
| **Installers + self-update** | Windows, macOS and Linux (`.deb`); real time and updates on by default |
| **Signature engine** | ClamAV (`.cvd/.cld/.hdb/.hsb/.ndb`), YARA (subset) and MalwareBazaar hashes |
| **Server audit** | network, processes, **SSH/reverse SSH**, cron/systemd/launchd/registry, SUID, `hosts` |
| **Safe quarantine** | AES-256-GCM, no execute permission, controlled restore |
| **API + SDK** | REST over HTTPS (TLS 1.3 + token); Go and Python SDKs; OpenAPI |
| **Docker** | non-root `scratch` image, compose, GitHub Actions (binaries + GHCR) |
| **Zero dependencies** | Go standard library only; no CGO; static binary |
| **Cross-platform** | linux (amd64/arm64/arm/386/riscv64), windows (amd64/386/arm64), macOS (amd64/arm64), freebsd, openbsd |

<p align="center"><img src="docs/img/arquitetura.png" width="85%" alt="Architecture"></p>

## What it detects
**Files** (it never executes anything it analyzes)
- MD5/SHA1/SHA256 hashes and body patterns from **ClamAV** (`.cvd`/`.cld`, with header MD5 verification).
- **YARA** (subset: text/hex/regex strings, `nocase/wide/fullword`, `and/or/not`, `N of them`, `at/in`, `filesize`, `uintN`) with ~25 built-in rules — PHP/JSP/ASP webshells, miners, reverse shells (bash/python/perl/PowerShell), downloaders, loaders — plus the community rules downloaded by `update`.
- Heuristics: PHP hidden under another extension, typical webshell names, PHP in upload/media/backup folders, packed PE, ELF in `/tmp`, `.htaccess` with auto-prepend.
- Inside **zip, gz and tar** (2 levels, anti-bomb limits) and an allow-list for false positives.

**System** (`net`, `proc`, `ssh`, `persist`, `audit`)
- **Network**: connections per process/user; shell/`nc`/`socat` connecting outward (reverse shell); web user with an outbound connection; mining ports; IPs on reputation lists; many hits from one IP (Cloudflare does not count as flood); exposed databases/Docker/Redis.
- **SSH / reverse SSH**: active `ssh -R`/`autossh` tunnels, `sshd_config` (root, password, empty password, GatewayPorts, TcpForwarding), loose/recent `authorized_keys` or ones with a suspicious `command=`, brute force and logins from malicious IPs. See [docs/en/SSH_REVERSE_SHELL.md](docs/en/SSH_REVERSE_SHELL.md).
- **Processes**: executable in `/tmp`, deleted binary, miners, reverse-shell command lines, web user with a shell, headless browser as root, high CPU.
- **Persistence**: cron, systemd, `rc.local`/profile, `ld.so.preload`, extra UID 0, passwordless sudo for the web user, SUID in data folders; macOS LaunchAgents/Daemons; Windows Run/RunOnce, scheduled tasks, Startup; `hosts` blocking antivirus.

## Virus databases and licenses
`qbshield sources` generates `sources.json` (editable). Default:

| Source | Content | License |
|---|---|---|
| ClamAV `main.cvd`, `daily.cvd` | hashes and patterns | GPL-2.0 |
| abuse.ch Feodo Tracker | botnet IPs | CC0 |
| abuse.ch MalwareBazaar | SHA256 hashes | CC0 — **free key** in `ABUSECH_AUTH_KEY` |
| abuse.ch SSLBL, ipsum, Binary Defense, blocklist.de, GreenSnow | malicious IP lists | open feeds (GitHub raw / CDNs) |
| Neo23x0 signature-base IOCs | SHA256/MD5 hashes | DRL 1.1 |
| elastic/protections-artifacts | YARA | Elastic License 2.0 (local use) |

ClamAV is downloaded through the official `freshclam` automatically when it is installed (its network refuses other clients with HTTP 403). The free abuse.ch key can be saved once with `qbshield update --set-key YOUR_KEY` (get it at <https://auth.abuse.ch>). Sources are editable in `sources.json` (`qbshield sources`); existing `sources.json` files keep their list, so delete it to receive the new defaults.
| Emerging Threats, CINS | compromised IPs | per each site |
| Neo23x0 signature-base | YARA | Detection Rule License 1.1 |
| ReversingLabs, bartblaze | YARA | MIT |
| Yara-Rules/rules | YARA | GPL-2.0 |

**No database ships embedded** (only our own rules): `update` downloads straight from the official sources over HTTPS. ClamAV's CDN only serves `freshclam` (HTTP 403 for other clients), so use `qbshield update --freshclam`. Offline: `qbshield update --import file.cvd`. Check the licenses before redistributing the databases. Data lives in `/var/lib/qbshield` (root) or `~/.config/qbshield` / `%AppData%\qbshield`; change it with `QBSHIELD_HOME`.

## Remote management, SDK and Docker
**Remote access** (off by default):
```bash
qbshield daemon --remote 0.0.0.0:8766   # panel + API over HTTPS (TLS 1.3) with its own token
qbshield token                          # API token  (token new = rotate)
qbshield cert                           # certificate SHA-256 fingerprint
```
Lockout after invalid attempts, IP filter (`remote_allow_cidrs`) and a token separate from the local panel. Details: [docs/en/API.md](docs/en/API.md) · [docs/openapi.yaml](docs/openapi.yaml).

**Go SDK**
```go
c, _ := client.New("https://server:8766", token, client.WithFingerprint(fp))
id, _ := c.StartScan(ctx, "quick", nil)
snap, _ := c.WaitScan(ctx, id, 2*time.Second)
```
**Python SDK**
```python
from qbshield import QBShield
qb = QBShield("https://server:8766", token, fingerprint=fp)
for f in qb.audit(): print(f["sev"], f["title"])
```
**Docker**
```bash
docker compose up -d
docker compose exec qbshield /qbshield token
```
See [docs/en/DOCKER.md](docs/en/DOCKER.md). **GitHub Actions**: CI on Linux/macOS/Windows and a release with binaries + an image on GHCR when you create a `v*` tag.

## Security of QuanticoShield itself
- Local panel **only on 127.0.0.1**; remote access is a separate, opt-in, HTTPS-only listener. 256-bit token (`0600` file), `HttpOnly/SameSite=Strict` cookie, `Host` check (anti DNS-rebinding) and `Origin` check (anti-CSRF), strict CSP with no inline scripts/styles.
- The client never sends paths to quarantine/restore — only validated IDs or a detection's index.
- **Encrypted quarantine** (AES-256-GCM), restore without overwriting and with tamper detection. **Nothing is deleted automatically.**
- Updater: HTTPS only (TLS ≥ 1.2), no redirects to HTTP, size limits, validation (CVD MD5, YARA rules, HTML rejected), atomic writes confined to `sigs/`.
- **Optional 2FA** on the panel (TOTP, anti-replay, lockout); **destructive tool actions only in the local panel** — the remote API is read-only for them; delete/move uses indexes from the last analysis, never client paths; personal files go to the **trash**.
- Self-update: HTTPS to GitHub hosts only, mandatory SHA-256, optional Ed25519 signature, no downgrade.
- Linux service with `NoNewPrivileges`, `ProtectSystem`, `ProtectHome=read-only`.
- Zero third-party dependencies. Disclosure policy: [SECURITY.md](SECURITY.md).

## Build
```bash
make test        # go vet + tests
make build       # local binary
./build.sh       # every system into dist/ (tar.gz/zip + SHA256SUMS)
```
Requires Go 1.22+.

## Limitations (please read)
- **Shredder**: on SSD, APFS, Btrfs and copy-on-write disks, overwriting does not guarantee physical erasure; use disk encryption.
- **Uninstaller**: full removal (with leftovers) on macOS and apt/snap/flatpak on Linux; on Windows it shows the official uninstaller command.
- **App window**: uses Chrome/Edge/Brave/Chromium in app mode; it is not a packaged native app (see [docs/en/NATIVE_APP.md](docs/en/NATIVE_APP.md)).
- **Not a replacement** for a commercial antivirus with a kernel driver: real time is periodic scanning of the configured folders; it does not intercept file opens.
- ClamAV: hash (`.hdb/.hsb`) and body signatures with wildcards (`??`, `*`, `{n}`, `{n-m}`) are supported; `.mdb/.msb`, alternations/nibbles, `.ldb` and `.cdb` are **not**. The CVD's digital signature (DSA) is not verified, only the header MD5.
- YARA: subset; rules with `import`, `for`, `xor`/`base64`, modules are counted and ignored.
- No unpacking of rar/7z/dmg; no dynamic analysis/sandbox.
- Windows/macOS/BSD: binaries are compiled but execution tests are mainly on Linux; network/processes use `netstat`/`tasklist`/`lsof`/`ps`. The Windows service is a scheduled task.
- Use alongside updates, a firewall, backups and least privilege.

## Contributing
See [CONTRIBUTING.md](CONTRIBUTING.md). Reports of false positives (with the hash, never the malicious file) help a lot.

## Support the project (Pix)
QuanticoShield is made by an independent developer. If it helped you, consider donating via **Pix** (Brazil's instant-payment system; it needs a Brazilian bank account) — any amount is welcome:

<p align="center"><img src="docs/img/pix-qr.png" width="260" alt="Pix QR code"></p>

- **Pix key (e-mail):** `rodolfogustavobrandao@outlook.com`
- **Pix copy-and-paste:**
```
00020126800014BR.GOV.BCB.PIX0133rodolfogustavobrandao@outlook.com0221Doacao QuanticoShield5204000053039865802BR5923RODOLFO GUSTAVO BRANDAO6009SAO PAULO622605224QaVO27lHzckJqSXBzmixf63041A5C
```
More details in [docs/en/DONATE.md](docs/en/DONATE.md). Thank you! 💜

## License
QuanticoShield code © [QuanticoBit](https://www.quanticobit.com) — Rodolfo Brandão. Free, under the **MIT license** (see [`LICENSE`](LICENSE)): use, copy, modify and distribute freely, keeping the authorship notice. Third-party databases keep each source's license.
