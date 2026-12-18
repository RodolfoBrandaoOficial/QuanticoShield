// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package core

import (
	"context"
	"crypto/md5"
	"crypto/tls"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"os/user"
	"path"
	"path/filepath"
	"quanticobit.com/qbshield/internal/proc"
	"regexp"
	"runtime"
	"strings"
	"time"
)

// Source descreve uma fonte de assinaturas.
type Source struct {
	Name    string   `json:"name"`
	Kind    string   `json:"kind"`              // file | github
	URL     string   `json:"url,omitempty"`     // kind=file
	Dest    string   `json:"dest,omitempty"`    // relativo a sigs/
	MaxMB   int      `json:"max_mb,omitempty"`  // limite de download
	KeyEnv  string   `json:"key_env,omitempty"` // variável de ambiente com a chave (header Auth-Key)
	Repo    string   `json:"repo,omitempty"`    // kind=github: owner/repo
	Paths   []string `json:"paths,omitempty"`   // kind=github: pastas a varrer
	Enabled bool     `json:"enabled"`
	License string   `json:"license,omitempty"`
}

func DefaultSources() []Source {
	return []Source{
		{Name: "clamav-main", Kind: "file", URL: "https://database.clamav.net/main.cvd", Dest: "clamav/main.cvd", MaxMB: 500, Enabled: true, License: "ClamAV (GPL-2.0)"},
		{Name: "clamav-daily", Kind: "file", URL: "https://database.clamav.net/daily.cvd", Dest: "clamav/daily.cvd", MaxMB: 500, Enabled: true, License: "ClamAV (GPL-2.0)"},
		{Name: "feodo-ips", Kind: "file", URL: "https://feodotracker.abuse.ch/downloads/ipblocklist.txt", Dest: "ips/feodo.ips", MaxMB: 20, Enabled: true, License: "abuse.ch (CC0)"},
		{Name: "et-compromised-ips", Kind: "file", URL: "https://rules.emergingthreats.net/blockrules/compromised-ips.txt", Dest: "ips/et-compromised.ips", MaxMB: 20, Enabled: true},
		{Name: "cins-badguys-ips", Kind: "file", URL: "https://cinsscore.com/list/ci-badguys.txt", Dest: "ips/cins.ips", MaxMB: 20, Enabled: true},
		{Name: "malwarebazaar-sha256", Kind: "file", URL: "https://bazaar.abuse.ch/export/txt/sha256/recent/", Dest: "hashes/malwarebazaar.sha256", MaxMB: 50, KeyEnv: "ABUSECH_AUTH_KEY", Enabled: true, License: "abuse.ch (CC0); exige chave gratuita em ABUSECH_AUTH_KEY"},
		{Name: "sslbl-ips", Kind: "file", URL: "https://sslbl.abuse.ch/blacklist/sslipblacklist.txt", Dest: "ips/sslbl.ips", MaxMB: 20, Enabled: true, License: "abuse.ch (CC0)"},
		{Name: "ipsum-ips", Kind: "file", URL: "https://raw.githubusercontent.com/stamparm/ipsum/master/levels/3.txt", Dest: "ips/ipsum.ips", MaxMB: 20, Enabled: true, License: "ipsum (Unlicense), IPs em 3+ listas de bloqueio"},
		{Name: "binarydefense-ips", Kind: "file", URL: "https://www.binarydefense.com/banlist.txt", Dest: "ips/binarydefense.ips", MaxMB: 20, Enabled: true},
		{Name: "blocklistde-ips", Kind: "file", URL: "https://lists.blocklist.de/lists/all.txt", Dest: "ips/blocklistde.ips", MaxMB: 20, Enabled: true},
		{Name: "greensnow-ips", Kind: "file", URL: "https://blocklist.greensnow.co/greensnow.txt", Dest: "ips/greensnow.ips", MaxMB: 20, Enabled: true},
		{Name: "signature-base-hashes", Kind: "file", URL: "https://raw.githubusercontent.com/Neo23x0/signature-base/master/iocs/hash-iocs.txt", Dest: "hashes/signature-base.hashes", MaxMB: 50, Enabled: true, License: "Detection Rule License 1.1 (Florian Roth)"},
		{Name: "yara-signature-base", Kind: "github", Repo: "Neo23x0/signature-base", Paths: []string{"yara"}, Dest: "yara/signature-base", Enabled: true, License: "Detection Rule License 1.1 (Florian Roth)"},
		{Name: "yara-reversinglabs", Kind: "github", Repo: "ReversingLabs/reversinglabs-yara-rules", Paths: []string{"yara"}, Dest: "yara/reversinglabs", Enabled: true, License: "MIT"},
		{Name: "yara-bartblaze", Kind: "github", Repo: "bartblaze/Yara-rules", Paths: []string{"rules"}, Dest: "yara/bartblaze", Enabled: true, License: "MIT"},
		{Name: "yara-elastic", Kind: "github", Repo: "elastic/protections-artifacts", Paths: []string{"yara/rules"}, Dest: "yara/elastic", Enabled: true, License: "Elastic License 2.0 (uso local)"},
		{Name: "yara-community-rules", Kind: "github", Repo: "Yara-Rules/rules", Paths: []string{"malware", "webshells", "exploit_kits", "packers"}, Dest: "yara/community", Enabled: true, License: "GPL-2.0"},
	}
}

// KeyFile é o arquivo onde a chave de uma fonte pode ser guardada (alternativa à variável de ambiente,
// útil para o serviço e o app, que não herdam o ambiente do terminal).
func KeyFile(src Source) string {
	return filepath.Join(Dir(), "keys", strings.ToLower(reSafeKeyName.ReplaceAllString(src.KeyEnv, "_"))+".key")
}

var reSafeKeyName = regexp.MustCompile(`[^A-Za-z0-9_-]`)

// SourceKey devolve a chave da fonte: variável de ambiente ou arquivo <home>/keys/<nome>.key.
func SourceKey(src Source) string {
	if src.KeyEnv == "" {
		return ""
	}
	if v := strings.TrimSpace(os.Getenv(src.KeyEnv)); v != "" {
		return v
	}
	b, err := os.ReadFile(KeyFile(src))
	if err != nil || len(b) > 512 {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// SetSourceKey grava a chave (0600) para uso futuro pelo atualizador.
func SetSourceKey(keyEnv, value string) error {
	value = strings.TrimSpace(value)
	if keyEnv == "" || value == "" || len(value) > 256 || strings.ContainsAny(value, "\r\n \t") {
		return errors.New("chave inválida")
	}
	p := KeyFile(Source{KeyEnv: keyEnv})
	if err := os.MkdirAll(filepath.Dir(p), 0o700); err != nil {
		return err
	}
	return os.WriteFile(p, []byte(value+"\n"), 0o600)
}

func LoadSources() []Source {
	p := filepath.Join(Dir(), "sources.json")
	b, err := os.ReadFile(p)
	if err != nil {
		return DefaultSources()
	}
	var s []Source
	if json.Unmarshal(b, &s) != nil || len(s) == 0 {
		return DefaultSources()
	}
	return s
}

// WriteDefaultSources grava sources.json para o usuário editar (adicionar/desligar fontes).
func WriteDefaultSources() error {
	b, _ := json.MarshalIndent(DefaultSources(), "", "  ")
	return os.WriteFile(filepath.Join(Dir(), "sources.json"), b, 0o600)
}

type fileState struct {
	ETag    string    `json:"etag,omitempty"`
	LastMod string    `json:"last_modified,omitempty"`
	SHA     string    `json:"sha,omitempty"`
	When    time.Time `json:"when"`
}

type UpdateReport struct {
	Updated []string `json:"updated"`
	Same    []string `json:"unchanged"`
	Skipped []string `json:"skipped"`
	Errors  []string `json:"errors"`
}

var reSafeName = regexp.MustCompile(`^[A-Za-z0-9._-]{1,120}$`)

func httpClient() *http.Client {
	return &http.Client{
		Timeout: 15 * time.Minute,
		Transport: &http.Transport{
			TLSClientConfig:     &tls.Config{MinVersion: tls.VersionTLS12},
			Proxy:               http.ProxyFromEnvironment,
			TLSHandshakeTimeout: 20 * time.Second,
		},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if req.URL.Scheme != "https" {
				return errors.New("redirecionamento para http bloqueado")
			}
			if len(via) > 5 {
				return errors.New("redirecionamentos demais")
			}
			return nil
		},
	}
}

func ua() string {
	return fmt.Sprintf("QBShield/%s (%s/%s; +https://quanticobit.com)", Version, runtime.GOOS, runtime.GOARCH)
}

func statePath() string { return filepath.Join(Dir("sigs"), ".state.json") }

func loadState() map[string]fileState {
	m := map[string]fileState{}
	if b, err := os.ReadFile(statePath()); err == nil {
		_ = json.Unmarshal(b, &m)
	}
	return m
}

func saveState(m map[string]fileState) {
	b, _ := json.Marshal(m)
	_ = os.WriteFile(statePath(), b, 0o600)
}

// Update baixa as fontes habilitadas. Cada arquivo é gravado em temporário, validado e só então
// renomeado; falha numa fonte não afeta as demais. Nada baixado é executado.
func Update(ctx context.Context, logf func(string)) UpdateReport {
	if logf == nil {
		logf = func(string) {}
	}
	rep := UpdateReport{}
	st := loadState()
	cl := httpClient()
	root := Dir("sigs")
	// ClamAV: a rede deles só atende o freshclam oficial. Se ele está instalado, usamos; senão, avisamos
	// (sem tratar como erro) em vez de bater no servidor e levar 403.
	clamHandled := false
	if _, err := exec.LookPath("freshclam"); err == nil {
		for _, src := range LoadSources() {
			if src.Enabled && strings.Contains(src.URL, "database.clamav.net") {
				logf("→ ClamAV via freshclam oficial")
				if ferr := Freshclam(ctx, logf); ferr != nil {
					rep.Errors = append(rep.Errors, "clamav (freshclam): "+clean(ferr.Error(), 200))
				} else {
					rep.Updated = append(rep.Updated, "clamav (freshclam)")
				}
				clamHandled = true
				break
			}
		}
	}
	for _, src := range LoadSources() {
		if !src.Enabled {
			rep.Skipped = append(rep.Skipped, src.Name+" (desligada)")
			continue
		}
		if ctx.Err() != nil {
			break
		}
		if strings.Contains(src.URL, "database.clamav.net") {
			if !clamHandled {
				rep.Skipped = append(rep.Skipped, src.Name+" (instale o freshclam oficial para baixar o ClamAV: macOS 'brew install clamav', Debian/Ubuntu 'apt install clamav-freshclam')")
			}
			continue
		}
		if src.KeyEnv != "" && SourceKey(src) == "" {
			rep.Skipped = append(rep.Skipped, src.Name+" (precisa de chave grátis: defina "+src.KeyEnv+" ou grave em "+KeyFile(src)+")")
			continue
		}
		logf("→ " + src.Name)
		var err error
		var changed bool
		switch src.Kind {
		case "file":
			changed, err = updateFile(ctx, cl, root, src, st)
		case "github":
			changed, err = updateGitHub(ctx, cl, root, src, st, logf)
		default:
			err = errors.New("tipo de fonte desconhecido")
		}
		switch {
		case err != nil:
			rep.Errors = append(rep.Errors, src.Name+": "+clean(err.Error(), 200))
			logf("  erro: " + clean(err.Error(), 200))
		case changed:
			rep.Updated = append(rep.Updated, src.Name)
		default:
			rep.Same = append(rep.Same, src.Name)
		}
		saveState(st)
	}
	return rep
}

func safeDest(root, rel string) (string, error) {
	rel = filepath.Clean(rel)
	if filepath.IsAbs(rel) || strings.HasPrefix(rel, "..") {
		return "", errors.New("destino inválido")
	}
	full := filepath.Join(root, rel)
	if !strings.HasPrefix(full, root+string(os.PathSeparator)) {
		return "", errors.New("destino fora de sigs/")
	}
	return full, os.MkdirAll(filepath.Dir(full), 0o700)
}

func updateFile(ctx context.Context, cl *http.Client, root string, src Source, st map[string]fileState) (bool, error) {
	u, err := url.Parse(src.URL)
	if err != nil || u.Scheme != "https" {
		return false, errors.New("somente URLs https")
	}
	dest, err := safeDest(root, src.Dest)
	if err != nil {
		return false, err
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", src.URL, nil)
	req.Header.Set("User-Agent", ua())
	if src.KeyEnv != "" {
		req.Header.Set("Auth-Key", SourceKey(src))
	}
	if old, ok := st[src.Name]; ok {
		if _, err := os.Stat(dest); err == nil {
			if old.ETag != "" {
				req.Header.Set("If-None-Match", old.ETag)
			}
			if old.LastMod != "" {
				req.Header.Set("If-Modified-Since", old.LastMod)
			}
		}
	}
	resp, err := cl.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotModified {
		return false, nil
	}
	if resp.StatusCode != 200 {
		if (resp.StatusCode == 403 || resp.StatusCode == 429) && strings.Contains(src.URL, "clamav.net") {
			return false, fmt.Errorf("HTTP %d: a rede do ClamAV só atende o freshclam oficial; instale-o e rode 'qbshield update --freshclam'", resp.StatusCode)
		}
		return false, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	max := int64(src.MaxMB)
	if max <= 0 {
		max = 50
	}
	tmp := dest + ".part"
	f, err := os.OpenFile(tmp, os.O_WRONLY|os.O_CREATE|os.O_TRUNC, 0o600)
	if err != nil {
		return false, err
	}
	n, err := io.Copy(f, io.LimitReader(resp.Body, max<<20+1))
	cerr := f.Close()
	if err == nil {
		err = cerr
	}
	if err == nil && n > max<<20 {
		err = fmt.Errorf("arquivo maior que o limite de %d MB", max)
	}
	if err == nil {
		err = validateDownloaded(tmp, dest)
	}
	if err != nil {
		_ = os.Remove(tmp)
		return false, err
	}
	if err := os.Rename(tmp, dest); err != nil {
		return false, err
	}
	st[src.Name] = fileState{ETag: resp.Header.Get("ETag"), LastMod: resp.Header.Get("Last-Modified"), When: time.Now()}
	return true, nil
}

// validateDownloaded confere o conteúdo antes de aceitar (CVD: cabeçalho + MD5; YARA: precisa ter regra).
func validateDownloaded(tmp, dest string) error {
	l := strings.ToLower(dest)
	switch {
	case strings.HasSuffix(l, ".cvd"):
		f, err := os.Open(tmp)
		if err != nil {
			return err
		}
		defer f.Close()
		hdr := make([]byte, 512)
		if _, err := io.ReadFull(f, hdr); err != nil || !strings.HasPrefix(string(hdr), "ClamAV-VDB:") {
			return errors.New("não é um CVD válido (servidor devolveu outra coisa?)")
		}
		parts := strings.Split(strings.TrimRight(string(hdr), " \x00\n"), ":")
		if len(parts) < 6 {
			return errors.New("cabeçalho CVD incompleto")
		}
		h := md5.New()
		if _, err := io.Copy(h, f); err != nil {
			return err
		}
		if hex.EncodeToString(h.Sum(nil)) != strings.ToLower(parts[5]) {
			return errors.New("MD5 do CVD não confere; download descartado")
		}
	case strings.HasSuffix(l, ".yar") || strings.HasSuffix(l, ".yara"):
		b, err := os.ReadFile(tmp)
		if err != nil {
			return err
		}
		r, un := ParseYara(string(b), "x")
		if len(r) == 0 && un == 0 {
			return errors.New("arquivo YARA sem nenhuma regra reconhecível")
		}
	case strings.HasSuffix(l, ".ips") || strings.HasSuffix(l, ".sha256") || strings.HasSuffix(l, ".hashes") || strings.HasSuffix(l, ".md5"):
		b, err := os.ReadFile(tmp)
		if err != nil {
			return err
		}
		if len(b) > 0 && strings.Contains(strings.ToLower(string(b[:min(len(b), 512)])), "<html") {
			return errors.New("servidor devolveu HTML em vez da lista (bloqueio/erro)")
		}
	}
	return nil
}

type ghItem struct {
	Name        string `json:"name"`
	Path        string `json:"path"`
	Type        string `json:"type"`
	Size        int64  `json:"size"`
	SHA         string `json:"sha"`
	DownloadURL string `json:"download_url"`
}

func ghGet(ctx context.Context, cl *http.Client, u string, v any) error {
	req, _ := http.NewRequestWithContext(ctx, "GET", u, nil)
	req.Header.Set("User-Agent", ua())
	req.Header.Set("Accept", "application/vnd.github+json")
	if t := os.Getenv("GITHUB_TOKEN"); t != "" {
		req.Header.Set("Authorization", "Bearer "+t)
	}
	resp, err := cl.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == 403 || resp.StatusCode == 429 {
		return errors.New("limite da API do GitHub atingido (defina GITHUB_TOKEN para aumentar)")
	}
	if resp.StatusCode != 200 {
		return fmt.Errorf("GitHub HTTP %d", resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 8<<20)).Decode(v)
}

var reRepo = regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`)

func updateGitHub(ctx context.Context, cl *http.Client, root string, src Source, st map[string]fileState, logf func(string)) (bool, error) {
	if !reRepo.MatchString(src.Repo) {
		return false, errors.New("repo inválido")
	}
	changed := false
	count := 0
	var walk func(p string, depth int) error
	walk = func(p string, depth int) error {
		var items []ghItem
		if err := ghGet(ctx, cl, "https://api.github.com/repos/"+src.Repo+"/contents/"+escapePath(p), &items); err != nil {
			return err
		}
		for _, it := range items {
			if ctx.Err() != nil {
				return ctx.Err()
			}
			if it.Type == "dir" && depth < 3 {
				if err := walk(it.Path, depth+1); err != nil {
					logf("  " + clean(err.Error(), 100))
				}
				continue
			}
			ln := strings.ToLower(it.Name)
			if it.Type != "file" || !(strings.HasSuffix(ln, ".yar") || strings.HasSuffix(ln, ".yara")) || it.Size > 4<<20 || it.DownloadURL == "" {
				continue
			}
			if count++; count > 600 {
				return nil
			}
			if !reSafeName.MatchString(it.Name) {
				continue
			}
			key := src.Name + "|" + it.Path
			rel := path.Join(src.Dest, strings.ReplaceAll(strings.TrimPrefix(it.Path, "/"), "/", "__"))
			dest, err := safeDest(root, rel)
			if err != nil {
				continue
			}
			if old, ok := st[key]; ok && old.SHA == it.SHA {
				if _, err := os.Stat(dest); err == nil {
					continue
				}
			}
			du, err := url.Parse(it.DownloadURL)
			if err != nil || du.Scheme != "https" || (du.Host != "raw.githubusercontent.com" && !strings.HasSuffix(du.Host, ".githubusercontent.com")) {
				continue
			}
			req, _ := http.NewRequestWithContext(ctx, "GET", it.DownloadURL, nil)
			req.Header.Set("User-Agent", ua())
			resp, err := cl.Do(req)
			if err != nil {
				continue
			}
			b, _ := io.ReadAll(io.LimitReader(resp.Body, 4<<20+1))
			resp.Body.Close()
			if resp.StatusCode != 200 || len(b) > 4<<20 {
				continue
			}
			tmp := dest + ".part"
			if err := os.WriteFile(tmp, b, 0o600); err != nil {
				continue
			}
			if err := validateDownloaded(tmp, dest); err != nil {
				_ = os.Remove(tmp)
				continue
			}
			if err := os.Rename(tmp, dest); err == nil {
				st[key] = fileState{SHA: it.SHA, When: time.Now()}
				changed = true
			}
		}
		return nil
	}
	for _, p := range src.Paths {
		if err := walk(p, 0); err != nil {
			return changed, err
		}
	}
	return changed, nil
}

func escapePath(p string) string {
	parts := strings.Split(p, "/")
	for i := range parts {
		parts[i] = url.PathEscape(parts[i])
	}
	return strings.Join(parts, "/")
}

// ImportFile copia um arquivo de assinatura local (.cvd/.cld/.hdb/.hsb/.ndb/.yar/.sha256/.ips...) para sigs/import,
// após validar. Útil offline (por exemplo, os .cvd baixados com o freshclam de outra máquina).
func ImportFile(src string) (string, error) {
	name := filepath.Base(src)
	if !reSafeName.MatchString(name) {
		return "", errors.New("nome de arquivo com caracteres não permitidos")
	}
	ok := false
	for _, e := range []string{".cvd", ".cld", ".hdb", ".hsb", ".hdu", ".hsu", ".ndb", ".ndu", ".fp", ".sfp", ".yar", ".yara", ".sha256", ".md5", ".hashes", ".ips"} {
		if strings.HasSuffix(strings.ToLower(name), e) {
			ok = true
		}
	}
	if !ok {
		return "", errors.New("extensão não suportada")
	}
	dest, err := safeDest(Dir("sigs"), filepath.Join("import", name))
	if err != nil {
		return "", err
	}
	b, err := os.ReadFile(src)
	if err != nil {
		return "", err
	}
	tmp := dest + ".part"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return "", err
	}
	if err := validateDownloaded(tmp, dest); err != nil {
		_ = os.Remove(tmp)
		return "", err
	}
	return dest, os.Rename(tmp, dest)
}

// Freshclam usa o freshclam oficial (se instalado) para baixar main/daily/bytecode.cvd em <home>/sigs/clamav.
// É o jeito suportado pelo ClamAV: a CDN deles recusa downloads feitos por outros programas.
func Freshclam(ctx context.Context, logf func(string)) error {
	bin, err := exec.LookPath("freshclam")
	if err != nil {
		return errors.New("freshclam não encontrado. Instale: macOS 'brew install clamav' · Debian/Ubuntu 'apt install clamav-freshclam' · RHEL 'dnf install clamav-update'")
	}
	dir := Dir("sigs", "clamav")
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	cfg := filepath.Join(Dir(), "freshclam.conf")
	conf := "DatabaseDirectory " + dir + "\nDatabaseMirror database.clamav.net\nChecks 1\nNotifyClamd no\n"
	if u, err := user.Current(); err == nil && runtime.GOOS != "windows" && os.Geteuid() == 0 {
		conf += "DatabaseOwner " + u.Username + "\n"
	}
	if err := os.WriteFile(cfg, []byte(conf), 0o600); err != nil {
		return err
	}
	cmd := proc.CommandContext(ctx, bin, "--config-file="+cfg, "--datadir="+dir)
	out, err := cmd.CombinedOutput()
	if logf != nil {
		for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
			if l != "" {
				logf(l)
			}
		}
	}
	if err != nil {
		return fmt.Errorf("freshclam falhou: %w", err)
	}
	return nil
}
