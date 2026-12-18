// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package core

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/md5"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"sync/atomic"
	"time"
)

type Engine struct {
	cfg *Config
	db  atomic.Pointer[DB]
}

func NewEngine(cfg *Config) (*Engine, error) {
	e := &Engine{cfg: cfg}
	if err := e.Reload(); err != nil {
		return nil, err
	}
	return e, nil
}

func (e *Engine) Reload() error {
	d, err := LoadDB()
	if err != nil {
		return err
	}
	e.db.Store(d)
	return nil
}

func (e *Engine) DB() *DB             { return e.db.Load() }
func (e *Engine) Config() *Config     { return e.cfg }
func (e *Engine) SetConfig(c *Config) { e.cfg = c }

type sums struct {
	md5    [16]byte
	sha1   [20]byte
	sha256 [32]byte
}

// ---------------------------------------------------------------- arquivo

var errSkip = errors.New("ignorado")

// ScanFile analisa um arquivo regular. Nunca executa o conteúdo.
func (e *Engine) ScanFile(path string) (dets []Detection, size int64, err error) {
	// um arquivo malformado nunca pode derrubar o antivírus inteiro
	defer func() {
		if r := recover(); r != nil {
			dets, size, err = nil, 0, fmt.Errorf("erro interno ao analisar %s: %v", path, r)
		}
	}()
	return e.scanFile(path)
}

func (e *Engine) scanFile(path string) ([]Detection, int64, error) {
	st, err := os.Lstat(path)
	if err != nil {
		return nil, 0, err
	}
	if !st.Mode().IsRegular() || st.Size() == 0 {
		return nil, 0, errSkip
	}
	f, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	defer f.Close()
	limit := int64(e.cfg.MaxFileMB) << 20
	n := st.Size()
	if n > limit {
		n = limit
	}
	buf := make([]byte, n)
	if _, err := io.ReadFull(f, buf); err != nil && !errors.Is(err, io.ErrUnexpectedEOF) {
		return nil, 0, err
	}
	hm, hs1, hs2 := md5.New(), sha1.New(), sha256.New()
	w := io.MultiWriter(hm, hs1, hs2)
	_, _ = w.Write(buf)
	if st.Size() > n { // arquivo maior que o limite: hash do arquivo todo, conteúdo só do começo
		_, _ = io.Copy(w, f)
	}
	var s sums
	copy(s.md5[:], hm.Sum(nil))
	copy(s.sha1[:], hs1.Sum(nil))
	copy(s.sha256[:], hs2.Sum(nil))
	dets := e.scanBuffer(path, buf, st.Size(), &s, 0, 0)
	now := time.Now()
	for i := range dets {
		dets[i].Time = now
		dets[i].File = path
		if dets[i].SHA256 == "" {
			dets[i].SHA256 = hex.EncodeToString(s.sha256[:])
		}
		dets[i].Size = st.Size()
	}
	return dets, st.Size(), nil
}

func (e *Engine) scanBuffer(name string, buf []byte, size int64, s *sums, depth int, budget int64) []Detection {
	db := e.db.Load()
	var out []Detection
	add := func(eng, nm string, sev Severity, detail string) {
		out = append(out, Detection{Path: name, Name: nm, Engine: eng, Severity: sev, Detail: detail})
	}
	if s == nil {
		s = &sums{md5: md5.Sum(buf), sha1: sha1.Sum(buf), sha256: sha256.Sum256(buf)}
	}
	// lista de permitidos (falsos positivos conhecidos)
	if _, ok := db.allow[s.sha256]; ok {
		return nil
	}
	if _, ok := db.allowM[s.md5]; ok {
		return nil
	}
	// EICAR (arquivo de teste padrão da indústria; montado em runtime)
	if size < 200 && isEicar(buf) {
		add("builtin", "Eicar-Test-Signature", SevMalware, "arquivo de teste padrão (inofensivo)")
		return out
	}
	// hashes
	if h, ok := db.sha256[s.sha256]; ok && (h.size < 0 || h.size == size) {
		add("hash", db.Name(h.name), SevMalware, "SHA-256")
	} else if h, ok := db.sha1[s.sha1]; ok && (h.size < 0 || h.size == size) {
		add("hash", db.Name(h.name), SevMalware, "SHA-1")
	} else if h, ok := db.md5[s.md5]; ok && (h.size < 0 || h.size == size) {
		add("hash", db.Name(h.name), SevMalware, "MD5")
	}
	if len(out) > 0 {
		return out
	}
	kind := fileKind(buf)
	typeOK := func(t string) bool {
		switch t {
		case "0":
			return true
		case "1":
			return kind == "pe"
		case "6":
			return kind == "elf"
		case "9":
			return kind == "macho"
		case "7":
			return kind == "text"
		}
		return false
	}
	for _, nm := range db.matchBody(buf, typeOK, 3) {
		add("clamav", nm, SevMalware, "assinatura de corpo")
	}
	// YARA
	yb := buf
	if lim := e.cfg.YaraMaxMB << 20; len(yb) > lim {
		yb = yb[:lim]
	}
	seen := map[string]bool{}
	for _, r := range db.yara {
		if len(out) >= 6 {
			break
		}
		if r.Match(yb, size) && !seen[r.Name] {
			seen[r.Name] = true
			sev, okR := yaraAllowed(r, name, r.Severity)
			if !okR {
				continue
			}
			det := r.Meta["description"]
			if sev == SevSuspicious && r.Severity == SevMalware && yaraContainerExt[strings.ToLower(filepath.Ext(name))] {
				det += " (dentro de imagem/instalador: provavelmente contém outro programa, confira)"
			}
			// bibliotecas de terceiros (vendor/) usam eval/zip:// de forma legítima: só suspeito
			if sev == SevMalware && r.Meta["vendor_soft"] == "1" && inVendor(filepath.ToSlash(name)) {
				sev = SevSuspicious
				det += " (em vendor/: provavelmente biblioteca legítima, confira)"
			}
			add("yara", "YARA."+r.Name, sev, det)
		}
	}
	// heurísticas
	if e.cfg.HeuristicsOn {
		for _, h := range heuristics(name, buf, kind, size) {
			add("heuristica", h.name, h.sev, h.detail)
		}
	}
	// arquivos compactados
	if e.cfg.ScanArchives && depth < 2 && len(out) == 0 {
		out = append(out, e.scanArchive(name, buf, depth, &budget)...)
	}
	return out
}

func isEicar(b []byte) bool {
	// montado em partes para o próprio binário não ser classificado como o arquivo de teste
	p := []string{"X5O!P%@AP[4\\PZX54(P^)7CC)7}$", "EICAR-STANDARD-", "ANTIVIRUS-TEST-FILE!", "$H+H*"}
	want := strings.Join(p, "")
	return bytes.HasPrefix(bytes.TrimSpace(b), []byte(want))
}

func fileKind(b []byte) string {
	switch {
	case len(b) > 64 && b[0] == 'M' && b[1] == 'Z':
		return "pe"
	case len(b) > 4 && b[0] == 0x7f && b[1] == 'E' && b[2] == 'L' && b[3] == 'F':
		return "elf"
	case len(b) > 4 && ((b[0] == 0xfe && b[1] == 0xed && b[2] == 0xfa) || (b[0] == 0xcf && b[1] == 0xfa && b[2] == 0xed) || (b[0] == 0xca && b[1] == 0xfe && b[2] == 0xba && b[3] == 0xbe)):
		return "macho"
	case len(b) > 4 && b[0] == 'P' && b[1] == 'K' && b[2] == 3 && b[3] == 4:
		return "zip"
	case len(b) > 2 && b[0] == 0x1f && b[1] == 0x8b:
		return "gzip"
	}
	n := len(b)
	if n > 4096 {
		n = 4096
	}
	for _, c := range b[:n] {
		if c == 0 {
			return "bin"
		}
	}
	return "text"
}

// ---------------------------------------------------------------- compactados (com limites anti-bomba)

const (
	maxArchiveTotal = 256 << 20
	maxEntry        = 64 << 20
	maxEntries      = 5000
)

func (e *Engine) scanArchive(name string, buf []byte, depth int, budget *int64) []Detection {
	var out []Detection
	kind := fileKind(buf)
	scanInner := func(inner string, data []byte) {
		*budget += int64(len(data))
		if *budget > maxArchiveTotal || len(out) >= 5 {
			return
		}
		for _, d := range e.scanBuffer(name+"!"+cleanName(inner), data, int64(len(data)), nil, depth+1, *budget) {
			d.Engine = "arquivo/" + d.Engine
			out = append(out, d)
		}
	}
	switch kind {
	case "zip":
		zr, err := zip.NewReader(bytes.NewReader(buf), int64(len(buf)))
		if err != nil {
			return nil
		}
		for i, zf := range zr.File {
			if i >= maxEntries || *budget > maxArchiveTotal {
				break
			}
			if zf.FileInfo().IsDir() || zf.UncompressedSize64 == 0 || zf.UncompressedSize64 > maxEntry || zf.Flags&1 != 0 {
				continue
			}
			rc, err := zf.Open()
			if err != nil {
				continue
			}
			data, _ := io.ReadAll(io.LimitReader(rc, maxEntry))
			rc.Close()
			scanInner(zf.Name, data)
		}
	case "gzip":
		gz, err := gzip.NewReader(bytes.NewReader(buf))
		if err != nil {
			return nil
		}
		data, _ := io.ReadAll(io.LimitReader(gz, maxEntry))
		if len(data) > 262 && string(data[257:262]) == "ustar" {
			tr := tar.NewReader(bytes.NewReader(data))
			for i := 0; i < maxEntries && *budget < maxArchiveTotal; i++ {
				h, err := tr.Next()
				if err != nil {
					break
				}
				if h.Typeflag != tar.TypeReg || h.Size == 0 || h.Size > maxEntry {
					continue
				}
				d, _ := io.ReadAll(io.LimitReader(tr, maxEntry))
				scanInner(h.Name, d)
			}
		} else {
			scanInner("(descompactado)", data)
		}
	}
	return out
}

func cleanName(s string) string { return clean(s, 120) }

// ---------------------------------------------------------------- varredura (jobs)

type JobSnapshot struct {
	ID      string      `json:"id"`
	Mode    string      `json:"mode"`
	State   string      `json:"state"` // running, done, cancelled
	Paths   []string    `json:"paths"`
	Started time.Time   `json:"started"`
	Ended   time.Time   `json:"ended,omitempty"`
	Files   int64       `json:"files"`
	Bytes   int64       `json:"bytes"`
	Errors  int64       `json:"errors"`
	Current string      `json:"current"`
	Threats []Detection `json:"threats"`
}

type Job struct {
	ID      string
	Mode    string
	Paths   []string
	Started time.Time
	ended   atomic.Int64
	files   atomic.Int64
	bytes   atomic.Int64
	errs    atomic.Int64
	current atomic.Value
	state   atomic.Value
	mu      sync.Mutex
	threats []Detection
	cancel  context.CancelFunc
	Done    chan struct{}
}

func (j *Job) Cancel() { j.cancel() }

func (j *Job) Snapshot() JobSnapshot {
	j.mu.Lock()
	th := append([]Detection(nil), j.threats...)
	j.mu.Unlock()
	s := JobSnapshot{ID: j.ID, Mode: j.Mode, State: j.state.Load().(string), Paths: j.Paths, Started: j.Started,
		Files: j.files.Load(), Bytes: j.bytes.Load(), Errors: j.errs.Load(), Threats: th}
	if c, ok := j.current.Load().(string); ok {
		s.Current = c
	}
	if t := j.ended.Load(); t > 0 {
		s.Ended = time.Unix(0, t)
	}
	return s
}

// FlashPaths: só os pontos de persistência e pastas temporárias de risco — termina em segundos.
func FlashPaths() []string {
	home, _ := os.UserHomeDir()
	var cand []string
	switch runtime.GOOS {
	case "windows":
		cand = []string{filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs\Startup`), filepath.Join(os.Getenv("ProgramData"), `Microsoft\Windows\Start Menu\Programs\StartUp`), os.Getenv("TEMP")}
	case "darwin":
		cand = []string{filepath.Join(home, "Library/LaunchAgents"), "/Library/LaunchAgents", "/Library/LaunchDaemons", "/tmp", "/Users/Shared", filepath.Join(home, "Downloads")}
	default:
		cand = []string{"/etc/cron.d", "/etc/cron.daily", "/var/spool/cron", "/etc/systemd/system", "/usr/local/bin", "/usr/local/sbin", "/tmp", "/var/tmp", "/dev/shm", filepath.Join(home, "Downloads")}
	}
	var out []string
	for _, p := range cand {
		if p == "" || strings.HasPrefix(p, `\`) {
			continue
		}
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			out = append(out, p)
		}
	}
	return out
}

// QuickPaths devolve os locais onde malware costuma ficar.
func QuickPaths() []string {
	var cand []string
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		cand = []string{os.Getenv("TEMP"), os.Getenv("APPDATA"), os.Getenv("LOCALAPPDATA") + `\Temp`, filepath.Join(home, "Downloads"), filepath.Join(home, "Desktop"),
			os.Getenv("ProgramData"), os.Getenv("SystemRoot") + `\Temp`}
	case "darwin":
		cand = []string{"/tmp", "/Users/Shared", filepath.Join(home, "Downloads"), filepath.Join(home, "Library/LaunchAgents"), "/Library/LaunchAgents", "/Library/LaunchDaemons", "/Applications"}
	default:
		cand = []string{"/tmp", "/var/tmp", "/dev/shm", "/etc/cron.d", "/etc/cron.daily", "/var/spool/cron", "/etc/systemd/system", "/usr/local/bin", "/usr/local/sbin",
			"/www/wwwroot", "/var/www", "/srv", "/root", "/opt", filepath.Join(home, "Downloads")}
	}
	var out []string
	for _, p := range cand {
		if p == "" || strings.HasPrefix(p, `\`) {
			continue
		}
		if _, err := os.Stat(p); err == nil {
			out = append(out, p)
		}
	}
	return out
}

func FullPaths() []string {
	if runtime.GOOS == "windows" {
		var out []string
		for c := 'C'; c <= 'Z'; c++ {
			p := string(c) + `:\`
			if _, err := os.Stat(p); err == nil {
				out = append(out, p)
			}
		}
		return out
	}
	return []string{"/"}
}

var skipDirs = map[string]bool{"/proc": true, "/sys": true, "/dev": true, "/run": true, "/snap": true, "/var/lib/docker/overlay2": true, "/System/Volumes": true}

// StartScan inicia uma varredura assíncrona. onThreat é chamado a cada detecção (pode ser nil).
func (e *Engine) StartScan(parent context.Context, mode string, paths []string, onThreat func(Detection)) *Job {
	ctx, cancel := context.WithCancel(parent)
	id := make([]byte, 6)
	_, _ = rand.Read(id)
	j := &Job{ID: hex.EncodeToString(id), Mode: mode, Paths: paths, Started: time.Now(), cancel: cancel, Done: make(chan struct{})}
	j.state.Store("running")
	go func() {
		defer close(j.Done)
		defer cancel()
		ch := make(chan string, 256)
		var wg sync.WaitGroup
		workers := runtime.NumCPU()
		if workers > 8 {
			workers = 8
		}
		for i := 0; i < workers; i++ {
			wg.Add(1)
			go func() {
				defer wg.Done()
				for p := range ch {
					j.current.Store(p)
					dets, sz, err := e.ScanFile(p)
					if err != nil {
						if !errors.Is(err, errSkip) {
							j.errs.Add(1)
						}
						continue
					}
					j.files.Add(1)
					j.bytes.Add(sz)
					for _, d := range dets {
						j.mu.Lock()
						j.threats = append(j.threats, d)
						j.mu.Unlock()
						if onThreat != nil {
							onThreat(d)
						}
					}
				}
			}()
		}
		for _, root := range paths {
			root = filepath.Clean(root)
			_ = filepath.WalkDir(root, func(p string, de fs.DirEntry, err error) error {
				if ctx.Err() != nil {
					return filepath.SkipAll
				}
				if err != nil {
					j.errs.Add(1)
					if de != nil && de.IsDir() {
						return filepath.SkipDir
					}
					return nil
				}
				if de.IsDir() {
					if skipDirs[p] || e.cfg.Excluded(p) {
						return filepath.SkipDir
					}
					return nil
				}
				if !de.Type().IsRegular() || e.cfg.Excluded(p) {
					return nil
				}
				select {
				case ch <- p:
				case <-ctx.Done():
					return filepath.SkipAll
				}
				return nil
			})
		}
		close(ch)
		wg.Wait()
		j.ended.Store(time.Now().UnixNano())
		if ctx.Err() != nil {
			j.state.Store("cancelled")
		} else {
			j.state.Store("done")
		}
	}()
	return j
}
