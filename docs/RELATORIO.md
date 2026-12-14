<!-- QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente -->
# Relatório `.log` (para enviar a quem está ajudando)

> 🌐 **Português** · [English](en/REPORT.md) · [Español](es/REPORT.md)

O relatório junta, em texto puro, **o que o QuanticoShield localizou**: dados da máquina, última varredura (cada ameaça com caminho, motor, tamanho e SHA-256), auditoria (rede, processos, SSH, persistência), alertas do guardião, quarentena e a situação da Segurança do Windows. **Não contém tokens, senhas nem o conteúdo dos arquivos.**

Como gerar:

| Onde | Como |
|---|---|
| App | **Configurações**, **Histórico**, **Sobre** ou na tela de resultados da varredura: botão **⬇ Baixar relatório (.log)** |
| Bandeja / barra de menus | *Salvar relatório (.log) em Downloads* (abre a pasta com o arquivo) |
| Terminal | `qbshield report` (ou `qbshield report -o meu.log`) — roda a auditoria antes; `--audit=false` pula |
| API | `GET /api/report` (autenticado) — baixa o `.log` |

Revise o arquivo antes de compartilhar: ele mostra nomes de pastas e de usuários da máquina.
