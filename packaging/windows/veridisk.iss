; Inno Setup script. Build with: iscc /DAppVersion=1.2.3 packaging\windows\veridisk.iss
#ifndef AppVersion
  #define AppVersion "0.0.0"
#endif

[Setup]
AppId={{7B3E9C2A-4F1D-4E8B-9A6C-2D5F8E1B3C47}
AppName=VeriDisk
AppVersion={#AppVersion}
AppPublisher=IT-EXPRESS-Bayern
AppPublisherURL=https://github.com/IT-EXPRESS-Bayern/veridisk
AppSupportURL=https://github.com/IT-EXPRESS-Bayern/veridisk/issues
DefaultDirName={autopf}\VeriDisk
DisableProgramGroupPage=yes
LicenseFile=..\..\LICENSE
OutputDir=..\..\dist
OutputBaseFilename=VeriDisk-{#AppVersion}-windows-x64-setup
SetupIconFile=..\..\assets\icon.ico
UninstallDisplayIcon={app}\VeriDisk.exe
Compression=lzma2
SolidCompression=yes
WizardStyle=modern
ArchitecturesAllowed=x64
ArchitecturesInstallIn64BitMode=x64
; Windows 7 SP1
MinVersion=6.1sp1
PrivilegesRequired=admin

[Languages]
Name: "en"; MessagesFile: "compiler:Default.isl"
Name: "de"; MessagesFile: "compiler:Languages\German.isl"

[Tasks]
Name: "desktopicon"; Description: "{cm:CreateDesktopIcon}"; GroupDescription: "{cm:AdditionalIcons}"; Flags: unchecked

[Files]
Source: "..\..\dist\windows\*"; DestDir: "{app}"; Flags: ignoreversion recursesubdirs

[Icons]
Name: "{autoprograms}\VeriDisk"; Filename: "{app}\VeriDisk.exe"
Name: "{autodesktop}\VeriDisk"; Filename: "{app}\VeriDisk.exe"; Tasks: desktopicon

[Run]
Filename: "{app}\VeriDisk.exe"; Description: "{cm:LaunchProgram,VeriDisk}"; Flags: nowait postinstall skipifsilent shellexec
