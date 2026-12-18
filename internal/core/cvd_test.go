// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package core

import (
	"archive/tar"
	"bytes"
	"compress/gzip"
	"crypto/md5"
	"encoding/hex"
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func makeCVD(t *testing.T, files map[string]string, badMD5 bool) []byte {
	var tb bytes.Buffer
	gz := gzip.NewWriter(&tb)
	tw := tar.NewWriter(gz)
	for n, c := range files {
		_ = tw.WriteHeader(&tar.Header{Name: n, Mode: 0o644, Size: int64(len(c))})
		_, _ = tw.Write([]byte(c))
	}
	tw.Close()
	gz.Close()
	sum := md5.Sum(tb.Bytes())
	m := hex.EncodeToString(sum[:])
	if badMD5 {
		m = "00000000000000000000000000000000"
	}
	hdr := fmt.Sprintf("ClamAV-VDB:01 Jan 2026 00-00 +0000:9999:%d:90:%s:dsig:qb:1", len(files), m)
	b := []byte(hdr)
	for len(b) < 512 {
		b = append(b, ' ')
	}
	return append(b, tb.Bytes()...)
}

func TestCVDImportAndDetect(t *testing.T) {
	t.Setenv("QBSHIELD_HOME", t.TempDir())
	payload := []byte("conteudo-malicioso-de-teste-qb-cvd-0001")
	sum := md5.Sum(payload)
	hdb := fmt.Sprintf("%s:%d:Test.Hash.CVD\n", hex.EncodeToString(sum[:]), len(payload))
	ndb := "Test.Body.CVD:0:*:" + hex.EncodeToString([]byte("MARCADOR-UNICO-QB-XYZ")) + "\n"

	// CVD adulterado deve ser rejeitado
	dir := t.TempDir()
	bad := filepath.Join(dir, "daily.cvd")
	_ = os.WriteFile(bad, makeCVD(t, map[string]string{"daily.hdb": hdb}, true), 0o600)
	if _, err := ImportFile(bad); err == nil {
		t.Fatal("CVD com MD5 inválido foi aceito")
	}
	good := filepath.Join(dir, "daily.cvd")
	_ = os.WriteFile(good, makeCVD(t, map[string]string{"daily.hdb": hdb, "daily.ndb": ndb}, false), 0o600)
	if _, err := ImportFile(good); err != nil {
		t.Fatal(err)
	}
	cfg := DefaultConfig()
	eng, err := NewEngine(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if eng.DB().Stats.HashSigs < 1 || eng.DB().Stats.BodySigs < 1 {
		t.Fatalf("CVD não carregou: %+v", eng.DB().Stats)
	}
	f1 := filepath.Join(dir, "a.bin")
	_ = os.WriteFile(f1, payload, 0o600)
	f2 := filepath.Join(dir, "b.bin")
	_ = os.WriteFile(f2, append([]byte("xx"), []byte("..MARCADOR-UNICO-QB-XYZ..")...), 0o600)
	f3 := filepath.Join(dir, "c.txt")
	_ = os.WriteFile(f3, []byte("arquivo limpo"), 0o600)
	for f, want := range map[string]string{f1: "Test.Hash.CVD", f2: "Test.Body.CVD"} {
		d, _, _ := eng.ScanFile(f)
		if len(d) == 0 || d[0].Name != want {
			t.Errorf("%s: esperado %s, obtido %+v", f, want, d)
		}
	}
	if d, _, _ := eng.ScanFile(f3); len(d) != 0 {
		t.Errorf("falso positivo: %+v", d)
	}
}

func TestImportRejectsBadNames(t *testing.T) {
	t.Setenv("QBSHIELD_HOME", t.TempDir())
	d := t.TempDir()
	p := filepath.Join(d, "x.exe")
	_ = os.WriteFile(p, []byte("x"), 0o600)
	if _, err := ImportFile(p); err == nil {
		t.Fatal("extensão inválida aceita")
	}
}
