//go:build windows

// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
package main

import (
	"os/exec"
	"syscall"
)

// detach: CREATE_NO_WINDOW | CREATE_NEW_PROCESS_GROUP. O processo nasce com um console INVISÍVEL (e não
// "sem console", como DETACHED_PROCESS): assim, qualquer programa de console que ele inicie herda o
// console oculto em vez de abrir uma janela preta própria. Era a causa das telas piscando sem parar.
func detach(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{CreationFlags: 0x08000000 | 0x00000200, HideWindow: true}
}
