// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

// Package tui implementa a interface de terminal (GUI no CLI) em ANSI puro.
package tui

import (
	"bufio"
	"bytes"
	"fmt"
	"io"
	"os"
	"os/signal"
	"quanticobit.com/qbshield/internal/proc"
	"runtime"
	"strings"
	"time"

	"quanticobit.com/qbshield/internal/core"
	"quanticobit.com/qbshield/internal/daemon"
	"quanticobit.com/qbshield/internal/sysmon"
)

const (
	rst = "\x1b[0m"
	bld = "\x1b[1m"
	dim = "\x1b[2m"
)

func fg(r, g, b int) string { return fmt.Sprintf("\x1b[38;2;%d;%d;%dm", r, g, b) }
func bg(r, g, b int) string { return fmt.Sprintf("\x1b[48;2;%d;%d;%dm", r, g, b) }

var (
	cOK   = fg(75, 226, 139)
	cWarn = fg(255, 196, 77)
	cCrit = fg(255, 107, 107)
	cCy   = fg(63, 224, 255)
	cMut  = fg(170, 160, 200)
)

type item struct{ key, label string }

var menu = []item{
	{"1", "Análise Inteligente (relâmpago, ao vivo)"}, {"2", "Varredura rápida"}, {"3", "Varredura profunda"}, {"4", "Tempo real (liga/desliga)"},
	{"5", "Rede e conexões"}, {"6", "Auditoria (SSH, processos, persistência)"}, {"7", "Quarentena"}, {"8", "Atualizar bases de vírus"}, {"9", "Histórico"},
	{"g", "Guardião de intrusos (alertas ao vivo)"}, {"s", "Sons de alerta (liga/desliga)"}, {"q", "Sair"},
}

type T struct {
	a      *daemon.App
	in     *bufio.Reader
	raw    bool
	status string
	mute   bool
	seen   time.Time // último alerta já "tocado" no terminal
	frame  int
}

// w é para onde as telas desenham (um buffer, para atualizar sem piscar).
var out io.Writer = os.Stdout

// beep: sino do terminal (cada terminal decide o som). Silenciável com a tecla "s".
func (t *T) beep(n int) {
	if t.mute {
		return
	}
	for i := 0; i < n; i++ {
		fmt.Print("\a")
		time.Sleep(120 * time.Millisecond)
	}
}

func Run(a *daemon.App) error {
	t := &T{a: a, in: bufio.NewReader(os.Stdin)}
	t.raw = enableRaw()
	if t.raw {
		defer disableRaw()
		sig := make(chan os.Signal, 1)
		signal.Notify(sig, os.Interrupt)
		go func() { <-sig; disableRaw(); fmt.Print("\x1b[?25h", rst, "\n"); os.Exit(130) }()
	}
	fmt.Print("\x1b[?25l")
	defer fmt.Print("\x1b[?25h", rst)
	for {
		t.home(true)
		k := t.key()
		if k == "" { // tempo esgotado: só redesenha (relógio, CPU/RAM e alertas ao vivo)
			t.frame++
			continue
		}
		switch k {
		case "1":
			t.smart()
		case "g", "G":
			t.guardView()
		case "s", "S":
			t.mute = !t.mute
		case "2":
			t.scan("quick")
		case "3":
			t.scan("full")
		case "4":
			t.a.SetRealtime(!t.a.RealtimeOn())
			cfg := t.a.Eng.Config()
			cfg.RealtimeEnabled = t.a.RealtimeOn()
			_ = cfg.Save()
		case "5":
			t.network()
		case "6":
			t.audit()
		case "7":
			t.quarantine()
		case "8":
			t.update()
		case "9":
			t.history()
		case "q", "Q", "\x03", "\x1b":
			return nil
		}
	}
}

func (t *T) key() string {
	if t.raw {
		b, err := t.in.ReadByte()
		if err != nil {
			return "" // o terminal está em modo "espera 2 s": sem tecla = tempo esgotado
		}
		return string(b)
	}
	fmt.Print(cMut, "\nopção> ", rst)
	l, err := t.in.ReadString('\n')
	if err != nil {
		return "q"
	}
	return strings.TrimSpace(l)
}

func (t *T) pause() {
	fmt.Print("\n", cMut, "  pressione Enter para voltar…", rst)
	if t.raw {
		for {
			b, err := t.in.ReadByte()
			if err != nil {
				continue
			}
			if b == '\r' || b == '\n' || b == ' ' || b == 'q' {
				return
			}
		}
	}
	_, _ = t.in.ReadString('\n')
}

func clear() { fmt.Print("\x1b[2J\x1b[H") }

func bar(pct float64, w int) string {
	if pct < 0 {
		pct = 0
	}
	if pct > 100 {
		pct = 100
	}
	n := int(pct / 100 * float64(w))
	col := cOK
	if pct > 70 {
		col = cWarn
	}
	if pct > 90 {
		col = cCrit
	}
	return col + strings.Repeat("█", n) + cMut + strings.Repeat("░", w-n) + rst
}

func pbar(pct float64, w int) string {
	n := int(pct / 100 * float64(w))
	return cCy + strings.Repeat("█", n) + cMut + strings.Repeat("░", w-n) + rst
}

func box(title string, lines []string, w int) {
	fmt.Fprintf(out, "%s╭─ %s%s%s %s╮%s\n", cCy, bld, title, rst+cCy, strings.Repeat("─", max(1, w-len([]rune(title))-5)), rst)
	for _, l := range lines {
		fmt.Fprintf(out, "%s│%s %s\n", cCy, rst, l)
	}
	fmt.Fprintf(out, "%s╰%s╯%s\n", cCy, strings.Repeat("─", w-2), rst)
}

func (t *T) home(live bool) {
	var buf bytes.Buffer
	prev := out
	out = &buf
	defer func() {
		out = prev
		txt := strings.ReplaceAll(buf.String(), "\n", "\x1b[K\n")
		if live {
			fmt.Print("\x1b[H", txt, "\x1b[J")
		} else {
			clear()
			fmt.Print(txt)
		}
	}()
	db := t.a.Eng.DB().Stats
	res := sysmon.GetResources()
	rt := cCrit + "DESLIGADA" + rst
	if t.a.RealtimeOn() {
		rt = cOK + "ATIVA" + rst
	}
	f, at := t.a.Findings()
	crit := 0
	for _, x := range f {
		if x.Sev == "CRIT" {
			crit++
		}
	}
	pulse := []string{"◜", "◝", "◞", "◟"}[t.frame%4]
	fmt.Fprintf(out, "\n  %s%s ◆ QUANTICOSHIELD %s %sv%s · %s/%s · %s %s%s\n  %sQuanticoBit.com · feito por Rodolfo Brandão · gratuito%s\n\n", bg(90, 74, 153), bld, rst, cMut, core.Version, runtime.GOOS, runtime.GOARCH, cOK+pulse+cMut, time.Now().Format("15:04:05"), rst, cMut, rst)
	state := cOK + "● Protegido" + rst
	if crit > 0 {
		state = cCrit + fmt.Sprintf("● %d alerta(s) crítico(s) na última auditoria", crit) + rst
	} else if !t.a.RealtimeOn() {
		state = cWarn + "● Tempo real desligado" + rst
	}
	box("Status", []string{
		" " + state,
		fmt.Sprintf(" Tempo real: %s    Isolamento automático: %v", rt, t.a.Eng.Config().AutoQuarantine),
		fmt.Sprintf(" CPU  %s %3.0f%%", bar(res.CPU, 28), res.CPU),
		fmt.Sprintf(" RAM  %s %3.0f%%", bar(res.RAM, 28), res.RAM),
		fmt.Sprintf(" Bases: %d hashes · %d padrões · %d regras YARA · %d IPs", db.HashSigs, db.BodySigs, db.YaraRules, db.BadIPs),
		fmt.Sprintf(" Quarentena: %d arquivo(s)    Auditoria: %s", len(t.a.Q.List()), when(at)),
	}, 78)
	fmt.Fprintln(out)
	for _, m := range menu {
		fmt.Fprintf(out, "   %s%s%s  %s\n", cCy+bld, m.key, rst, m.label)
	}
	fmt.Fprintln(out)
	snd := "🔔 sons ligados"
	if t.mute {
		snd = "🔕 sons desligados"
	}
	fmt.Fprintf(out, "  %s%s · alertas novos tocam o sino do terminal%s\n\n", cMut, snd, rst)
	ev := t.a.Events(6)
	newest := t.seen
	bad := 0
	for _, e := range ev {
		if e.Time.After(t.seen) && (e.Level == "crit" || e.Level == "warn") {
			bad++
		}
		if e.Time.After(newest) {
			newest = e.Time
		}
		c := cMut
		if e.Level == "crit" {
			c = cCrit
		} else if e.Level == "warn" {
			c = cWarn
		}
		fmt.Fprintf(out, "  %s%s %-12s %s%s\n", c, e.Time.Format("15:04:05"), e.Kind, trunc(e.Text, 80), rst)
	}
	if t.seen.IsZero() { // primeira tela: não toca por alertas antigos
		bad = 0
	}
	t.seen = newest
	if bad > 0 {
		go t.beep(2)
	}
}

func when(t time.Time) string {
	if t.IsZero() {
		return "nunca"
	}
	return t.Format("02/01 15:04")
}

func trunc(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

func (t *T) scan(mode string) {
	j, err := t.a.StartScan(mode, nil)
	if err != nil {
		fmt.Println(cCrit, err, rst)
		t.pause()
		return
	}
	for {
		s := j.Snapshot()
		clear()
		fmt.Printf("\n  %sVarredura %s%s — %s\n\n", bld, mode, rst, s.State)
		fmt.Printf("  arquivos: %d   dados: %d MB   erros: %d   ameaças: %s%d%s\n", s.Files, s.Bytes>>20, s.Errors, cCrit, len(s.Threats), rst)
		fmt.Printf("  %s%s%s\n\n", cMut, trunc(s.Current, 100), rst)
		for i := max(0, len(s.Threats)-12); i < len(s.Threats); i++ {
			d := s.Threats[i]
			c := cWarn
			if d.Severity == core.SevMalware {
				c = cCrit
			}
			fmt.Printf("  %s%-9s%s %s  %s%s%s\n", c, d.Severity.String(), rst, trunc(d.Name, 38), cMut, trunc(d.Path, 60), rst)
		}
		if s.State != "running" {
			break
		}
		time.Sleep(500 * time.Millisecond)
	}
	s := j.Snapshot()
	if n := len(s.Threats); n > 0 {
		fmt.Printf("\n  Isolar %d item(ns) na quarentena? [s/N] ", n)
		if strings.EqualFold(t.key(), "s") {
			for _, d := range s.Threats {
				_ = t.a.Quarantine(d)
			}
			fmt.Println(cOK, "\n  isolado(s).", rst)
		}
	}
	t.pause()
}

func (t *T) network() {
	clear()
	fmt.Printf("\n  %sRede%s\n\n", bld, rst)
	fs := sysmon.AuditNetwork(t.a.Eng.DB(), t.a.Eng.Config(), 60)
	printFindings(fs)
	t.pause()
}

func (t *T) audit() {
	clear()
	fmt.Printf("\n  %sAuditoria completa…%s\n", bld, rst)
	printFindings(t.a.RunAudit())
	t.pause()
}

func printFindings(fs []core.Finding) {
	for _, f := range fs {
		c, tag := cMut, "INFO"
		switch f.Sev {
		case "CRIT":
			c, tag = cCrit, "CRIT"
		case "WARN":
			c, tag = cWarn, "WARN"
		}
		fmt.Printf("  %s%s%s %s[%s]%s %s\n", c+bld, tag, rst, cMut, f.Module, rst, trunc(f.Title, 110))
		if f.Detail != "" && f.Sev != "INFO" {
			fmt.Printf("       %s%s%s\n", cMut, trunc(f.Detail, 120), rst)
		}
	}
}

func (t *T) quarantine() {
	for {
		clear()
		l := t.a.Q.List()
		fmt.Printf("\n  %sQuarentena%s (%d)\n\n", bld, rst, len(l))
		for i, it := range l {
			fmt.Printf("  %s%2d%s %-30s %s%s%s\n", cCy, i+1, rst, trunc(it.Name, 30), cMut, trunc(it.Original, 60), rst)
		}
		fmt.Print("\n  [r N] restaurar  [d N] apagar  [Enter] voltar: ")
		line := t.line()
		if line == "" {
			return
		}
		var cmd string
		var n int
		if _, err := fmt.Sscanf(line, "%s %d", &cmd, &n); err != nil || n < 1 || n > len(l) {
			continue
		}
		switch cmd {
		case "r":
			if p, err := t.a.Q.Restore(l[n-1].ID, "", false); err != nil {
				fmt.Println(cCrit, err, rst)
				t.pause()
			} else {
				t.a.Log("warn", "quarentena", "restaurado: "+p)
			}
		case "d":
			_ = t.a.Q.Delete(l[n-1].ID)
		}
	}
}

// line lê uma linha completa (sai do modo raw temporariamente).
func (t *T) line() string {
	if t.raw {
		disableRaw()
		fmt.Print("\x1b[?25h")
		defer func() { enableRaw(); fmt.Print("\x1b[?25l") }()
	}
	l, _ := t.in.ReadString('\n')
	return strings.TrimSpace(l)
}

func (t *T) update() {
	clear()
	fmt.Printf("\n  %sBaixando bases de assinaturas…%s\n\n", bld, rst)
	rep, err := t.a.Update()
	if err != nil {
		fmt.Println(cCrit, err, rst)
	} else {
		for _, x := range rep.Updated {
			fmt.Println(cOK+"  ✔ "+rst, x)
		}
		for _, x := range rep.Same {
			fmt.Println(cMut+"  = "+rst, x)
		}
		for _, x := range rep.Skipped {
			fmt.Println(cMut+"  — "+rst, x)
		}
		for _, x := range rep.Errors {
			fmt.Println(cCrit+"  ✖ "+rst, x)
		}
	}
	t.pause()
}

func (t *T) history() {
	clear()
	fmt.Printf("\n  %sHistórico%s\n\n", bld, rst)
	for _, e := range t.a.Events(25) {
		c := cMut
		if e.Level == "crit" {
			c = cCrit
		} else if e.Level == "warn" {
			c = cWarn
		}
		fmt.Printf("  %s%s %-10s %s%s\n", c, e.Time.Format("02/01 15:04:05"), e.Kind, trunc(e.Text, 90), rst)
	}
	t.pause()
}

// ---------------------------------------------------------------- modo raw (stty em unix)

var savedStty string

func enableRaw() bool {
	if runtime.GOOS == "windows" {
		return false
	}
	st, err := os.Stdin.Stat()
	if err != nil || st.Mode()&os.ModeCharDevice == 0 {
		return false
	}
	out, err := sttyStdin("-g")
	if err != nil {
		return false
	}
	savedStty = strings.TrimSpace(string(out))
	if _, err := sttyStdin("-icanon", "-echo", "min", "0", "time", "20"); err != nil {
		return false
	}
	return true
}

func sttyStdin(args ...string) ([]byte, error) {
	c := proc.Command("stty", args...)
	c.Stdin = os.Stdin
	return c.Output()
}

func disableRaw() {
	if savedStty != "" {
		_, _ = sttyStdin(savedStty)
	}
}

var spin = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

// smart: a Análise Inteligente no terminal — varredura relâmpago + verificações rápidas, cada uma com
// seu giro animado, resultado e o que está sendo verificado agora.
func (t *T) smart() {
	steps := []string{"Arquivos de risco e persistência", "Processos em execução", "Conexões de rede e portas", "Cron, inicialização e serviços", "Bases de vírus e tempo real"}
	res := make([]string, len(steps))
	st := make([]int, len(steps)) // 0 espera · 1 rodando · 2 ok · 3 alerta
	now := ""
	var scanned int64
	var threats int
	draw := func(tick int) {
		var buf bytes.Buffer
		fmt.Fprintf(&buf, "\n  %s%sAnálise Inteligente%s\n\n", bld, cCy, rst)
		done := 0
		for i, n := range steps {
			mark, c := cMut+"○", cMut
			switch st[i] {
			case 1:
				mark, c = cCy+spin[tick%len(spin)], rst
			case 2:
				mark, c = cOK+"✔", rst
				done++
			case 3:
				mark, c = cWarn+"⚠", rst
				done++
			}
			fmt.Fprintf(&buf, "   %s%s  %s%-36s%s %s%s%s\n", mark, rst, c, n, rst, cMut, res[i], rst)
		}
		pct := float64(done) / float64(len(steps)) * 100
		fmt.Fprintf(&buf, "\n  %s %3.0f%%\n\n  %sVerificando agora:%s %s\n", pbar(pct, 40), pct, cMut, rst, trunc(now, 90))
		fmt.Fprintf(&buf, "  %sarquivos vistos: %d · ameaças: %d%s\n", cMut, scanned, threats, rst)
		fmt.Print("\x1b[H", strings.ReplaceAll(buf.String(), "\n", "\x1b[K\n"), "\x1b[J")
	}
	clear()
	// varredura relâmpago em segundo plano
	j, err := t.a.StartScan("flash", nil)
	if err == nil {
		st[0] = 1
		now = "pontos onde malware se instala"
	}
	tick := 0
	pump := func(d time.Duration) { // anima por d, acompanhando a varredura
		end := time.Now().Add(d)
		for time.Now().Before(end) {
			if err == nil && st[0] == 1 {
				s := j.Snapshot()
				scanned, threats = s.Files, len(s.Threats)
				if s.Current != "" {
					now = s.Current
				}
				if s.State != "running" {
					st[0], res[0] = 2, fmt.Sprintf("%d arquivos · %d ameaça(s)", s.Files, len(s.Threats))
					if len(s.Threats) > 0 {
						st[0] = 3
					}
				}
			}
			draw(tick)
			tick++
			time.Sleep(90 * time.Millisecond)
		}
	}
	pump(300 * time.Millisecond)
	run := func(i int, label string, f func() (int, int, string)) {
		st[i], now = 1, label
		pump(450 * time.Millisecond)
		n, bad, txt := f()
		_ = n
		res[i] = txt
		st[i] = 2
		if bad > 0 {
			st[i] = 3
			t.beep(1)
		}
		pump(250 * time.Millisecond)
	}
	cfg, db := t.a.Eng.Config(), t.a.Eng.DB()
	run(1, "processos, usuários e linhas de comando", func() (int, int, string) {
		f := sysmon.AuditProcesses(cfg, false)
		c := countBad(f)
		return len(f), c, fmt.Sprintf("%d processos · %d suspeito(s)", len(sysmon.Processes()), c)
	})
	run(2, "portas abertas e conexões ativas", func() (int, int, string) {
		f := sysmon.AuditNetwork(db, cfg, 60)
		c := countBad(f)
		return len(f), c, fmt.Sprintf("%d conexões · %d alerta(s)", len(sysmon.Connections()), c)
	})
	run(3, "cron, systemd, LaunchAgents e inicialização", func() (int, int, string) {
		f := sysmon.AuditPersistence(cfg, 7, false)
		c := countBad(f)
		if c == 0 {
			return len(f), 0, "sem alterações suspeitas"
		}
		return len(f), c, fmt.Sprintf("%d alerta(s)", c)
	})
	run(4, "assinaturas e guardião de intrusos", func() (int, int, string) {
		d := t.a.Eng.DB().Stats
		txt := fmt.Sprintf("%d assinaturas · tempo real %s", d.HashSigs+d.BodySigs, map[bool]string{true: "ligado", false: "DESLIGADO"}[t.a.RealtimeOn()])
		if !t.a.RealtimeOn() {
			return 0, 1, txt
		}
		return 0, 0, txt
	})
	for err == nil && st[0] == 1 { // espera o fim da varredura relâmpago
		pump(200 * time.Millisecond)
	}
	if err != nil {
		res[0], st[0] = err.Error(), 3
	}
	draw(tick)
	bad := threats
	for _, x := range st {
		if x == 3 {
			bad++
		}
	}
	if bad > 0 {
		fmt.Printf("\n  %s%s %d ponto(s) pedem atenção.%s Veja: [6] Auditoria · [3] Varredura profunda · [7] Quarentena\n", cWarn, bld, bad, rst)
		t.beep(3)
	} else {
		fmt.Printf("\n  %s%s ✔ Tudo certo: nenhuma ameaça encontrada.%s\n", cOK, bld, rst)
		t.beep(1)
	}
	t.pause()
}

func countBad(fs []core.Finding) int {
	n := 0
	for _, f := range fs {
		if f.Sev == "CRIT" || f.Sev == "WARN" {
			n++
		}
	}
	return n
}

// guardView: painel do Guardião de intrusos, atualizado a cada ~2 s. Qualquer tecla volta.
func (t *T) guardView() {
	for {
		var buf bytes.Buffer
		on := t.a.RealtimeOn()
		fmt.Fprintf(&buf, "\n  %s%sGuardião de intrusos%s  %s\n  %sCompara o sistema a cada 20 s e avisa só do que mudou (somente leitura).%s\n\n",
			bld, cCy, rst, map[bool]string{true: cOK + "● ATIVO", false: cCrit + "● DESLIGADO — ligue o tempo real (tecla 4)"}[on]+rst, cMut, rst)
		for _, m := range t.a.Guard.Monitors() {
			c := cOK
			if !on {
				c = cMut
			}
			al := ""
			if m.Alerts > 0 {
				al = fmt.Sprintf("  %s%d alerta(s)%s", cWarn, m.Alerts, rst)
			}
			fmt.Fprintf(&buf, "  %s●%s %-22s %s%s%s%s\n", c, rst, m.Name, cMut, trunc(m.Detail, 70), rst, al)
		}
		fmt.Fprintf(&buf, "\n  %sAlertas ao vivo%s\n", bld, rst)
		n := 0
		for _, e := range t.a.Events(40) {
			if e.Kind != "intruso" && e.Kind != "persistência" {
				continue
			}
			c := cMut
			if e.Level == "crit" {
				c = cCrit
			} else if e.Level == "warn" {
				c = cWarn
			}
			fmt.Fprintf(&buf, "  %s%s %-6s %s%s\n", c, e.Time.Format("15:04:05"), strings.ToUpper(e.Level), trunc(e.Text, 90), rst)
			if n++; n >= 12 {
				break
			}
		}
		if n == 0 {
			fmt.Fprintf(&buf, "  %sNenhum alerta até agora. Tudo tranquilo.%s\n", cMut, rst)
		}
		fmt.Fprintf(&buf, "\n  %s(qualquer tecla volta)%s\n", cMut, rst)
		fmt.Print("\x1b[H", strings.ReplaceAll(buf.String(), "\n", "\x1b[K\n"), "\x1b[J")
		if !t.raw {
			return
		}
		if k := t.key(); k != "" {
			return
		}
	}
}
