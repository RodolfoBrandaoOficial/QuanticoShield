// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
//go:build windows

package sysmon

import (
	"quanticobit.com/qbshield/internal/proc"
	"strings"
)

// WindowsSecurity lista (somente leitura) os antivírus registrados na Central de Segurança do Windows
// e o estado do Microsoft Defender.
func WindowsSecurity() string {
	ps := `$a=Get-CimInstance -Namespace root/SecurityCenter2 -ClassName AntivirusProduct -ErrorAction SilentlyContinue; if($a){$a|ForEach-Object{'Antivírus registrado: '+$_.displayName+' (estado '+$_.productState+')'}}else{'Nenhum antivírus listado pela Central de Segurança.'}; $m=Get-MpComputerStatus -ErrorAction SilentlyContinue; if($m){'Microsoft Defender: antivírus='+$m.AntivirusEnabled+' · tempo real='+$m.RealTimeProtectionEnabled+' · modo passivo='+$m.AMRunningMode}`
	out, err := proc.Command("powershell", "-NoProfile", "-NonInteractive", "-Command", ps).Output()
	if err != nil {
		return "não foi possível consultar a Central de Segurança: " + err.Error()
	}
	return strings.TrimSpace(string(out))
}
