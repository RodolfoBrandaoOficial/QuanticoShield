// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package client_test

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"quanticobit.com/qbshield/internal/daemon"
	"quanticobit.com/qbshield/internal/web"
	"quanticobit.com/qbshield/pkg/client"
)

func TestSDKAgainstRealServer(t *testing.T) {
	t.Setenv("QBSHIELD_HOME", t.TempDir())
	a, err := daemon.New()
	if err != nil {
		t.Fatal(err)
	}
	defer a.Shutdown()
	tok := "0123456789abcdef0123456789abcdef0123456789abcdef0123456789abcdef"
	s := &web.Server{App: a, Token: tok}
	ts := httptest.NewTLSServer(s.RemoteHandler([]string{"127.0.0.0/8"}))
	defer ts.Close()
	sum := sha256.Sum256(ts.Certificate().Raw)
	fp := hex.EncodeToString(sum[:])
	ctx := context.Background()

	// certificado errado → recusa
	bad, _ := client.New(ts.URL, tok, client.WithFingerprint("00"+fp[2:]))
	if _, err := bad.Status(ctx); err == nil {
		t.Fatal("aceitou certificado com impressão digital errada")
	}
	// token errado → 401
	wt, _ := client.New(ts.URL, "x"+tok[1:], client.WithFingerprint(fp))
	if _, err := wt.Status(ctx); err == nil {
		t.Fatal("aceitou token errado")
	} else if e, ok := err.(*client.Error); !ok || e.Status != 401 {
		t.Fatalf("esperava 401: %v", err)
	}
	c, err := client.New(ts.URL, tok, client.WithFingerprint(fp))
	if err != nil {
		t.Fatal(err)
	}
	if v, err := c.Version(ctx); err != nil || v == "" {
		t.Fatalf("version: %v %q", v, err)
	}
	st, err := c.Status(ctx)
	if err != nil || st.DB.YaraRules < 20 {
		t.Fatalf("status: %v %+v", err, st)
	}
	dir := t.TempDir()
	_ = os.WriteFile(filepath.Join(dir, "shell.php"), []byte(`<?php @eval(base64_decode($_POST["x"])); ?>`), 0o600)
	id, err := c.StartScan(ctx, "custom", []string{dir})
	if err != nil {
		t.Fatal(err)
	}
	cx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	snap, err := c.WaitScan(cx, id, 100*time.Millisecond)
	if err != nil || len(snap.Threats) == 0 || snap.Threats[0].Severity != "malware" {
		t.Fatalf("scan: %v %+v", err, snap)
	}
	if n, err := c.QuarantineThreat(ctx, 0, true); err != nil || n == 0 {
		t.Fatalf("quarentena: %v %d", err, n)
	}
	q, _ := c.Quarantine(ctx)
	if len(q) == 0 {
		t.Fatal("quarentena vazia")
	}
	if err := c.DeleteQuarantine(ctx, q[0].ID); err != nil {
		t.Fatal(err)
	}
	if _, err := c.Audit(ctx); err != nil {
		t.Fatal(err)
	}
	if err := c.SaveSettings(ctx, map[string]any{"allow_ips": []string{"203.0.113.5"}}); err != nil {
		t.Fatal(err)
	}
}
