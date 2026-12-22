; Instalador de Alinea para Windows (NSIS 3). Se genera desde el Mac con mac/construir.sh:
;   makensis -DVERSION=0.2.2 -DEXE=ruta/alinea.exe -DSALIDA=ruta/Alinea-Instalador.exe instalador.nsi
; Instalación normal de Windows: pide permiso UNA vez al empezar (aviso de Windows con el nombre
; del instalador), instala en Archivos de programa para todos los usuarios, crea los accesos del
; menú Inicio y del escritorio, la regla del cortafuegos y el desinstalador.
; En inglés o en español según el idioma de Windows (español también para catalán, gallego y
; euskera; inglés para el resto), sin preguntar: textos en los LangString del final.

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
VIAddVersionKey /LANG=1033 "ProductName" "Alinea"
VIAddVersionKey /LANG=1033 "FileDescription" "Alinea Setup"
VIAddVersionKey /LANG=1033 "FileVersion" "${VERSION}"
VIAddVersionKey /LANG=1033 "ProductVersion" "${VERSION}"
VIAddVersionKey /LANG=1033 "LegalCopyright" "GPL-3.0"
VIAddVersionKey /LANG=1034 "ProductName" "Alinea"
VIAddVersionKey /LANG=1034 "FileDescription" "Instalador de Alinea"
VIAddVersionKey /LANG=1034 "FileVersion" "${VERSION}"
VIAddVersionKey /LANG=1034 "ProductVersion" "${VERSION}"
VIAddVersionKey /LANG=1034 "LegalCopyright" "GPL-3.0"

!define MUI_ICON "alinea.ico"
!define MUI_UNICON "alinea.ico"
!define MUI_ABORTWARNING
!define MUI_WELCOMEPAGE_TITLE "$(TXT_BIENVENIDA_TITULO)"
!define MUI_WELCOMEPAGE_TEXT "$(TXT_BIENVENIDA)"
!define MUI_FINISHPAGE_RUN
!define MUI_FINISHPAGE_RUN_FUNCTION AbrirSinPermisos
!define MUI_FINISHPAGE_RUN_TEXT "$(TXT_ABRIR_AHORA)"
!define MUI_FINISHPAGE_TEXT "$(TXT_FINAL)"

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_COMPONENTS
Page custom PaginaPrivacidad PaginaPrivacidadSalir
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
; El primero es el de reserva (inglés). El idioma lo elige ElegirIdioma, sin preguntar.
!insertmacro MUI_LANGUAGE "English"
!insertmacro MUI_LANGUAGE "Spanish"

Var CasillaInformes
Var EstadoInformes   ; ${BST_CHECKED} = enviar informes automáticos y aviso de uso

; Idioma según el de la interfaz de Windows: español para es, ca, gl y eu; inglés para el resto
; (la misma regla que la app; ver docs/TRADUCCION.md).
!macro ElegirIdioma
  System::Call 'kernel32::GetUserDefaultUILanguage() i .r0'
  IntOp $0 $0 & 0x3FF   ; idioma principal
  ${If} $0 = 0x0A       ; español
  ${OrIf} $0 = 0x03     ; catalán
  ${OrIf} $0 = 0x56     ; gallego
  ${OrIf} $0 = 0x2D     ; euskera
    StrCpy $LANGUAGE ${LANG_SPANISH}
  ${Else}
    StrCpy $LANGUAGE ${LANG_ENGLISH}
  ${EndIf}
!macroend

Function .onInit
  !insertmacro ElegirIdioma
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
  !insertmacro ElegirIdioma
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
  !insertmacro MUI_HEADER_TEXT "$(TXT_PRIVACIDAD_TITULO)" "$(TXT_PRIVACIDAD_SUBTITULO)"
  nsDialogs::Create 1018
  Pop $0
  ${NSD_CreateLabel} 0 0 100% 96u "$(TXT_PRIVACIDAD)"
  Pop $0
  ${NSD_CreateCheckbox} 0 100u 100% 14u "$(TXT_CASILLA_INFORMES)"
  Pop $CasillaInformes
  ${If} $EstadoInformes == ${BST_CHECKED}
    ${NSD_Check} $CasillaInformes
  ${EndIf}
  ${NSD_CreateLink} 0 122u 100% 12u "$(TXT_POLITICA)"
  Pop $0
  ${NSD_OnClick} $0 AbrirPrivacidad
  nsDialogs::Show
FunctionEnd

Function PaginaPrivacidadSalir
  ${NSD_GetState} $CasillaInformes $EstadoInformes
FunctionEnd

Function AbrirPrivacidad
  ExecShell "open" "$(URL_WEB)#privacidad"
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

Section "$(SEC_APP)" SecApp
  SectionIn RO
  Call QuitarInstalacionDeUsuario
  ; Si hay una Alinea abierta (al actualizar), cerrarla antes de sustituirla.
  nsExec::Exec 'taskkill /IM Alinea.exe /F'
  Sleep 500
  SetOutPath "$INSTDIR"
  File "/oname=Alinea.exe" "${EXE}"
  WriteUninstaller "$INSTDIR\Desinstalar Alinea.exe"
  ; Acceso en el menú Inicio (la consola arranca minimizada y la app la oculta al abrir su ventana).
  CreateShortCut "$SMPROGRAMS\Alinea.lnk" "$INSTDIR\Alinea.exe" "" "$INSTDIR\Alinea.exe" 0 SW_SHOWMINIMIZED "" "$(TXT_ACCESO)"
  WriteRegStr HKLM "Software\Alinea" "Carpeta" "$INSTDIR"
  ; «Aplicaciones instaladas» (Configuración de Windows)
  WriteRegStr HKLM "${CLAVE_DESINST}" "DisplayName" "Alinea"
  WriteRegStr HKLM "${CLAVE_DESINST}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKLM "${CLAVE_DESINST}" "Publisher" "Alinea"
  WriteRegStr HKLM "${CLAVE_DESINST}" "DisplayIcon" "$INSTDIR\Alinea.exe"
  WriteRegStr HKLM "${CLAVE_DESINST}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKLM "${CLAVE_DESINST}" "URLInfoAbout" "$(URL_WEB)"
  WriteRegStr HKLM "${CLAVE_DESINST}" "HelpLink" "$(URL_WEB)#ayuda"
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
Section "$(SEC_CORTAFUEGOS)" SecCortafuegos
  DetailPrint "$(TXT_CORTAFUEGOS_DETALLE)"
  nsExec::Exec '"$SYSDIR\netsh.exe" advfirewall firewall delete rule name=all program="$INSTDIR\Alinea.exe"'
  SetShellVarContext current
  nsExec::Exec '"$SYSDIR\netsh.exe" advfirewall firewall delete rule name=all program="$LOCALAPPDATA\Programs\Alinea\Alinea.exe"'
  SetShellVarContext all
  nsExec::Exec '"$SYSDIR\netsh.exe" advfirewall firewall add rule name="Alinea" description="$(TXT_CORTAFUEGOS_REGLA)" dir=in action=allow program="$INSTDIR\Alinea.exe" enable=yes profile=private,public remoteip=localsubnet'
SectionEnd

Section "$(SEC_ESCRITORIO)" SecEscritorio
  ; Al actualizar desde la app (/S), no volver a poner el icono si el usuario lo había quitado.
  IfSilent 0 crear
  IfFileExists "$DESKTOP\Alinea.lnk" crear 0
  Return
  crear:
  CreateShortCut "$DESKTOP\Alinea.lnk" "$INSTDIR\Alinea.exe" "" "$INSTDIR\Alinea.exe" 0 SW_SHOWMINIMIZED "" "Alinea"
SectionEnd

; ---- Textos en inglés y en español ----
LangString TXT_BIENVENIDA_TITULO ${LANG_ENGLISH} "Install Alinea ${VERSION}"
LangString TXT_BIENVENIDA_TITULO ${LANG_SPANISH} "Instalar Alinea ${VERSION}"
LangString TXT_BIENVENIDA ${LANG_ENGLISH} "Alinea helps you align the antennas of a point-to-point link, guided by sound.$\r$\n$\r$\nClick Next to continue."
LangString TXT_BIENVENIDA ${LANG_SPANISH} "Alinea te ayuda a alinear las antenas de un enlace punto a punto guiándote por el sonido.$\r$\n$\r$\nPulsa Siguiente para continuar."
LangString TXT_ABRIR_AHORA ${LANG_ENGLISH} "Open Alinea now"
LangString TXT_ABRIR_AHORA ${LANG_SPANISH} "Abrir Alinea ahora"
LangString TXT_FINAL ${LANG_ENGLISH} "Alinea is installed. You’ll find it in the Start menu.$\r$\n$\r$\nIf Windows asks about the firewall when you open it, check Private networks and click Allow access: that way your phone can connect."
LangString TXT_FINAL ${LANG_SPANISH} "Alinea se ha instalado. La encontrarás en el menú Inicio.$\r$\n$\r$\nSi al abrirla Windows pregunta por el cortafuegos, marca Redes privadas y pulsa Permitir acceso: así el móvil podrá conectarse."
LangString TXT_PRIVACIDAD_TITULO ${LANG_ENGLISH} "Privacy"
LangString TXT_PRIVACIDAD_TITULO ${LANG_SPANISH} "Privacidad"
LangString TXT_PRIVACIDAD_SUBTITULO ${LANG_ENGLISH} "What Alinea sends and how to turn it off"
LangString TXT_PRIVACIDAD_SUBTITULO ${LANG_SPANISH} "Qué envía Alinea y cómo desactivarlo"
LangString TXT_PRIVACIDAD ${LANG_ENGLISH} "To improve the app, Alinea sends to alinea.palabrea.com:$\r$\n$\r$\n•  Technical reports when it can’t find or doesn’t recognize an antenna, and when it connects to one: versions, connection type and the antenna’s responses, with no passwords, cookies, IP or MAC addresses, or the name of your Wi-Fi.$\r$\n$\r$\n•  Once a day, a usage ping: a random number for this installation, the Alinea version, the system and the version of the brand list.$\r$\n$\r$\nIt also checks the website to tell you about new versions and to update the brand list. You can change this anytime at the bottom of the Alinea window."
LangString TXT_PRIVACIDAD ${LANG_SPANISH} "Para mejorar la app, Alinea envía a alinea.palabrea.com:$\r$\n$\r$\n•  Informes técnicos cuando no encuentra o no reconoce una antena y al conectar con ella: versiones, tipo de conexión y respuestas de la antena, sin contraseñas, cookies, direcciones IP, MAC ni el nombre de tu Wi-Fi.$\r$\n$\r$\n•  Una vez al día, un aviso de uso: un número al azar de esta instalación, la versión de Alinea, el sistema y la versión de la lista de marcas.$\r$\n$\r$\nAdemás consulta la web para avisar de versiones nuevas y actualizar la lista de marcas. Puedes cambiarlo cuando quieras en el pie de la ventana de Alinea."
LangString TXT_CASILLA_INFORMES ${LANG_ENGLISH} "Send automatic reports and the usage ping (recommended)"
LangString TXT_CASILLA_INFORMES ${LANG_SPANISH} "Enviar informes automáticos y el aviso de uso (recomendado)"
LangString TXT_POLITICA ${LANG_ENGLISH} "Full privacy policy"
LangString TXT_POLITICA ${LANG_SPANISH} "Política de privacidad completa"
LangString URL_WEB ${LANG_ENGLISH} "https://alinea.palabrea.com/en/"
LangString URL_WEB ${LANG_SPANISH} "https://alinea.palabrea.com/"
LangString TXT_ACCESO ${LANG_ENGLISH} "Alinea: align your antennas guided by sound"
LangString TXT_ACCESO ${LANG_SPANISH} "Alinea: alinea tus antenas guiándote por el sonido"
LangString SEC_APP ${LANG_ENGLISH} "Alinea (required)"
LangString SEC_APP ${LANG_SPANISH} "Alinea (necesario)"
LangString SEC_CORTAFUEGOS ${LANG_ENGLISH} "Let your phone connect (recommended)"
LangString SEC_CORTAFUEGOS ${LANG_SPANISH} "Permitir que el móvil se conecte (recomendado)"
LangString SEC_ESCRITORIO ${LANG_ENGLISH} "Desktop shortcut"
LangString SEC_ESCRITORIO ${LANG_SPANISH} "Acceso directo en el escritorio"
LangString TXT_CORTAFUEGOS_DETALLE ${LANG_ENGLISH} "Setting up the firewall so your phone can connect..."
LangString TXT_CORTAFUEGOS_DETALLE ${LANG_SPANISH} "Configurando el cortafuegos para que el móvil pueda conectarse..."
LangString TXT_CORTAFUEGOS_REGLA ${LANG_ENGLISH} "Lets your phone connect to Alinea (local network only)"
LangString TXT_CORTAFUEGOS_REGLA ${LANG_SPANISH} "Permite que el móvil se conecte a Alinea (solo red local)"
LangString DESC_App ${LANG_ENGLISH} "The Alinea app and its Start menu shortcut."
LangString DESC_App ${LANG_SPANISH} "La aplicación Alinea y su acceso en el menú Inicio."
LangString DESC_Escritorio ${LANG_ENGLISH} "An Alinea icon on the desktop."
LangString DESC_Escritorio ${LANG_SPANISH} "Un icono de Alinea en el escritorio."
LangString DESC_Cortafuegos ${LANG_ENGLISH} "Sets up Windows Firewall so your phone can connect to Alinea (only from your local network)."
LangString DESC_Cortafuegos ${LANG_SPANISH} "Configura el cortafuegos de Windows para que el móvil pueda conectarse a Alinea (solo desde tu red local)."
LangString TXT_BORRAR_DATOS ${LANG_ENGLISH} "Do you also want to delete your Alinea data?$\r$\n$\r$\nThat’s the antenna passwords the app saved and its settings.$\r$\n$\r$\nIf you plan to install it again, click No: your data will be kept and Alinea will work just as before."
LangString TXT_BORRAR_DATOS ${LANG_SPANISH} "¿Quieres borrar también tus datos de Alinea?$\r$\n$\r$\nSon las contraseñas de las antenas que guardó la app y sus ajustes.$\r$\n$\r$\nSi piensas volver a instalarla, pulsa No: los conservará y seguirá funcionando igual."
LangString TXT_BORRANDO ${LANG_ENGLISH} "Deleting saved passwords and Alinea settings..."
LangString TXT_BORRANDO ${LANG_SPANISH} "Borrando las contraseñas guardadas y los ajustes de Alinea..."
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
  MessageBox MB_YESNO|MB_ICONQUESTION|MB_DEFBUTTON2 "$(TXT_BORRAR_DATOS)" /SD IDNO IDNO conservar
    DetailPrint "$(TXT_BORRANDO)"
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
