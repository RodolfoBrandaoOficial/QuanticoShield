<!-- QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente -->
# Ferramentas de manutenção

> 🌐 **Português** · [English](en/TOOLS.md) · [Español](es/TOOLS.md)

Disponíveis no painel (menu lateral) e na CLI: `qbshield tools <ferramenta>`.

| Ferramenta | O que faz | Segurança |
|---|---|---|
| **Sistema / Mail / Lixeira** (`tools junk`) | mede e limpa caches, logs rotacionados, temporários antigos, anexos do Mail (macOS), lixeira | só pastas fixas por sistema (lista permitida), nunca segue links simbólicos, só arquivos do próprio usuário em `/tmp` |
| **Lupa de espaço** (`tools space [PASTA]`) | tamanho de cada pasta/arquivo, navegando pastas | somente leitura |
| **Fundo do baú** (`tools large --mb 100 --days 90`) | arquivos grandes e antigos | o que você escolhe vai para a **lixeira** (recuperável) |
| **Desinstalador** (`tools apps`) | lista apps; macOS: move o `.app` + sobras de `~/Library` para a lixeira; Linux: apt/snap/flatpak | apps `com.apple.*` protegidos; apt só remove se **simulação** (`apt-get -s`) mostrar exatamente 1 pacote; nomes validados por regex |
| **Atualizador** (`tools updates`) | lista o que está desatualizado (brew, softwareupdate, apt, snap, flatpak, winget) e o comando | só consulta; nunca instala sozinho |
| **Extensões** (`tools extensions`) | lê extensões do Chrome/Edge/Brave/Chromium/Firefox e marca permissões amplas | somente leitura |
| **Otimização** (`tools startup`) | itens que iniciam com o sistema; desativa/ativa os do usuário | reversível (arquivo renomeado para `.qbdisabled`) |
| **Privacidade** (`tools privacy`) | cache, cookies e histórico dos navegadores | recusa se o navegador estiver aberto |
| **Triturador** (`tools shred ARQUIVO`) | sobrescreve com dados aleatórios e remove | recusa pastas do sistema, `~/.ssh`, links; aviso sobre SSD/APFS |
| **Manutenção** (`tools maint [ID]`) | DNS, Spotlight, periodic, journal, apt clean, fstrim, sfc… | lista **fixa** de comandos; o cliente só escolhe o ID |

## Regras de segurança
1. Ações destrutivas **só no painel/CLI local**. Pela API remota (HTTPS+token) essas rotas respondem `403`; as de leitura funcionam.
2. O painel nunca envia caminhos para apagar: manda **índices/IDs** da última análise (o servidor guarda a lista).
3. Arquivos pessoais → **lixeira**. Só caches/temporários conhecidos são apagados de vez.
4. Proibido tocar em: pasta pessoal inteira, diretórios do sistema, `~/.ssh`, `~/.gnupg`, Keychains, dados do próprio QuanticoShield.

## Assistente (sem IA)
Página **Assistente**: pontua a saúde (0–100) com regras ponderadas (ameaças, achados críticos, tempo real, bases desatualizadas, 2FA, extensões arriscadas, disco, lixo, itens de inicialização), ordena as recomendações por prioridade, compara com a análise anterior e prevê o enchimento do disco por regressão linear do histórico (`insights.json`). **Não usa IA e nada sai da sua máquina.**
