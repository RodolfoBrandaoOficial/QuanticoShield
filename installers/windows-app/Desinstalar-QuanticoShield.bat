@echo off
rem QuanticoBit.com - feito por Rodolfo Brandao (RodolfoBrandaoOficial) - disponibilizado gratuitamente
set "DEST=%LOCALAPPDATA%\QuanticoShield"
"%DEST%\QuanticoShield.exe" app --stop >nul 2>&1
"%DEST%\QuanticoShield.exe" app --autostart off >nul 2>&1
del /q "%APPDATA%\Microsoft\Windows\Start Menu\Programs\QuanticoShield.lnk" >nul 2>&1
del /q "%USERPROFILE%\Desktop\QuanticoShield.lnk" >nul 2>&1
echo Atalhos e inicio automatico removidos. Para apagar tudo, exclua a pasta: %DEST%
echo (suas configuracoes e a quarentena ficam em %APPDATA%\qbshield; apague-a se quiser.)
pause
