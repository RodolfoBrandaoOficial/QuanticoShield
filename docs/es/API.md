<!-- QuanticoBit.com — hecho por Rodolfo Brandão (RodolfoBrandaoOficial) · gratuito -->
# API de gestión remota

> 🌐 [Português](../API.md) · [English](../en/API.md) · **Español**

QuanticoShield expone la misma API REST (JSON) que usa el panel. **El acceso remoto viene desactivado.**

## Habilitar
```bash
qbshield daemon --remote 0.0.0.0:8766        # o "remote_addr" en config.json / el CMD de Docker
qbshield token                               # token de la API (api.token, 0600); "token new" lo rota
qbshield cert                                # ruta y SHA-256 del certificado
```
- **TLS 1.3 obligatorio.** Certificado autofirmado generado la primera vez (`<home>/tls`); usa el tuyo con `remote_tls_cert`/`remote_tls_key`.
- **Token** de 256 bits, comparado en tiempo constante, enviado como `Authorization: Bearer <token>`.
- **Bloqueo**: 8 intentos inválidos en 10 min → HTTP 429 para esa IP.
- **Filtro de IP**: `remote_allow_cidrs` (p. ej., `["203.0.113.0/24","10.0.0.5"]`). También se recomienda firewall/VPN (Tailscale/WireGuard) en lugar de exponerla a internet.
- El token remoto es **distinto** del token del panel local.
- Quien tiene el token administra el antivirus (analiza, aísla, restaura, cambia la configuración). Trátalo como una contraseña de root.

## Fijación de certificado
El cliente comprueba el SHA-256 del certificado (`qbshield cert`) en lugar de confiar en una CA — véanse los SDK.

## Endpoints
| Método | Ruta | Cuerpo | Respuesta |
|---|---|---|---|
| GET | `/api/version` | | `{name,version}` |
| GET | `/api/status` | | versión, tiempo real, bases, último análisis, CPU/RAM, contadores |
| POST | `/api/scan/start` | `{mode:"quick"\|"full"\|"custom", paths:[…]}` | `{id}` (409 si ya hay un análisis) |
| GET | `/api/scan/status?id=` | | instantánea: `state`, `files`, `bytes`, `threats[]` |
| POST | `/api/scan/cancel` | `{}` | `{ok}` |
| GET | `/api/quarantine` | | elementos |
| POST | `/api/quarantine/add` | `{index}` o `{all:true}` (del último análisis) | `{isolados}` |
| POST | `/api/quarantine/restore` | `{id, force}` | `{path}` |
| POST | `/api/quarantine/delete` | `{ID}` | `{ok}` |
| POST | `/api/audit` | `{}` | `{findings[], time}` (red, procesos, SSH, persistencia) |
| GET | `/api/audit/last` | | último resultado |
| GET | `/api/net` | | `{conns[], findings[]}` |
| POST | `/api/update` | `{}` | `{updated, unchanged, skipped, errors}` |
| GET | `/api/events` | | historial (últimos 200) |
| POST | `/api/realtime` | `{On:bool}` | `{on}` |
| GET | `/api/settings` | | configuración |
| POST | `/api/settings/save` | campos parciales | configuración |
| GET | `/api/system` | | CPU/RAM y nº de procesos |

Errores: `{ "error": "mensaje" }` con 400/401/403/405/409/429/500. Especificación OpenAPI: [`openapi.yaml`](../openapi.yaml).

Por seguridad la API **no acepta rutas para aislar/restaurar**: solo IDs o el índice de una detección del último análisis. `settings/save` no modifica `web_addr`, `remote_*` ni tokens.

## curl
```bash
curl --pinnedpubkey ... # (o) -k solo para pruebas locales
curl -sk -H "Authorization: Bearer $TOKEN" https://host:8766/api/status
```
## SDK
- **Go**: `quanticobit.com/qbshield/pkg/client` (`client.New(url, token, client.WithFingerprint(fp))`)
- **Python**: `sdk/python` (`from qbshield import QBShield`)
- Ejemplos: `examples/remote_status.go`, `examples/remote_audit.py`

## Endpoints nuevos (1.1)
Lectura (también por la API remota): `GET /api/assistant`, `GET /api/tools/junk`, `POST /api/tools/space` (ruta solo en el panel local), `POST /api/tools/large`, `GET /api/tools/apps`, `POST /api/tools/apps/leftovers`, `GET /api/tools/updates`, `GET /api/tools/extensions`, `GET /api/tools/startup`, `GET /api/tools/privacy`, `GET /api/tools/maint`, `GET /api/2fa/status`.

Acciones (**solo panel local**; por la API remota responden `403`): `POST /api/tools/junk/clean {ids}`, `/api/tools/large/trash {idx}`, `/api/tools/apps/uninstall {idx,leftovers}`, `/api/tools/startup/toggle {idx,disable}`, `/api/tools/privacy/clean {ids}`, `/api/tools/shred {path,passes,confirm}`, `/api/tools/maint/run {id}`, `/api/2fa/begin|confirm|disable`.
Los cuerpos JSON rechazan campos desconocidos.
