// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package insights

import (
	"strings"
	"testing"
	"time"
)

func TestScoreAndRecs(t *testing.T) {
	good := Analyze(Input{Realtime: true, TwoFA: true, AuditTime: time.Now(), LastUpdate: time.Now(), LastScan: time.Now(), DiskTotal: 100 << 30, DiskFree: 50 << 30}, nil)
	if good.Score != 100 || good.Recs[0].Level != "ok" {
		t.Fatalf("esperava 100: %+v", good)
	}
	bad := Analyze(Input{Threats: 2, AuditCrit: 3, Realtime: false, DiskTotal: 100 << 30, DiskFree: 2 << 30}, nil)
	if bad.Score > 30 || bad.Grade != "Crítico" || bad.Recs[0].Level != "crit" {
		t.Fatalf("esperava crítico: %+v", bad)
	}
	if bad.Score < 0 {
		t.Fatal("score negativo")
	}
}

func TestForecast(t *testing.T) {
	now := time.Now()
	var h []Snapshot
	for i := 0; i < 5; i++ { // +1 GB por dia
		h = append(h, Snapshot{Time: now.AddDate(0, 0, i-5), DiskUsed: int64(50+i) << 30})
	}
	f := forecast(h, 100<<30)
	if !strings.Contains(f, "enche em ~46 dias") {
		t.Fatal(f)
	}
	t.Log(f)
	if got := forecast(h[:2], 100<<30); got == f {
		t.Fatal("com 2 pontos não deve prever")
	}
}

func TestCompare(t *testing.T) {
	c := compare([]Snapshot{{Time: time.Now().Add(-2 * time.Hour), Score: 60, DiskUsed: 10 << 30}}, Snapshot{Time: time.Now(), Score: 80, DiskUsed: 12 << 30})
	if len(c) < 3 {
		t.Fatalf("%v", c)
	}
}
