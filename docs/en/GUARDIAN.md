<!-- QuanticoBit.com — made by Rodolfo Brandão (RodolfoBrandaoOficial) · free of charge -->
# Intruder Guardian

> 🌐 [Português](../GUARDIAO.md) · **English** · [Español](../es/GUARDIAN.md)

It runs together with **real-time protection** (turn it on under *Real Time*, or key `4` in the terminal). Every 20 s it compares the system state with the previous one and reports **only what changed**. It is **read-only**: it never blocks or deletes anything on its own; it suggests the command (e.g. `sudo ufw deny from IP`) and you decide.

| Monitor | What it watches | Level |
|---|---|---|
| Suspicious processes | miners, reverse shells (`bash -i >&`, `nc -e`, download-and-run), execution from `/tmp`, web user with a shell | CRIT/WARN |
| Connections and ports | IPs from abuse lists, too many connections, unusual ports | CRIT/WARN |
| New open ports | any port that started listening after startup | CRIT if exposed (0.0.0.0), WARN if local |
| Critical files | `authorized_keys`, sudoers, `ld.so.preload`, passwd, hosts, sshd_config, LaunchAgents/Daemons, rc.local, Startup folder (SHA-256) | CRIT |
| New users | account created or with UID 0 | CRIT |
| Brute force and SSH logins | ≥ 8 failures per IP in 10 min; new logins (WARN if root) — Linux (`auth.log`/`secure`) | CRIT/WARN |
| Persistence | cron, systemd, launchd, startup items | WARN |

- Alerts show under **Real Time → Live alerts**, as a notice with sound on any page of the app, in the terminal (key `g`) and at `GET /api/guard`.
- The same alert is not repeated for 6 h.
- The first pass only builds the baseline (it does not alert on what already existed).

Limits: validated on Linux. On macOS/Windows the same monitors compile and run, but reading SSH logins and users depends on Linux files; there the coverage is processes, network, ports, persistence and critical system files.
