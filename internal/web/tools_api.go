// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package web

import (
	"context"
	"crypto/hmac"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"net"
	"net/http"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"

	"quanticobit.com/qbshield/internal/core"
	"quanticobit.com/qbshield/internal/daemon"
	"quanticobit.com/qbshield/internal/sysmon"
	"quanticobit.com/qbshield/internal/tools"
)

// toolSession guarda o resultado da última análise. Ações destrutivas usam ÍNDICES desta lista —
// o cliente nunca informa caminhos para apagar (exceto o triturador, só no painel local).
type toolSession struct {
	mu      sync.Mutex
	large   []tools.BigFile
	apps    []tools.App
	startup []tools.StartupItem
	left    []tools.Leftover
	leftApp int
	lim     *limiter
}

var tsess = &toolSession{lim: &limiter{fail: map[string][]time.Time{}}}

func readJSON(r *http.Request, v any) error {
	d := json.NewDecoder(r.Body)
	d.DisallowUnknownFields()
	return d.Decode(v)
}

func (s *Server) localOnly(w http.ResponseWriter) bool {
	if s.Remote {
		fail(w, 403, "esta ação só está disponível no painel local (não via API remota)")
		return false
	}
	return true
}

// ---------- 2FA ----------

func (s *Server) twofaKey() []byte {
	h := sha256.Sum256([]byte("qb2fa|" + s.Token))
	return h[:]
}

func (s *Server) twofaCookie() string {
	exp := strconv.FormatInt(time.Now().Add(12*time.Hour).Unix(), 10)
	m := hmac.New(sha256.New, s.twofaKey())
	m.Write([]byte(exp))
	return exp + "." + hex.EncodeToString(m.Sum(nil))
}

func (s *Server) twofaCookieOK(r *http.Request) bool {
	c, err := r.Cookie("qb_2fa")
	if err != nil {
		return false
	}
	p := strings.SplitN(c.Value, ".", 2)
	if len(p) != 2 {
		return false
	}
	exp, err := strconv.ParseInt(p[0], 10, 64)
	if err != nil || time.Now().Unix() > exp {
		return false
	}
	m := hmac.New(sha256.New, s.twofaKey())
	m.Write([]byte(p[0]))
	want := hex.EncodeToString(m.Sum(nil))
	return subtle.ConstantTimeCompare([]byte(want), []byte(p[1])) == 1
}

func (s *Server) tokenEq(t string) bool {
	return len(t) == len(s.Token) && subtle.ConstantTimeCompare([]byte(t), []byte(s.Token)) == 1
}

func (s *Server) headerTokenOK(r *http.Request) bool {
	t := r.Header.Get("X-QB-Token")
	if t == "" {
		if a := r.Header.Get("Authorization"); strings.HasPrefix(a, "Bearer ") {
			t = a[7:]
		}
	}
	return t != "" && s.tokenEq(t)
}

func (s *Server) cookieTokenOK(r *http.Request) bool {
	c, err := r.Cookie("qb_token")
	return err == nil && s.tokenEq(c.Value)
}

// authOK: token por cabeçalho (SDK/API, que é um segredo de máquina) ou cookie do navegador — este
// exige também o 2.º fator quando o 2FA está ativo.
func (s *Server) authOK(r *http.Request) bool {
	if s.headerTokenOK(r) {
		return true
	}
	if !s.cookieTokenOK(r) {
		return false
	}
	if core.TwoFAEnabled() {
		return s.twofaCookieOK(r)
	}
	return true
}

func clientIP(r *http.Request) string {
	h, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return h
}

func (s *Server) login2fa(w http.ResponseWriter, r *http.Request) {
	if !s.cookieTokenOK(r) {
		fail(w, 401, "faça login com o token primeiro")
		return
	}
	ip := clientIP(r)
	if tsess.lim.blocked(ip) {
		fail(w, 429, "muitas tentativas; aguarde 10 minutos")
		return
	}
	var in struct {
		Code string `json:"code"`
	}
	if readJSON(r, &in) != nil || len(in.Code) > 32 {
		fail(w, 400, "requisição inválida")
		return
	}
	if !core.TwoFAVerify(in.Code) {
		tsess.lim.add(ip)
		fail(w, 401, "código incorreto")
		return
	}
	http.SetCookie(w, &http.Cookie{Name: "qb_2fa", Value: s.twofaCookie(), Path: "/", HttpOnly: true, Secure: s.Remote, SameSite: http.SameSiteStrictMode, MaxAge: 12 * 3600})
	js(w, 200, map[string]bool{"ok": true})
}

func (s *Server) registerTools(mux *http.ServeMux, api func(string, func(http.ResponseWriter, *http.Request)) http.HandlerFunc) {
	mux.HandleFunc("/login2fa", api("POST", s.login2fa))
	mux.HandleFunc("/api/assistant", api("GET", s.assistant))
	mux.HandleFunc("/api/quick/", api("GET", func(w http.ResponseWriter, r *http.Request) {
		cfg, db := s.App.Eng.Config(), s.App.Eng.DB()
		var f []core.Finding
		n := 0
		switch strings.TrimPrefix(r.URL.Path, "/api/quick/") {
		case "procs":
			f, n = sysmon.AuditProcesses(cfg, false), len(sysmon.Processes())
		case "net":
			f, n = sysmon.AuditNetwork(db, cfg, 60), len(sysmon.Connections())
		case "persist":
			f = sysmon.AuditPersistence(cfg, 7, false)
		default:
			fail(w, 404, "desconhecido")
			return
		}
		items := []core.Finding{}
		for _, x := range f {
			if x.Sev == "CRIT" || x.Sev == "WARN" {
				items = append(items, x)
			}
		}
		js(w, 200, map[string]any{"items": items, "count": n})
	}))
	mux.HandleFunc("/api/report", api("GET", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Content-Disposition", `attachment; filename="`+daemon.ReportName()+`"`)
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write([]byte(s.App.Report()))
	}))
	mux.HandleFunc("/api/about", api("GET", func(w http.ResponseWriter, r *http.Request) {
		st := s.App.Eng.DB().Stats
		host, _ := os.Hostname()
		js(w, 200, map[string]any{
			"product": "QuanticoShield", "version": core.Version, "developer": "Rodolfo Brandão (RodolfoBrandaoOficial)",
			"company": "QuanticoBit", "site": "https://quanticobit.com", "product_site": "https://shield.quanticobit.com",
			"repo": "https://github.com/RodolfoBrandaoOficial/QuanticoShield", "license": "MIT", "pix": "rodolfogustavobrandao@outlook.com",
			"os": runtime.GOOS, "arch": runtime.GOARCH, "go": runtime.Version(), "host": host, "data_dir": core.Home(),
			"db":               map[string]int{"hashes": st.HashSigs, "patterns": st.BodySigs, "yara": st.YaraRules, "ips": st.BadIPs},
			"windows_security": sysmon.WindowsSecurity(),
		})
	}))
	mux.HandleFunc("/api/guard", api("GET", func(w http.ResponseWriter, r *http.Request) {
		var ev []core.Event
		for _, e := range s.App.Events(0) {
			if e.Kind == "intruso" || e.Kind == "persistência" {
				ev = append(ev, e)
			}
		}
		if len(ev) > 60 {
			ev = ev[len(ev)-60:]
		}
		if ev == nil {
			ev = []core.Event{}
		}
		js(w, 200, map[string]any{"on": s.App.RealtimeOn(), "monitors": s.App.Guard.Monitors(), "events": ev})
	}))
	mux.HandleFunc("/api/scan/groups", api("GET", s.groupsGet))
	mux.HandleFunc("/api/scan/group", api("POST", s.groupAct))
	mux.HandleFunc("/api/quit", api("POST", func(w http.ResponseWriter, r *http.Request) {
		if !s.localOnly(w) {
			return
		}
		if s.OnQuit == nil {
			fail(w, 501, "indisponível")
			return
		}
		js(w, 200, map[string]bool{"ok": true})
		go s.OnQuit()
	}))

	// 2FA: configurar/desativar só no painel local. Redefinir sem código só pelo terminal.
	mux.HandleFunc("/api/2fa/status", api("GET", func(w http.ResponseWriter, r *http.Request) {
		js(w, 200, map[string]any{"enabled": core.TwoFAEnabled(), "recovery_left": core.TwoFARecoveryLeft()})
	}))
	mux.HandleFunc("/api/2fa/begin", api("POST", func(w http.ResponseWriter, r *http.Request) {
		if !s.localOnly(w) {
			return
		}
		sec, err := core.TwoFABegin()
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		js(w, 200, map[string]string{"secret": sec, "uri": core.TwoFAURI(sec, "painel")})
	}))
	mux.HandleFunc("/api/2fa/confirm", api("POST", func(w http.ResponseWriter, r *http.Request) {
		if !s.localOnly(w) {
			return
		}
		var in struct {
			Code string `json:"code"`
		}
		if readJSON(r, &in) != nil {
			fail(w, 400, "requisição inválida")
			return
		}
		rec, err := core.TwoFAConfirm(in.Code)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		// quem acabou de ativar já está autenticado
		http.SetCookie(w, &http.Cookie{Name: "qb_2fa", Value: s.twofaCookie(), Path: "/", HttpOnly: true, SameSite: http.SameSiteStrictMode, MaxAge: 12 * 3600})
		js(w, 200, map[string]any{"recovery": rec})
	}))
	mux.HandleFunc("/api/2fa/disable", api("POST", func(w http.ResponseWriter, r *http.Request) {
		if !s.localOnly(w) {
			return
		}
		var in struct {
			Code string `json:"code"`
		}
		if readJSON(r, &in) != nil {
			fail(w, 400, "requisição inválida")
			return
		}
		ip := clientIP(r)
		if tsess.lim.blocked(ip) {
			fail(w, 429, "muitas tentativas")
			return
		}
		if err := core.TwoFADisable(in.Code); err != nil {
			tsess.lim.add(ip)
			fail(w, 400, err.Error())
			return
		}
		js(w, 200, map[string]bool{"ok": true})
	}))

	// ---------- ferramentas ----------
	ctx := func(r *http.Request) context.Context { return r.Context() }

	mux.HandleFunc("/api/tools/junk", api("GET", func(w http.ResponseWriter, r *http.Request) {
		js(w, 200, tools.Analyze(ctx(r)))
	}))
	mux.HandleFunc("/api/tools/junk/clean", api("POST", func(w http.ResponseWriter, r *http.Request) {
		if !s.localOnly(w) {
			return
		}
		var in struct {
			IDs []string `json:"ids"`
		}
		if readJSON(r, &in) != nil || len(in.IDs) == 0 || len(in.IDs) > 20 {
			fail(w, 400, "requisição inválida")
			return
		}
		res := tools.Clean(ctx(r), in.IDs)
		s.App.Log("info", "limpeza", fmt.Sprintf("limpeza executada: %d categoria(s)", len(res)))
		js(w, 200, res)
	}))
	mux.HandleFunc("/api/tools/space", api("POST", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Path string `json:"path"`
		}
		if readJSON(r, &in) != nil {
			fail(w, 400, "requisição inválida")
			return
		}
		if in.Path != "" && !s.localOnly(w) {
			return
		}
		out, err := tools.SpaceLens(ctx(r), in.Path)
		if err != nil {
			fail(w, 400, err.Error())
			return
		}
		js(w, 200, map[string]any{"path": firstNonEmpty(in.Path, tools.UserHome()), "items": out})
	}))
	mux.HandleFunc("/api/tools/large", api("POST", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			MinMB     int `json:"min_mb"`
			OlderDays int `json:"older_days"`
		}
		if readJSON(r, &in) != nil || in.MinMB < 0 || in.OlderDays < 0 {
			fail(w, 400, "requisição inválida")
			return
		}
		l := tools.FindLarge(ctx(r), nil, in.MinMB, in.OlderDays, 200)
		tsess.mu.Lock()
		tsess.large = l
		tsess.mu.Unlock()
		js(w, 200, l)
	}))
	mux.HandleFunc("/api/tools/large/trash", api("POST", func(w http.ResponseWriter, r *http.Request) {
		if !s.localOnly(w) {
			return
		}
		var in struct {
			Idx []int `json:"idx"`
		}
		if readJSON(r, &in) != nil || len(in.Idx) == 0 || len(in.Idx) > 500 {
			fail(w, 400, "requisição inválida")
			return
		}
		tsess.mu.Lock()
		defer tsess.mu.Unlock()
		var moved, bad int
		var freed int64
		for _, i := range in.Idx {
			if i < 0 || i >= len(tsess.large) || tsess.large[i].Path == "" {
				bad++
				continue
			}
			f := tsess.large[i]
			if _, err := tools.Trash(f.Path); err != nil {
				bad++
				continue
			}
			tsess.large[i].Path = "" // não reaproveitar o índice
			moved++
			freed += f.Size
		}
		s.App.Log("info", "fundo-do-bau", fmt.Sprintf("%d arquivo(s) movidos para a lixeira", moved))
		js(w, 200, map[string]any{"moved": moved, "failed": bad, "freed": freed})
	}))

	mux.HandleFunc("/api/tools/apps", api("GET", func(w http.ResponseWriter, r *http.Request) {
		a := tools.ListApps(ctx(r))
		tsess.mu.Lock()
		tsess.apps = a
		tsess.mu.Unlock()
		js(w, 200, a)
	}))
	mux.HandleFunc("/api/tools/apps/leftovers", api("POST", func(w http.ResponseWriter, r *http.Request) {
		var in struct {
			Idx int `json:"idx"`
		}
		if readJSON(r, &in) != nil {
			fail(w, 400, "requisição inválida")
			return
		}
		tsess.mu.Lock()
		defer tsess.mu.Unlock()
		if in.Idx < 0 || in.Idx >= len(tsess.apps) {
			fail(w, 400, "índice inválido; recarregue a lista")
			return
		}
		tsess.left = tools.Leftovers(ctx(r), tsess.apps[in.Idx])
		tsess.leftApp = in.Idx
		js(w, 200, tsess.left)
	}))
	mux.HandleFunc("/api/tools/apps/uninstall", api("POST", func(w http.ResponseWriter, r *http.Request) {
		if !s.localOnly(w) {
			return
		}
		var in struct {
			Idx  int   `json:"idx"`
			Left []int `json:"leftovers"`
		}
		if readJSON(r, &in) != nil {
			fail(w, 400, "requisição inválida")
			return
		}
		tsess.mu.Lock()
		defer tsess.mu.Unlock()
		if in.Idx < 0 || in.Idx >= len(tsess.apps) {
			fail(w, 400, "índice inválido; recarregue a lista")
			return
		}
		var lo []tools.Leftover
		if tsess.leftApp == in.Idx {
			for _, i := range in.Left {
				if i >= 0 && i < len(tsess.left) {
					lo = append(lo, tsess.left[i])
				}
			}
		}
		res, err := tools.Uninstall(tsess.apps[in.Idx], lo)
		if err != nil {
			js(w, 400, map[string]any{"error": err.Error(), "result": res})
			return
		}
		s.App.Log("info", "desinstalador", "aplicativo removido: "+tsess.apps[in.Idx].Name)
		js(w, 200, res)
	}))
	mux.HandleFunc("/api/tools/updates", api("GET", func(w http.ResponseWriter, r *http.Request) {
		js(w, 200, tools.CheckUpdates())
	}))
	mux.HandleFunc("/api/tools/extensions", api("GET", func(w http.ResponseWriter, r *http.Request) {
		js(w, 200, tools.ListExtensions())
	}))
	mux.HandleFunc("/api/tools/startup", api("GET", func(w http.ResponseWriter, r *http.Request) {
		l := tools.ListStartup()
		tsess.mu.Lock()
		tsess.startup = l
		tsess.mu.Unlock()
		js(w, 200, l)
	}))
	mux.HandleFunc("/api/tools/startup/toggle", api("POST", func(w http.ResponseWriter, r *http.Request) {
		if !s.localOnly(w) {
			return
		}
		var in struct {
			Idx     int  `json:"idx"`
			Disable bool `json:"disable"`
		}
		if readJSON(r, &in) != nil {
			fail(w, 400, "requisição inválida")
			return
		}
		tsess.mu.Lock()
		defer tsess.mu.Unlock()
		if in.Idx < 0 || in.Idx >= len(tsess.startup) {
			fail(w, 400, "índice inválido; recarregue a lista")
			return
		}
		if err := tools.SetStartup(tsess.startup[in.Idx].Path, in.Disable); err != nil {
			fail(w, 400, err.Error())
			return
		}
		js(w, 200, map[string]bool{"ok": true})
	}))
	mux.HandleFunc("/api/tools/privacy", api("GET", func(w http.ResponseWriter, r *http.Request) {
		js(w, 200, tools.ListPrivacy(ctx(r)))
	}))
	mux.HandleFunc("/api/tools/privacy/clean", api("POST", func(w http.ResponseWriter, r *http.Request) {
		if !s.localOnly(w) {
			return
		}
		var in struct {
			IDs []string `json:"ids"`
		}
		if readJSON(r, &in) != nil || len(in.IDs) == 0 || len(in.IDs) > 40 {
			fail(w, 400, "requisição inválida")
			return
		}
		freed, errs := tools.CleanPrivacy(in.IDs)
		js(w, 200, map[string]any{"freed": freed, "errors": errs})
	}))
	mux.HandleFunc("/api/tools/shred", api("POST", func(w http.ResponseWriter, r *http.Request) {
		if !s.localOnly(w) {
			return
		}
		var in struct {
			Path    string `json:"path"`
			Passes  int    `json:"passes"`
			Confirm bool   `json:"confirm"`
		}
		if readJSON(r, &in) != nil || !in.Confirm {
			fail(w, 400, "confirmação obrigatória")
			return
		}
		if err := tools.Shred(in.Path, in.Passes); err != nil {
			fail(w, 400, err.Error())
			return
		}
		s.App.Log("warn", "triturador", "arquivo triturado: "+in.Path)
		js(w, 200, map[string]bool{"ok": true})
	}))
	mux.HandleFunc("/api/tools/maint", api("GET", func(w http.ResponseWriter, r *http.Request) {
		js(w, 200, tools.MaintTasks())
	}))
	mux.HandleFunc("/api/tools/maint/run", api("POST", func(w http.ResponseWriter, r *http.Request) {
		if !s.localOnly(w) {
			return
		}
		var in struct {
			ID string `json:"id"`
		}
		if readJSON(r, &in) != nil {
			fail(w, 400, "requisição inválida")
			return
		}
		out, err := tools.RunMaint(in.ID)
		if err != nil {
			js(w, 400, map[string]string{"error": err.Error(), "output": out})
			return
		}
		js(w, 200, map[string]string{"output": out})
	}))
}

func firstNonEmpty(a, b string) string {
	if a != "" {
		return a
	}
	return b
}
