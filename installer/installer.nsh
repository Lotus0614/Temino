; Temino's NSIS hooks.
;
; The installer always adds a Start menu shortcut and an uninstall entry.
; The desktop shortcut is otherwise only offered on the wizard's last page,
; which a silent install (/S) skips, so create it here for every install.

!macro customInstall
  CreateShortCut "$DESKTOP\Temino.lnk" "$INSTDIR\Temino.exe"
!macroend

!macro customUnInstall
  Delete "$DESKTOP\Temino.lnk"
!macroend
