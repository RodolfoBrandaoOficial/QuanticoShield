// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"quanticobit.com/qbshield/internal/proc"
	"runtime"
	"strconv"
	"strings"

	"quanticobit.com/qbshield/internal/core"
	"quanticobit.com/qbshield/internal/tools"
)

func human(n int64) string {
	f := float64(n)
	u := []string{"B", "KB", "MB", "GB", "TB"}
	i := 0
	for f >= 1024 && i < len(u)-1 {
		f /= 1024
		i++
	}
	if i == 0 {
		return fmt.Sprintf("%d B", n)
	}
	return fmt.Sprintf("%.1f %s", f, u[i])
}

func ask(prompt string) string {
	fmt.Print(prompt)
	s, _ := bufio.NewReader(os.Stdin).ReadString('\n')
	return strings.TrimSpace(s)
}

func confirm(prompt string) bool {
	return strings.EqualFold(ask(prompt+" [s/N] "), "s")
}

const toolsUsage = `uso: qbshield tools <ferramenta>

  junk [--clean]            lixo do sistema/mail/lixeira (--clean limpa, pedindo confirmação)
  space [PASTA]             lupa de espaço: o que mais ocupa dentro da pasta (padrão: sua pasta pessoal)
  large [--mb 100] [--days 90]  fundo do baú: arquivos grandes e antigos
        --trash N,N,...     move os itens (números da lista) para a LIXEIRA
  apps                      lista aplicativos instalados
  apps leftovers N          sobras do aplicativo N (macOS)
  apps remove N             desinstala o aplicativo N (macOS → lixeira; Linux apt/snap/flatpak)
  updates                   atualizações disponíveis (só consulta; mostra o comando)
  extensions                extensões dos navegadores, marcando as de permissão ampla
  startup [--disable N|--enable N]  itens de inicialização
  privacy [--clean ID,ID]   cache/cookies/histórico dos navegadores
  shred ARQUIVO [--passes 3] tritura um arquivo (sobrescreve e remove)
  maint [ID]                tarefas de manutenção (sem ID lista; com ID executa)
`

func cmdTools(args []string) int {
	if len(args) == 0 {
		fmt.Print(toolsUsage)
		return 3
	}
	ctx := context.Background()
	sub, rest := args[0], args[1:]
	flagVal := func(name, def string) string {
		for i, a := range rest {
			if a == name && i+1 < len(rest) {
				return rest[i+1]
			}
		}
		return def
	}
	has := func(name string) bool {
		for _, a := range rest {
			if a == name {
				return true
			}
		}
		return false
	}
	switch sub {
	case "junk":
		cs := tools.Analyze(ctx)
		var tot int64
		var ids []string
		for _, c := range cs {
			note := ""
			if c.Skipped != "" {
				note = "  (" + c.Skipped + ")"
			}
			fmt.Printf("  %-18s %-34s %10s  %d arquivo(s)%s\n", c.ID, c.Name, human(c.Size), c.Files, note)
			tot += c.Size
			if c.Size > 0 {
				ids = append(ids, c.ID)
			}
		}
		fmt.Println("  total recuperável:", human(tot))
		if has("--clean") && len(ids) > 0 {
			if !confirm("Limpar estas categorias agora?") {
				return 0
			}
			var freed int64
			for _, r := range tools.Clean(ctx, ids) {
				freed += r.Freed
				fmt.Printf("  %-18s liberou %s (%d arquivos, %d erros)\n", r.ID, human(r.Freed), r.Files, r.Errors)
			}
			fmt.Println("  liberado:", human(freed))
		}
	case "space":
		p := ""
		if len(rest) > 0 && !strings.HasPrefix(rest[0], "-") {
			p = rest[0]
		}
		items, err := tools.SpaceLens(ctx, p)
		if err != nil {
			return exitErr(err)
		}
		for i, e := range items {
			if i >= 30 {
				break
			}
			k := " "
			if e.Dir {
				k = "/"
			}
			fmt.Printf("  %10s  %s%s\n", human(e.Size), e.Name, k)
		}
	case "large":
		mb, _ := strconv.Atoi(flagVal("--mb", "100"))
		days, _ := strconv.Atoi(flagVal("--days", "90"))
		l := tools.FindLarge(ctx, nil, mb, days, 100)
		for i, f := range l {
			fmt.Printf("  %3d  %10s  %4d dias  %s\n", i, human(f.Size), f.AgeD, f.Path)
		}
		if sel := flagVal("--trash", ""); sel != "" {
			var n int
			var freed int64
			for _, s := range strings.Split(sel, ",") {
				i, err := strconv.Atoi(strings.TrimSpace(s))
				if err != nil || i < 0 || i >= len(l) {
					continue
				}
				fmt.Println("  →", l[i].Path)
				n++
			}
			if n == 0 || !confirm("Mover estes arquivos para a lixeira?") {
				return 0
			}
			for _, s := range strings.Split(sel, ",") {
				i, err := strconv.Atoi(strings.TrimSpace(s))
				if err != nil || i < 0 || i >= len(l) {
					continue
				}
				if _, err := tools.Trash(l[i].Path); err != nil {
					fmt.Println("  erro:", err)
				} else {
					freed += l[i].Size
				}
			}
			fmt.Println("  liberado:", human(freed))
		}
	case "apps":
		apps := tools.ListApps(ctx)
		if len(rest) >= 2 && (rest[0] == "leftovers" || rest[0] == "remove") {
			i, err := strconv.Atoi(rest[1])
			if err != nil || i < 0 || i >= len(apps) {
				fmt.Println("número inválido")
				return 3
			}
			lo := tools.Leftovers(ctx, apps[i])
			if rest[0] == "leftovers" {
				for _, l := range lo {
					fmt.Printf("  %10s  %s\n", human(l.Size), l.Path)
				}
				return 0
			}
			fmt.Printf("Desinstalar %s (%s)\n", apps[i].Name, apps[i].Source)
			for _, l := range lo {
				fmt.Printf("   + sobra %10s  %s\n", human(l.Size), l.Path)
			}
			if !confirm("Confirmar?") {
				return 0
			}
			res, err := tools.Uninstall(apps[i], lo)
			if err != nil {
				fmt.Println("  erro:", err)
				return 3
			}
			fmt.Println("  feito.", strings.Join(res.Moved, "\n  "), res.Output)
			return 0
		}
		for i, a := range apps {
			mark := " "
			if !a.Remove {
				mark = "🔒"
			}
			fmt.Printf("  %4d %s %-40s %-10s %10s  [%s]\n", i, mark, trim(a.Name, 40), trim(a.Version, 10), human(a.Size), a.Source)
		}
	case "updates":
		u := tools.CheckUpdates()
		for _, it := range u.Items {
			fmt.Printf("  [%s] %s %s → %s\n      %s\n", it.Source, it.Name, it.Current, it.New, it.Command)
		}
		for _, n := range u.Notes {
			fmt.Println("  nota:", n)
		}
		fmt.Printf("  %d atualização(ões) encontradas (nada foi instalado)\n", len(u.Items))
	case "extensions":
		for _, e := range tools.ListExtensions() {
			flag := "  "
			if e.Risky {
				flag = "⚠ "
			}
			fmt.Printf("  %s[%s] %s %s  %s\n", flag, e.Browser, e.Name, e.Version, e.Why)
		}
	case "startup":
		l := tools.ListStartup()
		for _, a := range []string{"--disable", "--enable"} {
			if v := flagVal(a, ""); v != "" {
				i, err := strconv.Atoi(v)
				if err != nil || i < 0 || i >= len(l) {
					fmt.Println("número inválido")
					return 3
				}
				if err := tools.SetStartup(l[i].Path, a == "--disable"); err != nil {
					return exitErr(err)
				}
				fmt.Println("  ok:", l[i].Name)
				return 0
			}
		}
		for i, it := range l {
			st := "ativo   "
			if it.Disabled {
				st = "desativ."
			}
			fmt.Printf("  %3d %s %-8s %-30s %s\n", i, st, it.Scope, trim(it.Name, 30), trim(it.Cmd, 60))
		}
	case "privacy":
		items := tools.ListPrivacy(ctx)
		if v := flagVal("--clean", ""); v != "" {
			if !confirm("Apagar " + v + "?") {
				return 0
			}
			freed, errs := tools.CleanPrivacy(strings.Split(v, ","))
			fmt.Println("  liberado:", human(freed))
			for _, e := range errs {
				fmt.Println("  aviso:", e)
			}
			return 0
		}
		for _, it := range items {
			run := ""
			if it.Running {
				run = "  (navegador aberto)"
			}
			fmt.Printf("  %-22s %10s%s\n", it.ID, human(it.Size), run)
		}
	case "shred":
		if len(rest) == 0 {
			fmt.Print(toolsUsage)
			return 3
		}
		passes, _ := strconv.Atoi(flagVal("--passes", "3"))
		fmt.Println("ATENÇÃO: o arquivo será sobrescrito e removido PERMANENTEMENTE:", rest[0])
		fmt.Println("(em SSD/APFS/Btrfs a sobrescrita não garante apagamento físico — prefira disco criptografado)")
		if !confirm("Triturar?") {
			return 0
		}
		if err := tools.Shred(rest[0], passes); err != nil {
			return exitErr(err)
		}
		fmt.Println("  triturado.")
	case "maint":
		if len(rest) == 0 {
			for _, t := range tools.MaintTasks() {
				r := ""
				if t.NeedsRoot {
					r = " (sudo)"
				}
				fmt.Printf("  %-14s %s%s — %s\n", t.ID, t.Name, r, t.Desc)
			}
			return 0
		}
		out, err := tools.RunMaint(rest[0])
		fmt.Println(out)
		if err != nil {
			return exitErr(err)
		}
	default:
		fmt.Print(toolsUsage)
		return 3
	}
	return 0
}

func trim(s string, n int) string {
	r := []rune(s)
	if len(r) > n {
		return string(r[:n-1]) + "…"
	}
	return s
}

// ---------- 2FA ----------

const twofaUsage = `uso: qbshield 2fa <comando>

  status      mostra se o 2FA está ativo
  setup       ativa o 2FA (mostra a chave/URI para o app autenticador e pede o 1.º código)
  reset       DESATIVA o 2FA sem pedir código (use se perdeu o celular e os códigos de recuperação)
  recovery    gera novos códigos de recuperação (invalida os antigos)
  disable     desativa pedindo um código válido
`

func cmdTwoFA(args []string) int {
	if len(args) == 0 {
		fmt.Print(twofaUsage)
		return 3
	}
	switch args[0] {
	case "status":
		if core.TwoFAEnabled() {
			fmt.Printf("2FA: ATIVO (%d código(s) de recuperação restantes)\n", core.TwoFARecoveryLeft())
		} else {
			fmt.Println("2FA: desativado")
		}
	case "setup":
		sec, err := core.TwoFABegin()
		if err != nil {
			return exitErr(err)
		}
		fmt.Println("Adicione no seu app autenticador (Google/Microsoft Authenticator, Authy, 1Password, Bitwarden…):")
		fmt.Println("  chave (digitar manualmente):", sec)
		fmt.Println("  URI otpauth:", core.TwoFAURI(sec, hostUser()))
		code := ask("Digite o código de 6 dígitos que o app mostra: ")
		rec, err := core.TwoFAConfirm(code)
		if err != nil {
			return exitErr(err)
		}
		fmt.Println("\n2FA ATIVADO. Guarde estes códigos de recuperação (cada um vale uma vez; não serão mostrados de novo):")
		for _, r := range rec {
			fmt.Println("   ", r)
		}
	case "reset":
		fmt.Println("Isto desativa o 2FA do painel. Só faça se você é o administrador desta máquina.")
		if !confirm("Desativar o 2FA agora?") {
			return 0
		}
		if err := core.TwoFAReset(); err != nil {
			return exitErr(err)
		}
		fmt.Println("2FA desativado. Rode 'qbshield 2fa setup' para configurar de novo.")
	case "recovery":
		rec, err := core.TwoFARegenRecovery()
		if err != nil {
			return exitErr(err)
		}
		for _, r := range rec {
			fmt.Println("   ", r)
		}
	case "disable":
		if err := core.TwoFADisable(ask("Código atual (ou de recuperação): ")); err != nil {
			return exitErr(err)
		}
		fmt.Println("2FA desativado.")
	default:
		fmt.Print(twofaUsage)
		return 3
	}
	return 0
}

func hostUser() string {
	h, _ := os.Hostname()
	if h == "" {
		h = "maquina"
	}
	return h
}

// ---------- janela de aplicativo ----------

// appWindow abre o painel numa janela própria (sem barras do navegador) usando Chrome/Edge/Brave/Chromium em modo --app.
func appWindow(url string) bool {
	return chromeApp(url, nil, false)
}

// popoverWindow abre o painel rápido da bandeja: janelinha 430x640 (perfil próprio, para o tamanho valer) na
// posição pos ("x,y", em pixels lógicos; vazio = deixa o sistema escolher).
func popoverWindow(url, pos string) bool {
	extra := []string{"--window-size=430,640"}
	if pos != "" {
		extra = append(extra, "--window-position="+pos)
	}
	return chromeApp(url, extra, true)
}

func chromeApp(url string, extra []string, ownProfile bool) bool {
	prof := core.Dir("appwindow")
	if ownProfile {
		prof = core.Dir("popover")
	}
	var cands []string
	switch runtime.GOOS {
	case "darwin":
		for _, a := range []string{"Google Chrome", "Microsoft Edge", "Brave Browser", "Chromium"} {
			if _, err := os.Stat("/Applications/" + a + ".app"); err == nil {
				args := []string{"-na", a, "--args", "--app=" + url}
				if ownProfile {
					args = append(args, "--user-data-dir="+prof, "--no-first-run")
				}
				return proc.Command("open", append(args, extra...)...).Start() == nil
			}
		}
		return false
	case "windows":
		for _, p := range []string{os.Getenv("ProgramFiles") + `\Google\Chrome\Application\chrome.exe`, os.Getenv("ProgramFiles(x86)") + `\Microsoft\Edge\Application\msedge.exe`, os.Getenv("ProgramFiles") + `\Microsoft\Edge\Application\msedge.exe`, os.Getenv("LOCALAPPDATA") + `\Google\Chrome\Application\chrome.exe`} {
			if _, err := os.Stat(p); err == nil {
				cands = append(cands, p)
			}
		}
	default:
		for _, n := range []string{"google-chrome", "google-chrome-stable", "microsoft-edge", "brave-browser", "chromium", "chromium-browser"} {
			if p, err := exec.LookPath(n); err == nil {
				cands = append(cands, p)
			}
		}
	}
	if len(cands) == 0 {
		return false
	}
	args := append([]string{"--app=" + url, "--user-data-dir=" + prof, "--no-first-run"}, extra...)
	return proc.Command(cands[0], args...).Start() == nil
}

var _ = json.Marshal
