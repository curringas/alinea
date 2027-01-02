# Lecciones del prototipo (no repetir)

Problemas reales encontrados al construir y probar el prototipo macOS (diciembre 2026).
Cada uno costó tiempo; están aquí para que no vuelvan a pasar.

## Red y detección

- **Todaair/Gargoyle: la cifra del driver es basura a menudo, en las dos puntas.** Al principio se
  creyó que leer en el AP «perturbaba» el enlace y que por eso la estación daba 27; con el enlace
  funcionando (2026-12-20) se vio que no: `update_strength.sh` y la línea `signal:` de `iw station
  dump` dan positivos falsos (26 [22, 26, 6, 6]) en 27 de 30 lecturas, también sin tocar el AP.
  El valor real y estable es `beacon signal avg` de la estación. Se sigue sabiendo el rol con
  `uci get wireless.@wifi-iface[0].mode` y leyendo solo en la estación (el AP no da `beacon signal avg`).
- **Un número malo no es «sin enlace» ni «sesión caducada».** La receta trataba un positivo como
  sesión caducada (`positivo_caduca`): la app volvía a entrar sin parar y acababa diciendo «la antena
  no responde» con el enlace funcionando. Ahora: el enlace se sabe por el **estado**
  (`enlace_si_contiene`, p. ej. «Connected to»), las cifras positivas o fuera de rango se descartan
  (y hay lecturas de respaldo), y la caducidad solo por la página de login (`caduca_si_contiene`).
- **Dos búsquedas a la vez en la misma antena** (la ventana al abrirse y otra pantalla, u ordenador
  y móvil): una salía vacía (Gargoyle, sesiones que se pisan). El núcleo hace una búsqueda cada vez.
- **Si se ven las dos puntas, hay enlace.** Desde una red solo se llega a las dos antenas de un
  enlace si una está al otro lado del radioenlace: nunca «no oye a la otra», como mucho «enlace
  activo, lectura no válida». Y si la que mide deja de responder pero la otra sí, se ha cortado el
  enlace al moverla (se alinea desde el otro lado): se dice «se ha cortado el enlace, vuelve atrás».
- **Escaneo lento (24 s):** comprobar antes los puertos TCP en paralelo (128 hilos) y solo después
  la huella HTTP → ~1 s.
- **Huella Gargoyle:** cabecera `Server: httpd_gargoyle/1.0`. Login: POST `password` a
  `/utility/get_password_cookie.sh` → cookie `hash=`; comandos: POST a `/utility/run_commands.sh`.

## Núcleo Go (fase 1, equipo real Todaair)

- **Cabeceras HTTP mal formadas (Gargoyle):** `httpd_gargoyle/1.0` mete una segunda línea de
  estado entre las cabeceras (`HTTP/1.1 301 Moved Permanently` sin «:»). Python la tolera; el
  cliente estándar de Go la rechaza («malformed MIME header») y el escaneo salía **vacío sin
  error**. **Solución:** transporte HTTP propio y tolerante (`recetas/transporte.go`) que
  descarta líneas de cabecera sin «:». Prueba con la respuesta real en `transporte_test.go`.
- **Cookies duplicadas invalidan la sesión (Gargoyle):** la antena manda `hash`/`exp` en
  `Set-Cookie` **y** en el cuerpo. Si se envía la cookie a mano y además la del tarro, a las 2–3
  lecturas la antena devuelve su página HTML y la sesión «caduca» (ni re-entrando se arregla).
  **Solución:** si la receta pone `Cookie` a mano, no se añaden las del tarro. El simulador de
  Gargoyle rechaza cookies duplicadas para que no vuelva.
- **Detectar sesión caducada por el contenido**, no por «número positivo»: el HTML de login
  contiene números y daba falsos valores. Receta: `caduca_si_contiene`.
- **El QR dependía de internet** (librería en cdnjs): sin red en el campo no salía. Ahora va
  embebida (`web/qrcode.min.js`).
- Con sesión reutilizada, la Todaair responde en ~60 ms (a veces ~1,7 s): lectura cada 1 s.

## Windows

- **Ventana propia con WebView2** (`github.com/jchv/go-webview2`, sin cgo: compila desde el Mac).
  Debe correr en el hilo principal (`runtime.LockOSThread()` en `init`). La carpeta de datos de
  WebView2 va en `%LOCALAPPDATA%\Alinea\WebView2` (junto al .exe puede no tener permisos).
- **Icono de la ventana:** recursos con `akavel/rsrc` (`nucleo/windows/generar-recursos.sh`). Con
  manifiesto, rsrc da ID 1 al manifiesto y **2 al icono** → `IconId: 2`. El manifiesto también
  activa PerMonitorV2 (nitidez en pantallas de alta resolución).
- La consola se oculta al abrir la ventana; si no hay WebView2, se queda visible con el aviso de
  cómo cerrar (Edge `--app` o navegador).
- **Contraseñas en Windows:** Administrador de credenciales vía `CredWriteW`/`CredReadW` (advapi32),
  destino `Alinea/<ip>`, blob JSON. La estructura `CREDENTIALW` en Go debe medir **80 bytes** en
  amd64 con los mismos desplazamientos (comprobado con `unsafe.Offsetof`).
- **Instalador de Windows con NSIS** (`makensis`, se genera desde el Mac). La 0.2.2/0.2.3 instalaba
  por usuario sin administrador y pedía permiso aparte para el cortafuegos con `runas cmd.exe`: el
  aviso de Windows decía «Procesador de comandos de Windows» y **asusta**. Desde la 0.2.4:
  `RequestExecutionLevel admin`, un único aviso al empezar con el nombre del instalador, instala en
  *Archivos de programa* (todos los usuarios, `SetShellVarContext all`, `SetRegView 64`), crea la regla
  del cortafuegos con `netsh` sin más avisos y quita la instalación por usuario anterior. «Abrir
  Alinea ahora» se lanza con `explorer.exe` para que la app **no** herede los permisos de
  administrador. Accesos con la consola minimizada (`SW_SHOWMINIMIZED`) para que no destelle.
  Sin firma de pago Windows sigue avisando al descargarlo, igual que con el zip.
- **Cortafuegos de Windows:** el aviso aparece porque la app escucha en la red (para el móvil). Muchas
  redes de casa están como «públicas» y marcar solo «Privadas» no basta. El instalador crea la regla
  (`netsh advfirewall`, `profile=private,public remoteip=localsubnet`) y antes borra las reglas de
  Alinea (`name=all program=…`): si alguna vez se pulsó «Cancelar», Windows crea un **bloqueo**, que
  gana a un permiso.
- **Zona con cobertura de Windows (0.2.5):** se detecta por el adaptador activo con `192.168.137.1`;
  se enciende con la API `NetworkOperatorTetheringManager` vía PowerShell (`-EncodedCommand`, sin
  ventana). Sin internet (en el campo) se comparte el primer perfil con red local (el cable de la
  antena). Nombre y contraseña se muestran con un QR `WIFI:` para conectar el móvil; las rutas que
  los dan solo responden a `127.0.0.1`. Cable/Wi‑Fi con `GetAdaptersAddresses` (`IfType` 71/6); SSID con
  `netsh wlan show interfaces` (Windows 11 reciente puede pedir permiso de ubicación).
- «Reiniciar» en la ventana no relanza el proceso (cerraría la ventana): vacía el estado y vuelve
  al inicio (`Servidor.Reiniciar`).

## macOS

- **Permiso de Red local (macOS 15+/27):** sin `NSLocalNetworkUsageDescription` en el
  `Info.plist` la app **no ve la red local y no da error**: el escaneo sale vacío. La firma
  ad‑hoc (`codesign -s -`) hace que **cada reconstrucción resetee el permiso**. → R2 (firma real).
- **Claves del `Info.plist` mal anidadas:** `NSLocalNetworkUsageDescription` y
  `LSMultipleInstancesProhibited` estaban dentro de `NSAppTransportSecurity` y macOS las ignoraba.
  Validar con `defaults read <App>/Contents/Info.plist <clave>`.
- **Primer clic perdido:** un `WKWebView` en una ventana no activa usa el primer clic solo para
  activarla → había que pulsar dos veces. **Solución:** subclase con
  `acceptsFirstMouse(for:) -> true`.
- **Servidor muerto tras reconstruir:** matar el puerto para reconstruir deja la ventana abierta
  sin servidor detrás. Hay botón **Reiniciar** (⌘R) que lo hace la app (funciona aunque el
  servidor esté caído). Al reconstruir, avisar de reiniciar.
- **Varias instancias / servidor colgado:** `LSMultipleInstancesProhibited` + matar lo que ocupe
  el puerto al arrancar.

## Compartir Internet (modo campo)

- **Configurarlo al revés deja sin conexión:** «Compartir desde» Wi‑Fi y «A los dispositivos»
  todos (incluido el cable) mete el cable en `bridge100` y lo usa para *repartir*; al quitar la
  Wi‑Fi el cable deja de llegar al router aunque tenga enlace a 1000 Mb/s. Correcto: **desde el
  adaptador de cable, a solo Wi‑Fi**, con la Wi‑Fi del Mac **encendida**. La app lo explica.
- **Detección del hotspot:** `bridge100` con `192.168.2.x` **y** un miembro **`apN`** (macOS 27
  emite la Wi‑Fi compartida por `ap1`, no por `en0`). No confundir con `bridge0` (192.168.3.1),
  puente interno Thunderbolt, ni con Compartir Internet activo hacia adaptadores virtuales.
- El cable y la Wi‑Fi pueden estar a la vez en la misma red; manda el orden de servicios.

## Móvil (página web)

- **Wake Lock** solo funciona en contexto seguro (https/localhost): por http en la LAN no evita
  que se apague la pantalla → se avisa de poner «Bloqueo automático: Nunca».
- Tamaños en `vw` se veían gigantes en el ordenador → unidad `--u: min(1vw, 0.55vh)`.
- El audio requiere un toque del usuario («Empezar»).

## App del móvil (2026-12-20)

- **Los tonos graves no suenan en el altavoz de un móvil** (ni bien en el de un portátil): el aviso
  a 200 Hz era inaudible y parecía que la app no tenía sonido. Avisos a 440 Hz o más, en onda
  triangular (`MD.GRAVE`), y una prueba de sonido al empezar y al activar el sonido.
- **Letra grande de Android:** una palabra que no cabe (p. ej. «Conectando…» en la barra) ensancha
  toda la página, aunque esté tapada por otra capa. Las barras con `flex-wrap` y textos con
  `min-width:0`; probar con `text-size-adjust:130%` en 320 px de ancho.
- **Teclado numérico en español:** `inputmode=decimal` pone «,» en vez de «.»: convertir la coma en
  punto al escribir una IP.
- **iPhone con cable al Mac:** aparece una interfaz `en*` con 169.254: no tomarla por un cable de
  red (se buscaba en esa red y no se encontraba nada). Ignorar 169.254 al elegir la red.
- **Permiso de Red local en iOS:** se pregunta al primer escaneo, que sale vacío: hay que reintentar.
- **Cupo de informes:** si los automáticos comparten cupo con los escritos a mano, las pruebas del
  día gastan el cupo y el usuario no puede enviar el suyo. Cupos separados (`api/comun.php`).
- **WebView de Android sin síntesis de voz:** se imita `speechSynthesis` con el `TextToSpeech` del
  sistema (`/plataforma.js` y `AlineaAndroid.hablar`).
- **Los robots de Google Play mandan informes:** al subir un .aab a una pista de prueba, aunque no
  se envíe a revisión, Google prueba la app sola en sus móviles (informe previo al lanzamiento; en
  Play Console › Prueba y lanzamiento). Pulsan al azar, de madrugada y en inglés, y llegan tandas de
  «No encuentra antenas», capturas e informes sin comentario desde Android (2026-12-22/23, 17
  informes). No son usuarios: mirar la hora de la subida antes de buscar un fallo.
- **Red interceptada (datos móviles, VPN o proxy):** en esos móviles cualquier dirección acepta la
  conexión y contesta `504`, así que la búsqueda contaba «215 equipos con panel web» y el novato no
  sabía qué pasaba. Desde la 0.2.20, si no aparece ninguna antena se prueban tres direcciones que no
  existen (RFC 5737, `descubrimiento.Interceptada`): si alguna contesta, la pantalla dice que el
  aparato no está en la red de la antena y el informe automático lo anota.

## Producto / textos

- **El usuario es un novato que no conoce la red.** Mostrar la situación detectada y **dejar
  elegir**, no adivinar en silencio. Nada de jerga («Modo directo activo» confundía).
- Textos neutros de plataforma: «ordenador», «móvil», «tu navegador». Pasos de sistema:
  **Windows primero, luego Mac**.
- **Que la antena responda no significa que haya enlace.** La estación puede contestar por cable
  y no oír a la otra (apagada o sin apuntar): la lectura vuelve vacía. Antes la primera pantalla
  decía «Antena detectada» en verde y la de medir dejaba los dB en blanco. Ahora el núcleo
  distingue «sin enlace» (contesta sin cifra) de «no responde» (error) y las pantallas lo dicen.
  Lo mismo en los informes automáticos: hasta la 0.2.19, entrar en la antena mandaba «Conecta bien»
  aunque no oyera a la otra (correo del 2027-01-01 con Gargoyle y `Not connected.`), y parecía un
  éxito. Ahora el informe espera a las primeras lecturas y el motivo dice si hay enlace.
- Una pantalla de medición tiene que **verse viva** aunque la cifra no cambie (gráfica que
  avanza, contador, latido); si no, parece congelada.
- El estado de la medición (pausa, mejor, gráfica, contador) lo lleva el **núcleo**, no cada
  pantalla: si no, Parar o Reiniciar (hoy «Borrar el mejor») en el móvil no se reflejaban en el ordenador.
- **Lo que pasa en el ordenador se tiene que oír en el móvil.** Quien está en el mástil no mira: si
  desde el ordenador se pausa, se borra el mejor o se cambia de antena y el móvil se calla, parece que
  la señal se ha caído. El móvil lo anuncia con tono y voz aunque la voz esté apagada.
- **Las acciones que borran trabajo piden una segunda pulsación** («Borrar el mejor», «Cambiar de
  antena» con el móvil midiendo): con una mano en la antena, un toque por error cuesta toda la
  alineación. Sin ventanas del sistema: el propio botón pregunta.
- **Al sol no se leen grises ni colores sobre oscuro.** El medidor era oscuro con cifras de color:
  ahora fondo claro, tinta negra y el color solo como relleno con texto negro. Nada de bajar la
  opacidad para «atenuar» un estado: se oculta lo que no vale o se deja en blanco.
- No suponer la instalación de nadie: nada de «(campo)» o «(casa)» en las etiquetas.
- Nunca pedir algo que la interfaz no permite («recarga la pantalla» en una ventana sin botón de
  recargar): poner el botón o hacerlo automático.
- **Una respuesta no reconocida no es el final de la huella.** Muchas antenas (Ubiquiti airOS)
  contestan en «/» con una redirección vacía a la página de entrada o a `https`. La huella se
  rendía con esa primera respuesta y había que elegir la marca a mano. Ahora sigue las
  redirecciones dentro del mismo equipo y prueba el otro esquema.
- **Sin informe no hay diagnóstico.** La primera prueba real de una Ubiquiti no dejó rastro porque
  el informe solo se enviaba al pulsar el botón. Ahora la app los envía sola (con aviso y opción
  de desactivarlo) al fallar y al conectar.
- **La actualización automática solo instala lo firmado.** `descargas/actualizacion.json` lleva la
  huella SHA-256 de cada descarga y se firma con la clave del catálogo; la app comprueba la firma y
  la huella antes de instalar. Un archivo cambiado en el servidor no se instala.
- Para probar la actualización sin publicar: web local con `actualizacion.json` firmado y la app
  abierta con `ALINEA_ACTUALIZACION_URL=http://127.0.0.1:PUERTO/descargas/version.json`.
- **Las frases de privacidad tienen que ser ciertas al pie de la letra.** «El servidor no guarda tu
  IP» era falso: los informes no la guardan, pero el registro de visitas del servidor web sí, unos
  días. Antes de publicar una promesa, comprobar qué guarda cada pieza.
- **En NSIS, nada de saltos relativos (`+5`) en código nuevo:** un salto mal contado desactivaba los
  informes a quien no tenía el archivo de preferencias. Usar `LogicLib` (`${If}`) y recordar que
  `FileRead` devuelve la línea con su salto de línea.
- **Firma de código gratuita (SignPath Foundation) exige más que el código abierto:** compilar en
  GitHub desde el repositorio, enseñar la privacidad en el instalador con opción de desactivar los
  envíos, publicar la política de firma con sus responsables, información de versión en el `.exe`,
  mencionarlo junto a las descargas y declarar binarios incrustados (aquí `WebView2Loader.dll`).
  Y, sobre todo, **reputación pública**: la rechazaron (2026-12-20) por falta de estrellas, forks,
  colaboradores, artículos o menciones externas, aunque todo lo técnico estaba bien. Pedirla
  cuando el proyecto ya tenga eco fuera de GitHub, no al publicarlo.
- **Una prueba que no falla con el código viejo no prueba nada:** la de la huella de Ubiquiti se
  comprobó primero contra el código anterior (fallaba) y luego contra el nuevo (pasaba).
- **Lo que no ve JavaScript no lo ven los buscadores ni los agentes de IA:** la tabla de marcas se
  cargaba con JavaScript y quedaba vacía para ellos; ahora se escribe en el HTML al publicar.
- **Publicar solo la web no debe anunciar versión:** `publicar-web.sh` sin `--descargas` reescribía
  `version.json` con el número de `VERSION`; si estaba subido, las apps veían «Actualizar ahora» sin
  nada que descargar. Ahora sin `--descargas` no toca nada de `descargas/`.
- **Lo que se promete en la web tiene que estar ya publicado:** la página de privacidad del
  instalador se anunció antes de sacar la versión que la llevaba. Una revisión independiente de
  documentos frente al código lo encontró.
- **`mac/crear-certificado.sh` con el `openssl` de Homebrew falla** («MAC verification failed» al
  importar): OpenSSL 3/4 empaqueta el `.p12` con un cifrado que el Llavero no lee. Usar
  `/usr/bin/openssl` (LibreSSL). Y en bash, `«$VAR»` lee la `»` como parte del nombre: `«${VAR}»`.
- **`swiftc` sin `-target` compila solo para el Mac que compila** (su procesador y su versión de
  macOS): la app de la 0.2.15 y anteriores solo abría en Apple Silicon con macOS 27.2. Compilar la
  ventana para `arm64` y `x86_64` con `-target …-apple-macos13` (el mínimo del núcleo Go), unirlas
  con `lipo` y comprobar con `lipo -archs` y `otool -l … | grep minos` antes de publicar.
- **Las descargas del registro de visitas engañan:** rastreadores, pruebas con `curl` y, sobre todo,
  analizadores de enlaces que bajan las tres versiones a la vez identificándose como un Chrome
  normal. En diciembre, de 14 «descargas», 10 eran eso. Contar por equipo distinto y descartar a quien
  baja las tres versiones el mismo día (`servidor/contar-descargas.php`).
- **Los programas automáticos también se disfrazan de navegadores viejos:** «MSIE 7.0» con basura
  en la dirección, un «Chrome/131» dos años después o un «iPhone OS 13» bajando el instalador de
  Windows. Se descartan los navegadores antiguos; y al recontar, un día en que todas las descargas
  eran de robots hay que ponerlo a cero, o se conserva el recuento viejo.
- **En el móvil, sin Wi‑Fi ni cable, la ruta por defecto son los datos móviles:** el núcleo buscaba
  antenas en la red del operador, cuyo proxy contesta 504 por cualquier dirección (215 de 254 «con
  panel web»). Sin red local que dé la plataforma, no se busca y se dice (`no_network`).
- **Para saber cuántas personas usan la app, mejor el aviso de uso que las descargas:** cada
  instalación tiene su número al azar; una IP no es una persona (móviles que cambian, oficinas que
  comparten).
- **Un informe «No encuentra antenas» vacío no dice nada:** no se sabía si no respondía ningún
  equipo (permiso de Red local del iPhone sin aceptar, WiFi despertando, otra red) o si había
  equipos de una marca desconocida. Desde la 0.2.19 el resumen dice cuántos equipos con panel web
  respondieron y cuántas direcciones se probaron, y si no responde ninguno la búsqueda se repite
  una vez a los 3 segundos.
- **Traducciones dentro del código:** el inglés se mete sustituyendo frases en el código de las
  páginas, así que una comilla recta en una traducción («don't») rompe el JavaScript, y una clave
  corta («voz», «Iniciar») puede cambiar un nombre de variable. Se usan ’ “ ”, las claves cortas
  llevan sus comillas o etiqueta, y `probar.sh` comprueba el JavaScript de las páginas en inglés.
- **La ventana del Mac (WKWebView) solo manda el primer idioma del sistema** en `Accept-Language`
  (con «francés, español» manda `fr-FR,fr`): no se puede contar con el segundo idioma de la lista.
