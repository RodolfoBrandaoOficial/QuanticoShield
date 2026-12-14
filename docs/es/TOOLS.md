<!-- QuanticoBit.com — hecho por Rodolfo Brandão (RodolfoBrandaoOficial) · gratuito -->
# Herramientas de mantenimiento

> 🌐 [Português](../FERRAMENTAS.md) · [English](../en/TOOLS.md) · **Español**

Disponibles en el panel (menú lateral) y en la CLI: `qbshield tools <herramienta>`.

| Herramienta | Qué hace | Seguridad |
|---|---|---|
| **Sistema / Mail / Papelera** (`tools junk`) | mide y limpia cachés, registros rotados, temporales antiguos, adjuntos de Mail (macOS), papelera | solo carpetas fijas por sistema (lista permitida), nunca sigue enlaces simbólicos, solo archivos del propio usuario en `/tmp` |
| **Lupa de espacio** (`tools space [CARPETA]`) | tamaño de cada carpeta/archivo, navegando por carpetas | solo lectura |
| **Fondo del baúl** (`tools large --mb 100 --days 90`) | archivos grandes y antiguos | lo que eliges va a la **papelera** (recuperable) |
| **Desinstalador** (`tools apps`) | lista apps; macOS: mueve la `.app` + restos de `~/Library` a la papelera; Linux: apt/snap/flatpak | apps `com.apple.*` protegidas; apt solo elimina si la **simulación** (`apt-get -s`) muestra exactamente 1 paquete; nombres validados con regex |
| **Actualizador** (`tools updates`) | lista lo desactualizado (brew, softwareupdate, apt, snap, flatpak, winget) y el comando | solo consulta; nunca instala por sí solo |
| **Extensiones** (`tools extensions`) | lee extensiones de Chrome/Edge/Brave/Chromium/Firefox y marca permisos amplios | solo lectura |
| **Optimización** (`tools startup`) | elementos que arrancan con el sistema; desactiva/activa los del usuario | reversible (archivo renombrado a `.qbdisabled`) |
| **Privacidad** (`tools privacy`) | caché, cookies e historial de los navegadores | se niega si el navegador está abierto |
| **Trituradora** (`tools shred ARCHIVO`) | sobrescribe con datos aleatorios y elimina | rechaza carpetas del sistema, `~/.ssh`, enlaces; aviso sobre SSD/APFS |
| **Mantenimiento** (`tools maint [ID]`) | DNS, Spotlight, periodic, journal, apt clean, fstrim, sfc… | lista **fija** de comandos; el cliente solo elige el ID |

## Reglas de seguridad
1. Acciones destructivas **solo en el panel/CLI local**. Por la API remota (HTTPS+token) esas rutas responden `403`; las de lectura funcionan.
2. El panel nunca envía rutas para borrar: envía **índices/IDs** del último análisis (el servidor guarda la lista).
3. Archivos personales → **papelera**. Solo cachés/temporales conocidos se borran definitivamente.
4. Prohibido tocar: la carpeta personal entera, directorios del sistema, `~/.ssh`, `~/.gnupg`, llaveros, datos del propio QuanticoShield.

## Asistente (sin IA)
La página **Asistente** puntúa la salud (0–100) con reglas ponderadas (amenazas, hallazgos críticos, tiempo real, bases desactualizadas, 2FA, extensiones riesgosas, disco, basura, elementos de inicio), ordena las recomendaciones por prioridad, compara con el análisis anterior y predice cuándo se llena el disco mediante regresión lineal del historial (`insights.json`). **No usa IA y nada sale de tu máquina.**
