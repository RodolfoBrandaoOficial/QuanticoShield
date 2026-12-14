# Contribuindo

1. Faça um fork e crie uma branch (`git checkout -b minha-melhoria`).
2. Rode `make test` (go vet + testes) — precisa passar.
3. **Sem dependências externas**: o projeto usa apenas a biblioteca padrão do Go.
4. Mantenha a interface e mensagens em **português do Brasil**.
5. Mudanças de detecção: inclua teste com amostra *inofensiva* (o EICAR é montado em tempo de execução; nunca commite malware real) e um teste de **falso positivo**.
6. Segurança primeiro: valide entradas, não execute arquivos analisados, não aceite caminhos vindos do cliente na API.
7. Abra o Pull Request descrevendo o problema, a solução e como testar.

## Estrutura
```
cmd/qbshield      CLI
internal/core     motor: assinaturas, YARA, heurísticas, quarentena, atualizador
internal/sysmon   rede, processos, SSH, persistência
internal/daemon   estado, tempo real, agendador
internal/web      painel e API (local e remoto)
internal/tui      interface de terminal
pkg/client        SDK Go    ·  sdk/python  SDK Python
```
