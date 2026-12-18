// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

// Package tools reúne as ferramentas de manutenção do computador (limpeza, lupa de espaço,
// desinstalador, privacidade, triturador…). Regras de segurança:
//   - nada é apagado fora de pastas conhecidas (caches/temporários) ou de arquivos escolhidos pelo usuário;
//   - arquivos pessoais vão para a LIXEIRA (recuperável), nunca são apagados direto;
//   - links simbólicos nunca são seguidos;
//   - o cliente da API só envia índices/IDs de uma análise anterior, nunca caminhos para apagar.
package tools

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"quanticobit.com/qbshield/internal/proc"
	"runtime"
	"strings"
	"time"

	"quanticobit.com/qbshield/internal/core"
)

// UserHome devolve a pasta do usuário real (mesmo sob sudo).
func UserHome() string {
	if os.Geteuid() == 0 && runtime.GOOS != "windows" {
		if n := os.Getenv("SUDO_USER"); n != "" && n != "root" {
			if u, err := user.Lookup(n); err == nil && u.HomeDir != "" {
				return u.HomeDir
			}
		}
	}
	if h, err := os.UserHomeDir(); err == nil {
		return h
	}
	return "/"
}

var protectedAbs = []string{"/", "/bin", "/sbin", "/usr", "/etc", "/lib", "/lib32", "/lib64", "/boot", "/dev", "/proc", "/sys", "/run", "/var", "/opt", "/srv",
	"/System", "/Library", "/Applications", "/Users", "/home", "/private", "/Volumes", "/root", "/mnt", "/media", "/tmp"}

func lowerIf(p string) string {
	if runtime.GOOS == "windows" || runtime.GOOS == "darwin" {
		return strings.ToLower(p)
	}
	return p
}

// UserDeletable decide se um caminho escolhido pelo usuário pode ser movido para a lixeira/triturado.
func UserDeletable(p string) error {
	if p == "" || !filepath.IsAbs(p) {
		return errors.New("caminho precisa ser absoluto")
	}
	p = filepath.Clean(p)
	if _, err := os.Lstat(p); err != nil {
		return err
	}
	lp := lowerIf(p)
	home := lowerIf(UserHome())
	if lp == home {
		return errors.New("recusado: pasta pessoal inteira")
	}
	for _, pr := range protectedAbs {
		if lp == lowerIf(pr) {
			return errors.New("recusado: pasta do sistema")
		}
	}
	if runtime.GOOS == "windows" {
		if vol := filepath.VolumeName(p); lp == lowerIf(vol)+`\` || lp == lowerIf(vol) {
			return errors.New("recusado: raiz do disco")
		}
		for _, w := range []string{os.Getenv("SystemRoot"), os.Getenv("ProgramFiles"), os.Getenv("ProgramFiles(x86)"), os.Getenv("ProgramData")} {
			if w != "" && (lp == lowerIf(w) || strings.HasPrefix(lp, lowerIf(w)+`\`)) {
				return errors.New("recusado: pasta do sistema")
			}
		}
	} else {
		for _, pr := range []string{"/bin", "/sbin", "/usr", "/etc", "/lib", "/lib64", "/boot", "/dev", "/proc", "/sys", "/System", "/private/etc", "/var/lib"} {
			if lp == lowerIf(pr) || strings.HasPrefix(lp, lowerIf(pr)+"/") {
				return errors.New("recusado: pasta do sistema")
			}
		}
	}
	for _, sec := range []string{".ssh", ".gnupg", "Library/Keychains", ".aws", ".kube", ".config/qbshield", "Library/Application Support/qbshield"} {
		b := lowerIf(filepath.Join(UserHome(), sec))
		if lp == b || strings.HasPrefix(lp, b+string(filepath.Separator)) {
			return errors.New("recusado: pasta de credenciais")
		}
	}
	if h := lowerIf(core.Home()); lp == h || strings.HasPrefix(lp, h+string(filepath.Separator)) {
		return errors.New("recusado: dados do QuanticoShield")
	}
	return nil
}

// Trash move para a lixeira do sistema (mac/linux) ou para <home do QuanticoShield>/lixeira (windows).
func Trash(p string) (string, error) {
	if err := UserDeletable(p); err != nil {
		return "", err
	}
	base := filepath.Base(p)
	stamp := time.Now().Format("20060102-150405")
	var dir, infoDir string
	switch runtime.GOOS {
	case "darwin":
		dir = filepath.Join(UserHome(), ".Trash")
	case "windows":
		dir = core.Dir("lixeira")
	default:
		dir = filepath.Join(UserHome(), ".local", "share", "Trash", "files")
		infoDir = filepath.Join(UserHome(), ".local", "share", "Trash", "info")
	}
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return "", err
	}
	dst := filepath.Join(dir, base)
	if _, err := os.Lstat(dst); err == nil {
		dst = filepath.Join(dir, stamp+"_"+base)
	}
	if err := os.Rename(p, dst); err != nil {
		if runtime.GOOS == "windows" {
			return "", err
		}
		if out, e2 := proc.Command("mv", "--", p, dst).CombinedOutput(); e2 != nil {
			return "", fmt.Errorf("%v: %s", e2, strings.TrimSpace(string(out)))
		}
	}
	if infoDir != "" {
		_ = os.MkdirAll(infoDir, 0o700)
		_ = os.WriteFile(filepath.Join(infoDir, filepath.Base(dst)+".trashinfo"), []byte("[Trash Info]\nPath="+p+"\nDeletionDate="+time.Now().Format("2006-01-02T15:04:05")+"\n"), 0o600)
	}
	return dst, nil
}

// DirSize soma o tamanho dos arquivos regulares (sem seguir links).
func DirSize(ctx context.Context, root string) (size, files int64) {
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
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		if d.Type().IsRegular() {
			if info, err := d.Info(); err == nil {
				size += info.Size()
				files++
			}
		}
		return nil
	})
	return
}

func run(timeout time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	out, err := proc.CommandContext(ctx, name, args...).CombinedOutput()
	return string(out), err
}

func has(bin string) bool { _, err := exec.LookPath(bin); return err == nil }

func isRoot() bool { return runtime.GOOS != "windows" && os.Geteuid() == 0 }

func trunc(s string, n int) string {
	if len(s) > n {
		return s[:n]
	}
	return s
}
