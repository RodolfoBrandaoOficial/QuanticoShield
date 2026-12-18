// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
package proc

import (
	"io/fs"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestCommandRuns(t *testing.T) {
	name, arg := "echo", "oi"
	if runtime.GOOS == "windows" {
		name, arg = "cmd", "/c echo oi"
	}
	out, err := Command(name, arg).Output()
	if err != nil || !strings.Contains(string(out), "oi") {
		t.Fatalf("Command falhou: %v %q", err, out)
	}
}

// Regressão: no Windows, exec.Command direto abre uma janela preta a cada chamada.
// Todo subprocesso deve nascer por proc.Command / proc.CommandContext.
func TestNoRawExecCommand(t *testing.T) {
	root := filepath.Join("..", "..")
	err := filepath.WalkDir(root, func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(p, ".go") || strings.HasSuffix(p, "_test.go") {
			return nil
		}
		if strings.Contains(filepath.ToSlash(p), "internal/proc/") || strings.Contains(filepath.ToSlash(p), "/dist/") {
			return nil
		}
		b, _ := os.ReadFile(p)
		if strings.Contains(string(b), "exec.Command(") || strings.Contains(string(b), "exec.CommandContext(") {
			t.Errorf("%s usa exec.Command direto; use proc.Command (evita janelas piscando no Windows)", p)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
