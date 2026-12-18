// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package tools

import (
	"runtime"
	"strings"
	"time"
)

type Update struct {
	Source  string `json:"source"`
	Name    string `json:"name"`
	Current string `json:"current,omitempty"`
	New     string `json:"new,omitempty"`
	Command string `json:"command"`
}

type UpdatesInfo struct {
	Items []Update `json:"items"`
	Notes []string `json:"notes"`
}

// CheckUpdates consulta (somente leitura) o que há de atualização. Nunca instala nada sozinho.
func CheckUpdates() UpdatesInfo {
	var u UpdatesInfo
	add := func(src, name, cur, nw, cmd string) { u.Items = append(u.Items, Update{src, name, cur, nw, cmd}) }
	switch runtime.GOOS {
	case "darwin":
		if has("brew") {
			s, _ := run(90*time.Second, "brew", "outdated", "--verbose")
			for _, l := range strings.Split(s, "\n") {
				f := strings.Fields(l)
				if len(f) >= 4 && f[2] == "<" {
					add("homebrew", f[0], strings.Trim(f[1], "()"), f[3], "brew upgrade "+f[0])
				}
			}
		}
		if s, err := run(120*time.Second, "softwareupdate", "-l"); err == nil {
			for _, l := range strings.Split(s, "\n") {
				if strings.Contains(l, "Label:") {
					add("macOS", strings.TrimSpace(strings.SplitN(l, "Label:", 2)[1]), "", "", "sudo softwareupdate -i -a")
				}
			}
		}
		if has("mas") {
			s, _ := run(60*time.Second, "mas", "outdated")
			for _, l := range strings.Split(s, "\n") {
				if f := strings.Fields(l); len(f) >= 2 {
					add("App Store", strings.Join(f[1:], " "), "", "", "mas upgrade "+f[0])
				}
			}
		}
	case "windows":
		if has("winget") {
			s, _ := run(120*time.Second, "winget", "upgrade", "--include-unknown", "--disable-interactivity")
			for _, l := range strings.Split(s, "\n") {
				f := strings.Fields(l)
				if len(f) >= 4 && !strings.HasPrefix(l, "-") && !strings.HasPrefix(l, "Name") && f[len(f)-1] == "winget" {
					add("winget", f[0], f[len(f)-3], f[len(f)-2], "winget upgrade --id "+f[len(f)-4])
				}
			}
		} else {
			u.Notes = append(u.Notes, "winget não encontrado")
		}
	default:
		if has("apt") {
			s, _ := run(60*time.Second, "apt", "list", "--upgradable")
			for _, l := range strings.Split(s, "\n") {
				if i := strings.IndexByte(l, '/'); i > 0 && strings.Contains(l, "upgradable") {
					f := strings.Fields(l)
					nw, cur := "", ""
					if len(f) > 1 {
						nw = f[1]
					}
					if j := strings.Index(l, "upgradable from: "); j > 0 {
						cur = strings.TrimSuffix(l[j+17:], "]")
					}
					add("apt", l[:i], cur, nw, "sudo apt-get install --only-upgrade "+l[:i])
				}
			}
			u.Notes = append(u.Notes, "a lista usa o índice local; rode 'sudo apt update' para atualizar a consulta")
		}
		if has("snap") {
			s, _ := run(30*time.Second, "snap", "refresh", "--list")
			for i, l := range strings.Split(s, "\n") {
				if f := strings.Fields(l); i > 0 && len(f) >= 2 {
					add("snap", f[0], "", f[1], "sudo snap refresh "+f[0])
				}
			}
		}
		if has("flatpak") {
			s, _ := run(60*time.Second, "flatpak", "remote-ls", "--updates", "--columns=application,version")
			for _, l := range strings.Split(s, "\n") {
				if f := strings.Split(l, "\t"); len(f) >= 1 && f[0] != "" {
					nv := ""
					if len(f) > 1 {
						nv = f[1]
					}
					add("flatpak", f[0], "", nv, "flatpak update "+f[0])
				}
			}
		}
	}
	return u
}
