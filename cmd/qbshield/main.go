// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

// QuanticoShield — antivírus, monitor de rede/SSH e auditoria de servidor em Go puro.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/exec"
	"os/signal"
	"quanticobit.com/qbshield/internal/proc"
	"runtime"
	"strconv"
	"strings"
	"syscall"
	"time"

	"quanticobit.com/qbshield/internal/core"
	"quanticobit.com/qbshield/internal/daemon"
	"quanticobit.com/qbshield/internal/sysmon"
	"quanticobit.com/qbshield/internal/tui"
	"quanticobit.com/qbshield/internal/web"
)

const usage = `QuanticoShield %s — antivírus completo (CLI, TUI e painel web local)

USO:  qbshield <comando> [opções]

PROTEÇÃO
  report [-o arquivo.log]               gera o relatório .log do que foi localizado (para enviar a quem ajuda)
  about                                 versão, desenvolvedor, licença e dados
  scan [--flash|--quick|--full] [caminhos...]   varre arquivos (nunca executa nada)
        --json  saída JSON     --quarantine  isola malware confirmado
  selftest                              testa o motor com o arquivo EICAR (gerado em memória)
  quarantine list|restore ID|delete ID  gerencia a quarentena
  update [--freshclam] [--import ARQUIVO] [--set-key CHAVE]  baixa as bases (YARA, IPs, hashes; ClamAV via freshclam se instalado); --set-key guarda a chave grátis do abuse.ch
  sources                               mostra/gera sources.json (fontes de assinaturas editáveis)

SISTEMA
  net        conexões estabelecidas, portas abertas, reverse shell, mineradores, IPs maliciosos
  proc       processos suspeitos (temporários, binário apagado, mineradores, túnel SSH)
  ssh        auditoria SSH: sshd_config, authorized_keys, túneis reversos, força bruta
  persist    cron/systemd/launchd/registro, hosts, ld.so.preload, SUID fora do lugar
  audit      tudo acima de uma vez (--json disponível)

DESEMPENHO E SAÚDE
  mem                                   uso de memória (RAM, cache, swap)
  mem clean [--forced]                  libera memória (a forçada vai mais fundo); nunca fecha programas
  top [--cpu] [-n 15]                   programas que mais consomem memória (ou processador)
  battery                               carga, saúde, ciclos, temperatura e tempo restante
  events [-n 30]                        erros e travamentos recentes registrados pelo sistema

FERRAMENTAS (estilo "limpador de Mac": limpeza, lupa de espaço, desinstalador, privacidade…)
  tools ...  qbshield tools  (sem argumentos lista tudo)

ATUALIZAÇÃO DO PROGRAMA
  selfupdate [--check]   baixa a versão nova do GitHub Releases (SHA-256 verificado; assinatura Ed25519 se configurada)
  (o serviço atualiza sozinho a cada 24 h quando "auto_update_app": true — os instaladores já ligam isso)

SEGURANÇA DO PAINEL
  2fa status|setup|reset|recovery|disable   autenticação em dois fatores (TOTP); 'reset' redefine pelo terminal

INTERFACES
  app        painel em janela própria de aplicativo (Chrome/Edge/Brave/Chromium em modo --app)
  tui        painel no terminal
  ui         painel web local (127.0.0.1) + monitoramento — imprime o link com token
  daemon     serviço em segundo plano (tempo real, agendador, painel web)
  service install|uninstall|start|stop|status   instala como serviço do sistema

ACESSO REMOTO (desligado por padrão; HTTPS TLS 1.3 + token próprio)
  daemon --remote 0.0.0.0:8766          habilita painel/API remotos (ou remote_addr no config.json)
  token [new]                           mostra/gera o token da API remota (api.token)
  cert                                  mostra o caminho e a impressão digital SHA-256 do certificado

SAÍDA: 0 limpo · 1 suspeito · 2 infectado/crítico · 3 erro
`

func main() {
	if len(os.Args) < 2 && runtime.GOOS == "windows" {
		// duplo clique em QuanticoShield.exe: abre o aplicativo (o CLI continua igual quando há argumentos)
		os.Exit(cmdApp(nil))
	}
	if len(os.Args) < 2 {
		fmt.Printf(usage, core.Version)
		os.Exit(0)
	}
	cmd, args := os.Args[1], os.Args[2:]
	var code int
	switch cmd {
	case "scan":
		code = cmdScan(args)
	case "selftest":
		code = cmdSelftest()
	case "quarantine", "q":
		code = cmdQuarantine(args)
	case "update":
		code = cmdUpdate(args)
	case "sources":
		code = cmdSources()
	case "net", "proc", "ssh", "persist", "audit":
		code = cmdAudit(cmd, args)
	case "selfupdate":
		code = cmdSelfUpdate(args)
	case "sign":
		code = cmdSign(args)
	case "tools":
		code = cmdTools(args)
	case "2fa":
		code = cmdTwoFA(args)
	case "report":
		code = cmdReport(args)
	case "mem", "memoria":
		code = cmdMem(args)
	case "top":
		code = cmdTop(args)
	case "battery", "bateria":
		code = cmdBattery()
	case "events", "eventos":
		code = cmdEvents(args)
	case "about", "sobre":
		code = cmdAbout()
	case "app":
		code = cmdApp(args)
	case "tui":
		a := mustApp()
		code = exitErr(tui.Run(a))
		a.Shutdown()
	case "ui":
		code = cmdWeb(args, false)
	case "daemon":
		code = cmdWeb(args, true)
	case "token":
		code = cmdToken(args)
	case "cert":
		code = cmdCert()
	case "service":
		if len(args) != 1 {
			fmt.Println("uso: qbshield service install|uninstall|start|stop|status")
			code = 3
		} else {
			code = exitErr(service(args[0]))
		}
	case "version", "-v", "--version":
		fmt.Println("QuanticoShield", core.Version, runtime.GOOS+"/"+runtime.GOARCH)
	case "help", "-h", "--help":
		fmt.Printf(usage, core.Version)
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %q\n\n", cmd)
		fmt.Printf(usage, core.Version)
		code = 3
	}
	os.Exit(code)
}

func exitErr(err error) int {
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		return 3
	}
	return 0
}

func mustApp() *daemon.App {
	a, err := daemon.New()
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(3)
	}
	return a
}

func cmdScan(args []string) int {
	fs := flag.NewFlagSet("scan", flag.ContinueOnError)
	quick := fs.Bool("quick", false, "pastas de risco")
	full := fs.Bool("full", false, "disco inteiro")
	flash := fs.Bool("flash", false, "relâmpago: só onde malware se instala (até 25 s)")
	asJSON := fs.Bool("json", false, "saída JSON")
	quar := fs.Bool("quarantine", false, "isolar malware confirmado")
	if err := fs.Parse(args); err != nil {
		return 3
	}
	a := mustApp()
	defer a.Shutdown()
	mode, paths := "custom", fs.Args()
	switch {
	case *flash:
		mode = "flash"
	case *full:
		mode = "full"
	case *quick || len(paths) == 0:
		mode = "quick"
	}
	if !*asJSON {
		st := a.Eng.DB().Stats
		fmt.Printf("QuanticoShield %s — %d hashes, %d padrões, %d regras YARA, %d IPs\n", core.Version, st.HashSigs, st.BodySigs, st.YaraRules, st.BadIPs)
		if st.HashSigs+st.BodySigs == 0 {
			fmt.Println("aviso: nenhuma base ClamAV carregada — rode 'qbshield update'. Usando regras internas e heurísticas.")
		}
	}
	j, err := a.StartScan(mode, paths)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		return 3
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	tick := time.NewTicker(time.Second)
	defer tick.Stop()
loop:
	for {
		select {
		case <-j.Done:
			break loop
		case <-ctx.Done():
			j.Cancel()
			<-j.Done
			break loop
		case <-tick.C:
			if !*asJSON && isTTY() {
				s := j.Snapshot()
				fmt.Fprintf(os.Stderr, "\r\x1b[K  %d arquivos · %d MB · %d ameaça(s)", s.Files, s.Bytes>>20, len(s.Threats))
			}
		}
	}
	if !*asJSON && isTTY() {
		fmt.Fprint(os.Stderr, "\r\x1b[K")
	}
	s := j.Snapshot()
	if *quar {
		for _, d := range s.Threats {
			if d.Severity == core.SevMalware {
				if err := a.Quarantine(d); err != nil {
					fmt.Fprintln(os.Stderr, "falha ao isolar:", d.Path, err)
				}
			}
		}
	}
	if *asJSON {
		b, _ := json.MarshalIndent(s, "", "  ")
		fmt.Println(string(b))
	} else {
		for _, d := range s.Threats {
			fmt.Printf("%-9s %s: %s [%s]\n", strings.ToUpper(d.Severity.String()), d.Path, d.Name, d.Engine)
		}
		fmt.Printf("\nconcluído (%s): %d arquivos, %d erros, %d ameaça(s)\n", s.State, s.Files, s.Errors, len(s.Threats))
	}
	code := 0
	for _, d := range s.Threats {
		if d.Severity == core.SevMalware {
			return 2
		}
		code = 1
	}
	if s.State == "cancelled" {
		return 3
	}
	return code
}

func isTTY() bool {
	st, err := os.Stderr.Stat()
	return err == nil && st.Mode()&os.ModeCharDevice != 0
}

// selftest: o EICAR é montado em memória em tempo de execução; nenhum arquivo malicioso é gravado.
func cmdSelftest() int {
	cfg, err := core.LoadConfig()
	if err != nil {
		return exitErr(err)
	}
	eng, err := core.NewEngine(cfg)
	if err != nil {
		return exitErr(err)
	}
	dir, err := os.MkdirTemp("", "qbselftest")
	if err != nil {
		return exitErr(err)
	}
	defer os.RemoveAll(dir)
	eicar := `X5O!P%@AP[4\PZX54(P^)7CC)7}$` + `EICAR-STANDARD-ANTIVIRUS-TEST-FILE!$H+H*`
	p := dir + string(os.PathSeparator) + "eicar.com.txt"
	if err := os.WriteFile(p, []byte(eicar), 0o600); err != nil {
		return exitErr(err)
	}
	dets, _, _ := eng.ScanFile(p)
	if len(dets) == 0 {
		fmt.Println("FALHOU: o motor não detectou o arquivo de teste EICAR")
		return 2
	}
	fmt.Printf("OK: motor detectou %q via %s\n", dets[0].Name, dets[0].Engine)
	return 0
}

func cmdQuarantine(args []string) int {
	q := core.NewQuarantine()
	if len(args) == 0 {
		args = []string{"list"}
	}
	switch args[0] {
	case "list":
		l := q.List()
		if len(l) == 0 {
			fmt.Println("quarentena vazia")
		}
		for _, i := range l {
			fmt.Printf("%s  %-30s %s  (%s)\n", i.ID, i.Name, i.Original, i.Time.Format("02/01/2006 15:04"))
		}
	case "restore", "delete":
		if len(args) < 2 {
			fmt.Println("informe o ID")
			return 3
		}
		if args[0] == "delete" {
			return exitErr(q.Delete(args[1]))
		}
		p, err := q.Restore(args[1], "", false)
		if err == nil {
			fmt.Println("restaurado em", p)
		}
		return exitErr(err)
	default:
		fmt.Println("uso: quarantine list|restore ID|delete ID")
		return 3
	}
	return 0
}

func cmdUpdate(args []string) int {
	fs := flag.NewFlagSet("update", flag.ContinueOnError)
	imp := fs.String("import", "", "importar arquivo de base (.cvd .hdb .ndb .yar .ips ...)")
	setKey := fs.String("set-key", "", "guardar a chave grátis do abuse.ch (MalwareBazaar): --set-key SUA_CHAVE")
	fresh := fs.Bool("freshclam", false, "baixar as bases ClamAV com o freshclam oficial (recomendado)")
	if fs.Parse(args) != nil {
		return 3
	}
	if *setKey != "" {
		if err := core.SetSourceKey("ABUSECH_AUTH_KEY", *setKey); err != nil {
			return exitErr(err)
		}
		fmt.Println("✔ chave do abuse.ch guardada (somente você lê). Rode: qbshield update")
		return 0
	}
	if *imp != "" {
		dest, err := core.ImportFile(*imp)
		if err == nil {
			fmt.Println("importado para", dest)
		}
		return exitErr(err)
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	if *fresh {
		if err := core.Freshclam(ctx, func(s string) { fmt.Println(" ", s) }); err != nil {
			return exitErr(err)
		}
		fmt.Println("✔ bases ClamAV atualizadas via freshclam")
	}
	rep := core.Update(ctx, func(s string) { fmt.Println(" ", s) })
	for _, x := range rep.Updated {
		fmt.Println("✔ atualizado:", x)
	}
	for _, x := range rep.Same {
		fmt.Println("= sem mudança:", x)
	}
	for _, x := range rep.Skipped {
		fmt.Println("— ignorado:", x)
	}
	for _, x := range rep.Errors {
		fmt.Println("✖ erro:", x)
	}
	if len(rep.Errors) > 0 {
		return 1
	}
	return 0
}

func cmdSources() int {
	if err := core.WriteDefaultSources(); err != nil {
		return exitErr(err)
	}
	fmt.Println("fontes em", core.Dir()+string(os.PathSeparator)+"sources.json")
	for _, s := range core.LoadSources() {
		st := "ligada"
		if !s.Enabled {
			st = "desligada"
		}
		fmt.Printf("  %-26s %-9s %s\n", s.Name, st, s.License)
	}
	return 0
}

func cmdAudit(which string, args []string) int {
	fs := flag.NewFlagSet(which, flag.ContinueOnError)
	asJSON := fs.Bool("json", false, "saída JSON")
	days := fs.Int("days", 14, "janela de 'recente' em dias")
	if fs.Parse(args) != nil {
		return 3
	}
	cfg, err := core.LoadConfig()
	if err != nil {
		return exitErr(err)
	}
	db, err := core.LoadDB()
	if err != nil {
		return exitErr(err)
	}
	var f []core.Finding
	switch which {
	case "net":
		f = sysmon.AuditNetwork(db, cfg, 60)
	case "proc":
		f = sysmon.AuditProcesses(cfg, true)
	case "ssh":
		f = sysmon.AuditSSH(db, cfg, *days)
	case "persist":
		f = sysmon.AuditPersistence(cfg, *days, false)
	default:
		f = sysmon.AuditAll(db, cfg, *days, true)
	}
	if *asJSON {
		b, _ := json.MarshalIndent(f, "", "  ")
		fmt.Println(string(b))
	} else {
		col := isTTY() || os.Getenv("FORCE_COLOR") != ""
		for _, x := range f {
			c, r := "", ""
			if col {
				r = "\x1b[0m"
				switch x.Sev {
				case "CRIT":
					c = "\x1b[1;31m"
				case "WARN":
					c = "\x1b[1;33m"
				default:
					c = "\x1b[2m"
				}
			}
			fmt.Printf("%s%-4s%s [%s] %s\n", c, x.Sev, r, x.Module, x.Title)
			if x.Detail != "" && x.Sev != "INFO" {
				fmt.Printf("       %s\n", x.Detail)
			}
		}
	}
	crit, warn := 0, 0
	for _, x := range f {
		if x.Sev == "CRIT" {
			crit++
		} else if x.Sev == "WARN" {
			warn++
		}
	}
	if !*asJSON {
		fmt.Printf("\n%d crítico(s), %d aviso(s)\n", crit, warn)
	}
	if crit > 0 {
		return 2
	}
	if warn > 0 {
		return 1
	}
	return 0
}

func cmdWeb(args []string, isDaemon bool) int {
	fs := flag.NewFlagSet("ui", flag.ContinueOnError)
	open := fs.Bool("open", !isDaemon, "abrir no navegador")
	remote := fs.String("remote", "", "endereço HTTPS remoto, ex.: 0.0.0.0:8766")
	appwin := fs.Bool("appwin", false, "abrir em janela de aplicativo (sem barras do navegador)")
	if fs.Parse(args) != nil {
		return 3
	}
	if d, err := strconv.Atoi(os.Getenv("QBS_START_DELAY")); err == nil && d > 0 && d <= 30 { // reinício após autoatualização
		time.Sleep(time.Duration(d) * time.Second)
	}
	a := mustApp()
	defer a.Shutdown()
	cfg := a.Eng.Config()
	if cfg.RealtimeEnabled {
		a.SetRealtime(true)
	}
	a.OnAppUpdate = func(string) { restartSelf() }
	a.RunScheduler()
	tok, err := daemon.NewToken()
	if err != nil {
		return exitErr(err)
	}
	s := &web.Server{App: a, Token: tok, Addr: cfg.WebAddr}
	s.OnQuit = func() { time.Sleep(300 * time.Millisecond); a.Shutdown(); os.Exit(0) }
	if *remote == "" {
		s.OnOpenApp = func(page string) {
			l := "http://" + cfg.WebAddr + "/?app=1&t=" + tok
			if page != "" {
				l += "&page=" + page
			}
			if !appWindow(l) {
				openBrowser(l)
			}
		}
	}
	link := "http://" + cfg.WebAddr + "/?t=" + tok
	fmt.Println("QuanticoShield", core.Version, "— painel local (somente esta máquina):")
	fmt.Println("  ", link)
	if isDaemon {
		fmt.Println("   (o token fica em", core.Home()+string(os.PathSeparator)+"web.token, permissão 0600)")
	}
	if *appwin {
		if !appWindow(link) {
			fmt.Println("(Chrome/Edge/Brave/Chromium não encontrado; abrindo no navegador padrão)")
			openBrowser(link)
		}
	} else if *open {
		openBrowser(link)
	}
	errc := make(chan error, 2)
	go func() { errc <- s.ListenAndServe() }()
	raddr := cfg.RemoteAddr
	if *remote != "" {
		raddr = *remote
	}
	if raddr != "" {
		rt, err := daemon.NamedToken("api.token", false)
		if err != nil {
			return exitErr(err)
		}
		cp, _, err := web.CertPaths(cfg)
		if err != nil {
			return exitErr(err)
		}
		fp, _ := web.Fingerprint(cp)
		rs := &web.Server{App: a, Token: rt, Addr: raddr}
		fmt.Println("Acesso REMOTO (HTTPS/TLS 1.3 + token):  https://" + raddr)
		fmt.Println("   impressão digital do certificado (SHA-256):", fp)
		fmt.Println("   token: qbshield token   ·   restrinja IPs em remote_allow_cidrs e/ou no firewall")
		go func() { errc <- rs.ListenRemote(raddr, cfg) }()
	}
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, os.Interrupt, syscall.SIGTERM)
	select {
	case err := <-errc:
		return exitErr(err)
	case <-sig:
		return 0
	}
}

func openBrowser(u string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = proc.Command("open", u)
	case "windows":
		c = proc.Command("rundll32", "url.dll,FileProtocolHandler", u)
	default:
		c = proc.Command("xdg-open", u)
	}
	_ = c.Start()
}

func cmdToken(args []string) int {
	rot := len(args) > 0 && args[0] == "new"
	t, err := daemon.NamedToken("api.token", rot)
	if err != nil {
		return exitErr(err)
	}
	if rot {
		fmt.Fprintln(os.Stderr, "novo token gerado; o anterior deixa de valer ao reiniciar o daemon")
	}
	fmt.Println(t)
	return 0
}

func cmdCert() int {
	cfg, err := core.LoadConfig()
	if err != nil {
		return exitErr(err)
	}
	cp, kp, err := web.CertPaths(cfg)
	if err != nil {
		return exitErr(err)
	}
	fp, err := web.Fingerprint(cp)
	if err != nil {
		return exitErr(err)
	}
	fmt.Println("certificado:", cp)
	fmt.Println("chave:      ", kp)
	fmt.Println("SHA-256:    ", fp)
	return 0
}

func cmdReport(args []string) int {
	fs := flag.NewFlagSet("report", flag.ContinueOnError)
	out := fs.String("o", "", "arquivo de saída (padrão: quanticoshield-relatorio-<data>.log)")
	audit := fs.Bool("audit", true, "rodar a auditoria antes de gerar")
	if fs.Parse(args) != nil {
		return 3
	}
	a := mustApp()
	defer a.Shutdown()
	if *audit {
		a.RunAudit()
	}
	name := *out
	if name == "" {
		name = daemon.ReportName()
	}
	if err := os.WriteFile(name, []byte(a.Report()), 0o600); err != nil {
		return exitErr(err)
	}
	fmt.Println("Relatório salvo em:", name)
	return 0
}

func cmdAbout() int {
	fmt.Printf("QuanticoShield %s\nDesenvolvido por QuanticoBit · Rodolfo Brandão (RodolfoBrandaoOficial)\nSite: https://quanticobit.com · https://shield.quanticobit.com\nCódigo: https://github.com/RodolfoBrandaoOficial/QuanticoShield\nLicença: MIT · gratuito\nSistema: %s/%s · dados em %s\n", core.Version, runtime.GOOS, runtime.GOARCH, core.Home())
	return 0
}
