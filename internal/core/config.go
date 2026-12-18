// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package core

import (
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

type Config struct {
	RealtimeEnabled  bool     `json:"realtime_enabled"`
	RealtimePaths    []string `json:"realtime_paths"`
	RealtimeSeconds  int      `json:"realtime_interval_seconds"`
	AutoQuarantine   bool     `json:"auto_quarantine"`
	Exclusions       []string `json:"exclusions"`
	MaxFileMB        int      `json:"max_file_mb"`
	YaraMaxMB        int      `json:"yara_max_mb"`
	ScanArchives     bool     `json:"scan_archives"`
	NetMonitor       bool     `json:"net_monitor"`
	NetSeconds       int      `json:"net_interval_seconds"`
	AutoUpdateHours  int      `json:"auto_update_hours"`
	WebAddr          string   `json:"web_addr"`
	RemoteAddr       string   `json:"remote_addr"`        // vazio = desligado; ex.: 0.0.0.0:8766 (HTTPS + token)
	RemoteAllowCIDRs []string `json:"remote_allow_cidrs"` // vazio = qualquer IP com token válido
	RemoteTLSCert    string   `json:"remote_tls_cert"`    // opcional; padrão: certificado autoassinado em <home>/tls
	RemoteTLSKey     string   `json:"remote_tls_key"`
	HeuristicsOn     bool     `json:"heuristics"`
	AutoUpdateApp    bool     `json:"auto_update_app"` // o serviço baixa e instala versões novas do QuanticoShield (SHA-256 verificado)
	UpdateRepo       string   `json:"update_repo"`     // dono/repositório no GitHub com os Releases
	UpdatePubKey     string   `json:"update_pubkey"`   // chave pública Ed25519 (base64) opcional: exige SHA256SUMS.sig válido
	AllowIPs         []string `json:"allow_ips"`
	AllowProcesses   []string `json:"allow_outbound_processes"`
	AllowListenPorts []int    `json:"allow_listen_ports"`
	Prefs            Prefs    `json:"prefs"` // personalização da interface e dos limites de alerta
}

// Home devolve a pasta de dados (QBSHIELD_HOME, /var/lib/qbshield para root, ou a pasta de config do usuário).
func Home() string {
	if h := os.Getenv("QBSHIELD_HOME"); h != "" {
		return h
	}
	if runtime.GOOS != "windows" && os.Geteuid() == 0 {
		return "/var/lib/qbshield"
	}
	if runtime.GOOS == "windows" && os.Getenv("ProgramData") != "" && isWinAdmin() {
		return filepath.Join(os.Getenv("ProgramData"), "QBShield")
	}
	if d, err := os.UserConfigDir(); err == nil {
		return filepath.Join(d, "qbshield")
	}
	return filepath.Join(os.TempDir(), "qbshield")
}

func isWinAdmin() bool {
	f, err := os.Open(`\\.\PHYSICALDRIVE0`)
	if err != nil {
		return false
	}
	f.Close()
	return true
}

func Dir(sub ...string) string {
	p := filepath.Join(append([]string{Home()}, sub...)...)
	_ = os.MkdirAll(p, 0o700)
	return p
}

func DefaultRealtimePaths() []string {
	var c []string
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		c = []string{os.Getenv("TEMP"), filepath.Join(home, "Downloads"), filepath.Join(home, "Desktop"), filepath.Join(os.Getenv("APPDATA"), `Microsoft\Windows\Start Menu\Programs\Startup`)}
	default:
		c = []string{"/tmp", "/var/tmp", "/dev/shm", "/www/wwwroot", "/var/www", "/srv/www", filepath.Join(home, "Downloads")}
	}
	var out []string
	for _, p := range c {
		if p == "" {
			continue
		}
		if st, err := os.Stat(p); err == nil && st.IsDir() {
			out = append(out, p)
		}
	}
	return out
}

var reUpdRepo = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,60}/[A-Za-z0-9_.-]{1,100}$`)

func DefaultConfig() *Config {
	return &Config{
		RealtimeEnabled: true, RealtimePaths: DefaultRealtimePaths(), RealtimeSeconds: 5,
		AutoQuarantine: false, MaxFileMB: 64, YaraMaxMB: 10, ScanArchives: true,
		NetMonitor: true, NetSeconds: 30, AutoUpdateHours: 6, AutoUpdateApp: true,
		WebAddr: "127.0.0.1:8765", HeuristicsOn: true, UpdateRepo: "RodolfoBrandaoOficial/QuanticoShield",
		Prefs: DefaultPrefs(),
	}
}

func configPath() string { return filepath.Join(Dir(), "config.json") }

func LoadConfig() (*Config, error) {
	c := DefaultConfig()
	b, err := os.ReadFile(configPath())
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(b, c); err != nil {
		return DefaultConfig(), err
	}
	return c, c.Validate()
}

// Validate impõe limites seguros. O painel web só pode escutar em loopback.
func (c *Config) Validate() error {
	c.Prefs.Normalize()
	host, _, err := net.SplitHostPort(c.WebAddr)
	if err != nil {
		c.WebAddr = "127.0.0.1:8765"
		return errors.New("web_addr inválido; usando 127.0.0.1:8765")
	}
	if ip := net.ParseIP(host); ip == nil || !ip.IsLoopback() {
		c.WebAddr = "127.0.0.1:8765"
		return errors.New("web_addr precisa ser loopback (127.0.0.1); corrigido")
	}
	// versões antigas gravaram o endereço provisório do repositório no config.json: migra para o oficial.
	if r := strings.ToLower(c.UpdateRepo); r == "rodolfobrandaoficial/qbshield" || r == "rodolfobrandaooficial/qbshield" {
		c.UpdateRepo = "RodolfoBrandaoOficial/QuanticoShield"
	}
	if !reUpdRepo.MatchString(c.UpdateRepo) {
		c.UpdateRepo = "RodolfoBrandaoOficial/QuanticoShield"
	}
	if c.RemoteAddr != "" {
		if _, _, err := net.SplitHostPort(c.RemoteAddr); err != nil {
			c.RemoteAddr = ""
			return errors.New("remote_addr inválido; acesso remoto desligado")
		}
	}
	var cidrs []string
	for _, x := range c.RemoteAllowCIDRs {
		if _, _, err := net.ParseCIDR(x); err == nil {
			cidrs = append(cidrs, x)
		} else if ip := net.ParseIP(x); ip != nil {
			cidrs = append(cidrs, x)
		}
	}
	c.RemoteAllowCIDRs = cidrs
	if c.MaxFileMB < 1 || c.MaxFileMB > 1024 {
		c.MaxFileMB = 64
	}
	if c.YaraMaxMB < 1 || c.YaraMaxMB > 256 {
		c.YaraMaxMB = 10
	}
	if c.RealtimeSeconds < 2 {
		c.RealtimeSeconds = 2
	}
	if c.NetSeconds < 5 {
		c.NetSeconds = 5
	}
	return nil
}

func (c *Config) Save() error {
	if err := c.Validate(); err != nil {
		return err
	}
	b, _ := json.MarshalIndent(c, "", "  ")
	tmp := configPath() + ".tmp"
	if err := os.WriteFile(tmp, b, 0o600); err != nil {
		return err
	}
	return os.Rename(tmp, configPath())
}

func (c *Config) Excluded(path string) bool {
	h := Home()
	if path == h || strings.HasPrefix(path, h+string(os.PathSeparator)) {
		return true // nunca escaneia a própria base (contém assinaturas e quarentena)
	}
	for _, e := range c.Exclusions {
		if e != "" && (path == e || strings.HasPrefix(path, strings.TrimRight(e, `/\`)+string(os.PathSeparator))) {
			return true
		}
	}
	return false
}
