<!-- QuanticoBit.com — hecho por Rodolfo Brandão (RodolfoBrandaoOficial) · gratuito -->
# Autenticación en dos factores (2FA)

> 🌐 [Português](../DOIS_FATORES.md) · [English](../en/TWO_FACTOR.md) · **Español**

TOTP (RFC 6238; SHA-1, 6 dígitos, 30 s), compatible con Google Authenticator, Microsoft Authenticator, Authy, 1Password y Bitwarden.

## Activar
- **Panel**: Configuración → *Activar 2FA* → escribe la clave en la app → confirma con el código → **guarda los 8 códigos de recuperación** (aparecen una sola vez).
- **Terminal**: `qbshield 2fa setup`.

## Cómo funciona
El enlace con token (`/?t=…`) es el 1.er factor; con 2FA activo el panel pide además el código de 6 dígitos (cookie `qb_2fa` HttpOnly, 12 h). Cada código vale una vez (anti-replay), hay bloqueo tras 8 errores en 10 min, y los códigos de recuperación se guardan solo como SHA-256.
El token de API/SDK (cabecera `Authorization: Bearer`) **no** pide 2FA — es un secreto de máquina; protégelo con `remote_allow_cidrs`/firewall.

## ¿Perdiste el móvil? (restablecer desde el terminal)
```bash
qbshield 2fa reset      # desactiva el 2FA (exige acceso a la máquina); luego ejecuta: qbshield 2fa setup
qbshield 2fa recovery   # genera nuevos códigos de recuperación
qbshield 2fa status
```
El panel web **no** tiene "restablecer sin código" a propósito: quien controla el terminal de la máquina ya es el administrador.
