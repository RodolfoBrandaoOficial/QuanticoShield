// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
package web

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestHealthAndTrayPage(t *testing.T) {
	s, h := setup(t)
	tok := map[string]string{"X-QB-Token": s.Token}
	if w := do(h, "GET", "/api/health", "127.0.0.1:8765", nil, ""); w.Code != 401 {
		t.Fatalf("health sem token: %d", w.Code)
	}
	w := do(h, "GET", "/api/health", "127.0.0.1:8765", tok, "")
	if w.Code != 200 {
		t.Fatalf("health: %d %s", w.Code, w.Body.String())
	}
	var d struct {
		Level string `json:"level"`
		Label string `json:"label"`
		Rec   struct {
			Title, Button, Action string
		} `json:"recommendation"`
		DiskFree uint64 `json:"disk_free"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &d); err != nil {
		t.Fatal(err)
	}
	if d.Label == "" || d.Rec.Title == "" || d.Rec.Button == "" || (d.Level != "ok" && d.Level != "warn" && d.Level != "crit") {
		t.Errorf("resposta incompleta: %s", w.Body.String())
	}
	// o link da bandeja entrega a janelinha, sem token na URL final
	w = do(h, "GET", "/?t="+s.Token+"&tray=1", "127.0.0.1:8765", nil, "")
	if w.Code != 303 || w.Header().Get("Location") != "/tray.html" {
		t.Fatalf("tray redirect: %d %q", w.Code, w.Header().Get("Location"))
	}
	w = do(h, "GET", "/?t="+s.Token+"&app=1&page=space", "127.0.0.1:8765", nil, "")
	if w.Header().Get("Location") != "/?app=1&page=space" {
		t.Errorf("page não preservada: %q", w.Header().Get("Location"))
	}
	w = do(h, "GET", "/?t="+s.Token+"&app=1&page=../x", "127.0.0.1:8765", nil, "")
	if strings.Contains(w.Header().Get("Location"), "..") {
		t.Errorf("page inválida deveria ser descartada: %q", w.Header().Get("Location"))
	}
	// abrir o app sem gancho configurado é recusado
	if w := do(h, "POST", "/api/openapp", "127.0.0.1:8765", tok, `{"page":"space"}`); w.Code != 501 {
		t.Errorf("openapp sem gancho: %d", w.Code)
	}
	opened := ""
	s.OnOpenApp = func(p string) { opened = p }
	if w := do(h, "POST", "/api/openapp", "127.0.0.1:8765", tok, `{"page":"space"}`); w.Code != 200 || opened != "space" {
		t.Errorf("openapp: %d %q", w.Code, opened)
	}
	if w := do(h, "POST", "/api/openapp", "127.0.0.1:8765", tok, `{"page":"a/b"}`); w.Code != 400 {
		t.Errorf("page inválida: %d", w.Code)
	}
}
