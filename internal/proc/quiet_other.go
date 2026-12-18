// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
//go:build !windows

package proc

import "os/exec"

func quiet(*exec.Cmd) {}
