<!-- QuanticoBit.com — hecho por Rodolfo Brandão (RodolfoBrandaoOficial) · gratuito -->
# Docker

> 🌐 [Português](../DOCKER.md) · [English](../en/DOCKER.md) · **Español**

```bash
docker build -t qbshield .
docker run -d --name qbshield --restart unless-stopped \
  -p 127.0.0.1:8766:8766 -v qbdata:/data \
  -v /www/wwwroot:/host/www:ro --read-only --cap-drop ALL --security-opt no-new-privileges \
  qbshield

docker exec qbshield /qbshield token     # token de la API
docker exec qbshield /qbshield cert      # huella TLS
docker exec qbshield /qbshield update    # descarga las bases (necesita internet)
docker exec qbshield /qbshield scan /host/www --quarantine
```
Panel: `https://127.0.0.1:8766/?t=<token>` (certificado autofirmado: comprueba la huella).

- Imagen `scratch` (solo el binario estático + CAs), usuario no root `65532`, datos en `/data`.
- Las carpetas del host entran en **solo lectura** (`:ro`): analizar funciona, pero **aislar falla a propósito** (el original no se puede eliminar y la copia cifrada se deshace). Para aislar, monta la carpeta sin `:ro` de forma consciente.
- Para auditar **la red/procesos del host**: `--pid host` y `--network host` (y, para listar el dueño de los sockets de otros usuarios, ejecuta como root `--user 0`). Sin eso, el contenedor solo se ve a sí mismo.
- Tiempo real: define `realtime_paths` en `/data/config.json` con rutas bajo `/host/...`.
- No publiques el puerto en `0.0.0.0` sin firewall/VPN.
