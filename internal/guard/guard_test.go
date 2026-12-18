// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
package guard

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func hasAlert(a []Alert, level, sub string) bool {
	for _, x := range a {
		if x.Level == level && strings.Contains(x.Text, sub) {
			return true
		}
	}
	return false
}

func TestFilesBaselineAndChange(t *testing.T) {
	g := New(nil, nil)
	d := t.TempDir()
	keys := filepath.Join(d, "authorized_keys")
	os.WriteFile(keys, []byte("ssh-ed25519 AAA minha-chave\n"), 0o600)
	if a := g.diffFiles([]string{keys}, true); len(a) != 0 {
		t.Fatalf("a linha de base não deve alertar: %v", a)
	}
	if a := g.diffFiles([]string{keys}, false); len(a) != 0 {
		t.Fatalf("sem mudança não alerta: %v", a)
	}
	time.Sleep(10 * time.Millisecond)
	os.WriteFile(keys, []byte("ssh-ed25519 AAA minha-chave\nssh-rsa BBB invasor\n"), 0o600)
	if a := g.diffFiles([]string{keys}, false); !hasAlert(a, "crit", "ALTERADO") {
		t.Fatalf("chave SSH nova deve gerar CRIT: %v", a)
	}
	os.Remove(keys)
	if a := g.diffFiles([]string{keys}, false); !hasAlert(a, "info", "removido") {
		t.Fatalf("remoção deve ser informada: %v", a)
	}
}

func TestUsers(t *testing.T) {
	g := New(nil, nil)
	base := parsePasswd(strings.NewReader("root:x:0:0:root:/root:/bin/bash\ndaemon:x:1:1::/:/usr/sbin/nologin\n"))
	if a := g.diffUsers(base, true); len(a) != 0 {
		t.Fatalf("baseline: %v", a)
	}
	cur := parsePasswd(strings.NewReader("root:x:0:0::/root:/bin/bash\ndaemon:x:1:1::/:/x\nbackup2:x:0:0::/:/bin/sh\nnovo:x:1001:1001::/home/novo:/bin/bash\n"))
	a := g.diffUsers(cur, false)
	if !hasAlert(a, "crit", "UID 0") || !hasAlert(a, "crit", "novo usuário criado: novo") {
		t.Fatalf("esperava UID 0 e novo usuário: %v", a)
	}
}

func TestSSHBruteForce(t *testing.T) {
	g := New(nil, nil)
	var lines []string
	for i := 0; i < 9; i++ {
		lines = append(lines, "Dec 13 10:00:0"+string(rune('0'+i))+" srv sshd[1]: Failed password for invalid user admin from 203.0.113.9 port 4000 ssh2")
	}
	lines = append(lines, "Dec 13 10:01:00 srv sshd[2]: Accepted publickey for root from 198.51.100.7 port 5000 ssh2")
	a := g.ssh(lines, false, time.Now())
	if !hasAlert(a, "crit", "força bruta SSH: 9 tentativas falhas de 203.0.113.9") {
		t.Fatalf("força bruta: %v", a)
	}
	if !hasAlert(a, "warn", "login SSH aceito: usuário root de 198.51.100.7") {
		t.Fatalf("login root deve ser WARN: %v", a)
	}
	if a := g.ssh(lines[:3], true, time.Now()); hasAlert(a, "warn", "login SSH") {
		t.Fatalf("na linha de base não avisa de logins")
	}
}

func TestAppleListener(t *testing.T) {
	if appleListener("nginx") {
		t.Error("nginx não é serviço da Apple")
	}
	if appleListener("rapportd") && runtime.GOOS != "darwin" {
		t.Error("allowlist só vale no macOS")
	}
}
