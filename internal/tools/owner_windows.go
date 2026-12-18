// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

//go:build windows

package tools

import "io/fs"

func ownedByMe(info fs.FileInfo) bool { return true }
