package main

// QuanticoBit.com — feito por Rodolfo Brandão · disponibilizado gratuitamente
// Comandos de desempenho: mem, top, battery, events. Só lê o sistema; "mem clean" nunca fecha programas.

import (
	"flag"
	"fmt"
	"runtime"
	"strings"
	"time"

	"quanticobit.com/qbshield/internal/sysmon"
)

func gb(n uint64) string {
	if n >= 1<<30 {
		return fmt.Sprintf("%.1f GB", float64(n)/float64(1<<30))
	}
	return fmt.Sprintf("%d MB", n>>20)
}

func cmdMem(args []string) int {
	if len(args) > 0 && args[0] == "clean" {
		fs := flag.NewFlagSet("mem clean", flag.ContinueOnError)
		forced := fs.Bool("forced", false, "limpeza forçada (mais funda; pode deixar o sistema lento por instantes)")
		fs.Bool("force", false, "o mesmo que --forced")
		if err := fs.Parse(args[1:]); err != nil {
			return 3
		}
		mode := "normal"
		if *forced || strings.Contains(strings.Join(args, " "), "--force") {
			mode = "forced"
		}
		fmt.Println("Limpando a memória (" + mode + ")… nenhum programa será fechado.")
		r := sysmon.CleanMemory(mode, runtime.GOOS == "darwin")
		for _, s := range r.Steps {
			mark := "✔"
			if !s.OK {
				mark = "✖"
			}
			fmt.Printf("  %s %s", mark, s.Name)
			if s.Note != "" {
				fmt.Print(" — " + s.Note)
			}
			fmt.Println()
		}
		fmt.Printf("Livre: %s → %s · disponível: %s → %s · liberado: %s\n", gb(r.Before.Free), gb(r.After.Free), gb(r.Before.Available), gb(r.After.Available), gb(uint64(max(r.Freed, 0))))
		if r.NeedsAdmin {
			fmt.Println("Parte da limpeza precisa de administrador (execute como administrador/sudo).")
		}
		if len(r.Suggest) > 0 {
			fmt.Println("Programas que mais seguram memória (feche se não estiver usando):")
			for _, p := range r.Suggest {
				fmt.Printf("  %-28s %8s  pid %d\n", p.Name, gb(p.Mem), p.PID)
			}
		}
		return 0
	}
	m := sysmon.GetMemInfo()
	if !m.OK {
		fmt.Println("O sistema não informou os dados de memória.")
		return 1
	}
	fmt.Printf("Memória  %s em uso de %s (%.0f%%)\n", gb(m.Used), gb(m.Total), m.Pressure)
	fmt.Printf("  cache %s · livre %s · disponível %s\n", gb(m.Cached), gb(m.Free), gb(m.Available))
	if m.SwapTotal > 0 {
		fmt.Printf("  swap  %s de %s\n", gb(m.SwapUsed), gb(m.SwapTotal))
	}
	fmt.Println("\nPara liberar:  qbshield mem clean   |   qbshield mem clean --forced")
	return 0
}

func cmdTop(args []string) int {
	fs := flag.NewFlagSet("top", flag.ContinueOnError)
	cpu := fs.Bool("cpu", false, "ordenar por processador")
	n := fs.Int("n", 15, "quantidade")
	if err := fs.Parse(args); err != nil {
		return 3
	}
	by := "mem"
	if *cpu {
		by = "cpu"
	}
	if *n < 1 || *n > 200 {
		*n = 15
	}
	fmt.Printf("%-30s %7s %10s  %-8s %s\n", "PROGRAMA", "CPU", "MEMÓRIA", "PID", "")
	for _, p := range sysmon.TopProcs(by, *n) {
		lock := ""
		if p.Protected {
			lock = "🔒"
		}
		fmt.Printf("%-30.30s %6.1f%% %10s  %-8d %s\n", p.Name, p.CPU, gb(p.Mem), p.PID, lock)
	}
	return 0
}

func cmdBattery() int {
	b := sysmon.GetBatteryDetail()
	if !b.Present {
		fmt.Println("Sem bateria neste computador (ou o sistema não informa). Ligado na tomada.")
		return 0
	}
	st := "na bateria"
	if b.Charging {
		st = "carregando"
	} else if b.Full {
		st = "carregada"
	}
	fmt.Printf("Bateria  %d%% · %s\n", b.Percent, st)
	if b.MinutesLeft >= 0 && !b.OnAC {
		fmt.Printf("  tempo restante: %d h %02d min\n", b.MinutesLeft/60, b.MinutesLeft%60)
	}
	if b.HealthPct > 0 {
		fmt.Printf("  saúde: %.0f%% (%s)\n", b.HealthPct, b.Verdict)
	}
	if b.Cycles >= 0 {
		fmt.Printf("  ciclos de carga: %d\n", b.Cycles)
	}
	if b.TempC > 0 {
		fmt.Printf("  temperatura: %.0f°C\n", b.TempC)
	}
	return 0
}

func cmdEvents(args []string) int {
	fs := flag.NewFlagSet("events", flag.ContinueOnError)
	n := fs.Int("n", 30, "quantidade")
	if err := fs.Parse(args); err != nil {
		return 3
	}
	if *n < 1 || *n > 500 {
		*n = 30
	}
	ev := sysmon.RecentEvents(*n)
	if len(ev) == 0 {
		fmt.Println("Nenhum erro recente registrado pelo sistema.")
		return 0
	}
	for _, e := range ev {
		msg := strings.ReplaceAll(e.Message, "\n", " ")
		if len(msg) > 140 {
			msg = msg[:140] + "…"
		}
		fmt.Printf("%s  %-8s %-22.22s %s\n", e.Time.Format(time.DateTime), e.Level, e.Source, msg)
	}
	return 0
}
