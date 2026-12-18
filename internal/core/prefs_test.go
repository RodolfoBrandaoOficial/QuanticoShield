// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
package core

import "testing"

func TestPrefsNormalize(t *testing.T) {
	p := DefaultPrefs()
	p.HiddenPages = []string{"settings", "customize", "space", "../x", "space", "Bad Id", "perf"}
	p.WarnDiskPct, p.WarnRAMPct, p.WarnBatteryPct, p.WarnTempC = -5, 1000, 0, 5
	p.UptimeWarnDays, p.PanelRefresh = 99999, 0
	p.TrayCards = []string{"disk", "disk", "bogus", "memory"}
	p.Normalize()
	for _, h := range p.HiddenPages {
		if h == "settings" || h == "customize" || h == "../x" || h == "Bad Id" {
			t.Errorf("página não permitida ficou escondida: %q", h)
		}
	}
	if len(p.HiddenPages) != 2 {
		t.Errorf("esperava space+perf sem duplicar: %v", p.HiddenPages)
	}
	if p.WarnDiskPct < 1 || p.WarnRAMPct > 99 || p.WarnBatteryPct < 5 || p.WarnTempC < 50 || p.UptimeWarnDays > 365 || p.PanelRefresh < 2 {
		t.Errorf("limites não ajustados: %+v", p)
	}
	if len(p.TrayCards) != 2 || p.TrayCards[0] != "disk" || p.TrayCards[1] != "memory" {
		t.Errorf("cartões: %v", p.TrayCards)
	}
	p.TrayCards = []string{}
	p.Normalize()
	if p.TrayCards == nil || len(p.TrayCards) != 0 {
		t.Errorf("lista vazia deve continuar vazia: %v", p.TrayCards)
	}
	p.TrayCards = nil
	p.Normalize()
	if len(p.TrayCards) == 0 {
		t.Errorf("nil deve voltar ao padrão")
	}
}

func TestSourceKeyFile(t *testing.T) {
	t.Setenv("QBSHIELD_HOME", t.TempDir())
	t.Setenv("ABUSECH_AUTH_KEY", "")
	src := Source{Name: "x", KeyEnv: "ABUSECH_AUTH_KEY"}
	if SourceKey(src) != "" {
		t.Fatal("sem chave deveria vir vazio")
	}
	if SetSourceKey("ABUSECH_AUTH_KEY", "abc 123") == nil || SetSourceKey("ABUSECH_AUTH_KEY", "") == nil {
		t.Error("chave com espaço/vazia deveria ser recusada")
	}
	if err := SetSourceKey("ABUSECH_AUTH_KEY", "segredo123"); err != nil {
		t.Fatal(err)
	}
	if SourceKey(src) != "segredo123" {
		t.Errorf("chave do arquivo: %q", SourceKey(src))
	}
	t.Setenv("ABUSECH_AUTH_KEY", "doambiente")
	if SourceKey(src) != "doambiente" {
		t.Error("variável de ambiente deve ter prioridade")
	}
}
