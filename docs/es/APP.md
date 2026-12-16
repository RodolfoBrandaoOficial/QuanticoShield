<!-- QuanticoBit.com — hecho por Rodolfo Brandão (RodolfoBrandaoOficial) · gratuito -->
# Aplicación (ventana + segundo plano)

> 🌐 [Português](../APP.md) · [English](../en/APP.md) · **Español**

`qbshield app` abre QuanticoShield como una aplicación. Por debajo, la protección se ejecuta **en segundo plano** (el mismo proceso del servicio) y la ventana es solo una pantalla de él:

- **Cerrar la ventana no detiene nada**: los análisis, la protección en tiempo real, el programador y las actualizaciones continúan.
- **Volver a abrir continúa donde quedó**: si un análisis sigue en curso, la pantalla vuelve a seguirlo; si terminó con amenazas, el resultado reaparece.
- Abrirla varias veces no crea varios procesos: la ventana se conecta al que ya está en ejecución.
- `qbshield app --stop` detiene el segundo plano (y el icono de la bandeja).

## Ventana y bandeja por sistema

| Sistema | Ventana | Icono de estado | Observaciones |
|---|---|---|---|
| **Windows** | Edge/Chrome en modo app, sin barras | Bandeja (junto al reloj), con color de estado | Acceso directo en el menú Inicio y el Escritorio. **Minimizar la manda a la bandeja** (sale de la barra de tareas); doble clic la trae de vuelta |
| **macOS** | Chrome/Edge/Brave en modo app | Barra de menús: 🟢/🟡/🔴/⚪ + "QS" | `QuanticoShield.app` y `.dmg` (abajo). Se minimiza al Dock |
| **Linux** | Chrome/Chromium/Edge/Brave en modo app | — (sin bandeja universal) | Entrada "QuanticoShield" en el menú de aplicaciones. Se minimiza a la barra de tareas. Estado: `qbshield app --action status` |

### Colores del icono (misma regla en todos los sistemas)

| Color | Estado | Cuándo |
|---|---|---|
| 🟢 Verde | Protegido | protección en tiempo real activada y ninguna amenaza pendiente |
| 🟡 Amarillo | Atención | protección en tiempo real desactivada |
| 🔴 Rojo | Crítico | amenaza pendiente del último análisis o hallazgo crítico en la auditoría (Windows también avisa con una notificación) |
| ⚪ Gris | Detenido | el QuanticoShield en segundo plano no responde |

`qbshield app --action status` imprime la misma palabra (`ok`, `warn`, `crit`, `off`) y sirve para scripts.

> En Windows, la ventana es la de Edge/Chrome en modo app; el icono de la bandeja oculta esa ventana cuando la minimizas (sigue abierta, solo oculta) y la trae de vuelta al abrir. Sin Chromium, se abre en el navegador predeterminado. Una aplicación 100 % nativa (ventana transparente) exige una biblioteca de ventanas (p. ej., Wails) con CGO — véase [NATIVE_APP.md](NATIVE_APP.md).
>
> En modo app el panel ocupa toda la ventana (sin margen oscuro alrededor); una ventana realmente transparente solo es posible con una ventana nativa.
>
> El icono de bandeja usa solo componentes del propio sistema (PowerShell/WinForms en Windows, `osascript`/JXA en macOS); en Linux no hay forma de hacerlo solo con la biblioteca estándar de Go.

## macOS: `QuanticoShield.app` y DMG

1. Descarga `QuanticoShield-<versión>-macOS.dmg` de la página de Releases y ábrelo.
2. Arrastra **QuanticoShield** a **Aplicaciones**. Aparece en el Launchpad.
3. La primera vez: clic derecho en la app → **Abrir** → **Abrir** (la app no está notarizada por Apple). O bien:
   `xattr -dr com.apple.quarantine "/Applications/QuanticoShield.app"`
4. Opcional: Ajustes del Sistema → Privacidad y seguridad → *Acceso total al disco* → añade QuanticoShield.

La `.app` incluye los binarios Intel y Apple Silicon y elige el correcto. Para generarla tú mismo:

```bash
installers/make-macos-app.sh 1.6.2 ruta/qbshield-amd64 ruta/qbshield-arm64 salida/
# en macOS también crea el .dmg real (hdiutil) y firma de forma ad-hoc
```

`build.sh` (Linux) genera `QuanticoShield.app`, `QuanticoShield-<v>-macOS-app.zip` y un `.dmg` de compatibilidad (imagen ISO con Rock Ridge). El job `macos-dmg` de GitHub Actions genera el `.dmg` nativo (UDZO) en cada etiqueta `v*`; prefiere ese.

## Carpetas con muchos elementos infectados

Cuando una carpeta tiene **más de 3** elementos infectados, el resultado muestra una tarjeta por carpeta con: **Ver archivos**, **Abrir carpeta** (en el gestor de archivos), **Aislar todos** (cuarentena cifrada, reversible) y **Eliminar la carpeta entera…**.

Protecciones de "eliminar la carpeta entera" (solo en el panel local, nunca por la API remota):
- Antes de ir a la papelera, los elementos infectados se guardan en cuarentena (se pueden restaurar).
- Va a la **papelera**, no se borra definitivamente.
- El cliente solo informa el índice de la tarjeta; el servidor comprueba la carpeta contra el último análisis.
- Rechaza carpetas del sistema, la carpeta personal, credenciales (`~/.ssh`…) y carpetas poco profundas como `/tmp`, `/var/www`, `C:\Users`.
- Si la carpeta tiene muchos archivos legítimos (p. ej., un sitio con 40 archivos limpios y 6 infectados), hay que **escribir el nombre de la carpeta** para confirmar; en esos casos lo recomendable es "Aislar todos".

## Si macOS se queja de permisos ("no se puede verificar", "dañado")

QuanticoShield es gratuito y no tiene el certificado de pago de Apple (notarización), por eso macOS pide tu autorización una vez. Haz **una** de estas opciones:

1. Haz doble clic en **Autorizar QuanticoShield.command** (viene en el DMG). Ejecuta los comandos de abajo y abre la pantalla de Acceso total al disco.
2. O, en la Terminal:
   ```bash
   xattr -dr com.apple.quarantine "/Applications/QuanticoShield.app"
   sudo codesign --force --deep --sign - "/Applications/QuanticoShield.app"
   sudo spctl --add --label "QuanticoShield" "/Applications/QuanticoShield.app"
   ```
3. O: clic derecho en la app → **Abrir** → **Abrir**; o Ajustes del Sistema → Privacidad y seguridad → **Abrir de todos modos**.

El **Acceso total al disco** (para ver todas las carpetas) macOS no permite concederlo por comando. Abre la pantalla correcta con
`open "x-apple.systempreferences:com.apple.preference.security?Privacy_AllFiles"`, pulsa **+** y elige QuanticoShield.

> Si también instalaste el **servicio** como administrador (`install-macos.command`), este se queda con el puerto 8765 y otro token. La app lo detecta sola y usa un puerto propio de tu usuario (desde 8770), sin error de permisos.

## Windows

1. Extrae `qbshield-<versión>-windows-amd64.zip`.
2. Haz doble clic en **Instalar-QuanticoShield.bat** (no requiere administrador): copia a `%LOCALAPPDATA%\QuanticoShield` y crea accesos directos en el menú Inicio y el Escritorio. O abre `QuanticoShield.exe` directamente, sin instalar.
3. SmartScreen ("Windows protegió su PC"): *Más información* → *Ejecutar de todas formas*, o `Get-ChildItem . | Unblock-File` en PowerShell.

`QuanticoShield.exe` es la aplicación (sin ventana de consola; sin argumentos abre la app). `qbshield.exe` es la línea de comandos completa. Desinstalar: `Desinstalar-QuanticoShield.bat`.

## Linux

```bash
tar xzf QuanticoShield-<versión>-linux-amd64-app.tar.gz && cd QuanticoShield-*/
./install-app.sh            # instala para tu usuario, sin sudo
./install-app.sh --remover  # desinstala
```

Crea la entrada **QuanticoShield** en el menú de aplicaciones (con icono). Para todos los usuarios y el servicio: `sudo ./install-linux.sh` o el `.deb` (que también crea el comando `quanticoshield`). No se genera AppImage (exige descargar el *runtime* externo, algo que el proyecto evita para seguir sin dependencias).

## Abrir al encender el equipo

```bash
qbshield app --autostart on    # macOS: LaunchAgent · Linux: ~/.config/autostart · Windows: clave Run del usuario
qbshield app --autostart off
qbshield app --background      # solo garantiza el segundo plano y el icono, sin abrir la ventana
```

## Sonidos y alertas

La app sintetiza los sonidos en el propio navegador (Web Audio, sin archivos): inicio, pasos del análisis, terminado, limpieza, aviso y alerta de intrusión. El botón 🔔 de arriba los activa/desactiva (la elección queda guardada). Cuando el Guardián o un análisis registra algo crítico, la app muestra un aviso y reproduce la alerta, incluso desde otra página. En el terminal avisa la campana del terminal (la tecla `s` la silencia).
