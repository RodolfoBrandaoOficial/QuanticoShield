// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func fakeStatus(body string) (addr string, stop func()) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("X-QB-Token") != "t" {
			w.WriteHeader(401)
			return
		}
		_, _ = w.Write([]byte(body))
	}))
	return strings.TrimPrefix(s.URL, "http://"), s.Close
}

func TestTrayState(t *testing.T) {
	cases := []struct{ body, want string }{
		{`{"realtime":true,"audit_crit":0,"last_scan":null}`, "ok"},
		{`{"realtime":false,"audit_crit":0,"last_scan":{"threats":[]}}`, "warn"},
		{`{"realtime":true,"audit_crit":2}`, "crit"},
		{`{"realtime":true,"last_scan":{"threats":[{"x":1}]}}`, "crit"},
		{`lixo`, "off"},
	}
	for _, c := range cases {
		a, stop := fakeStatus(c.body)
		if got, _ := trayState(a, "t"); got != c.want {
			t.Errorf("%s: %s, esperado %s", c.body, got, c.want)
		}
		stop()
	}
	a, stop := fakeStatus(`{}`)
	defer stop()
	if got, _ := trayState(a, "errado"); got != "off" {
		t.Errorf("token errado deveria ser off, veio %s", got)
	}
	if got, _ := trayState("127.0.0.1:1", "t"); got != "off" {
		t.Errorf("sem servidor deveria ser off, veio %s", got)
	}
}

func TestTrayScriptsSane(t *testing.T) {
	for _, n := range []string{"ok", "warn", "crit", "off"} {
		if b, err := trayIcons.ReadFile("trayicons/tray-" + n + ".ico"); err != nil || len(b) < 500 {
			t.Errorf("ícone %s ausente", n)
		}
	}
	if strings.Contains(trayPS1, "Out-String") || strings.Contains(trayPS1, "& $Exe") {
		t.Error("a bandeja do Windows não pode depender da saída do .exe gráfico")
	}
}
