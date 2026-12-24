; Instalador de GymPro con Inno Setup 7 (x64, x86 y ARM64).
;
; La arquitectura se elige con /DAppX64, /DAppX86 o /DAppArm64 (por defecto x64)
; y la versión con /DAppVersion=1.2.5. Compass Go y build/windows/Taskfile.yml
; pasan esos defines; los valores de abajo son solo el respaldo para compilar a
; mano. El identificador AppId no debe cambiar nunca: las actualizaciones se
; instalan encima de la versión anterior.

#ifndef AppVersion
  #define AppVersion "1.2.5"
#endif
#ifndef AppName
  #define AppName "GymPro"
#endif
#ifndef AppExe
  #define AppExe "GymPro.exe"
#endif
#ifndef AppPublisher
  #define AppPublisher "Keimer"
#endif
#ifndef SourceDir
  #define SourceDir "..\..\..\bin"
#endif
#ifndef OutputDir
  #define OutputDir "..\..\..\bin"
#endif
#ifndef OutputBaseFilename
  #define OutputBaseFilename "GymPro-setup"
#endif

[Setup]
AppId={{A7E4C1D2-3B5F-4A89-9C6D-1E2F3A4B5C6D}
AppName={#AppName}
AppVersion={#AppVersion}
AppVerName={#AppName} {#AppVersion}
AppPublisher={#AppPublisher}
DefaultDirName={autopf}\{#AppName}
DefaultGroupName={#AppName}
DisableProgramGroupPage=yes
OutputDir={#OutputDir}
OutputBaseFilename={#OutputBaseFilename}
Compression=lzma2/max
SolidCompression=yes
WizardStyle=modern
PrivilegesRequired=admin
CloseApplications=force
RestartApplications=no
SetupIconFile=..\icon.ico
UninstallDisplayIcon={app}\{#AppExe}
VersionInfoVersion={#AppVersion}.0
VersionInfoProductVersion={#AppVersion}
VersionInfoCompany={#AppPublisher}
VersionInfoDescription={#AppName} Installer
VersionInfoProductName={#AppName}

#ifdef AppArm64
ArchitecturesAllowed=arm64
ArchitecturesInstallIn64BitMode=arm64
#endif
#ifdef AppX86
ArchitecturesAllowed=x86compatible
#endif
#ifndef AppArm64
#ifndef AppX86
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
#endif
#endif

[Languages]
Name: "spanish"; MessagesFile: "compiler:Languages\Spanish.isl"

[Tasks]
Name: "desktopicon"; Description: "Crear un acceso directo en el escritorio"; GroupDescription: "Accesos directos:"; Flags: unchecked

[Files]
Source: "{#SourceDir}\{#AppExe}"; DestDir: "{app}"; Flags: ignoreversion
Source: "{#SourceDir}\resources\*"; DestDir: "{app}\resources"; Flags: ignoreversion recursesubdirs createallsubdirs skipifsourcedoesntexist
; Runtime de WebView2 (solo se ejecuta si falta en la máquina).
Source: "..\nsis\MicrosoftEdgeWebview2Setup.exe"; DestDir: "{tmp}"; Flags: deleteafterinstall skipifsourcedoesntexist; Check: NeedsWebView2

[Icons]
Name: "{group}\{#AppName}"; Filename: "{app}\{#AppExe}"
Name: "{autodesktop}\{#AppName}"; Filename: "{app}\{#AppExe}"; Tasks: desktopicon

[Run]
Filename: "{tmp}\MicrosoftEdgeWebview2Setup.exe"; Parameters: "/silent /install"; StatusMsg: "Instalando Microsoft Edge WebView2..."; Flags: waituntilterminated; Check: NeedsWebView2
Filename: "{app}\{#AppExe}"; Description: "Abrir {#AppName}"; Flags: nowait postinstall skipifsilent

[Code]
function NeedsWebView2(): Boolean;
begin
  Result := not RegKeyExists(HKLM, 'SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}')
        and not RegKeyExists(HKLM, 'SOFTWARE\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}')
        and not RegKeyExists(HKCU, 'Software\Microsoft\EdgeUpdate\Clients\{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}');
end;
