//go:build !windows

// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
package main

import (
	"os/exec"
	"syscall"
)

// detach faz o processo filho sobreviver ao pai (e ao fechamento da janela/terminal).
func detach(c *exec.Cmd) { c.SysProcAttr = &syscall.SysProcAttr{Setsid: true} }
