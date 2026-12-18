// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package core

import (
	"archive/tar"
	"archive/zip"
	"bytes"
	"compress/gzip"
	"context"
	"crypto/ed25519"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// Atualização do próprio programa. Segurança:
//   - só HTTPS e só hosts do GitHub (api.github.com, github.com, *.githubusercontent.com);
//   - o binário só é instalado se o SHA-256 do pacote bater com o SHA256SUMS do mesmo release;
//   - se update_pubkey (Ed25519) estiver configurada, SHA256SUMS.sig precisa ser válida;
//   - só instala versão MAIOR que a atual (sem downgrade); limite de tamanho; troca atômica do arquivo.

type AppRelease struct {
	Version string `json:"version"`
	Asset   string `json:"asset"`
	URL     string `json:"url"`
	Newer   bool   `json:"newer"`
}

func okHost(h string) bool {
	return h == "api.github.com" || h == "github.com" || strings.HasSuffix(h, ".githubusercontent.com")
}

func ghClient() *http.Client {
	return &http.Client{Timeout: 5 * time.Minute, CheckRedirect: func(req *http.Request, via []*http.Request) error {
		if req.URL.Scheme != "https" || !okHost(req.URL.Hostname()) || len(via) > 5 {
			return errors.New("redirecionamento não permitido")
		}
		return nil
	}}
}

func relGet(ctx context.Context, u string, max int64) ([]byte, error) {
	pu, err := url.Parse(u)
	if err != nil || pu.Scheme != "https" || !okHost(pu.Hostname()) {
		return nil, errors.New("URL não permitida: " + u)
	}
	req, _ := http.NewRequestWithContext(ctx, "GET", u, nil)
	req.Header.Set("User-Agent", "QBShield/"+Version)
	req.Header.Set("Accept", "application/vnd.github+json")
	resp, err := ghClient().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return nil, fmt.Errorf("HTTP %d em %s", resp.StatusCode, pu.Host)
	}
	b, err := io.ReadAll(io.LimitReader(resp.Body, max+1))
	if err != nil {
		return nil, err
	}
	if int64(len(b)) > max {
		return nil, errors.New("arquivo grande demais")
	}
	return b, nil
}

func verParts(v string) []int {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	var out []int
	for _, p := range strings.SplitN(v, "-", 2)[0:1] {
		for _, n := range strings.Split(p, ".") {
			i, _ := strconv.Atoi(n)
			out = append(out, i)
		}
	}
	return out
}

// VersionNewer informa se a é estritamente maior que b.
func VersionNewer(a, b string) bool {
	x, y := verParts(a), verParts(b)
	for i := 0; i < 3; i++ {
		var p, q int
		if i < len(x) {
			p = x[i]
		}
		if i < len(y) {
			q = y[i]
		}
		if p != q {
			return p > q
		}
	}
	return false
}

func assetFor(version string) string {
	ext := ".tar.gz"
	if runtime.GOOS == "windows" {
		ext = ".zip"
	}
	return fmt.Sprintf("qbshield-%s-%s-%s%s", version, runtime.GOOS, runtime.GOARCH, ext)
}

// CheckAppUpdate consulta o último release do repositório configurado.
func CheckAppUpdate(ctx context.Context, cfg *Config) (*AppRelease, []byte, error) {
	b, err := relGet(ctx, "https://api.github.com/repos/"+cfg.UpdateRepo+"/releases/latest", 4<<20)
	if err != nil {
		return nil, nil, err
	}
	var rel struct {
		Tag    string `json:"tag_name"`
		Assets []struct {
			Name string `json:"name"`
			URL  string `json:"browser_download_url"`
		} `json:"assets"`
	}
	if err := json.Unmarshal(b, &rel); err != nil {
		return nil, nil, err
	}
	ver := strings.TrimPrefix(rel.Tag, "v")
	r := &AppRelease{Version: ver, Newer: VersionNewer(ver, Version)}
	want := assetFor(ver)
	var sums, sig string
	for _, a := range rel.Assets {
		switch a.Name {
		case want:
			r.Asset, r.URL = a.Name, a.URL
		case "SHA256SUMS":
			sums = a.URL
		case "SHA256SUMS.sig":
			sig = a.URL
		}
	}
	if r.URL == "" {
		return r, nil, fmt.Errorf("release %s não tem o pacote %s", rel.Tag, want)
	}
	if sums == "" {
		return r, nil, errors.New("release sem SHA256SUMS; recusado")
	}
	sb, err := relGet(ctx, sums, 1<<20)
	if err != nil {
		return r, nil, err
	}
	if cfg.UpdatePubKey != "" {
		if sig == "" {
			return r, nil, errors.New("release sem SHA256SUMS.sig, mas update_pubkey exige assinatura")
		}
		sg, err := relGet(ctx, sig, 4096)
		if err != nil {
			return r, nil, err
		}
		if err := verifySig(cfg.UpdatePubKey, sb, strings.TrimSpace(string(sg))); err != nil {
			return r, nil, err
		}
	}
	return r, sb, nil
}

func verifySig(pubB64 string, msg []byte, sigB64 string) error {
	pk, err := base64.StdEncoding.DecodeString(strings.TrimSpace(pubB64))
	if err != nil || len(pk) != ed25519.PublicKeySize {
		return errors.New("update_pubkey inválida")
	}
	sg, err := base64.StdEncoding.DecodeString(sigB64)
	if err != nil || !ed25519.Verify(ed25519.PublicKey(pk), msg, sg) {
		return errors.New("assinatura do SHA256SUMS INVÁLIDA — atualização recusada")
	}
	return nil
}

func sumFor(sums []byte, name string) string {
	for _, l := range strings.Split(string(sums), "\n") {
		f := strings.Fields(l)
		if len(f) == 2 && strings.TrimPrefix(f[1], "*") == name {
			return strings.ToLower(f[0])
		}
	}
	return ""
}

// ApplyAppUpdate baixa, confere e troca o executável atual. Devolve a versão instalada.
func ApplyAppUpdate(ctx context.Context, cfg *Config) (string, error) {
	r, sums, err := CheckAppUpdate(ctx, cfg)
	if err != nil {
		return "", err
	}
	if !r.Newer {
		return "", nil
	}
	pkg, err := relGet(ctx, r.URL, 200<<20)
	if err != nil {
		return "", err
	}
	h := sha256.Sum256(pkg)
	if want := sumFor(sums, r.Asset); want == "" || hex.EncodeToString(h[:]) != want {
		return "", errors.New("SHA-256 do pacote não confere com o SHA256SUMS — atualização recusada")
	}
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	exe, _ = filepath.EvalSymlinks(exe)
	exe = strings.TrimSuffix(strings.TrimSuffix(exe, ".old"), ".new") // no Windows, após uma troca o caminho pode vir com .old
	// macOS: dentro de um .app assinado, trocar o executável invalida a assinatura e o sistema o encerra.
	if runtime.GOOS == "darwin" && strings.Contains(exe, ".app/Contents/") {
		return "", errors.New("versão " + r.Version + " disponível: baixe o novo .dmg no GitHub (o app assinado do macOS não se atualiza sozinho)")
	}
	names := selfNames(exe)
	bin, err := extractBinary(pkg, r.Asset, names[0])
	if err != nil {
		return "", err
	}
	if err := replaceExe(exe, bin); err != nil {
		return "", err
	}
	// Windows: o .zip traz QuanticoShield.exe (janela, sem console) e qbshield.exe (linha de comando);
	// mantém os dois na mesma versão, cada um recebendo o seu próprio arquivo.
	for _, other := range names[1:] {
		op := filepath.Join(filepath.Dir(exe), other)
		if _, err := os.Stat(op); err != nil || strings.EqualFold(op, exe) {
			continue
		}
		if ob, err := extractBinary(pkg, r.Asset, other); err == nil {
			_ = replaceExe(op, ob)
		}
	}
	return r.Version, nil
}

// selfNames: qual arquivo do pacote corresponde ao executável em uso (primeiro) e quais irmãos atualizar.
func selfNames(exe string) []string {
	if runtime.GOOS != "windows" {
		return []string{"qbshield"}
	}
	if strings.EqualFold(filepath.Base(exe), "QuanticoShield.exe") {
		return []string{"QuanticoShield.exe", "qbshield.exe"}
	}
	return []string{"qbshield.exe", "QuanticoShield.exe"}
}

func extractBinary(pkg []byte, asset, name string) ([]byte, error) {
	const maxBin = 120 << 20
	if strings.HasSuffix(asset, ".zip") {
		zr, err := zip.NewReader(bytes.NewReader(pkg), int64(len(pkg)))
		if err != nil {
			return nil, err
		}
		for _, f := range zr.File {
			if filepath.Base(f.Name) == name && !f.FileInfo().IsDir() && f.UncompressedSize64 < maxBin {
				rc, err := f.Open()
				if err != nil {
					return nil, err
				}
				defer rc.Close()
				return io.ReadAll(io.LimitReader(rc, maxBin))
			}
		}
		return nil, errors.New("binário não encontrado no pacote")
	}
	gz, err := gzip.NewReader(bytes.NewReader(pkg))
	if err != nil {
		return nil, err
	}
	tr := tar.NewReader(gz)
	for {
		h, err := tr.Next()
		if err != nil {
			return nil, errors.New("binário não encontrado no pacote")
		}
		if h.Typeflag == tar.TypeReg && filepath.Base(h.Name) == name && h.Size < maxBin {
			return io.ReadAll(io.LimitReader(tr, maxBin))
		}
	}
}

// replaceExe troca o executável de forma atômica (no Windows move o atual para .old, pois não dá para sobrescrevê-lo em uso).
func replaceExe(exe string, bin []byte) error {
	if len(bin) < 1<<20 {
		return errors.New("binário suspeito (pequeno demais)")
	}
	tmp := exe + ".new"
	if err := os.WriteFile(tmp, bin, 0o755); err != nil {
		return err
	}
	if runtime.GOOS == "windows" {
		old := exe + ".old"
		_ = os.Remove(old)
		if err := os.Rename(exe, old); err != nil {
			_ = os.Remove(tmp)
			return err
		}
		if err := os.Rename(tmp, exe); err != nil {
			_ = os.Rename(old, exe)
			return err
		}
		return nil
	}
	return os.Rename(tmp, exe)
}
