# Changelog

## 1.6.2
- **Pix atualizado:** a chave Pix passou a ser `rodolfogustavobrandao@outlook.com` (com "o" no final), com o novo "copia e cola" (nome RODOLFO GUSTAVO BRANDAO, São Paulo) e o QR Code regenerado e conferido. Atualizado no README (EN/PT/ES), docs de doação, site, tela Sobre e SECURITY.md.

## 1.6.1
- **Atualização das bases mais inteligente:** se o `freshclam` oficial estiver instalado, `qbshield update` (e o serviço) já baixam o ClamAV por ele; se não estiver, o ClamAV aparece como aviso com o comando de instalação, não mais como erro HTTP 403.
- **Chave do abuse.ch:** `qbshield update --set-key SUA_CHAVE` guarda a chave (arquivo 0600) para o serviço e o app, sem precisar de variável de ambiente.
- **Mais fontes:** IPs (abuse.ch SSLBL, ipsum, Binary Defense, blocklist.de, GreenSnow), hashes (IOCs do signature-base) e regras YARA (elastic/protections-artifacts). Quem já tem `sources.json` mantém a lista; apague-o para receber os padrões novos.

## 1.6.0
- **Novo departamento "Desempenho e saúde"** no menu lateral, cada coisa na sua tela:
  - **Visão geral:** processador (+ carga e temperatura), memória, disco, bateria, rede, tempo ligado, sugestões e os 5 programas que mais consomem.
  - **Memória:** barras de uso/cache/livre/swap, **Limpar memória** e **Limpeza forçada** (mais funda: cache completo, páginas modificadas e swap). Mostra antes/depois, o que foi feito passo a passo e quais programas mais seguram memória, com "Fechar" opcional. Nenhum programa é fechado sozinho.
  - **Processos:** lista filtrável, por memória ou processador; "Encerrar" com confirmação (e oferta de forçar); processos do sistema, da sessão e o próprio QuanticoShield são protegidos.
  - **Bateria e energia:** carga, saúde (% da capacidade original), ciclos, temperatura, tempo restante e dicas.
  - **Erros e eventos:** erros, falhas e travamentos recentes do sistema (journal/syslog, relatórios de falha do macOS, Visualizador de Eventos do Windows), só leitura.
- **Personalizar:** escolha quais telas aparecem no menu, quais cartões aparecem no painel rápido da bandeja (e em que ordem) e os limites de alerta (disco, memória, bateria, temperatura, dias ligado, atualização do painel). Botão "Restaurar padrão".
- **Terminal:** `qbshield mem`, `mem clean [--forced]`, `top [--cpu] [-n]`, `battery`, `events`.
- **Bandeja:** "Limpar memória" no menu (Windows, macOS e Linux via painel) e botão "Limpar" no cartão de memória do painel rápido.
- Testes novos para preferências, APIs de desempenho, recusa de encerrar processos protegidos e para o painel rápido seguir as preferências.

## 1.5.4
- **Painel rápido da bandeja** (estilo CleanMyMac): um clique no ícone abre uma janelinha com a saúde do computador (Boa / Atenção / Crítica), disco, memória, bateria, CPU (+ temperatura no Linux), velocidade da rede, chave do tempo real e a **Recomendação de Hoje**, com botões que abrem a janela principal direto na página certa. Windows: clique esquerdo no ícone; macOS: popover preso ao ícone da barra de menus (clique direito = menu); Linux: `qbshield app --popover` (e item "Painel rápido" no atalho). Novo `/api/health`. Guia: [docs/BANDEJA.md](docs/BANDEJA.md) (+ EN/ES).
- Janela principal aceita `?page=` para abrir numa tela específica.

## 1.5.3
- **Endereço do GitHub corrigido em todo o projeto:** o usuário é `RodolfoBrandaoOficial` (com dois "o") e o repositório é `QuanticoShield`: <https://github.com/RodolfoBrandaoOficial/QuanticoShield>. O nome do usuário errado (`RodolfoBrandaOficial`) aparecia na tela Sobre, no relatório `.log`, no `LICENSE`, no cabeçalho dos arquivos e na documentação; tudo foi corrigido.
- A atualização automática também migra configs que apontavam para `RodolfoBrandaoOficial/qbshield` (nome de repositório errado) para o repositório oficial.

## 1.5.2
- **O GitHub agora abre em inglês:** `README.md` é o inglês; o português virou `README.pt.md` (o espanhol continua `README.es.md`) e o índice `docs/README.md` lista o inglês primeiro.
- **Menos falsos positivos** (revisão de um relatório real no macOS, onde ~168 alertas eram falsos):
  - Código-fonte (`.go`), regras (`.yar`/`.yara`) e documentação (`.md`) não geram mais alerta de YARA — o próprio QuanticoShield (e qualquer ferramenta de segurança) guarda exemplos de malware nesses arquivos.
  - Regras genéricas da comunidade não são mais aplicadas a mídia e dados (`.mov`, `.m4v`, `.jpg`, `.strings`, modelos…) nem a programas dentro de `/Applications/*.app`, `/System` e pastas do Windows/Program Files. Hash, ClamAV e as regras próprias continuam valendo em todo lugar.
  - Regras que só identificam o tipo do arquivo (`is__osx`…) ou indícios fracos (`possible_*`) deixam de aparecer como detecção.
  - Achados dentro de `.dmg`/`.iso`/`.pkg`/`.deb` viram "suspeito", não "malware", com a explicação de que o instalador contém outro programa.
  - Guardião (macOS): serviços da Apple como `rapportd` (AirDrop/Handoff), `sharingd` e `ControlCenter` não disparam mais "nova porta aberta".
  - Auditoria (macOS): caminhos de log (`StandardOutPath`/`StandardErrorPath`) em `/tmp` dentro de um `.plist` não contam mais como "comando suspeito".
  - Testes de regressão em `internal/core/fp_test.go` (a webshell `.php` continua sendo detectada).

## 1.5.1
- **Autoatualização corrigida e ligada por padrão.** O repositório padrão agora é `RodolfoBrandaoOficial/QuanticoShield` (configs antigas migram sozinhas) e o programa procura versões novas no GitHub a cada 24 h, instala só se o SHA-256 do pacote bater com o `SHA256SUMS` do mesmo release e reinicia sozinho.
- **Windows:** a atualização agora troca `QuanticoShield.exe` (janela, sem console) e `qbshield.exe` (linha de comando) cada um pelo seu arquivo — antes poderia trocar o app pela versão com console e trazer de volta as telas pretas.
- **macOS:** o `.app` assinado não se atualiza sozinho (trocar o executável invalida a assinatura); o app avisa que há versão nova e basta baixar o `.dmg`.
- Reinício após atualizar funciona em todos os sistemas (o novo processo espera a porta ser liberada).
- **Documentação em 3 idiomas** (português, inglês e espanhol): `README.md` (EN), `README.pt.md`, `README.es.md` e todos os guias em `docs/` (PT), `docs/en/` e `docs/es/`, com seletor de idioma no topo e índice em [docs/README.md](docs/README.md). A interface do app continua em português.
- Novo guia [docs/PUBLICAR.md](docs/PUBLICAR.md): subir o projeto (com as imagens), criar o release e onde vai o `SHA256SUMS`.

## 1.5.0
- **Ícone novo, com fundo branco** (quadrado arredondado branco + Q roxo) em todo lugar: janela do app, aba/favicon, Dock e Launchpad do macOS (`.icns`), `.deb`/menu do Linux, site e **dentro do próprio `QuanticoShield.exe`** (recurso de ícone embutido, vale para amd64, arm64 e 386 — aparece no Explorer, na barra de tarefas e nos atalhos). Gerador: `installers/make_icons.py`; recurso do Windows: `installers/make_winres.py`.
- **Bandeja do Windows (perto do relógio) com ícone de estado**: 🟢 verde = protegido · 🟡 amarelo = atenção (tempo real desligado) · 🔴 vermelho = ameaça pendente / achado crítico · ⚪ cinza = parado. Atualiza sozinho a cada ~6 s, mostra o estado no balão ao passar o mouse e avisa com uma notificação quando surge uma ameaça. Menu: abrir, análise rápida, tempo real (com ✔), relatório `.log`, sobre e sair.
- **Minimizar vai para a bandeja (Windows)**: ao minimizar a janela do app ela some da barra de tarefas e continua protegendo; duplo clique no ícone (ou *Abrir*) traz de volta.
- **Menu do macOS** com a mesma regra de cores (🟢🟡🔴⚪ ao lado de "QS") e o estado por extenso no topo do menu. Novo `qbshield app --action status` imprime `ok|warn|crit|off` (útil também em scripts).
- Corrigido: as ações da bandeja do Windows (análise, tempo real, relatório) agora falam direto com a API local, em vez de depender da saída do `.exe` gráfico, que nunca chegava; e os acentos do menu não aparecem mais quebrados.
- **Linux**: não existe bandeja universal sem bibliotecas externas; o app continua pelo menu de aplicativos, com o ícone novo, e o estado fica em `qbshield app --action status`.

## 1.4.1
- **Windows: fim das telas pretas piscando.** Todo subprocesso auxiliar (`netstat`, `tasklist`, `powershell`, `reg`, `schtasks`…) agora nasce sem janela de console (`CREATE_NO_WINDOW`) por meio do novo pacote `internal/proc`; o app e o serviço em segundo plano também passam a rodar com console invisível, de modo que nada que eles iniciem abre janela. Um teste automático impede o uso direto de `exec.Command` no código. macOS e Linux não mudam (não havia janelas, só o mesmo caminho de código).

## 1.4.0
- **Novo nome: QuanticoShield** (o comando continua `qbshield`, por compatibilidade com scripts, serviço e autoatualização).
- **Guardião de intrusos em tempo real** (somente leitura, a cada 20 s, avisa só do que mudou): processos suspeitos e reverse shells, conexões e IPs maliciosos, **novas portas abertas** (crítico se expostas à rede), integridade de arquivos críticos (`authorized_keys`, sudoers, `ld.so.preload`, passwd, LaunchAgents…), **novos usuários / UID 0**, **força bruta e logins SSH**, e persistência (cron, systemd, launchd, Inicializar). Painel em *Tempo Real*, API `/api/guard`, tecla `g` no terminal — [docs/GUARDIAO.md](docs/GUARDIAO.md).
- **Análise Inteligente rápida e ao vivo**: varredura relâmpago (só pontos de instalação de malware, no máximo 25 s) + verificações rápidas de processos, rede, persistência, início/extensões, lixo e proteção. Mostra **o que está verificando agora**, lista com giro → ✔/⚠, barra de progresso e um **globo 3D animado**.
- **Sons** sintetizados (sem arquivos de áudio): início, passos, concluído, limpeza, aviso e alerta de intrusão; botão 🔔 liga/desliga. No terminal, o sino (`\a`) avisa alertas novos.
- **Alertas ao vivo** no app: toast + som quando o guardião ou uma varredura registra algo crítico.
- **Terminal (TUI) renovado**: tela sem piscar com relógio/CPU/RAM/alertas ao vivo, Análise Inteligente animada, painel do Guardião, sons (tecla `s`).
- **macOS — erro de permissão**: se já existe um serviço de outro usuário (root) ocupando a porta, o app usa uma porta própria em vez de falhar com token recusado. Novo `Autorizar QuanticoShield.command` no DMG e comandos de confiança (`xattr`, `codesign`, `spctl`) no LEIA-ME.
- **Aplicativos para Windows e Linux** (além do macOS): `QuanticoShield.exe` (sem janela de console) + instalador por usuário sem administrador; `QuanticoShield-<v>-linux-<arch>-app.tar.gz` com `install-app.sh` (menu de aplicativos, ícone, sem sudo).
- `qbshield app --background` e `qbshield app --autostart on|off` (LaunchAgent / `~/.config/autostart` / chave Run do usuário).
- **Relatório `.log`** do que foi localizado: botão no app, bandeja, `qbshield report` e `GET /api/report` ([docs/RELATORIO.md](docs/RELATORIO.md)).
- **Temas de cor** (🎨 no topo): Automático, Verde, Azul, Roxo, Laranja, Rosa, Vermelho e Grafite; a escolha fica salva.
- **Ordenar listas** por tamanho, nome, data e caminho: ameaças e pastas contaminadas, Quarentena, Fundo do Baú, Desinstalador e Itens de Início.
- **Tela Sobre**: desenvolvido por QuanticoBit · Rodolfo Brandão (RodolfoBrandaoOficial), versão, licença, sites, dados da máquina, bases e Segurança do Windows; créditos também na barra lateral e no menu da bandeja. `qbshield about`.
- **Bandeja** (Windows e macOS) com Análise rápida, tempo real, relatório e Sobre (`qbshield app --action flash|realtime|report|about`).
- **Windows ARM64** e 32 bits incluem `QuanticoShield.exe` (aplicativo). Antivírus padrão do Windows: veja a explicação honesta em [docs/WINDOWS.md](docs/WINDOWS.md).
- Licença **MIT** e `.gitignore` completo (segredos, dados locais, binários).
- `qbshield scan` aceita o modo `flash`; `.deb` ganha o comando `quanticoshield`.

## 1.3.0
- **Aplicativo de verdade**: `qbshield app` inicia a proteção em segundo plano e abre só uma janela. Fechar a janela não interrompe nada e abrir de novo continua de onde parou (análise em andamento ou resultado pendente). `qbshield app --stop` encerra.
- **Ícone na bandeja** (Windows) e na **barra de menus** (macOS): Abrir / Encerrar. Modo janela ocupa toda a tela (sem margem escura em volta).
- **macOS**: `QuanticoShield.app` (Intel + Apple Silicon, com ícone) e `.dmg` com atalho para Aplicativos; job `macos-dmg` no GitHub Actions gera o DMG nativo. Linux: entrada no menu de aplicativos (`.deb` e instalador). Windows: atalhos no Menu Iniciar e Área de Trabalho.
- **Pastas contaminadas**: mais de 3 itens na mesma pasta viram um cartão com Ver arquivos, Abrir pasta, Isolar todos e Apagar pasta inteira (com quarentena prévia, lixeira, e confirmação por nome quando a pasta tem muitos arquivos limpos).
- Remoção de Malware reabre mostrando o último resultado com ameaças.

## 1.2.0
- **Novo design** inspirado nos limpadores de sistema modernos: janela com bordas arredondadas, barra lateral de vidro, tema de cor por página e transições animadas.
- **Botão de ação redondo fixo na base** (Analisar / Executar / Parar / Remover / Limpar): sempre inteiro e visível, nunca mais flutuando sobre o conteúdo nem cortado. Durante a ação o anel gira; mostra contador ao lado (ex.: tamanho selecionado).
- **Telas de introdução** com ilustração grande animada (círculo, retângulo arredondado, octógono, triângulo) e lista de benefícios.
- **Lupa de Espaço com bolhas**: círculo central da pasta atual e bolhas proporcionais ao tamanho; passe o mouse para ver detalhes, clique para entrar na pasta; navegação voltar/avançar, lista ao lado e barra de uso do disco.
- **Análise Inteligente** em etapas: analisa (lixo + malware + inicialização) → "Veja o que foi encontrado" com 3 colunas (Limpeza, Proteção, Velocidade) → "Executar" → "Limpando o Sistema…".
- Listas com filtros laterais e busca (Fundo do Baú por tipo e tamanho; Desinstalador; Itens de Início).
- `/api/system` passa a informar `disk_total` e `disk_free`.
- Respeita `prefers-reduced-motion`. Continua sem JavaScript/CSS inline (CSP estrita).

## 1.1.0
- **Correção importante**: regras YARA com `nocase` podiam causar `panic: index out of range` em arquivos com bytes inválidos em UTF-8 (derrubava o `qbshield ui` no macOS). Agora a conversão é só ASCII, o índice é validado e cada arquivo é analisado com `recover` (um arquivo malformado nunca derruba o antivírus).
- **Assistente** (sem IA): nota de saúde, recomendações priorizadas, comparação com a análise anterior, previsão de disco por regressão linear.
- **Ferramentas**: lixo do sistema, anexos do Mail, lixeira, lupa de espaço, fundo do baú, desinstalador, atualizador, extensões, otimização, privacidade, triturador e manutenção (CLI `qbshield tools` + painel + API).
- **2FA (TOTP)** no painel, com códigos de recuperação; `qbshield 2fa setup|status|reset|recovery|disable`.
- `qbshield app`: painel em janela própria de aplicativo.
- **Instaladores** (Windows, macOS, Linux/.deb) e **atualização automática** do programa (`qbshield selfupdate`, SHA-256 + Ed25519 opcional, `qbshield sign`).
- Sidebar redesenhada (Limpeza, Proteção, Velocidade, Aplicativos, Arquivos).
- Assinatura QuanticoBit.com em todos os arquivos de código.

## 1.0.2
- `qbshield update --freshclam`: baixa as bases ClamAV pelo freshclam oficial (a CDN recusa outros clientes com HTTP 403) e mensagem de erro clara.

## 1.0.1
- Nova regra YARA `QB_PHP_Disable_Functions_Bypass`: detecta exploits de fuga do `disable_functions` / sandbox escape do PHP (ex.: TimeAfterFree) como **malware**.
- Heurística: PHP dentro de `public/storage` passa a ser suspeito.
- Logo com fundo transparente no painel, login e imagens.

## 1.0.0
- Motor de arquivos: ClamAV (hash/corpo), YARA (subconjunto), heurísticas, zip/gz/tar.
- Auditoria de rede, processos, SSH/reverse SSH e persistência (Linux, macOS, Windows).
- CLI, TUI e painel web local; tempo real por varredura periódica; agendador.
- Quarentena AES-256-GCM.
- Acesso remoto HTTPS (TLS 1.3) + token; SDKs Go e Python; OpenAPI.
- Docker, docker-compose, GitHub Actions (CI e release).
- Builds para linux, windows, macOS, freebsd e openbsd.
