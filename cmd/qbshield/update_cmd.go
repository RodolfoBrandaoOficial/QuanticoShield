// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

package main

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"os"
	"quanticobit.com/qbshield/internal/proc"
	"strings"
	"time"

	"quanticobit.com/qbshield/internal/core"
)

func cmdSelfUpdate(args []string) int {
	cfg, err := core.LoadConfig()
	if err != nil {
		return exitErr(err)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
	defer cancel()
	if len(args) > 0 && args[0] == "--check" {
		r, _, err := core.CheckAppUpdate(ctx, cfg)
		if err != nil {
			return exitErr(err)
		}
		if r.Newer {
			fmt.Printf("há uma versão nova: %s (você tem %s). Rode: qbshield selfupdate\n", r.Version, core.Version)
		} else {
			fmt.Printf("você já está na versão mais recente (%s)\n", core.Version)
		}
		return 0
	}
	fmt.Println("procurando atualização em github.com/" + cfg.UpdateRepo + " …")
	ver, err := core.ApplyAppUpdate(ctx, cfg)
	if err != nil {
		return exitErr(err)
	}
	if ver == "" {
		fmt.Println("já está atualizado:", core.Version)
		return 0
	}
	fmt.Println("atualizado para", ver, "— reinicie o serviço/painel para usar a nova versão (sudo qbshield service restart).")
	return 0
}

// restartSelf reinicia o processo depois de uma atualização automática.
// Linux (Restart=always) e macOS (KeepAlive) são reiniciados pelo gerenciador; no Windows relançamos nós mesmos.
func restartSelf() {
	// O programa novo só consegue abrir a porta depois que este processo sair; por isso o novo processo
	// nasce com QBS_START_DELAY e espera alguns segundos antes de subir (ver cmdWeb). Em serviços o gerenciador
	// também reinicia: se os dois tentarem, só um abre a porta e o outro desiste sozinho.
	if exe, err := os.Executable(); err == nil {
		exe = strings.TrimSuffix(exe, ".old")
		c := proc.Command(exe, "daemon")
		c.Env = append(os.Environ(), "QBS_START_DELAY=4")
		detach(c)
		_ = c.Start()
	}
	time.Sleep(1 * time.Second)
	os.Exit(0)
}

// cmdSign é para quem publica os releases: gera o par de chaves Ed25519 e assina o SHA256SUMS.
//
//	qbshield sign keygen                       → imprime a chave pública e grava qbshield-sign.key (0600)
//	qbshield sign file SHA256SUMS qbshield-sign.key → grava SHA256SUMS.sig
func cmdSign(args []string) int {
	if len(args) >= 1 && args[0] == "keygen" {
		pub, priv, _ := ed25519.GenerateKey(rand.Reader)
		if err := os.WriteFile("qbshield-sign.key", []byte(base64.StdEncoding.EncodeToString(priv)), 0o600); err != nil {
			return exitErr(err)
		}
		fmt.Println("chave PRIVADA gravada em qbshield-sign.key (guarde fora do repositório!)")
		fmt.Println("chave PÚBLICA (cole em update_pubkey no config.json):")
		fmt.Println(base64.StdEncoding.EncodeToString(pub))
		return 0
	}
	if len(args) == 3 && args[0] == "file" {
		msg, err := os.ReadFile(args[1])
		if err != nil {
			return exitErr(err)
		}
		kb, err := os.ReadFile(args[2])
		if err != nil {
			return exitErr(err)
		}
		pk, err := base64.StdEncoding.DecodeString(string(kb))
		if err != nil || len(pk) != ed25519.PrivateKeySize {
			return exitErr(fmt.Errorf("chave privada inválida"))
		}
		sig := base64.StdEncoding.EncodeToString(ed25519.Sign(ed25519.PrivateKey(pk), msg))
		if err := os.WriteFile(args[1]+".sig", []byte(sig+"\n"), 0o644); err != nil {
			return exitErr(err)
		}
		fmt.Println("assinatura gravada em", args[1]+".sig")
		return 0
	}
	fmt.Println("uso: qbshield sign keygen | qbshield sign file SHA256SUMS qbshield-sign.key")
	return 3
}
