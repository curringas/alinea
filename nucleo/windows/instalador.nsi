; Instalador de Alinea para Windows (NSIS 3). Se genera desde el Mac con mac/construir.sh:
;   makensis -DVERSION=0.2.2 -DEXE=ruta/alinea.exe -DSALIDA=ruta/Alinea-Instalador.exe instalador.nsi
; Instala solo para el usuario (sin permisos de administrador), crea los accesos del menú Inicio y
; del escritorio, y registra el desinstalador en «Aplicaciones instaladas».

Unicode true
SetCompressor /SOLID lzma
RequestExecutionLevel user
!include "MUI2.nsh"

!ifndef VERSION
  !define VERSION "0.0.0"
!endif
!define NOMBRE "Alinea"
!define CLAVE_DESINST "Software\Microsoft\Windows\CurrentVersion\Uninstall\Alinea"

Name "${NOMBRE}"
OutFile "${SALIDA}"
InstallDir "$LOCALAPPDATA\Programs\Alinea"
InstallDirRegKey HKCU "Software\Alinea" "Carpeta"
BrandingText "Alinea ${VERSION}"
VIProductVersion "${VERSION}.0"
VIAddVersionKey /LANG=1034 "ProductName" "Alinea"
VIAddVersionKey /LANG=1034 "FileDescription" "Instalador de Alinea"
VIAddVersionKey /LANG=1034 "FileVersion" "${VERSION}"
VIAddVersionKey /LANG=1034 "ProductVersion" "${VERSION}"
VIAddVersionKey /LANG=1034 "LegalCopyright" "GPL-3.0"

!define MUI_ICON "alinea.ico"
!define MUI_UNICON "alinea.ico"
!define MUI_ABORTWARNING
!define MUI_WELCOMEPAGE_TITLE "Instalar Alinea ${VERSION}"
!define MUI_WELCOMEPAGE_TEXT "Alinea te ayuda a alinear las antenas de un enlace punto a punto guiándote por el sonido.$\r$\n$\r$\nSe instalará solo para tu usuario. Para que el móvil pueda conectarse, Windows te pedirá permiso una vez durante la instalación.$\r$\n$\r$\nPulsa Siguiente para continuar."
!define MUI_FINISHPAGE_RUN "$INSTDIR\Alinea.exe"
!define MUI_FINISHPAGE_RUN_TEXT "Abrir Alinea ahora"
!define MUI_FINISHPAGE_TEXT "Alinea se ha instalado. La encontrarás en el menú Inicio.$\r$\n$\r$\nSi al abrirla Windows pregunta por el cortafuegos, marca Redes privadas y pulsa Permitir acceso: así el móvil podrá conectarse."

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Spanish"

Section "Alinea (necesario)" SecApp
  SectionIn RO
  ; Si hay una Alinea abierta (al actualizar), cerrarla antes de sustituirla.
  nsExec::Exec 'taskkill /IM Alinea.exe /F'
  Sleep 500
  SetOutPath "$INSTDIR"
  File "/oname=Alinea.exe" "${EXE}"
  WriteUninstaller "$INSTDIR\Desinstalar Alinea.exe"
  ; Acceso en el menú Inicio (la consola arranca minimizada y la app la oculta al abrir su ventana).
  CreateShortCut "$SMPROGRAMS\Alinea.lnk" "$INSTDIR\Alinea.exe" "" "$INSTDIR\Alinea.exe" 0 SW_SHOWMINIMIZED "" "Alinea: alinea tus antenas guiándote por el sonido"
  WriteRegStr HKCU "Software\Alinea" "Carpeta" "$INSTDIR"
  ; «Aplicaciones instaladas» (Configuración de Windows)
  WriteRegStr HKCU "${CLAVE_DESINST}" "DisplayName" "Alinea"
  WriteRegStr HKCU "${CLAVE_DESINST}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${CLAVE_DESINST}" "Publisher" "Alinea"
  WriteRegStr HKCU "${CLAVE_DESINST}" "DisplayIcon" "$INSTDIR\Alinea.exe"
  WriteRegStr HKCU "${CLAVE_DESINST}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${CLAVE_DESINST}" "URLInfoAbout" "https://alinea.palabrea.com/"
  WriteRegStr HKCU "${CLAVE_DESINST}" "HelpLink" "https://alinea.palabrea.com/#ayuda"
  WriteRegStr HKCU "${CLAVE_DESINST}" "UninstallString" '"$INSTDIR\Desinstalar Alinea.exe"'
  WriteRegStr HKCU "${CLAVE_DESINST}" "QuietUninstallString" '"$INSTDIR\Desinstalar Alinea.exe" /S'
  WriteRegDWORD HKCU "${CLAVE_DESINST}" "NoModify" 1
  WriteRegDWORD HKCU "${CLAVE_DESINST}" "NoRepair" 1
  WriteRegDWORD HKCU "${CLAVE_DESINST}" "EstimatedSize" 11000
SectionEnd

; Regla del cortafuegos: deja que el móvil se conecte a Alinea, solo desde la red local, en redes
; privadas y públicas (muchas redes de casa están marcadas como «públicas» sin saberlo). Crear la
; regla necesita permiso de administrador: Windows lo pide una vez (si se rechaza, la app pregunta
; al abrirse, como antes). Antes se borran las reglas anteriores de Alinea, incluidas las de
; bloqueo que crea Windows si alguna vez se pulsó «Cancelar» (un bloqueo gana a un permiso).
Section "Permitir que el móvil se conecte (recomendado)" SecCortafuegos
  DetailPrint "Creando la regla del cortafuegos (Windows pedirá permiso)..."
  ExecShellWait "runas" "$SYSDIR\cmd.exe" '/c netsh advfirewall firewall delete rule name=all program="$INSTDIR\Alinea.exe" >nul 2>&1 & netsh advfirewall firewall add rule name="Alinea" description="Permite que el móvil se conecte a Alinea (solo red local)" dir=in action=allow program="$INSTDIR\Alinea.exe" enable=yes profile=private,public remoteip=localsubnet' SW_HIDE
SectionEnd

Section "Acceso directo en el escritorio" SecEscritorio
  CreateShortCut "$DESKTOP\Alinea.lnk" "$INSTDIR\Alinea.exe" "" "$INSTDIR\Alinea.exe" 0 SW_SHOWMINIMIZED "" "Alinea"
SectionEnd

LangString DESC_App ${LANG_SPANISH} "La aplicación Alinea y su acceso en el menú Inicio."
LangString DESC_Escritorio ${LANG_SPANISH} "Un icono de Alinea en el escritorio."
LangString DESC_Cortafuegos ${LANG_SPANISH} "Crea la regla del cortafuegos para que el móvil pueda conectarse a Alinea (solo desde tu red local). Windows te pedirá permiso una vez."
!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
  !insertmacro MUI_DESCRIPTION_TEXT ${SecApp} $(DESC_App)
  !insertmacro MUI_DESCRIPTION_TEXT ${SecEscritorio} $(DESC_Escritorio)
  !insertmacro MUI_DESCRIPTION_TEXT ${SecCortafuegos} $(DESC_Cortafuegos)
!insertmacro MUI_FUNCTION_DESCRIPTION_END

Section "Uninstall"
  nsExec::Exec 'taskkill /IM Alinea.exe /F'
  Sleep 500
  Delete "$INSTDIR\Alinea.exe"
  Delete "$INSTDIR\Desinstalar Alinea.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\Alinea.lnk"
  Delete "$DESKTOP\Alinea.lnk"
  ; Caché de la ventana (WebView2). Las contraseñas guardadas y el catálogo descargado se conservan
  ; por si se vuelve a instalar.
  RMDir /r "$LOCALAPPDATA\Alinea\WebView2"
  RMDir "$LOCALAPPDATA\Alinea"
  DeleteRegKey HKCU "${CLAVE_DESINST}"
  DeleteRegKey HKCU "Software\Alinea"
SectionEnd
