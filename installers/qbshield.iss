; QuanticoBit.com - feito por Rodolfo Brandao (RodolfoBrandaoOficial) - disponibilizado gratuitamente
; Gera o instalador .exe (Setup) no Windows com o Inno Setup (gratuito): https://jrsoftware.org/isinfo.php
; Passos: copie qbshield.exe (windows-amd64) para esta pasta, abra este arquivo no Inno Setup e clique em Compile.
#define AppVer "1.6.2"
[Setup]
AppName=QuanticoShield
AppVersion={#AppVer}
AppPublisher=QuanticoBit
AppPublisherURL=https://quanticobit.com
DefaultDirName={autopf}\QBShield
DefaultGroupName=QuanticoShield
OutputBaseFilename=QBShield-Setup-{#AppVer}
SetupIconFile=icons\QuanticoShield.ico
UninstallDisplayIcon={app}\qbshield.exe
PrivilegesRequired=admin
ArchitecturesInstallIn64BitMode=x64compatible
Compression=lzma2
SolidCompression=yes
[Files]
Source: "icons\QuanticoShield.ico"; DestDir: "{app}"; Flags: ignoreversion
Source: "qbshield.exe"; DestDir: "{app}"; Flags: ignoreversion
[Icons]
Name: "{group}\QuanticoShield"; IconFilename: "{app}\QuanticoShield.ico"; Filename: "{app}\qbshield.exe"; Parameters: "app"; Flags: runminimized
Name: "{commondesktop}\QuanticoShield"; IconFilename: "{app}\QuanticoShield.ico"; Filename: "{app}\qbshield.exe"; Parameters: "app"; Flags: runminimized
[Run]
Filename: "{app}\qbshield.exe"; Parameters: "update"; Flags: runhidden; StatusMsg: "Baixando bases de virus..."
Filename: "{app}\qbshield.exe"; Parameters: "service install"; Flags: runhidden; StatusMsg: "Registrando o servico..."
Filename: "{app}\qbshield.exe"; Parameters: "app"; Flags: nowait postinstall skipifsilent; Description: "Abrir o QuanticoShield"
[UninstallRun]
Filename: "{app}\qbshield.exe"; Parameters: "service uninstall"; Flags: runhidden
