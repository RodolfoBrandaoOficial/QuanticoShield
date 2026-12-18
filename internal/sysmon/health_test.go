// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
package sysmon

import (
	"testing"
	"time"
)

func TestGetHealthSane(t *testing.T) {
	h := GetHealth()
	time.Sleep(1100 * time.Millisecond)
	h = GetHealth()
	if h.Model == "" {
		t.Error("modelo/host vazio")
	}
	if h.Battery.Present && (h.Battery.Percent < 0 || h.Battery.Percent > 100) {
		t.Errorf("bateria fora de 0-100: %+v", h.Battery)
	}
	if h.TempC < 0 || h.TempC > 150 || h.NetUpBps < 0 || h.NetDownBps < 0 {
		t.Errorf("valores absurdos: %+v", h)
	}
}

func TestClampPct(t *testing.T) {
	if clampPct(-3) != 0 || clampPct(250) != 100 || clampPct(55) != 55 {
		t.Error("clampPct")
	}
}
