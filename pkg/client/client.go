// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

// Package client é o SDK em Go para gerenciar um QuanticoShield remotamente (HTTPS + token).
//
//	c, _ := client.New("https://servidor:8766", token, client.WithFingerprint("<sha256 do cert>"))
//	st, _ := c.Status(ctx)
//	id, _ := c.StartScan(ctx, "quick", nil)
//	snap, _ := c.WaitScan(ctx, id, 2*time.Second)
//
// Só usa a biblioteca padrão. Com certificado autoassinado, informe a impressão digital
// (qbshield cert) com WithFingerprint: a conexão é aceita somente se o certificado confere.
package client

import (
	"bytes"
	"context"
	"crypto/sha256"
	"crypto/tls"
	"crypto/x509"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

type Client struct {
	base  string
	token string
	hc    *http.Client
}

type Option func(*Client) error

// WithFingerprint fixa o certificado do servidor pelo SHA-256 (hex) do certificado DER.
func WithFingerprint(fp string) Option {
	return func(c *Client) error {
		want := strings.ToLower(strings.ReplaceAll(strings.ReplaceAll(fp, ":", ""), " ", ""))
		if len(want) != 64 {
			return errors.New("impressão digital inválida (esperado SHA-256 em hex)")
		}
		c.hc.Transport = &http.Transport{TLSClientConfig: &tls.Config{
			MinVersion:         tls.VersionTLS13,
			InsecureSkipVerify: true, // a verificação é feita abaixo, por fixação do certificado
			VerifyPeerCertificate: func(raw [][]byte, _ [][]*x509.Certificate) error {
				if len(raw) == 0 {
					return errors.New("servidor sem certificado")
				}
				s := sha256.Sum256(raw[0])
				if hex.EncodeToString(s[:]) != want {
					return errors.New("certificado do servidor não confere com a impressão digital esperada")
				}
				return nil
			},
		}}
		return nil
	}
}

// WithHTTPClient permite usar um http.Client próprio (ex.: CA corporativa).
func WithHTTPClient(h *http.Client) Option { return func(c *Client) error { c.hc = h; return nil } }

func New(baseURL, token string, opts ...Option) (*Client, error) {
	u, err := url.Parse(baseURL)
	if err != nil || u.Host == "" || (u.Scheme != "https" && u.Scheme != "http") {
		return nil, errors.New("baseURL inválida")
	}
	if token == "" {
		return nil, errors.New("token obrigatório")
	}
	c := &Client{base: strings.TrimRight(baseURL, "/"), token: token, hc: &http.Client{Timeout: 30 * time.Minute}}
	for _, o := range opts {
		if err := o(c); err != nil {
			return nil, err
		}
	}
	return c, nil
}

// Error é devolvido quando o servidor responde com status diferente de 2xx.
type Error struct {
	Status  int
	Message string
}

func (e *Error) Error() string { return fmt.Sprintf("qbshield: HTTP %d: %s", e.Status, e.Message) }

func (c *Client) do(ctx context.Context, method, path string, in, out any) error {
	var body io.Reader
	if in != nil {
		b, err := json.Marshal(in)
		if err != nil {
			return err
		}
		body = bytes.NewReader(b)
	}
	req, err := http.NewRequestWithContext(ctx, method, c.base+path, body)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+c.token)
	if in != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := c.hc.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	data, _ := io.ReadAll(io.LimitReader(resp.Body, 64<<20))
	if resp.StatusCode/100 != 2 {
		var e struct{ Error string }
		_ = json.Unmarshal(data, &e)
		if e.Error == "" {
			e.Error = strings.TrimSpace(string(data))
		}
		return &Error{resp.StatusCode, e.Error}
	}
	if out != nil {
		return json.Unmarshal(data, out)
	}
	return nil
}

// ---------------------------------------------------------------- tipos

type Detection struct {
	Path     string    `json:"path"`
	File     string    `json:"file"`
	Name     string    `json:"name"`
	Engine   string    `json:"engine"`
	Severity string    `json:"severity"` // malware | suspeito | info
	SHA256   string    `json:"sha256"`
	Size     int64     `json:"size"`
	Time     time.Time `json:"time"`
	Detail   string    `json:"detail"`
}

type ScanSnapshot struct {
	ID      string      `json:"id"`
	Mode    string      `json:"mode"`
	State   string      `json:"state"` // running | done | cancelled
	Paths   []string    `json:"paths"`
	Started time.Time   `json:"started"`
	Ended   time.Time   `json:"ended"`
	Files   int64       `json:"files"`
	Bytes   int64       `json:"bytes"`
	Errors  int64       `json:"errors"`
	Current string      `json:"current"`
	Threats []Detection `json:"threats"`
}

type Finding struct {
	Sev    string `json:"sev"` // CRIT | WARN | INFO
	Module string `json:"module"`
	Title  string `json:"title"`
	Detail string `json:"detail"`
}

type Event struct {
	Time  time.Time `json:"time"`
	Level string    `json:"level"`
	Kind  string    `json:"kind"`
	Text  string    `json:"text"`
}

type QItem struct {
	ID       string    `json:"id"`
	Original string    `json:"original"`
	Name     string    `json:"name"`
	Engine   string    `json:"engine"`
	SHA256   string    `json:"sha256"`
	Size     int64     `json:"size"`
	Time     time.Time `json:"time"`
}

type DBStats struct {
	HashSigs  int `json:"hash_sigs"`
	BodySigs  int `json:"body_sigs"`
	YaraRules int `json:"yara_rules"`
	BadIPs    int `json:"bad_ips"`
}

type Status struct {
	Version        string        `json:"version"`
	Uptime         int           `json:"uptime"`
	Realtime       bool          `json:"realtime"`
	DB             DBStats       `json:"db"`
	LastUpdate     time.Time     `json:"last_update"`
	LastScan       *ScanSnapshot `json:"last_scan"`
	AutoQuarantine bool          `json:"auto_quarantine"`
	Quarantined    int           `json:"quarantined"`
	AuditCrit      int           `json:"audit_crit"`
	AuditWarn      int           `json:"audit_warn"`
	Res            struct {
		CPU      float64 `json:"cpu"`
		RAM      float64 `json:"ram"`
		RAMUsed  uint64  `json:"ram_used"`
		RAMTotal uint64  `json:"ram_total"`
	} `json:"res"`
}

type Conn struct {
	Proto string `json:"proto"`
	LAddr string `json:"laddr"`
	LPort int    `json:"lport"`
	RAddr string `json:"raddr"`
	RPort int    `json:"rport"`
	State string `json:"state"`
	PID   int    `json:"pid"`
	Proc  string `json:"proc"`
	User  string `json:"user"`
}

type UpdateReport struct {
	Updated []string `json:"updated"`
	Same    []string `json:"unchanged"`
	Skipped []string `json:"skipped"`
	Errors  []string `json:"errors"`
}

// ---------------------------------------------------------------- chamadas

func (c *Client) Version(ctx context.Context) (string, error) {
	var r struct{ Version string }
	err := c.do(ctx, "GET", "/api/version", nil, &r)
	return r.Version, err
}

func (c *Client) Status(ctx context.Context) (*Status, error) {
	var s Status
	return &s, c.do(ctx, "GET", "/api/status", nil, &s)
}

// StartScan inicia uma varredura: mode = "quick" | "full" | "custom" (com paths).
func (c *Client) StartScan(ctx context.Context, mode string, paths []string) (string, error) {
	var r struct{ ID string }
	err := c.do(ctx, "POST", "/api/scan/start", map[string]any{"mode": mode, "paths": paths}, &r)
	return r.ID, err
}

func (c *Client) ScanStatus(ctx context.Context, id string) (*ScanSnapshot, error) {
	var s ScanSnapshot
	return &s, c.do(ctx, "GET", "/api/scan/status?id="+url.QueryEscape(id), nil, &s)
}

// WaitScan consulta até a varredura terminar (ou o ctx expirar).
func (c *Client) WaitScan(ctx context.Context, id string, every time.Duration) (*ScanSnapshot, error) {
	for {
		s, err := c.ScanStatus(ctx, id)
		if err != nil || s.State != "running" {
			return s, err
		}
		select {
		case <-ctx.Done():
			return s, ctx.Err()
		case <-time.After(every):
		}
	}
}

func (c *Client) CancelScan(ctx context.Context) error {
	return c.do(ctx, "POST", "/api/scan/cancel", map[string]any{}, nil)
}

func (c *Client) Quarantine(ctx context.Context) ([]QItem, error) {
	var l []QItem
	return l, c.do(ctx, "GET", "/api/quarantine", nil, &l)
}

// QuarantineThreat isola a detecção de índice i da última varredura (ou todas, com all=true).
func (c *Client) QuarantineThreat(ctx context.Context, index int, all bool) (int, error) {
	var r struct {
		Isolados int `json:"isolados"`
	}
	err := c.do(ctx, "POST", "/api/quarantine/add", map[string]any{"index": index, "all": all}, &r)
	return r.Isolados, err
}

func (c *Client) RestoreQuarantine(ctx context.Context, id string, force bool) (string, error) {
	var r struct{ Path string }
	err := c.do(ctx, "POST", "/api/quarantine/restore", map[string]any{"id": id, "force": force}, &r)
	return r.Path, err
}

func (c *Client) DeleteQuarantine(ctx context.Context, id string) error {
	return c.do(ctx, "POST", "/api/quarantine/delete", map[string]any{"ID": id}, nil)
}

// Audit executa a auditoria completa (rede, processos, SSH, persistência).
func (c *Client) Audit(ctx context.Context) ([]Finding, error) {
	var r struct{ Findings []Finding }
	err := c.do(ctx, "POST", "/api/audit", map[string]any{}, &r)
	return r.Findings, err
}

func (c *Client) LastAudit(ctx context.Context) ([]Finding, error) {
	var r struct{ Findings []Finding }
	err := c.do(ctx, "GET", "/api/audit/last", nil, &r)
	return r.Findings, err
}

func (c *Client) Network(ctx context.Context) ([]Conn, []Finding, error) {
	var r struct {
		Conns    []Conn
		Findings []Finding
	}
	err := c.do(ctx, "GET", "/api/net", nil, &r)
	return r.Conns, r.Findings, err
}

func (c *Client) Update(ctx context.Context) (*UpdateReport, error) {
	var r UpdateReport
	return &r, c.do(ctx, "POST", "/api/update", map[string]any{}, &r)
}

func (c *Client) Events(ctx context.Context) ([]Event, error) {
	var l []Event
	return l, c.do(ctx, "GET", "/api/events", nil, &l)
}

func (c *Client) SetRealtime(ctx context.Context, on bool) error {
	return c.do(ctx, "POST", "/api/realtime", map[string]any{"On": on}, nil)
}

// Settings devolve a configuração atual como mapa genérico.
func (c *Client) Settings(ctx context.Context) (map[string]any, error) {
	var m map[string]any
	return m, c.do(ctx, "GET", "/api/settings", nil, &m)
}

// SaveSettings aceita: auto_quarantine, net_monitor, scan_archives, heuristics (bool),
// auto_update_hours (int), exclusions, allow_ips ([]string).
func (c *Client) SaveSettings(ctx context.Context, patch map[string]any) error {
	return c.do(ctx, "POST", "/api/settings/save", patch, nil)
}
