; LaggingVPN Hardened Commercial-Safe Windows Installer (NSIS 3.13, zlib/libpng license)
; - Unicode + Admin-only Program Files (x64) installation
; - Strict $SYSDIR paths & quoted Service binPath (no Unquoted Service Path / PATH hijack)
; - Explicit file list & non-recursive uninstall (never RMDir /r $INSTDIR)
; - Registers LaggingVPND Windows Service with auto-restart on failure

Unicode true
SetCompressor /SOLID lzma

!include "MUI2.nsh"
!include "x64.nsh"

!define APP_NAME "LaggingVPN"
!define APP_VERSION "0.3.3"
!define APP_PUBLISHER "LaggingVPN"
!define APP_EXE "LaggingVPN.exe"
!define SERVICE_NAME "LaggingVPND"
!define UNINST_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\${APP_NAME}"

Name "${APP_NAME} ${APP_VERSION}"
OutFile "..\dist\installer\LaggingVPN-Setup-${APP_VERSION}.exe"
InstallDir "$PROGRAMFILES64\${APP_NAME}"
InstallDirRegKey HKLM "${UNINST_KEY}" "InstallLocation"
RequestExecutionLevel admin
ShowInstDetails show
ShowUninstDetails show

; PE Version Metadata (improves Windows Defender / SmartScreen reputation)
VIProductVersion "${APP_VERSION}.0"
VIAddVersionKey /LANG=1033 "ProductName" "${APP_NAME}"
VIAddVersionKey /LANG=1033 "CompanyName" "${APP_PUBLISHER}"
VIAddVersionKey /LANG=1033 "FileDescription" "${APP_NAME} Windows Installer"
VIAddVersionKey /LANG=1033 "FileVersion" "${APP_VERSION}.0"
VIAddVersionKey /LANG=1033 "ProductVersion" "${APP_VERSION}.0"
VIAddVersionKey /LANG=1033 "LegalCopyright" "Copyright (c) ${APP_PUBLISHER}"

; Modern UI configuration with custom icon
!define MUI_ICON "..\desktop\build\windows\icon.ico"
!define MUI_UNICON "..\desktop\build\windows\icon.ico"
!define MUI_ABORTWARNING
; Launch UI de-elevated as interactive user (never run WebView2 UI / DPAPI store as Admin)
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_FUNCTION "LaunchAsUser"
!define MUI_FINISHPAGE_RUN_TEXT "Launch ${APP_NAME}"

!insertmacro MUI_PAGE_WELCOME
; Directory page intentionally omitted: SYSTEM service binaries must stay in Program Files (Admin ACL)
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH

!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "English"

Function .onInit
  ${IfNot} ${RunningX64}
    MessageBox MB_OK|MB_ICONSTOP "${APP_NAME} requires 64-bit Windows."
    Abort
  ${EndIf}
  SetRegView 64
  SetShellVarContext all
FunctionEnd

Function LaunchAsUser
  ; Explorer runs under the interactive user's non-elevated desktop token
  Exec '"$WINDIR\explorer.exe" "$INSTDIR\${APP_EXE}"'
FunctionEnd

Section "Install" SecMain
  SectionIn RO
  SetRegView 64
  SetShellVarContext all

  ; Stop any running processes and previous service cleanly before overwriting binaries
  DetailPrint "Stopping existing tunnel service and client..."
  nsExec::ExecToLog '"$SYSDIR\sc.exe" stop ${SERVICE_NAME}'
  nsExec::ExecToLog '"$SYSDIR\taskkill.exe" /F /IM ${APP_EXE}'
  nsExec::ExecToLog '"$SYSDIR\taskkill.exe" /F /IM lagging-vpnd.exe'
  nsExec::ExecToLog '"$SYSDIR\taskkill.exe" /F /IM sing-box.exe'
  Sleep 500

  SetOutPath "$INSTDIR"

  ; Explicit file list ONLY (never wildcards or .bat files)
!ifndef UI_EXE_PATH
  !define UI_EXE_PATH "..\dist\windows\LaggingVPN.exe"
!endif
  File "/oname=LaggingVPN.exe" "${UI_EXE_PATH}"
  File "..\dist\windows\lagging-vpnd.exe"
  File "..\dist\windows\sing-box.exe"
  File "..\dist\windows\wintun.dll"

  WriteUninstaller "$INSTDIR\Uninstall.exe"

  ; Start Menu & Desktop shortcuts
  CreateDirectory "$SMPROGRAMS\${APP_NAME}"
  CreateShortCut "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}" "" "$INSTDIR\${APP_EXE}" 0
  CreateShortCut "$SMPROGRAMS\${APP_NAME}\Uninstall ${APP_NAME}.lnk" "$INSTDIR\Uninstall.exe"
  CreateShortCut "$DESKTOP\${APP_NAME}.lnk" "$INSTDIR\${APP_EXE}" "" "$INSTDIR\${APP_EXE}" 0

  ; Register or update LaggingVPND Windows Service cleanly (avoids error 1072 on upgrade)
  DetailPrint "Configuring ${SERVICE_NAME} Windows Service..."
  nsExec::ExecToLog '"$SYSDIR\sc.exe" create ${SERVICE_NAME} binPath= "\"$INSTDIR\lagging-vpnd.exe\"" start= auto DisplayName= "LaggingVPN Tunnel Service"'
  nsExec::ExecToLog '"$SYSDIR\sc.exe" config ${SERVICE_NAME} binPath= "\"$INSTDIR\lagging-vpnd.exe\"" start= auto DisplayName= "LaggingVPN Tunnel Service"'
  nsExec::ExecToLog '"$SYSDIR\sc.exe" description ${SERVICE_NAME} "Encrypted TCP/UDP tunnel service for LaggingVPN"'
  nsExec::ExecToLog '"$SYSDIR\sc.exe" failure ${SERVICE_NAME} reset= 86400 actions= restart/5000/restart/5000/""/0'
  nsExec::ExecToLog '"$SYSDIR\sc.exe" start ${SERVICE_NAME}'

  ; Add/Remove Programs registration
  WriteRegStr HKLM "${UNINST_KEY}" "DisplayName" "${APP_NAME}"
  WriteRegStr HKLM "${UNINST_KEY}" "DisplayVersion" "${APP_VERSION}"
  WriteRegStr HKLM "${UNINST_KEY}" "Publisher" "${APP_PUBLISHER}"
  WriteRegStr HKLM "${UNINST_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKLM "${UNINST_KEY}" "DisplayIcon" "$INSTDIR\${APP_EXE}"
  WriteRegStr HKLM "${UNINST_KEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegDWORD HKLM "${UNINST_KEY}" "NoModify" 1
  WriteRegDWORD HKLM "${UNINST_KEY}" "NoRepair" 1
SectionEnd

Function un.onInit
  SetRegView 64
  SetShellVarContext all
FunctionEnd

Section "Uninstall"
  SetRegView 64
  SetShellVarContext all

  DetailPrint "Stopping ${APP_NAME} and removing ${SERVICE_NAME} service..."
  nsExec::ExecToLog '"$SYSDIR\taskkill.exe" /F /IM ${APP_EXE}'
  nsExec::ExecToLog '"$SYSDIR\sc.exe" stop ${SERVICE_NAME}'
  nsExec::ExecToLog '"$SYSDIR\sc.exe" delete ${SERVICE_NAME}'
  nsExec::ExecToLog '"$SYSDIR\taskkill.exe" /F /IM lagging-vpnd.exe'
  nsExec::ExecToLog '"$SYSDIR\taskkill.exe" /F /IM sing-box.exe'
  Sleep 500

  ; Explicit file deletions ONLY (never RMDir /r "$INSTDIR"!)
  Delete "$INSTDIR\LaggingVPN.exe"
  Delete "$INSTDIR\lagging-vpnd.exe"
  Delete "$INSTDIR\sing-box.exe"
  Delete "$INSTDIR\wintun.dll"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"

  ; Remove shortcuts
  Delete "$SMPROGRAMS\${APP_NAME}\${APP_NAME}.lnk"
  Delete "$SMPROGRAMS\${APP_NAME}\Uninstall ${APP_NAME}.lnk"
  RMDir "$SMPROGRAMS\${APP_NAME}"
  Delete "$DESKTOP\${APP_NAME}.lnk"

  DeleteRegKey HKLM "${UNINST_KEY}"

  ; Prompt before removing user's DPAPI-encrypted server store
  SetShellVarContext current
  IfFileExists "$APPDATA\LaggingVPN\*.*" 0 done_userdata
    MessageBox MB_YESNO|MB_ICONQUESTION|MB_DEFBUTTON2 "Do you also want to remove your saved LaggingVPN encrypted server keys and settings?" IDNO done_userdata
    Delete "$APPDATA\LaggingVPN\nodes.json"
    Delete "$APPDATA\LaggingVPN\reality-client.json"
    RMDir "$APPDATA\LaggingVPN"
  done_userdata:
SectionEnd
