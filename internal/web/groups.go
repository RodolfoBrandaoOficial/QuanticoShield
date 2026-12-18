// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
package web

import (
	"errors"
	"io/fs"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"quanticobit.com/qbshield/internal/proc"
	"runtime"
	"sort"
	"strings"

	"quanticobit.com/qbshield/internal/core"
	"quanticobit.com/qbshield/internal/tools"
)

// MinGroup: a partir de MinGroup+1 itens contaminados na mesma pasta, eles são agrupados.
const MinGroup = 3

type threatGroup struct {
	Dir      string   `json:"dir"`
	Items    []int    `json:"items"` // índices em Snapshot().Threats
	Count    int      `json:"count"`
	Size     int64    `json:"size"`
	Malware  int      `json:"malware"`
	Engines  []string `json:"engines"`
	Total    int      `json:"total_files"` // arquivos na pasta (limite de varredura abaixo)
	Clean    int      `json:"clean_files"` // arquivos que NÃO estão contaminados
	Partial  bool     `json:"partial"`     // contagem truncada
	Risk     string   `json:"risk"`        // low | high
	CanTrash bool     `json:"can_trash"`
	Why      string   `json:"why,omitempty"` // por que não pode apagar a pasta
}

func realFile(d core.Detection) string {
	if d.File != "" {
		return d.File
	}
	return d.Path
}

// buildGroups agrupa a última varredura por pasta. Determinístico (ordenado), para que o índice
// do grupo enviado pelo cliente corresponda ao mesmo grupo na hora da ação (a pasta é conferida).
func buildGroups(th []core.Detection, count bool) (groups []threatGroup, singles []int) {
	by := map[string][]int{}
	for i, d := range th {
		dir := filepath.Dir(realFile(d))
		by[dir] = append(by[dir], i)
	}
	dirs := make([]string, 0, len(by))
	for d := range by {
		dirs = append(dirs, d)
	}
	sort.Strings(dirs)
	for _, dir := range dirs {
		idx := by[dir]
		if len(idx) <= MinGroup {
			singles = append(singles, idx...)
			continue
		}
		g := threatGroup{Dir: dir, Items: idx, Count: len(idx)}
		eng := map[string]bool{}
		infected := map[string]bool{}
		for _, i := range idx {
			d := th[i]
			g.Size += d.Size
			if d.Severity == core.SevMalware {
				g.Malware++
			}
			eng[d.Engine] = true
			infected[filepath.Clean(realFile(d))] = true
		}
		for e := range eng {
			g.Engines = append(g.Engines, e)
		}
		sort.Strings(g.Engines)
		if count {
			g.Total, g.Partial = countFiles(dir, 20000)
			g.Clean = g.Total - len(infected)
			if g.Clean < 0 {
				g.Clean = 0
			}
		}
		g.Risk = "low"
		if g.Clean > 20 && float64(g.Count) < 0.8*float64(g.Total) {
			g.Risk = "high"
		}
		if err := trashable(dir); err != nil {
			g.Why = err.Error()
		} else {
			g.CanTrash = true
		}
		groups = append(groups, g)
	}
	return
}

func countFiles(dir string, limit int) (n int, partial bool) {
	_ = filepath.WalkDir(dir, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		if !d.IsDir() {
			n++
			if n >= limit {
				partial = true
				return fs.SkipAll
			}
		}
		return nil
	})
	return
}

// trashable: regras extras além de tools.UserDeletable — pastas rasas (/tmp, /var/www, C:\Users) são amplas demais.
func trashable(dir string) error {
	dir = filepath.Clean(dir)
	if err := tools.UserDeletable(dir); err != nil {
		return err
	}
	rest := strings.TrimPrefix(dir, filepath.VolumeName(dir))
	parts := 0
	for _, p := range strings.FieldsFunc(rest, func(r rune) bool { return r == '/' || r == '\\' }) {
		if p != "" {
			parts++
		}
	}
	if parts < 3 {
		return errors.New("pasta muito ampla para apagar inteira — abra e remova subpastas, ou use a quarentena")
	}
	return nil
}

func (s *Server) groupsGet(w http.ResponseWriter, r *http.Request) {
	j := s.App.LastJob()
	if j == nil {
		js(w, 200, map[string]any{"groups": []any{}, "singles": []int{}})
		return
	}
	g, sg := buildGroups(j.Snapshot().Threats, true)
	if g == nil {
		g = []threatGroup{}
	}
	if sg == nil {
		sg = []int{}
	}
	js(w, 200, map[string]any{"groups": g, "singles": sg})
}

// groupAct: ações sobre uma pasta com vários itens contaminados.
//
//	open        abre a pasta no gerenciador de arquivos (só painel local)
//	quarantine  isola todos os itens contaminados da pasta (cópia criptografada, reversível)
//	trash       isola os itens (prova/recuperação) e move a PASTA INTEIRA para a lixeira (só painel local)
func (s *Server) groupAct(w http.ResponseWriter, r *http.Request) {
	var b struct {
		Index       int    `json:"index"`
		Dir         string `json:"dir"`
		Action      string `json:"action"`
		Confirm     bool   `json:"confirm"`
		ConfirmName string `json:"confirm_name"`
	}
	if readJSON(r, &b) != nil {
		fail(w, 400, "json inválido")
		return
	}
	j := s.App.LastJob()
	if j == nil {
		fail(w, 404, "nenhuma varredura")
		return
	}
	th := j.Snapshot().Threats
	groups, _ := buildGroups(th, true)
	if b.Index < 0 || b.Index >= len(groups) || groups[b.Index].Dir != b.Dir {
		fail(w, 409, "a lista mudou; atualize a página e tente de novo")
		return
	}
	g := groups[b.Index]
	switch b.Action {
	case "open":
		if !s.localOnly(w) {
			return
		}
		if err := openFolder(g.Dir); err != nil {
			fail(w, 500, err.Error())
			return
		}
		js(w, 200, map[string]bool{"ok": true})
	case "quarantine":
		n := 0
		for _, i := range g.Items {
			if s.App.Quarantine(th[i]) == nil {
				n++
			}
		}
		s.App.Log("warn", "quarentena", "pasta inteira isolada: "+g.Dir)
		js(w, 200, map[string]int{"isolados": n})
	case "trash":
		if !s.localOnly(w) {
			return
		}
		if !g.CanTrash {
			fail(w, 400, "recusado: "+g.Why)
			return
		}
		if !b.Confirm {
			fail(w, 400, "confirmação necessária")
			return
		}
		if g.Risk == "high" && b.ConfirmName != filepath.Base(g.Dir) {
			fail(w, 400, "pasta com muitos arquivos limpos: digite o nome da pasta para confirmar")
			return
		}
		// 1) guarda os itens contaminados na quarentena (cópia criptografada) — dá para restaurar;
		n := 0
		for _, i := range g.Items {
			if s.App.Quarantine(th[i]) == nil {
				n++
			}
		}
		// 2) o que sobrou (arquivos limpos) e a pasta vão para a lixeira.
		dest, err := tools.Trash(g.Dir)
		if err != nil {
			fail(w, 500, "itens isolados ("+itoa(n)+"), mas a pasta não pôde ir à lixeira: "+err.Error())
			return
		}
		s.App.Log("warn", "quarentena", "pasta inteira movida para a lixeira: "+g.Dir)
		js(w, 200, map[string]any{"isolados": n, "lixeira": dest})
	default:
		fail(w, 400, "ação desconhecida")
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	s := ""
	for n > 0 {
		s = string(rune('0'+n%10)) + s
		n /= 10
	}
	return s
}

func openFolder(dir string) error {
	if st, err := os.Stat(dir); err != nil || !st.IsDir() {
		return errors.New("pasta não existe mais")
	}
	var c *exec.Cmd
	switch runtime.GOOS {
	case "darwin":
		c = proc.Command("open", dir)
	case "windows":
		c = proc.Command("explorer", dir)
	default:
		c = proc.Command("xdg-open", dir)
	}
	return c.Start()
}
