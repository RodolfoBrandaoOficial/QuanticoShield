// QuanticoBit.com — feito por Rodolfo Brandão · disponibilizado gratuitamente
package web

import (
	"context"
	"net/http"
	"sync"
	"time"

	"quanticobit.com/qbshield/internal/core"
	"quanticobit.com/qbshield/internal/insights"
	"quanticobit.com/qbshield/internal/sysmon"
	"quanticobit.com/qbshield/internal/tools"
)

var (
	asMu    sync.Mutex
	asJunk  int64
	asJunkT time.Time
)

func junkBytes(ctx context.Context) int64 {
	asMu.Lock()
	defer asMu.Unlock()
	if time.Since(asJunkT) < 10*time.Minute {
		return asJunk
	}
	c, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	var t int64
	for _, k := range tools.Analyze(c) {
		t += k.Size
	}
	asJunk, asJunkT = t, time.Now()
	return t
}

func (s *Server) assistant(w http.ResponseWriter, r *http.Request) {
	in := insights.Input{Realtime: s.App.RealtimeOn(), TwoFA: core.TwoFAEnabled()}
	f, at := s.App.Findings()
	for _, x := range f {
		switch x.Sev {
		case "CRIT":
			in.AuditCrit++
		case "WARN":
			in.AuditWarn++
		}
	}
	in.AuditTime = at
	if j := s.App.LastJob(); j != nil {
		snap := j.Snapshot()
		in.Threats = len(snap.Threats)
		in.LastScan = snap.Ended
	}
	if lu, _ := s.App.LastUpdate(); !lu.IsZero() {
		in.LastUpdate = lu
	}
	in.Quarantined = len(s.App.Q.List())
	in.JunkBytes = junkBytes(r.Context())
	for _, it := range tools.ListStartup() {
		if it.Scope == "usuario" && !it.Disabled {
			in.StartupUser++
		}
	}
	for _, e := range tools.ListExtensions() {
		if e.Risky {
			in.RiskyExt++
		}
	}
	in.DiskTotal, in.DiskFree = insights.Disk(tools.UserHome())
	res := sysmon.GetResources()
	in.CPU, in.RAM = res.CPU, res.RAM
	hist := insights.LoadHistory()
	rep := insights.Analyze(in, hist)
	insights.Save(rep.History)
	js(w, 200, rep)
}
