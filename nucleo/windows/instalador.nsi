; Instalador de Alinea para Windows (NSIS 3). Se genera desde el Mac con mac/construir.sh:
;   makensis -DVERSION=0.2.2 -DEXE=ruta/alinea.exe -DSALIDA=ruta/Alinea-Instalador.exe instalador.nsi
; Instalación normal de Windows: pide permiso UNA vez al empezar (aviso de Windows con el nombre
; del instalador), instala en Archivos de programa para todos los usuarios, crea los accesos del
; menú Inicio y del escritorio, la regla del cortafuegos y el desinstalador.

Unicode true
SetCompressor /SOLID lzma
RequestExecutionLevel admin
!include "MUI2.nsh"
!include "nsDialogs.nsh"
!include "LogicLib.nsh"

!ifndef VERSION
  !define VERSION "0.0.0"
!endif
!define NOMBRE "Alinea"
!define CLAVE_DESINST "Software\Microsoft\Windows\CurrentVersion\Uninstall\Alinea"

Name "${NOMBRE}"
OutFile "${SALIDA}"
InstallDir "$PROGRAMFILES64\Alinea"
InstallDirRegKey HKLM "Software\Alinea" "Carpeta"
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
!define MUI_WELCOMEPAGE_TEXT "Alinea te ayuda a alinear las antenas de un enlace punto a punto guiándote por el sonido.$\r$\n$\r$\nPulsa Siguiente para continuar."
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_FUNCTION AbrirSinPermisos
!define MUI_FINISHPAGE_RUN_TEXT "Abrir Alinea ahora"
!define MUI_FINISHPAGE_TEXT "Alinea se ha instalado. La encontrarás en el menú Inicio.$\r$\n$\r$\nSi al abrirla Windows pregunta por el cortafuegos, marca Redes privadas y pulsa Permitir acceso: así el móvil podrá conectarse."

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
Page custom PaginaPrivacidad PaginaPrivacidadSalir
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Spanish"

Var CasillaInformes
Var EstadoInformes   ; ${BST_CHECKED} = enviar informes automáticos y aviso de uso

Function .onInit
  ; Privacidad: por defecto activados, salvo que ya estuvieran desactivados: primero lo elegido en
  ; la app por este usuario y, si no, lo marcado en una instalación anterior (carpeta común).
  StrCpy $EstadoInformes ${BST_CHECKED}
  SetShellVarContext current
  StrCpy $2 "$APPDATA\Alinea\informes-automaticos"
  SetShellVarContext all
  ${IfNot} ${FileExists} $2
    StrCpy $2 "$APPDATA\Alinea\informes-automaticos"
  ${EndIf}
  ${If} ${FileExists} $2
    FileOpen $0 $2 r
    FileRead $0 $1
    FileClose $0
    StrCpy $1 $1 2   ; sin el salto de línea
    ${If} $1 == "no"
      StrCpy $EstadoInformes ${BST_UNCHECKED}
    ${EndIf}
  ${EndIf}
  SetShellVarContext all   ; accesos del menú Inicio y escritorio para todos los usuarios
  SetRegView 64            ; la app es de 64 bits: registro de 64 bits
FunctionEnd

Function un.onInit
  SetShellVarContext all
  SetRegView 64
FunctionEnd

; «Abrir Alinea ahora»: a través del Explorador, para que la app NO herede los permisos de
; administrador del instalador.
Function AbrirSinPermisos
  Exec '"$WINDIR\explorer.exe" "$INSTDIR\Alinea.exe"'
FunctionEnd

; Página de privacidad: qué envía la app y una casilla para desactivarlo (lo exige la firma
; gratuita de SignPath Foundation, que se volverá a pedir). La política completa está en la web (#privacidad).
Function PaginaPrivacidad
  !insertmacro MUI_HEADER_TEXT "Privacidad" "Qué envía Alinea y cómo desactivarlo"
  nsDialogs::Create 1018
  Pop $0
  ${NSD_CreateLabel} 0 0 100% 96u "Para mejorar la app, Alinea envía a alinea.palabrea.com:$\r$\n$\r$\n•  Informes técnicos cuando no encuentra o no reconoce una antena y al conectar con ella: versiones, tipo de conexión y respuestas de la antena, sin contraseñas, cookies, direcciones IP, MAC ni el nombre de tu Wi-Fi.$\r$\n$\r$\n•  Una vez al día, un aviso de uso: un número al azar de esta instalación, la versión de Alinea, el sistema y la versión de la lista de marcas.$\r$\n$\r$\nAdemás consulta la web para avisar de versiones nuevas y actualizar la lista de marcas. Puedes cambiarlo cuando quieras en el pie de la ventana de Alinea."
  Pop $0
  ${NSD_CreateCheckbox} 0 100u 100% 14u "Enviar informes automáticos y el aviso de uso (recomendado)"
  Pop $CasillaInformes
  ${If} $EstadoInformes == ${BST_CHECKED}
    ${NSD_Check} $CasillaInformes
  ${EndIf}
  ${NSD_CreateLink} 0 122u 100% 12u "Política de privacidad completa"
  Pop $0
  ${NSD_OnClick} $0 AbrirPrivacidad
  nsDialogs::Show
FunctionEnd

Function PaginaPrivacidadSalir
  ${NSD_GetState} $CasillaInformes $EstadoInformes
FunctionEnd

Function AbrirPrivacidad
  ExecShell "open" "https://alinea.palabrea.com/#privacidad"
FunctionEnd

; Actualización desde la propia app (instalador con /S, sin ventanas): al terminar, volver a abrir
; Alinea, también a través del Explorador para que no tenga permisos de administrador.
Function .onInstSuccess
  IfSilent 0 +2
    Exec '"$WINDIR\explorer.exe" "$INSTDIR\Alinea.exe"'
FunctionEnd

; Las versiones 0.2.2 y 0.2.3 se instalaban solo para el usuario: si está, se quita para no dejar dos.
Function QuitarInstalacionDeUsuario
  SetShellVarContext current
  IfFileExists "$LOCALAPPDATA\Programs\Alinea\Alinea.exe" 0 +7
    Delete "$LOCALAPPDATA\Programs\Alinea\Alinea.exe"
    Delete "$LOCALAPPDATA\Programs\Alinea\Desinstalar Alinea.exe"
    RMDir "$LOCALAPPDATA\Programs\Alinea"
    Delete "$SMPROGRAMS\Alinea.lnk"
    Delete "$DESKTOP\Alinea.lnk"
    DeleteRegKey HKCU "${CLAVE_DESINST}"
  DeleteRegKey HKCU "Software\Alinea"
  SetShellVarContext all
FunctionEnd

Section "Alinea (necesario)" SecApp
  SectionIn RO
  Call QuitarInstalacionDeUsuario
  ; Si hay una Alinea abierta (al actualizar), cerrarla antes de sustituirla.
  nsExec::Exec 'taskkill /IM Alinea.exe /F'
  Sleep 500
  SetOutPath "$INSTDIR"
  File "/oname=Alinea.exe" "${EXE}"
  WriteUninstaller "$INSTDIR\Desinstalar Alinea.exe"
  ; Acceso en el menú Inicio (la consola arranca minimizada y la app la oculta al abrir su ventana).
  CreateShortCut "$SMPROGRAMS\Alinea.lnk" "$INSTDIR\Alinea.exe" "" "$INSTDIR\Alinea.exe" 0 SW_SHOWMINIMIZED "" "Alinea: alinea tus antenas guiándote por el sonido"
  WriteRegStr HKLM "Software\Alinea" "Carpeta" "$INSTDIR"
  ; «Aplicaciones instaladas» (Configuración de Windows)
  WriteRegStr HKLM "${CLAVE_DESINST}" "DisplayName" "Alinea"
  WriteRegStr HKLM "${CLAVE_DESINST}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKLM "${CLAVE_DESINST}" "Publisher" "Alinea"
  WriteRegStr HKLM "${CLAVE_DESINST}" "DisplayIcon" "$INSTDIR\Alinea.exe"
  WriteRegStr HKLM "${CLAVE_DESINST}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKLM "${CLAVE_DESINST}" "URLInfoAbout" "https://alinea.palabrea.com/"
  WriteRegStr HKLM "${CLAVE_DESINST}" "HelpLink" "https://alinea.palabrea.com/#ayuda"
  WriteRegStr HKLM "${CLAVE_DESINST}" "UninstallString" '"$INSTDIR\Desinstalar Alinea.exe"'
  WriteRegStr HKLM "${CLAVE_DESINST}" "QuietUninstallString" '"$INSTDIR\Desinstalar Alinea.exe" /S'
  WriteRegDWORD HKLM "${CLAVE_DESINST}" "NoModify" 1
  WriteRegDWORD HKLM "${CLAVE_DESINST}" "NoRepair" 1
  WriteRegDWORD HKLM "${CLAVE_DESINST}" "EstimatedSize" 11000
  ; Elección de privacidad, en la carpeta común del equipo (ProgramData\Alinea): así vale para el
  ; usuario aunque el permiso de administrador lo diera otra cuenta. La app la usa mientras el
  ; usuario no elija otra cosa en su pie. Al actualizar sin ventanas (/S) no se toca.
  ${IfNot} ${Silent}
    SetShellVarContext all
    CreateDirectory "$APPDATA\Alinea"
    FileOpen $0 "$APPDATA\Alinea\informes-automaticos" w
    ${If} $EstadoInformes == ${BST_CHECKED}
      FileWrite $0 "si"
    ${Else}
      FileWrite $0 "no"
    ${EndIf}
    FileClose $0
    SetShellVarContext all
  ${EndIf}
SectionEnd

; Regla del cortafuegos: deja que el móvil se conecte a Alinea, solo desde la red local, en redes
; privadas y públicas (muchas redes de casa están marcadas como «públicas» sin saberlo). El
; instalador ya tiene permiso de administrador, así que no sale ningún aviso más. Antes se borran
; las reglas anteriores de Alinea (de esta carpeta y de la instalación por usuario de 0.2.2/0.2.3),
; incluidas las de bloqueo que crea Windows si se pulsó «Cancelar» (un bloqueo gana a un permiso).
Section "Permitir que el móvil se conecte (recomendado)" SecCortafuegos
  DetailPrint "Configurando el cortafuegos para que el móvil pueda conectarse..."
  nsExec::Exec '"$SYSDIR\netsh.exe" advfirewall firewall delete rule name=all program="$INSTDIR\Alinea.exe"'
  SetShellVarContext current
  nsExec::Exec '"$SYSDIR\netsh.exe" advfirewall firewall delete rule name=all program="$LOCALAPPDATA\Programs\Alinea\Alinea.exe"'
  SetShellVarContext all
  nsExec::Exec '"$SYSDIR\netsh.exe" advfirewall firewall add rule name="Alinea" description="Permite que el móvil se conecte a Alinea (solo red local)" dir=in action=allow program="$INSTDIR\Alinea.exe" enable=yes profile=private,public remoteip=localsubnet'
SectionEnd

Section "Acceso directo en el escritorio" SecEscritorio
  ; Al actualizar desde la app (/S), no volver a poner el icono si el usuario lo había quitado.
  IfSilent 0 crear
  IfFileExists "$DESKTOP\Alinea.lnk" crear 0
  Return
  crear:
  CreateShortCut "$DESKTOP\Alinea.lnk" "$INSTDIR\Alinea.exe" "" "$INSTDIR\Alinea.exe" 0 SW_SHOWMINIMIZED "" "Alinea"
SectionEnd

LangString DESC_App ${LANG_SPANISH} "La aplicación Alinea y su acceso en el menú Inicio."
LangString DESC_Escritorio ${LANG_SPANISH} "Un icono de Alinea en el escritorio."
LangString DESC_Cortafuegos ${LANG_SPANISH} "Configura el cortafuegos de Windows para que el móvil pueda conectarse a Alinea (solo desde tu red local)."
!insertmacro MUI_FUNCTION_DESCRIPTION_BEGIN
  !insertmacro MUI_DESCRIPTION_TEXT ${SecApp} $(DESC_App)
  !insertmacro MUI_DESCRIPTION_TEXT ${SecEscritorio} $(DESC_Escritorio)
  !insertmacro MUI_DESCRIPTION_TEXT ${SecCortafuegos} $(DESC_Cortafuegos)
!insertmacro MUI_FUNCTION_DESCRIPTION_END

Section "Uninstall"
  nsExec::Exec 'taskkill /IM Alinea.exe /F'
  Sleep 500
  ; Preguntar si se borran también los datos (contraseñas guardadas de las antenas, ajustes y el
  ; número de instalación). Sin ventanas (/S) se conservan. Los borra la propia app, antes de
  ; quitarla: Alinea.exe --borrar-datos.
  MessageBox MB_YESNO|MB_ICONQUESTION|MB_DEFBUTTON2 "¿Quieres borrar también tus datos de Alinea?$\r$\n$\r$\nSon las contraseñas de las antenas que guardó la app y sus ajustes.$\r$\n$\r$\nSi piensas volver a instalarla, pulsa No: los conservará y seguirá funcionando igual." /SD IDNO IDNO conservar
    DetailPrint "Borrando las contraseñas guardadas y los ajustes de Alinea..."
    nsExec::Exec '"$INSTDIR\Alinea.exe" --borrar-datos'
    RMDir /r "$APPDATA\Alinea"   ; contexto «all»: la elección de privacidad común (ProgramData)
  conservar:
  Delete "$INSTDIR\Alinea.exe"
  Delete "$INSTDIR\Desinstalar Alinea.exe"
  RMDir "$INSTDIR"
  Delete "$SMPROGRAMS\Alinea.lnk"
  Delete "$DESKTOP\Alinea.lnk"
  ; Caché de la ventana (WebView2), en la carpeta del usuario (no en la común). Los datos solo se
  ; han borrado si se ha dicho que sí arriba.
  SetShellVarContext current
  RMDir /r "$LOCALAPPDATA\Alinea\WebView2"
  RMDir "$LOCALAPPDATA\Alinea"
  SetShellVarContext all
  nsExec::Exec '"$SYSDIR\netsh.exe" advfirewall firewall delete rule name=all program="$INSTDIR\Alinea.exe"'
  DeleteRegKey HKLM "${CLAVE_DESINST}"
  DeleteRegKey HKLM "Software\Alinea"
SectionEnd
