<!-- QuanticoBit.com — made by Rodolfo Brandão (RodolfoBrandaoOficial) · free of charge -->
# Publishing on GitHub (code, images and release)

> 🌐 [Português](../PUBLICAR.md) · **English** · [Español](../es/PUBLISHING.md)

Repository: `https://github.com/RodolfoBrandaoOficial/QuanticoShield`

## 1. Push the project WITH the images
The README images live in `docs/img/` (34 files, ~25 MB). Dragging the folder in through the GitHub website often fails (file-count limit per upload). Use Git:

```bash
unzip QuanticoShield-X.Y.Z-codigo-fonte.zip -d QuanticoShield && cd QuanticoShield
git init -b main
git remote add origin https://github.com/RodolfoBrandaoOficial/QuanticoShield.git
git add -A
git ls-files docs/img | wc -l        # should print 34 (or more)
git commit -m "QuanticoShield X.Y.Z"
git push -u origin main               # if the repository already has commits: git pull --rebase origin main first
```
If you already pushed without the images, just repeat `git add -A && git commit && git push`.

## 2. Create the release (this is where the app updates from)
**Automatic (recommended):** `git tag vX.Y.Z && git push origin vX.Y.Z`. The `.github/workflows/release.yml` workflow builds everything and attaches the packages and **`SHA256SUMS`** to the release — you do not need to do anything else.

**Manual:** under *Releases → Draft a new release*, create the tag `vX.Y.Z` and attach, **from the SAME build**:
- `qbshield-X.Y.Z-<system>-<architecture>.zip` (Windows) and `.tar.gz` (Linux/macOS/BSD) — the names must not change;
- the `.dmg`, the `.deb` files and the `-app.tar.gz` ones (optional, for download);
- **`SHA256SUMS`** (and `SHA256SUMS.sig`, if you sign).

`SHA256SUMS` goes **next to the packages, in the release's file list** — never in the repository code. It is the list of fingerprints (SHA-256) of the packages: the app downloads the new package, computes its SHA-256 and only installs it if it equals the one in `SHA256SUMS`. Important: if you rebuild, the hashes change; always upload the `SHA256SUMS` generated together with the exact files you uploaded. You can also use it to check a download: `sha256sum -c SHA256SUMS`.

## 3. Sign (recommended)
See [UPDATES.md](UPDATES.md): with the Ed25519 key, even if someone breaks into the account/release, the app refuses packages without your signature. **Never** push `qbshield-sign.key`.
