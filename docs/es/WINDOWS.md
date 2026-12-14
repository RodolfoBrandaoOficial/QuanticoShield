<!-- QuanticoBit.com — hecho por Rodolfo Brandão (RodolfoBrandaoOficial) · gratuito -->
# QuanticoShield en Windows

> 🌐 [Português](../WINDOWS.md) · [English](../en/WINDOWS.md) · **Español**

## Instalar
1. Extrae `qbshield-<versión>-windows-amd64.zip` (o `-arm64` para PC con Snapdragon/ARM, `-386` para 32 bits).
2. **Instalar-QuanticoShield.bat** (sin administrador) crea accesos directos e instala en `%LOCALAPPDATA%\QuanticoShield`.
3. Para el servicio del sistema (todos los usuarios, tiempo real incluso sin sesión iniciada): `install-windows.ps1` como administrador.

## Bandeja del sistema
El icono queda junto al reloj incluso con la ventana cerrada o minimizada. Menú: **Abrir**, **Análisis rápido ahora**, **Activar/desactivar tiempo real**, **Guardar informe (.log)**, **Acerca de (QuanticoBit · Rodolfo Brandão)** y **Salir**. Doble clic abre la app.

## ¿Convertir QuanticoShield en el antivirus predeterminado (como Avast)?
**Hoy no es posible para un programa gratuito e independiente, y no es una limitación del código.** Windows solo entrega el papel de antivirus principal (y pone Microsoft Defender en modo pasivo) a productos **registrados en el Centro de seguridad de Windows**, y Microsoft restringe ese registro a fabricantes aprobados en la **Microsoft Virus Initiative (MVI)**, con un servicio antimalware protegido y un controlador ELAM firmados por Microsoft, además de pruebas independientes de detección. Por eso Avast, Kaspersky, ESET y otros lo consiguen; una app común no.

Falsificar ese registro o apagar Defender a espaldas del usuario es exactamente lo que hace el malware, así que QuanticoShield **no lo hace**. Lo que sí hace:
- **Convive con Defender**: ambos quedan activos (QuanticoShield no usa controlador y no ralentiza el PC).
- Muestra en **Acerca de** el estado de Seguridad de Windows (antivirus registrados y estado de Defender).

**Camino oficial, si QuanticoBit quiere ser antivirus predeterminado en el futuro:** (1) postularse a MVI; (2) escribir un servicio protegido y un controlador ELAM (requiere C/C++ y firma EV); (3) superar pruebas independientes (AV-TEST, AV-Comparatives, SE Labs). Es un proyecto de varios meses y con costos propios, aparte de este código.

## SmartScreen
"Windows protegió su PC": *Más información* → *Ejecutar de todas formas*, o `Get-ChildItem . | Unblock-File`. Firmar el `.exe` con un certificado de código (EV) elimina el aviso.

## Icono en la bandeja (junto al reloj)

QuanticoShield coloca en el área de notificaciones un icono que **cambia de color**: verde = protegido, amarillo = atención (tiempo real desactivado), rojo = amenaza pendiente, gris = detenido. Al **minimizar** la ventana de la app, esta va a la bandeja y la protección sigue activa; **doble clic** en el icono la abre de nuevo. Desde el menú del icono puedes ejecutar el análisis rápido, activar/desactivar el tiempo real, guardar el informe `.log` o cerrar todo. Si Windows oculta el icono tras la flecha `^`, arrástralo a la barra. Todo esto usa solo el PowerShell que ya viene con Windows — no se instala nada.
