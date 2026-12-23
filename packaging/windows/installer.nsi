; Agentchi installer for Windows. Per user (no admin rights): %LOCALAPPDATA%\Programs\Agentchi.
; Build: packaging/build-windows.sh  (makensis -DVERSION=x.y.z -DSRC=<dir with exes> installer.nsi)
Unicode true
!include "MUI2.nsh"

!ifndef VERSION
  !define VERSION "0.0.0"
!endif
!ifndef SRC
  !define SRC "."
!endif

Name "Agentchi"
OutFile "${OUT}"
InstallDir "$LOCALAPPDATA\Programs\Agentchi"
InstallDirRegKey HKCU "Software\Agentchi" "InstallDir"
RequestExecutionLevel user
SetCompressor /SOLID lzma
!define MUI_ICON "agentchi.ico"
!define MUI_UNICON "agentchi.ico"
!define MUI_FINISHPAGE_RUN "$INSTDIR\agentchi.exe"
!define MUI_FINISHPAGE_RUN_TEXT "Start Agentchi"

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_LICENSE "${LICENSE}"
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "English"

Section "Agentchi" SecMain
  SectionIn RO
  nsExec::Exec 'taskkill /F /IM agentchi.exe' ; an older copy may be running
  Pop $0
  Sleep 300
  SetOutPath "$INSTDIR"
  File "${SRC}\agentchi.exe"
  File "${SRC}\agentchi-hook.exe"
  File "${LICENSE}"
  WriteUninstaller "$INSTDIR\uninstall.exe"
  CreateShortCut "$SMPROGRAMS\Agentchi.lnk" "$INSTDIR\agentchi.exe"
  WriteRegStr HKCU "Software\Agentchi" "InstallDir" "$INSTDIR"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Agentchi" "DisplayName" "Agentchi"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Agentchi" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Agentchi" "DisplayIcon" "$INSTDIR\agentchi.exe"
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Agentchi" "UninstallString" '"$INSTDIR\uninstall.exe"'
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Agentchi" "Publisher" "Agentchi contributors"
  WriteRegDWORD HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Agentchi" "NoModify" 1
SectionEnd

Section /o "Start with Windows" SecAutostart
  WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Run" "Agentchi" '"$INSTDIR\agentchi.exe"'
SectionEnd

Section "Connect Claude (add hooks to ~/.claude/settings.json)" SecClaude
  IfSilent +2
  ExecWait '"$INSTDIR\agentchi.exe" hooks install'
SectionEnd

Section /o "Connect Codex (add hooks to ~/.codex/hooks.json)" SecCodex
  IfSilent +2
  ExecWait '"$INSTDIR\agentchi.exe" hooks install --agent codex'
SectionEnd

LangString DescMain ${LANG_ENGLISH} "The Agentchi pet and the hook relay."
LangString DescAuto ${LANG_ENGLISH} "Start the pet when you sign in."
LangString DescClaude ${LANG_ENGLISH} "Lets Claude (desktop app and CLI) report to the pet. Other hooks are kept and a backup is saved."
LangString DescCodex ${LANG_ENGLISH} "Lets Codex report to the pet. Open Codex afterwards and run /hooks to trust them."
!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
  !insertmacro MUI_DESCRIPTION_TEXT ${SecMain} $(DescMain)
  !insertmacro MUI_DESCRIPTION_TEXT ${SecAutostart} $(DescAuto)
  !insertmacro MUI_DESCRIPTION_TEXT ${SecClaude} $(DescClaude)
  !insertmacro MUI_DESCRIPTION_TEXT ${SecCodex} $(DescCodex)
!insertmacro MUI_FUNCTION_DESCRIPTION_END

Section "Uninstall"
  nsExec::Exec 'taskkill /F /IM agentchi.exe'
  Pop $0
  ExecWait '"$INSTDIR\agentchi.exe" hooks uninstall'
  ExecWait '"$INSTDIR\agentchi.exe" hooks uninstall --agent codex'
  Delete "$INSTDIR\agentchi.exe"
  Delete "$INSTDIR\agentchi-hook.exe"
  Delete "$INSTDIR\LICENSE"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\Agentchi.lnk"
  DeleteRegValue HKCU "Software\Microsoft\Windows\CurrentVersion\Run" "Agentchi"
  DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\Agentchi"
  DeleteRegKey HKCU "Software\Agentchi"
SectionEnd
