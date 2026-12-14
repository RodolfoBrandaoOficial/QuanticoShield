<!-- QuanticoBit.com — made by Rodolfo Brandão (RodolfoBrandaoOficial) · free of charge -->
# QuanticoShield on Windows

> 🌐 [Português](../WINDOWS.md) · **English** · [Español](../es/WINDOWS.md)

## Install
1. Extract `qbshield-<version>-windows-amd64.zip` (or `-arm64` for Snapdragon/ARM PCs, `-386` for 32-bit).
2. **Instalar-QuanticoShield.bat** (no administrator) creates shortcuts and installs into `%LOCALAPPDATA%\QuanticoShield`.
3. For the system service (all users, real time even with nobody logged in): `install-windows.ps1` as Administrator.

## System tray
The icon sits next to the clock even with the window closed or minimized. Menu: **Open**, **Quick scan now**, **Turn real-time on/off**, **Save report (.log)**, **About (QuanticoBit · Rodolfo Brandão)** and **Quit**. Double-click opens the app.

## Can QuanticoShield become the default antivirus (like Avast)?
**Today, a free independent program cannot, and this is not a code limitation.** Windows only hands over the main-antivirus role (and puts Microsoft Defender in passive mode) to products **registered with Windows Security Center**, and Microsoft restricts that registration to vendors approved in the **Microsoft Virus Initiative (MVI)**, with a protected anti-malware service and an ELAM driver signed by Microsoft, plus independent detection tests. That is why Avast, Kaspersky, ESET and others can; an ordinary app cannot.

Faking that registration or turning Defender off behind the user's back is exactly what malware does, so QuanticoShield **does not do it**. What it does:
- **Coexists with Defender**: both stay active (QuanticoShield uses no driver and does not slow the PC down).
- Shows the Windows Security status (registered antivirus products and Defender state) under **About**.

**Official path, if QuanticoBit wants to be a default antivirus in the future:** (1) apply to MVI; (2) write a protected service and an ELAM driver (needs C/C++ and an EV signature); (3) pass independent tests (AV-TEST, AV-Comparatives, SE Labs). It is a months-long project with its own costs, separate from this code.

## SmartScreen
"Windows protected your PC": *More info* → *Run anyway*, or `Get-ChildItem . | Unblock-File`. Signing the `.exe` with an (EV) code-signing certificate removes the warning.

## Tray icon (next to the clock)

QuanticoShield puts an icon in the notification area that **changes colour**: green = protected, yellow = attention (real time off), red = pending threat, grey = stopped. When you **minimize** the app window it goes to the tray and protection stays active; **double-click** the icon to open it again. From the icon's menu you can run a quick scan, turn real time on/off, save the `.log` report or quit everything. If Windows hides the icon behind the `^` arrow, drag it onto the bar. It all uses only the PowerShell that ships with Windows — nothing is installed.
