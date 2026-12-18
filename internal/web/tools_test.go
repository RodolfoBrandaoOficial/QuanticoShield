// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package web

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"quanticobit.com/qbshield/internal/core"
)

func TestTwoFAFlow(t *testing.T) {
	s, h := setup(t)
	tokc := &http.Cookie{Name: "qb_token", Value: s.Token}
	get := func(path string, extra ...*http.Cookie) int {
		r := httptestReq("GET", path)
		r.AddCookie(tokc)
		for _, c := range extra {
			r.AddCookie(c)
		}
		w := serve(h, r)
		return w.Code
	}
	if get("/api/status") != 200 {
		t.Fatal("sem 2FA o cookie deveria bastar")
	}
	sec, err := core.TwoFABegin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := core.TwoFAConfirm(core.TOTPAt(sec, time.Now())); err != nil {
		t.Fatal(err)
	}
	if get("/api/status") != 401 {
		t.Fatal("com 2FA ativo o cookie sozinho NÃO pode bastar")
	}
	// token por cabeçalho (SDK) continua funcionando
	if w := do(h, "GET", "/api/status", "127.0.0.1:8765", map[string]string{"X-QB-Token": s.Token}, ""); w.Code != 200 {
		t.Fatalf("API por cabeçalho: %d", w.Code)
	}
	// código errado
	r := httptestReq("POST", "/login2fa")
	r.AddCookie(tokc)
	r.Body = bodyOf(`{"code":"000000"}`)
	if w := serve(h, r); w.Code != 401 {
		t.Fatalf("código errado: %d", w.Code)
	}
	// código certo (próximo passo de tempo para não colidir com o anti-replay do confirm)
	code := core.TOTPAt(sec, time.Now().Add(30*time.Second))
	r = httptestReq("POST", "/login2fa")
	r.AddCookie(tokc)
	r.Body = bodyOf(`{"code":"` + code + `"}`)
	w := serve(h, r)
	if w.Code != 200 {
		t.Fatalf("código certo: %d %s", w.Code, w.Body.String())
	}
	var c2 *http.Cookie
	for _, c := range w.Result().Cookies() {
		if c.Name == "qb_2fa" {
			c2 = c
		}
	}
	if c2 == nil || !c2.HttpOnly {
		t.Fatal("cookie 2FA ausente/não HttpOnly")
	}
	if get("/api/status", c2) != 200 {
		t.Fatal("com 2.º fator deveria entrar")
	}
	if get("/api/status", &http.Cookie{Name: "qb_2fa", Value: "123.abcd"}) != 401 {
		t.Fatal("cookie forjado aceito")
	}
	// reset pelo terminal
	if err := core.TwoFAReset(); err != nil || get("/api/status") != 200 {
		t.Fatal("reset deveria liberar")
	}
}

func TestToolsLocalOnlyAndIndexes(t *testing.T) {
	s, h := setup(t)
	home := t.TempDir()
	t.Setenv("HOME", home)
	tok := map[string]string{"X-QB-Token": s.Token}
	// remoto: ações destrutivas negadas
	s.Remote = true
	for _, p := range []string{"/api/tools/junk/clean", "/api/tools/shred", "/api/tools/large/trash", "/api/tools/apps/uninstall", "/api/tools/maint/run", "/api/tools/privacy/clean", "/api/tools/startup/toggle", "/api/2fa/begin"} {
		if w := do(h, "POST", p, "x:1", tok, `{"ids":["cache_usuario"],"idx":[0],"path":"/tmp/x","confirm":true,"id":"dns"}`); w.Code != 403 {
			t.Errorf("%s remoto deveria ser 403, veio %d", p, w.Code)
		}
	}
	s.Remote = false
	// local: índice inexistente é recusado; caminho enviado pelo cliente é ignorado/inválido
	if w := do(h, "POST", "/api/tools/large/trash", "127.0.0.1:1", tok, `{"idx":[5]}`); w.Code != 200 || !strings.Contains(w.Body.String(), `"moved":0`) {
		t.Errorf("índice inválido: %d %s", w.Code, w.Body.String())
	}
	if w := do(h, "POST", "/api/tools/large/trash", "127.0.0.1:1", tok, `{"idx":[0],"path":"/etc/passwd"}`); w.Code != 400 {
		t.Errorf("campo desconhecido deveria ser 400: %d", w.Code)
	}
	if w := do(h, "POST", "/api/tools/shred", "127.0.0.1:1", tok, `{"path":"/etc/passwd","confirm":true}`); w.Code != 400 {
		t.Errorf("shred de /etc/passwd: %d", w.Code)
	}
	if w := do(h, "POST", "/api/tools/shred", "127.0.0.1:1", tok, `{"path":"/tmp/x"}`); w.Code != 400 {
		t.Errorf("shred sem confirmação: %d", w.Code)
	}
	if w := do(h, "POST", "/api/tools/maint/run", "127.0.0.1:1", tok, `{"id":"rm -rf /"}`); w.Code != 400 {
		t.Errorf("maint arbitrário: %d", w.Code)
	}
	// fluxo real: junk -> clean
	cf := filepath.Join(home, ".cache", "a", "b.bin")
	_ = os.MkdirAll(filepath.Dir(cf), 0o755)
	_ = os.WriteFile(cf, make([]byte, 4096), 0o644)
	if w := do(h, "GET", "/api/tools/junk", "127.0.0.1:1", tok, ""); w.Code != 200 || !strings.Contains(w.Body.String(), "cache_usuario") {
		t.Fatalf("junk: %d %s", w.Code, w.Body.String())
	}
	if w := do(h, "POST", "/api/tools/junk/clean", "127.0.0.1:1", tok, `{"ids":["cache_usuario"]}`); w.Code != 200 {
		t.Fatalf("clean: %d", w.Code)
	}
	if _, err := os.Stat(cf); err == nil {
		t.Fatal("cache deveria ter sido limpo")
	}
	if w := do(h, "GET", "/api/assistant", "127.0.0.1:1", tok, ""); w.Code != 200 || !strings.Contains(w.Body.String(), `"score"`) {
		t.Fatalf("assistente: %d %s", w.Code, w.Body.String())
	}
}
