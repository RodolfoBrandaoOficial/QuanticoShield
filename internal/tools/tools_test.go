// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package tools

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func fakeHome(t *testing.T) string {
	h := t.TempDir()
	t.Setenv("HOME", h)
	t.Setenv("QBSHIELD_HOME", filepath.Join(h, ".qbhome"))
	t.Setenv("SUDO_USER", "")
	return h
}

func wr(t *testing.T, p string, n int) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(p, make([]byte, n), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestUserDeletable(t *testing.T) {
	h := fakeHome(t)
	wr(t, filepath.Join(h, ".ssh", "id_rsa"), 10)
	wr(t, filepath.Join(h, "Documents", "a.txt"), 10)
	for _, bad := range []string{h, "/", "/usr/bin/ls", "/etc/passwd", filepath.Join(h, ".ssh"), filepath.Join(h, ".ssh", "id_rsa"), "relativo/x", ""} {
		if UserDeletable(bad) == nil {
			t.Errorf("deveria recusar %q", bad)
		}
	}
	if err := UserDeletable(filepath.Join(h, "Documents", "a.txt")); err != nil {
		t.Errorf("deveria aceitar: %v", err)
	}
}

func TestTrashAndShred(t *testing.T) {
	h := fakeHome(t)
	f := filepath.Join(h, "Documents", "big.bin")
	wr(t, f, 1000)
	dst, err := Trash(f)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(f); err == nil {
		t.Fatal("original deveria ter saído")
	}
	if _, err := os.Stat(dst); err != nil {
		t.Fatal("não está na lixeira")
	}
	g := filepath.Join(h, "Documents", "secret.txt")
	wr(t, g, 3<<20)
	if err := Shred(g, 2); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(g); err == nil {
		t.Fatal("ainda existe")
	}
	if Shred(filepath.Join(h, "Documents"), 1) == nil {
		t.Fatal("não deve triturar pastas")
	}
	// link simbólico não é triturado
	real := filepath.Join(h, "Documents", "real.txt")
	wr(t, real, 10)
	ln := filepath.Join(h, "Documents", "ln")
	_ = os.Symlink(real, ln)
	if Shred(ln, 1) == nil {
		t.Fatal("não deve triturar link")
	}
	if _, err := os.Stat(real); err != nil {
		t.Fatal("alvo do link foi afetado")
	}
}

func TestJunkClean(t *testing.T) {
	h := fakeHome(t)
	wr(t, filepath.Join(h, ".cache", "app", "x.bin"), 5000)
	wr(t, filepath.Join(h, ".cache", "y.bin"), 3000)
	outside := filepath.Join(h, "Documents", "importante.txt")
	wr(t, outside, 100)
	_ = os.Symlink(outside, filepath.Join(h, ".cache", "link"))
	var cache *Category
	for _, c := range Analyze(context.Background()) {
		if c.ID == "cache_usuario" {
			cache = c
		}
	}
	if cache == nil || cache.Size < 8000 {
		t.Fatalf("análise: %+v", cache)
	}
	res := Clean(context.Background(), []string{"cache_usuario", "nao_existe"})
	if len(res) != 1 || res[0].Freed < 8000 {
		t.Fatalf("clean: %+v", res)
	}
	if _, err := os.Stat(outside); err != nil {
		t.Fatal("arquivo fora do cache foi apagado via link!")
	}
	if _, err := os.Stat(filepath.Join(h, ".cache", "y.bin")); err == nil {
		t.Fatal("y.bin deveria ter sido removido")
	}
}

func TestSpaceAndLarge(t *testing.T) {
	h := fakeHome(t)
	wr(t, filepath.Join(h, "A", "f1"), 4<<20)
	wr(t, filepath.Join(h, "B", "f2"), 1<<10)
	items, err := SpaceLens(context.Background(), h)
	if err != nil || len(items) < 2 || items[0].Name != "A" || items[0].Size < 4<<20 {
		t.Fatalf("lupa: %+v %v", items, err)
	}
	if _, err := SpaceLens(context.Background(), "relativo"); err == nil {
		t.Fatal("caminho relativo aceito")
	}
	old := time.Now().AddDate(0, 0, -200)
	_ = os.Chtimes(filepath.Join(h, "A", "f1"), old, old)
	l := FindLarge(context.Background(), nil, 1, 90, 10)
	if len(l) != 1 || !strings.HasSuffix(l[0].Path, "f1") || l[0].AgeD < 190 {
		t.Fatalf("large: %+v", l)
	}
	if len(FindLarge(context.Background(), nil, 1, 400, 10)) != 0 {
		t.Fatal("filtro de idade falhou")
	}
}

func TestStartupToggle(t *testing.T) {
	h := fakeHome(t)
	p := filepath.Join(h, ".config", "autostart", "foo.desktop")
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(p, []byte("[Desktop Entry]\nExec=/usr/bin/foo --x\n"), 0o644)
	l := ListStartup()
	var found bool
	for _, it := range l {
		if it.Path == p {
			found = true
			if it.Cmd != "/usr/bin/foo --x" || !it.Toggle {
				t.Fatalf("item: %+v", it)
			}
		}
	}
	if !found {
		t.Fatal("não listou")
	}
	if SetStartup("/etc/passwd", true) == nil {
		t.Fatal("aceitou caminho fora da lista")
	}
	if err := SetStartup(p, true); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(p + ".qbdisabled"); err != nil {
		t.Fatal("não renomeou")
	}
	if err := SetStartup(p+".qbdisabled", false); err != nil {
		t.Fatal(err)
	}
}

func TestExtensionsAndMaint(t *testing.T) {
	h := fakeHome(t)
	m := filepath.Join(h, ".config", "google-chrome", "Default", "Extensions", "abcdef", "1.0_0", "manifest.json")
	if err := os.MkdirAll(filepath.Dir(m), 0o755); err != nil {
		t.Fatal(err)
	}
	_ = os.WriteFile(m, []byte(`{"name":"Evil","version":"1.0","permissions":["cookies","webRequest","tabs"],"host_permissions":["<all_urls>"]}`), 0o644)
	ex := ListExtensions()
	if len(ex) != 1 || !ex[0].Risky || ex[0].Name != "Evil" {
		t.Fatalf("ext: %+v", ex)
	}
	if _, err := RunMaint("rm -rf /"); err == nil {
		t.Fatal("tarefa arbitrária aceita")
	}
}

func TestUninstallRefusals(t *testing.T) {
	fakeHome(t)
	if _, err := Uninstall(App{Name: "x", Remove: false}, nil); err == nil {
		t.Fatal("app protegido removido")
	}
	if !rePkg.MatchString("firefox") || rePkg.MatchString("a;rm -rf /") || rePkg.MatchString("-y") {
		t.Fatal("regex de pacote frouxa")
	}
}
