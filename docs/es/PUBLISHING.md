<!-- QuanticoBit.com — hecho por Rodolfo Brandão (RodolfoBrandaoOficial) · gratuito -->
# Publicar en GitHub (código, imágenes y release)

> 🌐 [Português](../PUBLICAR.md) · [English](../en/PUBLISHING.md) · **Español**

Repositorio: `https://github.com/RodolfoBrandaoOficial/QuanticoShield`

## 1. Subir el proyecto CON las imágenes
Las imágenes del README están en `docs/img/` (34 archivos, ~25 MB). Arrastrar la carpeta desde el sitio de GitHub suele fallar (límite de archivos por envío). Usa Git:

```bash
unzip QuanticoShield-X.Y.Z-codigo-fonte.zip -d QuanticoShield && cd QuanticoShield
git init -b main
git remote add origin https://github.com/RodolfoBrandaoOficial/QuanticoShield.git
git add -A
git ls-files docs/img | wc -l        # debe mostrar 34 (o más)
git commit -m "QuanticoShield X.Y.Z"
git push -u origin main               # si el repositorio ya tiene commits: primero git pull --rebase origin main
```
Si ya subiste sin las imágenes, basta repetir `git add -A && git commit && git push`.

## 2. Crear el release (de aquí se actualiza la app)
**Automático (recomendado):** `git tag vX.Y.Z && git push origin vX.Y.Z`. El workflow `.github/workflows/release.yml` compila todo y adjunta al release los paquetes y el **`SHA256SUMS`** — no necesitas hacer nada más.

**Manual:** en *Releases → Draft a new release*, crea la etiqueta `vX.Y.Z` y adjunta, **de la MISMA compilación**:
- `qbshield-X.Y.Z-<sistema>-<arquitectura>.zip` (Windows) y `.tar.gz` (Linux/macOS/BSD) — los nombres no pueden cambiar;
- el `.dmg`, los `.deb` y los `-app.tar.gz` (opcionales, para descarga);
- **`SHA256SUMS`** (y `SHA256SUMS.sig`, si firmas).

`SHA256SUMS` va **junto a los paquetes, en la lista de archivos del release** — nunca en el código del repositorio. Es la lista de huellas (SHA-256) de los paquetes: la app descarga el paquete nuevo, calcula su SHA-256 y solo lo instala si es igual al de `SHA256SUMS`. Importante: si vuelves a compilar, los hashes cambian; sube siempre el `SHA256SUMS` generado junto con los mismos archivos que subiste. También puedes usarlo para comprobar una descarga: `sha256sum -c SHA256SUMS`.

## 3. Firmar (recomendado)
Mira [UPDATES.md](UPDATES.md): con la clave Ed25519, aunque alguien entre en la cuenta/el release, la app rechaza paquetes sin tu firma. **Nunca** subas `qbshield-sign.key`.
