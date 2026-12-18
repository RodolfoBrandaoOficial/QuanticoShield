// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
package web

import (
	"os"
	"path/filepath"
	"testing"

	"quanticobit.com/qbshield/internal/core"
)

func TestBuildGroups(t *testing.T) {
	root := t.TempDir()
	site := filepath.Join(root, "a", "b", "site")
	other := filepath.Join(root, "a", "b", "outra")
	os.MkdirAll(site, 0o755)
	os.MkdirAll(other, 0o755)
	var th []core.Detection
	for _, n := range []string{"1.php", "2.php", "3.php", "4.php"} {
		os.WriteFile(filepath.Join(site, n), []byte("x"), 0o644)
		th = append(th, core.Detection{File: filepath.Join(site, n), Engine: "yara", Severity: core.SevMalware, Size: 1})
	}
	for i := 0; i < 3; i++ { // exatamente 3 NÃO agrupa ("mais de 3")
		f := filepath.Join(other, string(rune('a'+i))+".php")
		os.WriteFile(f, []byte("x"), 0o644)
		th = append(th, core.Detection{File: f, Engine: "yara", Severity: core.SevMalware})
	}
	for i := 0; i < 30; i++ { // 30 arquivos limpos na pasta do site
		os.WriteFile(filepath.Join(site, "ok"+string(rune('a'+i%26))+string(rune('a'+i/26))+".txt"), []byte("x"), 0o644)
	}
	g, sg := buildGroups(th, true)
	if len(g) != 1 || g[0].Count != 4 || g[0].Dir != site {
		t.Fatalf("grupos: %+v", g)
	}
	if len(sg) != 3 {
		t.Fatalf("singles: %v", sg)
	}
	if g[0].Clean != 30 || g[0].Risk != "high" {
		t.Fatalf("clean/risk: %+v", g[0])
	}
}

func TestTrashableRefusesBroad(t *testing.T) {
	for _, p := range []string{"/", "/tmp", "/var/www", "/usr/lib/x", "/etc/nginx"} {
		if trashable(p) == nil {
			t.Errorf("deveria recusar %s", p)
		}
	}
}
