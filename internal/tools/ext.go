// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package tools

import (
	"encoding/json"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

type Extension struct {
	Browser string   `json:"browser"`
	Name    string   `json:"name"`
	ID      string   `json:"id"`
	Version string   `json:"version"`
	Perms   []string `json:"perms"`
	Risky   bool     `json:"risky"`
	Why     string   `json:"why,omitempty"`
	Path    string   `json:"path"`
}

var riskyPerms = map[string]bool{"<all_urls>": true, "webRequest": true, "webRequestBlocking": true, "cookies": true, "history": true, "tabs": true, "debugger": true, "nativeMessaging": true, "proxy": true, "management": true, "declarativeNetRequest": false, "clipboardRead": true, "downloads": true, "*://*/*": true, "http://*/*": true, "https://*/*": true}

func browserRoots() map[string]string {
	h := UserHome()
	m := map[string]string{}
	switch runtime.GOOS {
	case "darwin":
		b := filepath.Join(h, "Library", "Application Support")
		m["Chrome"] = filepath.Join(b, "Google", "Chrome")
		m["Edge"] = filepath.Join(b, "Microsoft Edge")
		m["Brave"] = filepath.Join(b, "BraveSoftware", "Brave-Browser")
		m["Chromium"] = filepath.Join(b, "Chromium")
		m["Firefox"] = filepath.Join(b, "Firefox", "Profiles")
	case "windows":
		l := os.Getenv("LOCALAPPDATA")
		a := os.Getenv("APPDATA")
		m["Chrome"] = filepath.Join(l, "Google", "Chrome", "User Data")
		m["Edge"] = filepath.Join(l, "Microsoft", "Edge", "User Data")
		m["Brave"] = filepath.Join(l, "BraveSoftware", "Brave-Browser", "User Data")
		m["Firefox"] = filepath.Join(a, "Mozilla", "Firefox", "Profiles")
	default:
		c := filepath.Join(h, ".config")
		m["Chrome"] = filepath.Join(c, "google-chrome")
		m["Edge"] = filepath.Join(c, "microsoft-edge")
		m["Brave"] = filepath.Join(c, "BraveSoftware", "Brave-Browser")
		m["Chromium"] = filepath.Join(c, "chromium")
		m["Firefox"] = filepath.Join(h, ".mozilla", "firefox")
	}
	return m
}

// ListExtensions lê (somente leitura) as extensões instaladas nos navegadores e marca as de permissões amplas.
func ListExtensions() []Extension {
	var out []Extension
	for br, root := range browserRoots() {
		if br == "Firefox" {
			out = append(out, firefoxExt(root)...)
			continue
		}
		profs, _ := filepath.Glob(filepath.Join(root, "*", "Extensions", "*", "*", "manifest.json"))
		for _, mf := range profs {
			b, err := os.ReadFile(mf)
			if err != nil || len(b) > 1<<20 {
				continue
			}
			var m struct {
				Name        string            `json:"name"`
				Version     string            `json:"version"`
				Permissions []json.RawMessage `json:"permissions"`
				Host        []string          `json:"host_permissions"`
			}
			if json.Unmarshal(b, &m) != nil {
				continue
			}
			e := Extension{Browser: br, Name: m.Name, Version: m.Version, Path: filepath.Dir(filepath.Dir(mf))}
			e.ID = filepath.Base(e.Path)
			for _, r := range m.Permissions {
				var s string
				if json.Unmarshal(r, &s) == nil {
					e.Perms = append(e.Perms, s)
				}
			}
			e.Perms = append(e.Perms, m.Host...)
			var bad []string
			for _, p := range e.Perms {
				if riskyPerms[p] {
					bad = append(bad, p)
				}
			}
			if len(bad) >= 2 {
				e.Risky = true
				e.Why = "permissões amplas: " + strings.Join(bad, ", ")
			}
			if strings.HasPrefix(e.Name, "__MSG_") {
				e.Name = e.ID
			}
			out = append(out, e)
		}
	}
	return out
}

func firefoxExt(root string) []Extension {
	var out []Extension
	files, _ := filepath.Glob(filepath.Join(root, "*", "extensions.json"))
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var d struct {
			Addons []struct {
				ID       string `json:"id"`
				Version  string `json:"version"`
				Type     string `json:"type"`
				Location string `json:"location"`
				Default  struct {
					Name string `json:"name"`
				} `json:"defaultLocale"`
				UserPerms struct {
					Perms   []string `json:"permissions"`
					Origins []string `json:"origins"`
				} `json:"userPermissions"`
			} `json:"addons"`
		}
		if json.Unmarshal(b, &d) != nil {
			continue
		}
		for _, a := range d.Addons {
			if a.Type != "extension" || a.Location != "app-profile" {
				continue
			}
			e := Extension{Browser: "Firefox", Name: a.Default.Name, ID: a.ID, Version: a.Version, Path: filepath.Dir(f)}
			e.Perms = append(a.UserPerms.Perms, a.UserPerms.Origins...)
			for _, p := range e.Perms {
				if riskyPerms[p] {
					e.Risky = true
					e.Why = "permissões amplas"
					break
				}
			}
			out = append(out, e)
		}
	}
	return out
}
