// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

// Package daemon mantém o estado do QuanticoShield em execução: proteção em tempo real,
// agendador (rede/atualização), histórico de eventos e varreduras.
package daemon

import (
	"bufio"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sync"
	"time"

	"quanticobit.com/qbshield/internal/core"
	"quanticobit.com/qbshield/internal/guard"
	"quanticobit.com/qbshield/internal/sysmon"
)

type App struct {
	// OnAppUpdate é chamado depois que o executável foi trocado (o serviço deve reiniciar).
	OnAppUpdate func(version string)
	Eng         *core.Engine
	Q           *core.Quarantine

	mu       sync.Mutex
	events   []core.Event
	jobs     map[string]*core.Job
	order    []string
	findings []core.Finding
	auditAt  time.Time
	updating bool
	lastUpd  time.Time
	lastRep  core.UpdateReport
	rtOn     bool
	Guard    *guard.Guard
	rtCancel context.CancelFunc
	logFile  *os.File
	Started  time.Time
	Root     context.Context
	Stop     context.CancelFunc
}

func New() (*App, error) {
	cfg, err := core.LoadConfig()
	if err != nil {
		return nil, err
	}
	eng, err := core.NewEngine(cfg)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithCancel(context.Background())
	a := &App{Eng: eng, Q: core.NewQuarantine(), jobs: map[string]*core.Job{}, Started: time.Now(), Root: ctx, Stop: cancel}
	_ = os.MkdirAll(core.Dir("logs"), 0o700)
	if f, err := os.OpenFile(filepath.Join(core.Dir("logs"), "events.jsonl"), os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600); err == nil {
		a.logFile = f
	}
	a.Guard = guard.New(eng.DB, eng.Config)
	a.loadRecent()
	return a, nil
}

func (a *App) loadRecent() {
	f, err := os.Open(filepath.Join(core.Dir("logs"), "events.jsonl"))
	if err != nil {
		return
	}
	defer f.Close()
	st, _ := f.Stat()
	if st.Size() > 256<<10 {
		_, _ = f.Seek(st.Size()-256<<10, 0)
	}
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<16), 1<<20)
	for sc.Scan() {
		var e core.Event
		if json.Unmarshal(sc.Bytes(), &e) == nil && e.Text != "" {
			a.events = append(a.events, e)
		}
	}
	if len(a.events) > 500 {
		a.events = a.events[len(a.events)-500:]
	}
}

func (a *App) Log(level, kind, text string) {
	e := core.Event{Time: time.Now(), Level: level, Kind: kind, Text: text}
	a.mu.Lock()
	a.events = append(a.events, e)
	if len(a.events) > 500 {
		a.events = a.events[len(a.events)-500:]
	}
	if a.logFile != nil {
		b, _ := json.Marshal(e)
		_, _ = a.logFile.Write(append(b, '\n'))
	}
	a.mu.Unlock()
}

func (a *App) Events(n int) []core.Event {
	a.mu.Lock()
	defer a.mu.Unlock()
	if n <= 0 || n > len(a.events) {
		n = len(a.events)
	}
	out := make([]core.Event, n)
	copy(out, a.events[len(a.events)-n:])
	return out
}

// ---------------------------------------------------------------- varreduras

func (a *App) StartScan(mode string, paths []string) (*core.Job, error) {
	a.mu.Lock()
	for _, j := range a.jobs {
		if j.Snapshot().State == "running" {
			a.mu.Unlock()
			return nil, fmt.Errorf("já existe uma varredura em andamento")
		}
	}
	a.mu.Unlock()
	switch mode {
	case "flash":
		paths = core.FlashPaths()
	case "quick":
		paths = core.QuickPaths()
	case "full":
		paths = core.FullPaths()
	case "custom":
		if len(paths) == 0 {
			return nil, fmt.Errorf("informe ao menos um caminho")
		}
		for _, p := range paths {
			if _, err := os.Stat(p); err != nil {
				return nil, fmt.Errorf("caminho inválido: %q", p)
			}
		}
	default:
		return nil, fmt.Errorf("modo inválido")
	}
	a.Log("info", "scan", "varredura iniciada: "+mode)
	var j *core.Job
	j = a.Eng.StartScan(a.Root, mode, paths, func(d core.Detection) {
		lvl := "warn"
		if d.Severity == core.SevMalware {
			lvl = "crit"
		}
		a.Log(lvl, "ameaça", fmt.Sprintf("%s — %s [%s]", d.Name, d.Path, d.Engine))
		if a.Eng.Config().AutoQuarantine && d.Severity == core.SevMalware {
			a.quarantine(d)
		}
	})
	a.mu.Lock()
	a.jobs[j.ID] = j
	a.order = append(a.order, j.ID)
	if len(a.order) > 10 {
		delete(a.jobs, a.order[0])
		a.order = a.order[1:]
	}
	a.mu.Unlock()
	if mode == "flash" { // varredura relâmpago: no máximo 25 s
		t := time.AfterFunc(25*time.Second, j.Cancel)
		go func() { <-j.Done; t.Stop() }()
	}
	go func() {
		<-j.Done
		s := j.Snapshot()
		a.Log("info", "scan", fmt.Sprintf("varredura %s: %s — %d arquivos, %d ameaça(s)", mode, s.State, s.Files, len(s.Threats)))
	}()
	return j, nil
}

func (a *App) Job(id string) *core.Job {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.jobs[id]
}

func (a *App) LastJob() *core.Job {
	a.mu.Lock()
	defer a.mu.Unlock()
	if len(a.order) == 0 {
		return nil
	}
	return a.jobs[a.order[len(a.order)-1]]
}

func (a *App) quarantine(d core.Detection) {
	if _, err := a.Q.Add(d); err != nil {
		a.Log("warn", "quarentena", "falha ao isolar "+d.Path+": "+err.Error())
		return
	}
	a.Log("info", "quarentena", "isolado: "+d.Path)
}

func (a *App) Quarantine(d core.Detection) error {
	_, err := a.Q.Add(d)
	if err == nil {
		a.Log("info", "quarentena", "isolado: "+d.Path)
	}
	return err
}

// ---------------------------------------------------------------- tempo real (polling)

func (a *App) RealtimeOn() bool { a.mu.Lock(); defer a.mu.Unlock(); return a.rtOn }

func (a *App) SetRealtime(on bool) {
	a.mu.Lock()
	if on == a.rtOn {
		a.mu.Unlock()
		return
	}
	a.rtOn = on
	if !on {
		if a.rtCancel != nil {
			a.rtCancel()
		}
		a.mu.Unlock()
		a.Log("info", "proteção", "proteção em tempo real desativada")
		return
	}
	ctx, cancel := context.WithCancel(a.Root)
	a.rtCancel = cancel
	a.mu.Unlock()
	a.Log("info", "proteção", "proteção em tempo real ativada")
	go a.watch(ctx)
	go a.guardLoop(ctx)
}

// guardLoop: guardião de intrusos — a cada ~20 s compara o sistema com o ciclo anterior.
func (a *App) guardLoop(ctx context.Context) {
	for {
		func() {
			defer func() { _ = recover() }() // um erro num verificador nunca derruba a proteção
			for _, al := range a.Guard.Tick() {
				a.Log(al.Level, al.Kind, al.Text)
			}
		}()
		select {
		case <-ctx.Done():
			return
		case <-time.After(20 * time.Second):
		}
	}
}

func (a *App) watch(ctx context.Context) {
	type sig struct {
		mod  time.Time
		size int64
	}
	seen := map[string]sig{}
	first := true
	for {
		cfg := a.Eng.Config()
		sec := cfg.RealtimeSeconds
		if sec < 5 {
			sec = 5
		}
		cur := map[string]sig{}
		var todo []string
		for _, root := range cfg.RealtimePaths {
			if ctx.Err() != nil {
				return
			}
			n := 0
			_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
				if ctx.Err() != nil {
					return fs.SkipAll
				}
				if err != nil {
					if d != nil && d.IsDir() {
						return fs.SkipDir
					}
					return nil
				}
				if d.IsDir() {
					if cfg.Excluded(p) {
						return fs.SkipDir
					}
					return nil
				}
				if !d.Type().IsRegular() || cfg.Excluded(p) {
					return nil
				}
				n++
				if n > 200000 { // limite de segurança por raiz
					return fs.SkipDir
				}
				info, err := d.Info()
				if err != nil {
					return nil
				}
				s := sig{info.ModTime(), info.Size()}
				cur[p] = s
				if old, ok := seen[p]; !first && (!ok || old != s) && time.Since(info.ModTime()) < time.Hour {
					todo = append(todo, p)
				}
				return nil
			})
		}
		seen, first = cur, false
		for _, p := range todo {
			if ctx.Err() != nil {
				return
			}
			dets, _, err := a.Eng.ScanFile(p)
			if err != nil {
				continue
			}
			for _, d := range dets {
				lvl := "warn"
				if d.Severity == core.SevMalware {
					lvl = "crit"
				}
				a.Log(lvl, "tempo real", fmt.Sprintf("%s — %s [%s]", d.Name, d.Path, d.Engine))
				if cfg.AutoQuarantine && d.Severity == core.SevMalware {
					a.quarantine(d)
				}
			}
		}
		select {
		case <-ctx.Done():
			return
		case <-time.After(time.Duration(sec) * time.Second):
		}
	}
}

// ---------------------------------------------------------------- auditoria do sistema

func (a *App) RunAudit() []core.Finding {
	f := sysmon.AuditAll(a.Eng.DB(), a.Eng.Config(), 14, false)
	a.mu.Lock()
	a.findings, a.auditAt = f, time.Now()
	a.mu.Unlock()
	c := 0
	for _, x := range f {
		if x.Sev == "CRIT" {
			c++
			a.Log("crit", x.Module, x.Title)
		}
	}
	a.Log("info", "auditoria", fmt.Sprintf("auditoria concluída: %d achados, %d críticos", len(f), c))
	return f
}

func (a *App) Findings() ([]core.Finding, time.Time) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return append([]core.Finding(nil), a.findings...), a.auditAt
}

// ---------------------------------------------------------------- atualização

func (a *App) Update() (core.UpdateReport, error) {
	a.mu.Lock()
	if a.updating {
		a.mu.Unlock()
		return core.UpdateReport{}, fmt.Errorf("atualização já em andamento")
	}
	a.updating = true
	a.mu.Unlock()
	defer func() { a.mu.Lock(); a.updating = false; a.mu.Unlock() }()
	ctx, cancel := context.WithTimeout(a.Root, 20*time.Minute)
	defer cancel()
	a.Log("info", "atualização", "baixando bases de assinaturas")
	rep := core.Update(ctx, nil)
	if len(rep.Updated) > 0 {
		if err := a.Eng.Reload(); err != nil {
			a.Log("warn", "atualização", "falha ao recarregar bases: "+err.Error())
		}
	}
	a.mu.Lock()
	a.lastUpd, a.lastRep = time.Now(), rep
	a.mu.Unlock()
	a.Log("info", "atualização", fmt.Sprintf("%d atualizada(s), %d sem mudança, %d erro(s)", len(rep.Updated), len(rep.Same), len(rep.Errors)))
	return rep, nil
}

func (a *App) LastUpdate() (time.Time, core.UpdateReport) {
	a.mu.Lock()
	defer a.mu.Unlock()
	return a.lastUpd, a.lastRep
}

// ---------------------------------------------------------------- agendador

func (a *App) RunScheduler() {
	go func() {
		t := time.NewTicker(30 * time.Second)
		defer t.Stop()
		var lastNet, lastUpd, lastApp time.Time
		for {
			select {
			case <-a.Root.Done():
				return
			case <-t.C:
				cfg := a.Eng.Config()
				if cfg.NetMonitor && time.Since(lastNet) >= time.Duration(max(cfg.NetSeconds, 30))*time.Second {
					lastNet = time.Now()
					a.netTick()
				}
				if cfg.AutoUpdateApp && time.Since(lastApp) >= 24*time.Hour && a.OnAppUpdate != nil {
					lastApp = time.Now()
					go func() {
						ctx, cancel := context.WithTimeout(a.Root, 10*time.Minute)
						defer cancel()
						ver, err := core.ApplyAppUpdate(ctx, a.Eng.Config())
						switch {
						case err != nil:
							a.Log("warn", "atualização", "falha ao atualizar o programa: "+err.Error())
						case ver != "":
							a.Log("info", "atualização", "QuanticoShield atualizado para a versão "+ver+"; reiniciando")
							a.OnAppUpdate(ver)
						}
					}()
				}
				if cfg.AutoUpdateHours > 0 && time.Since(lastUpd) >= time.Duration(cfg.AutoUpdateHours)*time.Hour {
					lastUpd = time.Now()
					go a.Update()
				}
			}
		}
	}()
}

var reported = map[string]time.Time{}

func (a *App) netTick() {
	f := sysmon.AuditNetwork(a.Eng.DB(), a.Eng.Config(), 60)
	for _, x := range f {
		if x.Sev != "CRIT" && x.Sev != "WARN" {
			continue
		}
		k := x.Title
		if t, ok := reported[k]; ok && time.Since(t) < 30*time.Minute {
			continue
		}
		reported[k] = time.Now()
		lvl := "warn"
		if x.Sev == "CRIT" {
			lvl = "crit"
		}
		a.Log(lvl, "rede", x.Title)
	}
}

func (a *App) Shutdown() {
	a.SetRealtime(false)
	a.Stop()
	if a.logFile != nil {
		a.logFile.Close()
	}
}

// NewToken cria/lê o token do painel local (arquivo 0600, nunca no código).
func NewToken() (string, error) { return NamedToken("web.token", false) }

// NamedToken lê (ou cria/rotaciona) um token de 256 bits guardado em <home>/<name> com permissão 0600.
func NamedToken(name string, rotate bool) (string, error) {
	p := filepath.Join(core.Home(), name)
	if !rotate {
		if b, err := os.ReadFile(p); err == nil && len(b) >= 64 {
			return string(b[:64]), nil
		}
	}
	r := make([]byte, 32)
	if _, err := rand.Read(r); err != nil {
		return "", err
	}
	t := hex.EncodeToString(r)
	_ = os.MkdirAll(core.Home(), 0o700)
	if err := os.WriteFile(p, []byte(t), 0o600); err != nil {
		return "", err
	}
	return t, nil
}
