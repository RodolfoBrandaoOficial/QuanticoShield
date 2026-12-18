// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package core

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Autenticação em dois fatores (TOTP, RFC 6238: HMAC-SHA1, 6 dígitos, 30 s) compatível com
// Google Authenticator, Microsoft Authenticator, Authy, 1Password, Bitwarden etc.
// O segredo fica em <home>/2fa.json (0600). Códigos de recuperação são guardados só como SHA-256.

type twofaFile struct {
	Secret   string   `json:"secret"`
	Enabled  bool     `json:"enabled"`
	Recovery []string `json:"recovery"` // sha256 hex
	LastStep int64    `json:"last_step"`
	Pending  string   `json:"pending,omitempty"` // segredo ainda não confirmado
}

var twofaMu sync.Mutex

func twofaPath() string { return filepath.Join(Home(), "2fa.json") }

func loadTwoFA() twofaFile {
	var f twofaFile
	if b, err := os.ReadFile(twofaPath()); err == nil {
		_ = json.Unmarshal(b, &f)
	}
	return f
}

func saveTwoFA(f twofaFile) error {
	_ = os.MkdirAll(Home(), 0o700)
	b, _ := json.Marshal(f)
	tmp := twofaPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, twofaPath())
}

func TwoFAEnabled() bool {
	twofaMu.Lock()
	defer twofaMu.Unlock()
	f := loadTwoFA()
	return f.Enabled && f.Secret != ""
}

var b32 = base32.StdEncoding.WithPadding(base32.NoPadding)

func hotp(secret []byte, counter int64) string {
	m := hmac.New(sha1.New, secret)
	var c [8]byte
	binary.BigEndian.PutUint64(c[:], uint64(counter))
	m.Write(c[:])
	s := m.Sum(nil)
	o := s[len(s)-1] & 0xf
	v := (binary.BigEndian.Uint32(s[o:o+4]) & 0x7fffffff) % 1000000
	return fmt.Sprintf("%06d", v)
}

// TOTPAt devolve o código válido no instante t (usado nos testes).
func TOTPAt(secretB32 string, t time.Time) string {
	k, err := b32.DecodeString(strings.ToUpper(secretB32))
	if err != nil {
		return ""
	}
	return hotp(k, t.Unix()/30)
}

func checkTOTP(secretB32 string, code string, last int64) (int64, bool) {
	code = strings.ReplaceAll(strings.TrimSpace(code), " ", "")
	if len(code) != 6 {
		return 0, false
	}
	k, err := b32.DecodeString(strings.ToUpper(secretB32))
	if err != nil {
		return 0, false
	}
	now := time.Now().Unix() / 30
	for d := int64(-1); d <= 1; d++ {
		step := now + d
		if step <= last { // anti-replay: um código só vale uma vez
			continue
		}
		if subtle.ConstantTimeCompare([]byte(hotp(k, step)), []byte(code)) == 1 {
			return step, true
		}
	}
	return 0, false
}

func newSecret() string {
	b := make([]byte, 20)
	_, _ = rand.Read(b)
	return b32.EncodeToString(b)
}

func recoveryCodes() (plain, hashed []string) {
	const al = "abcdefghjkmnpqrstuvwxyz23456789"
	for i := 0; i < 8; i++ {
		b := make([]byte, 10)
		_, _ = rand.Read(b)
		var sb strings.Builder
		for j, c := range b {
			if j == 5 {
				sb.WriteByte('-')
			}
			sb.WriteByte(al[int(c)%len(al)])
		}
		p := sb.String()
		plain = append(plain, p)
		h := sha256.Sum256([]byte(strings.ReplaceAll(p, "-", "")))
		hashed = append(hashed, hex.EncodeToString(h[:]))
	}
	return
}

// TwoFAURI monta o otpauth:// para apps autenticadores.
func TwoFAURI(secret, account string) string {
	return "otpauth://totp/" + url.PathEscape("QuanticoShield:"+account) + "?secret=" + secret + "&issuer=" + url.QueryEscape("QuanticoShield") + "&algorithm=SHA1&digits=6&period=30"
}

// TwoFABegin gera um segredo novo (pendente) para ser confirmado com um código.
func TwoFABegin() (secret string, err error) {
	twofaMu.Lock()
	defer twofaMu.Unlock()
	f := loadTwoFA()
	if f.Enabled {
		return "", errors.New("2FA já está ativo; desative ou redefina antes")
	}
	f.Pending = newSecret()
	if err := saveTwoFA(f); err != nil {
		return "", err
	}
	return f.Pending, nil
}

// TwoFAConfirm ativa o 2FA se o código bater com o segredo pendente. Devolve os códigos de recuperação (mostrados uma única vez).
func TwoFAConfirm(code string) ([]string, error) {
	twofaMu.Lock()
	defer twofaMu.Unlock()
	f := loadTwoFA()
	if f.Pending == "" {
		return nil, errors.New("nenhuma configuração pendente")
	}
	step, ok := checkTOTP(f.Pending, code, 0)
	if !ok {
		return nil, errors.New("código incorreto")
	}
	plain, hashed := recoveryCodes()
	f = twofaFile{Secret: f.Pending, Enabled: true, Recovery: hashed, LastStep: step}
	if err := saveTwoFA(f); err != nil {
		return nil, err
	}
	return plain, nil
}

// TwoFAVerify valida um código TOTP ou de recuperação (este é consumido).
func TwoFAVerify(code string) bool {
	twofaMu.Lock()
	defer twofaMu.Unlock()
	f := loadTwoFA()
	if !f.Enabled {
		return true
	}
	if step, ok := checkTOTP(f.Secret, code, f.LastStep); ok {
		f.LastStep = step
		_ = saveTwoFA(f)
		return true
	}
	c := strings.ToLower(strings.ReplaceAll(strings.TrimSpace(code), " ", ""))
	c = strings.ReplaceAll(c, "-", "")
	if len(c) == 10 {
		h := sha256.Sum256([]byte(c))
		hs := hex.EncodeToString(h[:])
		for i, r := range f.Recovery {
			if subtle.ConstantTimeCompare([]byte(r), []byte(hs)) == 1 {
				f.Recovery = append(f.Recovery[:i], f.Recovery[i+1:]...)
				_ = saveTwoFA(f)
				return true
			}
		}
	}
	return false
}

// TwoFADisable desliga o 2FA exigindo um código válido (painel).
func TwoFADisable(code string) error {
	if !TwoFAVerify(code) {
		return errors.New("código incorreto")
	}
	return TwoFAReset()
}

// TwoFAReset remove o 2FA sem pedir código. Só é chamado pelo terminal da própria máquina
// (quem lê/escreve em <home> já é dono do sistema) — por isso o painel web NUNCA expõe este caminho.
func TwoFAReset() error {
	twofaMu.Lock()
	defer twofaMu.Unlock()
	if err := os.Remove(twofaPath()); err != nil && !os.IsNotExist(err) {
		return err
	}
	return nil
}

// TwoFARegenRecovery gera novos códigos de recuperação (invalida os antigos).
func TwoFARegenRecovery() ([]string, error) {
	twofaMu.Lock()
	defer twofaMu.Unlock()
	f := loadTwoFA()
	if !f.Enabled {
		return nil, errors.New("2FA não está ativo")
	}
	plain, hashed := recoveryCodes()
	f.Recovery = hashed
	return plain, saveTwoFA(f)
}

func TwoFARecoveryLeft() int {
	twofaMu.Lock()
	defer twofaMu.Unlock()
	return len(loadTwoFA().Recovery)
}
