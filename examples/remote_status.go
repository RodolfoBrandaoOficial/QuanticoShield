// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente

//go:build ignore

// go run examples/remote_status.go https://host:8766 TOKEN FINGERPRINT
package main

import (
	"context"
	"fmt"
	"log"
	"os"

	"quanticobit.com/qbshield/pkg/client"
)

func main() {
	c, err := client.New(os.Args[1], os.Args[2], client.WithFingerprint(os.Args[3]))
	if err != nil {
		log.Fatal(err)
	}
	st, err := c.Status(context.Background())
	if err != nil {
		log.Fatal(err)
	}
	fmt.Printf("QuanticoShield %s · tempo real=%v · %d regras YARA · %d crítico(s)\n", st.Version, st.Realtime, st.DB.YaraRules, st.AuditCrit)
}
