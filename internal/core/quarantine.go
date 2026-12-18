// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package core

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"time"
)

// Quarentena: o arquivo é criptografado (AES-256-GCM) e removido do local original.
// A chave fica em quarantine/.key (0600). Nada é executado.

type QItem struct {
	ID       string    `json:"id"`
	Original string    `json:"original"`
	Mode     uint32    `json:"mode"`
	Name     string    `json:"name"`
	Engine   string    `json:"engine"`
	SHA256   string    `json:"sha256"`
	Size     int64     `json:"size"`
	Time     time.Time `json:"time"`
}

type Quarantine struct{ dir string }

func NewQuarantine() *Quarantine { return &Quarantine{dir: Dir("quarantine")} }

var reID = regexp.MustCompile(`^[0-9a-f]{16}$`)

func (q *Quarantine) key() ([]byte, error) {
	p := filepath.Join(q.dir, ".key")
	if b, err := os.ReadFile(p); err == nil && len(b) == 32 {
		return b, nil
	}
	k := make([]byte, 32)
	if _, err := rand.Read(k); err != nil {
		return nil, err
	}
	return k, os.WriteFile(p, k, 0o600)
}

const maxQuarantine = 256 << 20

func (q *Quarantine) Add(d Detection) (*QItem, error) {
	if d.File == "" {
		d.File = d.Path
	}
	d.Path = d.File
	st, err := os.Lstat(d.Path)
	if err != nil {
		return nil, err
	}
	if !st.Mode().IsRegular() {
		return nil, errors.New("somente arquivos regulares")
	}
	if st.Size() > maxQuarantine {
		return nil, fmt.Errorf("arquivo maior que %d MB; mova/remova manualmente", maxQuarantine>>20)
	}
	data, err := os.ReadFile(d.Path)
	if err != nil {
		return nil, err
	}
	k, err := q.key()
	if err != nil {
		return nil, err
	}
	blk, _ := aes.NewCipher(k)
	gcm, _ := cipher.NewGCM(blk)
	nonce := make([]byte, gcm.NonceSize())
	_, _ = rand.Read(nonce)
	idb := make([]byte, 8)
	_, _ = rand.Read(idb)
	it := &QItem{ID: hex.EncodeToString(idb), Original: d.Path, Mode: uint32(st.Mode().Perm()), Name: d.Name, Engine: d.Engine, SHA256: d.SHA256, Size: st.Size(), Time: time.Now()}
	enc := gcm.Seal(nonce, nonce, data, []byte(it.ID))
	if err := os.WriteFile(filepath.Join(q.dir, it.ID+".qb"), enc, 0o600); err != nil {
		return nil, err
	}
	meta, _ := json.Marshal(it)
	if err := os.WriteFile(filepath.Join(q.dir, it.ID+".json"), meta, 0o600); err != nil {
		_ = os.Remove(filepath.Join(q.dir, it.ID+".qb"))
		return nil, err
	}
	if err := os.Remove(d.Path); err != nil {
		_ = os.Remove(filepath.Join(q.dir, it.ID+".qb"))
		_ = os.Remove(filepath.Join(q.dir, it.ID+".json"))
		return nil, fmt.Errorf("não consegui remover o original: %w", err)
	}
	return it, nil
}

func (q *Quarantine) List() []QItem {
	var out []QItem
	m, _ := filepath.Glob(filepath.Join(q.dir, "*.json"))
	for _, f := range m {
		b, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		var it QItem
		if json.Unmarshal(b, &it) == nil && reID.MatchString(it.ID) {
			out = append(out, it)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Time.After(out[j].Time) })
	return out
}

func (q *Quarantine) get(id string) (*QItem, error) {
	if !reID.MatchString(id) {
		return nil, errors.New("id inválido")
	}
	b, err := os.ReadFile(filepath.Join(q.dir, id+".json"))
	if err != nil {
		return nil, err
	}
	var it QItem
	if err := json.Unmarshal(b, &it); err != nil || it.ID != id {
		return nil, errors.New("metadados inválidos")
	}
	return &it, nil
}

// Restore devolve o arquivo ao caminho original (ou a `to`). Não sobrescreve sem force.
// O arquivo restaurado perde o bit de execução.
func (q *Quarantine) Restore(id, to string, force bool) (string, error) {
	it, err := q.get(id)
	if err != nil {
		return "", err
	}
	enc, err := os.ReadFile(filepath.Join(q.dir, id+".qb"))
	if err != nil {
		return "", err
	}
	k, err := q.key()
	if err != nil {
		return "", err
	}
	blk, _ := aes.NewCipher(k)
	gcm, _ := cipher.NewGCM(blk)
	if len(enc) < gcm.NonceSize() {
		return "", errors.New("item corrompido")
	}
	plain, err := gcm.Open(nil, enc[:gcm.NonceSize()], enc[gcm.NonceSize():], []byte(id))
	if err != nil {
		return "", errors.New("item adulterado/corrompido (falha de autenticação)")
	}
	dst := it.Original
	if to != "" {
		dst = to
	}
	dst = filepath.Clean(dst)
	flags := os.O_WRONLY | os.O_CREATE | os.O_EXCL
	if force {
		flags = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
	}
	f, err := os.OpenFile(dst, flags, os.FileMode(it.Mode&0o666))
	if err != nil {
		return "", err
	}
	if _, err := io.Copy(f, bytesReader(plain)); err != nil {
		f.Close()
		return "", err
	}
	if err := f.Close(); err != nil {
		return "", err
	}
	_ = q.Delete(id)
	return dst, nil
}

func (q *Quarantine) Delete(id string) error {
	if !reID.MatchString(id) {
		return errors.New("id inválido")
	}
	e1 := os.Remove(filepath.Join(q.dir, id+".qb"))
	e2 := os.Remove(filepath.Join(q.dir, id+".json"))
	if e1 != nil && e2 != nil {
		return e1
	}
	return nil
}

type brd struct {
	b []byte
	i int
}

func (r *brd) Read(p []byte) (int, error) {
	if r.i >= len(r.b) {
		return 0, io.EOF
	}
	n := copy(p, r.b[r.i:])
	r.i += n
	return n, nil
}
func bytesReader(b []byte) io.Reader { return &brd{b: b} }
