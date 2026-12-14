<!-- QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente -->
# Guardião de intrusos

> 🌐 **Português** · [English](en/GUARDIAN.md) · [Español](es/GUARDIAN.md)

Roda junto com a **proteção em tempo real** (ligue em *Tempo Real* ou tecla `4` no terminal). A cada 20 s compara o estado do sistema com o anterior e avisa **só do que mudou**. É **somente leitura**: nunca bloqueia nem apaga nada sozinho; sugere o comando (ex.: `sudo ufw deny from IP`) e você decide.

| Monitor | O que vigia | Nível |
|---|---|---|
| Processos suspeitos | mineradores, reverse shells (`bash -i >&`, `nc -e`, baixa-e-executa), execução a partir de `/tmp`, usuário web com shell | CRIT/WARN |
| Conexões e portas | IPs de listas de abuso, excesso de conexões, portas incomuns | CRIT/WARN |
| Novas portas abertas | qualquer porta que passou a escutar depois do início | CRIT se exposta (0.0.0.0), WARN se local |
| Arquivos críticos | `authorized_keys`, sudoers, `ld.so.preload`, passwd, hosts, sshd_config, LaunchAgents/Daemons, rc.local, pasta Inicializar (SHA-256) | CRIT |
| Novos usuários | conta criada ou com UID 0 | CRIT |
| Força bruta e logins SSH | ≥ 8 falhas por IP em 10 min; novos logins (WARN se root) — Linux (`auth.log`/`secure`) | CRIT/WARN |
| Persistência | cron, systemd, launchd, itens de início | WARN |

- Alertas aparecem em **Tempo Real → Alertas ao vivo**, como aviso com som em qualquer página do app, no terminal (tecla `g`) e em `GET /api/guard`.
- O mesmo alerta não se repete por 6 h.
- A primeira passada só cria a linha de base (não alerta pelo que já existia).

Limites: validado em Linux. Em macOS/Windows os mesmos monitores compilam e rodam, mas a leitura de logins SSH e de usuários depende de arquivos do Linux; lá a cobertura é de processos, rede, portas, persistência e arquivos críticos do sistema.
