<!-- QuanticoBit.com — hecho por Rodolfo Brandão (RodolfoBrandaoOficial) · gratuito -->
# Más allá del terminal y del navegador: ventana de app y app nativa

> 🌐 [Português](../APP_NATIVO.md) · [English](../en/NATIVE_APP.md) · **Español**

| Opción | Estado | Cómo |
|---|---|---|
| CLI / TUI | listo | `qbshield scan`, `qbshield tui` |
| Panel web | listo | `qbshield ui` |
| **Ventana de aplicación** | listo | `qbshield app` — abre el panel sin barras del navegador (Chrome/Edge/Brave/Chromium en modo `--app`); el instalador de Windows crea el acceso directo en el menú Inicio |
| **App nativa empaquetada** (`.app`, `.exe` con ventana propia, Dock/bandeja) | **hoja de ruta** | véase abajo |

## Por qué la app nativa aún no viene lista
Las ventanas nativas en Go exigen bibliotecas de terceros (Wails, Fyne) y, en macOS, compilar con CGO/Xcode. QuanticoShield es deliberadamente **sin dependencias y sin CGO** (un binario estático para todos los sistemas), y las compilaciones nativas de macOS/Windows deben hacerse en esos mismos sistemas.

## Cómo hacerlo (camino recomendado: Wails)
El panel es solo HTML/JS servido por `127.0.0.1`, así que un *shell* nativo es delgado:
1. `go install github.com/wailsapp/wails/v2/cmd/wails@latest` y `wails init -n qbshield-app -t vanilla`.
2. Haz que la ventana abra `http://127.0.0.1:8765/?t=<token de web.token>` (la app inicia/usa el servicio `qbshield daemon`).
3. `wails build` en macOS (genera `.app`), en Windows (`.exe`) y en Linux.
Tauri (Rust) o Electron también sirven con la misma idea. Si quieres, ese proyecto cascarón puede convertirse en un repositorio aparte (`qbshield-app`) para mantener el núcleo sin dependencias.
