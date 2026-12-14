<!-- QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente -->
# QuanticoShield no Windows

> 🌐 **Português** · [English](en/WINDOWS.md) · [Español](es/WINDOWS.md)

## Instalar
1. Extraia `qbshield-<versão>-windows-amd64.zip` (ou `-arm64` para PCs com Snapdragon/ARM, `-386` para 32 bits).
2. **Instalar-QuanticoShield.bat** (sem administrador) cria atalhos e instala em `%LOCALAPPDATA%\QuanticoShield`.
3. Para o serviço de sistema (todos os usuários, tempo real mesmo sem login): `install-windows.ps1` como Administrador.

## Bandeja do sistema
O ícone fica ao lado do relógio mesmo com a janela fechada ou minimizada. Menu: **Abrir**, **Análise rápida agora**, **Ligar/desligar tempo real**, **Salvar relatório (.log)**, **Sobre (QuanticoBit · Rodolfo Brandão)** e **Encerrar**. Duplo clique abre o app.

## Tornar o QuanticoShield o antivírus padrão (como o Avast)?
**Hoje não é possível por um programa gratuito e independente, e isto não é uma limitação do código.** O Windows só entrega o papel de antivírus principal (e coloca o Microsoft Defender em modo passivo) a produtos **registrados na Central de Segurança do Windows**, e esse registro é restrito pela Microsoft a fabricantes aprovados no **Microsoft Virus Initiative (MVI)**, com serviço antimalware protegido e driver ELAM assinados pela Microsoft, além de testes independentes de detecção. É por isso que Avast, Kaspersky, ESET etc. conseguem; um app comum não.

Forjar esse registro ou desligar o Defender por trás do usuário é exatamente o que malware faz, então o QuanticoShield **não faz isso**. O que ele faz:
- **Convive com o Defender**: os dois ficam ativos (o QuanticoShield não usa driver e não deixa o PC mais lento).
- Mostra em **Sobre** a situação da Segurança do Windows (antivírus registrados e estado do Defender).

**Caminho oficial, se a QuanticoBit quiser ser antivírus padrão no futuro:** (1) candidatar-se ao MVI; (2) escrever um serviço protegido e um driver ELAM (exige C/C++ e assinatura EV); (3) passar em testes independentes (AV-TEST, AV-Comparatives, SE Labs). É um projeto de vários meses e custos próprios, separado deste código.

## SmartScreen
"O Windows protegeu o computador": *Mais informações* → *Executar assim mesmo*, ou `Get-ChildItem . | Unblock-File`. Assinar o `.exe` com certificado de código (EV) remove o aviso.

## Ícone na bandeja (perto do relógio)

O QuanticoShield coloca um ícone na área de notificação que **muda de cor**: verde = protegido, amarelo = atenção (tempo real desligado), vermelho = ameaça pendente, cinza = parado. Ao **minimizar** a janela do app ela vai para a bandeja e a proteção segue ativa; **duplo clique** no ícone abre de novo. Pelo menu do ícone você roda a análise rápida, liga/desliga o tempo real, salva o relatório `.log` ou encerra tudo. Se o Windows esconder o ícone na setinha `^`, arraste-o para a barra. Tudo isso usa só o PowerShell que já vem no Windows — nada é instalado.
