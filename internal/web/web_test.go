// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package web

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"quanticobit.com/qbshield/internal/daemon"
)

func setup(t *testing.T) (*Server, http.Handler) {
	t.Setenv("QBSHIELD_HOME", t.TempDir())
	a, err := daemon.New()
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(a.Shutdown)
	s := &Server{App: a, Token: strings.Repeat("ab", 32), Addr: "127.0.0.1:0"}
	return s, s.Handler()
}

func do(h http.Handler, method, path, host string, hdr map[string]string, body string) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	r.Host = host
	for k, v := range hdr {
		r.Header.Set(k, v)
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func TestAuthAndHost(t *testing.T) {
	s, h := setup(t)
	tok := map[string]string{"X-QB-Token": s.Token}
	if w := do(h, "GET", "/api/status", "127.0.0.1:8765", nil, ""); w.Code != 401 {
		t.Errorf("sem token: %d", w.Code)
	}
	if w := do(h, "GET", "/api/status", "127.0.0.1:8765", map[string]string{"X-QB-Token": "errado"}, ""); w.Code != 401 {
		t.Errorf("token errado: %d", w.Code)
	}
	if w := do(h, "GET", "/api/status", "127.0.0.1:8765", tok, ""); w.Code != 200 {
		t.Errorf("token certo: %d %s", w.Code, w.Body.String())
	}
	// DNS rebinding
	if w := do(h, "GET", "/api/status", "evil.example:8765", tok, ""); w.Code != 403 {
		t.Errorf("host externo: %d", w.Code)
	}
	// CSRF
	hd := map[string]string{"X-QB-Token": s.Token, "Origin": "http://evil.example"}
	if w := do(h, "POST", "/api/scan/cancel", "127.0.0.1:8765", hd, "{}"); w.Code != 403 {
		t.Errorf("origin externa: %d", w.Code)
	}
	// método errado
	if w := do(h, "GET", "/api/scan/start", "127.0.0.1:8765", tok, ""); w.Code != 405 {
		t.Errorf("método: %d", w.Code)
	}
}

func TestHeadersAndLoginLink(t *testing.T) {
	s, h := setup(t)
	w := do(h, "GET", "/api/status", "localhost:8765", map[string]string{"X-QB-Token": s.Token}, "")
	if !strings.Contains(w.Header().Get("Content-Security-Policy"), "default-src 'none'") {
		t.Error("CSP ausente")
	}
	if w := do(h, "GET", "/", "127.0.0.1:8765", nil, ""); w.Code != 401 {
		t.Errorf("raiz sem token: %d", w.Code)
	}
	if w := do(h, "GET", "/?t=nope", "127.0.0.1:8765", nil, ""); w.Code != 401 {
		t.Errorf("token inválido: %d", w.Code)
	}
	w = do(h, "GET", "/?t="+s.Token, "127.0.0.1:8765", nil, "")
	if w.Code != 303 || !strings.Contains(w.Header().Get("Set-Cookie"), "HttpOnly") || !strings.Contains(w.Header().Get("Set-Cookie"), "SameSite=Strict") {
		t.Errorf("login por link: %d %v", w.Code, w.Header())
	}
	w = do(h, "GET", "/", "127.0.0.1:8765", map[string]string{"Cookie": "qb_token=" + s.Token}, "")
	if w.Code != 200 || !strings.Contains(w.Body.String(), "QuanticoShield") {
		t.Errorf("página: %d", w.Code)
	}
	if w := do(h, "GET", "/app.js", "127.0.0.1:8765", map[string]string{"Cookie": "qb_token=" + s.Token}, ""); w.Code != 200 {
		t.Errorf("app.js: %d", w.Code)
	}
}

func TestScanAndQuarantineEndpoints(t *testing.T) {
	s, h := setup(t)
	tok := map[string]string{"X-QB-Token": s.Token, "Content-Type": "application/json"}
	if w := do(h, "POST", "/api/scan/start", "127.0.0.1:1", tok, `{"mode":"custom","paths":["/nao/existe"]}`); w.Code != 409 {
		t.Errorf("caminho inválido: %d", w.Code)
	}
	if w := do(h, "POST", "/api/scan/start", "127.0.0.1:1", tok, `{"mode":"xx"}`); w.Code != 409 {
		t.Errorf("modo inválido: %d", w.Code)
	}
	// restaurar com id malicioso
	if w := do(h, "POST", "/api/quarantine/restore", "127.0.0.1:1", tok, `{"ID":"../../etc/passwd"}`); w.Code != 400 {
		t.Errorf("id malicioso: %d", w.Code)
	}
	// configurações: ip inválido é descartado
	w := do(h, "POST", "/api/settings/save", "127.0.0.1:1", tok, `{"allow_ips":["1.2.3.4","<script>"]}`)
	if w.Code != 200 || strings.Contains(w.Body.String(), "script") {
		t.Errorf("settings: %d %s", w.Code, w.Body.String())
	}
}

func httptestReq(method, path string) *http.Request {
	r := httptest.NewRequest(method, path, nil)
	r.Host = "127.0.0.1:8765"
	return r
}

func serve(h http.Handler, r *http.Request) *httptest.ResponseRecorder {
	w := httptest.NewRecorder()
	h.ServeHTTP(w, r)
	return w
}

func bodyOf(s string) io.ReadCloser { return io.NopCloser(strings.NewReader(s)) }
