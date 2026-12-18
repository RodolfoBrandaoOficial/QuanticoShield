// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

// Package guard é o "guardião de intrusos": a cada ciclo compara o estado do sistema com o anterior
// e avisa só do que MUDOU — novas portas, processos e conexões suspeitas, novos usuários, chaves SSH,
// cron/inicialização, arquivos críticos alterados, tentativas de força bruta e logins SSH.
// Somente leitura: não bloqueia nada sozinho (sugere o comando; quem decide é você).
package guard

import (
	"bufio"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"quanticobit.com/qbshield/internal/core"
	"quanticobit.com/qbshield/internal/sysmon"
)

// Alert é um aviso novo (level: info, warn, crit).
type Alert struct {
	Level string `json:"level"`
	Kind  string `json:"kind"`
	Text  string `json:"text"`
}

// Monitor descreve uma proteção ativa (para a tela).
type Monitor struct {
	ID     string    `json:"id"`
	Name   string    `json:"name"`
	Detail string    `json:"detail"`
	Alerts int       `json:"alerts"`
	Last   time.Time `json:"last"`
	OS     string    `json:"os"` // quando só vale para alguns sistemas
}

type Guard struct {
	db  func() *core.DB
	cfg func() *core.Config

	mu       sync.Mutex
	started  bool
	tick     int
	seen     map[string]time.Time // chave → quando avisou (evita repetir)
	listen   map[string]string    // porta → processo
	users    map[string]string    // usuário → linha do passwd
	files    map[string]fileSig
	sshOff   map[string]int64
	fails    map[string][]time.Time // IP → tentativas recentes
	counters map[string]int
	lastRun  map[string]time.Time
}

type fileSig struct {
	mod  time.Time
	size int64
	sum  string
}

func New(db func() *core.DB, cfg func() *core.Config) *Guard {
	return &Guard{db: db, cfg: cfg, seen: map[string]time.Time{}, listen: map[string]string{}, users: map[string]string{},
		files: map[string]fileSig{}, sshOff: map[string]int64{}, fails: map[string][]time.Time{}, counters: map[string]int{}, lastRun: map[string]time.Time{}}
}

// Monitors lista o que está protegendo, com contagem de avisos.
func (g *Guard) Monitors() []Monitor {
	g.mu.Lock()
	defer g.mu.Unlock()
	m := func(id, name, detail, os string) Monitor {
		return Monitor{ID: id, Name: name, Detail: detail, Alerts: g.counters[id], Last: g.lastRun[id], OS: os}
	}
	return []Monitor{
		m("procs", "Processos suspeitos", "mineradores, reverse shells, execução a partir de pastas temporárias, usuário web com shell", ""),
		m("net", "Conexões e portas", "IPs maliciosos, conexões em excesso, portas novas expostas", ""),
		m("ports", "Novas portas abertas", "qualquer porta que passou a escutar depois que a proteção iniciou", ""),
		m("persist", "Persistência", "cron, systemd, LaunchAgents, pasta Inicializar, itens de início", ""),
		m("files", "Arquivos críticos", "passwd, sudoers, hosts, sshd_config, ld.so.preload, chaves SSH autorizadas, perfis de shell", ""),
		m("users", "Novos usuários", "contas criadas ou com UID 0", "linux/macos"),
		m("ssh", "Força bruta e logins SSH", "tentativas falhas por IP e novos logins aceitos", "linux"),
	}
}

func (g *Guard) bump(id string) {
	g.counters[id]++
}

// Tick executa uma rodada e devolve só os avisos novos. A primeira rodada cria a linha de base
// (só avisa de itens críticos que já estejam presentes).
func (g *Guard) Tick() []Alert {
	g.mu.Lock()
	first := !g.started
	g.started = true
	g.tick++
	n := g.tick
	g.mu.Unlock()

	var out []Alert
	add := func(id string, a ...Alert) {
		g.mu.Lock()
		defer g.mu.Unlock()
		g.lastRun[id] = time.Now()
		for _, x := range a {
			k := id + "|" + x.Text
			if t, ok := g.seen[k]; ok && time.Since(t) < 6*time.Hour {
				continue
			}
			g.seen[k] = time.Now()
			g.bump(id)
			out = append(out, x)
		}
		if len(g.seen) > 5000 {
			for k, t := range g.seen {
				if time.Since(t) > 12*time.Hour {
					delete(g.seen, k)
				}
			}
		}
	}
	cfg, db := g.cfg(), g.db()
	fnd := func(kind string, fs []core.Finding, onlyCrit bool) []Alert {
		var r []Alert
		for _, f := range fs {
			lvl := ""
			switch f.Sev {
			case "CRIT":
				lvl = "crit"
			case "WARN":
				if !onlyCrit {
					lvl = "warn"
				}
			}
			if lvl != "" {
				r = append(r, Alert{lvl, kind, f.Title})
			}
		}
		return r
	}
	add("procs", fnd("intruso", sysmon.AuditProcesses(cfg, false), false)...)
	add("net", fnd("intruso", sysmon.AuditNetwork(db, cfg, 60), false)...)
	add("ports", g.checkPorts(first)...)
	add("files", g.checkFiles(first)...)
	add("users", g.checkUsers(first)...)
	add("ssh", g.checkSSH(first)...)
	if n%4 == 1 { // persistência é mais pesada: a cada 4 ciclos
		add("persist", fnd("persistência", sysmon.AuditPersistence(cfg, 1, false), false)...)
	}
	return out
}

// ---------------------------------------------------------------- portas

func (g *Guard) checkPorts(first bool) []Alert {
	cur := map[string]string{}
	for _, c := range sysmon.Connections() {
		if c.Proto == "tcp" && c.State == "LISTEN" {
			cur[fmt.Sprintf("tcp/%d", c.LPort)] = c.Proc + "|" + c.LAddr
		}
	}
	var out []Alert
	g.mu.Lock()
	defer g.mu.Unlock()
	if !first && len(cur) > 0 {
		var keys []string
		for k := range cur {
			if _, ok := g.listen[k]; !ok {
				keys = append(keys, k)
			}
		}
		sort.Strings(keys)
		for _, k := range keys {
			p := strings.SplitN(cur[k], "|", 2)
			lvl := "warn"
			where := "somente local"
			if len(p) == 2 && (p[1] == "0.0.0.0" || p[1] == "::" || p[1] == "*" || p[1] == "[::]") {
				where, lvl = "EXPOSTA para a rede", "crit"
			}
			proc := p[0]
			if appleListener(proc) {
				continue
			}
			if proc == "" {
				proc = "processo desconhecido"
			}
			out = append(out, Alert{lvl, "intruso", fmt.Sprintf("nova porta aberta %s (%s) por %s", k, where, proc)})
		}
	}
	if len(cur) > 0 {
		g.listen = map[string]string{}
		for k, v := range cur {
			g.listen[k] = v
		}
	}
	return out
}

// ---------------------------------------------------------------- arquivos críticos

func critical() (files []string, dirs []string) {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		files = []string{filepath.Join(os.Getenv("SystemRoot"), `System32\drivers\etc\hosts`)}
		dirs = []string{filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs\Startup`), filepath.Join(os.Getenv("ProgramData"), `Microsoft\Windows\Start Menu\Programs\StartUp`)}
	case "darwin":
		files = []string{"/etc/hosts", "/etc/sudoers", "/etc/ssh/sshd_config", filepath.Join(home, ".ssh/authorized_keys"), filepath.Join(home, ".zshrc"), filepath.Join(home, ".zprofile"), filepath.Join(home, ".bash_profile"), filepath.Join(home, ".bashrc")}
		dirs = []string{"/Library/LaunchDaemons", "/Library/LaunchAgents", filepath.Join(home, "Library/LaunchAgents"), "/etc/sudoers.d"}
	default:
		files = []string{"/etc/passwd", "/etc/sudoers", "/etc/hosts", "/etc/ssh/sshd_config", "/etc/ld.so.preload", "/etc/crontab", "/etc/rc.local", "/root/.ssh/authorized_keys",
			filepath.Join(home, ".ssh/authorized_keys"), filepath.Join(home, ".bashrc"), filepath.Join(home, ".profile"), filepath.Join(home, ".zshrc")}
		dirs = []string{"/etc/cron.d", "/etc/sudoers.d", "/etc/systemd/system", "/var/spool/cron", "/var/spool/cron/crontabs"}
		if m, _ := filepath.Glob("/home/*/.ssh/authorized_keys"); m != nil {
			files = append(files, m...)
		}
	}
	return
}

func hashFile(p string) string {
	f, err := os.Open(p)
	if err != nil {
		return ""
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, io.LimitReader(f, 8<<20)); err != nil {
		return ""
	}
	return hex.EncodeToString(h.Sum(nil))
}

var highRisk = regexp.MustCompile(`(?i)(authorized_keys|sudoers|ld\.so\.preload|/etc/passwd|LaunchDaemons|LaunchAgents|rc\.local|Startup)`)

func (g *Guard) checkFiles(first bool) []Alert {
	files, dirs := critical()
	for _, d := range dirs {
		ents, err := os.ReadDir(d)
		if err != nil {
			continue
		}
		for _, e := range ents {
			if !e.IsDir() {
				files = append(files, filepath.Join(d, e.Name()))
			}
		}
	}
	return g.diffFiles(files, first)
}

func (g *Guard) diffFiles(files []string, first bool) []Alert {
	var out []Alert
	g.mu.Lock()
	defer g.mu.Unlock()
	cur := map[string]bool{}
	for _, p := range files {
		st, err := os.Lstat(p)
		if err != nil || !st.Mode().IsRegular() {
			continue
		}
		cur[p] = true
		old, had := g.files[p]
		if had && old.mod.Equal(st.ModTime()) && old.size == st.Size() {
			continue
		}
		sum := hashFile(p)
		g.files[p] = fileSig{st.ModTime(), st.Size(), sum}
		if first {
			continue
		}
		lvl := "warn"
		if highRisk.MatchString(p) {
			lvl = "crit"
		}
		switch {
		case !had:
			out = append(out, Alert{lvl, "intruso", "arquivo novo em local sensível: " + p})
		case old.sum != sum:
			out = append(out, Alert{lvl, "intruso", "arquivo crítico ALTERADO: " + p})
		}
	}
	for p := range g.files {
		if !cur[p] && !first {
			if _, err := os.Lstat(p); err != nil {
				out = append(out, Alert{"info", "intruso", "arquivo crítico removido: " + p})
				delete(g.files, p)
			}
		}
	}
	return out
}

// ---------------------------------------------------------------- usuários

func parsePasswd(r io.Reader) map[string]string {
	m := map[string]string{}
	sc := bufio.NewScanner(r)
	for sc.Scan() {
		l := strings.TrimSpace(sc.Text())
		if l == "" || strings.HasPrefix(l, "#") {
			continue
		}
		f := strings.Split(l, ":")
		if len(f) >= 4 {
			m[f[0]] = f[2]
		}
	}
	return m
}

func (g *Guard) checkUsers(first bool) []Alert {
	f, err := os.Open("/etc/passwd")
	if err != nil || runtime.GOOS == "windows" {
		return nil
	}
	defer f.Close()
	return g.diffUsers(parsePasswd(f), first)
}

func (g *Guard) diffUsers(cur map[string]string, first bool) []Alert {
	var out []Alert
	g.mu.Lock()
	defer g.mu.Unlock()
	names := make([]string, 0, len(cur))
	for n := range cur {
		names = append(names, n)
	}
	sort.Strings(names)
	for _, n := range names {
		uid := cur[n]
		old, had := g.users[n]
		switch {
		case uid == "0" && n != "root" && (!had || first):
			out = append(out, Alert{"crit", "intruso", fmt.Sprintf("usuário %q com UID 0 (equivale a root)", n)})
		case !had && !first && len(g.users) > 0:
			out = append(out, Alert{"crit", "intruso", fmt.Sprintf("novo usuário criado: %s (uid %s)", n, uid)})
		case had && old != uid && !first:
			out = append(out, Alert{"crit", "intruso", fmt.Sprintf("UID de %s mudou: %s → %s", n, old, uid)})
		}
	}
	g.users = cur
	return out
}

// ---------------------------------------------------------------- SSH

var (
	reFail = regexp.MustCompile(`Failed (?:password|publickey|keyboard-interactive\S*) for (?:invalid user )?(\S+) from (\S+)`)
	reInv  = regexp.MustCompile(`Invalid user (\S+) from (\S+)`)
	reOK   = regexp.MustCompile(`Accepted (\S+) for (\S+) from (\S+)`)
)

// parseSSH conta falhas por IP e logins aceitos em linhas novas do log de autenticação.
func parseSSH(lines []string) (fails map[string]int, ok []string) {
	fails = map[string]int{}
	for _, l := range lines {
		if m := reFail.FindStringSubmatch(l); m != nil {
			fails[m[2]]++
		} else if m := reInv.FindStringSubmatch(l); m != nil {
			fails[m[2]]++
		} else if m := reOK.FindStringSubmatch(l); m != nil {
			ok = append(ok, fmt.Sprintf("%s|%s|%s", m[2], m[3], m[1]))
		}
	}
	return
}

func (g *Guard) checkSSH(first bool) []Alert {
	if runtime.GOOS != "linux" {
		return nil
	}
	var lines []string
	for _, p := range []string{"/var/log/auth.log", "/var/log/secure"} {
		f, err := os.Open(p)
		if err != nil {
			continue
		}
		st, _ := f.Stat()
		g.mu.Lock()
		off, had := g.sshOff[p]
		g.mu.Unlock()
		if !had || off > st.Size() { // primeira vez ou rotacionou: começa do fim
			off = st.Size()
		}
		_, _ = f.Seek(off, io.SeekStart)
		sc := bufio.NewScanner(io.LimitReader(f, 4<<20))
		for sc.Scan() {
			lines = append(lines, sc.Text())
		}
		g.mu.Lock()
		g.sshOff[p] = st.Size()
		g.mu.Unlock()
		f.Close()
	}
	return g.ssh(lines, first, time.Now())
}

func (g *Guard) ssh(lines []string, first bool, now time.Time) []Alert {
	fails, oks := parseSSH(lines)
	var out []Alert
	g.mu.Lock()
	defer g.mu.Unlock()
	for ip, n := range fails {
		for i := 0; i < n; i++ {
			g.fails[ip] = append(g.fails[ip], now)
		}
	}
	for ip, ts := range g.fails {
		var keep []time.Time
		for _, t := range ts {
			if now.Sub(t) < 10*time.Minute {
				keep = append(keep, t)
			}
		}
		if len(keep) == 0 {
			delete(g.fails, ip)
			continue
		}
		g.fails[ip] = keep
		if len(keep) >= 8 {
			out = append(out, Alert{"crit", "intruso", fmt.Sprintf("força bruta SSH: %d tentativas falhas de %s em 10 min — para bloquear: sudo ufw deny from %s", len(keep), ip, ip)})
		}
	}
	if !first {
		for _, o := range oks {
			p := strings.Split(o, "|")
			lvl := "info"
			if p[0] == "root" {
				lvl = "warn"
			}
			out = append(out, Alert{lvl, "intruso", fmt.Sprintf("login SSH aceito: usuário %s de %s (%s)", p[0], p[1], p[2])})
		}
	}
	return out
}

// appleListener: serviços do próprio macOS que abrem portas aleatórias (AirDrop, Handoff, Compartilhamento,
// AirPlay…). Não são intrusos; ignorados só no macOS.
func appleListener(proc string) bool {
	if runtime.GOOS != "darwin" {
		return false
	}
	switch strings.ToLower(proc) {
	case "rapportd", "sharingd", "controlcenter", "identityservicesd", "airplayxpchelper", "airplayuiagent", "mdnsresponder", "remoted", "bluetoothd", "wifiagent", "assistantd":
		return true
	}
	return false
}
