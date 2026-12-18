// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

// Package proc cria subprocessos do QuanticoShield sem piscar janelas.
//
// No Windows, todo programa de console iniciado por um processo sem console (o app e o serviço rodam
// assim) ganha uma janela preta própria: o guardião chamava netstat/tasklist/powershell a cada poucos
// segundos e o usuário via telas abrindo e fechando sem parar. Aqui todos os comandos auxiliares nascem
// com CREATE_NO_WINDOW. Em macOS e Linux não muda nada. Programas com janela própria (navegador em modo
// app, Explorer) continuam abrindo normalmente, pois a flag só afeta consoles.
package proc

import (
	"context"
	"os/exec"
)

// Command é exec.Command sem janela de console no Windows.
func Command(name string, arg ...string) *exec.Cmd {
	c := exec.Command(name, arg...)
	quiet(c)
	return c
}

// CommandContext é exec.CommandContext sem janela de console no Windows.
func CommandContext(ctx context.Context, name string, arg ...string) *exec.Cmd {
	c := exec.CommandContext(ctx, name, arg...)
	quiet(c)
	return c
}
