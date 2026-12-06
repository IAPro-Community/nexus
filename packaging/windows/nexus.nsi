; IAPro Nexus Windows installer (NSIS)
; Built by CI job "Windows NSIS installer". Output: nexus-setup-Windows_x86_64.exe

!include "MUI2.nsh"
!include "WinMessages.nsh"

; Optional: makensis /DVERSION=1.0.0-beta.3 nexus.nsi
!ifndef VERSION
  !define VERSION "dev"
!endif

Name "IAPro Nexus"
OutFile "nexus-setup-Windows_x86_64.exe"
Unicode True
InstallDir "$LOCALAPPDATA\Programs\IAPro Nexus"
RequestExecutionLevel user
SetCompressor /SOLID lzma

!define MUI_ICON "..\..\favicon.ico"
!define MUI_UNICON "..\..\favicon.ico"
!define MUI_ABORTWARNING
; Offer to open Nexus right away: without this, a CLI-only install leaves the
; user with nothing obvious to click.
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_TEXT "$(LaunchNexus)"
!define MUI_FINISHPAGE_RUN_FUNCTION LaunchNexus
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
; First language is the fallback; NSIS picks PortugueseBR on pt-BR systems.
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "PortugueseBR"

LangString LaunchNexus ${LANG_ENGLISH} "Open IAPro Nexus"
LangString LaunchNexus ${LANG_PORTUGUESEBR} "Abrir o IAPro Nexus"
LangString OpenShortcut ${LANG_ENGLISH} "IAPro Nexus"
LangString OpenShortcut ${LANG_PORTUGUESEBR} "IAPro Nexus"
LangString UninstallShortcut ${LANG_ENGLISH} "Uninstall IAPro Nexus"
LangString UninstallShortcut ${LANG_PORTUGUESEBR} "Desinstalar o IAPro Nexus"

Function LaunchNexus
  IfFileExists "$INSTDIR\nexus-desktop.exe" 0 launchCli
    Exec '"$INSTDIR\nexus-desktop.exe"'
    Return
  launchCli:
    ; `nexus` with no arguments opens the Web Workspace in the default browser.
    Exec '"$INSTDIR\nexus.exe"'
FunctionEnd

Function AddToUserPath
  ReadRegStr $0 HKCU "Environment" "Path"
  StrCmp $0 "" emptyPath
  ; Skip if already present
  Push $0
  Push "$INSTDIR"
  Call StrStr
  Pop $1
  StrCmp $1 "" appendPath donePath
emptyPath:
  WriteRegExpandStr HKCU "Environment" "Path" "$INSTDIR"
  Goto broadcast
appendPath:
  WriteRegExpandStr HKCU "Environment" "Path" "$0;$INSTDIR"
broadcast:
  SendMessage ${HWND_BROADCAST} ${WM_SETTINGCHANGE} 0 "STR:Environment" /TIMEOUT=5000
donePath:
FunctionEnd

Function un.RemoveFromUserPath
  ReadRegStr $0 HKCU "Environment" "Path"
  StrCmp $0 "" doneRemove
  Push $0
  Push "$INSTDIR"
  Call un.StrStr
  Pop $1
  StrCmp $1 "" doneRemove
  StrCpy $2 "$INSTDIR;"
  Push $0
  Push $2
  Call un.StrStr
  Pop $1
  StrCmp $1 "" tryTrailing
  StrLen $3 $2
  StrLen $4 $0
  StrLen $5 $1
  IntOp $6 $4 - $5
  StrCpy $7 $0 $6
  StrCpy $8 $1 "" $3
  StrCpy $0 "$7$8"
  Goto writePath
tryTrailing:
  StrCpy $2 ";$INSTDIR"
  Push $0
  Push $2
  Call un.StrStr
  Pop $1
  StrCmp $1 "" exactPath
  StrLen $3 $2
  StrLen $4 $0
  StrLen $5 $1
  IntOp $6 $4 - $5
  StrCpy $7 $0 $6
  StrCpy $8 $1 "" $3
  StrCpy $0 "$7$8"
  Goto writePath
exactPath:
  StrCmp $0 "$INSTDIR" 0 doneRemove
  StrCpy $0 ""
writePath:
  WriteRegExpandStr HKCU "Environment" "Path" "$0"
  SendMessage ${HWND_BROADCAST} ${WM_SETTINGCHANGE} 0 "STR:Environment" /TIMEOUT=5000
doneRemove:
FunctionEnd

; Simple substring search (Haystack on stack, Needle on stack).
; NSIS uninstaller sections may only call "un." functions, so the same body is
; emitted twice: StrStr for the installer, un.StrStr for the uninstaller.
!macro DefineStrStr PREFIX
Function ${PREFIX}StrStr
  Exch $R1 ; needle
  Exch
  Exch $R2 ; haystack
  Push $R3
  Push $R4
  Push $R5
  StrLen $R3 $R1
  StrCpy $R4 0
loop:
  StrCpy $R5 $R2 $R3 $R4
  StrCmp $R5 $R1 found
  StrCmp $R5 "" notfound
  IntOp $R4 $R4 + 1
  Goto loop
found:
  StrCpy $R1 $R2 "" $R4
  Goto done
notfound:
  StrCpy $R1 ""
done:
  Pop $R5
  Pop $R4
  Pop $R3
  Pop $R2
  Exch $R1
FunctionEnd
!macroend
!insertmacro DefineStrStr ""
!insertmacro DefineStrStr "un."

Section "IAPro Nexus" SecMain
  SetOutPath "$INSTDIR"
  File "payload\nexus.exe"
  FileOpen $0 "$INSTDIR\.nexus-nsis" w
  FileClose $0
  File /nonfatal "payload\ai.exe"
  File /nonfatal "payload\nexus-desktop.exe"
  File /nonfatal "payload\nexus-hud.exe"

  ; nexus.exe carries no icon resource, so shortcuts point at the brand icon.
  File "/oname=nexus.ico" "..\..\favicon.ico"

  Call AddToUserPath

  ; Desktop and Start Menu entries always exist. "IAPro Nexus" opens the
  ; Desktop shell when it is shipped, otherwise the CLI, whose default command
  ; opens the Web Workspace. With the Desktop shell the Web Workspace keeps its
  ; own "IAPro Nexus (Web)" entry instead of losing its shortcut to the shell.
  CreateDirectory "$SMPROGRAMS\IAPro Nexus"
  IfFileExists "$INSTDIR\nexus-desktop.exe" 0 shortcutsCli
    CreateShortcut "$DESKTOP\IAPro Nexus.lnk" "$INSTDIR\nexus-desktop.exe"
    CreateShortcut "$SMPROGRAMS\IAPro Nexus\$(OpenShortcut).lnk" "$INSTDIR\nexus-desktop.exe"
    CreateShortcut "$DESKTOP\IAPro Nexus (Web).lnk" "$INSTDIR\nexus.exe" "" "$INSTDIR\nexus.ico" 0
    CreateShortcut "$SMPROGRAMS\IAPro Nexus\IAPro Nexus (Web).lnk" "$INSTDIR\nexus.exe" "" "$INSTDIR\nexus.ico" 0
    Goto shortcutsDone
  shortcutsCli:
    CreateShortcut "$DESKTOP\IAPro Nexus.lnk" "$INSTDIR\nexus.exe" "" "$INSTDIR\nexus.ico" 0
    CreateShortcut "$SMPROGRAMS\IAPro Nexus\$(OpenShortcut).lnk" "$INSTDIR\nexus.exe" "" "$INSTDIR\nexus.ico" 0
    ; "IAPro Nexus" already opens the Web Workspace; drop a leftover duplicate.
    Delete "$DESKTOP\IAPro Nexus (Web).lnk"
    Delete "$SMPROGRAMS\IAPro Nexus\IAPro Nexus (Web).lnk"
  shortcutsDone:
  CreateShortcut "$SMPROGRAMS\IAPro Nexus\$(UninstallShortcut).lnk" "$INSTDIR\Uninstall.exe"

  WriteUninstaller "$INSTDIR\Uninstall.exe"

  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "DisplayIcon" "$INSTDIR\nexus.ico"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "Publisher" "IAPro"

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
  Delete "$INSTDIR\nexus.ico"
  Delete "$DESKTOP\IAPro Nexus.lnk"
  Delete "$DESKTOP\IAPro Nexus (Web).lnk"
  Delete "$SMPROGRAMS\IAPro Nexus\*.lnk"
  RMDir "$SMPROGRAMS\IAPro Nexus"
  Call un.RemoveFromUserPath
  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus"
  RMDir "$INSTDIR"
SectionEnd
