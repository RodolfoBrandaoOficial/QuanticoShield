// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

// Package web serve o painel local do QuanticoShield. Escuta SOMENTE em loopback,
// exige token, valida Host/Origin e envia CSP estrita.
package web

import (
	"crypto/subtle"
	"embed"
	"encoding/json"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"quanticobit.com/qbshield/internal/core"
	"quanticobit.com/qbshield/internal/daemon"
	"quanticobit.com/qbshield/internal/insights"
	"quanticobit.com/qbshield/internal/sysmon"
	"quanticobit.com/qbshield/internal/tools"
)

//go:embed static
var staticFS embed.FS

type Server struct {
	App   *daemon.App
	Token string
	Addr  string
	// Remote: servidor exposto na rede (HTTPS + token próprio); a checagem de Host loopback não se aplica.
	Remote bool
	// OnQuit: encerrar o processo em segundo plano (usado por `qbshield app --stop`; só painel local).
	OnQuit func()
	// OnOpenApp: abre a janela principal (usado pelo painel rápido da bandeja); só painel local.
	OnOpenApp func(page string)
}

func (s *Server) hostOK(r *http.Request) bool {
	if s.Remote {
		return true
	}
	h, _, err := net.SplitHostPort(r.Host)
	if err != nil {
		h = r.Host
	}
	return h == "127.0.0.1" || h == "localhost" || h == "[::1]" || h == "::1"
}

func (s *Server) tokenOK(r *http.Request) bool { return s.authOK(r) }

var pageRe = regexp.MustCompile(`^[a-z_]{1,20}$`)

func sec(w http.ResponseWriter) {
	h := w.Header()
	h.Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; img-src 'self' data:; connect-src 'self'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	h.Set("X-Content-Type-Options", "nosniff")
	h.Set("X-Frame-Options", "DENY")
	h.Set("Referrer-Policy", "no-referrer")
	h.Set("Cache-Control", "no-store")
	h.Set("Cross-Origin-Resource-Policy", "same-origin")
}

func js(w http.ResponseWriter, code int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(v)
}

func fail(w http.ResponseWriter, code int, msg string) { js(w, code, map[string]string{"error": msg}) }

func (s *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	sub, _ := fs.Sub(staticFS, "static")
	files := http.FileServer(http.FS(sub))

	api := func(method string, fn func(http.ResponseWriter, *http.Request)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			if r.Method != method {
				fail(w, 405, "método não permitido")
				return
			}
			if method != http.MethodGet {
				// proteção contra CSRF: a origem precisa ser o próprio painel
				if o := r.Header.Get("Origin"); o != "" {
					u, err := url.Parse(o)
					if err != nil || u.Host != r.Host {
						fail(w, 403, "origem inválida")
						return
					}
				}
				r.Body = http.MaxBytesReader(w, r.Body, 1<<20)
			}
			fn(w, r)
		}
	}

	mux.HandleFunc("/api/status", api("GET", s.status))
	mux.HandleFunc("/api/health", api("GET", s.health))
	mux.HandleFunc("/api/openapp", api("POST", func(w http.ResponseWriter, r *http.Request) {
		var in struct{ Page string }
		_ = json.NewDecoder(r.Body).Decode(&in)
		if s.Remote || s.OnOpenApp == nil {
			fail(w, 501, "não disponível neste modo")
			return
		}
		if in.Page != "" && !pageRe.MatchString(in.Page) {
			fail(w, 400, "página inválida")
			return
		}
		s.OnOpenApp(in.Page)
		js(w, 200, map[string]bool{"ok": true})
	}))
	mux.HandleFunc("/api/scan/start", api("POST", s.scanStart))
	mux.HandleFunc("/api/scan/status", api("GET", s.scanStatus))
	mux.HandleFunc("/api/scan/cancel", api("POST", s.scanCancel))
	mux.HandleFunc("/api/quarantine", api("GET", func(w http.ResponseWriter, r *http.Request) { js(w, 200, s.App.Q.List()) }))
	mux.HandleFunc("/api/quarantine/add", api("POST", s.qAdd))
	mux.HandleFunc("/api/quarantine/restore", api("POST", s.qRestore))
	mux.HandleFunc("/api/quarantine/delete", api("POST", s.qDelete))
	mux.HandleFunc("/api/audit", api("POST", func(w http.ResponseWriter, r *http.Request) {
		f := s.App.RunAudit()
		js(w, 200, map[string]any{"findings": f, "time": time.Now()})
	}))
	mux.HandleFunc("/api/audit/last", api("GET", func(w http.ResponseWriter, r *http.Request) {
		f, t := s.App.Findings()
		js(w, 200, map[string]any{"findings": f, "time": t})
	}))
	mux.HandleFunc("/api/net", api("GET", s.netView))
	mux.HandleFunc("/api/update", api("POST", func(w http.ResponseWriter, r *http.Request) {
		rep, err := s.App.Update()
		if err != nil {
			fail(w, 409, err.Error())
			return
		}
		js(w, 200, rep)
	}))
	mux.HandleFunc("/api/events", api("GET", func(w http.ResponseWriter, r *http.Request) { js(w, 200, s.App.Events(200)) }))
	mux.HandleFunc("/api/realtime", api("POST", func(w http.ResponseWriter, r *http.Request) {
		var b struct{ On bool }
		if json.NewDecoder(r.Body).Decode(&b) != nil {
			fail(w, 400, "json inválido")
			return
		}
		s.App.SetRealtime(b.On)
		cfg := s.App.Eng.Config()
		cfg.RealtimeEnabled = b.On
		_ = cfg.Save()
		js(w, 200, map[string]bool{"on": b.On})
	}))
	mux.HandleFunc("/api/settings", api("GET", func(w http.ResponseWriter, r *http.Request) { js(w, 200, s.App.Eng.Config()) }))
	mux.HandleFunc("/api/settings/save", api("POST", s.settingsSave))

	root := func(w http.ResponseWriter, r *http.Request) {
		if !s.hostOK(r) {
			http.Error(w, "host inválido", 403)
			return
		}
		sec(w)
		// login por link: /?t=TOKEN grava cookie HttpOnly e redireciona limpo
		if t := r.URL.Query().Get("t"); t != "" {
			if len(t) == len(s.Token) && subtle.ConstantTimeCompare([]byte(t), []byte(s.Token)) == 1 {
				http.SetCookie(w, &http.Cookie{Name: "qb_token", Value: t, Path: "/", HttpOnly: true, Secure: s.Remote, SameSite: http.SameSiteStrictMode, MaxAge: 86400 * 7})
				dst := "/"
				if r.URL.Query().Get("tray") == "1" {
					dst = "/tray.html" // painel rápido da bandeja (janelinha/popover)
				} else if r.URL.Query().Get("app") == "1" {
					dst = "/?app=1" // só a marca do modo janela; o token nunca fica na URL
					if pg := r.URL.Query().Get("page"); pageRe.MatchString(pg) {
						dst += "&page=" + pg
					}
				}
				http.Redirect(w, r, dst, http.StatusSeeOther)
				return
			}
			http.Error(w, "token inválido", 401)
			return
		}
		if s.cookieTokenOK(r) && core.TwoFAEnabled() && !s.twofaCookieOK(r) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(401)
			fmt.Fprint(w, `<!doctype html><html lang="pt-BR"><meta charset=utf-8><title>QuanticoShield</title><link rel="icon" href="/favicon.png"><link rel="stylesheet" href="/login.css"><body><div class="box"><img src="/logo.png" alt="QuanticoBit"><h2>Verificação em duas etapas</h2><p>Digite o código de 6 dígitos do seu aplicativo autenticador (ou um código de recuperação).</p><input id="code" autocomplete="one-time-code" inputmode="numeric" maxlength="32" autofocus placeholder="000000"><button id="go">Entrar</button><p id="msg" class="err"></p></div><script src="/login2fa.js"></script></body></html>`)
			return
		}
		if !s.tokenOK(r) {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			w.WriteHeader(401)
			fmt.Fprint(w, `<!doctype html><html lang="pt-BR"><meta charset=utf-8><title>QuanticoShield</title><link rel="icon" href="/favicon.png"><link rel="stylesheet" href="/login.css"><body><div class="box"><img src="/logo.png" alt="QuanticoBit"><h2>QuanticoShield</h2><p>Acesso protegido. Abra o link com token impresso no terminal ao iniciar (<code>qbshield ui</code>), ou use <code>/?t=SEU_TOKEN</code>.</p></div></body></html>`)
			return
		}
		files.ServeHTTP(w, r)
	}
	mux.HandleFunc("/api/version", api("GET", func(w http.ResponseWriter, r *http.Request) {
		js(w, 200, map[string]string{"name": "QuanticoShield", "version": core.Version})
	}))
	mux.HandleFunc("/api/system", api("GET", func(w http.ResponseWriter, r *http.Request) {
		dt, df := insights.Disk(tools.UserHome())
		js(w, 200, map[string]any{"res": sysmon.GetResources(), "processes": len(sysmon.Processes()), "disk_total": dt, "disk_free": df})
	}))
	s.registerTools(mux, api)
	s.registerPerf(mux, api)
	mux.HandleFunc("/login2fa.js", assetOpen(files))
	mux.HandleFunc("/logo.png", assetOpen(files))
	mux.HandleFunc("/icon.png", assetOpen(files))
	mux.HandleFunc("/favicon.png", assetOpen(files))
	mux.HandleFunc("/login.css", assetOpen(files))
	mux.HandleFunc("/", root)

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !s.hostOK(r) { // anti DNS-rebinding
			http.Error(w, "host inválido", 403)
			return
		}
		if strings.HasPrefix(r.URL.Path, "/api/") {
			sec(w)
			if !s.tokenOK(r) {
				fail(w, 401, "não autorizado")
				return
			}
		}
		mux.ServeHTTP(w, r)
	})
}

func (s *Server) ListenAndServe() error {
	if err := s.App.Eng.Config().Validate(); err != nil {
		return err
	}
	srv := &http.Server{Addr: s.Addr, Handler: s.Handler(), ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 20 * time.Minute, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10}
	return srv.ListenAndServe()
}

// ---------------------------------------------------------------- handlers

func (s *Server) status(w http.ResponseWriter, r *http.Request) {
	st := s.App.Eng.DB().Stats
	lu, _ := s.App.LastUpdate()
	cfg := s.App.Eng.Config()
	var last any
	if j := s.App.LastJob(); j != nil {
		last = j.Snapshot()
	}
	_, at := s.App.Findings()
	f, _ := s.App.Findings()
	crit, warn := 0, 0
	for _, x := range f {
		switch x.Sev {
		case "CRIT":
			crit++
		case "WARN":
			warn++
		}
	}
	res := sysmon.GetResources()
	js(w, 200, map[string]any{
		"version": core.Version, "uptime": int(time.Since(s.App.Started).Seconds()),
		"realtime": s.App.RealtimeOn(), "db": st, "last_update": lu, "last_scan": last,
		"auto_quarantine": cfg.AutoQuarantine, "res": res, "quarantined": len(s.App.Q.List()),
		"audit_time": at, "audit_crit": crit, "audit_warn": warn,
	})
}

func (s *Server) scanStart(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Mode  string   `json:"mode"`
		Paths []string `json:"paths"`
	}
	if json.NewDecoder(r.Body).Decode(&b) != nil {
		fail(w, 400, "json inválido")
		return
	}
	j, err := s.App.StartScan(b.Mode, b.Paths)
	if err != nil {
		fail(w, 409, err.Error())
		return
	}
	js(w, 200, map[string]string{"id": j.ID})
}

func (s *Server) scanStatus(w http.ResponseWriter, r *http.Request) {
	j := s.App.Job(r.URL.Query().Get("id"))
	if j == nil {
		if j = s.App.LastJob(); j == nil {
			fail(w, 404, "nenhuma varredura")
			return
		}
	}
	js(w, 200, j.Snapshot())
}

func (s *Server) scanCancel(w http.ResponseWriter, r *http.Request) {
	if j := s.App.LastJob(); j != nil {
		j.Cancel()
	}
	js(w, 200, map[string]bool{"ok": true})
}

// qAdd isola uma detecção da última varredura (o cliente só informa o índice, nunca um caminho).
func (s *Server) qAdd(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Index int  `json:"index"`
		All   bool `json:"all"`
	}
	if json.NewDecoder(r.Body).Decode(&b) != nil {
		fail(w, 400, "json inválido")
		return
	}
	j := s.App.LastJob()
	if j == nil {
		fail(w, 404, "nenhuma varredura")
		return
	}
	th := j.Snapshot().Threats
	n := 0
	for i, d := range th {
		if b.All || i == b.Index {
			if err := s.App.Quarantine(d); err == nil {
				n++
			}
		}
	}
	js(w, 200, map[string]int{"isolados": n})
}

func (s *Server) qRestore(w http.ResponseWriter, r *http.Request) {
	var b struct {
		ID    string `json:"id"`
		Force bool   `json:"force"`
	}
	if json.NewDecoder(r.Body).Decode(&b) != nil {
		fail(w, 400, "json inválido")
		return
	}
	p, err := s.App.Q.Restore(b.ID, "", b.Force)
	if err != nil {
		fail(w, 400, err.Error())
		return
	}
	s.App.Log("warn", "quarentena", "restaurado: "+p)
	js(w, 200, map[string]string{"path": p})
}

func (s *Server) qDelete(w http.ResponseWriter, r *http.Request) {
	var b struct{ ID string }
	if json.NewDecoder(r.Body).Decode(&b) != nil {
		fail(w, 400, "json inválido")
		return
	}
	if err := s.App.Q.Delete(b.ID); err != nil {
		fail(w, 400, err.Error())
		return
	}
	s.App.Log("info", "quarentena", "removido definitivamente: "+b.ID)
	js(w, 200, map[string]bool{"ok": true})
}

func (s *Server) netView(w http.ResponseWriter, r *http.Request) {
	conns := sysmon.Connections()
	if len(conns) > 600 {
		conns = conns[:600]
	}
	f := sysmon.AuditNetwork(s.App.Eng.DB(), s.App.Eng.Config(), 60)
	js(w, 200, map[string]any{"conns": conns, "findings": f})
}

func (s *Server) settingsSave(w http.ResponseWriter, r *http.Request) {
	var b struct {
		AutoQuarantine  *bool    `json:"auto_quarantine"`
		NetMonitor      *bool    `json:"net_monitor"`
		ScanArchives    *bool    `json:"scan_archives"`
		Heuristics      *bool    `json:"heuristics"`
		AutoUpdateHours *int     `json:"auto_update_hours"`
		Exclusions      []string `json:"exclusions"`
		AllowIPs        []string `json:"allow_ips"`
	}
	if json.NewDecoder(r.Body).Decode(&b) != nil {
		fail(w, 400, "json inválido")
		return
	}
	cfg := s.App.Eng.Config()
	if b.AutoQuarantine != nil {
		cfg.AutoQuarantine = *b.AutoQuarantine
	}
	if b.NetMonitor != nil {
		cfg.NetMonitor = *b.NetMonitor
	}
	if b.ScanArchives != nil {
		cfg.ScanArchives = *b.ScanArchives
	}
	if b.Heuristics != nil {
		cfg.HeuristicsOn = *b.Heuristics
	}
	if b.AutoUpdateHours != nil && *b.AutoUpdateHours >= 0 && *b.AutoUpdateHours <= 720 {
		cfg.AutoUpdateHours = *b.AutoUpdateHours
	}
	if b.Exclusions != nil {
		cfg.Exclusions = clip(b.Exclusions, 200)
	}
	if b.AllowIPs != nil {
		var ok []string
		for _, x := range clip(b.AllowIPs, 200) {
			if net.ParseIP(x) != nil {
				ok = append(ok, x)
			}
		}
		cfg.AllowIPs = ok
	}
	if err := cfg.Validate(); err != nil {
		fail(w, 400, err.Error())
		return
	}
	if err := cfg.Save(); err != nil {
		fail(w, 500, err.Error())
		return
	}
	js(w, 200, cfg)
}

func clip(in []string, n int) []string {
	var out []string
	for _, s := range in {
		s = strings.TrimSpace(s)
		if s != "" && len(s) < 1024 && len(out) < n {
			out = append(out, s)
		}
	}
	return out
}

// assetOpen serve imagens da marca sem token (para a tela de login).
func assetOpen(files http.Handler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		sec(w)
		w.Header().Set("Cache-Control", "public, max-age=86400")
		files.ServeHTTP(w, r)
	}
}
