// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package web

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"errors"
	"math/big"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"

	"quanticobit.com/qbshield/internal/core"
)

// CertPaths devolve o certificado/chave usados no acesso remoto; gera um autoassinado (ECDSA P-256) se não existir.
func CertPaths(cfg *core.Config) (string, string, error) {
	if cfg.RemoteTLSCert != "" && cfg.RemoteTLSKey != "" {
		return cfg.RemoteTLSCert, cfg.RemoteTLSKey, nil
	}
	dir := core.Dir("tls")
	cp, kp := filepath.Join(dir, "cert.pem"), filepath.Join(dir, "key.pem")
	if _, err := os.Stat(cp); err == nil {
		if _, err := os.Stat(kp); err == nil {
			return cp, kp, nil
		}
	}
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		return "", "", err
	}
	sn, _ := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 120))
	host, _ := os.Hostname()
	tpl := &x509.Certificate{
		SerialNumber: sn, Subject: pkix.Name{CommonName: "QuanticoShield", Organization: []string{"QuanticoBit"}},
		NotBefore: time.Now().Add(-time.Hour), NotAfter: time.Now().AddDate(5, 0, 0),
		KeyUsage: x509.KeyUsageDigitalSignature, ExtKeyUsage: []x509.ExtKeyUsage{x509.ExtKeyUsageServerAuth},
		DNSNames: []string{"localhost", host}, IPAddresses: []net.IP{net.ParseIP("127.0.0.1"), net.ParseIP("::1")},
	}
	if addrs, err := net.InterfaceAddrs(); err == nil {
		for _, a := range addrs {
			if ipn, ok := a.(*net.IPNet); ok {
				tpl.IPAddresses = append(tpl.IPAddresses, ipn.IP)
			}
		}
	}
	der, err := x509.CreateCertificate(rand.Reader, tpl, tpl, &key.PublicKey, key)
	if err != nil {
		return "", "", err
	}
	kb, _ := x509.MarshalECPrivateKey(key)
	if err := os.WriteFile(kp, pem.EncodeToMemory(&pem.Block{Type: "EC PRIVATE KEY", Bytes: kb}), 0o600); err != nil {
		return "", "", err
	}
	if err := os.WriteFile(cp, pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der}), 0o644); err != nil {
		return "", "", err
	}
	return cp, kp, nil
}

// Fingerprint devolve o SHA-256 do certificado (para o cliente fixar/conferir).
func Fingerprint(certPath string) (string, error) {
	b, err := os.ReadFile(certPath)
	if err != nil {
		return "", err
	}
	blk, _ := pem.Decode(b)
	if blk == nil {
		return "", errors.New("certificado inválido")
	}
	s := sha256.Sum256(blk.Bytes)
	return hex.EncodeToString(s[:]), nil
}

type limiter struct {
	mu   sync.Mutex
	fail map[string][]time.Time
}

func (l *limiter) blocked(ip string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()
	cut := time.Now().Add(-10 * time.Minute)
	var k []time.Time
	for _, t := range l.fail[ip] {
		if t.After(cut) {
			k = append(k, t)
		}
	}
	l.fail[ip] = k
	return len(k) >= 8
}

func (l *limiter) add(ip string) {
	l.mu.Lock()
	l.fail[ip] = append(l.fail[ip], time.Now())
	if len(l.fail) > 10000 {
		l.fail = map[string][]time.Time{}
	}
	l.mu.Unlock()
}

// RemoteHandler envolve o painel/API com: filtro de IP, bloqueio por tentativas inválidas e HSTS.
func (s *Server) RemoteHandler(cidrs []string) http.Handler {
	s.Remote = true
	inner := s.Handler()
	var nets []*net.IPNet
	for _, c := range cidrs {
		if _, n, err := net.ParseCIDR(c); err == nil {
			nets = append(nets, n)
		} else if ip := net.ParseIP(c); ip != nil {
			bits := 32
			if ip.To4() == nil {
				bits = 128
			}
			nets = append(nets, &net.IPNet{IP: ip, Mask: net.CIDRMask(bits, bits)})
		}
	}
	lim := &limiter{fail: map[string][]time.Time{}}
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, _ := net.SplitHostPort(r.RemoteAddr)
		ip := net.ParseIP(host)
		if len(nets) > 0 {
			ok := false
			for _, n := range nets {
				if ip != nil && n.Contains(ip) {
					ok = true
				}
			}
			if !ok {
				http.Error(w, "forbidden", 403)
				return
			}
		}
		if lim.blocked(host) {
			w.Header().Set("Retry-After", "600")
			http.Error(w, "muitas tentativas; aguarde", 429)
			return
		}
		w.Header().Set("Strict-Transport-Security", "max-age=31536000")
		rec := &statusRec{ResponseWriter: w, code: 200}
		inner.ServeHTTP(rec, r)
		if rec.code == 401 {
			lim.add(host)
		}
	})
}

type statusRec struct {
	http.ResponseWriter
	code int
}

func (s *statusRec) WriteHeader(c int) { s.code = c; s.ResponseWriter.WriteHeader(c) }

func (s *Server) ListenRemote(addr string, cfg *core.Config) error {
	cp, kp, err := CertPaths(cfg)
	if err != nil {
		return err
	}
	cert, err := tls.LoadX509KeyPair(cp, kp)
	if err != nil {
		return err
	}
	srv := &http.Server{
		Addr: addr, Handler: s.RemoteHandler(cfg.RemoteAllowCIDRs),
		TLSConfig:         &tls.Config{Certificates: []tls.Certificate{cert}, MinVersion: tls.VersionTLS13},
		ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 20 * time.Minute, IdleTimeout: 60 * time.Second, MaxHeaderBytes: 16 << 10,
	}
	return srv.ListenAndServeTLS("", "")
}
