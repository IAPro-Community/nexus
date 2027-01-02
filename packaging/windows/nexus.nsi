; IAPro Nexus Windows installer (NSIS)
; Built by CI job "Windows NSIS installer". Output: nexus-setup-Windows_x86_64.exe

!include "MUI2.nsh"
!include "WinMessages.nsh"

!define NEXUS_UNINSTALL_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus"
Var OwnershipVersion
Var RecordedInstallDir
Var LegacyDefaultUpgrade
Var NexusRunning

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
!if /FileExists "payload\nexus-desktop.exe"
  !define MUI_FINISHPAGE_RUN "$INSTDIR\nexus-desktop.exe"
!endif
!insertmacro MUI_PAGE_FINISH
; The first language is the fallback; NSIS picks the one Windows uses.
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "PortugueseBR"
!insertmacro MUI_LANGUAGE "Spanish"

!macro Text NAME EN PT ES
  LangString ${NAME} ${LANG_ENGLISH} "${EN}"
  LangString ${NAME} ${LANG_PORTUGUESEBR} "${PT}"
  LangString ${NAME} ${LANG_SPANISH} "${ES}"
!macroend
!insertmacro Text Collision "A file already exists here and does not belong to this Nexus installation. Choose a separate folder." "Já existe nesta pasta um arquivo que não é desta instalação do Nexus. Escolha outra pasta." "Ya existe en esta carpeta un archivo que no es de esta instalación de Nexus. Elija otra carpeta."
!insertmacro Text OtherLocation "Nexus is already installed in another folder. Uninstall it first." "O Nexus já está instalado em outra pasta. Desinstale-o primeiro." "Nexus ya está instalado en otra carpeta. Desinstálelo primero."
!insertmacro Text PowerShellFolder "This folder belongs to the Nexus PowerShell installer. Choose another folder." "Esta pasta é do instalador do Nexus por PowerShell. Escolha outra pasta." "Esta carpeta es del instalador de Nexus por PowerShell. Elija otra carpeta."
!insertmacro Text NotOwned "Nexus cannot confirm this installation is its own. No files were removed." "O Nexus não conseguiu confirmar que esta instalação é dele. Nenhum arquivo foi removido." "Nexus no pudo confirmar que esta instalación es suya. No se eliminó ningún archivo."
!insertmacro Text Running "Nexus is open and will be closed to continue. Terminals opened inside it will end." "O Nexus está aberto e será fechado para continuar. Os terminais abertos nele serão encerrados." "Nexus está abierto y se cerrará para continuar. Las terminales abiertas en él finalizarán."
!insertmacro Text NeedWebView "The Nexus window needs Microsoft Edge WebView2, which was not found. Open Microsoft's download page now?" "A janela do Nexus precisa do Microsoft Edge WebView2, que não foi encontrado. Abrir agora a página de download da Microsoft?" "La ventana de Nexus necesita Microsoft Edge WebView2, que no se encontró. ¿Abrir ahora la página de descarga de Microsoft?"

!define WEBVIEW2_CLIENT "{F3017226-FE2A-4295-8BDF-00C3A9A7E4C5}"
!define WEBVIEW2_URL "https://go.microsoft.com/fwlink/p/?LinkId=2124703"

; A running program cannot be opened for writing. Opening changes nothing.
!macro DetectRunning NAME ID
  IfFileExists "$INSTDIR\${NAME}" 0 idle_${ID}
  ClearErrors
  FileOpen $R3 "$INSTDIR\${NAME}" a
  IfErrors 0 +3
  StrCpy $NexusRunning 1
  Goto idle_${ID}
  FileClose $R3
idle_${ID}:
!macroend

!macro RunUserPathHelper MODE
  InitPluginsDir
  File /oname=$PLUGINSDIR\nexus-user-path.ps1 "nexus-user-path.ps1"
  System::Call 'Kernel32::SetEnvironmentVariable(t "NEXUS_PATH_INSTALL_DIR", t "$INSTDIR") i .r1'
  StrCmp $1 "0" 0 +3
  StrCpy $0 "error"
  Goto +3
  nsExec::ExecToLog '"$SYSDIR\WindowsPowerShell\v1.0\powershell.exe" -NoProfile -NonInteractive -ExecutionPolicy Bypass -File "$PLUGINSDIR\nexus-user-path.ps1" ${MODE}'
  Pop $0
!macroend

Function AddToUserPath
  !insertmacro RunUserPathHelper Add
  StrCmp $0 "10" addedPath
  StrCmp $0 "0" donePath
  DetailPrint "Could not add the Nexus directory to PATH (PowerShell exit $0)."
  Goto donePath
addedPath:
  SendMessage ${HWND_BROADCAST} ${WM_SETTINGCHANGE} 0 "STR:Environment" /TIMEOUT=5000
donePath:
FunctionEnd

Function un.RemoveFromUserPath
  ClearErrors
  ReadRegStr $9 HKCU "${NEXUS_UNINSTALL_KEY}" "OwnedUserPathEntry"
  IfErrors doneRemove
  StrCmpS $9 "$INSTDIR" 0 doneRemove
  !insertmacro RunUserPathHelper Remove
  StrCmp $0 "10" removedPath
  StrCmp $0 "0" doneRemove
  DetailPrint "Could not remove the owned Nexus PATH entry (PowerShell exit $0)."
  Goto doneRemove
removedPath:
  SendMessage ${HWND_BROADCAST} ${WM_SETTINGCHANGE} 0 "STR:Environment" /TIMEOUT=5000
doneRemove:
FunctionEnd


; Fingerprints use Windows file time and size. A changed, missing, or unknown
; file is not eligible for replacement/deletion. These are ownership checks,
; not a cryptographic verifier (the release signature is validated separately).
!macro GetOwnedFileStamp NAME FAIL
  ClearErrors
  GetFileTime "$INSTDIR\${NAME}" $R1 $R2
  IfErrors ${FAIL}
  ClearErrors
  FileOpen $R3 "$INSTDIR\${NAME}" r
  IfErrors ${FAIL}
  ClearErrors
  FileSeek $R3 0 END $R4
  IfErrors 0 +3
  FileClose $R3
  Goto ${FAIL}
  FileClose $R3
!macroend

!macro CheckOwnedFile NAME KEY FAIL
  ClearErrors
  ReadRegStr $R0 HKCU "${NEXUS_UNINSTALL_KEY}" "File${KEY}"
  IfErrors ${FAIL}
  !insertmacro GetOwnedFileStamp "${NAME}" ${FAIL}
  StrCmp $R0 "$R1:$R2:$R4" 0 ${FAIL}
!macroend

!macro GuardInstallFile NAME KEY
  IfFileExists "$INSTDIR\${NAME}" 0 installAllowed_${KEY}
  StrCmp $LegacyDefaultUpgrade 1 installAllowed_${KEY}
  !insertmacro CheckOwnedFile "${NAME}" "${KEY}" collision_${KEY}
  Goto installAllowed_${KEY}
collision_${KEY}:
  MessageBox MB_OK|MB_ICONSTOP "${NAME}: $(Collision)" /SD IDOK
  Abort
installAllowed_${KEY}:
!macroend

!macro RecordInstalledFile NAME KEY
  !insertmacro GetOwnedFileStamp "${NAME}" recordFailed_${KEY}
  WriteRegStr HKCU "${NEXUS_UNINSTALL_KEY}" "File${KEY}" "$R1:$R2:$R4"
  Goto recordDone_${KEY}
recordFailed_${KEY}:
  DeleteRegValue HKCU "${NEXUS_UNINSTALL_KEY}" "File${KEY}"
recordDone_${KEY}:
!macroend

Section "IAPro Nexus" SecMain
  StrCpy $LegacyDefaultUpgrade 0
  ClearErrors
  ReadRegStr $RecordedInstallDir HKCU "${NEXUS_UNINSTALL_KEY}" "InstallLocation"
  ReadRegDWORD $OwnershipVersion HKCU "${NEXUS_UNINSTALL_KEY}" "FileOwnershipVersion"
  IfErrors checkLegacyOwner
  StrCmp $OwnershipVersion 1 0 rejectOtherLocation
  StrCmp $RecordedInstallDir "$INSTDIR" 0 rejectOtherLocation
  Goto checkPayloadCollisions
checkLegacyOwner:
  StrCmp $RecordedInstallDir "" checkPayloadCollisions
  StrCmp $RecordedInstallDir "$INSTDIR" 0 rejectOtherLocation
  StrCmp "$LOCALAPPDATA\Programs\IAPro Nexus" "$INSTDIR" 0 checkPayloadCollisions
  IfFileExists "$INSTDIR\.nexus-nsis" 0 checkPayloadCollisions
  StrCpy $LegacyDefaultUpgrade 1
  Goto checkPayloadCollisions
rejectOtherLocation:
  MessageBox MB_OK|MB_ICONSTOP "$(OtherLocation)" /SD IDOK
  Abort
checkPayloadCollisions:
  ; Different ownership journals must never claim the same files.
  IfFileExists "$INSTDIR\.nexus-managed" rejectPowerShellDirectory
  IfFileExists "$INSTDIR\.nexus-owned-files.json" rejectPowerShellDirectory
  Goto checkNativeNames
rejectPowerShellDirectory:
  MessageBox MB_OK|MB_ICONSTOP "$(PowerShellFolder)" /SD IDOK
  Abort
checkNativeNames:
  !insertmacro GuardInstallFile "nexus.exe" "Nexus"
  !insertmacro GuardInstallFile ".nexus-nsis" "Marker"
  !insertmacro GuardInstallFile "Uninstall.exe" "Uninstaller"
  !if /FileExists "payload\ai.exe"
    !insertmacro GuardInstallFile "ai.exe" "Ai"
  !endif
  !if /FileExists "payload\nexus-desktop.exe"
    !insertmacro GuardInstallFile "nexus-desktop.exe" "Desktop"
  !endif
  !if /FileExists "payload\nexus-hud.exe"
    !insertmacro GuardInstallFile "nexus-hud.exe" "Hud"
  !endif
  StrCpy $NexusRunning 0
  !insertmacro DetectRunning "nexus.exe" "Nexus"
  !insertmacro DetectRunning "nexus-desktop.exe" "Desktop"
  !insertmacro DetectRunning "nexus-hud.exe" "Hud"
  StrCmp $NexusRunning 1 0 notRunning
  MessageBox MB_OKCANCEL|MB_ICONEXCLAMATION "$(Running)" /SD IDOK IDOK closeRunning
  Abort
closeRunning:
  nsExec::Exec '"$SYSDIR\taskkill.exe" /F /IM nexus-desktop.exe /IM nexus-hud.exe /IM nexus.exe'
  Pop $0
  Sleep 1500
notRunning:

  SetOutPath "$INSTDIR"
  File "payload\nexus.exe"
  FileOpen $0 "$INSTDIR\.nexus-nsis" w
  FileClose $0
  !insertmacro RecordInstalledFile "nexus.exe" "Nexus"
  !insertmacro RecordInstalledFile ".nexus-nsis" "Marker"
  !if /FileExists "payload\ai.exe"
    File /nonfatal "payload\ai.exe"
    !insertmacro RecordInstalledFile "ai.exe" "Ai"
  !endif
  !if /FileExists "payload\nexus-desktop.exe"
    File /nonfatal "payload\nexus-desktop.exe"
    !insertmacro RecordInstalledFile "nexus-desktop.exe" "Desktop"
  !endif
  !if /FileExists "payload\nexus-hud.exe"
    File /nonfatal "payload\nexus-hud.exe"
    !insertmacro RecordInstalledFile "nexus-hud.exe" "Hud"
  !endif

  Call AddToUserPath

  IfFileExists "$INSTDIR\nexus-desktop.exe" 0 skipDesktop
    IfFileExists "$DESKTOP\IAPro Nexus.lnk" skipDesktop
    CreateShortcut "$DESKTOP\IAPro Nexus.lnk" "$INSTDIR\nexus-desktop.exe"
    WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "CreatedDesktopShortcut" 1
  skipDesktop:

  IfFileExists "$INSTDIR\nexus-desktop.exe" 0 skipStartMenu
    IfFileExists "$SMPROGRAMS\IAPro Nexus.lnk" skipStartMenu
    CreateShortcut "$SMPROGRAMS\IAPro Nexus.lnk" "$INSTDIR\nexus-desktop.exe"
    WriteRegDWORD HKCU "${NEXUS_UNINSTALL_KEY}" "CreatedStartMenuShortcut" 1
  skipStartMenu:

  WriteUninstaller "$INSTDIR\Uninstall.exe"
  !insertmacro RecordInstalledFile "Uninstall.exe" "Uninstaller"
  WriteRegDWORD HKCU "${NEXUS_UNINSTALL_KEY}" "FileOwnershipVersion" 1

  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "DisplayName" "IAPro Nexus"
  WriteRegStr HKCU "${NEXUS_UNINSTALL_KEY}" "Publisher" "IAPro"
  !ifdef VERSION
    WriteRegStr HKCU "${NEXUS_UNINSTALL_KEY}" "DisplayVersion" "${VERSION}"
  !endif
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "QuietUninstallString" '"$INSTDIR\Uninstall.exe" /S'
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "NoModify" 1
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "NoRepair" 1

  ; Windows 11 ships WebView2; older machines may not have it.
  IfFileExists "$INSTDIR\nexus-desktop.exe" 0 webViewDone
  ReadRegStr $0 HKLM "SOFTWARE\WOW6432Node\Microsoft\EdgeUpdate\Clients\${WEBVIEW2_CLIENT}" "pv"
  StrCmp $0 "" 0 webViewDone
  ReadRegStr $0 HKCU "Software\Microsoft\EdgeUpdate\Clients\${WEBVIEW2_CLIENT}" "pv"
  StrCmp $0 "" 0 webViewDone
  MessageBox MB_YESNO|MB_ICONQUESTION "$(NeedWebView)" /SD IDNO IDNO webViewDone
  ExecShell "open" "${WEBVIEW2_URL}"
webViewDone:
SectionEnd

Section "Uninstall"
  ClearErrors
  ReadRegStr $RecordedInstallDir HKCU "${NEXUS_UNINSTALL_KEY}" "InstallLocation"
  ReadRegDWORD $OwnershipVersion HKCU "${NEXUS_UNINSTALL_KEY}" "FileOwnershipVersion"
  IfErrors rejectUninstall
  StrCmp $OwnershipVersion 1 0 rejectUninstall
  StrCmp $RecordedInstallDir "$INSTDIR" 0 rejectUninstall
  !insertmacro CheckOwnedFile ".nexus-nsis" "Marker" rejectUninstall
  IfFileExists "$INSTDIR\.nexus-managed" rejectUninstall
  IfFileExists "$INSTDIR\.nexus-owned-files.json" rejectUninstall
  Goto removeOwnedPayloads
rejectUninstall:
  MessageBox MB_OK|MB_ICONSTOP "$(NotOwned)" /SD IDOK
  Abort
removeOwnedPayloads:
  ; Release the installation working directory before attempting RMDir.
  SetOutPath "$TEMP"
  !insertmacro CheckOwnedFile "nexus.exe" "Nexus" skipNexus
  Delete "$INSTDIR\nexus.exe"
skipNexus:
  !insertmacro CheckOwnedFile "ai.exe" "Ai" skipAi
  Delete "$INSTDIR\ai.exe"
skipAi:
  !insertmacro CheckOwnedFile "nexus-desktop.exe" "Desktop" skipDesktopBinary
  Delete "$INSTDIR\nexus-desktop.exe"
skipDesktopBinary:
  !insertmacro CheckOwnedFile "nexus-hud.exe" "Hud" skipHud
  Delete "$INSTDIR\nexus-hud.exe"
skipHud:
  !insertmacro CheckOwnedFile "Uninstall.exe" "Uninstaller" skipUninstaller
  Delete "$INSTDIR\Uninstall.exe"
skipUninstaller:
  Delete "$INSTDIR\.nexus-nsis"
  ClearErrors
  ReadRegDWORD $0 HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "CreatedDesktopShortcut"
  IfErrors skipDeleteDesktopShortcut
  IntCmp $0 1 0 skipDeleteDesktopShortcut skipDeleteDesktopShortcut
  Delete "$DESKTOP\IAPro Nexus.lnk"
skipDeleteDesktopShortcut:
  ClearErrors
  ReadRegDWORD $0 HKCU "${NEXUS_UNINSTALL_KEY}" "CreatedStartMenuShortcut"
  IfErrors skipDeleteStartMenu
  IntCmp $0 1 0 skipDeleteStartMenu skipDeleteStartMenu
  Delete "$SMPROGRAMS\IAPro Nexus.lnk"
skipDeleteStartMenu:
  ClearErrors
  RMDir "$INSTDIR"
  IfErrors retainPath
  Call un.RemoveFromUserPath
retainPath:
  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus"
SectionEnd
