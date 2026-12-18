// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package sysmon

import (
	"bufio"
	"fmt"
	"io/fs"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"

	"quanticobit.com/qbshield/internal/core"
)

func F(sev, mod, title, detail string) core.Finding {
	return core.Finding{Sev: sev, Module: mod, Title: clean(title, 200), Detail: clean(detail, 400)}
}

var cfRanges = func() []*net.IPNet {
	var out []*net.IPNet
	for _, c := range strings.Fields("173.245.48.0/20 103.21.244.0/22 103.22.200.0/22 103.31.4.0/22 141.101.64.0/18 108.162.192.0/18 190.93.240.0/20 188.114.96.0/20 197.234.240.0/22 198.41.128.0/17 162.158.0.0/15 104.16.0.0/13 104.24.0.0/14 172.64.0.0/13 131.0.72.0/22") {
		if _, n, err := net.ParseCIDR(c); err == nil {
			out = append(out, n)
		}
	}
	return out
}()

func isCF(ip net.IP) bool {
	for _, n := range cfRanges {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

func parseIP(s string) net.IP {
	ip := net.ParseIP(s)
	if ip == nil {
		return nil
	}
	if v4 := ip.To4(); v4 != nil {
		return v4
	}
	return ip
}

func isPublic(ip net.IP) bool {
	return ip != nil && !ip.IsPrivate() && !ip.IsLoopback() && !ip.IsLinkLocalUnicast() && !ip.IsMulticast() && !ip.IsUnspecified() && !ip.IsLinkLocalMulticast()
}

var webUsers = map[string]bool{"www": true, "www-data": true, "apache": true, "nginx": true, "nobody": true, "httpd": true, "php-fpm": true, "_www": true}
var shellish = map[string]bool{"sh": true, "bash": true, "dash": true, "zsh": true, "ash": true, "nc": true, "ncat": true, "netcat": true, "socat": true, "telnet": true, "cmd": true, "powershell": true, "pwsh": true}
var interp = map[string]bool{"perl": true, "python": true, "python2": true, "python3": true, "ruby": true, "php": true, "curl": true, "wget": true, "lua": true}
var minerPorts = map[int]bool{3333: true, 4444: true, 5555: true, 6666: true, 7777: true, 9999: true, 14433: true, 14444: true, 45560: true, 45700: true}
var minerComm = regexp.MustCompile(`(?i)^(xmrig|kdevtmpfsi|kinsing|minerd|cpuminer|ccminer|nanominer|t-rex|lolminer|phoenixminer|ethminer|xmr-stak|kthreaddi|xmrig-.*)$`)
var minerArgs = regexp.MustCompile(`(?i)(stratum\+(tcp|ssl)://|--donate-level|cpuminer|minerd\s|--algo[= ]\S*(randomx|cryptonight|kawpow|ethash))`)
var revShell = regexp.MustCompile(`(?i)(/dev/tcp/|bash\s+-i|\bnc\s+(-\w+\s+)*-e|\bncat\s.*-e|socat\s.*exec|python\S*\s+-c\s+['"]?import\s+socket|perl\s+-e\s+['"]?use\s+Socket|base64\s+-d\s*\|\s*(ba)?sh|(curl|wget)\s[^|]*\|\s*(ba)?sh|New-Object\s+System\.Net\.Sockets\.TCPClient|powershell.*-enc(odedcommand)?\s+[A-Za-z0-9+/=]{100,})`)

type riskyPort struct{ sev, msg string }

var riskyPorts = map[int]riskyPort{
	2375: {"CRIT", "API do Docker sem TLS exposta"}, 2376: {"WARN", "API do Docker exposta"},
	6379: {"CRIT", "Redis exposto"}, 27017: {"CRIT", "MongoDB exposto"}, 9200: {"CRIT", "Elasticsearch exposto"},
	11211: {"CRIT", "Memcached exposto"}, 23: {"CRIT", "Telnet exposto"},
	3306: {"WARN", "MySQL/MariaDB exposto à internet"}, 5432: {"WARN", "PostgreSQL exposto à internet"},
	5900: {"WARN", "VNC exposto"}, 3389: {"WARN", "RDP exposto"}, 445: {"WARN", "SMB exposto"}, 135: {"INFO", "RPC exposto"},
}

// AuditNetwork analisa conexões e portas. maxPerIP: aviso quando um IP externo tem N conexões simultâneas.
func AuditNetwork(db *core.DB, cfg *core.Config, maxPerIP int) []core.Finding {
	var out []core.Finding
	conns := Connections()
	if len(conns) == 0 {
		return []core.Finding{F("INFO", "rede", "não consegui listar conexões", "rode como administrador/root")}
	}
	allowIP := map[string]bool{}
	for _, a := range cfg.AllowIPs {
		allowIP[a] = true
	}
	allowProc := map[string]bool{}
	for _, a := range cfg.AllowProcesses {
		allowProc[a] = true
	}
	allowPort := map[int]bool{}
	for _, a := range cfg.AllowListenPorts {
		allowPort[a] = true
	}
	listen := map[int]bool{}
	exposed := map[int]map[string]bool{}
	for _, c := range conns {
		if c.Proto == "tcp" && c.State == "LISTEN" {
			listen[c.LPort] = true
		}
		if (c.State == "LISTEN" || c.State == "UNCONN") && (c.LAddr == "0.0.0.0" || c.LAddr == "::" || c.LAddr == "*" || c.LAddr == "[::]") {
			if exposed[c.LPort] == nil {
				exposed[c.LPort] = map[string]bool{}
			}
			exposed[c.LPort][c.Proc] = true
		}
	}
	var ports []int
	for p := range exposed {
		ports = append(ports, p)
	}
	sort.Ints(ports)
	for _, p := range ports {
		if rp, ok := riskyPorts[p]; ok && !allowPort[p] {
			out = append(out, F(rp.sev, "rede", fmt.Sprintf("%s (porta %d)", rp.msg, p), "processo: "+strings.Join(sortedKeys(exposed[p]), ",")+" | restrinja a 127.0.0.1 ou ao firewall"))
		}
	}
	var pl []string
	for i, p := range ports {
		if i >= 25 {
			break
		}
		pl = append(pl, fmt.Sprintf("%d(%s)", p, strings.Join(sortedKeys(exposed[p]), "|")))
	}
	out = append(out, F("INFO", "rede", fmt.Sprintf("portas escutando em todas as interfaces: %d", len(ports)), strings.Join(pl, ", ")))

	inbound := map[string]int{}
	inPorts := map[string]map[string]int{}
	outbound := map[string]int{}
	for _, c := range conns {
		if c.Proto != "tcp" || c.State != "ESTABLISHED" {
			continue
		}
		ip := parseIP(c.RAddr)
		if ip == nil || !isPublic(ip) || allowIP[ip.String()] {
			continue
		}
		if l, bad := db.BadIP(ip); bad {
			sev := "CRIT"
			if listen[c.LPort] {
				sev = "WARN"
			}
			out = append(out, F(sev, "rede", fmt.Sprintf("conexão com IP em lista de reputação (%s): %s", l, ip), fmt.Sprintf("%s pid %d porta local %d", c.Proc, c.PID, c.LPort)))
		}
		if listen[c.LPort] {
			if isCF(ip) {
				continue
			}
			k := ip.String()
			inbound[k]++
			if inPorts[k] == nil {
				inPorts[k] = map[string]int{}
			}
			inPorts[k][fmt.Sprintf("%d(%s)", c.LPort, c.Proc)]++
			continue
		}
		proc := c.Proc
		if proc == "" {
			proc = "?"
		}
		outbound[fmt.Sprintf("%s(%s)->%s:%d", proc, c.User, ip, c.RPort)]++
		switch {
		case shellish[strings.ToLower(proc)]:
			out = append(out, F("CRIT", "rede", fmt.Sprintf("POSSÍVEL REVERSE SHELL: %s -> %s:%d", proc, ip, c.RPort), fmt.Sprintf("pid %d usuário %s", c.PID, c.User)))
		case minerComm.MatchString(proc):
			out = append(out, F("CRIT", "rede", "processo de mineração com conexão externa: "+proc, fmt.Sprintf("%s:%d pid %d", ip, c.RPort, c.PID)))
		case minerPorts[c.RPort]:
			out = append(out, F("WARN", "rede", fmt.Sprintf("conexão para porta típica de mineração %d", c.RPort), fmt.Sprintf("%s pid %d -> %s", proc, c.PID, ip)))
		case webUsers[c.User] && c.RPort != 80 && c.RPort != 443 && !allowProc[proc]:
			sev := "WARN"
			if interp[strings.ToLower(proc)] {
				sev = "CRIT"
			}
			out = append(out, F(sev, "rede", fmt.Sprintf("usuário web (%s) conectando para fora na porta %d", c.User, c.RPort), fmt.Sprintf("%s pid %d -> %s", proc, c.PID, ip)))
		case webUsers[c.User] && interp[strings.ToLower(proc)]:
			out = append(out, F("WARN", "rede", "interpretador/baixador de usuário web com conexão externa: "+proc, fmt.Sprintf("pid %d -> %s:%d", c.PID, ip, c.RPort)))
		}
	}
	type kv struct {
		k string
		n int
	}
	var in []kv
	for k, n := range inbound {
		in = append(in, kv{k, n})
	}
	sort.Slice(in, func(i, j int) bool { return in[i].n > in[j].n })
	for i, e := range in {
		if i >= 5 {
			break
		}
		sev := "INFO"
		if e.n >= maxPerIP {
			sev = "WARN"
		}
		var pp []string
		for k, n := range inPorts[e.k] {
			pp = append(pp, fmt.Sprintf("%s x%d", k, n))
		}
		sort.Strings(pp)
		out = append(out, F(sev, "rede", fmt.Sprintf("%d conexões simultâneas vindas de %s", e.n, e.k), "portas locais: "+strings.Join(pp, ", ")+fmt.Sprintf(" | limite de aviso %d (clientes/NAT conhecidos: allow_ips)", maxPerIP)))
	}
	if len(outbound) > 0 {
		var ob []string
		for k, n := range outbound {
			ob = append(ob, fmt.Sprintf("%s x%d", k, n))
		}
		sort.Strings(ob)
		if len(ob) > 8 {
			ob = ob[:8]
		}
		out = append(out, F("INFO", "rede", fmt.Sprintf("destinos externos em uso: %d", len(outbound)), strings.Join(ob, "; ")))
	}
	return out
}

// AuditProcesses procura processos suspeitos. sampleCPU mede ~2s.
func AuditProcesses(cfg *core.Config, sampleCPU bool) []core.Finding {
	var out []core.Finding
	procs := Processes()
	me := os.Getpid()
	cpu := map[int]float64{}
	if sampleCPU && runtime.GOOS == "linux" {
		cpu = cpuSample(2 * time.Second)
	}
	tmpRe := regexp.MustCompile(`^(/tmp|/dev/shm|/var/tmp|/run/shm)/`)
	for _, p := range procs {
		if p.PID == me {
			continue
		}
		label := fmt.Sprintf("%s (pid %d, usuário %s)", p.Comm, p.PID, p.User)
		if strings.HasSuffix(p.Exe, " (deleted)") && !strings.HasPrefix(p.Exe, "/memfd:") {
			orig := strings.TrimSuffix(p.Exe, " (deleted)")
			if _, err := os.Stat(orig); err == nil {
				out = append(out, F("INFO", "processos", "rodando versão antiga (o arquivo foi atualizado): reinicie o serviço: "+label, orig))
			} else {
				out = append(out, F("WARN", "processos", "binário apagado do disco, ainda executando: "+label, p.Exe))
			}
		}
		if tmpRe.MatchString(p.Exe) {
			if regexp.MustCompile(`^/tmp/go-build\d+/`).MatchString(p.Exe) {
				out = append(out, F("WARN", "processos", "programa Go rodando via 'go run' (binário em /tmp): compile e rode o binário: "+label, "cwd="+p.Cwd))
			} else {
				out = append(out, F("CRIT", "processos", "processo rodando de pasta temporária: "+label, "exe="+p.Exe+" cwd="+p.Cwd))
			}
		}
		if (minerComm.MatchString(p.Comm) || minerComm.MatchString(filepath.Base(p.Exe)) || minerArgs.MatchString(p.Cmd)) && !strings.Contains(p.Cmd, "qbshield") {
			out = append(out, F("CRIT", "processos", "processo com nome/argumentos de minerador: "+label, p.Cmd))
		}
		if revShell.MatchString(p.Cmd) && !strings.Contains(p.Cmd, "qbshield") {
			out = append(out, F("CRIT", "processos", "linha de comando de reverse shell/baixa-e-executa: "+label, p.Cmd))
		}
		if webUsers[p.User] {
			if shellish[strings.ToLower(p.Comm)] {
				out = append(out, F("CRIT", "processos", "usuário web executando shell/ferramenta de rede: "+label, p.Cmd))
			} else if interp[strings.ToLower(p.Comm)] {
				out = append(out, F("WARN", "processos", "usuário web executando interpretador/baixador: "+label, p.Cmd))
			}
		}
		if p.User == "root" && strings.Contains(p.Cmd, "--no-sandbox") && regexp.MustCompile(`(?i)(chrom|headless)`).MatchString(p.Comm+p.Cmd[:min(len(p.Cmd), 200)]) && !strings.Contains(p.Cmd, "--type=") {
			out = append(out, F("WARN", "processos", "navegador headless como root com --no-sandbox (risco ao abrir páginas não confiáveis): "+label, ""))
		}
		// túneis SSH (reverse/forward)
		out = append(out, sshTunnel(p, label)...)
		if c := cpu[p.PID]; c >= 80 {
			out = append(out, F("WARN", "processos", fmt.Sprintf("CPU alta (%.0f%%): %s", c, label), p.Cmd))
		}
	}
	out = append(out, F("INFO", "processos", fmt.Sprintf("processos analisados: %d", len(procs)), ""))
	return out
}

var reTunnelFlag = regexp.MustCompile(`(^|\s)-[a-zA-Z0-9]*([RLDw])[a-zA-Z0-9]*\s+\S+|-o\s*(RemoteForward|DynamicForward|ProxyCommand)|-(R|L|D)\d+`)

func sshTunnel(p Proc, label string) []core.Finding {
	base := strings.ToLower(filepath.Base(strings.Fields(p.Cmd + " x")[0]))
	if base != "ssh" && base != "autossh" && base != "ssh.exe" && p.Comm != "ssh" && p.Comm != "autossh" {
		return nil
	}
	cmd := p.Cmd
	rev := regexp.MustCompile(`(^|\s)-\w*R\s*\S+|-o\s*RemoteForward|-R\d+:`).MatchString(cmd)
	fwd := regexp.MustCompile(`(^|\s)-\w*[LD]\s*\S+|-o\s*(Local|Dynamic)Forward`).MatchString(cmd)
	var out []core.Finding
	if rev {
		sev := "WARN"
		if webUsers[p.User] || tmpPrefix(p.Exe) || tmpPrefix(p.Cwd) {
			sev = "CRIT"
		}
		out = append(out, F(sev, "ssh", "túnel SSH REVERSO ativo (-R): expõe um serviço desta máquina para um servidor remoto: "+label, cmd))
	} else if fwd {
		out = append(out, F("INFO", "ssh", "túnel SSH de encaminhamento (-L/-D) ativo: "+label, cmd))
	}
	return out
}

func tmpPrefix(p string) bool {
	return strings.HasPrefix(p, "/tmp/") || strings.HasPrefix(p, "/dev/shm/") || strings.HasPrefix(p, "/var/tmp/")
}

func cpuSample(d time.Duration) map[int]float64 {
	snap := func() map[int]uint64 {
		m := map[int]uint64{}
		ents, _ := os.ReadDir("/proc")
		for _, e := range ents {
			pid, err := strconv.Atoi(e.Name())
			if err != nil {
				continue
			}
			b, err := os.ReadFile("/proc/" + e.Name() + "/stat")
			if err != nil {
				continue
			}
			s := string(b)
			i := strings.LastIndexByte(s, ')')
			if i < 0 {
				continue
			}
			f := strings.Fields(s[i+1:])
			if len(f) > 13 {
				u, _ := strconv.ParseUint(f[11], 10, 64)
				k, _ := strconv.ParseUint(f[12], 10, 64)
				m[pid] = u + k
			}
		}
		return m
	}
	a := snap()
	time.Sleep(d)
	b := snap()
	out := map[int]float64{}
	for pid, v := range b {
		if o, ok := a[pid]; ok {
			out[pid] = float64(v-o) / 100.0 / d.Seconds() * 100
		}
	}
	return out
}

// ---------------------------------------------------------------- SSH

func readLines(p string) []string {
	f, err := os.Open(p)
	if err != nil {
		return nil
	}
	defer f.Close()
	var out []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 4<<20)
	for sc.Scan() {
		out = append(out, sc.Text())
	}
	return out
}

func sshdConfigPaths() []string {
	if runtime.GOOS == "windows" {
		return []string{filepath.Join(os.Getenv("ProgramData"), "ssh", "sshd_config")}
	}
	ps := []string{"/etc/ssh/sshd_config"}
	m, _ := filepath.Glob("/etc/ssh/sshd_config.d/*.conf")
	return append(ps, m...)
}

func homes() []string {
	var out []string
	if runtime.GOOS == "windows" {
		m, _ := filepath.Glob(filepath.Join(os.Getenv("SystemDrive")+`\`, "Users", "*"))
		return m
	}
	out = append(out, "/root")
	m, _ := filepath.Glob("/home/*")
	return append(out, m...)
}

// AuditSSH confere a configuração do servidor SSH, chaves autorizadas e tentativas de acesso.
func AuditSSH(db *core.DB, cfg *core.Config, days int) []core.Finding {
	var out []core.Finding
	opts := map[string]string{}
	found := false
	for _, p := range sshdConfigPaths() {
		for _, ln := range readLines(p) {
			ln = strings.TrimSpace(ln)
			if ln == "" || ln[0] == '#' {
				continue
			}
			found = true
			f := strings.Fields(ln)
			if len(f) >= 2 {
				k := strings.ToLower(f[0])
				if _, ok := opts[k]; !ok { // sshd usa a primeira ocorrência
					opts[k] = strings.ToLower(strings.Join(f[1:], " "))
				}
			}
		}
	}
	if found {
		if v := opts["permitrootlogin"]; v == "yes" {
			out = append(out, F("WARN", "ssh", "login root por SSH permitido (PermitRootLogin yes)", "use 'prohibit-password' ou 'no'"))
		}
		if opts["permitemptypasswords"] == "yes" {
			out = append(out, F("CRIT", "ssh", "SSH aceita senha vazia (PermitEmptyPasswords yes)", ""))
		}
		if v, ok := opts["passwordauthentication"]; !ok || v == "yes" {
			out = append(out, F("WARN", "ssh", "SSH aceita senha (PasswordAuthentication)", "prefira só chave pública + fail2ban; bloqueia força bruta"))
		}
		if opts["gatewayports"] == "yes" || opts["gatewayports"] == "clientspecified" {
			out = append(out, F("WARN", "ssh", "GatewayPorts habilitado: túneis reversos ficam acessíveis a toda a internet", ""))
		}
		if opts["allowtcpforwarding"] == "yes" || opts["allowtcpforwarding"] == "all" {
			out = append(out, F("INFO", "ssh", "AllowTcpForwarding habilitado (permite túneis SSH)", "desligue se ninguém usa túnel"))
		}
		if opts["permittunnel"] == "yes" || opts["permittunnel"] == "point-to-point" || opts["permittunnel"] == "ethernet" {
			out = append(out, F("WARN", "ssh", "PermitTunnel habilitado (túneis de rede VPN-like via SSH)", ""))
		}
		if v := opts["port"]; v != "" && v != "22" {
			out = append(out, F("INFO", "ssh", "SSH em porta não padrão: "+v, ""))
		}
	}
	// chaves autorizadas
	now := time.Now()
	for _, h := range homes() {
		for _, name := range []string{"authorized_keys", "authorized_keys2"} {
			p := filepath.Join(h, ".ssh", name)
			st, err := os.Stat(p)
			if err != nil {
				continue
			}
			keys := 0
			for _, l := range readLines(p) {
				l = strings.TrimSpace(l)
				if l != "" && l[0] != '#' {
					keys++
					if strings.HasPrefix(l, "command=") && regexp.MustCompile(`(?i)(curl|wget|base64|/tmp/|nc\s)`).MatchString(l) {
						out = append(out, F("CRIT", "ssh", "chave autorizada com command= suspeito em "+p, l[:min(len(l), 160)]))
					}
				}
			}
			age := now.Sub(st.ModTime()).Hours() / 24
			sev := "INFO"
			if age <= float64(days) {
				sev = "WARN"
			}
			out = append(out, F(sev, "ssh", fmt.Sprintf("authorized_keys: %s (%d chave(s), alterado há %.0f dia(s))", p, keys, age), ""))
			if runtime.GOOS != "windows" && st.Mode().Perm()&0o022 != 0 {
				out = append(out, F("WARN", "ssh", "authorized_keys com permissão de escrita para grupo/outros: "+p, "corrija: chmod 700 "+filepath.Dir(p)+" && chmod 600 "+p))
			}
		}
	}
	// tentativas de acesso
	for _, lp := range []string{"/var/log/auth.log", "/var/log/secure"} {
		lines := tailLines(lp, 20<<20)
		if len(lines) == 0 {
			continue
		}
		failed := map[string]int{}
		reF := regexp.MustCompile(`Failed password for (?:invalid user )?\S+ from (\S+)`)
		reA := regexp.MustCompile(`Accepted (\w+) for (\S+) from (\S+)`)
		acc := map[string]int{}
		for _, l := range lines {
			if m := reF.FindStringSubmatch(l); m != nil {
				failed[m[1]]++
			}
			if m := reA.FindStringSubmatch(l); m != nil {
				acc[m[1]+"|"+m[2]+"|"+m[3]]++
			}
		}
		type kv struct {
			k string
			n int
		}
		var fl []kv
		for k, n := range failed {
			if n >= 20 && !contains(cfg.AllowIPs, k) {
				fl = append(fl, kv{k, n})
			}
		}
		sort.Slice(fl, func(i, j int) bool { return fl[i].n > fl[j].n })
		for i, e := range fl {
			if i >= 5 {
				break
			}
			out = append(out, F("WARN", "ssh", fmt.Sprintf("força bruta SSH: %d senhas erradas vindas de %s", e.n, e.k), "instale fail2ban ou bloqueie o IP"))
		}
		for k, n := range acc {
			f := strings.Split(k, "|")
			sev := "INFO"
			if f[1] == "root" && f[0] == "password" {
				sev = "WARN"
			}
			if l, bad := db.BadIP(parseIP(f[2])); bad {
				sev = "CRIT"
				out = append(out, F(sev, "ssh", fmt.Sprintf("login SSH aceito de IP em lista de reputação (%s): %s como %s", l, f[2], f[1]), ""))
				continue
			}
			out = append(out, F(sev, "ssh", fmt.Sprintf("login SSH aceito: %s via %s de %s (x%d)", f[1], f[0], f[2], n), ""))
		}
		break
	}
	return out
}

func contains(l []string, s string) bool {
	for _, x := range l {
		if x == s {
			return true
		}
	}
	return false
}

func tailLines(p string, n int64) []string {
	f, err := os.Open(p)
	if err != nil {
		return nil
	}
	defer f.Close()
	st, _ := f.Stat()
	if st.Size() > n {
		_, _ = f.Seek(st.Size()-n, 0)
	}
	var out []string
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 4<<20)
	for sc.Scan() {
		out = append(out, sc.Text())
	}
	return out
}

// ---------------------------------------------------------------- persistência

// caminhos de LOG do launchd (StandardOutPath/StandardErrorPath) costumam ficar em /tmp e não são comando executado.
var plistLogPaths = regexp.MustCompile(`(?s)<key>Standard(Out|Err|Error)Path</key>\s*<string>[^<]*</string>`)

var persistBad = regexp.MustCompile(`(?i)((curl|wget)[^\n]*(http|\|)|base64\s+-d|/tmp/|/dev/shm|/var/tmp|\bnc\s+-|bash\s+-i|python\S*\s+-c|perl\s+-e|\|\s*(ba)?sh\b|chattr|powershell[^\n]*(-enc|-w\s*hidden|downloadstring)|mshta|regsvr32[^\n]*/i:http|certutil[^\n]*-urlcache|bitsadmin[^\n]*/transfer|AppData\\Local\\Temp|\\Users\\Public\\)`)

var avDomains = regexp.MustCompile(`(?i)(microsoft|windowsupdate|avast|avg\.com|kaspersky|bitdefender|symantec|norton|mcafee|malwarebytes|clamav|eset|sophos|trendmicro|defender|virustotal)`)

func AuditPersistence(cfg *core.Config, days int, deepSUID bool) []core.Finding {
	var out []core.Finding
	now := time.Now()
	recent := func(p string) bool {
		st, err := os.Stat(p)
		return err == nil && now.Sub(st.ModTime()) <= time.Duration(days)*24*time.Hour
	}
	// arquivo hosts: redirecionamento de domínios de antivírus/atualização
	hosts := "/etc/hosts"
	if runtime.GOOS == "windows" {
		hosts = filepath.Join(os.Getenv("SystemRoot"), `System32\drivers\etc\hosts`)
	}
	for _, l := range readLines(hosts) {
		l = strings.TrimSpace(l)
		if l == "" || l[0] == '#' {
			continue
		}
		f := strings.Fields(l)
		if len(f) >= 2 && avDomains.MatchString(strings.Join(f[1:], " ")) && f[0] != "0.0.0.0" && f[0] != "127.0.0.1" {
			out = append(out, F("CRIT", "persistência", "hosts redireciona domínio de segurança/atualização", l))
		} else if len(f) >= 2 && avDomains.MatchString(strings.Join(f[1:], " ")) {
			out = append(out, F("WARN", "persistência", "hosts bloqueia domínio de segurança/atualização (malware faz isso para impedir atualização)", l))
		}
	}
	switch runtime.GOOS {
	case "linux":
		out = append(out, linuxPersist(recent)...)
	case "darwin":
		out = append(out, darwinPersist(recent)...)
	case "windows":
		out = append(out, windowsPersist()...)
	}
	if runtime.GOOS != "windows" {
		out = append(out, suidInDataDirs()...)
	}
	return out
}

func linuxPersist(recent func(string) bool) []core.Finding {
	var out []core.Finding
	if b, err := os.ReadFile("/etc/ld.so.preload"); err == nil && strings.TrimSpace(string(b)) != "" {
		out = append(out, F("CRIT", "persistência", "/etc/ld.so.preload tem conteúdo (rootkit de userland)", clean(string(b), 200)))
	}
	var crons []string
	for _, pat := range []string{"/var/spool/cron/crontabs/*", "/var/spool/cron/*", "/etc/crontab", "/etc/cron.d/*", "/etc/cron.hourly/*", "/etc/cron.daily/*", "/etc/cron.weekly/*", "/etc/cron.monthly/*"} {
		m, _ := filepath.Glob(pat)
		crons = append(crons, m...)
	}
	for _, p := range crons {
		if st, err := os.Stat(p); err != nil || st.IsDir() {
			continue
		}
		for _, l := range readLines(p) {
			l = strings.TrimSpace(l)
			if l != "" && l[0] != '#' && persistBad.MatchString(l) && !strings.Contains(l, "apt-config") {
				out = append(out, F("WARN", "persistência", "cron com comando suspeito: "+p, l))
			}
		}
		if base := filepath.Base(p); strings.Contains(p, "/var/spool/cron") && webUsers[base] {
			out = append(out, F("WARN", "persistência", "usuário web tem crontab (incomum): "+p, ""))
		}
	}
	units, _ := filepath.Glob("/etc/systemd/system/*.service")
	more, _ := filepath.Glob("/etc/systemd/system/*/*.service")
	for _, u := range append(units, more...) {
		for _, l := range readLines(u) {
			if strings.HasPrefix(strings.TrimSpace(l), "Exec") && persistBad.MatchString(l) {
				sev := "WARN"
				if recent(u) {
					sev = "CRIT"
				}
				out = append(out, F(sev, "persistência", "serviço systemd com comando suspeito: "+u, strings.TrimSpace(l)))
			}
		}
	}
	for _, p := range append([]string{"/etc/rc.local", "/etc/profile", "/root/.bashrc", "/root/.profile"}, globAll("/etc/profile.d/*.sh", "/home/*/.bashrc", "/home/*/.profile")...) {
		for _, l := range readLines(p) {
			l = strings.TrimSpace(l)
			if l != "" && l[0] != '#' && (revShell.MatchString(l) || (persistBad.MatchString(l) && regexp.MustCompile(`(?i)(curl|wget)`).MatchString(l))) {
				out = append(out, F("WARN", "persistência", "comando suspeito em arquivo de inicialização: "+p, l))
			}
		}
	}
	for _, l := range readLines("/etc/passwd") {
		f := strings.Split(l, ":")
		if len(f) > 6 && f[2] == "0" && f[0] != "root" {
			out = append(out, F("CRIT", "persistência", "usuário extra com UID 0: "+f[0], f[6]))
		}
	}
	for _, p := range append([]string{"/etc/sudoers"}, globAll("/etc/sudoers.d/*")...) {
		for _, l := range readLines(p) {
			l = strings.TrimSpace(l)
			if l != "" && l[0] != '#' && strings.Contains(l, "NOPASSWD") && regexp.MustCompile(`^(www|www-data|apache|nginx|nobody)\b`).MatchString(l) {
				out = append(out, F("CRIT", "persistência", "sudo sem senha para usuário web em "+p, l))
			}
		}
	}
	for _, d := range []string{"/tmp", "/dev/shm", "/var/tmp"} {
		ents, _ := os.ReadDir(d)
		for _, e := range ents {
			if e.IsDir() || e.Type()&fs.ModeSymlink != 0 {
				continue
			}
			p := filepath.Join(d, e.Name())
			st, err := os.Lstat(p)
			if err != nil || !st.Mode().IsRegular() {
				continue
			}
			f, err := os.Open(p)
			if err != nil {
				continue
			}
			head := make([]byte, 4)
			f.Read(head)
			f.Close()
			if string(head) == "\x7fELF" || string(head[:2]) == "#!" || st.Mode().Perm()&0o111 != 0 {
				out = append(out, F("WARN", "persistência", "executável/script em pasta temporária", p))
			}
		}
	}
	return out
}

func globAll(pats ...string) []string {
	var out []string
	for _, p := range pats {
		m, _ := filepath.Glob(p)
		out = append(out, m...)
	}
	return out
}

func darwinPersist(recent func(string) bool) []core.Finding {
	var out []core.Finding
	home, _ := os.UserHomeDir()
	for _, d := range []string{"/Library/LaunchAgents", "/Library/LaunchDaemons", filepath.Join(home, "Library/LaunchAgents")} {
		ents, _ := os.ReadDir(d)
		for _, e := range ents {
			p := filepath.Join(d, e.Name())
			txt := plistLogPaths.ReplaceAllString(strings.Join(readLines(p), "\n"), "")
			if persistBad.MatchString(txt) {
				sev := "WARN"
				if recent(p) {
					sev = "CRIT"
				}
				out = append(out, F(sev, "persistência", "item de inicialização (launchd) com comando suspeito: "+p, ""))
			} else if recent(p) && !strings.HasPrefix(e.Name(), "com.apple.") {
				out = append(out, F("INFO", "persistência", "item de inicialização (launchd) novo/alterado recentemente: "+p, ""))
			}
		}
	}
	return out
}

func windowsPersist() []core.Finding {
	var out []core.Finding
	for _, key := range []string{`HKLM\Software\Microsoft\Windows\CurrentVersion\Run`, `HKLM\Software\Microsoft\Windows\CurrentVersion\RunOnce`, `HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, `HKCU\Software\Microsoft\Windows\CurrentVersion\RunOnce`} {
		for _, l := range strings.Split(run(15*time.Second, "reg", "query", key), "\n") {
			if strings.Contains(l, "REG_") && persistBad.MatchString(l) {
				out = append(out, F("WARN", "persistência", "chave de inicialização com comando suspeito: "+key, strings.TrimSpace(l)))
			}
		}
	}
	for _, l := range strings.Split(run(30*time.Second, "schtasks", "/query", "/fo", "csv", "/v"), "\n") {
		if persistBad.MatchString(l) && !strings.Contains(l, `\Microsoft\`) {
			out = append(out, F("WARN", "persistência", "tarefa agendada com comando suspeito", clean(l, 300)))
		}
	}
	for _, d := range []string{filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs\Startup`), filepath.Join(os.Getenv("ProgramData"), `Microsoft\Windows\Start Menu\Programs\Startup`)} {
		ents, _ := os.ReadDir(d)
		for _, e := range ents {
			n := strings.ToLower(e.Name())
			if strings.HasSuffix(n, ".exe") || strings.HasSuffix(n, ".bat") || strings.HasSuffix(n, ".vbs") || strings.HasSuffix(n, ".ps1") || strings.HasSuffix(n, ".js") || strings.HasSuffix(n, ".cmd") {
				out = append(out, F("WARN", "persistência", "executável/script na pasta Inicializar", filepath.Join(d, e.Name())))
			}
		}
	}
	return out
}

// suidInDataDirs procura SUID/SGID onde não deveria existir (home, tmp, webroot).
func suidInDataDirs() []core.Finding {
	var out []core.Finding
	for _, root := range []string{"/tmp", "/var/tmp", "/dev/shm", "/home", "/root", "/www/wwwroot", "/var/www", "/srv", "/opt"} {
		if _, err := os.Stat(root); err != nil {
			continue
		}
		_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
			if err != nil {
				if d != nil && d.IsDir() {
					return filepath.SkipDir
				}
				return nil
			}
			if d.IsDir() && (strings.Contains(p, "/node_modules") || strings.Contains(p, "/.git") || strings.Contains(p, "/docker/") || strings.Contains(p, "/snap/")) {
				return filepath.SkipDir
			}
			if d.Type().IsRegular() {
				if info, err := d.Info(); err == nil && info.Mode()&(fs.ModeSetuid|fs.ModeSetgid) != 0 && !strings.HasPrefix(p, "/opt/") {
					out = append(out, F("CRIT", "persistência", "arquivo SUID/SGID em pasta de dados/usuário", p))
				}
			}
			return nil
		})
	}
	return out
}

// Summary agrega tudo para a CLI/painel.
func AuditAll(db *core.DB, cfg *core.Config, days int, cpu bool) []core.Finding {
	var out []core.Finding
	out = append(out, AuditNetwork(db, cfg, 60)...)
	out = append(out, AuditProcesses(cfg, cpu)...)
	out = append(out, AuditSSH(db, cfg, days)...)
	out = append(out, AuditPersistence(cfg, days, false)...)
	order := map[string]int{"CRIT": 0, "WARN": 1, "INFO": 2}
	sort.SliceStable(out, func(i, j int) bool { return order[out[i].Sev] < order[out[j].Sev] })
	return out
}
