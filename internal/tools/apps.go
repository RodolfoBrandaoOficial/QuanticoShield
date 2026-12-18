// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package tools

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type App struct {
	Name    string `json:"name"`
	ID      string `json:"id"` // bundle id (mac), pacote (linux) ou chave (windows)
	Version string `json:"version"`
	Size    int64  `json:"size"`
	Path    string `json:"path,omitempty"`
	Source  string `json:"source"`            // app | apt | snap | flatpak | registro
	Command string `json:"command,omitempty"` // comando de remoção sugerido
	Remove  bool   `json:"removable"`
}

type Leftover struct {
	Path string `json:"path"`
	Size int64  `json:"size"`
}

var rePkg = regexp.MustCompile(`^[a-z0-9][a-z0-9+.\-:_]{0,100}$`)
var reFlat = regexp.MustCompile(`^[A-Za-z0-9._\-]{1,200}$`)

func ListApps(ctx context.Context) []App {
	switch runtime.GOOS {
	case "darwin":
		return macApps(ctx)
	case "windows":
		return winApps()
	}
	return linuxApps()
}

func macBundleID(app string) string {
	if has("plutil") {
		if out, err := run(5*time.Second, "plutil", "-extract", "CFBundleIdentifier", "raw", "-o", "-", filepath.Join(app, "Contents", "Info.plist")); err == nil {
			return strings.TrimSpace(out)
		}
	}
	return ""
}

func macApps(ctx context.Context) []App {
	var out []App
	for _, d := range []string{"/Applications", filepath.Join(UserHome(), "Applications")} {
		ents, _ := os.ReadDir(d)
		for _, e := range ents {
			if !strings.HasSuffix(e.Name(), ".app") {
				continue
			}
			p := filepath.Join(d, e.Name())
			a := App{Name: strings.TrimSuffix(e.Name(), ".app"), Path: p, Source: "app", ID: macBundleID(p)}
			a.Remove = !strings.HasPrefix(a.ID, "com.apple.")
			out = append(out, a)
		}
	}
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	cctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	for i := range out {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int) {
			defer wg.Done()
			defer func() { <-sem }()
			out[i].Size, _ = DirSize(cctx, out[i].Path)
		}(i)
	}
	wg.Wait()
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

func linuxApps() []App {
	var out []App
	if has("dpkg-query") {
		if s, err := run(30*time.Second, "dpkg-query", "-W", "-f", "${Package}\t${Version}\t${Installed-Size}\t${db:Status-Abbrev}\n"); err == nil {
			for _, l := range strings.Split(s, "\n") {
				f := strings.Split(l, "\t")
				if len(f) < 4 || !strings.HasPrefix(strings.TrimSpace(f[3]), "ii") {
					continue
				}
				kb, _ := strconv.ParseInt(f[2], 10, 64)
				out = append(out, App{Name: f[0], ID: f[0], Version: f[1], Size: kb * 1024, Source: "apt", Remove: rePkg.MatchString(f[0]), Command: "sudo apt-get remove " + f[0]})
			}
		}
	}
	if has("snap") {
		if s, err := run(20*time.Second, "snap", "list"); err == nil {
			for i, l := range strings.Split(s, "\n") {
				f := strings.Fields(l)
				if i == 0 || len(f) < 2 || f[0] == "core" || strings.HasPrefix(f[0], "core") || f[0] == "snapd" || f[0] == "bare" {
					continue
				}
				out = append(out, App{Name: f[0], ID: f[0], Version: f[1], Source: "snap", Remove: rePkg.MatchString(f[0]), Command: "sudo snap remove " + f[0]})
			}
		}
	}
	if has("flatpak") {
		if s, err := run(20*time.Second, "flatpak", "list", "--app", "--columns=application,name,version"); err == nil {
			for _, l := range strings.Split(s, "\n") {
				f := strings.Split(l, "\t")
				if len(f) < 2 || f[0] == "" {
					continue
				}
				v := ""
				if len(f) > 2 {
					v = f[2]
				}
				out = append(out, App{Name: f[1], ID: f[0], Version: v, Source: "flatpak", Remove: reFlat.MatchString(f[0]), Command: "flatpak uninstall " + f[0]})
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

func winApps() []App {
	var out []App
	seen := map[string]bool{}
	for _, key := range []string{`HKLM\Software\Microsoft\Windows\CurrentVersion\Uninstall`, `HKLM\Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Uninstall`, `HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall`} {
		s, _ := run(30*time.Second, "reg", "query", key, "/s")
		var cur App
		flush := func() {
			if cur.Name != "" && !seen[cur.Name] {
				seen[cur.Name] = true
				out = append(out, cur)
			}
			cur = App{}
		}
		for _, l := range strings.Split(s, "\n") {
			l = strings.TrimRight(l, "\r")
			if strings.HasPrefix(l, "HKEY_") {
				flush()
				cur.ID = filepath.Base(strings.ReplaceAll(l, `\`, "/"))
				cur.Source = "registro"
				continue
			}
			f := strings.SplitN(strings.TrimSpace(l), "    ", 3)
			if len(f) < 3 {
				continue
			}
			switch f[0] {
			case "DisplayName":
				cur.Name = strings.TrimSpace(f[2])
			case "DisplayVersion":
				cur.Version = strings.TrimSpace(f[2])
			case "UninstallString":
				cur.Command = strings.TrimSpace(f[2])
			case "EstimatedSize":
				if n, err := strconv.ParseInt(strings.TrimPrefix(strings.TrimSpace(f[2]), "0x"), 16, 64); err == nil {
					cur.Size = n * 1024
				}
			}
		}
		flush()
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	return out
}

// Leftovers procura sobras de um app (macOS: ~/Library). Outros sistemas não têm sobras padronizadas.
func Leftovers(ctx context.Context, a App) []Leftover {
	if runtime.GOOS != "darwin" {
		return nil
	}
	lib := filepath.Join(UserHome(), "Library")
	var keys []string
	if a.ID != "" {
		keys = append(keys, strings.ToLower(a.ID))
	}
	if n := strings.ToLower(a.Name); len(n) >= 5 {
		keys = append(keys, n)
	}
	if len(keys) == 0 {
		return nil
	}
	var out []Leftover
	for _, sub := range []string{"Application Support", "Caches", "Preferences", "Containers", "Logs", "Saved Application State", "HTTPStorages", "WebKit", "LaunchAgents", "Application Scripts"} {
		ents, _ := os.ReadDir(filepath.Join(lib, sub))
		for _, e := range ents {
			ln := strings.ToLower(e.Name())
			for _, k := range keys {
				if strings.Contains(ln, k) {
					p := filepath.Join(lib, sub, e.Name())
					sz, _ := DirSize(ctx, p)
					if st, err := os.Lstat(p); err == nil && !st.IsDir() {
						sz = st.Size()
					}
					out = append(out, Leftover{Path: p, Size: sz})
					break
				}
			}
		}
	}
	return out
}

type UninstallResult struct {
	Moved   []string `json:"moved"`
	Output  string   `json:"output,omitempty"`
	Command string   `json:"command,omitempty"`
}

// Uninstall remove o aplicativo. macOS: move o .app e as sobras escolhidas para a lixeira.
// Linux: apt/snap/flatpak com simulação prévia (recusa se for remover outros pacotes junto).
// Windows: só devolve o comando oficial de desinstalação.
func Uninstall(a App, leftovers []Leftover) (*UninstallResult, error) {
	if !a.Remove {
		return nil, errors.New("este aplicativo não pode ser removido por aqui (é do sistema)")
	}
	r := &UninstallResult{Command: a.Command}
	switch runtime.GOOS {
	case "darwin":
		if a.Path == "" || !strings.HasSuffix(a.Path, ".app") {
			return nil, errors.New("caminho inválido")
		}
		if self, _ := os.Executable(); strings.HasPrefix(self, a.Path) {
			return nil, errors.New("não removo a si mesmo")
		}
		dst, err := Trash(a.Path)
		if err != nil {
			return nil, err
		}
		r.Moved = append(r.Moved, dst)
		for _, l := range leftovers {
			if !strings.HasPrefix(l.Path, filepath.Join(UserHome(), "Library")+"/") {
				continue
			}
			if d, err := Trash(l.Path); err == nil {
				r.Moved = append(r.Moved, d)
			}
		}
		return r, nil
	case "windows":
		return r, errors.New("no Windows execute o desinstalador oficial: " + a.Command)
	}
	if !isRoot() {
		return r, errors.New("precisa de administrador; comando: " + a.Command)
	}
	switch a.Source {
	case "apt":
		if !rePkg.MatchString(a.ID) {
			return nil, errors.New("nome de pacote inválido")
		}
		sim, err := run(60*time.Second, "apt-get", "-s", "remove", a.ID)
		if err != nil {
			return nil, fmt.Errorf("simulação falhou: %s", trunc(sim, 300))
		}
		n := 0
		for _, l := range strings.Split(sim, "\n") {
			if strings.HasPrefix(l, "Remv ") {
				n++
			}
		}
		if n != 1 {
			return nil, fmt.Errorf("recusado: remover %q também removeria outros %d pacote(s); faça manualmente: %s", a.ID, n-1, a.Command)
		}
		out, err := run(10*time.Minute, "apt-get", "remove", "-y", a.ID)
		r.Output = trunc(out, 4000)
		return r, err
	case "snap":
		out, err := run(10*time.Minute, "snap", "remove", a.ID)
		r.Output = trunc(out, 4000)
		return r, err
	case "flatpak":
		out, err := run(10*time.Minute, "flatpak", "uninstall", "-y", a.ID)
		r.Output = trunc(out, 4000)
		return r, err
	}
	return nil, errors.New("origem desconhecida")
}

var _ = json.Marshal
