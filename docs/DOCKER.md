# Docker

> 🌐 **Português** · [English](en/DOCKER.md) · [Español](es/DOCKER.md)

```bash
docker build -t qbshield .
docker run -d --name qbshield --restart unless-stopped \
  -p 127.0.0.1:8766:8766 -v qbdata:/data \
  -v /www/wwwroot:/host/www:ro --read-only --cap-drop ALL --security-opt no-new-privileges \
  qbshield

docker exec qbshield /qbshield token     # token da API
docker exec qbshield /qbshield cert      # fingerprint TLS
docker exec qbshield /qbshield update    # baixa as bases (precisa de internet)
docker exec qbshield /qbshield scan /host/www --quarantine
```
Painel: `https://127.0.0.1:8766/?t=<token>` (certificado autoassinado: confira o fingerprint).

- Imagem `scratch` (só o binário estático + CAs), usuário não-root `65532`, dados em `/data`.
- Pastas do host entram **somente leitura** (`:ro`): varrer funciona, mas **isolar falha de propósito** (o original não pode ser removido e a cópia criptografada é desfeita). Para isolar, monte a pasta sem `:ro` de forma consciente.
- Para auditar **rede/processos do host**: `--pid host` e `--network host` (e, para listar o dono dos sockets de outros usuários, rode como root `--user 0`). Sem isso, o contêiner enxerga só a si mesmo.
- Tempo real: defina `realtime_paths` em `/data/config.json` com caminhos sob `/host/...`.
- Não publique a porta em `0.0.0.0` sem firewall/VPN.
