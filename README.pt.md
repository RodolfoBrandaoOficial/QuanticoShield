<p align="center"><img src="docs/img/banner.png" alt="QuanticoShield — por QuanticoBit" width="100%"></p>

<p align="center">🌐 <b>Português</b> · <a href="README.md">English</a> · <a href="README.es.md">Español</a></p>

<p align="center">
  <b>Antivírus, auditor de servidor e monitor de SSH / reverse shell em Go puro.</b><br>
  CLI · TUI · painel web e janela de app · API e SDK remotos · Docker · Linux, Windows, macOS e BSD<br>
  <i>Gratuito · feito por Rodolfo Brandão — <a href="https://quanticobit.com">QuanticoBit.com</a></i>
</p>

<p align="center">
  <a href="https://github.com/RodolfoBrandaoOficial/QuanticoShield/actions"><img alt="CI" src="https://img.shields.io/badge/CI-GitHub%20Actions-2b1d6e"></a>
  <img alt="Go" src="https://img.shields.io/badge/Go-1.22%2B-00ADD8">
  <img alt="Dependências" src="https://img.shields.io/badge/depend%C3%AAncias-zero-4be28b">
  <img alt="Plataformas" src="https://img.shields.io/badge/plataformas-linux%20%7C%20windows%20%7C%20macos%20%7C%20bsd-5a4a99">
  <img alt="Idiomas" src="https://img.shields.io/badge/docs-PT%20%7C%20EN%20%7C%20ES-green">
</p>

> Por [**QuanticoBit**](https://www.quanticobit.com) · [rodolfobrandao.com.br](https://rodolfobrandao.com.br)

---

> **Sobre este projeto.** Idealizado, dirigido e publicado por **Rodolfo Brandão ([@RodolfoBrandaoOficial](https://github.com/RodolfoBrandaoOficial) · QuanticoBit)**. O código foi desenvolvido com **assistência de IA (Claude, da Anthropic)** sob a direção dele, com **testes automatizados e revisão de segurança** (veja [SECURITY.md](SECURITY.md)). Disponibilizado **gratuitamente**. Cada arquivo de código leva a assinatura da QuanticoBit.com.

## Sumário
[Por que existe](#por-que-existe) · [Capturas de tela](#capturas-de-tela) · [Início rápido](#início-rápido) · [Recursos](#recursos) · [O que detecta](#o-que-ele-detecta) · [Bases de vírus](#bases-de-vírus-e-licenças) · [Gerência remota, SDK e Docker](#gerência-remota-sdk-e-docker) · [Segurança](#segurança-do-próprio-qb-shield) · [Compilar](#compilar) · [Limitações](#limitações-leia) · [Contribuir](#contribuir) · [Apoie o projeto](#apoie-o-projeto-pix)

Site: **[shield.quanticobit.com](https://shield.quanticobit.com)** · código do site em [`site/`](site/)

📚 **Documentação em outros idiomas / Documentation / Documentación:** [English](README.md) · [Español](README.es.md) · [docs/README.md](docs/README.md)

## Por que existe
Servidores de hospedagem (Apache/Nginx + PHP, aaPanel, cPanel…) são infectados por webshells, mineradores e túneis SSH reversos que antivírus de desktop não enxergam. O QuanticoShield junta, **numa só ferramenta**, a varredura de arquivos (ClamAV + YARA + heurísticas) e a auditoria do sistema (conexões, processos, SSH, persistência), com interface amigável e tudo em **um binário estático sem dependências**.

## Aplicativo
`qbshield app` (ou o atalho/Launchpad) abre a janela do app; a proteção continua em segundo plano ao fechá-la e, ao reabrir, tudo continua de onde parou. Pacotes de app para **macOS** (`.dmg` → Aplicativos), **Windows** (`QuanticoShield.exe` + instalador sem administrador) e **Linux** (`install-app.sh`, sem sudo). Sons, animação 3D na análise e **Guardião de intrusos** em tempo real. Detalhes em [docs/APP.md](docs/APP.md) e [docs/GUARDIAO.md](docs/GUARDIAO.md).

## Capturas de tela
Painel com janela arredondada, botão de ação redondo fixo na base, ilustrações animadas e a **Lupa de Espaço em bolhas**.

<p align="center">
  <img src="docs/img/ui-bandeja.png" width="36%" alt="Painel rápido da bandeja">
</p>

<p align="center">
  <img src="docs/img/ui-desempenho.png" width="32%" alt="Visão geral de desempenho">
  <img src="docs/img/ui-memoria.png" width="32%" alt="Limpeza de memória">
  <img src="docs/img/ui-personalizar.png" width="32%" alt="Personalizar">
</p>

<p align="center">
  <img src="docs/img/ui-pastas-contaminadas.png" width="98%" alt="Pastas com vários itens contaminados">
</p>
<p align="center">
  <img src="docs/img/ui-analise-ao-vivo.png" width="49%" alt="Análise Inteligente ao vivo com globo 3D">
  <img src="docs/img/ui-analise.png" width="49%" alt="Resultado da Análise Inteligente">
  <img src="docs/img/ui-analise-alerta.png" width="49%" alt="Alerta de ameaças">
</p>
<p align="center">
  <img src="docs/img/ui-varredura.png" width="49%" alt="Varredura de malware">
  <img src="docs/img/ui-auditoria.png" width="49%" alt="Auditoria do sistema">
</p>
<p align="center">
  <img src="docs/img/ui-rede.png" width="49%" alt="Rede e conexões">
  <img src="docs/img/ui-quarentena.png" width="49%" alt="Quarentena criptografada">
</p>
<p align="center">
  <img src="docs/img/ui-assistente.png" width="49%" alt="Assistente: saúde do sistema">
  <img src="docs/img/ui-limpeza.png" width="49%" alt="Limpeza do sistema">
</p>
<p align="center">
  <img src="docs/img/ui-lupa.png" width="49%" alt="Lupa de espaço">
  <img src="docs/img/ui-fundo-bau.png" width="49%" alt="Fundo do baú">
</p>
<p align="center">
  <img src="docs/img/ui-desinstalador.png" width="49%" alt="Desinstalador">
  <img src="docs/img/ui-atualizador.png" width="49%" alt="Atualizador">
</p>
<p align="center">
  <img src="docs/img/ui-extensoes.png" width="49%" alt="Extensões do navegador">
  <img src="docs/img/ui-otimizacao.png" width="49%" alt="Otimização (inicialização)">
</p>
<p align="center">
  <img src="docs/img/ui-privacidade.png" width="49%" alt="Privacidade">
  <img src="docs/img/ui-triturador.png" width="49%" alt="Triturador de arquivos">
</p>
<p align="center">
  <img src="docs/img/ui-configuracoes.png" width="49%" alt="Configurações e 2FA">
  <img src="docs/img/ui-2fa-login.png" width="49%" alt="Login com dois fatores">
</p>
<p align="center"><img src="docs/img/ui-guardiao.png" width="70%" alt="Guardião de intrusos: alertas em tempo real"></p>
<p align="center"><img src="docs/img/tui.png" width="48%" alt="Terminal (TUI)"> <img src="docs/img/tui-analise.png" width="48%" alt="Análise Inteligente no terminal"></p>

## Instalar (com serviço, tempo real e atualização automática)
| Sistema | Como |
|---|---|
| **Windows** | extraia o `.zip` → botão direito em `instalar-windows.bat` → *Executar*. (Para gerar um `Setup.exe` use `installers/qbshield.iss` no Inno Setup.) Instala em `Program Files\QBShield`, cria atalho no Menu Iniciar e registra o serviço. |
| **macOS (app)** | abra o `.dmg`, arraste para Aplicativos e dê dois cliques em *Autorizar QuanticoShield.command* (ou veja o passo a passo em [docs/APP.md](docs/APP.md)). |
| **macOS (serviço)** | extraia o `.tar.gz` → dois cliques em `install-macos.command` (pede a senha de administrador). |
| **Windows (app, sem admin)** | extraia `...-windows-amd64.zip` (ou `-arm64` para PCs ARM, `-386` para 32 bits) → `Instalar-QuanticoShield.bat`. Antivírus padrão do Windows: veja [docs/WINDOWS.md](docs/WINDOWS.md). |
| **Linux (app, sem sudo)** | extraia `QuanticoShield-<v>-linux-<arch>-app.tar.gz` → `./install-app.sh`. |
| **Linux** | `sudo ./install-linux.sh`, ou `sudo dpkg -i qbshield_*_amd64.deb` (Debian/Ubuntu). |
| **Docker** | `docker compose up -d` — veja [docs/DOCKER.md](docs/DOCKER.md). |

O serviço mantém o **tempo real** ligado, atualiza as **bases a cada 6 h** e o **próprio programa a cada 24 h** (pelos Releases do GitHub, com SHA-256 verificado e assinatura Ed25519 opcional — [docs/ATUALIZACAO.md](docs/ATUALIZACAO.md)).

## Início rápido
```bash
# 1. baixar as bases de vírus (YARA, IPs maliciosos + ClamAV via freshclam oficial)
qbshield update --freshclam      # (instale antes: brew install clamav / apt install clamav-freshclam)

# 2. varredura
qbshield scan --quick                     # pastas de risco
qbshield scan --full                      # disco inteiro
qbshield scan /www/wwwroot --quarantine   # isola malware confirmado

# 3. sistema: conexões, reverse shell, SSH, processos, persistência
sudo qbshield audit

# 4. interfaces
qbshield tui          # terminal
qbshield ui           # painel web em http://127.0.0.1:8765 (link com token impresso no terminal)

# 5. como serviço (tempo real + agendador + painel)
sudo qbshield service install
```
Instalação detalhada: [docs/INSTALACAO.md](docs/INSTALACAO.md). Códigos de saída: `0` limpo · `1` suspeito/aviso · `2` infectado/crítico · `3` erro.

## Recursos
| | |
|---|---|
| **4 modos de uso** | CLI para scripts/cron, TUI no terminal, painel web local e **janela de app** (`qbshield app`) |
| **Assistente (sem IA)** | nota de saúde 0–100, recomendações priorizadas, comparação com a análise anterior e previsão de quando o disco enche — regras e estatística locais, nada sai da máquina |
| **Ferramentas de manutenção** | lixo do sistema, anexos do Mail, lixeira, **lupa de espaço**, **fundo do baú**, **desinstalador** (com sobras no macOS), atualizador, extensões do navegador, otimização de inicialização, privacidade, **triturador** e manutenção — [docs/FERRAMENTAS.md](docs/FERRAMENTAS.md) |
| **2FA (TOTP)** | Google/Microsoft Authenticator, Authy, 1Password…; códigos de recuperação; redefinição pelo terminal — [docs/DOIS_FATORES.md](docs/DOIS_FATORES.md) |
| **Temas, ordenação e relatório** | seletor de cores 🎨 (verde, azul, roxo…), listas ordenáveis por tamanho/nome/data, tela *Sobre* e **relatório `.log`** do que foi localizado (`qbshield report`) — [docs/RELATORIO.md](docs/RELATORIO.md) |
| **Desempenho e saúde** | memória (limpeza normal e forçada), processos, saúde/ciclos da bateria, erros do sistema, tempo ligado e tela Personalizar (menu, cartões da bandeja, limites de alerta) — veja [docs/DESEMPENHO.md](docs/DESEMPENHO.md) |
| **Guardião de intrusos** | alerta em tempo real de nova porta aberta, chave SSH/usuário novo, reverse shell, força bruta SSH, mudança em arquivos críticos e persistência — [docs/GUARDIAO.md](docs/GUARDIAO.md) |
| **Análise ao vivo + sons** | varredura relâmpago, o que está sendo verificado agora, globo 3D e sons de cada ação (liga/desliga) |
| **Instaladores + autoatualização** | Windows, macOS e Linux (`.deb`); tempo real e atualizações ligados por padrão |
| **Motor de assinaturas** | ClamAV (`.cvd/.cld/.hdb/.hsb/.ndb`), YARA (subconjunto) e hashes MalwareBazaar |
| **Auditoria de servidor** | rede, processos, **SSH/reverse SSH**, cron/systemd/launchd/registro, SUID, `hosts` |
| **Quarentena segura** | AES-256-GCM, sem permissão de execução, restauração controlada |
| **API + SDK** | REST sobre HTTPS (TLS 1.3 + token); SDKs Go e Python; OpenAPI |
| **Docker** | imagem `scratch` não-root, compose, GitHub Actions (binários + GHCR) |
| **Zero dependências** | só a biblioteca padrão do Go; sem CGO; binário estático |
| **Multiplataforma** | linux (amd64/arm64/arm/386/riscv64), windows (amd64/386/arm64), macOS (amd64/arm64), freebsd, openbsd |

<p align="center"><img src="docs/img/arquitetura.png" width="85%" alt="Arquitetura"></p>

## O que ele detecta
**Arquivos** (nunca executa nada do que analisa)
- Hashes MD5/SHA1/SHA256 e padrões de corpo do **ClamAV** (`.cvd`/`.cld`, com verificação do MD5 do cabeçalho).
- **YARA** (subconjunto: strings texto/hex/regex, `nocase/wide/fullword`, `and/or/not`, `N of them`, `at/in`, `filesize`, `uintN`) com ~25 regras internas — webshells PHP/JSP/ASP, mineradores, reverse shells (bash/python/perl/PowerShell), downloaders, loaders — mais as regras da comunidade baixadas por `update`.
- Heurísticas: PHP escondido em outra extensão, nomes típicos de webshell, PHP em pastas de upload/mídia/backups, PE empacotado, ELF em `/tmp`, `.htaccess` com auto-prepend.
- Dentro de **zip, gz e tar** (2 níveis, limites anti-bomba) e lista de permissão para falsos positivos.

**Sistema** (`net`, `proc`, `ssh`, `persist`, `audit`)
- **Rede**: conexões por processo/usuário; shell/`nc`/`socat` conectando para fora (reverse shell); usuário web com conexão de saída; portas de mineração; IPs em listas de reputação; muitos acessos de um mesmo IP (Cloudflare não conta como flood); bancos/Docker/Redis expostos.
- **SSH / reverse SSH**: túneis `ssh -R`/`autossh` ativos, `sshd_config` (root, senha, senha vazia, GatewayPorts, TcpForwarding), `authorized_keys` frouxas/recentes/com `command=` suspeito, força bruta e logins de IPs maliciosos. Veja [docs/SSH_E_REVERSE_SHELL.md](docs/SSH_E_REVERSE_SHELL.md).
- **Processos**: executável em `/tmp`, binário apagado, mineradores, linhas de comando de reverse shell, usuário web com shell, navegador headless como root, CPU alta.
- **Persistência**: cron, systemd, `rc.local`/profile, `ld.so.preload`, UID 0 extra, sudo sem senha p/ usuário web, SUID em pastas de dados; macOS LaunchAgents/Daemons; Windows Run/RunOnce, tarefas agendadas, Inicializar; `hosts` bloqueando antivírus.

## Bases de vírus e licenças
`qbshield sources` gera `sources.json` (editável). Padrão:

| Fonte | Conteúdo | Licença |
|---|---|---|
| ClamAV `main.cvd`, `daily.cvd` | hashes e padrões | GPL-2.0 |
| abuse.ch Feodo Tracker | IPs de botnet | CC0 |
| abuse.ch MalwareBazaar | hashes SHA256 | CC0 — **chave gratuita** em `ABUSECH_AUTH_KEY` |
| abuse.ch SSLBL, ipsum, Binary Defense, blocklist.de, GreenSnow | listas de IPs maliciosos | feeds abertos (GitHub raw / CDNs) |
| Neo23x0 signature-base IOCs | hashes SHA256/MD5 | DRL 1.1 |
| elastic/protections-artifacts | YARA | Elastic License 2.0 (uso local) |

O ClamAV é baixado automaticamente pelo `freshclam` oficial quando ele está instalado (a rede do ClamAV recusa outros clientes com HTTP 403). A chave gratuita do abuse.ch pode ser guardada uma vez com `qbshield update --set-key SUA_CHAVE` (peça em <https://auth.abuse.ch>). As fontes são editáveis em `sources.json` (`qbshield sources`); quem já tem um `sources.json` mantém a lista antiga, então apague-o para receber os novos padrões.
| Emerging Threats, CINS | IPs comprometidos | conforme cada site |
| Neo23x0 signature-base | YARA | Detection Rule License 1.1 |
| ReversingLabs, bartblaze | YARA | MIT |
| Yara-Rules/rules | YARA | GPL-2.0 |

**Nenhuma base vem embutida** (só as regras próprias): o `update` baixa direto das fontes oficiais, por HTTPS. A CDN do ClamAV só atende o `freshclam` (HTTP 403 para outros clientes), então use `qbshield update --freshclam`. Sem internet: `qbshield update --import arquivo.cvd`. Confira as licenças antes de redistribuir as bases. Dados em `/var/lib/qbshield` (root) ou `~/.config/qbshield` / `%AppData%\qbshield`; mude com `QBSHIELD_HOME`.

## Gerência remota, SDK e Docker
**Acesso remoto** (desligado por padrão):
```bash
qbshield daemon --remote 0.0.0.0:8766   # painel + API em HTTPS (TLS 1.3) com token próprio
qbshield token                          # token da API  (token new = rotacionar)
qbshield cert                           # fingerprint SHA-256 do certificado
```
Bloqueio após tentativas inválidas, filtro de IP (`remote_allow_cidrs`) e token separado do painel local. Detalhes: [docs/API.md](docs/API.md) · [docs/openapi.yaml](docs/openapi.yaml).

**SDK Go**
```go
c, _ := client.New("https://servidor:8766", token, client.WithFingerprint(fp))
id, _ := c.StartScan(ctx, "quick", nil)
snap, _ := c.WaitScan(ctx, id, 2*time.Second)
```
**SDK Python**
```python
from qbshield import QBShield
qb = QBShield("https://servidor:8766", token, fingerprint=fp)
for f in qb.audit(): print(f["sev"], f["title"])
```
**Docker**
```bash
docker compose up -d
docker compose exec qbshield /qbshield token
```
Veja [docs/DOCKER.md](docs/DOCKER.md). **GitHub Actions**: CI em Linux/macOS/Windows e release com binários + imagem no GHCR ao criar uma tag `v*`.

## Segurança do próprio QuanticoShield
- Painel local **somente em 127.0.0.1**; o acesso remoto é um listener separado, opt-in, só HTTPS. Token de 256 bits (arquivo `0600`), cookie `HttpOnly/SameSite=Strict`, checagem de `Host` (anti DNS-rebinding) e `Origin` (anti-CSRF), CSP estrita sem scripts/estilos inline.
- O cliente nunca envia caminhos para isolar/restaurar — só IDs validados ou o índice de uma detecção.
- **Quarentena criptografada** (AES-256-GCM), restauração sem sobrescrever e com detecção de adulteração. **Nada é apagado automaticamente.**
- Atualizador: só HTTPS (TLS ≥ 1.2), sem redirecionar para HTTP, limites de tamanho, validação (MD5 do CVD, regras YARA, HTML rejeitado), gravação atômica confinada a `sigs/`.
- **2FA opcional** no painel (TOTP, anti-replay, bloqueio por tentativas); **ações destrutivas das ferramentas só no painel local** — a API remota é somente leitura para elas; apagar/mover usa índices da última análise, nunca caminhos do cliente; arquivos pessoais vão para a **lixeira**.
- Autoatualização: HTTPS só para hosts do GitHub, SHA-256 obrigatório, assinatura Ed25519 opcional, sem downgrade.
- Serviço Linux com `NoNewPrivileges`, `ProtectSystem`, `ProtectHome=read-only`.
- Zero dependências de terceiros. Política de divulgação: [SECURITY.md](SECURITY.md).

## Compilar
```bash
make test        # go vet + testes
make build       # binário local
./build.sh       # todos os sistemas em dist/ (tar.gz/zip + SHA256SUMS)
```
Requer Go 1.22+.

## Limitações (leia)
- **Triturador**: em SSD, APFS, Btrfs e discos com cópia-na-escrita a sobrescrita não garante apagar fisicamente; use criptografia de disco.
- **Desinstalador**: remoção completa (com sobras) no macOS e apt/snap/flatpak no Linux; no Windows mostra o comando oficial do desinstalador.
- **Janela de app**: usa Chrome/Edge/Brave/Chromium em modo aplicativo; não é um app nativo empacotado (veja [docs/APP_NATIVO.md](docs/APP_NATIVO.md)).
- **Não substitui** um antivírus comercial com driver de kernel: o tempo real é por varredura periódica das pastas configuradas, não intercepta a abertura do arquivo.
- ClamAV: suportados hash (`.hdb/.hsb`) e corpo com curingas (`??`, `*`, `{n}`, `{n-m}`); **não** suportados `.mdb/.msb`, alternâncias/nibbles, `.ldb` e `.cdb`. A assinatura digital (DSA) do CVD não é verificada, só o MD5 do cabeçalho.
- YARA: subconjunto; regras com `import`, `for`, `xor`/`base64`, módulos são contadas e ignoradas.
- Sem desempacotar rar/7z/dmg; sem análise dinâmica/sandbox.
- Windows/macOS/BSD: binários compilados mas com testes de execução principalmente em Linux; rede/processos usam `netstat`/`tasklist`/`lsof`/`ps`. Serviço no Windows é tarefa agendada.
- Use junto com atualizações, firewall, backups e menor privilégio.

## Contribuir
Veja [CONTRIBUTING.md](CONTRIBUTING.md). Relatos de falsos positivos (com o hash, nunca o arquivo malicioso) ajudam muito.

## Apoie o projeto (Pix)
O QuanticoShield é feito por um desenvolvedor independente. Se ele te ajudou, considere doar via **Pix** — qualquer valor é bem-vindo:

<p align="center"><img src="docs/img/pix-qr.png" width="260" alt="QR Code Pix"></p>

- **Chave Pix (e-mail):** `rodolfogustavobrandao@outlook.com`
- **Pix copia e cola:**
```
00020126800014BR.GOV.BCB.PIX0133rodolfogustavobrandao@outlook.com0221Doacao QuanticoShield5204000053039865802BR5923RODOLFO GUSTAVO BRANDAO6009SAO PAULO622605224QaVO27lHzckJqSXBzmixf63041A5C
```
Mais detalhes em [docs/DOACAO.md](docs/DOACAO.md). Obrigado! 💜

## Licença
Código do QuanticoShield © [QuanticoBit](https://www.quanticobit.com) — Rodolfo Brandão. Gratuito, sob a **licença MIT** (veja [`LICENSE`](LICENSE)): use, copie, modifique e distribua à vontade, mantendo o aviso de autoria. As bases de terceiros mantêm as licenças de cada fonte.
