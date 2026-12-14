<!-- QuanticoBit.com — made by Rodolfo Brandão (RodolfoBrandaoOficial) · free of charge -->
# Automatic updates

> 🌐 [Português](../ATUALIZACAO.md) · **English** · [Español](../es/UPDATES.md)

| What | When | How |
|---|---|---|
| Virus databases (YARA, IPs, ClamAV) | every `auto_update_hours` (default 6 h) | `qbshield update` |
| **The program itself** | every 24 h if `auto_update_app: true` (**default: on**; on macOS, inside the `.app`, it only notifies) | `qbshield selfupdate` |

## Self-update security
1. HTTPS only, and only GitHub hosts (`api.github.com`, `github.com`, `*.githubusercontent.com`).
2. The package is only installed if its **SHA-256** matches the `SHA256SUMS` of the same release.
3. Optional and recommended: **Ed25519 signature**. Generate the keys once:
   ```bash
   qbshield sign keygen                          # prints the public key; saves qbshield-sign.key (NEVER in the repository)
   qbshield sign file dist/SHA256SUMS qbshield-sign.key   # creates SHA256SUMS.sig — publish it with the Release
   ```
   Paste the public key into `update_pubkey` in `config.json` (or embed it in your fork). With it, QuanticoShield refuses any release without a valid signature.
4. It never installs an equal or lower version (no downgrade); size limits; atomic replacement of the executable.

## Configuration (`config.json`)
```json
{ "auto_update_app": true, "update_repo": "RodolfoBrandaoOficial/QuanticoShield", "update_pubkey": "" }
```
Renamed the repository? Adjust `update_repo`. To turn it off: `"auto_update_app": false`.

## Publishing a release
See the step-by-step in [PUBLISHING.md](PUBLISHING.md). In short: create the tag `vX.Y.Z`; the `release.yml` workflow builds everything and attaches the packages + `SHA256SUMS` to the Release. The package names (`qbshield-<version>-<os>-<arch>.tar.gz|.zip`) are the ones the self-updater looks for.
