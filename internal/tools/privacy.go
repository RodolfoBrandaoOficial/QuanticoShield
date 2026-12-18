// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package tools

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"

	"quanticobit.com/qbshield/internal/sysmon"
)

type PrivItem struct {
	ID      string `json:"id"`
	Browser string `json:"browser"`
	Kind    string `json:"kind"` // cache | cookies | historico
	Size    int64  `json:"size"`
	Running bool   `json:"running"`
	paths   []string
}

var procName = map[string]string{"Chrome": "chrome", "Edge": "msedge", "Brave": "brave", "Chromium": "chromium", "Firefox": "firefox"}

func browserRunning(br string) bool {
	want := procName[br]
	for _, p := range sysmon.Processes() {
		n := strings.ToLower(filepath.Base(p.Exe))
		if n == "" {
			n = strings.ToLower(p.Comm)
		}
		if strings.Contains(n, want) {
			return true
		}
	}
	return false
}

func privTargets() []*PrivItem {
	var out []*PrivItem
	for br, root := range browserRoots() {
		var cache, cookies, hist []string
		if br == "Firefox" {
			cache, _ = filepath.Glob(filepath.Join(UserHome(), ".cache", "mozilla", "firefox", "*", "cache2"))
			if runtime.GOOS == "darwin" {
				cache, _ = filepath.Glob(filepath.Join(UserHome(), "Library", "Caches", "Firefox", "Profiles", "*", "cache2"))
			}
			cookies, _ = filepath.Glob(filepath.Join(root, "*", "cookies.sqlite*"))
			hist, _ = filepath.Glob(filepath.Join(root, "*", "places.sqlite*"))
		} else {
			cache, _ = filepath.Glob(filepath.Join(root, "*", "Cache"))
			c2, _ := filepath.Glob(filepath.Join(root, "*", "Code Cache"))
			cache = append(cache, c2...)
			cookies, _ = filepath.Glob(filepath.Join(root, "*", "Cookies*"))
			c3, _ := filepath.Glob(filepath.Join(root, "*", "Network", "Cookies*"))
			cookies = append(cookies, c3...)
			hist, _ = filepath.Glob(filepath.Join(root, "*", "History*"))
		}
		for kind, ps := range map[string][]string{"cache": cache, "cookies": cookies, "historico": hist} {
			if len(ps) == 0 {
				continue
			}
			out = append(out, &PrivItem{ID: strings.ToLower(br) + ":" + kind, Browser: br, Kind: kind, paths: ps})
		}
	}
	return out
}

func ListPrivacy(ctx context.Context) []*PrivItem {
	items := privTargets()
	for _, it := range items {
		it.Running = browserRunning(it.Browser)
		for _, p := range it.paths {
			if st, err := os.Lstat(p); err == nil {
				if st.IsDir() {
					s, _ := DirSize(ctx, p)
					it.Size += s
				} else {
					it.Size += st.Size()
				}
			}
		}
	}
	return items
}

// CleanPrivacy apaga os itens pedidos (IDs de ListPrivacy). Recusa se o navegador estiver aberto.
func CleanPrivacy(ids []string) (freed int64, errs []string) {
	want := map[string]bool{}
	for _, i := range ids {
		want[i] = true
	}
	for _, it := range privTargets() {
		if !want[it.ID] {
			continue
		}
		if browserRunning(it.Browser) {
			errs = append(errs, it.Browser+": feche o navegador antes de limpar")
			continue
		}
		for _, p := range it.paths {
			st, err := os.Lstat(p)
			if err != nil {
				continue
			}
			if st.IsDir() {
				_ = filepath.WalkDir(p, func(q string, d fs.DirEntry, err error) error {
					if err == nil && d.Type().IsRegular() {
						if info, e := d.Info(); e == nil && os.Remove(q) == nil {
							freed += info.Size()
						}
					}
					return nil
				})
			} else if os.Remove(p) == nil {
				freed += st.Size()
			}
		}
	}
	if freed == 0 && len(errs) == 0 {
		errs = append(errs, "nada para limpar")
	}
	return
}

var _ = errors.New
