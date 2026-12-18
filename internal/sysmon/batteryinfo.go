// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package sysmon

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strconv"
	"strings"
	"time"
)

// BatteryDetail: saúde da bateria (desgaste, ciclos, temperatura, tempo restante). Campos que o sistema
// não informa ficam em -1 (ou 0 no caso de percentuais) e a tela os esconde.
type BatteryDetail struct {
	Present     bool    `json:"present"`
	Percent     int     `json:"percent"`
	Charging    bool    `json:"charging"`
	Full        bool    `json:"full"`
	OnAC        bool    `json:"on_ac"`
	HealthPct   float64 `json:"health_pct"`   // capacidade atual / de fábrica (0 = desconhecido)
	Cycles      int     `json:"cycles"`       // -1 = desconhecido
	TempC       float64 `json:"temp_c"`       // 0 = desconhecida
	MinutesLeft int     `json:"minutes_left"` // -1 = desconhecido
	DesignMWh   int     `json:"design_mwh"`
	FullMWh     int     `json:"full_mwh"`
	Verdict     string  `json:"verdict"` // Ótima | Boa | Desgastada | Trocar em breve | ""
}

func verdictFor(h float64) string {
	switch {
	case h <= 0:
		return ""
	case h >= 90:
		return "Ótima"
	case h >= 80:
		return "Boa"
	case h >= 70:
		return "Desgastada"
	}
	return "Trocar em breve"
}

func readFloatFile(p string) (float64, bool) {
	b, err := os.ReadFile(p)
	if err != nil {
		return 0, false
	}
	v, err := strconv.ParseFloat(strings.TrimSpace(string(b)), 64)
	return v, err == nil
}

var reIoregNum = regexp.MustCompile(`"([A-Za-z]+)"\s*=\s*(-?\d+)`)

func GetBatteryDetail() BatteryDetail {
	d := BatteryDetail{Cycles: -1, MinutesLeft: -1}
	switch runtime.GOOS {
	case "linux":
		ms, _ := filepath.Glob("/sys/class/power_supply/BAT*")
		if len(ms) == 0 {
			return d
		}
		p := ms[0]
		cap, ok := readFloatFile(p + "/capacity")
		if !ok {
			return d
		}
		d.Present, d.Percent = true, clampPct(int(cap))
		st, _ := os.ReadFile(p + "/status")
		s := strings.ToLower(strings.TrimSpace(string(st)))
		d.Charging, d.Full = s == "charging", s == "full" || cap >= 100
		d.OnAC = d.Charging || d.Full || s == "not charging"
		if v, ok := readFloatFile(p + "/cycle_count"); ok && v > 0 {
			d.Cycles = int(v)
		}
		if v, ok := readFloatFile(p + "/temp"); ok && v > 0 {
			d.TempC = v / 10
		}
		full, d1 := 0.0, 0.0
		var nowV, rate float64
		if v, ok := readFloatFile(p + "/energy_full"); ok {
			full, _ = v, 0
			d1, _ = readFloatFile(p + "/energy_full_design")
			nowV, _ = readFloatFile(p + "/energy_now")
			rate, _ = readFloatFile(p + "/power_now")
		} else if v, ok := readFloatFile(p + "/charge_full"); ok {
			full = v
			d1, _ = readFloatFile(p + "/charge_full_design")
			nowV, _ = readFloatFile(p + "/charge_now")
			rate, _ = readFloatFile(p + "/current_now")
		}
		if full > 0 && d1 > 0 {
			d.HealthPct = 100 * full / d1
			d.FullMWh, d.DesignMWh = int(full/1000), int(d1/1000)
		}
		if rate > 0 && !d.OnAC && nowV > 0 {
			d.MinutesLeft = int(nowV / rate * 60)
		}
	case "darwin":
		out := run(6*time.Second, "ioreg", "-rn", "AppleSmartBattery")
		if !strings.Contains(out, "AppleSmartBattery") {
			return d
		}
		kv := map[string]int{}
		for _, m := range reIoregNum.FindAllStringSubmatch(out, -1) {
			if _, seen := kv[m[1]]; !seen { // a primeira ocorrência é a do nível mais alto
				n, _ := strconv.Atoi(m[2])
				kv[m[1]] = n
			}
		}
		yes := func(k string) bool { return strings.Contains(out, `"`+k+`" = Yes`) }
		d.Present = true
		cur, mx := kv["CurrentCapacity"], kv["MaxCapacity"]
		if mx > 0 && mx <= 100 { // Apple Silicon: já vem em %
			d.Percent = clampPct(cur)
		} else if mx > 0 {
			d.Percent = clampPct(100 * cur / mx)
		}
		d.Charging, d.OnAC = yes("IsCharging"), yes("ExternalConnected")
		d.Full = yes("FullyCharged") || d.Percent >= 100
		if v, ok := kv["CycleCount"]; ok {
			d.Cycles = v
		}
		if v := kv["Temperature"]; v > 0 {
			d.TempC = float64(v) / 100
		}
		if v, ok := kv["TimeRemaining"]; ok && v > 0 && v < 6000 {
			d.MinutesLeft = v
		}
		dc, raw := kv["DesignCapacity"], kv["AppleRawMaxCapacity"]
		if raw == 0 {
			raw = kv["NominalChargeCapacity"]
		}
		if dc > 0 && raw > 0 {
			d.HealthPct = 100 * float64(raw) / float64(dc)
			d.FullMWh, d.DesignMWh = raw, dc // mAh no macOS; a tela mostra como capacidade
		} else if mx > 0 && mx <= 100 {
			d.HealthPct = float64(mx)
		}
	case "windows":
		out := strings.TrimSpace(run(20*time.Second, "powershell", "-NoProfile", "-Command",
			`$b=Get-CimInstance Win32_Battery | Select-Object -First 1; if(-not $b){exit}
$f=(Get-CimInstance -Namespace root\wmi -ClassName BatteryFullChargedCapacity -ErrorAction SilentlyContinue | Select-Object -First 1).FullChargedCapacity
$d=(Get-CimInstance -Namespace root\wmi -ClassName BatteryStaticData -ErrorAction SilentlyContinue | Select-Object -First 1).DesignedCapacity
$c=(Get-CimInstance -Namespace root\wmi -ClassName BatteryCycleCount -ErrorAction SilentlyContinue | Select-Object -First 1).CycleCount
@{pct=$b.EstimatedChargeRemaining;st=$b.BatteryStatus;run=$b.EstimatedRunTime;full=$f;design=$d;cycles=$c} | ConvertTo-Json -Compress`))
		if out == "" {
			return d
		}
		var j struct {
			Pct, St, Run, Full, Design, Cycles *float64
		}
		if json.Unmarshal([]byte(out), &j) != nil || j.Pct == nil {
			return d
		}
		d.Present, d.Percent = true, clampPct(int(*j.Pct))
		if j.St != nil {
			st := int(*j.St)
			d.Charging = st == 6 || st == 7 || st == 8 || st == 9
			d.Full = st == 3 || d.Percent >= 100
			d.OnAC = d.Charging || st == 2 || st == 3
		}
		if j.Run != nil && *j.Run > 0 && *j.Run < 71582788 && !d.OnAC {
			d.MinutesLeft = int(*j.Run)
		}
		if j.Cycles != nil && *j.Cycles > 0 {
			d.Cycles = int(*j.Cycles)
		}
		if j.Full != nil && j.Design != nil && *j.Design > 0 && *j.Full > 0 {
			d.HealthPct = 100 * *j.Full / *j.Design
			d.FullMWh, d.DesignMWh = int(*j.Full), int(*j.Design)
		}
	}
	if d.HealthPct > 100 {
		d.HealthPct = 100
	}
	d.Verdict = verdictFor(d.HealthPct)
	return d
}
