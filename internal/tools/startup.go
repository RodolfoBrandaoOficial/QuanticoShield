// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package tools

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"time"
)

type StartupItem struct {
	Name     string `json:"name"`
	Path     string `json:"path"`
	Cmd      string `json:"cmd"`
	Scope    string `json:"scope"` // usuario | sistema
	Disabled bool   `json:"disabled"`
	Toggle   bool   `json:"toggle"` // dá para desativar por aqui
}

// ListStartup lista itens de inicialização (otimização). Só os do usuário podem ser desativados por aqui.
func ListStartup() []StartupItem {
	h := UserHome()
	var out []StartupItem
	add := func(dir, scope, glob string, toggle bool) {
		files, _ := filepath.Glob(filepath.Join(dir, glob))
		for _, f := range files {
			it := StartupItem{Name: strings.TrimSuffix(strings.TrimSuffix(filepath.Base(f), ".qbdisabled"), ".desktop"), Path: f, Scope: scope, Toggle: toggle, Disabled: strings.HasSuffix(f, ".qbdisabled")}
			if b, err := os.ReadFile(f); err == nil && len(b) < 1<<20 {
				it.Cmd = startupCmd(f, b)
			}
			out = append(out, it)
		}
	}
	switch runtime.GOOS {
	case "darwin":
		add(filepath.Join(h, "Library", "LaunchAgents"), "usuario", "*.plist", true)
		add(filepath.Join(h, "Library", "LaunchAgents"), "usuario", "*.plist.qbdisabled", true)
		add("/Library/LaunchAgents", "sistema", "*.plist", false)
		add("/Library/LaunchDaemons", "sistema", "*.plist", false)
	case "windows":
		for _, k := range []string{`HKCU\Software\Microsoft\Windows\CurrentVersion\Run`, `HKLM\Software\Microsoft\Windows\CurrentVersion\Run`} {
			s, _ := run(10*time.Second, "reg", "query", k)
			for _, l := range strings.Split(s, "\n") {
				f := strings.SplitN(strings.TrimSpace(l), "    ", 3)
				if len(f) == 3 && strings.HasPrefix(f[1], "REG_") {
					sc := "usuario"
					if strings.HasPrefix(k, "HKLM") {
						sc = "sistema"
					}
					out = append(out, StartupItem{Name: f[0], Path: k, Cmd: strings.TrimSpace(f[2]), Scope: sc})
				}
			}
		}
	default:
		add(filepath.Join(h, ".config", "autostart"), "usuario", "*.desktop", true)
		add(filepath.Join(h, ".config", "autostart"), "usuario", "*.desktop.qbdisabled", true)
		add("/etc/xdg/autostart", "sistema", "*.desktop", false)
	}
	return out
}

var reExec = regexp.MustCompile(`(?m)^Exec=(.*)$`)

func startupCmd(f string, b []byte) string {
	if strings.HasSuffix(f, ".desktop") || strings.HasSuffix(f, ".desktop.qbdisabled") {
		if m := reExec.FindSubmatch(b); m != nil {
			return string(m[1])
		}
		return ""
	}
	if bytes.HasPrefix(b, []byte("bplist")) && has("plutil") {
		if out, err := run(5*time.Second, "plutil", "-convert", "json", "-o", "-", f); err == nil {
			b = []byte(out)
		}
	}
	var p struct {
		Program string   `json:"Program"`
		Args    []string `json:"ProgramArguments"`
	}
	if json.Unmarshal(b, &p) == nil {
		if p.Program != "" {
			return p.Program
		}
		return strings.Join(p.Args, " ")
	}
	return ""
}

// SetStartup ativa/desativa um item de usuário (renomeia para .qbdisabled; reversível). path vem de ListStartup.
func SetStartup(path string, disable bool) error {
	ok := false
	for _, it := range ListStartup() {
		if it.Path == path && it.Toggle {
			ok = true
		}
	}
	if !ok {
		return errors.New("item não encontrado ou não pode ser alterado por aqui")
	}
	if disable && !strings.HasSuffix(path, ".qbdisabled") {
		return os.Rename(path, path+".qbdisabled")
	}
	if !disable && strings.HasSuffix(path, ".qbdisabled") {
		return os.Rename(path, strings.TrimSuffix(path, ".qbdisabled"))
	}
	return nil
}
