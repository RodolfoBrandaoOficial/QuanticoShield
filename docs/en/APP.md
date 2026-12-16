<!-- QuanticoBit.com — made by Rodolfo Brandão (RodolfoBrandaoOficial) · free of charge -->
# Application (window + background)

> 🌐 [Português](../APP.md) · **English** · [Español](../es/APP.md)

`qbshield app` opens QuanticoShield as an application. Underneath, protection runs **in the background** (the same process as the service) and the window is just a screen for it:

- **Closing the window stops nothing**: scans, real-time protection, the scheduler and updates keep going.
- **Reopening picks up where it left off**: if a scan is still running the screen follows it again; if it finished with threats, the result reappears.
- Opening it several times does not create several processes: the window connects to the one already running.
- `qbshield app --stop` stops the background process (and the tray icon).

## Window and tray by system

| System | Window | Status icon | Notes |
|---|---|---|---|
| **Windows** | Edge/Chrome in app mode, no toolbars | Tray (next to the clock), colour-coded | Start Menu and Desktop shortcuts. **Minimizing sends it to the tray** (it leaves the taskbar); double-click brings it back |
| **macOS** | Chrome/Edge/Brave in app mode | Menu bar: 🟢/🟡/🔴/⚪ + "QS" | `QuanticoShield.app` and `.dmg` (below). Minimizes to the Dock |
| **Linux** | Chrome/Chromium/Edge/Brave in app mode | — (no universal tray) | "QuanticoShield" entry in the applications menu. Minimizes to the taskbar. Status: `qbshield app --action status` |

### Icon colours (same rule on every system)

| Colour | State | When |
|---|---|---|
| 🟢 Green | Protected | real-time protection on and no pending threat |
| 🟡 Yellow | Attention | real-time protection off |
| 🔴 Red | Critical | pending threat from the last scan or a critical audit finding (Windows also shows a notification) |
| ⚪ Grey | Stopped | the background QuanticoShield is not responding |

`qbshield app --action status` prints the same word (`ok`, `warn`, `crit`, `off`) and is handy for scripts.

> On Windows the window is Edge/Chrome in app mode; the tray icon hides that window when you minimize it (it stays open, only hidden) and brings it back when you open it. Without Chromium it opens in the default browser. A 100% native app (transparent window) needs a window library (e.g. Wails) with CGO — see [NATIVE_APP.md](NATIVE_APP.md).
>
> In app mode the panel fills the whole window (no dark margin around it); a truly transparent window is only possible with a native window.
>
> The tray icon uses only components built into the system (PowerShell/WinForms on Windows, `osascript`/JXA on macOS); on Linux this cannot be done with Go's standard library alone.

## macOS: `QuanticoShield.app` and DMG

1. Download `QuanticoShield-<version>-macOS.dmg` from the Releases page and open it.
2. Drag **QuanticoShield** to **Applications**. It shows up in Launchpad.
3. The first time: right-click the app → **Open** → **Open** (the app is not notarized by Apple). Or:
   `xattr -dr com.apple.quarantine "/Applications/QuanticoShield.app"`
4. Optional: System Settings → Privacy & Security → *Full Disk Access* → add QuanticoShield.

The `.app` carries both Intel and Apple Silicon binaries and picks the right one. To build it yourself:

```bash
installers/make-macos-app.sh 1.6.2 path/qbshield-amd64 path/qbshield-arm64 out/
# on macOS it also creates the real .dmg (hdiutil) and signs ad-hoc
```

`build.sh` (Linux) produces `QuanticoShield.app`, `QuanticoShield-<v>-macOS-app.zip` and a compatibility `.dmg` (ISO image with Rock Ridge). The `macos-dmg` GitHub Actions job builds the native `.dmg` (UDZO) on every `v*` tag; prefer that one.

## Folders with many infected items

When a folder has **more than 3** infected items, the result shows one card per folder with: **View files**, **Open folder** (in the file manager), **Quarantine all** (encrypted, reversible) and **Delete whole folder…**.

Safeguards of "delete whole folder" (local panel only, never through the remote API):
- Before going to the trash, the infected items are kept in quarantine (so they can be restored).
- It goes to the **trash**, it is not permanently deleted.
- The client only sends the card's index; the server checks the folder against the last scan.
- It refuses system folders, the home folder, credentials (`~/.ssh`…) and shallow folders such as `/tmp`, `/var/www`, `C:\Users`.
- If the folder holds many legitimate files (e.g. a site with 40 clean files and 6 infected ones) you must **type the folder name** to confirm; in those cases "Quarantine all" is the recommended choice.

## If macOS complains about permission ("cannot be verified", "damaged")

QuanticoShield is free and has no paid Apple certificate (notarization), so macOS asks for your approval once. Do **one** of these:

1. Double-click **Autorizar QuanticoShield.command** (it ships in the DMG). It runs the commands below and opens the Full Disk Access screen.
2. Or, in Terminal:
   ```bash
   xattr -dr com.apple.quarantine "/Applications/QuanticoShield.app"
   sudo codesign --force --deep --sign - "/Applications/QuanticoShield.app"
   sudo spctl --add --label "QuanticoShield" "/Applications/QuanticoShield.app"
   ```
3. Or: right-click the app → **Open** → **Open**; or System Settings → Privacy & Security → **Open Anyway**.

macOS does not let you grant **Full Disk Access** (to see every folder) by command. Open the right screen with
`open "x-apple.systempreferences:com.apple.preference.security?Privacy_AllFiles"`, click **+** and choose QuanticoShield.

> If you also installed the **service** as administrator (`install-macos.command`), it owns port 8765 and another token. The app detects this on its own and uses a port of its own in your user account (from 8770), with no permission error.

## Windows

1. Extract `qbshield-<version>-windows-amd64.zip`.
2. Double-click **Instalar-QuanticoShield.bat** (no administrator needed): it copies to `%LOCALAPPDATA%\QuanticoShield` and creates Start Menu and Desktop shortcuts. Or open `QuanticoShield.exe` directly, without installing.
3. SmartScreen ("Windows protected your PC"): *More info* → *Run anyway*, or `Get-ChildItem . | Unblock-File` in PowerShell.

`QuanticoShield.exe` is the application (no console window; with no arguments it opens the app). `qbshield.exe` is the full command line. Uninstall: `Desinstalar-QuanticoShield.bat`.

## Linux

```bash
tar xzf QuanticoShield-<version>-linux-amd64-app.tar.gz && cd QuanticoShield-*/
./install-app.sh            # installs for your user, no sudo
./install-app.sh --remover  # uninstalls
```

Creates the **QuanticoShield** entry in the applications menu (with an icon). For all users plus the service: `sudo ./install-linux.sh` or the `.deb` (which also creates the `quanticoshield` command). No AppImage is built (it would require downloading an external *runtime*, which the project avoids to stay dependency-free).

## Open at startup

```bash
qbshield app --autostart on    # macOS: LaunchAgent · Linux: ~/.config/autostart · Windows: per-user Run key
qbshield app --autostart off
qbshield app --background      # only ensures the background process and icon, without opening the window
```

## Sounds and alerts

The app synthesizes its sounds in the browser itself (Web Audio, no files): start, scan steps, done, cleanup, warning and intrusion alert. The 🔔 button at the top toggles them (the choice is saved). When the Guardian or a scan records something critical, the app shows a notice and plays the alert, even from another page. In the terminal the terminal bell warns you (key `s` mutes it).
