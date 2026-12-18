// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package web

import (
	"net/http"
	"os"
	"runtime"
	"strconv"
	"time"

	"quanticobit.com/qbshield/internal/insights"
	"quanticobit.com/qbshield/internal/sysmon"
	"quanticobit.com/qbshield/internal/tools"
)

// health alimenta o painel rápido da bandeja (/tray.html): saúde geral, números do computador e a
// "recomendação de hoje". As regras são fixas e explicáveis (nada de IA): cada alerta diz o motivo.
func (s *Server) health(w http.ResponseWriter, r *http.Request) {
	host, _ := os.Hostname()
	res := sysmon.GetResources()
	hl := sysmon.GetHealth()
	dt, df := insights.Disk(tools.UserHome())
	f, _ := s.App.Findings()
	crit, warn := 0, 0
	for _, x := range f {
		switch x.Sev {
		case "CRIT":
			crit++
		case "WARN":
			warn++
		}
	}
	threats := 0
	var lastScan time.Time
	if j := s.App.LastJob(); j != nil {
		sn := j.Snapshot()
		threats = len(sn.Threats)
		if sn.State == "done" {
			lastScan = sn.Ended
		}
	}
	rt := s.App.RealtimeOn()
	pf := s.App.Eng.Config().Prefs
	boot := cached("boot", 5*time.Minute, sysmon.BootTime)
	upH := hl.UptimeHours
	if !boot.IsZero() {
		upH = time.Since(boot).Hours()
	}
	diskPct := 100.0
	if dt > 0 {
		diskPct = 100 * float64(df) / float64(dt)
	}

	level, label := "ok", "Boa"
	reasons := []string{}
	if crit > 0 || threats > 0 {
		level, label = "crit", "Crítica"
		reasons = append(reasons, "ameaça pendente")
	}
	if dt > 0 && diskPct < float64(pf.WarnDiskPct)/2 {
		level, label = "crit", "Crítica"
		reasons = append(reasons, "disco quase cheio")
	}
	battLow := hl.Battery.Present && !hl.Battery.Charging && !hl.Battery.Full && hl.Battery.Percent <= pf.WarnBatteryPct
	tempHigh := hl.TempC > 0 && hl.TempC >= float64(pf.WarnTempC)
	if level == "ok" && (!rt || (dt > 0 && diskPct < float64(pf.WarnDiskPct)) || res.RAM > float64(pf.WarnRAMPct) || battLow || tempHigh) {
		level, label = "warn", "Atenção"
		if !rt {
			reasons = append(reasons, "tempo real desligado")
		}
		if dt > 0 && diskPct < float64(pf.WarnDiskPct) {
			reasons = append(reasons, "pouco espaço em disco")
		}
		if res.RAM > float64(pf.WarnRAMPct) {
			reasons = append(reasons, "memória muito usada")
		}
		if battLow {
			reasons = append(reasons, "bateria baixa")
		}
		if tempHigh {
			reasons = append(reasons, "temperatura alta")
		}
	}

	// recomendação de hoje: a primeira regra que se aplica
	type rec struct {
		Title  string `json:"title"`
		Text   string `json:"text"`
		Button string `json:"button"`
		Action string `json:"action"` // flash | realtime | open
		Page   string `json:"page,omitempty"`
	}
	var rc rec
	switch {
	case crit > 0 || threats > 0:
		rc = rec{"Há algo que precisa da sua atenção", "O QuanticoShield encontrou itens suspeitos. Abra o aplicativo para ver o que é e decidir: quarentena, apagar ou ignorar.", "Ver o que foi encontrado", "open", "scan"}
	case !rt:
		rc = rec{"Ligue a proteção em tempo real", "Com ela desligada, arquivos novos e programas suspeitos só são vistos quando você faz uma análise.", "Ligar agora", "realtime", ""}
	case res.RAM > float64(pf.WarnRAMPct):
		rc = rec{"Libere memória", "A memória está quase toda em uso. Uma limpeza devolve o que os programas reservaram e não usam.", "Limpar memória", "cleanmem", ""}
	case dt > 0 && diskPct < float64(pf.WarnDiskPct):
		rc = rec{"Libere espaço no disco", "Resta pouco espaço livre. Limpar temporários e arquivos grandes deixa o sistema mais ágil.", "Abrir a limpeza", "open", "clean_sistema"}
	case battLow:
		rc = rec{"Bateria baixa", "Conecte o carregador. Enquanto isso, feche programas que usam muito processador.", "Ver programas", "open", "procs"}
	case pf.UptimeWarnDays > 0 && upH > float64(pf.UptimeWarnDays)*24:
		rc = rec{"Que tal reiniciar?", "O computador está ligado há " + strconv.Itoa(int(upH/24)) + " dias. Reiniciar libera memória e aplica atualizações.", "Ver tempo ligado", "open", "perf"}
	case lastScan.IsZero() || time.Since(lastScan) > 7*24*time.Hour:
		txt := "Você ainda não fez nenhuma análise completa."
		if !lastScan.IsZero() {
			txt = "Já faz mais de uma semana desde a última análise. Faça uma agora para manter tudo em dia."
		}
		rc = rec{"É hora de cuidar do computador!", txt, "Analisar agora", "flash", ""}
	default:
		rc = rec{"Tudo em ordem", "Proteção ligada e nada pendente. Continuamos vigiando em segundo plano.", "Abrir o QuanticoShield", "open", ""}
	}

	pressure := "Normal"
	if res.RAM >= 85 {
		pressure = "Alta"
	} else if res.RAM >= 65 {
		pressure = "Moderada"
	}
	js(w, 200, map[string]any{
		"host": host, "model": hl.Model, "os": runtime.GOOS, "level": level, "label": label, "reasons": reasons,
		"disk_total": dt, "disk_free": df,
		"ram_pct": res.RAM, "ram_pressure": pressure, "cpu_pct": res.CPU, "temp_c": hl.TempC,
		"battery": hl.Battery, "net": map[string]any{"known": hl.NetKnown, "up_bps": hl.NetUpBps, "down_bps": hl.NetDownBps},
		"uptime_hours": upH, "boot": boot, "tray_cards": pf.TrayCards, "refresh_sec": pf.PanelRefresh,
		"warn_disk_pct": pf.WarnDiskPct, "warn_ram_pct": pf.WarnRAMPct, "warn_battery_pct": pf.WarnBatteryPct, "warn_temp_c": pf.WarnTempC,
		"realtime": rt, "audit_crit": crit, "audit_warn": warn, "threats": threats, "last_scan": lastScan,
		"recommendation": rc,
	})
}
