<!-- QuanticoBit.com — hecho por Rodolfo Brandão (RodolfoBrandaoOficial) · gratuito -->
# Guardián de intrusos

> 🌐 [Português](../GUARDIAO.md) · [English](../en/GUARDIAN.md) · **Español**

Funciona junto con la **protección en tiempo real** (actívala en *Tiempo real* o con la tecla `4` en el terminal). Cada 20 s compara el estado del sistema con el anterior y avisa **solo de lo que cambió**. Es **de solo lectura**: nunca bloquea ni borra nada por sí solo; sugiere el comando (p. ej., `sudo ufw deny from IP`) y tú decides.

| Monitor | Qué vigila | Nivel |
|---|---|---|
| Procesos sospechosos | mineros, reverse shells (`bash -i >&`, `nc -e`, descarga-y-ejecuta), ejecución desde `/tmp`, usuario web con shell | CRIT/WARN |
| Conexiones y puertos | IP de listas de abuso, exceso de conexiones, puertos inusuales | CRIT/WARN |
| Puertos nuevos abiertos | cualquier puerto que empezó a escuchar después del inicio | CRIT si está expuesto (0.0.0.0), WARN si es local |
| Archivos críticos | `authorized_keys`, sudoers, `ld.so.preload`, passwd, hosts, sshd_config, LaunchAgents/Daemons, rc.local, carpeta Inicio (SHA-256) | CRIT |
| Usuarios nuevos | cuenta creada o con UID 0 | CRIT |
| Fuerza bruta e inicios de sesión SSH | ≥ 8 fallos por IP en 10 min; inicios nuevos (WARN si es root) — Linux (`auth.log`/`secure`) | CRIT/WARN |
| Persistencia | cron, systemd, launchd, elementos de inicio | WARN |

- Las alertas aparecen en **Tiempo real → Alertas en vivo**, como aviso con sonido en cualquier página de la app, en el terminal (tecla `g`) y en `GET /api/guard`.
- La misma alerta no se repite durante 6 h.
- La primera pasada solo crea la línea base (no alerta por lo que ya existía).

Límites: validado en Linux. En macOS/Windows los mismos monitores compilan y funcionan, pero la lectura de inicios de sesión SSH y de usuarios depende de archivos de Linux; allí la cobertura es de procesos, red, puertos, persistencia y archivos críticos del sistema.
