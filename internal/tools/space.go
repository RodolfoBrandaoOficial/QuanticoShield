// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package tools

import (
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"sort"
	"sync"
	"time"
)

type Entry struct {
	Name  string `json:"name"`
	Path  string `json:"path"`
	Size  int64  `json:"size"`
	Files int64  `json:"files"`
	Dir   bool   `json:"dir"`
}

var skipRoots = map[string]bool{"/proc": true, "/sys": true, "/dev": true, "/run": true}

// SpaceLens lista os filhos diretos de path com o tamanho de cada um (lupa de espaço).
func SpaceLens(ctx context.Context, path string) ([]Entry, error) {
	if path == "" {
		path = UserHome()
	}
	path = filepath.Clean(path)
	if !filepath.IsAbs(path) {
		return nil, errors.New("caminho precisa ser absoluto")
	}
	st, err := os.Lstat(path)
	if err != nil || !st.IsDir() {
		return nil, errors.New("não é uma pasta")
	}
	ents, err := os.ReadDir(path)
	if err != nil {
		return nil, err
	}
	ctx, cancel := context.WithTimeout(ctx, 90*time.Second)
	defer cancel()
	out := make([]Entry, len(ents))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)
	for i, e := range ents {
		p := filepath.Join(path, e.Name())
		out[i] = Entry{Name: e.Name(), Path: p, Dir: e.IsDir()}
		if e.Type()&fs.ModeSymlink != 0 || skipRoots[p] {
			continue
		}
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, p string, isDir bool) {
			defer wg.Done()
			defer func() { <-sem }()
			if isDir {
				out[i].Size, out[i].Files = DirSize(ctx, p)
			} else if info, err := os.Lstat(p); err == nil {
				out[i].Size, out[i].Files = info.Size(), 1
			}
		}(i, p, e.IsDir())
	}
	wg.Wait()
	sort.Slice(out, func(i, j int) bool { return out[i].Size > out[j].Size })
	return out, nil
}

type BigFile struct {
	Path string    `json:"path"`
	Size int64     `json:"size"`
	Mod  time.Time `json:"mod"`
	Acc  time.Time `json:"acc"`
	AgeD int       `json:"age_days"`
}

// FindLarge acha arquivos grandes e antigos ("fundo do baú"). minMB e olderDays filtram; limit corta a lista.
func FindLarge(ctx context.Context, roots []string, minMB, olderDays, limit int) []BigFile {
	if len(roots) == 0 {
		roots = []string{UserHome()}
	}
	if minMB < 1 {
		minMB = 100
	}
	if limit < 1 || limit > 1000 {
		limit = 200
	}
	cut := time.Now().AddDate(0, 0, -olderDays)
	var out []BigFile
	for _, root := range roots {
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
				if skipRoots[p] || n == ".Trash" || n == "Trash" {
					return fs.SkipDir
				}
				if runtime.GOOS == "darwin" && (p == filepath.Join(UserHome(), "Library") || filepath.Ext(n) == ".app" || filepath.Ext(n) == ".photoslibrary") {
					return fs.SkipDir
				}
				return nil
			}
			if !d.Type().IsRegular() {
				return nil
			}
			info, err := d.Info()
			if err != nil || info.Size() < int64(minMB)<<20 || info.ModTime().After(cut) {
				return nil
			}
			if UserDeletable(p) != nil {
				return nil
			}
			out = append(out, BigFile{Path: p, Size: info.Size(), Mod: info.ModTime(), AgeD: int(time.Since(info.ModTime()).Hours() / 24)})
			return nil
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Size > out[j].Size })
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}
