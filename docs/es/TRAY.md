<!-- QuanticoBit.com — hecho por Rodolfo Brandão (RodolfoBrandaoOficial) · gratuito -->
🌐 [Português](../BANDEJA.md) · [English](../en/TRAY.md) · **Español**

# Panel rápido de la bandeja

Un clic en el icono de QuanticoShield (junto al reloj) abre una ventanita con la **salud del equipo** de un vistazo, al estilo de los paneles de la barra de menús.

![Panel rápido](../img/ui-bandeja.png)

## Qué muestra
| Tarjeta | Contenido | Botón |
|---|---|---|
| **Salud** (título) | **Buena**, **Atención** o **Crítica** (en pantalla: Boa / Atenção / Crítica); pasa el ratón por el nombre del equipo para ver el motivo | — |
| **Disco** | espacio libre (amarillo por debajo del 10 %) | Liberar → Lupa de espacio |
| **Memoria** | uso y presión (normal / moderada / alta) | Optimizar → Inicio |
| **Batería** | porcentaje y estado; en un equipo de escritorio dice "enchufado" | — |
| **CPU** | carga y, si el sistema lo informa, temperatura (Linux) | — |
| **Red** | velocidad actual de subida y bajada | Ver conexiones |
| **Protección** | interruptor del tiempo real y amenazas pendientes | — |
| **Recomendación de hoy** | primera regla que aplica: amenaza pendiente → tiempo real apagado → poco espacio → análisis de más de 7 días → todo en orden | botón de acción |

Las reglas son fijas y explicables (sin IA): cada aviso dice su motivo.

## Cómo abrirlo
- **Windows:** clic **izquierdo** en el icono de la bandeja (otro clic, o clic fuera, para cerrar). Clic **derecho** abre el menú. La ventana aparece abajo a la derecha.
- **macOS:** clic en el icono de la barra de menús (🟢 QS) abre el panel anclado; **clic derecho** (o Ctrl+clic) abre el menú.
- **Linux:** no hay bandeja por defecto sin librerías extra. Ejecuta `qbshield app --popover` (o **Panel rápido** en el menú contextual del lanzador). Puedes asignarlo a un atajo de teclado.

## Notas
- Temperatura: solo Linux la entrega sin privilegios; en macOS y Windows la tarjeta muestra solo la carga.
- Los botones que abren pantallas abren la ventana principal directamente en la página correcta.
- El panel solo habla con el QuanticoShield local (127.0.0.1) con el mismo token de la app; nada sale de tu equipo.
