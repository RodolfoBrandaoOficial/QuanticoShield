<!-- QuanticoBit.com — hecho por Rodolfo Brandão (RodolfoBrandaoOficial) · gratuito -->
# Informe `.log` (para enviar a quien te está ayudando)

> 🌐 [Português](../RELATORIO.md) · [English](../en/REPORT.md) · **Español**

El informe reúne, en texto plano, **lo que QuanticoShield localizó**: datos de la máquina, último análisis (cada amenaza con ruta, motor, tamaño y SHA-256), auditoría (red, procesos, SSH, persistencia), alertas del guardián, cuarentena y el estado de Seguridad de Windows. **No contiene tokens, contraseñas ni el contenido de los archivos.**

Cómo generarlo:

| Dónde | Cómo |
|---|---|
| App | **Configuración**, **Historial**, **Acerca de** o la pantalla de resultados del análisis: botón **⬇ Descargar informe (.log)** |
| Bandeja / barra de menús | *Guardar informe (.log) en Descargas* (abre la carpeta con el archivo) |
| Terminal | `qbshield report` (o `qbshield report -o mi.log`) — ejecuta la auditoría antes; `--audit=false` la omite |
| API | `GET /api/report` (autenticado) — descarga el `.log` |

Revisa el archivo antes de compartirlo: muestra nombres de carpetas y de usuarios de la máquina.
