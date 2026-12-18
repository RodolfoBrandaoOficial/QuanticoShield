// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package tools

import (
	"crypto/rand"
	"errors"
	"io"
	"os"
	"path/filepath"
)

// Shred sobrescreve o arquivo com dados aleatórios (passes vezes) e remove. Só arquivos regulares, sem links.
// Em SSD/APFS/sistemas com cópia-na-escrita isso NÃO garante apagamento físico; use criptografia de disco.
func Shred(path string, passes int) error {
	if err := UserDeletable(path); err != nil {
		return err
	}
	st, err := os.Lstat(path)
	if err != nil {
		return err
	}
	if !st.Mode().IsRegular() {
		return errors.New("só arquivos regulares (pastas e links não são triturados)")
	}
	if passes < 1 {
		passes = 1
	}
	if passes > 7 {
		passes = 7
	}
	f, err := os.OpenFile(path, os.O_WRONLY, 0)
	if err != nil {
		return err
	}
	size := st.Size()
	buf := make([]byte, 1<<20)
	for p := 0; p < passes; p++ {
		if _, err := f.Seek(0, io.SeekStart); err != nil {
			f.Close()
			return err
		}
		for left := size; left > 0; {
			n := int64(len(buf))
			if left < n {
				n = left
			}
			if _, err := rand.Read(buf[:n]); err != nil {
				f.Close()
				return err
			}
			if _, err := f.Write(buf[:n]); err != nil {
				f.Close()
				return err
			}
			left -= n
		}
		_ = f.Sync()
	}
	_ = f.Truncate(0)
	f.Close()
	// renomeia antes de remover para esconder o nome original
	tmp := filepath.Join(filepath.Dir(path), ".qbs-"+randName())
	if os.Rename(path, tmp) == nil {
		path = tmp
	}
	return os.Remove(path)
}

func randName() string {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	const al = "abcdefghijklmnopqrstuvwxyz0123456789"
	for i := range b {
		b[i] = al[int(b[i])%len(al)]
	}
	return string(b)
}
