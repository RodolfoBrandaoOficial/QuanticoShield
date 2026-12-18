// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package sysmon

import (
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
)

// Health: dados do painel rápido da bandeja (bateria, temperatura, rede, modelo). Tudo é só leitura.
// Valores que o sistema não informa ficam como "desconhecido" (Present=false / Temp=0) e a tela os esconde.
type Health struct {
	Model       string  `json:"model"`
	Battery     Battery `json:"battery"`
	TempC       float64 `json:"temp_c"` // 0 = desconhecida
	NetUpBps    float64 `json:"net_up_bps"`
	NetDownBps  float64 `json:"net_down_bps"`
	NetKnown    bool    `json:"net_known"`
	UptimeHours float64 `json:"uptime_hours"`
}

type Battery struct {
	Present  bool `json:"present"`
	Percent  int  `json:"percent"`
	Charging bool `json:"charging"`
	Full     bool `json:"full"`
}

var (
	hmu       sync.Mutex
	hModel    string
	hModelAt  time.Time
	hBat      Battery
	hBatAt    time.Time
	hNetRx    uint64
	hNetTx    uint64
	hNetAt    time.Time
	hNetUp    float64
	hNetDown  float64
	hNetKnown bool
)

// GetHealth usa cache curto para as leituras mais lentas (bateria e modelo) e calcula a velocidade da
// rede pela diferença entre duas chamadas seguidas (o painel chama a cada poucos segundos).
func GetHealth() Health {
	hmu.Lock()
	defer hmu.Unlock()
	now := time.Now()
	if hModel == "" || now.Sub(hModelAt) > time.Hour {
		hModel, hModelAt = readModel(), now
	}
	if now.Sub(hBatAt) > 20*time.Second {
		hBat, hBatAt = readBattery(), now
	}
	if rx, tx, ok := netBytes(); ok {
		if !hNetAt.IsZero() && now.Sub(hNetAt) >= time.Second && rx >= hNetRx && tx >= hNetTx {
			dt := now.Sub(hNetAt).Seconds()
			hNetDown, hNetUp, hNetKnown = float64(rx-hNetRx)/dt, float64(tx-hNetTx)/dt, true
		}
		if hNetAt.IsZero() || now.Sub(hNetAt) >= time.Second {
			hNetRx, hNetTx, hNetAt = rx, tx, now
		}
	}
	return Health{Model: hModel, Battery: hBat, TempC: readTemp(), NetUpBps: hNetUp, NetDownBps: hNetDown, NetKnown: hNetKnown, UptimeHours: uptimeHours()}
}

func readModel() string {
	switch runtime.GOOS {
	case "darwin":
		if m := strings.TrimSpace(run(4*time.Second, "sysctl", "-n", "hw.model")); m != "" {
			return m
		}
	case "linux":
		for _, f := range []string{"product_name", "board_name"} {
			if b, err := os.ReadFile("/sys/devices/virtual/dmi/id/" + f); err == nil {
				if s := strings.TrimSpace(string(b)); s != "" && !strings.EqualFold(s, "To be filled by O.E.M.") {
					return s
				}
			}
		}
	case "windows":
		if m := strings.TrimSpace(run(12*time.Second, "powershell", "-NoProfile", "-Command", "(Get-CimInstance Win32_ComputerSystem).Model")); m != "" {
			return m
		}
	}
	h, _ := os.Hostname()
	return h
}

func readBattery() Battery {
	var b Battery
	switch runtime.GOOS {
	case "linux":
		ms, _ := filepath.Glob("/sys/class/power_supply/BAT*")
		for _, d := range ms {
			c, err := os.ReadFile(d + "/capacity")
			if err != nil {
				continue
			}
			n, err := strconv.Atoi(strings.TrimSpace(string(c)))
			if err != nil {
				continue
			}
			st, _ := os.ReadFile(d + "/status")
			s := strings.ToLower(strings.TrimSpace(string(st)))
			return Battery{Present: true, Percent: clampPct(n), Charging: s == "charging", Full: s == "full" || n >= 100}
		}
	case "darwin":
		// "Now drawing from 'Battery Power'\n -InternalBattery-0 (id=...)	100%; charged; 0:00 remaining ..."
		out := run(4*time.Second, "pmset", "-g", "batt")
		for _, ln := range strings.Split(out, "\n") {
			i := strings.Index(ln, "%")
			if i < 0 || !strings.Contains(ln, "InternalBattery") {
				continue
			}
			j := i
			for j > 0 && ln[j-1] >= '0' && ln[j-1] <= '9' {
				j--
			}
			n, err := strconv.Atoi(ln[j:i])
			if err != nil {
				continue
			}
			l := strings.ToLower(ln)
			dis := strings.Contains(l, "discharging")
			return Battery{Present: true, Percent: clampPct(n), Charging: !dis && strings.Contains(l, "charging") && !strings.Contains(l, "not charging"), Full: (!dis && strings.Contains(l, "charged")) || n >= 100}
		}
	case "windows":
		out := strings.Fields(run(12*time.Second, "powershell", "-NoProfile", "-Command", "$b=Get-CimInstance Win32_Battery | Select-Object -First 1; if($b){\"$($b.EstimatedChargeRemaining) $($b.BatteryStatus)\"}"))
		if len(out) == 2 {
			n, e1 := strconv.Atoi(out[0])
			st, e2 := strconv.Atoi(out[1])
			if e1 == nil && e2 == nil {
				// BatteryStatus: 1 descarregando, 2 na tomada, 3 totalmente carregada, 6/7/8/9 carregando
				return Battery{Present: true, Percent: clampPct(n), Charging: st == 6 || st == 7 || st == 8 || st == 9, Full: st == 3 || n >= 100}
			}
		}
	}
	return b
}

func clampPct(n int) int {
	if n < 0 {
		return 0
	}
	if n > 100 {
		return 100
	}
	return n
}

// readTemp: maior temperatura de CPU/placa informada pelo sistema sem privilégios (Linux). No macOS e no
// Windows o sistema não entrega isso sem driver ou root, então fica desconhecida (0) e a tela esconde.
func readTemp() float64 {
	if runtime.GOOS != "linux" {
		return 0
	}
	var best float64
	zs, _ := filepath.Glob("/sys/class/thermal/thermal_zone*/temp")
	for _, z := range zs {
		b, err := os.ReadFile(z)
		if err != nil {
			continue
		}
		n, err := strconv.ParseFloat(strings.TrimSpace(string(b)), 64)
		if err == nil && n/1000 > best && n/1000 < 150 {
			best = n / 1000
		}
	}
	return best
}

// netBytes: total de bytes recebidos/enviados por interfaces reais (sem loopback/virtuais).
func netBytes() (rx, tx uint64, ok bool) {
	switch runtime.GOOS {
	case "linux":
		b, err := os.ReadFile("/proc/net/dev")
		if err != nil {
			return
		}
		for _, ln := range strings.Split(string(b), "\n")[2:] {
			i := strings.Index(ln, ":")
			if i < 0 {
				continue
			}
			name := strings.TrimSpace(ln[:i])
			if name == "lo" || strings.HasPrefix(name, "docker") || strings.HasPrefix(name, "veth") || strings.HasPrefix(name, "br-") {
				continue
			}
			f := strings.Fields(ln[i+1:])
			if len(f) < 9 {
				continue
			}
			r, _ := strconv.ParseUint(f[0], 10, 64)
			t, _ := strconv.ParseUint(f[8], 10, 64)
			rx, tx, ok = rx+r, tx+t, true
		}
	case "darwin":
		// netstat -ib: Name Mtu Network Address Ipkts Ierrs Ibytes Opkts Oerrs Obytes Coll (linhas <Link#n>)
		seen := map[string]bool{}
		for _, ln := range strings.Split(run(5*time.Second, "netstat", "-ib"), "\n") {
			f := strings.Fields(ln)
			if len(f) < 10 || !strings.HasPrefix(f[0], "en") || !strings.Contains(f[2], "<Link#") || seen[f[0]] {
				continue
			}
			seen[f[0]] = true
			// o campo Address pode faltar em algumas interfaces; Ibytes/Obytes são sempre o 7º/10º contando do fim
			n := len(f)
			r, e1 := strconv.ParseUint(f[n-5], 10, 64)
			t, e2 := strconv.ParseUint(f[n-2], 10, 64)
			if e1 == nil && e2 == nil {
				rx, tx, ok = rx+r, tx+t, true
			}
		}
	case "windows":
		f := strings.Fields(run(12*time.Second, "powershell", "-NoProfile", "-Command", "$s=Get-NetAdapterStatistics | Measure-Object ReceivedBytes,SentBytes -Sum; \"$($s[0].Sum) $($s[1].Sum)\""))
		if len(f) == 2 {
			r, e1 := strconv.ParseUint(f[0], 10, 64)
			t, e2 := strconv.ParseUint(f[1], 10, 64)
			if e1 == nil && e2 == nil {
				rx, tx, ok = r, t, true
			}
		}
	}
	return
}

func uptimeHours() float64 {
	switch runtime.GOOS {
	case "linux":
		if b, err := os.ReadFile("/proc/uptime"); err == nil {
			if f := strings.Fields(string(b)); len(f) > 0 {
				s, _ := strconv.ParseFloat(f[0], 64)
				return s / 3600
			}
		}
	case "darwin":
		// kern.boottime: { sec = 1700000000, usec = 0 } ...
		out := run(3*time.Second, "sysctl", "-n", "kern.boottime")
		if i := strings.Index(out, "sec ="); i >= 0 {
			rest := strings.TrimSpace(out[i+5:])
			if j := strings.IndexAny(rest, ", "); j > 0 {
				if s, err := strconv.ParseInt(rest[:j], 10, 64); err == nil {
					return time.Since(time.Unix(s, 0)).Hours()
				}
			}
		}
	}
	return 0
}
