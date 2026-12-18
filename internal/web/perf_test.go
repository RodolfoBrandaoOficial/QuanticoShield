// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
package web

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestPerfAPIs(t *testing.T) {
	s, h := setup(t)
	tok := map[string]string{"X-QB-Token": s.Token}
	for _, p := range []string{"/api/perf/overview", "/api/perf/procs?by=mem&n=5", "/api/perf/battery", "/api/perf/events", "/api/prefs"} {
		if w := do(h, "GET", p, "127.0.0.1:8765", nil, ""); w.Code != 401 {
			t.Errorf("%s sem token: %d", p, w.Code)
		}
		if w := do(h, "GET", p, "127.0.0.1:8765", tok, ""); w.Code != 200 {
			t.Errorf("%s: %d %s", p, w.Code, w.Body.String())
		}
	}
	// eventos nunca devolve null
	if w := do(h, "GET", "/api/perf/events", "127.0.0.1:8765", tok, ""); strings.TrimSpace(w.Body.String()) == "null" {
		t.Error("events retornou null")
	}
	// recusa encerrar o próprio processo e pids inválidos
	if w := do(h, "POST", "/api/perf/kill", "127.0.0.1:8765", tok, `{"pid":`+itoa(os.Getpid())+`,"force":true}`); w.Code == 200 {
		t.Errorf("encerrou o próprio processo!")
	}
	for _, b := range []string{`{"pid":0}`, `{"pid":1}`, `{"pid":-4}`} {
		if w := do(h, "POST", "/api/perf/kill", "127.0.0.1:8765", tok, b); w.Code == 200 {
			t.Errorf("kill %s deveria ser recusado", b)
		}
	}
	// modo de limpeza inválido
	if w := do(h, "POST", "/api/mem/clean", "127.0.0.1:8765", tok, `{"mode":"rm -rf"}`); w.Code == 200 {
		var r struct{ Mode string }
		_ = json.Unmarshal(w.Body.Bytes(), &r)
		if r.Mode != "normal" {
			t.Errorf("modo desconhecido deve cair em normal: %q", r.Mode)
		}
	}
}

func TestPrefsAPI(t *testing.T) {
	s, h := setup(t)
	tok := map[string]string{"X-QB-Token": s.Token}
	body := `{"hidden_pages":["space","settings","customize"],"tray_cards":["memory","disk"],"warn_disk_pct":15,"warn_ram_pct":500,"warn_battery_pct":30,"warn_temp_c":90,"uptime_warn_days":7,"panel_refresh_sec":5}`
	w := do(h, "POST", "/api/prefs/save", "127.0.0.1:8765", tok, body)
	if w.Code != 200 {
		t.Fatalf("save: %d %s", w.Code, w.Body.String())
	}
	var r struct {
		Prefs struct {
			HiddenPages []string `json:"hidden_pages"`
			TrayCards   []string `json:"tray_cards"`
			WarnRAMPct  int      `json:"warn_ram_pct"`
			WarnDiskPct int      `json:"warn_disk_pct"`
		} `json:"prefs"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &r)
	if len(r.Prefs.HiddenPages) != 1 || r.Prefs.HiddenPages[0] != "space" {
		t.Errorf("settings/customize não podem ser escondidas: %v", r.Prefs.HiddenPages)
	}
	if r.Prefs.WarnRAMPct > 99 || r.Prefs.WarnDiskPct != 15 || r.Prefs.TrayCards[0] != "memory" {
		t.Errorf("prefs: %+v", r.Prefs)
	}
	// o painel rápido respeita a ordem escolhida
	w = do(h, "GET", "/api/health", "127.0.0.1:8765", tok, "")
	var hl struct {
		TrayCards []string `json:"tray_cards"`
		Refresh   int      `json:"refresh_sec"`
	}
	_ = json.Unmarshal(w.Body.Bytes(), &hl)
	if len(hl.TrayCards) != 2 || hl.TrayCards[0] != "memory" || hl.Refresh != 5 {
		t.Errorf("health não usou as prefs: %s", w.Body.String())
	}
	// JSON inválido e reset
	if w := do(h, "POST", "/api/prefs/save", "127.0.0.1:8765", tok, `{bad`); w.Code != 400 {
		t.Errorf("json inválido: %d", w.Code)
	}
	if w := do(h, "POST", "/api/prefs/reset", "127.0.0.1:8765", tok, `{}`); w.Code != 200 || !strings.Contains(w.Body.String(), `"warn_ram_pct":90`) {
		t.Errorf("reset: %d %s", w.Code, w.Body.String())
	}
}
