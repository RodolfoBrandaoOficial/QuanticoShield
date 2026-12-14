# API de gerenciamento remoto

> 🌐 **Português** · [English](en/API.md) · [Español](es/API.md)

O QuanticoShield expõe a mesma API REST (JSON) que o painel usa. **O acesso remoto vem desligado.**

## Habilitar
```bash
qbshield daemon --remote 0.0.0.0:8766        # ou "remote_addr" no config.json / CMD do Docker
qbshield token                               # token da API (api.token, 0600); "token new" rotaciona
qbshield cert                                # caminho e SHA-256 do certificado
```
- **TLS 1.3 obrigatório.** Certificado autoassinado gerado na 1ª vez (`<home>/tls`); use o seu com `remote_tls_cert`/`remote_tls_key`.
- **Token** de 256 bits, comparado em tempo constante, enviado em `Authorization: Bearer <token>`.
- **Bloqueio**: 8 tentativas inválidas em 10 min → HTTP 429 para aquele IP.
- **Filtro de IP**: `remote_allow_cidrs` (ex.: `["203.0.113.0/24","10.0.0.5"]`). Recomenda-se também firewall/VPN (Tailscale/WireGuard) em vez de expor à internet.
- O token remoto é **diferente** do token do painel local.
- Quem tem o token administra o antivírus (varre, isola, restaura, muda configurações). Trate como senha de root.

## Fixação de certificado
O cliente confere o SHA-256 do certificado (`qbshield cert`) em vez de confiar em CA — veja os SDKs.

## Endpoints
| Método | Caminho | Corpo | Resposta |
|---|---|---|---|
| GET | `/api/version` | | `{name,version}` |
| GET | `/api/status` | | versão, tempo real, bases, última varredura, CPU/RAM, contagens |
| POST | `/api/scan/start` | `{mode:"quick"\|"full"\|"custom", paths:[…]}` | `{id}` (409 se já houver varredura) |
| GET | `/api/scan/status?id=` | | snapshot: `state`, `files`, `bytes`, `threats[]` |
| POST | `/api/scan/cancel` | `{}` | `{ok}` |
| GET | `/api/quarantine` | | itens |
| POST | `/api/quarantine/add` | `{index}` ou `{all:true}` (da última varredura) | `{isolados}` |
| POST | `/api/quarantine/restore` | `{id, force}` | `{path}` |
| POST | `/api/quarantine/delete` | `{ID}` | `{ok}` |
| POST | `/api/audit` | `{}` | `{findings[], time}` (rede, processos, SSH, persistência) |
| GET | `/api/audit/last` | | último resultado |
| GET | `/api/net` | | `{conns[], findings[]}` |
| POST | `/api/update` | `{}` | `{updated, unchanged, skipped, errors}` |
| GET | `/api/events` | | histórico (200 últimos) |
| POST | `/api/realtime` | `{On:bool}` | `{on}` |
| GET | `/api/settings` | | configuração |
| POST | `/api/settings/save` | campos parciais | configuração |
| GET | `/api/system` | | CPU/RAM e nº de processos |

Erros: `{ "error": "mensagem" }` com 400/401/403/405/409/429/500. Especificação OpenAPI: [`openapi.yaml`](openapi.yaml).

Por segurança a API **não aceita caminhos para isolar/restaurar**: só IDs ou o índice de uma detecção da última varredura. `settings/save` não altera `web_addr`, `remote_*` nem tokens.

## curl
```bash
curl --pinnedpubkey ... # (ou) -k apenas para teste local
curl -sk -H "Authorization: Bearer $TOKEN" https://host:8766/api/status
```
## SDKs
- **Go**: `quanticobit.com/qbshield/pkg/client` (`client.New(url, token, client.WithFingerprint(fp))`)
- **Python**: `sdk/python` (`from qbshield import QBShield`)
- Exemplos: `examples/remote_status.go`, `examples/remote_audit.py`


## Novos endpoints (1.1)
Leitura (também via API remota): `GET /api/assistant`, `GET /api/tools/junk`, `POST /api/tools/space` (caminho só no painel local), `POST /api/tools/large`, `GET /api/tools/apps`, `POST /api/tools/apps/leftovers`, `GET /api/tools/updates`, `GET /api/tools/extensions`, `GET /api/tools/startup`, `GET /api/tools/privacy`, `GET /api/tools/maint`, `GET /api/2fa/status`.

Ações (**somente painel local**; pela API remota respondem `403`): `POST /api/tools/junk/clean {ids}`, `/api/tools/large/trash {idx}`, `/api/tools/apps/uninstall {idx,leftovers}`, `/api/tools/startup/toggle {idx,disable}`, `/api/tools/privacy/clean {ids}`, `/api/tools/shred {path,passes,confirm}`, `/api/tools/maint/run {id}`, `/api/2fa/begin|confirm|disable`.
Os corpos JSON rejeitam campos desconhecidos.
