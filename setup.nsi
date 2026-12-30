Name "ModelSwitch"
OutFile "ModelSwitch-Setup-${ARCH}.exe"
Icon "logo.ico"
InstallDir "$LOCALAPPDATA\ModelSwitch"
RequestExecutionLevel user
Page instfiles
UninstPage uninstConfirm
UninstPage instfiles
Section
  SetOutPath $INSTDIR
  File /oname=modelswitch.exe "modelswitch-${ARCH}.exe"
  File logo.ico
  WriteUninstaller "$INSTDIR\uninstall.exe"
  CreateShortcut "$SMPROGRAMS\ModelSwitch.lnk" "$INSTDIR\modelswitch.exe" "" "$INSTDIR\logo.ico"
  CreateShortcut "$DESKTOP\ModelSwitch.lnk" "$INSTDIR\modelswitch.exe" "" "$INSTDIR\logo.ico"
SectionEnd
Section Uninstall
  Delete "$INSTDIR\modelswitch.exe"
  Delete "$INSTDIR\modelswitch.exe.old"
  Delete "$INSTDIR\logo.ico"
  Delete "$INSTDIR\uninstall.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\ModelSwitch.lnk"
  Delete "$DESKTOP\ModelSwitch.lnk"
SectionEnd
