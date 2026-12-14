<!-- QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente -->
# Além do terminal e do navegador: janela de app e app nativo

> 🌐 **Português** · [English](en/NATIVE_APP.md) · [Español](es/NATIVE_APP.md)

| Opção | Estado | Como |
|---|---|---|
| CLI / TUI | pronto | `qbshield scan`, `qbshield tui` |
| Painel web | pronto | `qbshield ui` |
| **Janela de aplicativo** | pronto | `qbshield app` — abre o painel sem barras do navegador (Chrome/Edge/Brave/Chromium em modo `--app`); o instalador do Windows cria o atalho no Menu Iniciar |
| **App nativo empacotado** (`.app`, `.exe` com janela própria, Dock/bandeja) | **roteiro** | veja abaixo |

## Por que o app nativo ainda não vem pronto
Janelas nativas em Go exigem bibliotecas de terceiros (Wails, Fyne) e, no macOS, compilar com CGO/Xcode. O QuanticoShield é deliberadamente **sem dependências e sem CGO** (um binário estático para todos os sistemas), e o build de macOS/Windows nativos precisa ser feito nesses próprios sistemas.

## Como fazer (caminho recomendado: Wails)
O painel é só HTML/JS servido por `127.0.0.1`, então um *shell* nativo é fino:
1. `go install github.com/wailsapp/wails/v2/cmd/wails@latest` e `wails init -n qbshield-app -t vanilla`.
2. Faça a janela abrir `http://127.0.0.1:8765/?t=<token de web.token>` (o app inicia/usa o serviço `qbshield daemon`).
3. `wails build` no macOS (gera `.app`), no Windows (`.exe`) e no Linux.
Tauri (Rust) ou Electron também funcionam com a mesma ideia. Se quiser, esse projeto-casca pode virar um repositório separado (`qbshield-app`) para manter o núcleo sem dependências.
