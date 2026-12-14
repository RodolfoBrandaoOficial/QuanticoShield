<!-- QuanticoBit.com — made by Rodolfo Brandão (RodolfoBrandaoOficial) · free of charge -->
# Remote management API

> 🌐 [Português](../API.md) · **English** · [Español](../es/API.md)

QuanticoShield exposes the same REST (JSON) API the panel uses. **Remote access ships turned off.**

## Enable
```bash
qbshield daemon --remote 0.0.0.0:8766        # or "remote_addr" in config.json / the Docker CMD
qbshield token                               # API token (api.token, 0600); "token new" rotates it
qbshield cert                                # certificate path and SHA-256
```
- **TLS 1.3 required.** Self-signed certificate generated the first time (`<home>/tls`); use your own with `remote_tls_cert`/`remote_tls_key`.
- **Token** of 256 bits, compared in constant time, sent as `Authorization: Bearer <token>`.
- **Lockout**: 8 invalid attempts in 10 min → HTTP 429 for that IP.
- **IP filter**: `remote_allow_cidrs` (e.g. `["203.0.113.0/24","10.0.0.5"]`). A firewall/VPN (Tailscale/WireGuard) is also recommended instead of exposing it to the internet.
- The remote token is **different** from the local panel token.
- Whoever has the token administers the antivirus (scans, quarantines, restores, changes settings). Treat it like a root password.

## Certificate pinning
The client checks the certificate's SHA-256 (`qbshield cert`) instead of trusting a CA — see the SDKs.

## Endpoints
| Method | Path | Body | Response |
|---|---|---|---|
| GET | `/api/version` | | `{name,version}` |
| GET | `/api/status` | | version, real time, databases, last scan, CPU/RAM, counts |
| POST | `/api/scan/start` | `{mode:"quick"\|"full"\|"custom", paths:[…]}` | `{id}` (409 if a scan is already running) |
| GET | `/api/scan/status?id=` | | snapshot: `state`, `files`, `bytes`, `threats[]` |
| POST | `/api/scan/cancel` | `{}` | `{ok}` |
| GET | `/api/quarantine` | | items |
| POST | `/api/quarantine/add` | `{index}` or `{all:true}` (from the last scan) | `{isolados}` |
| POST | `/api/quarantine/restore` | `{id, force}` | `{path}` |
| POST | `/api/quarantine/delete` | `{ID}` | `{ok}` |
| POST | `/api/audit` | `{}` | `{findings[], time}` (network, processes, SSH, persistence) |
| GET | `/api/audit/last` | | last result |
| GET | `/api/net` | | `{conns[], findings[]}` |
| POST | `/api/update` | `{}` | `{updated, unchanged, skipped, errors}` |
| GET | `/api/events` | | history (last 200) |
| POST | `/api/realtime` | `{On:bool}` | `{on}` |
| GET | `/api/settings` | | configuration |
| POST | `/api/settings/save` | partial fields | configuration |
| GET | `/api/system` | | CPU/RAM and process count |

Errors: `{ "error": "message" }` with 400/401/403/405/409/429/500. OpenAPI specification: [`openapi.yaml`](../openapi.yaml).

For safety the API **does not accept paths to quarantine/restore**: only IDs or the index of a detection from the last scan. `settings/save` does not change `web_addr`, `remote_*` or tokens.

## curl
```bash
curl --pinnedpubkey ... # (or) -k for local testing only
curl -sk -H "Authorization: Bearer $TOKEN" https://host:8766/api/status
```
## SDKs
- **Go**: `quanticobit.com/qbshield/pkg/client` (`client.New(url, token, client.WithFingerprint(fp))`)
- **Python**: `sdk/python` (`from qbshield import QBShield`)
- Examples: `examples/remote_status.go`, `examples/remote_audit.py`

## Newer endpoints (1.1)
Read (also through the remote API): `GET /api/assistant`, `GET /api/tools/junk`, `POST /api/tools/space` (path only in the local panel), `POST /api/tools/large`, `GET /api/tools/apps`, `POST /api/tools/apps/leftovers`, `GET /api/tools/updates`, `GET /api/tools/extensions`, `GET /api/tools/startup`, `GET /api/tools/privacy`, `GET /api/tools/maint`, `GET /api/2fa/status`.

Actions (**local panel only**; through the remote API they answer `403`): `POST /api/tools/junk/clean {ids}`, `/api/tools/large/trash {idx}`, `/api/tools/apps/uninstall {idx,leftovers}`, `/api/tools/startup/toggle {idx,disable}`, `/api/tools/privacy/clean {ids}`, `/api/tools/shred {path,passes,confirm}`, `/api/tools/maint/run {id}`, `/api/2fa/begin|confirm|disable`.
JSON bodies reject unknown fields.
