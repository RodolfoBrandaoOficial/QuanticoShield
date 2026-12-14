<!-- QuanticoBit.com — made by Rodolfo Brandão (RodolfoBrandaoOficial) · free of charge -->
# Docker

> 🌐 [Português](../DOCKER.md) · **English** · [Español](../es/DOCKER.md)

```bash
docker build -t qbshield .
docker run -d --name qbshield --restart unless-stopped \
  -p 127.0.0.1:8766:8766 -v qbdata:/data \
  -v /www/wwwroot:/host/www:ro --read-only --cap-drop ALL --security-opt no-new-privileges \
  qbshield

docker exec qbshield /qbshield token     # API token
docker exec qbshield /qbshield cert      # TLS fingerprint
docker exec qbshield /qbshield update    # downloads the databases (needs internet)
docker exec qbshield /qbshield scan /host/www --quarantine
```
Panel: `https://127.0.0.1:8766/?t=<token>` (self-signed certificate: check the fingerprint).

- `scratch` image (just the static binary + CAs), non-root user `65532`, data in `/data`.
- Host folders are mounted **read-only** (`:ro`): scanning works, but **quarantining fails on purpose** (the original cannot be removed and the encrypted copy is rolled back). To quarantine, mount the folder without `:ro`, consciously.
- To audit the **host's network/processes**: `--pid host` and `--network host` (and, to list the owner of other users' sockets, run as root `--user 0`). Without that, the container only sees itself.
- Real time: set `realtime_paths` in `/data/config.json` with paths under `/host/...`.
- Do not publish the port on `0.0.0.0` without a firewall/VPN.
