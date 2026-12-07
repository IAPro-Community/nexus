; IAPro Nexus Windows installer (NSIS)
; Built by CI job "Windows NSIS installer". Output: nexus-setup-Windows_x86_64.exe

!include "MUI2.nsh"
!include "WinMessages.nsh"

!define NEXUS_UNINSTALL_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus"
Var OwnershipVersion
Var RecordedInstallDir
Var LegacyDefaultUpgrade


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
  MessageBox MB_OK|MB_ICONSTOP "The file ${NAME} already exists and is not owned by this Nexus installation. Choose a separate folder." /SD IDOK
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
  MessageBox MB_OK|MB_ICONSTOP "An existing Nexus installation is registered in another folder. Uninstall it first." /SD IDOK
  Abort
checkPayloadCollisions:
  ; Different ownership journals must never claim the same files.
  IfFileExists "$INSTDIR\.nexus-managed" rejectPowerShellDirectory
  IfFileExists "$INSTDIR\.nexus-owned-files.json" rejectPowerShellDirectory
  Goto checkNativeNames
rejectPowerShellDirectory:
  MessageBox MB_OK|MB_ICONSTOP "This folder belongs to the Nexus PowerShell installer. Choose another folder." /SD IDOK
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

  WriteUninstaller "$INSTDIR\Uninstall.exe"
  !insertmacro RecordInstalledFile "Uninstall.exe" "Uninstaller"
  WriteRegDWORD HKCU "${NEXUS_UNINSTALL_KEY}" "FileOwnershipVersion" 1

  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "DisplayName" "IAPro Nexus"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "QuietUninstallString" '"$INSTDIR\Uninstall.exe" /S'
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "NoModify" 1
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus" "NoRepair" 1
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
  MessageBox MB_OK|MB_ICONSTOP "Nexus cannot establish ownership of this installation. No files were removed." /SD IDOK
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
  RMDir "$INSTDIR"
  IfErrors retainPath
  Call un.RemoveFromUserPath
retainPath:
  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\IAPro Nexus"
SectionEnd
