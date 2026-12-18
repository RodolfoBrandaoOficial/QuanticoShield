// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package main

import (
	"fmt"
	"os"
	"path/filepath"
	"quanticobit.com/qbshield/internal/core"
	"quanticobit.com/qbshield/internal/proc"
	"runtime"
	"strings"
)

const unitName = "qbshield"

func service(action string) error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	exe, _ = filepath.EvalSymlinks(exe)
	if strings.ContainsAny(exe, "\"\n\r") {
		return fmt.Errorf("caminho do executável contém caracteres inválidos")
	}
	if action == "install" {
		enableAutoFeatures() // antes de iniciar o serviço, para ele já subir com as opções ligadas
	}
	var err2 error
	switch runtime.GOOS {
	case "linux":
		err2 = linuxService(action, exe)
	case "darwin":
		err2 = darwinService(action, exe)
	case "windows":
		err2 = windowsService(action, exe)
	default:
		return fmt.Errorf("serviço não suportado em %s: rode 'qbshield daemon' no seu gerenciador de processos", runtime.GOOS)
	}
	return err2
}

// enableAutoFeatures liga tempo real e atualização automática (bases + programa) no config do serviço.
func enableAutoFeatures() {
	cfg, err := core.LoadConfig()
	if err != nil {
		return
	}
	cfg.RealtimeEnabled = true
	cfg.AutoUpdateApp = true
	if cfg.AutoUpdateHours == 0 {
		cfg.AutoUpdateHours = 6
	}
	if cfg.Save() == nil {
		fmt.Println("tempo real e atualização automática (bases a cada", cfg.AutoUpdateHours, "h; programa a cada 24 h) LIGADOS em", core.Home())
	}
}

func sh(name string, args ...string) error {
	c := proc.Command(name, args...)
	c.Stdout, c.Stderr = os.Stdout, os.Stderr
	return c.Run()
}

const systemdUnit = `[Unit]
Description=QuanticoShield - antivirus e monitor de seguranca
After=network.target

[Service]
Type=simple
ExecStart=%s daemon
Restart=always
RestartSec=5
Environment=QBSHIELD_HOME=/var/lib/qbshield
# endurecimento: o scanner so le arquivos; escreve apenas no proprio diretorio de dados
NoNewPrivileges=yes
ProtectSystem=full
ProtectHome=read-only
PrivateTmp=no
ReadWritePaths=/var/lib/qbshield %s
ProtectKernelModules=yes
ProtectControlGroups=yes
RestrictRealtime=yes
LockPersonality=yes

[Install]
WantedBy=multi-user.target
`

func linuxService(action, exe string) error {
	if os.Geteuid() != 0 {
		return fmt.Errorf("execute como root (sudo)")
	}
	unit := "/etc/systemd/system/" + unitName + ".service"
	switch action {
	case "install":
		if err := os.MkdirAll("/var/lib/qbshield", 0o700); err != nil {
			return err
		}
		if err := os.WriteFile(unit, []byte(fmt.Sprintf(systemdUnit, exe, filepath.Dir(exe))), 0o644); err != nil {
			return err
		}
		if err := sh("systemctl", "daemon-reload"); err != nil {
			return err
		}
		if err := sh("systemctl", "enable", "--now", unitName); err != nil {
			return err
		}
		fmt.Println("serviço instalado e iniciado. Painel: qbshield ui")
		return nil
	case "uninstall":
		_ = sh("systemctl", "disable", "--now", unitName)
		_ = os.Remove(unit)
		return sh("systemctl", "daemon-reload")
	case "start", "stop", "restart", "status":
		return sh("systemctl", action, unitName)
	}
	return fmt.Errorf("ação inválida")
}

func plistPath() string { return "/Library/LaunchDaemons/com.quanticobit.qbshield.plist" }

func darwinService(action, exe string) error {
	switch action {
	case "install":
		if os.Geteuid() != 0 {
			return fmt.Errorf("execute com sudo")
		}
		p := fmt.Sprintf(`<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>Label</key><string>com.quanticobit.qbshield</string>
<key>ProgramArguments</key><array><string>%s</string><string>daemon</string></array>
<key>EnvironmentVariables</key><dict><key>QBSHIELD_HOME</key><string>/var/lib/qbshield</string></dict>
<key>RunAtLoad</key><true/><key>KeepAlive</key><true/>
</dict></plist>
`, exe)
		_ = os.MkdirAll("/var/lib/qbshield", 0o700)
		if err := os.WriteFile(plistPath(), []byte(p), 0o644); err != nil {
			return err
		}
		return sh("launchctl", "load", "-w", plistPath())
	case "uninstall":
		_ = sh("launchctl", "unload", "-w", plistPath())
		return os.Remove(plistPath())
	case "start":
		return sh("launchctl", "load", "-w", plistPath())
	case "stop":
		return sh("launchctl", "unload", plistPath())
	case "status":
		return sh("launchctl", "list", "com.quanticobit.qbshield")
	}
	return fmt.Errorf("ação inválida")
}

// No Windows usamos uma tarefa agendada (SYSTEM, na inicialização): não exige o SCM nem dependências externas.
func windowsService(action, exe string) error {
	switch action {
	case "install":
		if err := sh("schtasks", "/Create", "/F", "/TN", "QBShield", "/SC", "ONSTART", "/RU", "SYSTEM", "/RL", "HIGHEST", "/TR", `"`+exe+`" daemon`); err != nil {
			return fmt.Errorf("execute o terminal como Administrador: %w", err)
		}
		return sh("schtasks", "/Run", "/TN", "QBShield")
	case "uninstall":
		_ = sh("schtasks", "/End", "/TN", "QBShield")
		return sh("schtasks", "/Delete", "/F", "/TN", "QBShield")
	case "start":
		return sh("schtasks", "/Run", "/TN", "QBShield")
	case "stop":
		return sh("schtasks", "/End", "/TN", "QBShield")
	case "status":
		return sh("schtasks", "/Query", "/TN", "QBShield")
	}
	return fmt.Errorf("ação inválida")
}
