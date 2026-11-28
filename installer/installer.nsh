; Temino's NSIS hooks.
;
; The installer adds a Start menu shortcut and an uninstall entry itself.
; The desktop shortcut is otherwise only offered on the wizard's last page,
; which a silent install (/S) skips, so create it here for every install.
; The "portable" marker keeps configuration, logs and window state in
; <install dir>\data instead of %APPDATA%\Temino.

!macro customInstall
  ; An upgrade runs the previous uninstaller, which moved the data beside
  ; the install folder; put it back inside so the app keeps its portable
  ; layout across updates.
  IfFileExists "$INSTDIR\..\TeminoData\*.*" 0 temino_data_restored
  RMDir /r "$INSTDIR\data"
  Rename "$INSTDIR\..\TeminoData" "$INSTDIR\data"
  temino_data_restored:

  CreateShortCut "$DESKTOP\Temino.lnk" "$INSTDIR\Temino.exe"
  FileOpen $0 "$INSTDIR\portable" w
  FileClose $0
!macroend

!macro customUnInstall
  Delete "$DESKTOP\Temino.lnk"
  ; The uninstaller removes $INSTDIR last. Move the user's data beside it
  ; so an uninstall does not silently delete the apps and logs, and a later
  ; install finds it again.
  IfFileExists "$INSTDIR\data\*.*" 0 temino_data_done
  RMDir /r "$INSTDIR\..\TeminoData"
  Rename "$INSTDIR\data" "$INSTDIR\..\TeminoData"
  temino_data_done:
!macroend
