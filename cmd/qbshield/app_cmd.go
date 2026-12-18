// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"quanticobit.com/qbshield/internal/proc"
	"runtime"
	"strconv"
	"strings"
	"time"

	"quanticobit.com/qbshield/internal/core"
	"quanticobit.com/qbshield/internal/daemon"
)

// cmdApp: o "aplicativo". A proteção roda num processo em segundo plano (o mesmo do serviço);
// a janela é só uma tela. Fechar a janela NÃO interrompe varreduras nem a proteção em tempo real,
// e abrir de novo reconecta ao que estava acontecendo.
//
//	qbshield app           abre (inicia o segundo plano se preciso)
//	qbshield app --stop    encerra o segundo plano (e o ícone da bandeja)
func cmdApp(args []string) int {
	fs := flag.NewFlagSet("app", flag.ContinueOnError)
	stop := fs.Bool("stop", false, "encerrar o QuanticoShield em segundo plano")
	notray := fs.Bool("no-tray", false, "não criar o ícone na bandeja")
	bg := fs.Bool("background", false, "só garantir o segundo plano (e a bandeja), sem abrir a janela")
	action := fs.String("action", "", "ação rápida (usada pela bandeja): flash | realtime | report | about | status")
	popover := fs.Bool("popover", false, "abrir o painel rápido (saúde do computador) numa janelinha")
	pos := fs.String("pos", "", "posição da janelinha do painel rápido, ex.: 1480,420 (pixels lógicos)")
	auto := fs.String("autostart", "", "on|off: abrir o QuanticoShield em segundo plano ao entrar no sistema")
	if fs.Parse(args) != nil {
		return 3
	}
	cfg, err := core.LoadConfig()
	if err != nil {
		cfg = core.DefaultConfig()
	}
	addr := cfg.WebAddr
	tok, err := daemon.NewToken()
	if err != nil {
		return exitErr(err)
	}
	if *auto != "" {
		return autostart(*auto == "on")
	}
	if *stop {
		if !alive(addr) {
			fmt.Println("QuanticoShield não está em execução.")
			return 0
		}
		req, _ := http.NewRequest("POST", "http://"+addr+"/api/quit", bytes.NewReader([]byte("{}")))
		req.Header.Set("X-QB-Token", tok)
		req.Header.Set("Origin", "http://"+addr)
		req.Header.Set("Content-Type", "application/json")
		cl := &http.Client{Timeout: 4 * time.Second}
		if r, err := cl.Do(req); err == nil {
			r.Body.Close()
		}
		killTray()
		fmt.Println("QuanticoShield encerrado.")
		return 0
	}
	exe, err := os.Executable()
	if err != nil {
		return exitErr(err)
	}
	started := false
	// Se já há um processo nessa porta mas ele NÃO aceita o nosso token (ex.: serviço instalado como
	// administrador/root, com outro token), o aplicativo do usuário usaria uma chave que o serviço rejeita
	// ("erro de permissão"). Nesse caso o app passa a usar uma porta própria, no perfil do usuário.
	if alive(addr) && !tokenOK(addr, tok) {
		np := ""
		for p := 8770; p <= 8799; p++ {
			a := "127.0.0.1:" + strconv.Itoa(p)
			if a != cfg.RemoteAddr && !alive(a) {
				np = a
				break
			}
		}
		if np == "" {
			return exitErr(fmt.Errorf("a porta %s está ocupada por outro serviço e não achei porta livre", addr))
		}
		addr = np
		cfg.WebAddr = np
		if err := cfg.Save(); err != nil {
			return exitErr(err)
		}
		fmt.Println("Já existe um serviço do QuanticoShield de outro usuário; este aplicativo usará a porta", np)
	}
	if *action == "status" { // não inicia nada: só diz em que estado a proteção está (usado pela bandeja do macOS)
		if !alive(addr) {
			fmt.Println("off")
			return 0
		}
		st, _ := trayState(addr, tok)
		fmt.Println(st)
		return 0
	}
	if !alive(addr) {
		c := proc.Command(exe, "daemon")
		if lf, err := os.OpenFile(filepath.Join(core.Dir("logs"), "app.log"), os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o600); err == nil {
			c.Stdout, c.Stderr = lf, lf
			defer lf.Close()
		}
		detach(c)
		if err := c.Start(); err != nil {
			return exitErr(err)
		}
		started = true
		for i := 0; i < 50 && !alive(addr); i++ {
			time.Sleep(200 * time.Millisecond)
		}
		if !alive(addr) {
			return exitErr(fmt.Errorf("o QuanticoShield não iniciou (veja %s)", filepath.Join(core.Dir("logs"), "app.log")))
		}
	}
	if *popover {
		link := "http://" + addr + "/?t=" + tok + "&tray=1"
		if !popoverWindow(link, *pos) && !appWindow(link) {
			openBrowser(link)
		}
		return 0
	}
	if *action != "" {
		return trayAction(addr, tok, *action)
	}
	link := "http://" + addr + "/?app=1&t=" + tok
	if !*bg {
		if !appWindow(link) {
			openBrowser(link)
		}
	}
	if !*notray {
		startTray(exe, started)
	}
	if started {
		fmt.Println("QuanticoShield iniciado em segundo plano. Fechar a janela não interrompe a proteção.")
	}
	return 0
}

// alive: o painel responde (401 sem token também conta como "vivo").
func alive(addr string) bool {
	cl := &http.Client{Timeout: 800 * time.Millisecond}
	r, err := cl.Get("http://" + addr + "/healthz")
	if err != nil {
		return false
	}
	r.Body.Close()
	return true
}

func trayPidFile() string { return filepath.Join(core.Dir("tray"), "tray.pid") }

func killTray() {
	b, err := os.ReadFile(trayPidFile())
	if err != nil {
		return
	}
	if pid, err := strconv.Atoi(string(bytes.TrimSpace(b))); err == nil && pid > 1 {
		if p, err := os.FindProcess(pid); err == nil {
			_ = p.Kill()
		}
	}
	_ = os.Remove(trayPidFile())
}

func trayAlive() bool {
	b, err := os.ReadFile(trayPidFile())
	if err != nil {
		return false
	}
	pid, err := strconv.Atoi(string(bytes.TrimSpace(b)))
	if err != nil || pid < 2 {
		return false
	}
	if runtime.GOOS == "windows" {
		out, _ := proc.Command("tasklist", "/FI", "PID eq "+strconv.Itoa(pid), "/NH").Output()
		return bytes.Contains(out, []byte(strconv.Itoa(pid)))
	}
	return proc.Command("kill", "-0", strconv.Itoa(pid)).Run() == nil
}

// startTray: ícone de estado na bandeja (Windows) / barra de menus (macOS). Implementação em tray.go.
func startTray(exe string, force bool) {
	if trayAlive() {
		return
	}
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		c = windowsTrayCmd(exe)
	case "darwin":
		c = macTrayCmd(exe)
	}
	if c == nil {
		return
	}
	detach(c)
	if c.Start() == nil {
		_ = os.WriteFile(trayPidFile(), []byte(strconv.Itoa(c.Process.Pid)), 0o600)
	}
}

// tokenOK: o painel em addr aceita o nosso token?
func tokenOK(addr, tok string) bool {
	req, _ := http.NewRequest("GET", "http://"+addr+"/api/status", nil)
	req.Header.Set("X-QB-Token", tok)
	cl := &http.Client{Timeout: 2 * time.Second}
	r, err := cl.Do(req)
	if err != nil {
		return false
	}
	r.Body.Close()
	return r.StatusCode == 200
}

// autostart liga/desliga a abertura em segundo plano ao entrar no sistema, no nível do USUÁRIO
// (LaunchAgent no macOS, ~/.config/autostart no Linux, chave Run do usuário no Windows). Sem privilégios.
func autostart(on bool) int {
	exe, err := os.Executable()
	if err != nil {
		return exitErr(err)
	}
	home, _ := os.UserHomeDir()
	var run func() error
	switch runtime.GOOS {
	case "darwin":
		p := filepath.Join(home, "Library", "LaunchAgents", "com.quanticobit.quanticoshield.plist")
		if !on {
			_ = proc.Command("launchctl", "unload", p).Run()
			run = func() error { return rmIf(p) }
		} else {
			run = func() error {
				pl := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>com.quanticobit.quanticoshield</string>
<key>ProgramArguments</key><array><string>` + xmlEsc(exe) + `</string><string>app</string><string>--background</string></array>
<key>RunAtLoad</key><true/>
</dict></plist>
`
				_ = os.MkdirAll(filepath.Dir(p), 0o755)
				return os.WriteFile(p, []byte(pl), 0o644)
			}
		}
	case "windows":
		if on {
			run = func() error {
				return proc.Command("reg", "add", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "QuanticoShield", "/t", "REG_SZ", "/d", `"`+exe+`" app --background`, "/f").Run()
			}
		} else {
			run = func() error {
				_ = proc.Command("reg", "delete", `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, "/v", "QuanticoShield", "/f").Run()
				return nil
			}
		}
	default:
		p := filepath.Join(home, ".config", "autostart", "quanticoshield.desktop")
		if !on {
			run = func() error { return rmIf(p) }
		} else {
			run = func() error {
				d := "[Desktop Entry]\nType=Application\nName=QuanticoShield\nExec=\"" + exe + "\" app --background\nX-GNOME-Autostart-enabled=true\nTerminal=false\n"
				_ = os.MkdirAll(filepath.Dir(p), 0o755)
				return os.WriteFile(p, []byte(d), 0o644)
			}
		}
	}
	if err := run(); err != nil {
		return exitErr(err)
	}
	if on {
		fmt.Println("Início automático LIGADO: o QuanticoShield abrirá em segundo plano ao entrar no sistema.")
	} else {
		fmt.Println("Início automático DESLIGADO.")
	}
	return 0
}

func rmIf(p string) error {
	if err := os.Remove(p); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

func xmlEsc(s string) string {
	r := strings.NewReplacer("&", "&amp;", "<", "&lt;", ">", "&gt;")
	return r.Replace(s)
}

// apiCall: chamada autenticada ao painel local.
func apiCall(addr, tok, method, path, body string) ([]byte, int, error) {
	req, _ := http.NewRequest(method, "http://"+addr+path, bytes.NewReader([]byte(body)))
	req.Header.Set("X-QB-Token", tok)
	req.Header.Set("Origin", "http://"+addr)
	req.Header.Set("Content-Type", "application/json")
	r, err := (&http.Client{Timeout: 20 * time.Second}).Do(req)
	if err != nil {
		return nil, 0, err
	}
	defer r.Body.Close()
	var buf bytes.Buffer
	_, _ = buf.ReadFrom(io.LimitReader(r.Body, 8<<20))
	return buf.Bytes(), r.StatusCode, nil
}

// trayAction: itens do menu da bandeja (e atalhos). O painel já está de pé quando chegamos aqui.
func trayAction(addr, tok, action string) int {
	switch action {
	case "flash":
		if _, c, err := apiCall(addr, tok, "POST", "/api/scan/start", `{"mode":"flash"}`); err != nil || c != 200 {
			return exitErr(fmt.Errorf("não consegui iniciar a análise (HTTP %d) %v", c, err))
		}
		fmt.Println("Análise relâmpago iniciada.")
		openWin(addr, tok)
	case "realtime":
		b, _, err := apiCall(addr, tok, "GET", "/api/status", "")
		if err != nil {
			return exitErr(err)
		}
		on := !bytes.Contains(b, []byte(`"realtime":true`))
		if _, c, err := apiCall(addr, tok, "POST", "/api/realtime", fmt.Sprintf(`{"On":%v}`, on)); err != nil || c != 200 {
			return exitErr(fmt.Errorf("não consegui alterar o tempo real (HTTP %d) %v", c, err))
		}
		if on {
			fmt.Println("Proteção em tempo real LIGADA.")
		} else {
			fmt.Println("Proteção em tempo real DESLIGADA.")
		}
	case "report":
		b, c, err := apiCall(addr, tok, "GET", "/api/report", "")
		if err != nil || c != 200 {
			return exitErr(fmt.Errorf("não consegui gerar o relatório (HTTP %d) %v", c, err))
		}
		home, _ := os.UserHomeDir()
		dir := filepath.Join(home, "Downloads")
		if st, e := os.Stat(dir); e != nil || !st.IsDir() {
			dir = home
		}
		p := filepath.Join(dir, daemon.ReportName())
		if err := os.WriteFile(p, b, 0o600); err != nil {
			return exitErr(err)
		}
		fmt.Println("Relatório salvo em:", p)
		revealFile(p)
	case "cleanmem":
		b, c, err := apiCall(addr, tok, "POST", "/api/mem/clean", fmt.Sprintf(`{"mode":"normal","prompt":%v}`, runtime.GOOS == "darwin"))
		if err != nil || c != 200 {
			return exitErr(fmt.Errorf("não consegui limpar a memória (HTTP %d) %v", c, err))
		}
		var r struct {
			Freed      int64 `json:"freed"`
			NeedsAdmin bool  `json:"needs_admin"`
		}
		_ = json.Unmarshal(b, &r)
		if r.NeedsAdmin && r.Freed == 0 {
			fmt.Println("A limpeza completa precisa de permissão de administrador.")
		} else {
			fmt.Printf("Memória liberada: %d MB\n", max(r.Freed, 0)>>20)
		}
	case "about":
		return cmdAbout()
	default:
		return exitErr(fmt.Errorf("ação desconhecida: %s", action))
	}
	return 0
}

func openWin(addr, tok string) {
	link := "http://" + addr + "/?app=1&t=" + tok
	if !appWindow(link) {
		openBrowser(link)
	}
}

// revealFile mostra o arquivo no gerenciador de arquivos do sistema.
func revealFile(p string) {
	var c *exec.Cmd
	switch runtime.GOOS {
	case "windows":
		c = proc.Command("explorer", "/select,"+p)
	case "darwin":
		c = proc.Command("open", "-R", p)
	default:
		c = proc.Command("xdg-open", filepath.Dir(p))
	}
	_ = c.Start()
}
