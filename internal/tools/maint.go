// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package tools

import (
	"errors"
	"runtime"
	"time"
)

type Task struct {
	ID        string `json:"id"`
	Name      string `json:"name"`
	Desc      string `json:"desc"`
	NeedsRoot bool   `json:"needs_root"`
	cmd       []string
}

// MaintTasks é uma lista FIXA de comandos; o cliente só escolhe o ID.
func MaintTasks() []Task {
	var t []Task
	switch runtime.GOOS {
	case "darwin":
		t = []Task{
			{ID: "dns", Name: "Limpar cache de DNS", Desc: "Reinicia o resolvedor de nomes", NeedsRoot: true, cmd: []string{"sh", "-c", "dscacheutil -flushcache && killall -HUP mDNSResponder"}},
			{ID: "spotlight", Name: "Reindexar Spotlight", Desc: "Recria o índice de busca (demora)", NeedsRoot: true, cmd: []string{"mdutil", "-E", "/"}},
			{ID: "periodic", Name: "Rodar scripts periódicos", Desc: "daily, weekly e monthly", NeedsRoot: true, cmd: []string{"periodic", "daily", "weekly", "monthly"}},
			{ID: "launchservices", Name: "Reconstruir Launch Services", Desc: "Corrige o menu 'Abrir com'", cmd: []string{"/System/Library/Frameworks/CoreServices.framework/Frameworks/LaunchServices.framework/Support/lsregister", "-kill", "-r", "-domain", "local", "-domain", "user"}},
		}
	case "windows":
		t = []Task{
			{ID: "dns", Name: "Limpar cache de DNS", Desc: "ipconfig /flushdns", cmd: []string{"ipconfig", "/flushdns"}},
			{ID: "sfc", Name: "Verificar arquivos do sistema", Desc: "sfc /scannow (administrador, demora)", NeedsRoot: true, cmd: []string{"sfc", "/scannow"}},
			{ID: "dism", Name: "Verificar imagem do Windows", Desc: "DISM /CheckHealth", NeedsRoot: true, cmd: []string{"DISM", "/Online", "/Cleanup-Image", "/CheckHealth"}},
		}
	default:
		t = []Task{
			{ID: "journal", Name: "Reduzir logs do systemd", Desc: "Mantém só 200 MB / 14 dias", NeedsRoot: true, cmd: []string{"journalctl", "--vacuum-size=200M", "--vacuum-time=14d"}},
			{ID: "aptclean", Name: "Limpar cache do apt", Desc: "apt-get clean", NeedsRoot: true, cmd: []string{"apt-get", "clean"}},
			{ID: "autoremove", Name: "Simular remoção de pacotes órfãos", Desc: "apt-get -s autoremove (só mostra)", cmd: []string{"apt-get", "-s", "autoremove"}},
			{ID: "fstrim", Name: "TRIM em SSDs", Desc: "fstrim -av", NeedsRoot: true, cmd: []string{"fstrim", "-av"}},
			{ID: "dns", Name: "Limpar cache de DNS", Desc: "resolvectl flush-caches", NeedsRoot: true, cmd: []string{"resolvectl", "flush-caches"}},
		}
	}
	return t
}

func RunMaint(id string) (string, error) {
	for _, t := range MaintTasks() {
		if t.ID != id {
			continue
		}
		if t.NeedsRoot && !isRoot() && runtime.GOOS != "windows" {
			return "", errors.New("precisa de administrador (rode com sudo)")
		}
		if !has(t.cmd[0]) && t.cmd[0][0] != '/' {
			return "", errors.New("comando indisponível neste sistema: " + t.cmd[0])
		}
		out, err := run(15*time.Minute, t.cmd[0], t.cmd[1:]...)
		return trunc(out, 6000), err
	}
	return "", errors.New("tarefa desconhecida")
}
