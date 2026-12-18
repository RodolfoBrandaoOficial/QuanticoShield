# QuanticoBit.com — feito por Rodolfo Brandão (RodolfoBrandaoOficial) · disponibilizado gratuitamente
# Instalador do QuanticoShield para Windows. Clique com o botão direito > "Executar com o PowerShell" (como Administrador)
# ou use o instalar-windows.bat (pede elevação sozinho).
$ErrorActionPreference = 'Stop'
$id = [Security.Principal.WindowsIdentity]::GetCurrent()
if (-not (New-Object Security.Principal.WindowsPrincipal $id).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)) {
  Write-Host 'Execute como Administrador.' -ForegroundColor Red; Read-Host 'ENTER para fechar'; exit 1
}
$src = Join-Path $PSScriptRoot 'qbshield.exe'
if (-not (Test-Path $src)) { $src = Join-Path $PSScriptRoot 'bin\qbshield.exe' }
if (-not (Test-Path $src)) { Write-Host 'qbshield.exe não encontrado nesta pasta' -ForegroundColor Red; Read-Host 'ENTER para fechar'; exit 1 }
$dir = Join-Path $env:ProgramFiles 'QBShield'
New-Item -ItemType Directory -Force -Path $dir | Out-Null
# só o dono (SYSTEM/Administradores) pode gravar: impede que um usuário comum troque o executável do serviço
icacls $dir /inheritance:r /grant:r 'SYSTEM:(OI)(CI)F' 'Administrators:(OI)(CI)F' 'Users:(OI)(CI)RX' | Out-Null
Copy-Item $src (Join-Path $dir 'qbshield.exe') -Force
$exe = Join-Path $dir 'qbshield.exe'
# põe no PATH da máquina (uma vez)
$p = [Environment]::GetEnvironmentVariable('Path','Machine')
if ($p -notlike "*$dir*") { [Environment]::SetEnvironmentVariable('Path', "$p;$dir", 'Machine') }
Write-Host '→ atualizando as bases de vírus…'
try { & $exe update } catch { Write-Host '(algumas fontes falharam; o serviço tenta de novo sozinho)' }
& $exe service install
# atalho no Menu Iniciar que abre o painel em janela própria
$lnk = Join-Path $env:ProgramData 'Microsoft\Windows\Start Menu\Programs\QuanticoShield.lnk'
$ws = New-Object -ComObject WScript.Shell; $s = $ws.CreateShortcut($lnk)
$s.TargetPath = $exe; $s.Arguments = 'app'; $s.WorkingDirectory = $dir; $s.Description = 'QuanticoShield - QuanticoBit'; $s.WindowStyle = 7; $s.Save()
$dsk = Join-Path ([Environment]::GetFolderPath('CommonDesktopDirectory')) 'QuanticoShield.lnk'
$d2 = $ws.CreateShortcut($dsk); $d2.TargetPath = $exe; $d2.Arguments = 'app'; $d2.WorkingDirectory = $dir; $d2.WindowStyle = 7; $d2.Save()
Write-Host ''
Write-Host 'QuanticoShield instalado. Abra "QuanticoShield" no Menu Iniciar (ou: qbshield ui).' -ForegroundColor Green
Write-Host 'Desinstalar: qbshield service uninstall  e apague a pasta' $dir
Read-Host 'ENTER para fechar'
