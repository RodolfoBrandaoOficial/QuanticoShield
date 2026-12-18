// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

// Package sysmon observa o sistema (conexões, processos, SSH, persistência) sem executar nada do que encontra.
package sysmon

import (
	"bufio"
	"bytes"
	"context"
	"encoding/binary"
	"encoding/csv"
	"encoding/hex"
	"net"
	"os"
	"path/filepath"
	"quanticobit.com/qbshield/internal/proc"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type Conn struct {
	Proto string `json:"proto"`
	LAddr string `json:"laddr"`
	LPort int    `json:"lport"`
	RAddr string `json:"raddr"`
	RPort int    `json:"rport"`
	State string `json:"state"`
	PID   int    `json:"pid"`
	Proc  string `json:"proc"`
	User  string `json:"user"`
}

type Proc struct {
	PID  int    `json:"pid"`
	PPID int    `json:"ppid"`
	User string `json:"user"`
	Comm string `json:"comm"`
	Cmd  string `json:"cmd"`
	Exe  string `json:"exe"`
	Cwd  string `json:"cwd"`
}

func clean(s string, n int) string {
	var b strings.Builder
	cnt := 0
	for _, r := range s {
		if cnt >= n {
			break
		}
		if r < 0x20 || r == 0x7f || r == 0xfffd {
			r = '?'
		}
		b.WriteRune(r)
		cnt++
	}
	return b.String()
}

func run(timeout time.Duration, name string, args ...string) string {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	out, _ := proc.CommandContext(ctx, name, args...).Output()
	return string(out)
}

// ---------------------------------------------------------------- usuários

var (
	uidOnce sync.Once
	uidMap  map[string]string
)

func userName(uid string) string {
	uidOnce.Do(func() {
		uidMap = map[string]string{}
		f, err := os.Open("/etc/passwd")
		if err != nil {
			return
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			p := strings.Split(sc.Text(), ":")
			if len(p) > 2 {
				if _, ok := uidMap[p[2]]; !ok {
					uidMap[p[2]] = p[0]
				}
			}
		}
	})
	if n, ok := uidMap[uid]; ok {
		return n
	}
	return uid
}

// ---------------------------------------------------------------- processos

func Processes() []Proc {
	switch runtime.GOOS {
	case "linux":
		return linuxProcs()
	case "windows":
		return windowsProcs()
	default:
		return psProcs()
	}
}

func linuxProcs() []Proc {
	ents, err := os.ReadDir("/proc")
	if err != nil {
		return nil
	}
	var out []Proc
	for _, e := range ents {
		pid, err := strconv.Atoi(e.Name())
		if err != nil {
			continue
		}
		d := "/proc/" + e.Name()
		comm, _ := os.ReadFile(d + "/comm")
		cmd, _ := os.ReadFile(d + "/cmdline")
		exe, _ := os.Readlink(d + "/exe")
		cwd, _ := os.Readlink(d + "/cwd")
		p := Proc{PID: pid, Comm: strings.TrimSpace(string(comm)), Exe: exe, Cwd: cwd}
		p.Cmd = strings.TrimSpace(strings.ReplaceAll(string(bytes.TrimRight(cmd, "\x00")), "\x00", " "))
		if p.Cmd == "" {
			p.Cmd = "[" + p.Comm + "]"
		}
		if st, err := os.ReadFile(d + "/status"); err == nil {
			for _, ln := range strings.Split(string(st), "\n") {
				if strings.HasPrefix(ln, "Uid:") {
					if f := strings.Fields(ln); len(f) > 1 {
						p.User = userName(f[1])
					}
				}
				if strings.HasPrefix(ln, "PPid:") {
					if f := strings.Fields(ln); len(f) > 1 {
						p.PPID, _ = strconv.Atoi(f[1])
					}
				}
			}
		}
		out = append(out, p)
	}
	return out
}

func psProcs() []Proc {
	out := run(15*time.Second, "ps", "-axo", "pid=,ppid=,user=,comm=,args=")
	var ps []Proc
	for _, ln := range strings.Split(out, "\n") {
		f := strings.Fields(ln)
		if len(f) < 5 {
			continue
		}
		pid, _ := strconv.Atoi(f[0])
		ppid, _ := strconv.Atoi(f[1])
		ps = append(ps, Proc{PID: pid, PPID: ppid, User: f[2], Comm: filepath.Base(f[3]), Exe: f[3], Cmd: strings.Join(f[4:], " ")})
	}
	return ps
}

func windowsProcs() []Proc {
	out := run(20*time.Second, "tasklist", "/fo", "csv", "/nh", "/v")
	r := csv.NewReader(strings.NewReader(out))
	r.FieldsPerRecord = -1
	var ps []Proc
	for {
		rec, err := r.Read()
		if err != nil {
			break
		}
		if len(rec) < 7 {
			continue
		}
		pid, _ := strconv.Atoi(rec[1])
		ps = append(ps, Proc{PID: pid, Comm: strings.TrimSuffix(strings.ToLower(rec[0]), ".exe"), Cmd: rec[0], User: rec[6]})
	}
	return ps
}

// ---------------------------------------------------------------- conexões

func Connections() []Conn {
	switch runtime.GOOS {
	case "linux":
		return linuxConns()
	case "windows":
		return windowsConns()
	default:
		return lsofConns()
	}
}

var tcpStates = map[string]string{"01": "ESTABLISHED", "02": "SYN_SENT", "03": "SYN_RECV", "04": "FIN_WAIT1", "05": "FIN_WAIT2", "06": "TIME_WAIT", "07": "CLOSE", "08": "CLOSE_WAIT", "09": "LAST_ACK", "0A": "LISTEN", "0B": "CLOSING"}

func parseHexAddr(s string) (string, int) {
	i := strings.IndexByte(s, ':')
	if i < 0 {
		return "", 0
	}
	port, _ := strconv.ParseInt(s[i+1:], 16, 32)
	b, err := hex.DecodeString(s[:i])
	if err != nil {
		return "", 0
	}
	switch len(b) {
	case 4:
		return net.IPv4(b[3], b[2], b[1], b[0]).String(), int(port)
	case 16:
		ip := make(net.IP, 16)
		for w := 0; w < 4; w++ {
			binary.BigEndian.PutUint32(ip[w*4:], binary.LittleEndian.Uint32(b[w*4:]))
		}
		if v4 := ip.To4(); v4 != nil {
			return v4.String(), int(port)
		}
		return ip.String(), int(port)
	}
	return "", 0
}

func linuxConns() []Conn {
	inodePID := map[string]int{}
	if ents, err := os.ReadDir("/proc"); err == nil {
		for _, e := range ents {
			pid, err := strconv.Atoi(e.Name())
			if err != nil {
				continue
			}
			fds, err := os.ReadDir("/proc/" + e.Name() + "/fd")
			if err != nil {
				continue
			}
			for _, fd := range fds {
				l, err := os.Readlink("/proc/" + e.Name() + "/fd/" + fd.Name())
				if err == nil && strings.HasPrefix(l, "socket:[") {
					inodePID[l[8:len(l)-1]] = pid
				}
			}
		}
	}
	procs := map[int]Proc{}
	for _, p := range linuxProcs() {
		procs[p.PID] = p
	}
	var out []Conn
	for _, f := range []struct{ file, proto string }{{"tcp", "tcp"}, {"tcp6", "tcp"}, {"udp", "udp"}, {"udp6", "udp"}} {
		fh, err := os.Open("/proc/net/" + f.file)
		if err != nil {
			continue
		}
		sc := bufio.NewScanner(fh)
		sc.Scan() // cabeçalho
		for sc.Scan() {
			c := strings.Fields(sc.Text())
			if len(c) < 10 {
				continue
			}
			la, lp := parseHexAddr(c[1])
			ra, rp := parseHexAddr(c[2])
			cn := Conn{Proto: f.proto, LAddr: la, LPort: lp, RAddr: ra, RPort: rp, State: tcpStates[strings.ToUpper(c[3])]}
			if f.proto == "udp" {
				cn.State = "UNCONN"
				if rp != 0 {
					cn.State = "ESTABLISHED"
				}
			}
			if pid, ok := inodePID[c[9]]; ok {
				cn.PID = pid
				cn.Proc = procs[pid].Comm
				cn.User = procs[pid].User
			}
			out = append(out, cn)
		}
		fh.Close()
	}
	return out
}

func splitHostPort(s string) (string, int) {
	i := strings.LastIndexByte(s, ':')
	if i < 0 {
		return s, 0
	}
	p, _ := strconv.Atoi(s[i+1:])
	return strings.Trim(s[:i], "[]"), p
}

func windowsConns() []Conn {
	names := map[int]string{}
	for _, p := range windowsProcs() {
		names[p.PID] = p.Comm
	}
	var out []Conn
	for _, ln := range strings.Split(run(20*time.Second, "netstat", "-ano"), "\n") {
		f := strings.Fields(ln)
		if len(f) < 4 || (f[0] != "TCP" && f[0] != "UDP") {
			continue
		}
		la, lp := splitHostPort(f[1])
		ra, rp := splitHostPort(f[2])
		c := Conn{Proto: strings.ToLower(f[0]), LAddr: la, LPort: lp, RAddr: ra, RPort: rp}
		if f[0] == "TCP" && len(f) >= 5 {
			c.State = strings.ReplaceAll(f[3], "LISTENING", "LISTEN")
			if c.State == "ESTABLISHED" || c.State == "LISTEN" || c.State == "TIME_WAIT" || c.State == "CLOSE_WAIT" {
			}
			c.PID, _ = strconv.Atoi(f[4])
		} else if len(f) >= 4 {
			c.State = "UNCONN"
			c.PID, _ = strconv.Atoi(f[3])
		}
		c.Proc = names[c.PID]
		out = append(out, c)
	}
	return out
}

var reLsofArrow = regexp.MustCompile(`^(\S+):(\d+)->(\S+):(\d+)$`)

func lsofConns() []Conn {
	var out []Conn
	for _, ln := range strings.Split(run(25*time.Second, "lsof", "-nP", "-iTCP", "-iUDP", "-FpcLnPT"), "\n") {
		_ = ln
	}
	// formato tabular simples: COMMAND PID USER FD TYPE DEVICE SIZE NODE NAME (STATE)
	for i, ln := range strings.Split(run(25*time.Second, "lsof", "-nP", "-iTCP", "-iUDP"), "\n") {
		f := strings.Fields(ln)
		if i == 0 || len(f) < 9 {
			continue
		}
		pid, _ := strconv.Atoi(f[1])
		c := Conn{Proto: strings.ToLower(f[7]), PID: pid, Proc: f[0], User: f[2]}
		name := f[8]
		if len(f) > 9 {
			c.State = strings.Trim(f[9], "()")
		}
		if m := reLsofArrow.FindStringSubmatch(strings.Trim(name, "[]")); m != nil {
			c.LAddr, c.RAddr = m[1], m[3]
			c.LPort, _ = strconv.Atoi(m[2])
			c.RPort, _ = strconv.Atoi(m[4])
		} else {
			c.LAddr, c.LPort = splitHostPort(name)
			if c.State == "" {
				c.State = "LISTEN"
			}
		}
		out = append(out, c)
	}
	return out
}

// ---------------------------------------------------------------- recursos (CPU/RAM)

type Resources struct {
	CPU      float64 `json:"cpu"`
	RAM      float64 `json:"ram"`
	RAMUsed  uint64  `json:"ram_used"`
	RAMTotal uint64  `json:"ram_total"`
	Procs    int     `json:"procs"`
	OK       bool    `json:"ok"`
}

func readCPUStat() (idle, total uint64) {
	b, err := os.ReadFile("/proc/stat")
	if err != nil {
		return
	}
	ln := strings.SplitN(string(b), "\n", 2)[0]
	f := strings.Fields(ln)
	for i, v := range f[1:] {
		n, _ := strconv.ParseUint(v, 10, 64)
		total += n
		if i == 3 || i == 4 {
			idle += n
		}
	}
	return
}

func GetResources() Resources {
	r := Resources{}
	switch runtime.GOOS {
	case "linux":
		i1, t1 := readCPUStat()
		time.Sleep(250 * time.Millisecond)
		i2, t2 := readCPUStat()
		if t2 > t1 {
			r.CPU = 100 * (1 - float64(i2-i1)/float64(t2-t1))
		}
		if b, err := os.ReadFile("/proc/meminfo"); err == nil {
			var tot, avail uint64
			for _, ln := range strings.Split(string(b), "\n") {
				f := strings.Fields(ln)
				if len(f) < 2 {
					continue
				}
				v, _ := strconv.ParseUint(f[1], 10, 64)
				switch f[0] {
				case "MemTotal:":
					tot = v * 1024
				case "MemAvailable:":
					avail = v * 1024
				}
			}
			if tot > 0 {
				r.RAMTotal, r.RAMUsed = tot, tot-avail
				r.RAM = 100 * float64(r.RAMUsed) / float64(tot)
				r.OK = true
			}
		}
		if ents, err := os.ReadDir("/proc"); err == nil {
			for _, e := range ents {
				if _, err := strconv.Atoi(e.Name()); err == nil {
					r.Procs++
				}
			}
		}
	case "darwin":
		if t, err := strconv.ParseUint(strings.TrimSpace(run(5*time.Second, "sysctl", "-n", "hw.memsize")), 10, 64); err == nil {
			r.RAMTotal = t
			page := uint64(4096)
			var free uint64
			for _, ln := range strings.Split(run(5*time.Second, "vm_stat"), "\n") {
				if strings.Contains(ln, "page size of") {
					for _, w := range strings.Fields(ln) {
						if n, err := strconv.ParseUint(w, 10, 64); err == nil {
							page = n
						}
					}
				}
				if strings.HasPrefix(ln, "Pages free:") || strings.HasPrefix(ln, "Pages inactive:") || strings.HasPrefix(ln, "Pages speculative:") {
					f := strings.Fields(ln)
					n, _ := strconv.ParseUint(strings.TrimSuffix(f[len(f)-1], "."), 10, 64)
					free += n * page
				}
			}
			if t > free {
				r.RAMUsed = t - free
				r.RAM = 100 * float64(r.RAMUsed) / float64(t)
				r.OK = true
			}
		}
		var sum float64
		for _, ln := range strings.Split(run(5*time.Second, "ps", "-A", "-o", "%cpu="), "\n") {
			v, _ := strconv.ParseFloat(strings.TrimSpace(ln), 64)
			sum += v
		}
		r.CPU = sum / float64(runtime.NumCPU())
		if r.CPU > 100 {
			r.CPU = 100
		}
	case "windows":
		out := run(15*time.Second, "powershell", "-NoProfile", "-Command",
			"$o=Get-CimInstance Win32_OperatingSystem; $c=(Get-CimInstance Win32_Processor | Measure-Object LoadPercentage -Average).Average; \"$c $($o.TotalVisibleMemorySize) $($o.FreePhysicalMemory)\"")
		f := strings.Fields(out)
		if len(f) == 3 {
			c, _ := strconv.ParseFloat(f[0], 64)
			t, _ := strconv.ParseUint(f[1], 10, 64)
			fr, _ := strconv.ParseUint(f[2], 10, 64)
			r.CPU = c
			if t > 0 {
				r.RAMTotal, r.RAMUsed = t*1024, (t-fr)*1024
				r.RAM = 100 * float64(t-fr) / float64(t)
				r.OK = true
			}
		}
	}
	return r
}

func sortedKeys(m map[string]bool) []string {
	var k []string
	for x := range m {
		k = append(k, x)
	}
	sort.Strings(k)
	return k
}
