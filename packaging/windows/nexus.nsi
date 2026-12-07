; IAPro Nexus Windows installer (NSIS)
; Built by CI job "Windows NSIS installer". Output: nexus-setup-Windows_x86_64.exe

!include "MUI2.nsh"
!include "WinMessages.nsh"

Name "IAPro Nexus"
OutFile "nexus-setup-Windows_x86_64.exe"
Unicode True
InstallDir "$LOCALAPPDATA\Programs\IAPro Nexus"
RequestExecutionLevel user
SetCompressor /SOLID lzma

!define MUI_ABORTWARNING
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_LANGUAGE "English"

; The user PATH is edited by PowerShell through the .NET registry API, never in
; NSIS string variables. Those hold at most NSIS_MAX_STRLEN (1024) characters:
; for a longer PATH ReadRegStr returns "" and the installer replaced the whole
; user PATH with $INSTDIR, and "$0;$INSTDIR" was cut at 1024 characters. The
; script reads the raw value (%VAR% references stay unexpanded), keeps its
; registry type, matches complete segments only and leaves every other byte
; as it was. $INSTDIR goes through an environment variable so a quote in the
; path cannot break the script. On any error PATH is left untouched.
!define PATH_PS `"$SYSDIR\WindowsPowerShell\v1.0\powershell.exe" -NoProfile -NonInteractive -ExecutionPolicy Bypass -Command "$$ErrorActionPreference='Stop'; $$k=[Microsoft.Win32.Registry]::CurrentUser.CreateSubKey('Environment'); $$d=$$env:NEXUS_INSTDIR; $$v=$$k.GetValue('Path',$$null,'DoNotExpandEnvironmentNames'); $$t=if($$null -ne $$v){$$k.GetValueKind('Path')}else{'ExpandString'}; $$s=@(([string]$$v) -split ';'); $$r=@($$s | Where-Object { $$_.TrimEnd('\') -ine $$d.TrimEnd('\') });`

Function AddToUserPath
  System::Call 'Kernel32::SetEnvironmentVariable(t "NEXUS_INSTDIR", t "$INSTDIR")'
  nsExec::ExecToLog `${PATH_PS} if ($$r.Count -eq $$s.Count) { $$n=if(-not $$v){$$d}elseif($$v.EndsWith(';')){$$v+$$d}else{$$v+';'+$$d}; $$k.SetValue('Path',$$n,$$t) }"`
  Pop $0
  StrCmp $0 "0" pathAdded
    DetailPrint "Could not add $INSTDIR to the user PATH ($0); PATH was left unchanged."
    Return
  pathAdded:
  SendMessage ${HWND_BROADCAST} ${WM_SETTINGCHANGE} 0 "STR:Environment" /TIMEOUT=5000
FunctionEnd

Function CaptureOriginalUserPath
  ClearErrors
  ReadRegDWORD $0 HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "UserPathMetadataVersion"
  IfErrors captureOriginalPath
  StrCmp $0 1 doneCaptureUserPath

captureOriginalPath:
  ; Existence and type come from RegQueryValueExW: ReadRegStr also fails for a
  ; PATH longer than NSIS_MAX_STRLEN, which would record it as missing.
  StrCpy $3 2
  System::Call 'advapi32::RegOpenKeyExW(p 0x80000001, w "Environment", i 0, i 0x20019, *p .r1) i .r2'
  StrCmp $2 0 0 originalPathMissing
  StrCpy $4 0
  System::Call 'advapi32::RegQueryValueExW(p r1, w "Path", p 0, *i .r3, p 0, *i .r4) i .r5'
  System::Call 'advapi32::RegCloseKey(p r1)'
  StrCmp $5 0 0 originalPathMissing

  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "UserPathOriginalExists" 1
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "UserPathOriginalType" $3
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "UserPathMetadataVersion" 1
  Goto doneCaptureUserPath

originalPathMissing:
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "UserPathOriginalExists" 0
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "UserPathOriginalType" 0
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "UserPathMetadataVersion" 1

doneCaptureUserPath:
FunctionEnd

Function un.RemoveFromUserPath
  ; A PATH that did not exist before Nexus is deleted again when only the
  ; Nexus entry was left in it.
  StrCpy $1 "0"
  ClearErrors
  ReadRegDWORD $9 HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "UserPathOriginalExists"
  IfErrors +3
  StrCmp $9 0 0 +2
  StrCpy $1 "1"
  System::Call 'Kernel32::SetEnvironmentVariable(t "NEXUS_PATH_DELETE_EMPTY", t "$1")'
  System::Call 'Kernel32::SetEnvironmentVariable(t "NEXUS_INSTDIR", t "$INSTDIR")'
  nsExec::ExecToLog `${PATH_PS} if ($$r.Count -ne $$s.Count) { $$n=$$r -join ';'; if (-not $$n -and $$env:NEXUS_PATH_DELETE_EMPTY -eq '1') { $$k.DeleteValue('Path') } else { $$k.SetValue('Path',$$n,$$t) } }"`
  Pop $0
  StrCmp $0 "0" pathRemoved
    DetailPrint "Could not remove $INSTDIR from the user PATH ($0); PATH was left unchanged."
    Return
  pathRemoved:
  SendMessage ${HWND_BROADCAST} ${WM_SETTINGCHANGE} 0 "STR:Environment" /TIMEOUT=5000
FunctionEnd

Section "IAPro Nexus" SecMain
  SetOutPath "$INSTDIR"
  File "payload\nexus.exe"
  FileOpen $0 "$INSTDIR\.nexus-nsis" w
  FileClose $0
  File /nonfatal "payload\ai.exe"
  File /nonfatal "payload\nexus-desktop.exe"
  File /nonfatal "payload\nexus-hud.exe"

  Call CaptureOriginalUserPath
  Call AddToUserPath

  IfFileExists "$INSTDIR\nexus-desktop.exe" 0 skipDesktop
    IfFileExists "$DESKTOP\IAPro Nexus.lnk" skipDesktop
    CreateShortcut "$DESKTOP\IAPro Nexus.lnk" "$INSTDIR\nexus-desktop.exe"
    WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "CreatedDesktopShortcut" 1
  skipDesktop:

  WriteUninstaller "$INSTDIR\Uninstall.exe"

  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "DisplayName" "IAPro Nexus"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "QuietUninstallString" '"$INSTDIR\Uninstall.exe" /S'
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "NoModify" 1
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "NoRepair" 1
SectionEnd

Section "Uninstall"
  Delete "$INSTDIR\nexus.exe"
  Delete "$INSTDIR\.nexus-nsis"
  Delete "$INSTDIR\ai.exe"
  Delete "$INSTDIR\nexus-desktop.exe"
  Delete "$INSTDIR\nexus-hud.exe"
  Delete "$INSTDIR\Uninstall.exe"
  ClearErrors
  ReadRegDWORD $0 HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "CreatedDesktopShortcut"
  IfErrors skipDeleteDesktopShortcut
  IntCmp $0 1 0 skipDeleteDesktopShortcut skipDeleteDesktopShortcut
  Delete "$DESKTOP\IAPro Nexus.lnk"
skipDeleteDesktopShortcut:
  Call un.RemoveFromUserPath
  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus"
  RMDir "$INSTDIR"
SectionEnd
