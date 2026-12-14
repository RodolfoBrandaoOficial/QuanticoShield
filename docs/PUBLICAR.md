<!-- QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente -->
# Publicar no GitHub (código, imagens e release)

> 🌐 **Português** · [English](en/PUBLISHING.md) · [Español](es/PUBLISHING.md)

Repositório: `https://github.com/RodolfoBrandaoOficial/QuanticoShield`

## 1. Subir o projeto COM as imagens
As imagens do README estão em `docs/img/` (34 arquivos, ~25 MB). Pelo site do GitHub, arrastar a pasta costuma falhar (limite de arquivos por envio). Use o Git:

```bash
unzip QuanticoShield-X.Y.Z-codigo-fonte.zip -d QuanticoShield && cd QuanticoShield
git init -b main
git remote add origin https://github.com/RodolfoBrandaoOficial/QuanticoShield.git
git add -A
git ls-files docs/img | wc -l        # deve mostrar 34 (ou mais)
git commit -m "QuanticoShield X.Y.Z"
git push -u origin main               # se o repositório já tiver commits: git pull --rebase origin main antes
```
Se já subiu sem as imagens, basta repetir `git add -A && git commit && git push`.

## 2. Criar o release (é daqui que o app se atualiza)
**Automático (recomendado):** `git tag vX.Y.Z && git push origin vX.Y.Z`. O workflow `.github/workflows/release.yml` compila tudo e anexa ao release os pacotes e o **`SHA256SUMS`** — você não precisa mexer em nada.

**Manual:** em *Releases → Draft a new release*, crie a tag `vX.Y.Z` e anexe, **da MESMA compilação**:
- `qbshield-X.Y.Z-<sistema>-<arquitetura>.zip` (Windows) e `.tar.gz` (Linux/macOS/BSD) — os nomes não podem mudar;
- o `.dmg`, os `.deb` e os `-app.tar.gz` (opcionais, para download);
- **`SHA256SUMS`** (e `SHA256SUMS.sig`, se assinar).

O `SHA256SUMS` fica **junto dos pacotes, na lista de arquivos do release** — nunca no código do repositório. Ele é a lista de impressões digitais (SHA-256) dos pacotes: o app baixa o pacote novo, calcula o SHA-256 e só instala se for igual ao do `SHA256SUMS`. Importante: se recompilar, os hashes mudam; envie sempre o `SHA256SUMS` gerado junto com os mesmos arquivos que subiu. Você também pode usá-lo para conferir um download: `sha256sum -c SHA256SUMS`.

## 3. Assinar (recomendado)
Veja [ATUALIZACAO.md](ATUALIZACAO.md): com a chave Ed25519, mesmo que alguém invada a conta/o release, o app recusa pacotes sem a sua assinatura. **Nunca** suba `qbshield-sign.key`.
