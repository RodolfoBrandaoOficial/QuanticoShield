<!-- QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente -->
🌐 **Português** · [English](en/TRAY.md) · [Español](es/TRAY.md)

# Painel rápido da bandeja

Um clique no ícone do QuanticoShield (perto do relógio) abre uma janelinha com a **saúde do computador** num relance, no estilo dos painéis de barra de menus.

![Painel rápido](img/ui-bandeja.png)

## O que mostra
| Cartão | Conteúdo | Botão |
|---|---|---|
| **Saúde** (título) | **Boa**, **Atenção** ou **Crítica**, com o motivo ao passar o mouse sobre o nome do computador | — |
| **Disco** | espaço disponível (fica amarelo abaixo de 10%) | Liberar → Lupa de Espaço |
| **Memória** | uso e pressão (normal / moderada / alta) | Otimizar → Otimização |
| **Bateria** | porcentagem e estado (carregando, carregada, na bateria); em computador de mesa vira "Ligado na tomada" | — |
| **CPU** | carga e temperatura quando o sistema informa (Linux) | — |
| **Rede** | velocidade de envio e recebimento agora | Ver conexões |
| **Proteção** | chave liga/desliga do tempo real e quantas ameaças estão pendentes | — |
| **Recomendação de Hoje** | a primeira regra que vale: ameaça pendente → tempo real desligado → pouco espaço em disco → análise antiga (mais de 7 dias) → tudo em ordem | botão da ação |

As regras são fixas e explicáveis (sem IA): cada aviso diz o motivo.

## Como abrir em cada sistema
- **Windows:** clique **esquerdo** no ícone da bandeja (clique de novo, ou fora da janelinha, para fechar). Clique **direito** abre o menu. A janelinha aparece no canto inferior direito.
- **macOS:** clique no ícone da barra de menus (🟢 QS) abre o painel preso ao ícone; **clique direito** (ou Ctrl+clique) abre o menu.
- **Linux:** não há bandeja padrão sem bibliotecas extras. Use `qbshield app --popover` (ou o item **Painel rápido** do menu de clique direito do atalho no menu de aplicativos). Dá para colocar esse comando num atalho de teclado.

## Observações
- Temperatura: só o Linux entrega sem privilégios; no macOS e no Windows o cartão mostra apenas a carga.
- Os botões que abrem telas (Liberar, Otimizar…) abrem a janela principal do QuanticoShield direto na página certa.
- O painel só conversa com o QuanticoShield local (127.0.0.1) e usa o mesmo token do app; não envia nada para fora.
