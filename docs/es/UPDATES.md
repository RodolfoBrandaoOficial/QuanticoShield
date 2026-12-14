<!-- QuanticoBit.com — hecho por Rodolfo Brandão (RodolfoBrandaoOficial) · gratuito -->
# Actualización automática

> 🌐 [Português](../ATUALIZACAO.md) · [English](../en/UPDATES.md) · **Español**

| Qué | Cuándo | Cómo |
|---|---|---|
| Bases de virus (YARA, IP, ClamAV) | cada `auto_update_hours` (por defecto 6 h) | `qbshield update` |
| **El programa** | cada 24 h si `auto_update_app: true` (**por defecto: activado**; en macOS, dentro de la `.app`, solo avisa) | `qbshield selfupdate` |

## Seguridad de la autoactualización
1. Solo HTTPS y solo hosts de GitHub (`api.github.com`, `github.com`, `*.githubusercontent.com`).
2. El paquete solo se instala si su **SHA-256** coincide con el `SHA256SUMS` del mismo release.
3. Opcional y recomendado: **firma Ed25519**. Genera las claves una vez:
   ```bash
   qbshield sign keygen                          # imprime la clave pública; guarda qbshield-sign.key (NUNCA en el repositorio)
   qbshield sign file dist/SHA256SUMS qbshield-sign.key   # crea SHA256SUMS.sig — publícalo junto con el Release
   ```
   Pega la clave pública en `update_pubkey` de `config.json` (o intégrala en tu fork). Con ella, QuanticoShield rechaza cualquier release sin una firma válida.
4. Nunca instala una versión igual o menor (sin downgrade); límite de tamaño; reemplazo atómico del ejecutable.

## Configuración (`config.json`)
```json
{ "auto_update_app": true, "update_repo": "RodolfoBrandaoOficial/QuanticoShield", "update_pubkey": "" }
```
¿Cambiaste el nombre del repositorio? Ajusta `update_repo`. Para desactivar: `"auto_update_app": false`.

## Publicar un release
Mira el paso a paso en [PUBLISHING.md](PUBLISHING.md). Resumen: crea la etiqueta `vX.Y.Z`; el workflow `release.yml` compila todo y adjunta al Release los paquetes + `SHA256SUMS`. Los nombres de los paquetes (`qbshield-<versión>-<so>-<arq>.tar.gz|.zip`) son los que busca el autoactualizador.
