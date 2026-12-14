<!-- QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaOficial) · disponibilizado gratuitamente -->
# Atualização automática

| O quê | Quando | Como |
|---|---|---|
| Bases de vírus (YARA, IPs, ClamAV) | a cada `auto_update_hours` (padrão 6 h) | `qbshield update` |
| **O programa** | a cada 24 h se `auto_update_app: true` (os instaladores ligam) | `qbshield selfupdate` |

## Segurança da autoatualização
1. Só HTTPS e só hosts do GitHub (`api.github.com`, `github.com`, `*.githubusercontent.com`).
2. O pacote só é instalado se o **SHA-256** bater com o `SHA256SUMS` do mesmo release.
3. Opcional e recomendado: **assinatura Ed25519**. Gere as chaves uma vez:
   ```bash
   qbshield sign keygen                          # imprime a chave pública; guarda qbshield-sign.key (NUNCA no repositório)
   qbshield sign file dist/SHA256SUMS qbshield-sign.key   # gera SHA256SUMS.sig — publique junto no Release
   ```
   Cole a chave pública em `update_pubkey` no `config.json` (ou embuta no seu fork). Com ela, o QuanticoShield recusa qualquer release sem assinatura válida.
4. Nunca instala versão igual ou menor (sem downgrade); limite de tamanho; troca atômica do executável.

## Configuração (`config.json`)
```json
{ "auto_update_app": true, "update_repo": "RodolfoBrandaOficial/qbshield", "update_pubkey": "" }
```
Trocou o nome do repositório? Ajuste `update_repo`. Para desligar: `"auto_update_app": false`.

## Publicando um release
Crie a tag `vX.Y.Z`; o workflow `release.yml` compila tudo e anexa os pacotes + `SHA256SUMS` ao Release. Os nomes dos pacotes (`qbshield-<versão>-<os>-<arch>.tar.gz|.zip`) são os que o autoatualizador procura.
