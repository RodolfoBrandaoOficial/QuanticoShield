// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package core

import (
	"archive/zip"
	"bytes"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"testing"
)

func TestVersionNewer(t *testing.T) {
	for _, c := range []struct {
		a, b string
		w    bool
	}{{"1.1.0", "1.0.2", true}, {"v1.0.10", "1.0.9", true}, {"1.0.2", "1.0.2", false}, {"1.0.1", "1.0.2", false}, {"2.0.0", "1.9.9", true}, {"1.1", "1.0.9", true}} {
		if VersionNewer(c.a, c.b) != c.w {
			t.Errorf("%s vs %s", c.a, c.b)
		}
	}
}

func TestSignatureAndHosts(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	msg := []byte("abc  qbshield-1.1.0-linux-amd64.tar.gz\n")
	sig := base64.StdEncoding.EncodeToString(ed25519.Sign(priv, msg))
	pk := base64.StdEncoding.EncodeToString(pub)
	if err := verifySig(pk, msg, sig); err != nil {
		t.Fatal(err)
	}
	if verifySig(pk, append(msg, 'x'), sig) == nil {
		t.Fatal("assinatura aceita para conteúdo adulterado")
	}
	if !okHost("api.github.com") || !okHost("objects.githubusercontent.com") || okHost("evil.com") || okHost("github.com.evil.com") {
		t.Fatal("lista de hosts")
	}
	if sumFor([]byte("AA11  file.zip\nBB22 *x.tar.gz\n"), "x.tar.gz") != "bb22" {
		t.Fatal("sumFor")
	}
}

func TestExtractBinaryByName(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, n := range []string{"x/QuanticoShield.exe", "x/qbshield.exe"} {
		w, _ := zw.Create(n)
		_, _ = w.Write([]byte("conteudo de " + n))
	}
	_ = zw.Close()
	b, err := extractBinary(buf.Bytes(), "p.zip", "QuanticoShield.exe")
	if err != nil || string(b) != "conteudo de x/QuanticoShield.exe" {
		t.Fatalf("extração pelo nome: %q %v", b, err)
	}
	if _, err := extractBinary(buf.Bytes(), "p.zip", "outro.exe"); err == nil {
		t.Fatal("nome inexistente deveria falhar")
	}
}

func TestRepoMigration(t *testing.T) {
	c := DefaultConfig()
	if c.UpdateRepo != "RodolfoBrandaoOficial/QuanticoShield" || !c.AutoUpdateApp {
		t.Fatalf("padrões: %+v", c)
	}
	for _, old := range []string{"RodolfoBrandaOficial/qbshield", "RodolfoBrandaoOficial/qbshield"} {
		c.UpdateRepo = old
		_ = c.Validate()
		if c.UpdateRepo != "RodolfoBrandaoOficial/QuanticoShield" {
			t.Fatalf("repositório antigo %s não migrou: %s", old, c.UpdateRepo)
		}
	}
}
