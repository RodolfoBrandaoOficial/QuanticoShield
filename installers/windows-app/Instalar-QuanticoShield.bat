@echo off
rem QuanticoBit.com - feito por Rodolfo Brandao (RodolfoBrandaoOficial) - disponibilizado gratuitamente
rem Instala o QuanticoShield so para o seu usuario (nao precisa de administrador).
setlocal
set "DEST=%LOCALAPPDATA%\QuanticoShield"
if not exist "%~dp0QuanticoShield.exe" ( echo QuanticoShield.exe nao encontrado nesta pasta. & pause & exit /b 1 )
powershell -NoProfile -Command "Get-ChildItem -LiteralPath '%~dp0' | Unblock-File" >nul 2>&1
mkdir "%DEST%" >nul 2>&1
copy /y "%~dp0QuanticoShield.exe" "%DEST%\QuanticoShield.exe" >nul
copy /y "%~dp0Desinstalar-QuanticoShield.bat" "%DEST%\Desinstalar-QuanticoShield.bat" >nul 2>&1
powershell -NoProfile -Command "$ws=New-Object -ComObject WScript.Shell; foreach($l in @([IO.Path]::Combine($env:APPDATA,'Microsoft\Windows\Start Menu\Programs\QuanticoShield.lnk'),[IO.Path]::Combine([Environment]::GetFolderPath('Desktop'),'QuanticoShield.lnk'))){$s=$ws.CreateShortcut($l);$s.TargetPath='%DEST%\QuanticoShield.exe';$s.WorkingDirectory='%DEST%';$s.Description='QuanticoShield - QuanticoBit';$s.WindowStyle=7;$s.Save()}"
set /p AUTO=Abrir o QuanticoShield em segundo plano ao ligar o Windows? (S/N): 
if /i "%AUTO%"=="S" "%DEST%\QuanticoShield.exe" app --autostart on
echo.
echo QuanticoShield instalado. Abra pelo atalho "QuanticoShield" (Menu Iniciar ou Area de Trabalho).
start "" "%DEST%\QuanticoShield.exe"
pause
