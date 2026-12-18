// QuanticoBit.com — feito por Rodolfo Brandão · disponibilizado gratuitamente
//
// Package insights é o "Assistente" do QuanticoShield. NÃO usa inteligência artificial nem envia dados para
// fora: é um motor de regras + estatística simples (pontuação ponderada, comparação com a análise
// anterior e regressão linear para prever o enchimento do disco). Tudo é calculado localmente.
package insights

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"sync"
	"time"

	"quanticobit.com/qbshield/internal/core"
)

type Input struct {
	AuditCrit, AuditWarn int
	AuditTime            time.Time
	Threats              int
	Realtime             bool
	LastUpdate           time.Time
	LastScan             time.Time
	Quarantined          int
	TwoFA                bool
	JunkBytes            int64
	StartupUser          int
	RiskyExt             int
	DiskTotal, DiskFree  uint64
	CPU, RAM             float64
}

type Rec struct {
	Level  string `json:"level"` // crit | warn | info | ok
	Title  string `json:"title"`
	Why    string `json:"why"`
	Action string `json:"action"` // página do painel
	Impact int    `json:"impact"` // pontos recuperáveis no score
}

type Snapshot struct {
	Time     time.Time `json:"time"`
	Score    int       `json:"score"`
	Junk     int64     `json:"junk"`
	DiskUsed int64     `json:"disk_used"`
	Crit     int       `json:"crit"`
	Warn     int       `json:"warn"`
}

type Report struct {
	Score    int        `json:"score"`
	Grade    string     `json:"grade"`
	Summary  string     `json:"summary"`
	Recs     []Rec      `json:"recs"`
	Compare  []string   `json:"compare"`
	Forecast string     `json:"forecast"`
	History  []Snapshot `json:"history"`
	Method   string     `json:"method"`
}

func days(t time.Time) int {
	if t.IsZero() || t.Year() < 2000 {
		return -1
	}
	return int(time.Since(t).Hours() / 24)
}

// Analyze aplica as regras. Cada regra desconta pontos do score e gera uma recomendação.
func Analyze(in Input, prev []Snapshot) Report {
	score := 100
	var recs []Rec
	add := func(level string, pts int, title, why, action string) {
		score -= pts
		recs = append(recs, Rec{Level: level, Title: title, Why: why, Action: action, Impact: pts})
	}
	if in.Threats > 0 {
		add("crit", 40, fmt.Sprintf("%d ameaça(s) detectada(s) na última varredura", in.Threats), "Malware confirmado ou suspeito precisa ser isolado e investigado.", "scan")
	}
	if in.AuditCrit > 0 {
		p := 12 + 4*in.AuditCrit
		if p > 35 {
			p = 35
		}
		add("crit", p, fmt.Sprintf("%d achado(s) CRÍTICO(s) na auditoria", in.AuditCrit), "Reverse shell, processo em /tmp, túnel SSH reverso ou persistência suspeita. Revise a aba Auditoria.", "audit")
	}
	if in.AuditWarn > 0 {
		p := in.AuditWarn
		if p > 10 {
			p = 10
		}
		add("warn", p, fmt.Sprintf("%d aviso(s) na auditoria", in.AuditWarn), "Configurações fracas ou itens incomuns (ex.: login root por SSH, portas abertas).", "audit")
	}
	if d := days(in.AuditTime); d < 0 {
		add("warn", 8, "A auditoria do sistema nunca foi executada", "Sem ela não há como saber de túneis SSH, mineradores e persistência.", "audit")
	} else if d > 7 {
		add("info", 4, fmt.Sprintf("A última auditoria tem %d dias", d), "Rode de novo: sistemas mudam o tempo todo.", "audit")
	}
	if !in.Realtime {
		add("warn", 10, "Proteção em tempo real desligada", "Arquivos novos em pastas sensíveis não estão sendo verificados.", "realtime")
	}
	if d := days(in.LastUpdate); d < 0 {
		add("warn", 10, "As bases de vírus nunca foram atualizadas", "Sem bases atualizadas a detecção fica limitada.", "update")
	} else if d > 3 {
		pts := 4
		if d > 14 {
			pts = 10
		}
		add("info", pts, fmt.Sprintf("Bases de vírus com %d dias", d), "Novas ameaças surgem diariamente.", "update")
	}
	if d := days(in.LastScan); d < 0 {
		add("info", 5, "Nenhuma varredura de arquivos feita ainda", "Rode uma varredura rápida para ter uma linha de base.", "scan")
	} else if d > 14 {
		add("info", 4, fmt.Sprintf("Última varredura há %d dias", d), "Uma varredura rápida leva poucos minutos.", "scan")
	}
	if !in.TwoFA {
		add("warn", 6, "Autenticação em dois fatores (2FA) desligada", "Quem obtiver o link com token entra no painel. O 2FA exige também o código do celular.", "settings")
	}
	if in.RiskyExt > 0 {
		add("warn", 3+in.RiskyExt, fmt.Sprintf("%d extensão(ões) de navegador com permissões amplas", in.RiskyExt), "Extensões que leem todos os sites/cookies são alvo comum de abuso.", "ext")
	}
	if in.DiskTotal > 0 {
		freePct := 100 * float64(in.DiskFree) / float64(in.DiskTotal)
		switch {
		case freePct < 5:
			add("crit", 10, fmt.Sprintf("Disco quase cheio (%.0f%% livre)", freePct), "Abaixo de 5% o sistema fica lento e pode falhar ao gravar.", "space")
		case freePct < 15:
			add("warn", 5, fmt.Sprintf("Pouco espaço livre (%.0f%%)", freePct), "Use a Lupa de Espaço e o Fundo do Baú para achar o que ocupa mais.", "space")
		}
	}
	if in.JunkBytes > 1<<30 {
		add("info", 3, fmt.Sprintf("%s de lixo recuperável", hb(in.JunkBytes)), "Caches e temporários que podem ser limpos com segurança.", "clean_sistema")
	}
	if in.StartupUser > 12 {
		add("info", 3, fmt.Sprintf("%d itens iniciam com o sistema", in.StartupUser), "Muitos itens de inicialização deixam o boot e o uso mais lentos.", "startup")
	}
	if in.CPU > 90 || in.RAM > 92 {
		add("info", 3, "Uso de CPU/memória muito alto agora", "Veja os processos na aba Auditoria; mineradores costumam aparecer assim.", "audit")
	}
	if score < 0 {
		score = 0
	}
	sort.SliceStable(recs, func(i, j int) bool {
		rank := map[string]int{"crit": 0, "warn": 1, "info": 2}
		if rank[recs[i].Level] != rank[recs[j].Level] {
			return rank[recs[i].Level] < rank[recs[j].Level]
		}
		return recs[i].Impact > recs[j].Impact
	})
	if len(recs) == 0 {
		recs = append(recs, Rec{Level: "ok", Title: "Tudo em ordem", Why: "Nenhuma regra de risco foi acionada.", Action: "smart"})
	}
	r := Report{Score: score, Recs: recs, Method: "Motor de regras e estatística local — sem IA e sem enviar dados para fora."}
	switch {
	case score >= 90:
		r.Grade, r.Summary = "Excelente", "Seu sistema está em ótimo estado."
	case score >= 75:
		r.Grade, r.Summary = "Bom", "Poucos pontos de atenção."
	case score >= 50:
		r.Grade, r.Summary = "Atenção", "Há itens que merecem revisão hoje."
	default:
		r.Grade, r.Summary = "Crítico", "Há riscos importantes: resolva os itens em vermelho primeiro."
	}
	cur := Snapshot{Time: time.Now(), Score: score, Junk: in.JunkBytes, DiskUsed: int64(in.DiskTotal) - int64(in.DiskFree), Crit: in.AuditCrit, Warn: in.AuditWarn}
	r.Compare = compare(prev, cur)
	r.Forecast = forecast(append(append([]Snapshot{}, prev...), cur), in.DiskTotal)
	r.History = append(prev, cur)
	if len(r.History) > 60 {
		r.History = r.History[len(r.History)-60:]
	}
	return r
}

func hb(n int64) string {
	f := float64(n)
	for _, u := range []string{"B", "KB", "MB", "GB"} {
		if f < 1024 {
			return fmt.Sprintf("%.1f %s", f, u)
		}
		f /= 1024
	}
	return fmt.Sprintf("%.1f TB", f)
}

func compare(prev []Snapshot, cur Snapshot) []string {
	if len(prev) == 0 {
		return []string{"Primeira análise: a partir da próxima, mostro o que mudou."}
	}
	p := prev[len(prev)-1]
	var out []string
	ago := time.Since(p.Time).Round(time.Minute)
	if ago < time.Minute {
		out = append(out, "Comparado à análise de agora há pouco:")
	} else if ago < 48*time.Hour {
		out = append(out, fmt.Sprintf("Comparado à análise de %.0f h atrás:", ago.Hours()))
	} else {
		out = append(out, fmt.Sprintf("Comparado à análise de %d dias atrás:", int(ago.Hours()/24)))
	}
	switch d := cur.Score - p.Score; {
	case d > 0:
		out = append(out, fmt.Sprintf("▲ saúde subiu %d ponto(s) (%d → %d)", d, p.Score, cur.Score))
	case d < 0:
		out = append(out, fmt.Sprintf("▼ saúde caiu %d ponto(s) (%d → %d)", -d, p.Score, cur.Score))
	default:
		out = append(out, "= saúde estável em "+fmt.Sprint(cur.Score))
	}
	if cur.Crit != p.Crit {
		out = append(out, fmt.Sprintf("achados críticos: %d → %d", p.Crit, cur.Crit))
	}
	if d := cur.DiskUsed - p.DiskUsed; p.DiskUsed > 0 && (d > 100<<20 || d < -100<<20) {
		sign := "+"
		if d < 0 {
			sign, d = "−", -d
		}
		out = append(out, "disco: "+sign+hb(d)+" em uso")
	}
	if d := cur.Junk - p.Junk; d > 200<<20 {
		out = append(out, "lixo recuperável cresceu "+hb(d))
	}
	return out
}

// forecast: regressão linear do espaço usado ao longo do tempo (mínimos quadrados) → dias até encher.
func forecast(h []Snapshot, total uint64) string {
	var pts []Snapshot
	for _, s := range h {
		if s.DiskUsed > 0 {
			pts = append(pts, s)
		}
	}
	if total == 0 || len(pts) < 3 {
		return "Previsão de disco: preciso de pelo menos 3 análises em dias diferentes."
	}
	t0 := pts[0].Time
	span := pts[len(pts)-1].Time.Sub(t0).Hours() / 24
	if span < 1 {
		return "Previsão de disco: aguarde pelo menos 1 dia de histórico."
	}
	var sx, sy, sxx, sxy float64
	n := float64(len(pts))
	for _, p := range pts {
		x := p.Time.Sub(t0).Hours() / 24
		y := float64(p.DiskUsed)
		sx += x
		sy += y
		sxx += x * x
		sxy += x * y
	}
	den := n*sxx - sx*sx
	if den == 0 {
		return "Previsão de disco: dados insuficientes."
	}
	slope := (n*sxy - sx*sy) / den // bytes por dia
	if slope <= 1<<20 {
		return "Previsão de disco: uso estável ou diminuindo — sem risco de encher."
	}
	last := float64(pts[len(pts)-1].DiskUsed)
	left := (float64(total) - last) / slope
	if left < 0 {
		left = 0
	}
	return fmt.Sprintf("Previsão de disco: crescendo ~%s/dia; no ritmo atual enche em ~%d dias.", hb(int64(slope)), int(left))
}

var mu sync.Mutex

func histPath() string { return filepath.Join(core.Home(), "insights.json") }

func LoadHistory() []Snapshot {
	mu.Lock()
	defer mu.Unlock()
	var h []Snapshot
	if b, err := os.ReadFile(histPath()); err == nil {
		_ = json.Unmarshal(b, &h)
	}
	return h
}

// Save grava o snapshot (no máximo 1 a cada 6 h, 90 itens).
func Save(h []Snapshot) {
	mu.Lock()
	defer mu.Unlock()
	if len(h) == 0 {
		return
	}
	if n := len(h); n >= 2 && h[n-1].Time.Sub(h[n-2].Time) < 6*time.Hour {
		h = append(h[:n-2], h[n-1])
	}
	if len(h) > 90 {
		h = h[len(h)-90:]
	}
	_ = os.MkdirAll(core.Home(), 0o700)
	b, _ := json.Marshal(h)
	_ = os.WriteFile(histPath(), b, 0o600)
}
