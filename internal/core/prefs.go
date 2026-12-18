// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package core

import "regexp"

// Prefs: personalização da interface e dos limites de alerta. Nada aqui muda o que é protegido —
// só o que aparece e quando o painel avisa.
type Prefs struct {
	HiddenPages    []string `json:"hidden_pages"`      // telas escondidas do menu lateral (nunca Configurações/Personalizar)
	TrayCards      []string `json:"tray_cards"`        // cartões do painel rápido da bandeja, na ordem
	WarnDiskPct    int      `json:"warn_disk_pct"`     // avisa quando o espaço LIVRE fica abaixo disto (%)
	WarnRAMPct     int      `json:"warn_ram_pct"`      // avisa quando a memória em uso passa disto (%)
	WarnBatteryPct int      `json:"warn_battery_pct"`  // bateria baixa (%)
	WarnTempC      int      `json:"warn_temp_c"`       // temperatura alta (°C)
	UptimeWarnDays int      `json:"uptime_warn_days"`  // sugere reiniciar após N dias ligado (0 = nunca)
	PanelRefresh   int      `json:"panel_refresh_sec"` // atualização do painel rápido (s)
}

// TrayCardIDs: cartões disponíveis no painel rápido (a ordem aqui é a padrão).
var TrayCardIDs = []string{"disk", "memory", "battery", "cpu", "net", "protection", "uptime"}

var rePageID = regexp.MustCompile(`^[a-z_]{1,20}$`)

func DefaultPrefs() Prefs {
	return Prefs{TrayCards: []string{"disk", "memory", "battery", "cpu", "net", "protection"}, WarnDiskPct: 10, WarnRAMPct: 90, WarnBatteryPct: 20, WarnTempC: 85, UptimeWarnDays: 14, PanelRefresh: 4}
}

func clampInt(v, lo, hi, def int) int {
	if v < lo || v > hi {
		return def
	}
	return v
}

// Normalize deixa tudo dentro de limites seguros (a interface e o arquivo de configuração podem ser editados à mão).
func (p *Prefs) Normalize() {
	d := DefaultPrefs()
	p.WarnDiskPct = clampInt(p.WarnDiskPct, 1, 50, d.WarnDiskPct)
	p.WarnRAMPct = clampInt(p.WarnRAMPct, 50, 99, d.WarnRAMPct)
	p.WarnBatteryPct = clampInt(p.WarnBatteryPct, 5, 60, d.WarnBatteryPct)
	p.WarnTempC = clampInt(p.WarnTempC, 50, 110, d.WarnTempC)
	if p.UptimeWarnDays < 0 || p.UptimeWarnDays > 365 {
		p.UptimeWarnDays = d.UptimeWarnDays
	}
	p.PanelRefresh = clampInt(p.PanelRefresh, 2, 60, d.PanelRefresh)
	var hid []string
	seen := map[string]bool{}
	for _, x := range p.HiddenPages {
		if rePageID.MatchString(x) && x != "settings" && x != "customize" && !seen[x] && len(hid) < 60 {
			seen[x] = true
			hid = append(hid, x)
		}
	}
	p.HiddenPages = hid
	valid := map[string]bool{}
	for _, id := range TrayCardIDs {
		valid[id] = true
	}
	tc := []string{}
	seen = map[string]bool{}
	for _, x := range p.TrayCards {
		if valid[x] && !seen[x] {
			seen[x] = true
			tc = append(tc, x)
		}
	}
	if p.TrayCards == nil { // nunca configurado: padrão; configurado vazio = painel só com o cabeçalho e a recomendação
		tc = d.TrayCards
	}
	p.TrayCards = tc
}
