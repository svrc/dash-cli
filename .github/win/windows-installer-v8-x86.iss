[Setup]
ChangesEnvironment=yes
AlwaysShowDirOnReadyPage=yes
AppName=DASH CLI
AppVersion=VERSION
AppVerName=DASH CLI version VERSION
AppPublisher=DASH
PrivilegesRequired=none
DefaultDirName={pf}\DASH
SetupIconFile=cf.ico
UninstallDisplayIcon={app}\cf.ico

[Registry]
Root: HKLM; Subkey: "SYSTEM\CurrentControlSet\Control\Session Manager\Environment"; ValueType: expandsz; ValueName: "Path"; ValueData: "{olddata};{app}"; Check: IsAdminLoggedOn and NeedsAddPath(ExpandConstant('{app}'))
Root: HKCU; Subkey: "Environment"; ValueType: expandsz; ValueName: "Path"; ValueData: "{olddata};{app}"; Check: not IsAdminLoggedOn and NeedsAddPath(ExpandConstant('{app}'))

[Files]
Source: LICENSE; DestDir: "{app}"
Source: NOTICE; DestDir: "{app}"
Source: dash8.exe; DestDir: "{app}"
Source: cf.ico; DestDir: "{app}"

[Run]
Filename: "{cmd}"; Parameters: "/C mklink ""{app}\dash.exe"" ""{app}\dash8.exe"""

[UninstallDelete]
Type: files; Name: "{app}\dash.exe"
Type: dirifempty; Name: "{app}"

[Code]
#include "common.iss"
