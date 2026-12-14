<!-- QuanticoBit.com — made by Rodolfo Brandão (RodolfoBrandaoOficial) · free of charge -->
# Beyond the terminal and the browser: app window and native app

> 🌐 [Português](../APP_NATIVO.md) · **English** · [Español](../es/NATIVE_APP.md)

| Option | Status | How |
|---|---|---|
| CLI / TUI | ready | `qbshield scan`, `qbshield tui` |
| Web panel | ready | `qbshield ui` |
| **Application window** | ready | `qbshield app` — opens the panel without browser bars (Chrome/Edge/Brave/Chromium in `--app` mode); the Windows installer creates the Start Menu shortcut |
| **Packaged native app** (`.app`, `.exe` with its own window, Dock/tray) | **roadmap** | see below |

## Why the native app does not ship yet
Native windows in Go need third-party libraries (Wails, Fyne) and, on macOS, building with CGO/Xcode. QuanticoShield is deliberately **dependency-free and CGO-free** (one static binary for every system), and native macOS/Windows builds must be done on those systems themselves.

## How to do it (recommended path: Wails)
The panel is just HTML/JS served on `127.0.0.1`, so a native *shell* is thin:
1. `go install github.com/wailsapp/wails/v2/cmd/wails@latest` and `wails init -n qbshield-app -t vanilla`.
2. Make the window open `http://127.0.0.1:8765/?t=<token from web.token>` (the app starts/uses the `qbshield daemon` service).
3. `wails build` on macOS (produces `.app`), Windows (`.exe`) and Linux.
Tauri (Rust) or Electron work with the same idea. If you like, that shell project can become a separate repository (`qbshield-app`) to keep the core dependency-free.
