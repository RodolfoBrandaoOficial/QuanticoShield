// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package web

import (
	"encoding/json"
	"net/http"
	"strconv"
	"sync"
	"time"

	"quanticobit.com/qbshield/internal/core"
	"quanticobit.com/qbshield/internal/insights"
	"quanticobit.com/qbshield/internal/sysmon"
	"quanticobit.com/qbshield/internal/tools"
)

// cache curto para leituras caras (PowerShell no Windows etc.) — várias telas e o painel da bandeja pedem a toda hora.
type cacheEnt struct {
	at time.Time
	v  any
}

var (
	cmu   sync.Mutex
	cache = map[string]cacheEnt{}
)

func cached[T any](key string, ttl time.Duration, fn func() T) T {
	cmu.Lock()
	if e, ok := cache[key]; ok && time.Since(e.at) < ttl {
		cmu.Unlock()
		return e.v.(T)
	}
	cmu.Unlock()
	v := fn()
	cmu.Lock()
	cache[key] = cacheEnt{time.Now(), v}
	cmu.Unlock()
	return v
}

func (s *Server) registerPerf(mux *http.ServeMux, api func(string, func(http.ResponseWriter, *http.Request)) http.HandlerFunc) {
	local := func(fn http.HandlerFunc) http.HandlerFunc { // ações que mexem no computador: nunca pela API remota
		return func(w http.ResponseWriter, r *http.Request) {
			if s.Remote {
				fail(w, 403, "esta ação só está disponível no painel local")
				return
			}
			fn(w, r)
		}
	}

	mux.HandleFunc("/api/perf/overview", api("GET", func(w http.ResponseWriter, r *http.Request) {
		res := sysmon.GetResources()
		hl := sysmon.GetHealth()
		dt, df := insights.Disk(tools.UserHome())
		boot := cached("boot", 5*time.Minute, sysmon.BootTime)
		up := 0.0
		if !boot.IsZero() {
			up = time.Since(boot).Hours()
		}
		js(w, 200, map[string]any{
			"cpu": map[string]any{"pct": res.CPU, "info": cached("cpuinfo", 10*time.Second, sysmon.GetCPUInfo), "temp_c": hl.TempC},
			"mem": sysmon.GetMemInfo(), "procs": res.Procs,
			"disk_total": dt, "disk_free": df,
			"battery": cached("batt", 15*time.Second, sysmon.GetBatteryDetail),
			"net":     map[string]any{"known": hl.NetKnown, "up_bps": hl.NetUpBps, "down_bps": hl.NetDownBps},
			"boot":    boot, "uptime_hours": up, "model": hl.Model,
			"prefs": s.App.Eng.Config().Prefs,
		})
	}))
	mux.HandleFunc("/api/perf/procs", api("GET", func(w http.ResponseWriter, r *http.Request) {
		by := r.URL.Query().Get("by")
		if by != "cpu" {
			by = "mem"
		}
		n, _ := strconv.Atoi(r.URL.Query().Get("n"))
		js(w, 200, cached("procs-"+by+"-"+strconv.Itoa(n), 2*time.Second, func() []sysmon.ProcStat { return sysmon.TopProcs(by, n) }))
	}))
	mux.HandleFunc("/api/perf/kill", api("POST", local(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			PID   int  `json:"pid"`
			Force bool `json:"force"`
		}
		if json.NewDecoder(r.Body).Decode(&in) != nil {
			fail(w, 400, "json inválido")
			return
		}
		if err := sysmon.KillProc(in.PID, in.Force); err != nil {
			fail(w, 400, err.Error())
			return
		}
		cmu.Lock()
		cache = map[string]cacheEnt{}
		cmu.Unlock()
		js(w, 200, map[string]bool{"ok": true})
	})))
	mux.HandleFunc("/api/mem/clean", api("POST", local(func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Mode   string `json:"mode"`
			Prompt bool   `json:"prompt"`
		}
		_ = json.NewDecoder(r.Body).Decode(&in)
		if in.Mode != "forced" {
			in.Mode = "normal"
		}
		js(w, 200, sysmon.CleanMemory(in.Mode, in.Prompt))
	})))
	mux.HandleFunc("/api/perf/battery", api("GET", func(w http.ResponseWriter, r *http.Request) {
		js(w, 200, cached("batt", 15*time.Second, sysmon.GetBatteryDetail))
	}))
	mux.HandleFunc("/api/perf/events", api("GET", func(w http.ResponseWriter, r *http.Request) {
		js(w, 200, cached("events", 60*time.Second, func() []sysmon.Event {
			e := sysmon.RecentEvents(80)
			if e == nil {
				e = []sysmon.Event{}
			}
			return e
		}))
	}))
	mux.HandleFunc("/api/prefs", api("GET", func(w http.ResponseWriter, r *http.Request) {
		js(w, 200, map[string]any{"prefs": s.App.Eng.Config().Prefs, "tray_card_ids": core.TrayCardIDs})
	}))
	mux.HandleFunc("/api/prefs/save", api("POST", local(func(w http.ResponseWriter, r *http.Request) {
		var p core.Prefs
		if json.NewDecoder(r.Body).Decode(&p) != nil {
			fail(w, 400, "json inválido")
			return
		}
		cfg := s.App.Eng.Config()
		p.Normalize()
		cfg.Prefs = p
		if err := cfg.Save(); err != nil {
			fail(w, 500, err.Error())
			return
		}
		js(w, 200, map[string]any{"prefs": cfg.Prefs, "tray_card_ids": core.TrayCardIDs})
	})))
	mux.HandleFunc("/api/prefs/reset", api("POST", local(func(w http.ResponseWriter, r *http.Request) {
		cfg := s.App.Eng.Config()
		cfg.Prefs = core.DefaultPrefs()
		if err := cfg.Save(); err != nil {
			fail(w, 500, err.Error())
			return
		}
		js(w, 200, map[string]any{"prefs": cfg.Prefs, "tray_card_ids": core.TrayCardIDs})
	})))
}
