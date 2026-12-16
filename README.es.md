<p align="center"><img src="docs/img/banner.png" alt="QuanticoShield — por QuanticoBit" width="100%"></p>

<p align="center">🌐 <a href="README.pt.md">Português</a> · <a href="README.md">English</a> · <b>Español</b></p>

<p align="center">
  <b>Antivirus, auditor de servidores y monitor de SSH / reverse shell en Go puro.</b><br>
  CLI · TUI · panel web y ventana de app · API y SDK remotos · Docker · Linux, Windows, macOS y BSD<br>
  <i>Gratuito · hecho por Rodolfo Brandão — <a href="https://quanticobit.com">QuanticoBit.com</a></i>
</p>

<p align="center">
  <a href="https://github.com/RodolfoBrandaoOficial/QuanticoShield/actions"><img alt="CI" src="https://img.shields.io/badge/CI-GitHub%20Actions-2b1d6e"></a>
  <img alt="Go" src="https://img.shields.io/badge/Go-1.22%2B-00ADD8">
  <img alt="Dependencias" src="https://img.shields.io/badge/dependencias-cero-4be28b">
  <img alt="Plataformas" src="https://img.shields.io/badge/plataformas-linux%20%7C%20windows%20%7C%20macos%20%7C%20bsd-5a4a99">
  <img alt="Idiomas" src="https://img.shields.io/badge/docs-PT%20%7C%20EN%20%7C%20ES-green">
</p>

> Por [**QuanticoBit**](https://www.quanticobit.com) · [rodolfobrandao.com.br](https://rodolfobrandao.com.br)

---

> **Sobre este proyecto.** Concebido, dirigido y publicado por **Rodolfo Brandão ([@RodolfoBrandaoOficial](https://github.com/RodolfoBrandaoOficial) · QuanticoBit)**. El código se desarrolló con **asistencia de IA (Claude, de Anthropic)** bajo su dirección, con **pruebas automatizadas y revisión de seguridad** (véase [SECURITY.md](SECURITY.md)). Se ofrece **gratuitamente**. Cada archivo de código lleva la firma de QuanticoBit.com.
>
> ℹ️ La interfaz de la app está en portugués de Brasil; la documentación está disponible en portugués, inglés y español.

## Índice
[Por qué existe](#por-qué-existe) · [Capturas](#capturas-de-pantalla) · [Instalar](#instalar-con-servicio-tiempo-real-y-actualización-automática) · [Inicio rápido](#inicio-rápido) · [Funciones](#funciones) · [Qué detecta](#qué-detecta) · [Bases de virus](#bases-de-virus-y-licencias) · [Gestión remota, SDK y Docker](#gestión-remota-sdk-y-docker) · [Seguridad](#seguridad-del-propio-quanticoshield) · [Compilar](#compilar) · [Limitaciones](#limitaciones-léelas) · [Contribuir](#contribuir) · [Apoya el proyecto](#apoya-el-proyecto-pix)

Sitio: **[shield.quanticobit.com](https://shield.quanticobit.com)** · código del sitio en [`site/`](site/)

📚 **Documentación en español:** [Instalación](docs/es/INSTALL.md) · [App](docs/es/APP.md) · [Windows](docs/es/WINDOWS.md) · [Guardián de intrusos](docs/es/GUARDIAN.md) · [Actualizaciones](docs/es/UPDATES.md) · [Publicar](docs/es/PUBLISHING.md) · [Herramientas](docs/es/TOOLS.md) · [2FA](docs/es/TWO_FACTOR.md) · [SSH y reverse shell](docs/es/SSH_REVERSE_SHELL.md) · [Informe](docs/es/REPORT.md) · [Docker](docs/es/DOCKER.md) · [API](docs/es/API.md) · [App nativa](docs/es/NATIVE_APP.md) · [Donar](docs/es/DONATE.md)

## Por qué existe
Los servidores de alojamiento (Apache/Nginx + PHP, aaPanel, cPanel…) se infectan con webshells, mineros y túneles SSH inversos que los antivirus de escritorio no ven. QuanticoShield reúne, **en una sola herramienta**, el análisis de archivos (ClamAV + YARA + heurísticas) y la auditoría del sistema (conexiones, procesos, SSH, persistencia), con una interfaz amigable y todo en **un binario estático sin dependencias**.

## Aplicación
`qbshield app` (o el acceso directo/Launchpad) abre la ventana de la app; la protección sigue en segundo plano al cerrarla y, al reabrir, todo continúa donde quedó. Paquetes de app para **macOS** (`.dmg` → Aplicaciones), **Windows** (`QuanticoShield.exe` + instalador sin administrador) y **Linux** (`install-app.sh`, sin sudo). Sonidos, animación 3D en el análisis y **Guardián de intrusos** en tiempo real. Un icono de bandeja con color de estado (verde/amarillo/rojo/gris) muestra el estado de la protección, y en Windows minimizar manda la ventana a la bandeja. Detalles en [docs/es/APP.md](docs/es/APP.md) y [docs/es/GUARDIAN.md](docs/es/GUARDIAN.md).

## Capturas de pantalla
Panel con ventana redondeada, botón de acción redondo fijo en la base, ilustraciones animadas y la **Lupa de espacio en burbujas**. (El texto de la interfaz está en portugués.)

<p align="center">
  <img src="docs/img/ui-bandeja.png" width="36%" alt="Panel rápido de la bandeja">
</p>

<p align="center">
  <img src="docs/img/ui-desempenho.png" width="32%" alt="Resumen de rendimiento">
  <img src="docs/img/ui-memoria.png" width="32%" alt="Limpieza de memoria">
  <img src="docs/img/ui-personalizar.png" width="32%" alt="Personalizar">
</p>

<p align="center">
  <img src="docs/img/ui-pastas-contaminadas.png" width="98%" alt="Carpetas con varios elementos infectados">
</p>
<p align="center">
  <img src="docs/img/ui-analise-ao-vivo.png" width="49%" alt="Análisis inteligente en vivo con globo 3D">
  <img src="docs/img/ui-analise.png" width="49%" alt="Resultado del análisis inteligente">
  <img src="docs/img/ui-analise-alerta.png" width="49%" alt="Alerta de amenazas">
</p>
<p align="center">
  <img src="docs/img/ui-varredura.png" width="49%" alt="Análisis de malware">
  <img src="docs/img/ui-auditoria.png" width="49%" alt="Auditoría del sistema">
</p>
<p align="center">
  <img src="docs/img/ui-rede.png" width="49%" alt="Red y conexiones">
  <img src="docs/img/ui-quarentena.png" width="49%" alt="Cuarentena cifrada">
</p>
<p align="center">
  <img src="docs/img/ui-assistente.png" width="49%" alt="Asistente: salud del sistema">
  <img src="docs/img/ui-limpeza.png" width="49%" alt="Limpieza del sistema">
</p>
<p align="center">
  <img src="docs/img/ui-lupa.png" width="49%" alt="Lupa de espacio">
  <img src="docs/img/ui-fundo-bau.png" width="49%" alt="Fondo del baúl">
</p>
<p align="center">
  <img src="docs/img/ui-desinstalador.png" width="49%" alt="Desinstalador">
  <img src="docs/img/ui-atualizador.png" width="49%" alt="Actualizador">
</p>
<p align="center">
  <img src="docs/img/ui-extensoes.png" width="49%" alt="Extensiones del navegador">
  <img src="docs/img/ui-otimizacao.png" width="49%" alt="Optimización (inicio)">
</p>
<p align="center">
  <img src="docs/img/ui-privacidade.png" width="49%" alt="Privacidad">
  <img src="docs/img/ui-triturador.png" width="49%" alt="Trituradora de archivos">
</p>
<p align="center">
  <img src="docs/img/ui-configuracoes.png" width="49%" alt="Configuración y 2FA">
  <img src="docs/img/ui-2fa-login.png" width="49%" alt="Inicio de sesión con dos factores">
</p>
<p align="center"><img src="docs/img/ui-guardiao.png" width="70%" alt="Guardián de intrusos: alertas en tiempo real"></p>
<p align="center"><img src="docs/img/tui.png" width="48%" alt="Terminal (TUI)"> <img src="docs/img/tui-analise.png" width="48%" alt="Análisis inteligente en el terminal"></p>

## Instalar (con servicio, tiempo real y actualización automática)
| Sistema | Cómo |
|---|---|
| **Windows** | extrae el `.zip` → clic derecho en `instalar-windows.bat` → *Ejecutar*. (Para generar un `Setup.exe` usa `installers/qbshield.iss` en Inno Setup.) Instala en `Program Files\QBShield`, crea un acceso directo en el menú Inicio y registra el servicio. |
| **macOS (app)** | abre el `.dmg`, arrastra a Aplicaciones y haz doble clic en *Autorizar QuanticoShield.command* (o sigue los pasos de [docs/es/APP.md](docs/es/APP.md)). |
| **macOS (servicio)** | extrae el `.tar.gz` → doble clic en `install-macos.command` (pide la contraseña de administrador). |
| **Windows (app, sin admin)** | extrae `...-windows-amd64.zip` (o `-arm64` para PC ARM, `-386` para 32 bits) → `Instalar-QuanticoShield.bat`. Antivirus predeterminado de Windows: véase [docs/es/WINDOWS.md](docs/es/WINDOWS.md). |
| **Linux (app, sin sudo)** | extrae `QuanticoShield-<v>-linux-<arq>-app.tar.gz` → `./install-app.sh`. |
| **Linux** | `sudo ./install-linux.sh`, o `sudo dpkg -i qbshield_*_amd64.deb` (Debian/Ubuntu). |
| **Docker** | `docker compose up -d` — véase [docs/es/DOCKER.md](docs/es/DOCKER.md). |

El servicio mantiene el **tiempo real** activado, actualiza las **bases cada 6 h** y **el propio programa cada 24 h** (desde los Releases de GitHub, con SHA-256 verificado y firma Ed25519 opcional — [docs/es/UPDATES.md](docs/es/UPDATES.md)).

## Inicio rápido
```bash
# 1. descargar las bases de virus (YARA, IP maliciosas + ClamAV con el freshclam oficial)
qbshield update --freshclam      # (instala antes: brew install clamav / apt install clamav-freshclam)

# 2. análisis
qbshield scan --quick                     # carpetas de riesgo
qbshield scan --full                      # disco completo
qbshield scan /www/wwwroot --quarantine   # aísla el malware confirmado

# 3. sistema: conexiones, reverse shell, SSH, procesos, persistencia
sudo qbshield audit

# 4. interfaces
qbshield tui          # terminal
qbshield ui           # panel web en http://127.0.0.1:8765 (enlace con token impreso en el terminal)

# 5. como servicio (tiempo real + programador + panel)
sudo qbshield service install
```
Instalación detallada: [docs/es/INSTALL.md](docs/es/INSTALL.md). Códigos de salida: `0` limpio · `1` sospechoso/aviso · `2` infectado/crítico · `3` error.

## Funciones
| | |
|---|---|
| **4 modos de uso** | CLI para scripts/cron, TUI en el terminal, panel web local y **ventana de app** (`qbshield app`) |
| **Asistente (sin IA)** | nota de salud 0–100, recomendaciones priorizadas, comparación con el análisis anterior y previsión de cuándo se llena el disco — reglas y estadística locales, nada sale de la máquina |
| **Herramientas de mantenimiento** | basura del sistema, adjuntos de Mail, papelera, **lupa de espacio**, **fondo del baúl**, **desinstalador** (con restos en macOS), actualizador, extensiones del navegador, optimización de inicio, privacidad, **trituradora** y mantenimiento — [docs/es/TOOLS.md](docs/es/TOOLS.md) |
| **2FA (TOTP)** | Google/Microsoft Authenticator, Authy, 1Password…; códigos de recuperación; restablecimiento desde el terminal — [docs/es/TWO_FACTOR.md](docs/es/TWO_FACTOR.md) |
| **Temas, orden e informe** | selector de colores 🎨 (verde, azul, morado…), listas ordenables por tamaño/nombre/fecha, pantalla *Acerca de* e **informe `.log`** de lo localizado (`qbshield report`) — [docs/es/REPORT.md](docs/es/REPORT.md) |
| **Rendimiento y salud** | memoria (limpieza normal y forzada), procesos, salud/ciclos de la batería, errores del sistema, tiempo encendido y pantalla Personalizar (menú, tarjetas de la bandeja, límites de alerta) — ver [docs/es/RENDIMIENTO.md](docs/es/RENDIMIENTO.md) |
| **Icono de estado en la bandeja** | verde = protegido · amarillo = atención · rojo = amenaza pendiente · gris = detenido; en Windows, minimizar manda la app a la bandeja |
| **Guardián de intrusos** | alerta en tiempo real de puerto nuevo abierto, clave SSH/usuario nuevo, reverse shell, fuerza bruta SSH, cambios en archivos críticos y persistencia — [docs/es/GUARDIAN.md](docs/es/GUARDIAN.md) |
| **Análisis en vivo + sonidos** | análisis relámpago, qué se está verificando ahora, globo 3D y sonidos para cada acción (activables) |
| **Instaladores + autoactualización** | Windows, macOS y Linux (`.deb`); tiempo real y actualizaciones activados por defecto |
| **Motor de firmas** | ClamAV (`.cvd/.cld/.hdb/.hsb/.ndb`), YARA (subconjunto) y hashes de MalwareBazaar |
| **Auditoría de servidores** | red, procesos, **SSH/SSH inverso**, cron/systemd/launchd/registro, SUID, `hosts` |
| **Cuarentena segura** | AES-256-GCM, sin permiso de ejecución, restauración controlada |
| **API + SDK** | REST sobre HTTPS (TLS 1.3 + token); SDK de Go y Python; OpenAPI |
| **Docker** | imagen `scratch` no root, compose, GitHub Actions (binarios + GHCR) |
| **Cero dependencias** | solo la biblioteca estándar de Go; sin CGO; binario estático |
| **Multiplataforma** | linux (amd64/arm64/arm/386/riscv64), windows (amd64/386/arm64), macOS (amd64/arm64), freebsd, openbsd |

<p align="center"><img src="docs/img/arquitetura.png" width="85%" alt="Arquitectura"></p>

## Qué detecta
**Archivos** (nunca ejecuta nada de lo que analiza)
- Hashes MD5/SHA1/SHA256 y patrones de cuerpo de **ClamAV** (`.cvd`/`.cld`, con verificación del MD5 de la cabecera).
- **YARA** (subconjunto: cadenas texto/hex/regex, `nocase/wide/fullword`, `and/or/not`, `N of them`, `at/in`, `filesize`, `uintN`) con ~25 reglas internas — webshells PHP/JSP/ASP, mineros, reverse shells (bash/python/perl/PowerShell), descargadores, cargadores — más las reglas de la comunidad que descarga `update`.
- Heurísticas: PHP oculto bajo otra extensión, nombres típicos de webshell, PHP en carpetas de subida/medios/copias de seguridad, PE empaquetado, ELF en `/tmp`, `.htaccess` con auto-prepend.
- Dentro de **zip, gz y tar** (2 niveles, límites anti-bomba) y lista de permitidos para falsos positivos.

**Sistema** (`net`, `proc`, `ssh`, `persist`, `audit`)
- **Red**: conexiones por proceso/usuario; shell/`nc`/`socat` conectando hacia afuera (reverse shell); usuario web con conexión saliente; puertos de minería; IP en listas de reputación; muchos accesos desde una misma IP (Cloudflare no cuenta como flood); bases de datos/Docker/Redis expuestos.
- **SSH / SSH inverso**: túneles `ssh -R`/`autossh` activos, `sshd_config` (root, contraseña, contraseña vacía, GatewayPorts, TcpForwarding), `authorized_keys` laxas/recientes/con `command=` sospechoso, fuerza bruta e inicios de sesión desde IP maliciosas. Véase [docs/es/SSH_REVERSE_SHELL.md](docs/es/SSH_REVERSE_SHELL.md).
- **Procesos**: ejecutable en `/tmp`, binario borrado, mineros, líneas de comando de reverse shell, usuario web con shell, navegador headless como root, CPU alta.
- **Persistencia**: cron, systemd, `rc.local`/profile, `ld.so.preload`, UID 0 extra, sudo sin contraseña para el usuario web, SUID en carpetas de datos; macOS LaunchAgents/Daemons; Windows Run/RunOnce, tareas programadas, Inicio; `hosts` bloqueando antivirus.

## Bases de virus y licencias
`qbshield sources` genera `sources.json` (editable). Por defecto:

| Fuente | Contenido | Licencia |
|---|---|---|
| ClamAV `main.cvd`, `daily.cvd` | hashes y patrones | GPL-2.0 |
| abuse.ch Feodo Tracker | IP de botnets | CC0 |
| abuse.ch MalwareBazaar | hashes SHA256 | CC0 — **clave gratuita** en `ABUSECH_AUTH_KEY` |
| abuse.ch SSLBL, ipsum, Binary Defense, blocklist.de, GreenSnow | listas de IPs maliciosas | feeds abiertos (GitHub raw / CDN) |
| Neo23x0 signature-base IOCs | hashes SHA256/MD5 | DRL 1.1 |
| elastic/protections-artifacts | YARA | Elastic License 2.0 (uso local) |

ClamAV se descarga automáticamente con el `freshclam` oficial cuando está instalado (su red rechaza a otros clientes con HTTP 403). La clave gratuita de abuse.ch se guarda una vez con `qbshield update --set-key TU_CLAVE` (pídela en <https://auth.abuse.ch>). Las fuentes se editan en `sources.json` (`qbshield sources`); quien ya tiene un `sources.json` conserva su lista, así que bórralo para recibir los nuevos valores.
| Emerging Threats, CINS | IP comprometidas | según cada sitio |
| Neo23x0 signature-base | YARA | Detection Rule License 1.1 |
| ReversingLabs, bartblaze | YARA | MIT |
| Yara-Rules/rules | YARA | GPL-2.0 |

**Ninguna base viene incrustada** (solo las reglas propias): `update` descarga directo de las fuentes oficiales por HTTPS. La CDN de ClamAV solo atiende a `freshclam` (HTTP 403 para otros clientes), así que usa `qbshield update --freshclam`. Sin internet: `qbshield update --import archivo.cvd`. Revisa las licencias antes de redistribuir las bases. Los datos están en `/var/lib/qbshield` (root) o `~/.config/qbshield` / `%AppData%\qbshield`; cámbialo con `QBSHIELD_HOME`.

## Gestión remota, SDK y Docker
**Acceso remoto** (desactivado por defecto):
```bash
qbshield daemon --remote 0.0.0.0:8766   # panel + API por HTTPS (TLS 1.3) con token propio
qbshield token                          # token de la API  (token new = rotar)
qbshield cert                           # huella SHA-256 del certificado
```
Bloqueo tras intentos inválidos, filtro de IP (`remote_allow_cidrs`) y token separado del panel local. Detalles: [docs/es/API.md](docs/es/API.md) · [docs/openapi.yaml](docs/openapi.yaml).

**SDK de Go**
```go
c, _ := client.New("https://servidor:8766", token, client.WithFingerprint(fp))
id, _ := c.StartScan(ctx, "quick", nil)
snap, _ := c.WaitScan(ctx, id, 2*time.Second)
```
**SDK de Python**
```python
from qbshield import QBShield
qb = QBShield("https://servidor:8766", token, fingerprint=fp)
for f in qb.audit(): print(f["sev"], f["title"])
```
**Docker**
```bash
docker compose up -d
docker compose exec qbshield /qbshield token
```
Véase [docs/es/DOCKER.md](docs/es/DOCKER.md). **GitHub Actions**: CI en Linux/macOS/Windows y release con binarios + imagen en GHCR al crear una etiqueta `v*`.

## Seguridad del propio QuanticoShield
- Panel local **solo en 127.0.0.1**; el acceso remoto es un listener aparte, opcional, solo HTTPS. Token de 256 bits (archivo `0600`), cookie `HttpOnly/SameSite=Strict`, comprobación de `Host` (anti DNS-rebinding) y de `Origin` (anti-CSRF), CSP estricta sin scripts/estilos en línea.
- El cliente nunca envía rutas para aislar/restaurar — solo IDs validados o el índice de una detección.
- **Cuarentena cifrada** (AES-256-GCM), restauración sin sobrescribir y con detección de manipulación. **Nada se borra automáticamente.**
- Actualizador: solo HTTPS (TLS ≥ 1.2), sin redirigir a HTTP, límites de tamaño, validación (MD5 del CVD, reglas YARA, HTML rechazado), escritura atómica confinada a `sigs/`.
- **2FA opcional** en el panel (TOTP, anti-replay, bloqueo por intentos); **las acciones destructivas de las herramientas solo en el panel local** — la API remota es de solo lectura para ellas; borrar/mover usa índices del último análisis, nunca rutas del cliente; los archivos personales van a la **papelera**.
- Autoactualización: HTTPS solo a hosts de GitHub, SHA-256 obligatorio, firma Ed25519 opcional, sin downgrade.
- Servicio Linux con `NoNewPrivileges`, `ProtectSystem`, `ProtectHome=read-only`.
- Cero dependencias de terceros. Política de divulgación: [SECURITY.md](SECURITY.md).

## Compilar
```bash
make test        # go vet + pruebas
make build       # binario local
./build.sh       # todos los sistemas en dist/ (tar.gz/zip + SHA256SUMS)
```
Requiere Go 1.22+.

## Limitaciones (léelas)
- **Trituradora**: en SSD, APFS, Btrfs y discos con copia en escritura, sobrescribir no garantiza borrar físicamente; usa cifrado de disco.
- **Desinstalador**: eliminación completa (con restos) en macOS y apt/snap/flatpak en Linux; en Windows muestra el comando oficial del desinstalador.
- **Ventana de app**: usa Chrome/Edge/Brave/Chromium en modo aplicación; no es una app nativa empaquetada (véase [docs/es/NATIVE_APP.md](docs/es/NATIVE_APP.md)).
- **No sustituye** a un antivirus comercial con controlador de kernel: el tiempo real es un análisis periódico de las carpetas configuradas, no intercepta la apertura del archivo.
- ClamAV: se admiten hash (`.hdb/.hsb`) y cuerpo con comodines (`??`, `*`, `{n}`, `{n-m}`); **no** se admiten `.mdb/.msb`, alternancias/nibbles, `.ldb` ni `.cdb`. La firma digital (DSA) del CVD no se verifica, solo el MD5 de la cabecera.
- YARA: subconjunto; las reglas con `import`, `for`, `xor`/`base64` y módulos se cuentan y se ignoran.
- Sin descomprimir rar/7z/dmg; sin análisis dinámico/sandbox.
- Windows/macOS/BSD: los binarios se compilan pero las pruebas de ejecución son sobre todo en Linux; red/procesos usan `netstat`/`tasklist`/`lsof`/`ps`. El servicio en Windows es una tarea programada.
- Úsalo junto con actualizaciones, firewall, copias de seguridad y mínimo privilegio.

## Contribuir
Véase [CONTRIBUTING.md](CONTRIBUTING.md). Los reportes de falsos positivos (con el hash, nunca el archivo malicioso) ayudan mucho.

## Apoya el proyecto (Pix)
QuanticoShield lo hace un desarrollador independiente. Si te ayudó, considera donar por **Pix** (el sistema de pagos instantáneos de Brasil; requiere una cuenta bancaria brasileña) — cualquier monto es bienvenido:

<p align="center"><img src="docs/img/pix-qr.png" width="260" alt="Código QR Pix"></p>

- **Clave Pix (e-mail):** `rodolfogustavobrandao@outlook.com`
- **Pix copia y pega:**
```
00020126800014BR.GOV.BCB.PIX0133rodolfogustavobrandao@outlook.com0221Doacao QuanticoShield5204000053039865802BR5923RODOLFO GUSTAVO BRANDAO6009SAO PAULO622605224QaVO27lHzckJqSXBzmixf63041A5C
```
Más detalles en [docs/es/DONATE.md](docs/es/DONATE.md). ¡Gracias! 💜

## Licencia
Código de QuanticoShield © [QuanticoBit](https://www.quanticobit.com) — Rodolfo Brandão. Gratuito, bajo la **licencia MIT** (véase [`LICENSE`](LICENSE)): úsalo, cópialo, modifícalo y distribúyelo libremente, manteniendo el aviso de autoría. Las bases de terceros conservan la licencia de cada fuente.
