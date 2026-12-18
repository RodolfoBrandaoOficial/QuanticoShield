@echo off
rem QuanticoBit.com - feito por Rodolfo Brandao (RodolfoBrandaoOficial) - disponibilizado gratuitamente
rem Pede elevacao de administrador e roda o instalador PowerShell desta pasta.
net session >nul 2>&1
if %errorlevel% neq 0 (
  powershell -NoProfile -Command "Start-Process -Verb RunAs -FilePath cmd.exe -ArgumentList '/c cd /d \"%~dp0\" && \"%~f0\"'"
  exit /b
)
powershell -NoProfile -ExecutionPolicy Bypass -File "%~dp0install-windows.ps1"
