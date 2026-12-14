<!-- QuanticoBit.com — made by Rodolfo Brandão (RodolfoBrandaoOficial) · free of charge -->
# Maintenance tools

> 🌐 [Português](../FERRAMENTAS.md) · **English** · [Español](../es/TOOLS.md)

Available in the panel (side menu) and in the CLI: `qbshield tools <tool>`.

| Tool | What it does | Safety |
|---|---|---|
| **System / Mail / Trash** (`tools junk`) | measures and cleans caches, rotated logs, old temporary files, Mail attachments (macOS), the trash | only fixed per-system folders (allow-list), never follows symlinks, only the user's own files in `/tmp` |
| **Space lens** (`tools space [FOLDER]`) | size of each folder/file, browsing folders | read-only |
| **Chest bottom** (`tools large --mb 100 --days 90`) | large, old files | what you pick goes to the **trash** (recoverable) |
| **Uninstaller** (`tools apps`) | lists apps; macOS: moves the `.app` + leftovers from `~/Library` to the trash; Linux: apt/snap/flatpak | `com.apple.*` apps protected; apt only removes if a **simulation** (`apt-get -s`) shows exactly 1 package; names validated by regex |
| **Updater** (`tools updates`) | lists what is out of date (brew, softwareupdate, apt, snap, flatpak, winget) and the command | query only; never installs on its own |
| **Extensions** (`tools extensions`) | reads Chrome/Edge/Brave/Chromium/Firefox extensions and flags broad permissions | read-only |
| **Optimization** (`tools startup`) | items that start with the system; disables/enables the user's own | reversible (file renamed to `.qbdisabled`) |
| **Privacy** (`tools privacy`) | browser cache, cookies and history | refuses if the browser is open |
| **Shredder** (`tools shred FILE`) | overwrites with random data and removes | refuses system folders, `~/.ssh`, links; warns about SSD/APFS |
| **Maintenance** (`tools maint [ID]`) | DNS, Spotlight, periodic, journal, apt clean, fstrim, sfc… | **fixed** list of commands; the client only chooses the ID |

## Safety rules
1. Destructive actions **only in the local panel/CLI**. Through the remote API (HTTPS+token) those routes answer `403`; the read ones work.
2. The panel never sends paths to delete: it sends **indexes/IDs** from the last analysis (the server keeps the list).
3. Personal files → **trash**. Only known caches/temporary files are deleted for good.
4. Never touched: the whole home folder, system directories, `~/.ssh`, `~/.gnupg`, Keychains, QuanticoShield's own data.

## Assistant (no AI)
The **Assistant** page scores health (0–100) with weighted rules (threats, critical findings, real time, outdated databases, 2FA, risky extensions, disk, junk, startup items), orders recommendations by priority, compares with the previous analysis and predicts when the disk will fill up by linear regression over the history (`insights.json`). **It uses no AI and nothing leaves your machine.**
