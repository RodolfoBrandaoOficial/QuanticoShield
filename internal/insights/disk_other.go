// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

//go:build !(linux || darwin || freebsd)

package insights

func Disk(path string) (uint64, uint64) { return 0, 0 }
