# Desempenho e saúde

Departamento do menu lateral **Desempenho** + tela **Personalizar**. Tudo roda localmente; só leitura, exceto as ações que você clica (limpar memória, encerrar programa).

| Tela | O que mostra / faz |
|---|---|
| **Visão geral** | CPU (carga, temperatura), memória, disco, bateria, rede, tempo ligado, sugestões e os maiores consumidores |
| **Memória** | Uso, cache, livre e swap. **Limpar memória** e **Limpeza forçada** |
| **Processos** | Lista por memória/CPU, filtro por nome, **Encerrar** (com confirmação) |
| **Bateria e energia** | Carga, saúde, ciclos, temperatura, tempo restante |
| **Erros e eventos** | Erros/travamentos recentes do sistema |
| **Personalizar** | Telas do menu, cartões do painel rápido, limites de alerta |

## Limpar memória × Limpeza forçada

- **Normal:** grava dados pendentes e devolve ao sistema o cache de arquivos. Rápida e segura.
- **Forçada:** vai mais fundo (cache completo, memória fragmentada, páginas modificadas e swap, quando há RAM suficiente). Pode deixar o computador mais lento por alguns segundos, pois o cache precisa ser refeito.
- Nenhuma das duas **fecha programas**. Depois da forçada, o painel lista quem mais segura memória e você decide se fecha.
- **Linux:** precisa de root (ou `sudo` sem senha); sem isso o painel avisa. **macOS:** o sistema pede sua senha de administrador (`purge`). **Windows:** a parte funda precisa de administrador; sem ele, reduz a memória dos programas que você pode acessar.
- Cache não é desperdício: o sistema devolve na hora que um programa pede. Limpe quando a memória estiver apertada, não por rotina.

## Terminal

```
qbshield mem                  # uso de memória
qbshield mem clean            # limpeza normal
qbshield mem clean --forced   # limpeza forçada
qbshield top [--cpu] [-n 15]  # maiores consumidores
qbshield battery              # carga, saúde, ciclos
qbshield events [-n 30]       # erros recentes
```

## Personalizar

Salvo na configuração (`prefs`). Configurações e Personalizar nunca podem ser escondidas. Limites: disco (% livre), memória (% em uso), bateria (%), temperatura (°C), dias ligado antes de sugerir reiniciar (0 = nunca) e intervalo de atualização do painel da bandeja (2–60 s). O painel da bandeja e o assistente usam esses mesmos limites.

## Proteções

Processos do sistema, da sua sessão e o próprio QuanticoShield não podem ser encerrados. As ações de limpar/encerrar só funcionam no computador local (recusadas via API remota).
