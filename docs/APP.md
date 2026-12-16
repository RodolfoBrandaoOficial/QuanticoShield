<!-- QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente -->
# Aplicativo (janela + segundo plano)

> 🌐 **Português** · [English](en/APP.md) · [Español](es/APP.md)

`qbshield app` abre o QuanticoShield como um aplicativo. Por baixo, a proteção roda **em segundo plano** (o mesmo processo do serviço) e a janela é só uma tela dele:

- **Fechar a janela não interrompe nada**: varreduras, proteção em tempo real, agendador e atualização continuam.
- **Abrir de novo continua de onde parou**: se uma análise ainda roda, a tela volta a acompanhá-la; se terminou com ameaças, o resultado reaparece.
- Abrir várias vezes não cria vários processos: a janela se conecta ao que já está rodando.
- `qbshield app --stop` encerra o segundo plano (e o ícone da bandeja).

## Janela e bandeja por sistema

| Sistema | Janela | Ícone de estado | Observações |
|---|---|---|---|
| **Windows** | Edge/Chrome em modo app, sem barras | Bandeja (perto do relógio), com cor de estado | Atalho no Menu Iniciar e na Área de Trabalho. **Minimizar manda para a bandeja** (some da barra de tarefas); duplo clique traz de volta |
| **macOS** | Chrome/Edge/Brave em modo app | Barra de menus: 🟢/🟡/🔴/⚪ + "QS" | `QuanticoShield.app` e `.dmg` (abaixo). Minimiza para o Dock |
| **Linux** | Chrome/Chromium/Edge/Brave em modo app | — (sem bandeja universal) | Entrada "QuanticoShield" no menu de aplicativos. Minimiza para a barra de tarefas. Estado: `qbshield app --action status` |

### Cores do ícone (mesma regra em todos os sistemas)

| Cor | Estado | Quando |
|---|---|---|
| 🟢 Verde | Protegido | proteção em tempo real ligada e nenhuma ameaça pendente |
| 🟡 Amarelo | Atenção | proteção em tempo real desligada |
| 🔴 Vermelho | Crítico | ameaça pendente da última análise ou achado crítico na auditoria (o Windows também avisa com uma notificação) |
| ⚪ Cinza | Parado | o QuanticoShield em segundo plano não responde |

`qbshield app --action status` imprime a mesma palavra (`ok`, `warn`, `crit`, `off`) e serve para scripts.

> No Windows, a janela é a do Edge/Chrome em modo app; o ícone da bandeja esconde essa janela quando você a minimiza (ela continua aberta, só oculta) e a traz de volta ao abrir. Sem Chromium instalado, abre no navegador padrão. Um aplicativo 100% nativo (janela transparente) exige uma biblioteca de janelas (ex.: Wails) com CGO — veja `APP_NATIVO.md`.
>
> No modo app o painel ocupa toda a janela (sem margem escura em volta); uma janela realmente transparente só é possível com janela nativa.
>
> O ícone de bandeja usa só componentes do próprio sistema (PowerShell/WinForms no Windows, `osascript`/JXA no macOS); no Linux não há como fazer isso só com a biblioteca padrão do Go.

## macOS: `QuanticoShield.app` e DMG

1. Baixe `QuanticoShield-<versão>-macOS.dmg` na página de Releases e abra.
2. Arraste **QuanticoShield** para **Applications** (Aplicativos). Ele aparece no Launchpad.
3. Na primeira vez: botão direito no app → **Abrir** → **Abrir** (o app não é notarizado pela Apple). Ou:
   `xattr -dr com.apple.quarantine "/Applications/QuanticoShield.app"`
4. Opcional: Ajustes do Sistema → Privacidade e Segurança → *Acesso Total ao Disco* → adicione o QuanticoShield.

O `.app` leva os binários Intel e Apple Silicon e escolhe o certo. Para gerar você mesmo:

```bash
installers/make-macos-app.sh 1.6.2 caminho/qbshield-amd64 caminho/qbshield-arm64 saida/
# no macOS também cria o .dmg real (hdiutil) e assina de forma ad-hoc
```

O `build.sh` (Linux) gera `QuanticoShield.app`, `QuanticoShield-<v>-macOS-app.zip` e um `.dmg` de compatibilidade (imagem ISO com Rock Ridge). O job `macos-dmg` do GitHub Actions gera o `.dmg` nativo (UDZO) a cada tag `v*`; prefira esse.

## Pastas com muitos itens contaminados

Quando uma pasta tem **mais de 3** itens contaminados, o resultado mostra um cartão por pasta com: **Ver arquivos**, **Abrir pasta** (no gerenciador de arquivos), **Isolar todos** (quarentena criptografada, reversível) e **Apagar pasta inteira…**.

Proteções do "apagar pasta inteira" (só no painel local, nunca pela API remota):
- Antes de ir para a lixeira, os itens contaminados são guardados na quarentena (dá para restaurar).
- Vai para a **lixeira**, não é apagada definitivamente.
- O cliente só informa o índice do cartão; o servidor confere a pasta contra a última varredura.
- Recusa pastas do sistema, a pasta pessoal, credenciais (`~/.ssh`…) e pastas rasas como `/tmp`, `/var/www`, `C:\Users`.
- Se a pasta tem muitos arquivos legítimos (ex.: um site com 40 arquivos limpos e 6 infectados), é preciso **digitar o nome da pasta** para confirmar; nesses casos o recomendado é "Isolar todos".

## Se o macOS reclamar de permissão ("não pode ser verificado", "danificado")

O QuanticoShield é gratuito e não tem o certificado pago da Apple (notarização), então o macOS pede sua autorização uma vez. Faça **uma** destas opções:

1. Dê dois cliques em **Autorizar QuanticoShield.command** (vem no DMG). Ele roda os comandos abaixo e abre a tela de Acesso Total ao Disco.
2. Ou, no Terminal:
   ```bash
   xattr -dr com.apple.quarantine "/Applications/QuanticoShield.app"
   sudo codesign --force --deep --sign - "/Applications/QuanticoShield.app"
   sudo spctl --add --label "QuanticoShield" "/Applications/QuanticoShield.app"
   ```
3. Ou: botão direito no app → **Abrir** → **Abrir**; ou Ajustes do Sistema → Privacidade e Segurança → **Abrir mesmo assim**.

**Acesso Total ao Disco** (para ver todas as pastas) o macOS não permite conceder por comando. Abra a tela certa com
`open "x-apple.systempreferences:com.apple.preference.security?Privacy_AllFiles"`, clique em **+** e escolha o QuanticoShield.

> Se você também instalou o **serviço** como administrador (`install-macos.command`), ele fica com a porta 8765 e outro token. O app detecta isso sozinho e usa uma porta própria do seu usuário (a partir de 8770), sem erro de permissão.

## Windows

1. Extraia `qbshield-<versão>-windows-amd64.zip`.
2. Dê dois cliques em **Instalar-QuanticoShield.bat** (não precisa de administrador): copia para `%LOCALAPPDATA%\QuanticoShield` e cria atalhos no Menu Iniciar e na Área de Trabalho. Ou abra `QuanticoShield.exe` direto, sem instalar.
3. SmartScreen ("O Windows protegeu o computador"): *Mais informações* → *Executar assim mesmo*, ou `Get-ChildItem . | Unblock-File` no PowerShell.

`QuanticoShield.exe` é o aplicativo (sem janela de console; sem argumentos abre o app). `qbshield.exe` é a linha de comando completa. Desinstalar: `Desinstalar-QuanticoShield.bat`.

## Linux

```bash
tar xzf QuanticoShield-<versão>-linux-amd64-app.tar.gz && cd QuanticoShield-*/
./install-app.sh            # instala para o seu usuário, sem sudo
./install-app.sh --remover  # desinstala
```

Cria a entrada **QuanticoShield** no menu de aplicativos (com ícone). Para todos os usuários e serviço: `sudo ./install-linux.sh` ou o `.deb` (que também cria o comando `quanticoshield`). AppImage não é gerado (exige baixar o *runtime* externo, o que o projeto evita para continuar sem dependências).

## Abrir ao ligar o computador

```bash
qbshield app --autostart on    # macOS: LaunchAgent · Linux: ~/.config/autostart · Windows: chave Run do usuário
qbshield app --autostart off
qbshield app --background      # só garante o segundo plano e o ícone, sem abrir a janela
```

## Sons e alertas

O app sintetiza os sons no próprio navegador (Web Audio, sem arquivos): início, passos da análise, concluído, limpeza, aviso e alerta de intrusão. O botão 🔔 no topo liga/desliga (a escolha fica salva). Quando o Guardião ou uma varredura registra algo crítico, o app mostra um aviso e toca o alerta, mesmo em outra página. No terminal, o sino do terminal avisa (tecla `s` silencia).
