<!-- QuanticoBit.com — made by Rodolfo Brandão (RodolfoBrandaoOficial) · free of charge -->
# `.log` report (to send to whoever is helping you)

> 🌐 [Português](../RELATORIO.md) · **English** · [Español](../es/REPORT.md)

The report gathers, as plain text, **what QuanticoShield found**: machine details, the last scan (each threat with path, engine, size and SHA-256), the audit (network, processes, SSH, persistence), Guardian alerts, quarantine and the Windows Security status. **It contains no tokens, passwords or file contents.**

How to generate it:

| Where | How |
|---|---|
| App | **Settings**, **History**, **About** or the scan results screen: **⬇ Download report (.log)** button |
| Tray / menu bar | *Save report (.log) to Downloads* (opens the folder with the file) |
| Terminal | `qbshield report` (or `qbshield report -o my.log`) — runs the audit first; `--audit=false` skips it |
| API | `GET /api/report` (authenticated) — downloads the `.log` |

Review the file before sharing it: it shows folder names and user names on the machine.
