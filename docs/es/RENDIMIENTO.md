# Rendimiento y salud

El grupo **Rendimiento** del menú lateral y la pantalla **Personalizar**. Todo funciona en local y es de solo lectura, salvo las acciones que tú pulsas (limpiar memoria, cerrar un programa).

| Pantalla | Qué muestra / hace |
|---|---|
| **Resumen** | CPU (carga, temperatura), memoria, disco, batería, red, tiempo encendido, sugerencias y mayores consumidores |
| **Memoria** | Uso, caché, libre y swap. **Limpiar memoria** y **Limpieza forzada** |
| **Procesos** | Lista por memoria/CPU, filtro por nombre, **Cerrar** (con confirmación) |
| **Batería y energía** | Carga, salud, ciclos, temperatura, tiempo restante |
| **Errores y eventos** | Errores y cierres inesperados recientes del sistema |
| **Personalizar** | Pantallas del menú, tarjetas del panel rápido, límites de alerta |

## Limpiar memoria frente a Limpieza forzada

- **Normal:** guarda lo pendiente y devuelve al sistema la caché de archivos. Rápida y segura.
- **Forzada:** va más a fondo (caché completa, memoria fragmentada, páginas modificadas y swap si hay RAM suficiente). El equipo puede ir más lento unos segundos mientras se rehace la caché.
- Ninguna **cierra programas**. Tras la forzada, el panel lista quién retiene más memoria y tú decides qué cerrar.
- **Linux:** requiere root (o `sudo` sin contraseña); si no, el panel lo avisa. **macOS:** pide tu contraseña de administrador (`purge`). **Windows:** la parte profunda requiere administrador; sin él, reduce la memoria de los programas accesibles.
- La caché no es desperdicio: el sistema la devuelve al instante cuando un programa la pide. Limpia cuando la memoria esté justa, no por rutina.

## Terminal

```
qbshield mem                  # uso de memoria
qbshield mem clean            # limpieza normal
qbshield mem clean --forced   # limpieza forzada
qbshield top [--cpu] [-n 15]  # mayores consumidores
qbshield battery              # carga, salud, ciclos
qbshield events [-n 30]       # errores recientes
```

## Personalizar

Se guarda en la configuración (`prefs`). Configuración y Personalizar nunca se pueden ocultar. Límites: disco (% libre), memoria (% en uso), batería (%), temperatura (°C), días encendido antes de sugerir reiniciar (0 = nunca) y refresco del panel de la bandeja (2–60 s). El panel de la bandeja y el asistente usan los mismos límites.

## Salvaguardas

Los procesos del sistema, de tu sesión y el propio QuanticoShield no se pueden cerrar. Las acciones de limpiar/cerrar solo funcionan en el equipo local (se rechazan por la API remota).
