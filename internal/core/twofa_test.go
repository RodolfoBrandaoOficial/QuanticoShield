// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package core

import (
	"testing"
	"time"
)

func TestTwoFA(t *testing.T) {
	t.Setenv("QBSHIELD_HOME", t.TempDir())
	// vetor do RFC 6238 (SHA1, segredo "12345678901234567890", T=59 -> 94287082; 6 dígitos = 287082)
	if got := TOTPAt(b32.EncodeToString([]byte("12345678901234567890")), time.Unix(59, 0)); got != "287082" {
		t.Fatalf("RFC6238: %s", got)
	}
	if TwoFAEnabled() {
		t.Fatal("não devia estar ativo")
	}
	sec, err := TwoFABegin()
	if err != nil {
		t.Fatal(err)
	}
	if _, err := TwoFAConfirm("000000"); err == nil {
		t.Fatal("código errado aceito")
	}
	rec, err := TwoFAConfirm(TOTPAt(sec, time.Now()))
	if err != nil || len(rec) != 8 {
		t.Fatalf("confirm: %v %v", rec, err)
	}
	if !TwoFAEnabled() {
		t.Fatal("devia estar ativo")
	}
	// replay: o mesmo código não vale duas vezes
	if TwoFAVerify(TOTPAt(sec, time.Now())) {
		t.Fatal("replay aceito")
	}
	if TwoFAVerify("123456") {
		t.Fatal("código errado aceito")
	}
	// código de recuperação vale uma vez
	if !TwoFAVerify(rec[0]) || TwoFAVerify(rec[0]) {
		t.Fatal("recuperação deveria valer uma única vez")
	}
	if err := TwoFAReset(); err != nil || TwoFAEnabled() {
		t.Fatal("reset falhou")
	}
}
