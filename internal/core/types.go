// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

// Package core contém o motor do QuanticoShield: assinaturas, scanner, heurísticas,
// quarentena e atualização de bases. Usa apenas a biblioteca padrão do Go.
package core

import (
	"encoding/json"
	"time"
)

// Version é preenchida no build via -ldflags.
var Version = "1.6.2"

type Severity int

const (
	SevInfo Severity = iota
	SevSuspicious
	SevMalware
)

func (s Severity) String() string {
	switch s {
	case SevMalware:
		return "malware"
	case SevSuspicious:
		return "suspeito"
	}
	return "info"
}

func (s Severity) MarshalJSON() ([]byte, error) { return json.Marshal(s.String()) }

// Detection é um achado de arquivo.
type Detection struct {
	Path     string    `json:"path"` // exibição (pode ser arquivo!entrada)
	File     string    `json:"file"` // arquivo real no disco
	Name     string    `json:"name"`
	Engine   string    `json:"engine"` // hash, clamav, yara, heuristica, builtin
	Severity Severity  `json:"severity"`
	SHA256   string    `json:"sha256,omitempty"`
	Size     int64     `json:"size"`
	Time     time.Time `json:"time"`
	Detail   string    `json:"detail,omitempty"`
}

// Finding é um achado de sistema (rede, processo, persistência, SSH).
type Finding struct {
	Sev    string `json:"sev"` // CRIT, WARN, INFO
	Module string `json:"module"`
	Title  string `json:"title"`
	Detail string `json:"detail,omitempty"`
}

// Event é uma linha do histórico de atividade.
type Event struct {
	Time  time.Time `json:"time"`
	Level string    `json:"level"` // info, warn, crit
	Kind  string    `json:"kind"`
	Text  string    `json:"text"`
}
