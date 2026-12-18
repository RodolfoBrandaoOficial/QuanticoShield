// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package sysmon

import (
	"encoding/csv"
	"os"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ---------------------------------------------------------------- memória

type MemInfo struct {
	Total     uint64  `json:"total"`
	Used      uint64  `json:"used"`      // em uso por programas (o que não dá para devolver sem fechar algo)
	Cached    uint64  `json:"cached"`    // cache de arquivos/inativa (o sistema devolve sozinho quando precisa)
	Free      uint64  `json:"free"`      // livre de fato
	Available uint64  `json:"available"` // livre + cache recuperável
	SwapTotal uint64  `json:"swap_total"`
	SwapUsed  uint64  `json:"swap_used"`
	Pressure  float64 `json:"pressure"` // 0-100: quanto da memória não está disponível
	OK        bool    `json:"ok"`
}

func GetMemInfo() MemInfo {
	var m MemInfo
	switch runtime.GOOS {
	case "linux":
		b, err := os.ReadFile("/proc/meminfo")
		if err != nil {
			return m
		}
		kv := map[string]uint64{}
		for _, ln := range strings.Split(string(b), "\n") {
			f := strings.Fields(ln)
			if len(f) >= 2 {
				v, _ := strconv.ParseUint(f[1], 10, 64)
				kv[strings.TrimSuffix(f[0], ":")] = v * 1024
			}
		}
		m.Total, m.Free = kv["MemTotal"], kv["MemFree"]
		m.Available = kv["MemAvailable"]
		m.Cached = kv["Cached"] + kv["Buffers"] + kv["SReclaimable"]
		if m.Total > m.Available {
			m.Used = m.Total - m.Available
		}
		m.SwapTotal = kv["SwapTotal"]
		if m.SwapTotal > kv["SwapFree"] {
			m.SwapUsed = m.SwapTotal - kv["SwapFree"]
		}
		m.OK = m.Total > 0
	case "darwin":
		if t, err := strconv.ParseUint(strings.TrimSpace(run(4*time.Second, "sysctl", "-n", "hw.memsize")), 10, 64); err == nil {
			m.Total = t
		}
		page := uint64(16384)
		pg := map[string]uint64{}
		for _, ln := range strings.Split(run(5*time.Second, "vm_stat"), "\n") {
			if strings.Contains(ln, "page size of") {
				for _, w := range strings.Fields(ln) {
					if n, err := strconv.ParseUint(w, 10, 64); err == nil {
						page = n
					}
				}
				continue
			}
			if i := strings.LastIndex(ln, ":"); i > 0 {
				n, _ := strconv.ParseUint(strings.TrimSuffix(strings.TrimSpace(ln[i+1:]), "."), 10, 64)
				pg[strings.TrimSpace(ln[:i])] = n * page
			}
		}
		m.Free = pg["Pages free"] + pg["Pages speculative"]
		m.Cached = pg["Pages inactive"] + pg["File-backed pages"]
		if m.Cached == 0 {
			m.Cached = pg["Pages inactive"]
		}
		m.Available = m.Free + pg["Pages inactive"] + pg["Pages purgeable"]
		if m.Total > m.Available {
			m.Used = m.Total - m.Available
		}
		// swap: "total = 2048.00M  used = 1103.25M  free = 944.75M  (encrypted)"
		f := strings.Fields(run(3*time.Second, "sysctl", "-n", "vm.swapusage"))
		for i := 0; i+2 < len(f); i++ {
			if f[i] == "total" {
				m.SwapTotal = parseMacSize(f[i+2])
			}
			if f[i] == "used" {
				m.SwapUsed = parseMacSize(f[i+2])
			}
		}
		m.OK = m.Total > 0
		// pressão do sistema: "System-wide memory free percentage: 62%"
		for _, ln := range strings.Split(run(5*time.Second, "memory_pressure"), "\n") {
			if strings.Contains(ln, "free percentage") {
				if n, err := strconv.ParseFloat(strings.Trim(strings.Fields(ln)[len(strings.Fields(ln))-1], "%"), 64); err == nil {
					m.Pressure = 100 - n
				}
			}
		}
	case "windows":
		f := strings.Fields(run(15*time.Second, "powershell", "-NoProfile", "-Command",
			"$o=Get-CimInstance Win32_OperatingSystem; \"$($o.TotalVisibleMemorySize) $($o.FreePhysicalMemory) $($o.TotalVirtualMemorySize) $($o.FreeVirtualMemory)\""))
		if len(f) == 4 {
			t, _ := strconv.ParseUint(f[0], 10, 64)
			fr, _ := strconv.ParseUint(f[1], 10, 64)
			vt, _ := strconv.ParseUint(f[2], 10, 64)
			vf, _ := strconv.ParseUint(f[3], 10, 64)
			m.Total, m.Free, m.Available = t*1024, fr*1024, fr*1024
			if m.Total > m.Free {
				m.Used = m.Total - m.Free
			}
			if vt > t && vf <= vt {
				used := (vt - vf) * 1024
				if used > m.Used {
					m.SwapUsed = used - m.Used
				}
				m.SwapTotal = (vt - t) * 1024
			}
			m.OK = m.Total > 0
		}
	}
	if m.Pressure == 0 && m.Total > 0 {
		m.Pressure = 100 * float64(m.Total-minU(m.Available, m.Total)) / float64(m.Total)
	}
	return m
}

func minU(a, b uint64) uint64 {
	if a < b {
		return a
	}
	return b
}

func parseMacSize(s string) uint64 { // "1103.25M"
	if s == "" {
		return 0
	}
	mult := 1.0
	switch s[len(s)-1] {
	case 'K':
		mult = 1 << 10
	case 'M':
		mult = 1 << 20
	case 'G':
		mult = 1 << 30
	}
	v, _ := strconv.ParseFloat(strings.TrimRight(s, "KMG"), 64)
	return uint64(v * mult)
}

// ---------------------------------------------------------------- processos (CPU e memória)

type ProcStat struct {
	PID       int     `json:"pid"`
	Name      string  `json:"name"`
	User      string  `json:"user"`
	CPU       float64 `json:"cpu"` // % de um núcleo dividido pelo número de núcleos (0-100 do total)
	Mem       uint64  `json:"mem"` // bytes residentes
	Protected bool    `json:"protected"`
	Why       string  `json:"why,omitempty"`
}

// processos que nunca são encerrados por este programa (sistema, sessão, segurança e ele próprio)
var criticalNames = map[string]bool{
	"launchd": true, "kernel_task": true, "windowserver": true, "loginwindow": true, "finder": true, "dock": true,
	"systemuiserver": true, "coreaudiod": true, "mds": true, "mds_stores": true, "opendirectoryd": true, "securityd": true, "syslogd": true,
	"systemd": true, "init": true, "sshd": true, "dbus-daemon": true, "xorg": true, "xwayland": true, "gnome-shell": true, "kwin_x11": true, "kwin_wayland": true,
	"system": true, "registry": true, "smss.exe": true, "csrss.exe": true, "wininit.exe": true, "winlogon.exe": true, "services.exe": true, "lsass.exe": true,
	"svchost.exe": true, "explorer.exe": true, "dwm.exe": true, "fontdrvhost.exe": true, "msmpeng.exe": true, "memory compression": true,
	"qbshield": true, "qbshield.exe": true, "quanticoshield": true, "quanticoshield.exe": true,
}

func protectedProc(pid int, name, user string) (bool, string) {
	switch {
	case pid <= 4:
		return true, "processo do sistema"
	case pid == os.Getpid() || pid == os.Getppid():
		return true, "é o próprio QuanticoShield"
	case criticalNames[strings.ToLower(name)]:
		return true, "essencial para o sistema"
	}
	if runtime.GOOS != "windows" && os.Geteuid() != 0 && (user == "root" || strings.HasPrefix(user, "_")) {
		return true, "pertence ao sistema (precisa de administrador)"
	}
	return false, ""
}

// TopProcs devolve os n processos que mais usam "mem" (memória) ou "cpu".
func TopProcs(by string, n int) []ProcStat {
	if n <= 0 || n > 200 {
		n = 30
	}
	var l []ProcStat
	switch runtime.GOOS {
	case "linux":
		l = linuxProcStats()
	case "windows":
		l = windowsProcStats()
	default:
		l = psProcStats()
	}
	for i := range l {
		l[i].Protected, l[i].Why = protectedProc(l[i].PID, l[i].Name, l[i].User)
	}
	sort.Slice(l, func(i, j int) bool {
		if by == "cpu" {
			if l[i].CPU != l[j].CPU {
				return l[i].CPU > l[j].CPU
			}
			return l[i].Mem > l[j].Mem
		}
		return l[i].Mem > l[j].Mem
	})
	if len(l) > n {
		l = l[:n]
	}
	return l
}

func psProcStats() []ProcStat {
	var l []ProcStat
	cores := float64(runtime.NumCPU())
	// pid user %cpu rss comm — comm por último porque pode ter espaços
	for _, ln := range strings.Split(run(8*time.Second, "ps", "-A", "-o", "pid=,user=,%cpu=,rss=,comm="), "\n") {
		f := strings.Fields(ln)
		if len(f) < 5 {
			continue
		}
		pid, err := strconv.Atoi(f[0])
		if err != nil {
			continue
		}
		cpu, _ := strconv.ParseFloat(f[2], 64)
		rss, _ := strconv.ParseUint(f[3], 10, 64)
		name := strings.Join(f[4:], " ")
		if i := strings.LastIndex(name, "/"); i >= 0 {
			name = name[i+1:]
		}
		l = append(l, ProcStat{PID: pid, Name: clean(name, 60), User: f[1], CPU: cpu / cores, Mem: rss * 1024})
	}
	return l
}

func linuxProcStats() []ProcStat {
	type snap struct {
		ticks uint64
		name  string
		uid   string
		rss   uint64
	}
	read := func() map[int]snap {
		out := map[int]snap{}
		ents, _ := os.ReadDir("/proc")
		pageSz := uint64(os.Getpagesize())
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
			l, r := strings.Index(s, "("), strings.LastIndex(s, ")")
			if l < 0 || r < l {
				continue
			}
			f := strings.Fields(s[r+1:])
			if len(f) < 22 {
				continue
			}
			ut, _ := strconv.ParseUint(f[11], 10, 64)
			st, _ := strconv.ParseUint(f[12], 10, 64)
			rss, _ := strconv.ParseUint(f[21], 10, 64)
			uid := ""
			if sb, err := os.ReadFile("/proc/" + e.Name() + "/status"); err == nil {
				for _, ln := range strings.Split(string(sb), "\n") {
					if strings.HasPrefix(ln, "Uid:") {
						if ff := strings.Fields(ln); len(ff) > 1 {
							uid = ff[1]
						}
						break
					}
				}
			}
			out[pid] = snap{ticks: ut + st, name: s[l+1 : r], uid: uid, rss: rss * pageSz}
		}
		return out
	}
	a := read()
	t0 := time.Now()
	time.Sleep(400 * time.Millisecond)
	bb := read()
	dt := time.Since(t0).Seconds()
	cores := float64(runtime.NumCPU())
	var l []ProcStat
	for pid, s := range bb {
		cpu := 0.0
		if p, ok := a[pid]; ok && s.ticks >= p.ticks && dt > 0 {
			cpu = float64(s.ticks-p.ticks) / 100 / dt * 100 / cores // CLK_TCK = 100
		}
		l = append(l, ProcStat{PID: pid, Name: clean(s.name, 60), User: userName(s.uid), CPU: cpu, Mem: s.rss})
	}
	return l
}

func windowsProcStats() []ProcStat {
	out := run(25*time.Second, "powershell", "-NoProfile", "-Command",
		"Get-CimInstance Win32_PerfFormattedData_PerfProc_Process | Where-Object {$_.Name -ne '_Total' -and $_.Name -ne 'Idle'} | Select-Object IDProcess,Name,PercentProcessorTime,WorkingSetPrivate | ConvertTo-Csv -NoTypeInformation")
	rows, _ := csv.NewReader(strings.NewReader(out)).ReadAll()
	var l []ProcStat
	cores := float64(runtime.NumCPU())
	for i, r := range rows {
		if i == 0 || len(r) < 4 {
			continue
		}
		pid, _ := strconv.Atoi(r[0])
		cpu, _ := strconv.ParseFloat(r[2], 64)
		mem, _ := strconv.ParseUint(r[3], 10, 64)
		name := r[1]
		if j := strings.Index(name, "#"); j > 0 {
			name = name[:j]
		}
		l = append(l, ProcStat{PID: pid, Name: clean(name+".exe", 60), CPU: cpu / cores, Mem: mem})
	}
	return l
}

// ---------------------------------------------------------------- carga e tempo ligado

type CPUInfo struct {
	Cores int        `json:"cores"`
	Load  [3]float64 `json:"load"` // média de 1, 5 e 15 min (zeros onde o sistema não informa)
}

func GetCPUInfo() CPUInfo {
	c := CPUInfo{Cores: runtime.NumCPU()}
	switch runtime.GOOS {
	case "linux":
		if b, err := os.ReadFile("/proc/loadavg"); err == nil {
			f := strings.Fields(string(b))
			for i := 0; i < 3 && i < len(f); i++ {
				c.Load[i], _ = strconv.ParseFloat(f[i], 64)
			}
		}
	case "darwin", "freebsd", "openbsd":
		// "{ 1.52 1.60 1.71 }"
		f := strings.Fields(strings.Trim(run(3*time.Second, "sysctl", "-n", "vm.loadavg"), " {}\n"))
		for i := 0; i < 3 && i < len(f); i++ {
			c.Load[i], _ = strconv.ParseFloat(f[i], 64)
		}
	}
	return c
}

// BootTime: quando o sistema foi ligado (zero se desconhecido).
func BootTime() time.Time {
	if h := uptimeHours(); h > 0 {
		return time.Now().Add(-time.Duration(h * float64(time.Hour)))
	}
	if runtime.GOOS == "windows" {
		out := strings.TrimSpace(run(10*time.Second, "powershell", "-NoProfile", "-Command", "[DateTimeOffset]::new((Get-CimInstance Win32_OperatingSystem).LastBootUpTime).ToUnixTimeSeconds()"))
		if s, err := strconv.ParseInt(out, 10, 64); err == nil && s > 0 {
			return time.Unix(s, 0)
		}
	}
	return time.Time{}
}
