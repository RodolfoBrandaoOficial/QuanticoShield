// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package sysmon

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"time"
)

// Event: erro, falha ou travamento recente do sistema (só leitura; nada é apagado nem enviado).
type Event struct {
	Time    time.Time `json:"time"`
	Source  string    `json:"source"`
	Level   string    `json:"level"` // crash | error | critical
	Message string    `json:"message"`
}

// RecentEvents devolve os erros mais recentes (até limit), do mais novo para o mais antigo.
func RecentEvents(limit int) []Event {
	if limit <= 0 || limit > 200 {
		limit = 60
	}
	var ev []Event
	switch runtime.GOOS {
	case "linux":
		ev = linuxEvents(limit)
	case "darwin":
		ev = macEvents(limit)
	case "windows":
		ev = windowsEvents(limit)
	}
	sort.Slice(ev, func(i, j int) bool { return ev[i].Time.After(ev[j].Time) })
	if len(ev) > limit {
		ev = ev[:limit]
	}
	return ev
}

func linuxEvents(limit int) []Event {
	var ev []Event
	// journalctl -o short-iso: "2026-12-16T10:00:00-0300 host unit[123]: mensagem"
	out := run(10*time.Second, "journalctl", "-p", "err", "-n", "200", "--no-pager", "-o", "short-iso", "--since", "-3d")
	for _, ln := range strings.Split(out, "\n") {
		f := strings.SplitN(ln, " ", 3)
		if len(f) < 3 {
			continue
		}
		t, err := time.Parse("2006-01-02T15:04:05-0700", f[0])
		if err != nil {
			continue
		}
		rest := strings.SplitN(f[2], ": ", 2)
		src, msg := rest[0], ""
		if len(rest) == 2 {
			msg = rest[1]
		}
		if i := strings.Index(src, "["); i > 0 {
			src = src[:i]
		}
		ev = append(ev, Event{Time: t, Source: clean(src, 60), Level: "error", Message: clean(msg, 300)})
	}
	if len(ev) == 0 { // sem journald: procura no kernel e no syslog
		for _, f := range []string{"/var/log/syslog", "/var/log/messages"} {
			if b, err := os.ReadFile(f); err == nil {
				ls := strings.Split(string(b), "\n")
				if len(ls) > 3000 {
					ls = ls[len(ls)-3000:]
				}
				st, _ := os.Stat(f)
				for _, ln := range ls {
					l := strings.ToLower(ln)
					if strings.Contains(l, " error") || strings.Contains(l, "segfault") || strings.Contains(l, "out of memory") || strings.Contains(l, " failed") {
						tm := time.Now()
						if st != nil {
							tm = st.ModTime()
						}
						ev = append(ev, Event{Time: tm, Source: filepath.Base(f), Level: "error", Message: clean(ln, 300)})
					}
				}
				break
			}
		}
	}
	return ev
}

func macEvents(limit int) []Event {
	var ev []Event
	home, _ := os.UserHomeDir()
	for _, d := range []string{filepath.Join(home, "Library/Logs/DiagnosticReports"), "/Library/Logs/DiagnosticReports"} {
		ents, _ := os.ReadDir(d)
		for _, e := range ents {
			n := e.Name()
			ext := strings.ToLower(filepath.Ext(n))
			if e.IsDir() || (ext != ".ips" && ext != ".crash" && ext != ".panic" && ext != ".diag" && ext != ".hang" && ext != ".spin") {
				continue
			}
			info, err := e.Info()
			if err != nil || time.Since(info.ModTime()) > 14*24*time.Hour {
				continue
			}
			src := n
			if i := strings.IndexAny(n, "-_"); i > 0 {
				src = n[:i]
			}
			lvl := "crash"
			if ext == ".panic" {
				lvl = "critical"
			}
			msg := map[string]string{".ips": "relatório de travamento", ".crash": "relatório de travamento", ".panic": "kernel panic (o Mac reiniciou)", ".hang": "app parou de responder", ".spin": "app ficou travado (bolinha colorida)", ".diag": "diagnóstico de desempenho"}[ext]
			ev = append(ev, Event{Time: info.ModTime(), Source: clean(src, 60), Level: lvl, Message: msg + " — " + clean(n, 120)})
		}
	}
	return ev
}

func windowsEvents(limit int) []Event {
	out := strings.TrimSpace(run(30*time.Second, "powershell", "-NoProfile", "-Command",
		`$e=Get-WinEvent -FilterHashtable @{LogName='System','Application';Level=1,2;StartTime=(Get-Date).AddDays(-3)} -MaxEvents 80 -ErrorAction SilentlyContinue
if($e){ $e | ForEach-Object { @{t=[DateTimeOffset]::new($_.TimeCreated).ToUnixTimeSeconds();s=$_.ProviderName;l=$_.Level;m=(($_.Message -split "`+"`"+`n")[0])} } | ConvertTo-Json -Compress }`))
	if out == "" {
		return nil
	}
	if out[0] == '{' { // um único evento vem como objeto
		out = "[" + out + "]"
	}
	var rows []struct {
		T int64  `json:"t"`
		S string `json:"s"`
		L int    `json:"l"`
		M string `json:"m"`
	}
	if json.Unmarshal([]byte(out), &rows) != nil {
		return nil
	}
	var ev []Event
	for _, r := range rows {
		lvl := "error"
		if r.L == 1 {
			lvl = "critical"
		}
		ev = append(ev, Event{Time: time.Unix(r.T, 0), Source: clean(r.S, 60), Level: lvl, Message: clean(r.M, 300)})
	}
	return ev
}
