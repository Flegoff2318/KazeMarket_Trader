Unicode true
RequestExecutionLevel user
SetCompressor /SOLID lzma

!include "MUI2.nsh"
!include "LogicLib.nsh"
!include "x64.nsh"

!define PRODUCT "KazeMarket Trader"
!define APP_NAME "KazeMarketTrader.exe"
!define APP_ICON "KazeMarketTrader.ico"
!define APP_ICON_SOURCE "${__FILEDIR__}\..\assets\kazemarket.ico"
!define UNINSTALLER_NAME "Uninstall.exe"
!define PROJECT_URL "https://github.com/Flegoff2318/KazeMarket_Trader"

!ifndef INSTALL_ROOT
  !define INSTALL_ROOT "$LOCALAPPDATA\Programs\KazeMarketTrader"
!endif
!ifndef UNINSTALL_KEY
  !define UNINSTALL_KEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\KazeMarketTrader"
!endif
!ifndef SHORTCUT
  !define SHORTCUT "$SMPROGRAMS\KazeMarket Trader.lnk"
!endif

Name "${PRODUCT}"
OutFile "${SETUP_EXE}"
InstallDir "${INSTALL_ROOT}"
VIProductVersion "${APP_VERSION}.0"
VIAddVersionKey "ProductName" "${PRODUCT}"
VIAddVersionKey "FileDescription" "${PRODUCT} Setup"
VIAddVersionKey "FileVersion" "${APP_VERSION}"
VIAddVersionKey "ProductVersion" "${APP_VERSION}"
VIAddVersionKey "LegalCopyright" "Copyright (c) 2026 Flegoff2318"

!define MUI_ABORTWARNING
!define MUI_ICON "${APP_ICON_SOURCE}"
!define MUI_UNICON "${APP_ICON_SOURCE}"
!define MUI_FINISHPAGE_RUN "$INSTDIR\${APP_NAME}"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "French"
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "German"
!insertmacro MUI_LANGUAGE "Spanish"

LangString ArchitectureRequired ${LANG_FRENCH} "Ce programme d’installation nécessite Windows 64 bits."
LangString ArchitectureRequired ${LANG_ENGLISH} "This setup requires 64-bit Windows."
LangString ArchitectureRequired ${LANG_GERMAN} "Dieses Setup benötigt 64-Bit-Windows."
LangString ArchitectureRequired ${LANG_SPANISH} "Este instalador requiere Windows de 64 bits."

LangString EdgeRequired ${LANG_FRENCH} "Installez Microsoft Edge, puis relancez ce programme d’installation."
LangString EdgeRequired ${LANG_ENGLISH} "Install Microsoft Edge, then run this setup again."
LangString EdgeRequired ${LANG_GERMAN} "Installieren Sie Microsoft Edge und starten Sie dieses Setup erneut."
LangString EdgeRequired ${LANG_SPANISH} "Instala Microsoft Edge y vuelve a ejecutar este instalador."

LangString CloseApp ${LANG_FRENCH} "Fermez KazeMarket Trader, puis réessayez. Vérifiez que vous avez accès au dossier d’installation."
LangString CloseApp ${LANG_ENGLISH} "Close KazeMarket Trader and try again. Check that you can access the installation folder."
LangString CloseApp ${LANG_GERMAN} "Schließen Sie KazeMarket Trader und versuchen Sie es erneut. Prüfen Sie den Zugriff auf den Installationsordner."
LangString CloseApp ${LANG_SPANISH} "Cierra KazeMarket Trader e inténtalo de nuevo. Comprueba que tienes acceso a la carpeta de instalación."

LangString SetupFailed ${LANG_FRENCH} "Impossible de terminer l’installation. Vérifiez vos droits d’accès et l’espace disque, puis réessayez."
LangString SetupFailed ${LANG_ENGLISH} "Setup could not finish. Check access permissions and available disk space, then try again."
LangString SetupFailed ${LANG_GERMAN} "Die Installation konnte nicht abgeschlossen werden. Prüfen Sie Berechtigungen und freien Speicherplatz."
LangString SetupFailed ${LANG_SPANISH} "No se pudo completar la instalación. Comprueba los permisos y el espacio disponible e inténtalo de nuevo."

LangString UninstallFailed ${LANG_FRENCH} "La désinstallation a échoué. Fermez KazeMarket Trader et réessayez."
LangString UninstallFailed ${LANG_ENGLISH} "Uninstall failed. Close KazeMarket Trader and try again."
LangString UninstallFailed ${LANG_GERMAN} "Die Deinstallation ist fehlgeschlagen. Schließen Sie KazeMarket Trader und versuchen Sie es erneut."
LangString UninstallFailed ${LANG_SPANISH} "No se pudo desinstalar. Cierra KazeMarket Trader e inténtalo de nuevo."

Function .onInit
  ${IfNot} ${RunningX64}
    MessageBox MB_OK|MB_ICONSTOP "$(ArchitectureRequired)" /SD IDOK
    SetErrorLevel 1
    Abort
  ${EndIf}
  SetShellVarContext current
  SetRegView 64
  IfFileExists "$PROGRAMFILES32\Microsoft\Edge\Application\msedge.exe" edge_found
  IfFileExists "$PROGRAMFILES64\Microsoft\Edge\Application\msedge.exe" edge_found
  IfFileExists "$LOCALAPPDATA\Microsoft\Edge\Application\msedge.exe" edge_found
  MessageBox MB_OK|MB_ICONSTOP "$(EdgeRequired)" /SD IDOK
  SetErrorLevel 1
  Abort
edge_found:
FunctionEnd

Section
  ClearErrors
  SetOutPath "$INSTDIR"
  IfErrors failed
  File /oname=KazeMarketTrader.new.exe "${APP_EXE}"
  IfErrors failed

  ; Stage the update in the same directory so a locked target can remain intact.
  System::Call 'kernel32::MoveFileExW(w "$INSTDIR\KazeMarketTrader.new.exe", w "$INSTDIR\${APP_NAME}", i 9) i.r0'
  ${If} $0 = 0
    Delete "$INSTDIR\KazeMarketTrader.new.exe"
    MessageBox MB_OK|MB_ICONSTOP "$(CloseApp)" /SD IDOK
    SetErrorLevel 1
    Abort
  ${EndIf}

  ClearErrors
  File /oname=${APP_ICON} "${APP_ICON_SOURCE}"
  File "${__FILEDIR__}\..\LICENSE"
  File "${__FILEDIR__}\..\THIRD_PARTY_NOTICES.md"
  WriteUninstaller "$INSTDIR\${UNINSTALLER_NAME}"
  CreateShortcut "${SHORTCUT}" "$INSTDIR\${APP_NAME}" "" "$INSTDIR\${APP_ICON}" 0
  IfErrors failed

  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayName" "${PRODUCT}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayVersion" "${APP_VERSION}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "DisplayIcon" "$INSTDIR\${APP_ICON}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "URLInfoAbout" "${PROJECT_URL}"
  WriteRegStr HKCU "${UNINSTALL_KEY}" "UninstallString" '"$INSTDIR\${UNINSTALLER_NAME}"'
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINSTALL_KEY}" "NoRepair" 1
  IfErrors failed
  Goto done

failed:
  MessageBox MB_OK|MB_ICONSTOP "$(SetupFailed)" /SD IDOK
  SetErrorLevel 1
  Abort
done:
SectionEnd

Function un.onInit
  SetShellVarContext current
  SetRegView 64
FunctionEnd

Section "Uninstall"
  ClearErrors
  Delete "$INSTDIR\${APP_NAME}"
  IfErrors failed
  Delete "${SHORTCUT}"
  Delete "$INSTDIR\${APP_ICON}"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\THIRD_PARTY_NOTICES.md"
  Delete "$INSTDIR\${UNINSTALLER_NAME}"
  IfErrors failed
  DeleteRegKey HKCU "${UNINSTALL_KEY}"
  ; The application stores portfolio files under APPDATA.
  RMDir "$INSTDIR"
  Goto done

failed:
  MessageBox MB_OK|MB_ICONSTOP "$(UninstallFailed)" /SD IDOK
  SetErrorLevel 1
  Abort
done:
SectionEnd
