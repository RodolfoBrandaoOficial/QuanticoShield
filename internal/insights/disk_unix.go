// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

//go:build linux || darwin || freebsd

package insights

import "syscall"

// Disk devolve (total, livre) em bytes do volume que contém path.
func Disk(path string) (uint64, uint64) {
	var s syscall.Statfs_t
	if syscall.Statfs(path, &s) != nil {
		return 0, 0
	}
	return uint64(s.Blocks) * uint64(s.Bsize), uint64(s.Bavail) * uint64(s.Bsize)
}
