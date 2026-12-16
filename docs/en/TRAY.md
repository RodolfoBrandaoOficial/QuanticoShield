<!-- QuanticoBit.com — made by Rodolfo Brandão (RodolfoBrandaoOficial) · free of charge -->
🌐 [Português](../BANDEJA.md) · **English** · [Español](../es/TRAY.md)

# Tray quick panel

One click on the QuanticoShield icon (next to the clock) opens a small window with your **computer's health** at a glance, in the style of menu-bar panels.

![Quick panel](../img/ui-bandeja.png)

## What it shows
| Card | Content | Button |
|---|---|---|
| **Health** (title) | **Good**, **Attention** or **Critical** (shown in Portuguese as Boa / Atenção / Crítica); hover the computer name for the reason | — |
| **Disk** | free space (turns yellow under 10%) | Free up → Space lens |
| **Memory** | usage and pressure (normal / moderate / high) | Optimize → Startup |
| **Battery** | percentage and state; on a desktop it reads "plugged in" | — |
| **CPU** | load, plus temperature where the OS exposes it (Linux) | — |
| **Network** | current upload / download speed | See connections |
| **Protection** | real-time on/off switch and pending threats | — |
| **Today's recommendation** | first rule that applies: pending threat → real-time off → low disk space → scan older than 7 days → all good | action button |

The rules are fixed and explainable (no AI): every warning gives its reason.

## How to open it
- **Windows:** **left**-click the tray icon (click again, or click outside, to close). **Right**-click opens the menu. The window appears at the bottom-right corner.
- **macOS:** click the menu-bar icon (🟢 QS) to open the popover attached to it; **right-click** (or Ctrl+click) opens the menu.
- **Linux:** there is no default tray without extra libraries. Run `qbshield app --popover` (or use **Quick panel** in the launcher's right-click menu). You can bind it to a keyboard shortcut.

## Notes
- Temperature: only Linux provides it without privileges; on macOS and Windows the card shows load only.
- The buttons that open screens open the main window straight on the right page.
- The panel only talks to the local QuanticoShield (127.0.0.1) with the same token as the app; nothing leaves your machine.
