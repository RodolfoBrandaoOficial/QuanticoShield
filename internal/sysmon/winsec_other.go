// QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
//go:build !windows

package sysmon

// WindowsSecurity só faz sentido no Windows.
func WindowsSecurity() string { return "" }
