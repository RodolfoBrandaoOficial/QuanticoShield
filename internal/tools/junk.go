// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package tools

import (
	"context"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// Category é um grupo de lixo que pode ser analisado e limpo.
type Category struct {
	ID        string                 `json:"id"`
	Group     string                 `json:"group"` // sistema | mail | lixo
	Name      string                 `json:"name"`
	Desc      string                 `json:"desc"`
	Roots     []string               `json:"-"`
	MinAgeH   int                    `json:"-"` // só arquivos mais antigos que isso (horas)
	Match     func(name string) bool `json:"-"` // filtro opcional pelo nome
	NeedsRoot bool                   `json:"needs_root"`
	Size      int64                  `json:"size"`
	Files     int64                  `json:"files"`
	Skipped   string                 `json:"skipped,omitempty"`
}

func envp(k string, parts ...string) string {
	v := os.Getenv(k)
	if v == "" {
		return ""
	}
	return filepath.Join(append([]string{v}, parts...)...)
}

func nonEmpty(l ...string) []string {
	var o []string
	for _, s := range l {
		if s != "" {
			o = append(o, s)
		}
	}
	return o
}

func rotatedLog(n string) bool {
	l := strings.ToLower(n)
	if strings.HasSuffix(l, ".gz") || strings.HasSuffix(l, ".old") || strings.HasSuffix(l, ".xz") || strings.HasSuffix(l, ".bz2") {
		return true
	}
	if i := strings.LastIndexByte(l, '.'); i > 0 && i+1 < len(l) {
		for _, c := range l[i+1:] {
			if c < '0' || c > '9' {
				return false
			}
		}
		return true
	}
	return false
}

func Categories() []*Category {
	h := UserHome()
	var cs []*Category
	switch runtime.GOOS {
	case "darwin":
		cs = []*Category{
			{ID: "cache_usuario", Group: "sistema", Name: "Caches do usuário", Desc: "Arquivos temporários de aplicativos (são recriados quando necessário)", Roots: []string{filepath.Join(h, "Library", "Caches")}},
			{ID: "logs_usuario", Group: "sistema", Name: "Registros (logs) do usuário", Desc: "Logs de aplicativos", Roots: []string{filepath.Join(h, "Library", "Logs")}},
			{ID: "xcode", Group: "sistema", Name: "Dados derivados do Xcode", Desc: "DerivedData e arquivos de compilação (recriados ao compilar)", Roots: []string{filepath.Join(h, "Library", "Developer", "Xcode", "DerivedData")}},
			{ID: "mail_anexos", Group: "mail", Name: "Anexos do Mail", Desc: "Cópias de anexos baixados pelo Mail (os e-mails não são afetados)", Roots: []string{filepath.Join(h, "Library", "Containers", "com.apple.mail", "Data", "Library", "Mail Downloads")}},
			{ID: "lixeira", Group: "lixo", Name: "Lixeira", Desc: "Esvazia a lixeira do usuário", Roots: []string{filepath.Join(h, ".Trash")}},
		}
	case "windows":
		cs = []*Category{
			{ID: "temp_usuario", Group: "sistema", Name: "Arquivos temporários do usuário", Desc: "Pasta TEMP (arquivos com mais de 1 dia)", Roots: nonEmpty(os.TempDir()), MinAgeH: 24},
			{ID: "inetcache", Group: "sistema", Name: "Cache de internet", Desc: "Cache do Windows/Edge/IE", Roots: nonEmpty(envp("LOCALAPPDATA", "Microsoft", "Windows", "INetCache"))},
			{ID: "miniaturas", Group: "sistema", Name: "Cache de miniaturas", Desc: "thumbcache do Explorer", Roots: nonEmpty(envp("LOCALAPPDATA", "Microsoft", "Windows", "Explorer")), Match: func(n string) bool { return strings.HasPrefix(strings.ToLower(n), "thumbcache_") }},
			{ID: "temp_windows", Group: "sistema", Name: "Temporários do Windows", Desc: "C:\\Windows\\Temp (administrador)", Roots: nonEmpty(envp("SystemRoot", "Temp")), MinAgeH: 24, NeedsRoot: true},
		}
	default:
		cs = []*Category{
			{ID: "cache_usuario", Group: "sistema", Name: "Caches do usuário", Desc: "~/.cache (recriado pelos aplicativos)", Roots: []string{filepath.Join(h, ".cache")}},
			{ID: "temp_usuario", Group: "sistema", Name: "Temporários antigos", Desc: "/tmp e /var/tmp: seus arquivos com mais de 3 dias", Roots: []string{"/tmp", "/var/tmp"}, MinAgeH: 72},
			{ID: "logs_antigos", Group: "sistema", Name: "Logs rotacionados", Desc: "/var/log: arquivos .gz/.old/.1 (administrador)", Roots: []string{"/var/log"}, Match: rotatedLog, NeedsRoot: true},
			{ID: "apt_cache", Group: "sistema", Name: "Pacotes baixados (apt)", Desc: "/var/cache/apt/archives (administrador)", Roots: []string{"/var/cache/apt/archives"}, Match: func(n string) bool { return strings.HasSuffix(n, ".deb") }, NeedsRoot: true},
			{ID: "lixeira", Group: "lixo", Name: "Lixeira", Desc: "Esvazia a lixeira do usuário", Roots: []string{filepath.Join(h, ".local", "share", "Trash")}},
		}
	}
	return cs
}

func (c *Category) eligible(p string, info fs.FileInfo) bool {
	if !info.Mode().IsRegular() && info.Mode()&fs.ModeSymlink == 0 {
		return false
	}
	if c.MinAgeH > 0 && time.Since(info.ModTime()) < time.Duration(c.MinAgeH)*time.Hour {
		return false
	}
	if c.Match != nil && !c.Match(filepath.Base(p)) {
		return false
	}
	if strings.HasPrefix(p, "/tmp") || strings.HasPrefix(p, "/var/tmp") {
		// só do próprio usuário e sem tocar em sockets/pastas de serviços
		if !ownedByMe(info) {
			return false
		}
	}
	return true
}

// Analyze calcula o tamanho de cada categoria.
func Analyze(ctx context.Context) []*Category {
	cs := Categories()
	for _, c := range cs {
		if c.NeedsRoot && !isRoot() && runtime.GOOS != "windows" {
			c.Skipped = "precisa de administrador"
			continue
		}
		for _, root := range c.Roots {
			walkCat(ctx, c, root, func(p string, info fs.FileInfo) {
				c.Size += info.Size()
				c.Files++
			})
		}
	}
	return cs
}

func walkCat(ctx context.Context, c *Category, root string, fn func(string, fs.FileInfo)) {
	if st, err := os.Lstat(root); err != nil || !st.IsDir() {
		return
	}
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
			n := d.Name()
			if (root == "/tmp" || root == "/var/tmp") && (strings.HasPrefix(n, "systemd-private") || n == ".X11-unix" || n == ".ICE-unix" || strings.HasPrefix(n, "snap-private")) {
				return fs.SkipDir
			}
			return nil
		}
		info, err := d.Info()
		if err != nil || !c.eligible(p, info) {
			return nil
		}
		fn(p, info)
		return nil
	})
}

type CleanResult struct {
	ID     string `json:"id"`
	Freed  int64  `json:"freed"`
	Files  int64  `json:"files"`
	Errors int64  `json:"errors"`
}

// Clean remove os arquivos elegíveis das categorias pedidas (por ID). Nunca sai das pastas da categoria.
func Clean(ctx context.Context, ids []string) []CleanResult {
	want := map[string]bool{}
	for _, i := range ids {
		want[i] = true
	}
	var out []CleanResult
	for _, c := range Categories() {
		if !want[c.ID] {
			continue
		}
		r := CleanResult{ID: c.ID}
		if c.NeedsRoot && !isRoot() && runtime.GOOS != "windows" {
			r.Errors++
			out = append(out, r)
			continue
		}
		for _, root := range c.Roots {
			var files []string
			var sizes []int64
			walkCat(ctx, c, root, func(p string, info fs.FileInfo) {
				files = append(files, p)
				sizes = append(sizes, info.Size())
			})
			for i, p := range files {
				// reconfere que continua dentro da raiz da categoria (sem escapar por link)
				if rel, err := filepath.Rel(root, p); err != nil || strings.HasPrefix(rel, "..") {
					r.Errors++
					continue
				}
				if err := os.Remove(p); err != nil {
					r.Errors++
					continue
				}
				r.Freed += sizes[i]
				r.Files++
			}
			pruneEmptyDirs(root)
		}
		out = append(out, r)
	}
	return out
}

func pruneEmptyDirs(root string) {
	var dirs []string
	_ = filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err == nil && d.IsDir() && p != root {
			dirs = append(dirs, p)
		}
		return nil
	})
	for i := len(dirs) - 1; i >= 0; i-- {
		_ = os.Remove(dirs[i]) // só remove se estiver vazia
	}
}
