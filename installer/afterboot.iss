; Built by package.ps1. Installs for the current user only, so no admin prompt.
#ifdef Test
  ; A separate identity, so testing can't touch a real installation.
  #define Name "Afterboot Test"
  #define Id "{{0B0A3D5E-7C0B-4E0C-9A55-AF7E4B0070FF}"
  #define RunValue "AfterbootTest"
#else
  #define Name "Afterboot"
  #define Id "{{0B0A3D5E-7C0B-4E0C-9A55-AF7E4B007001}"
  #define RunValue "Afterboot"
#endif
#define RunKey "Software\Microsoft\Windows\CurrentVersion\Run"
#define ApprovedKey "Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\Run"

[Setup]
AppId={#Id}
AppName={#Name}
AppVersion={#Version}
AppVerName={#Name} {#Version}
DefaultDirName={autopf}\{#Name}
DisableProgramGroupPage=yes
PrivilegesRequired=lowest
MinVersion=10.0.22000
ArchitecturesAllowed=x64compatible
ArchitecturesInstallIn64BitMode=x64compatible
SetupIconFile=..\assets\afterboot.ico
UninstallDisplayIcon={app}\afterboot.exe
WizardStyle=modern
Compression=lzma2/max
SolidCompression=yes
CloseApplications=no
OutputDir=..\dist
OutputBaseFilename=afterboot-setup-{#Version}

[Files]
Source: "..\bin\afterboot.exe"; DestDir: "{app}"; Flags: ignoreversion
Source: "..\bin\afterboot-ui.exe"; DestDir: "{app}"; Flags: ignoreversion

[Icons]
Name: "{autoprograms}\{#Name}"; Filename: "{app}\afterboot.exe"

[Registry]
; Only on a first install: an upgrade must respect the choice made in Settings.
Root: HKCU; Subkey: "{#RunKey}"; ValueType: string; ValueName: "{#RunValue}"; ValueData: """{app}\afterboot.exe"" --autostart"; Check: FirstInstall

[Run]
Filename: "{app}\afterboot.exe"; Description: "Start {#Name} now. It will also start each time you sign in."; Flags: nowait postinstall skipifsilent

[Code]
var
  Upgrading: Boolean;

function FirstInstall: Boolean;
begin
  Result := not Upgrading;
end;

function CloseRunning: Boolean;
var
  Code: Integer;
begin
  Result := (not FileExists(ExpandConstant('{app}\afterboot.exe')))
    or (Exec(ExpandConstant('{app}\afterboot.exe'), '--quit', '', SW_HIDE, ewWaitUntilTerminated, Code) and (Code = 0));
end;

function PrepareToInstall(var NeedsRestart: Boolean): String;
begin
  Upgrading := FileExists(ExpandConstant('{app}\afterboot.exe'));
  if not CloseRunning then
    Result := 'Afterboot is still running. Quit it from its icon near the clock, then try again.';
end;

procedure CurUninstallStepChanged(Step: TUninstallStep);
var
  Command, Data: String;
begin
  if Step = usUninstall then
  begin
    CloseRunning;
    { Leave the entry alone if it belongs to another copy, such as the portable one. }
    if RegQueryStringValue(HKCU, '{#RunKey}', '{#RunValue}', Command)
      and (Pos(Lowercase(ExpandConstant('{app}\')), Lowercase(Command)) > 0) then
    begin
      RegDeleteValue(HKCU, '{#RunKey}', '{#RunValue}');
      RegDeleteValue(HKCU, '{#ApprovedKey}', '{#RunValue}');
    end;
  end;
  if Step = usPostUninstall then
  begin
    Data := ExpandConstant('{localappdata}\{#Name}');
    if DirExists(Data) and (SuppressibleMsgBox('Also delete your Afterboot settings and snapshots?',
      mbConfirmation, MB_YESNO or MB_DEFBUTTON2, IDNO) = IDYES) then
      DelTree(Data, True, True, True);
  end;
end;
