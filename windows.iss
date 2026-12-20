[Setup]
AppId=local.paco.CoinTicker
AppName=Ticker
AppVersion={#Version}
DefaultDirName={localappdata}\Programs\Ticker
PrivilegesRequired=lowest
DisableProgramGroupPage=yes
DisableDirPage=yes
UninstallDisplayIcon={app}\Ticker.exe
OutputDir=dist
OutputBaseFilename=Ticker-{#Version}-windows-{#Arch}-setup
Compression=lzma2
WizardStyle=modern
#if Arch == "arm64"
ArchitecturesAllowed=arm64
#else
ArchitecturesAllowed=x64compatible
#endif

[Files]
Source: "dist\windows-{#Arch}\Ticker.exe"; DestDir: "{app}"; Flags: ignoreversion
[Icons]
Name: "{userprograms}\Ticker"; Filename: "{app}\Ticker.exe"
[Run]
Filename: "{app}\Ticker.exe"; Description: "Start Ticker"; Flags: nowait postinstall skipifsilent
[Registry]
Root: HKCU; Subkey: "Software\Microsoft\Windows\CurrentVersion\Run"; ValueName: "local.paco.CoinTicker"; Flags: dontcreatekey uninsdeletevalue
