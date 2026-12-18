// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
package daemon

import (
	"fmt"
	"os"
	"runtime"
	"strings"
	"time"

	"quanticobit.com/qbshield/internal/core"
	"quanticobit.com/qbshield/internal/sysmon"
)

// ReportName: nome sugerido do arquivo de relatório.
func ReportName() string {
	return "quanticoshield-relatorio-" + time.Now().Format("20060102-150405") + ".log"
}

// Report monta um relatório em texto puro (.log) do que foi localizado: última varredura, auditoria,
// alertas do guardião, quarentena e dados da máquina. Não inclui tokens, senhas nem conteúdo de arquivos.
func (a *App) Report() string {
	var b strings.Builder
	line := strings.Repeat("=", 72)
	host, _ := os.Hostname()
	fmt.Fprintf(&b, "%s\nQuanticoShield %s — relatório de segurança\nDesenvolvido por QuanticoBit · Rodolfo Brandão (RodolfoBrandaoOficial) · quanticobit.com\nGerado em %s\n%s\n\n", line, core.Version, time.Now().Format("02/01/2006 15:04:05 -0700"), line)

	fmt.Fprintf(&b, "[MÁQUINA]\n  host: %s\n  sistema: %s/%s · Go %s\n  tempo real: %v\n", host, runtime.GOOS, runtime.GOARCH, runtime.Version(), a.RealtimeOn())
	st := a.Eng.DB().Stats
	fmt.Fprintf(&b, "  bases: %d hashes · %d padrões · %d regras YARA · %d IPs maliciosos\n\n", st.HashSigs, st.BodySigs, st.YaraRules, st.BadIPs)

	b.WriteString("[ÚLTIMA VARREDURA DE ARQUIVOS]\n")
	if j := a.LastJob(); j != nil {
		s := j.Snapshot()
		fmt.Fprintf(&b, "  modo: %s · estado: %s · início: %s\n  arquivos: %d · dados: %d MB · erros: %d · ameaças: %d\n", s.Mode, s.State, s.Started.Format("02/01 15:04:05"), s.Files, s.Bytes>>20, s.Errors, len(s.Threats))
		for i, d := range s.Threats {
			fmt.Fprintf(&b, "  %3d. [%s] %s\n       arquivo: %s\n       motor: %s · tamanho: %d B · sha256: %s\n", i+1, d.Severity.String(), d.Name, d.Path, d.Engine, d.Size, d.SHA256)
			if d.Detail != "" {
				fmt.Fprintf(&b, "       detalhe: %s\n", d.Detail)
			}
		}
	} else {
		b.WriteString("  nenhuma varredura feita nesta sessão.\n")
	}

	b.WriteString("\n[AUDITORIA DO SISTEMA]\n")
	if fs, at := a.Findings(); len(fs) > 0 {
		fmt.Fprintf(&b, "  feita em %s\n", at.Format("02/01 15:04:05"))
		for _, f := range fs {
			fmt.Fprintf(&b, "  %-4s [%s] %s\n", f.Sev, f.Module, f.Title)
			if f.Detail != "" && f.Sev != "INFO" {
				fmt.Fprintf(&b, "         %s\n", f.Detail)
			}
		}
	} else {
		b.WriteString("  nenhuma auditoria feita ainda (rode a Auditoria).\n")
	}

	b.WriteString("\n[ALERTAS DO GUARDIÃO E ATIVIDADE RECENTE]\n")
	ev := a.Events(200)
	if len(ev) == 0 {
		b.WriteString("  sem eventos.\n")
	}
	for _, e := range ev {
		fmt.Fprintf(&b, "  %s %-5s %-13s %s\n", e.Time.Format("02/01 15:04:05"), strings.ToUpper(e.Level), e.Kind, e.Text)
	}

	b.WriteString("\n[QUARENTENA]\n")
	q := a.Q.List()
	if len(q) == 0 {
		b.WriteString("  vazia.\n")
	}
	for _, it := range q {
		fmt.Fprintf(&b, "  %s · %s · %d B · %s\n    original: %s\n", it.Time.Format("02/01 15:04"), it.Name, it.Size, it.Engine, it.Original)
	}

	b.WriteString("\n[SEGURANÇA DO WINDOWS]\n")
	b.WriteString(indent(sysmon.WindowsSecurity()))
	fmt.Fprintf(&b, "\n%s\nFim do relatório. Envie este arquivo para quem está ajudando você a analisar o incidente.\n%s\n", line, line)
	return b.String()
}

func indent(s string) string {
	if strings.TrimSpace(s) == "" {
		return "  (não se aplica)\n"
	}
	return "  " + strings.ReplaceAll(strings.TrimRight(s, "\n"), "\n", "\n  ") + "\n"
}
