// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
package web

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestQuickEndpointsAndGuard(t *testing.T) {
	s, h := setup(t)
	tok := map[string]string{"X-QB-Token": s.Token}
	for _, k := range []string{"procs", "net", "persist"} {
		w := do(h, "GET", "/api/quick/"+k, "127.0.0.1:8765", tok, "")
		if w.Code != 200 {
			t.Fatalf("quick/%s: %d %s", k, w.Code, w.Body.String())
		}
		var r struct {
			Items []any `json:"items"`
			Count int   `json:"count"`
		}
		if err := json.Unmarshal(w.Body.Bytes(), &r); err != nil {
			t.Fatalf("quick/%s JSON: %v", k, err)
		}
		if r.Items == nil {
			t.Errorf("quick/%s: items deve ser lista (não null)", k)
		}
	}
	if w := do(h, "GET", "/api/quick/xxx", "127.0.0.1:8765", tok, ""); w.Code != 404 && w.Code != 400 {
		t.Errorf("quick/xxx deveria recusar: %d", w.Code)
	}
	w := do(h, "GET", "/api/guard", "127.0.0.1:8765", tok, "")
	if w.Code != 200 {
		t.Fatalf("guard: %d", w.Code)
	}
	var g struct {
		Monitors []struct{ ID string } `json:"monitors"`
		Events   []any                 `json:"events"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &g); err != nil || len(g.Monitors) < 6 || g.Events == nil {
		t.Fatalf("guard JSON inesperado: %v %s", err, w.Body.String())
	}
	// sem token: recusa
	if w := do(h, "GET", "/api/guard", "127.0.0.1:8765", nil, ""); w.Code != 401 {
		t.Errorf("guard sem token: %d", w.Code)
	}
}

func TestReportAndAbout(t *testing.T) {
	s, h := setup(t)
	tok := map[string]string{"X-QB-Token": s.Token}
	w := do(h, "GET", "/api/report", "127.0.0.1:8765", tok, "")
	if w.Code != 200 || !strings.Contains(w.Header().Get("Content-Disposition"), ".log") {
		t.Fatalf("report: %d %v", w.Code, w.Header())
	}
	b := w.Body.String()
	for _, want := range []string{"relatório de segurança", "[AUDITORIA DO SISTEMA]", "Rodolfo Brandão"} {
		if !strings.Contains(b, want) {
			t.Errorf("relatório sem %q", want)
		}
	}
	if strings.Contains(b, s.Token) {
		t.Fatal("o relatório NÃO pode conter o token")
	}
	if w := do(h, "GET", "/api/report", "127.0.0.1:8765", nil, ""); w.Code != 401 {
		t.Errorf("report sem token: %d", w.Code)
	}
	w = do(h, "GET", "/api/about", "127.0.0.1:8765", tok, "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "RodolfoBrandaoOficial") {
		t.Fatalf("about: %d %s", w.Code, w.Body.String())
	}
}
