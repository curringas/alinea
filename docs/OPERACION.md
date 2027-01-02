# Operación: funcionamiento, publicación, versiones y certificados

Cómo funciona Alinea por fuera del núcleo (lo que habla con la web, los datos que guarda, cómo se
actualiza) y cómo se publica una versión. Las normas de trabajo están en
[`DESARROLLO.md`](DESARROLLO.md); el catálogo de marcas, en [`CATALOGO.md`](CATALOGO.md); la
política de firma de Windows, en [`FIRMA.md`](FIRMA.md).

## 1. Qué consulta la app en la web

Todo en `https://alinea.palabrea.com`. **Nada de esto hace falta para escanear o medir**: sin
internet, la app funciona igual.

| Qué | Cuándo | Para qué | Código |
|---|---|---|---|
| `descargas/version.json` | al arrancar y cada 6 h | aviso «Hay una versión nueva» (todas las versiones desde la 0.2.1) | `internal/actualizacion/actualizacion.go` |
| `descargas/actualizacion.json` + `.sig` | al pulsar «Actualizar ahora» | descarga comprobada (0.2.13 o posterior) | `internal/actualizacion/instalar*.go` |
| `catalogo/catalogo.json` + `.sig` | al arrancar y cada 6 h, si ha pasado un día desde la última vez | marcas nuevas o corregidas sin sacar versión | `internal/catalogo/catalogo.go` |
| `api/token.php` + `api/informe.php` | al enviar un informe (botón o automático) | informes de fallos y de conexión | `internal/informe/`, `internal/servidor/informes*.go` |
| `api/uso.php` | al arrancar y como mucho una vez al día | aviso de uso anónimo | `internal/servidor/uso.go` |

En `version.json`, el campo `faltan` lista descargas que aún no están subidas; si no está vacío, la
app no avisa de la versión. La interfaz local tiene además `POST /catalogo/actualizar`, que fuerza la
descarga del catálogo sin esperar un día (ninguna pantalla lo usa; sirve para pruebas).

### Informes automáticos (desde 0.2.11)

- Se envían solos: **al no encontrar antenas**, **al no reconocer la marca** de una IP puesta a
  mano, y **al conectar** con una antena (bien, mal o marca sin lectura). No se envían al pedir la
  contraseña ni al tocar el punto de acceso: son pasos normales.
- Al entrar bien en la antena, el informe **espera a las primeras lecturas** (hasta 20 s) y el motivo
  dice qué pasó: «Conecta y lee la señal» (con los dBm) es el único de éxito; si no, «Entra en la
  antena, pero no tiene enlace con la otra», «…pero luego no responde», «Hay enlace, pero la lectura
  no es válida», «…pero se corta el enlace» o «…sin lectura todavía». Hasta la 0.2.19 se mandaba
  «Conecta bien» nada más entrar, aunque la antena no oyera a la otra.
- Uno por motivo y marca, **como mucho 3 cada vez que arranca el núcleo** (al abrir la app y, en el
  Mac, también con ↻ Reiniciar; el receptor admite 10 automáticos al día por red, aparte de los 5
  escritos a mano —app o web—, que los automáticos no gastan desde el 2026-12-20; y 60 por hora en total).
- Mismo contenido que el botón «Enviar informe»: versión, sistema, catálogo, tipo de conexión y las
  últimas 60 peticiones a las antenas, **limpias** (contraseñas y sus derivados, cookies, tokens,
  IPv4 e IPv6 —también abreviadas, `fe80::1`—, MACs con `:`, `-`, puntos o seguidas si mezclan
  cifras y letras, y desde 0.2.16 el nombre de la Wi-Fi del ordenador cuando la app lo conoce,
  cambiados por marcadores `<ip-1>`, `<token-1>`, `<WIFI en claro>`…). Puede quedar el nombre que
  tenga la antena en su panel.
- Tipo `automatico`: el correo llega como **«[Alinea] Informe automático · <motivo> · <marca>»**.
- Se activan por defecto y la app lo dice en el pie de la ventana, con **Desactivar**. El
  instalador de Windows tiene además, desde 0.2.15, una página «Privacidad» con una casilla.

### Aviso de uso (desde 0.2.12)

- Un número al azar por instalación (`instalacion`, 16 hexadecimales), la versión, el sistema y la
  versión del catálogo. Sin red ni antenas. Como mucho uno al día. Desde 0.2.15 va por **POST**
  (los datos en el cuerpo, no en la dirección); 0.2.12 a 0.2.14 lo mandan por GET y el receptor
  acepta los dos.
- Va con el **mismo interruptor** que los informes automáticos.
- El receptor lo guarda **sin IP** en `private/uso/AAAA-MM.jsonl`, una línea por aviso. El registro
  de visitas del servidor sí anota la IP de cada petición (ver la sección 8).
- Resumen: **`./scripts/uso.sh`** (instalaciones activas hoy, en 7 y en 30 días, por sistema y
  versión, altas por semana, activas por día).

### Sin carpeta de datos no se envía nada

El servidor de la app solo envía informes automáticos y avisos de uso si tiene carpeta de datos
(`Config.Carpeta`). Las pruebas no la tienen o, si la tienen, envían a un receptor falso
(`httptest`): **nunca envían nada al servidor real**.

### Opciones del núcleo (`alinea` / `alinea-nucleo`)

| Opción | Para qué |
|---|---|
| `--puerto 8101` | puerto de la interfaz local (el proxy de captura usa el siguiente) |
| `--datos <carpeta>` | carpeta de datos distinta de la del usuario (pruebas) |
| `--catalogo-url ""` | no descargar catálogos (solo el incluido en la app) |
| `--actualizacion-url ""` | no mirar si hay versión nueva (ni actualizar) |
| `--navegador` / `--ventana` | abrir la interfaz en el navegador / en ventana propia (Windows) |
| `--ssid-archivo` (o variable `MEDIDOR_SSID_FILE`) | archivo con el nombre de la Wi-Fi (lo escribe la ventana del Mac) |
| `--borrar-datos` | borrar contraseñas guardadas y carpeta de datos, y salir (desinstalador) |
| `--movil` | probar en el navegador la interfaz de la app del móvil (un solo aparato; ver `MOVIL.md`) |
| `ALINEA_ACTUALIZACION_URL` (variable) | otra web de versiones, para probar actualizaciones |

## 2. Datos que guarda la app en el ordenador

| Dato | Mac | Windows |
|---|---|---|
| Carpeta de datos | `~/Library/Application Support/Alinea/` | `%AppData%\Alinea\` |
| Contraseñas de las antenas | Llavero, servicio «Alinea» | Administrador de credenciales, `Alinea/<ip>` |
| Caché de la ventana | (la de WKWebView) | `%LocalAppData%\Alinea\WebView2\` |
| Elección de privacidad del instalador | — | `%ProgramData%\Alinea\informes-automaticos` (común al equipo; desde 0.2.16) |
| Nombre de la Wi-Fi (lo escribe la ventana) | `$TMPDIR/alinea_ssid.txt` | — |

Dentro de la carpeta de datos:

| Archivo | Qué es |
|---|---|
| `catalogo.json`, `catalogo.json.sig` | último catálogo descargado y aceptado |
| `ultima-comprobacion` | cuándo se miró el catálogo por última vez |
| `informes-automaticos` | `no` si el usuario los desactivó en la app (si no existe, vale lo marcado al instalar en Windows; si tampoco hay, activados) |
| `instalacion` | número al azar de la instalación (aviso de uso) |
| `ultimo-aviso` | fecha del último aviso de uso enviado |

`Alinea.exe --borrar-datos` (lo usa el desinstalador de Windows) borra las contraseñas guardadas y
esta carpeta.

**App del móvil** (`MOVIL.md`): carpeta de datos privada de la app (Android: `filesDir`; iPhone:
`Application Support/Alinea`), con los mismos archivos. Contraseñas: Android, cifradas con una clave
del Android Keystore en las preferencias privadas `credenciales` (sin copia de seguridad); iPhone,
Llavero, servicio `es.alinea.app.antenas`, solo en ese dispositivo. Al desinstalar la app se borra
todo.

## 3. Actualizar con un clic (desde 0.2.13)

1. La app ve en `version.json` que hay una versión más nueva y enseña **«Actualizar ahora»** (en el
   aviso de la pantalla de inicio y en «Acerca de»), si en ese ordenador se puede: en Windows, solo
   la app instalada en Archivos de programa (desde 0.2.16; la **portable** ofrece «Descargar»); en el
   Mac, abierta desde su icono y con permiso para escribir en su carpeta.
2. Al pulsarlo descarga `actualizacion.json` y su firma, y **comprueba la firma** (ed25519, misma
   clave pública que el catálogo: `catalogo.ClavePublica`).
3. Descarga el archivo de su sistema y **comprueba tamaño y huella SHA-256** contra los firmados. Si
   no coinciden, no instala nada.
4. Instala:
   - **Mac:** descomprime el `.zip`, y un guion aparte cierra la ventana y el núcleo, manda la app
     anterior a la Papelera («Alinea anterior <fecha>.app»), pone la nueva y la abre. Solo si la app
     está abierta desde su icono y su carpeta (normalmente Aplicaciones) se puede escribir.
   - **Windows:** ejecuta el instalador con `/S` (sin ventanas). Windows pide permiso una vez; el
     instalador cierra Alinea, la sustituye, no toca la elección de privacidad ni vuelve a poner el
     icono del escritorio si se había quitado, y abre la app de nuevo.
5. Si algo falla: «Reintentar» o «Descargar desde la web».

Las descargas que hace la propia app no llevan la marca de «descargado de internet», así que **al
actualizar no salen los avisos de SmartScreen ni de Gatekeeper**; solo en la primera instalación.

`actualizacion.json` (lo genera y firma `publicar-web.sh --descargas`):

```json
{"version":"0.2.14","fecha":"2026-12-19","sistemas":{
  "darwin":{"archivo":"Alinea-Mac.zip","sha256":"…","tam":9795978},
  "windows":{"archivo":"Alinea-Instalador.exe","sha256":"…","tam":3609419}}}
```

**Probar sin publicar:** servir en local una carpeta `descargas/` con `version.json`,
`actualizacion.json` firmado (`go run ./cmd/alinea-catalogo firmar-archivo …`) y el `.zip` de una
versión más nueva; y abrir una copia de la app con número menor así:
`ALINEA_ACTUALIZACION_URL=http://127.0.0.1:PUERTO/descargas/version.json <copia>/Alinea.app/Contents/MacOS/Alinea`.
Así se probó en el Mac la 0.2.13 (de 0.2.12 a 0.2.13, sustitución y reapertura correctas).

## 4. Instalador de Windows

`nucleo/windows/instalador.nsi` (NSIS 3). Lo genera `mac/construir.sh` y la compilación de GitHub.

- Pide permiso de administrador una vez, instala en `C:\Program Files\Alinea` para todos los
  usuarios, con acceso en el menú Inicio y, opcionalmente, en el escritorio.
- Páginas: bienvenida, componentes (app; **regla del cortafuegos** para el móvil, solo red local;
  icono del escritorio), **Privacidad** (desde 0.2.15: qué envía y casilla para desactivarlo, la pide
  SignPath; desde 0.2.16 la elección se guarda en `%ProgramData%\Alinea`, común al equipo, para
  que valga aunque el permiso lo diera otra cuenta),
  instalación y fin («Abrir Alinea ahora», sin permisos de administrador).
- Con `/S` (actualización desde la app): sin ventanas, sin tocar la privacidad ni el icono del
  escritorio, y vuelve a abrir la app al terminar.
- **Desinstalar:** desde **Configuración › Aplicaciones** o `Desinstalar Alinea.exe`. Quita la app,
  los accesos, la regla del cortafuegos, la entrada de Configuración y la caché de la ventana, y
  **pregunta si borrar también los datos** (botón marcado: No); si se dice Sí, borra también la
  elección de privacidad común (`%ProgramData%\Alinea`). Con `/S` los conserva. Ojo: el
  desinstalador corre como administrador; si quien da el permiso es **otra cuenta**, los datos que
  borra (y la caché) son los de esa cuenta, no los del usuario. La caché se borra desde 0.2.15
  (antes apuntaba a la carpeta común).
- **Versión portable** (`Alinea-Windows.zip`): solo `Alinea.exe`, sin instalar; se quita borrándolo.
  No se actualiza con un clic (ofrece «Descargar»).
- `Alinea.exe` lleva información de versión (producto «Alinea», versión de `VERSION`), generada por
  `nucleo/windows/generar-recursos.sh` (goversioninfo) en cada compilación, con el manifiesto y el
  icono (grupo de icono 2, el que usa la ventana).

En el Mac no hay instalador: se arrastra la app a Aplicaciones y, para quitarla, a la Papelera (los
datos quedan en la carpeta de datos y el Llavero).

## 5. Versiones

- El número está en **`VERSION`**. Lo usan la app (`-X main.Version`), el `Info.plist` del Mac, la
  información de versión del `.exe`, el instalador, `version.json`, `actualizacion.json`, los datos
  estructurados y `llms.txt` de la web.
- Cada versión tiene sus notas en **`docs/versiones/vX.Y.Z.md`**, en lenguaje de usuario. Son las
  notas de la Release de GitHub.
- La etiqueta `vX.Y.Z` y la Release de GitHub (con el instalador, el `.zip` de Windows y el de Mac)
  las crea `publicar-web.sh --descargas` si aún no existen.
- El **catálogo tiene su propia versión** (`"version"` y `"fecha"` en `catalogo.json`); se sube al
  cambiar una receta, aunque no cambie la app.
- Si la web ya tiene ese número, el script avisa: hay que subir `VERSION` para que las apps
  instaladas vean la versión nueva.

## 6. Publicar una versión

Antes: cambios hechos, `./nucleo/probar.sh` en «Todo correcto», probado lo que se pueda y la
documentación al día (lo cambiado reflejado en estos documentos, y §12 Pendiente revisado).

1. Subir `VERSION` y escribir `docs/versiones/vX.Y.Z.md` (sin ese archivo, `publicar-web.sh
   --descargas` se niega a publicar).
2. Commit y push a `main` (con el correo noreply de GitHub).
   No subas `VERSION` para publicar solo la web: sin `--descargas` el script no toca `descargas/`
   (ni `version.json`), así que da igual, pero la versión de la web (datos estructurados,
   `llms.txt`) mostraría un número aún no publicado.
3. **Mientras no haya firma de Windows:** `./scripts/publicar-web.sh --descargas`.
   **Con SignPath activo:** `gh workflow run windows.yml`, aprobar en SignPath las dos firmas (el
   `.exe` y el instalador) y `./scripts/publicar-web.sh --descargas --windows-github`.
4. Reinstalar la app del Mac (`./mac/instalar.sh`) y reiniciarla.
5. Comprobar: `curl -s https://alinea.palabrea.com/descargas/version.json`, y descargar
   `descargas/actualizacion.json` y su `.sig` y pasar
   `cd nucleo && go run ./cmd/alinea-catalogo verificar <ruta>/actualizacion.json` (debe decir
   «Firma válida»).

Qué hace `scripts/publicar-web.sh`:

1. Pruebas del núcleo y del catálogo (`nucleo/probar.sh`).
2. Copia `web-publica/` a `build/web-publica`, firma el catálogo y rellena la web
   (`scripts/preparar-web.py`: tabla de marcas y versión en el HTML —`index.html` y la versión inglesa
   `en/index.html`—, `llms.txt`, `sitemap.xml`).
3. Con `--descargas`: construye la app del Mac y Windows (`mac/construir.sh`), o toma Windows de
   GitHub con `--windows-github`; empaqueta, genera y firma `actualizacion.json`, y `version.json`.
   Sin `--descargas` deja en el servidor las descargas que ya había.
4. Sube por `rsync` a `ALINEA_WEB_DESTINO` (en `scripts/publicar.local.sh`, privado), protegiendo
   lo que crea el panel del hosting.
5. Sube las tareas del servidor (`servidor/` → `private/scripts/`) y deja su `crontab`.
6. Avisa a los buscadores con IndexNow.
7. Con `--descargas`: etiqueta y Release en GitHub (con el APK de Android si se ha subido).

Con `--android` sube además `descargas/Alinea-Android.apk` (beta), el del flujo «Móvil» de GitHub
para el commit actual o el local de `build/android/` (también si la descarga desde GitHub no
termina en 3 minutos, que ya ha pasado); sin `--android` no toca el publicado. El APK no
entra en `version.json` ni en la actualización con un clic (las apps del móvil no la tienen).

Solo la web (textos, privacidad, catálogo): `./scripts/publicar-web.sh` sin opciones.

## 7. Claves y certificados

| Qué | Dónde | Estado y notas |
|---|---|---|
| **Clave privada ed25519 del catálogo y las actualizaciones** | `~/.config/alinea/catalogo-privada.key` (0600) y copia en `secretos/` (ignorada por git) | **La más importante.** Firma `catalogo.json` y `actualizacion.json`. Si se pierde, las apps instaladas no aceptan catálogos ni actualizaciones nuevas: habría que generar otra (`alinea-catalogo claves`), cambiar `ClavePublica` y que todos instalen a mano. Guardar otra copia fuera del Mac. |
| Firma de la app del Mac | Llavero de sesión del Mac del autor: certificado propio «Alinea» (creado el 2026-12-19 con `mac/crear-certificado.sh`, válido 10 años) | Desde la 0.2.16 las apps se firman con él: identidad estable entre versiones, para que macOS no vuelva a pedir permisos tras cada actualización (comprobar en la próxima). No quita el primer aviso de Gatekeeper. Solo existe en ese Mac: si se pierde, se crea otro y la identidad cambia una vez. Los certificados «Apple Development» del Llavero **no sirven** para distribuir. Sin aviso: certificado «Developer ID Application» de un equipo de pago de Apple Developer + notarización (pendiente de decidir). |
| Firma de Windows | SignPath Foundation | **Solicitada el 2026-12-19; rechazada el 2026-12-20** por poca visibilidad pública (piden estrellas, forks, colaboradores, artículos o menciones externas y actividad sostenida; invitan a volver a pedirlo). Decisión: sin firmar por ahora y volver a pedirlo con más uso. Gratis para código abierto; editor «SignPath Foundation». Requisitos técnicos ya cumplidos: compilación en GitHub (`windows.yml`), privacidad en el instalador, políticas en la web (`#privacidad`, `#firma`) y `docs/FIRMA.md`, información de versión en el `.exe`, verificación en dos pasos. Alternativa: Certum Open Source (~69 €). Aun firmado, SmartScreen avisa hasta que la app gana reputación con las descargas. |
| Secretos de SignPath en GitHub | Settings › Secrets and variables › Actions | Sin crear hasta que aprueben: secreto `SIGNPATH_API_TOKEN`; variables `SIGNPATH_ORGANIZATION_ID`, `SIGNPATH_PROJECT_SLUG`, `SIGNPATH_SIGNING_POLICY_SLUG`; en SignPath, configuraciones de artefacto `exe` e `instalador`. |
| **Firma de Android** | `~/.config/alinea/android-firma.jks` (alias `alinea`) y su contraseña en `android-firma.properties`, junto a la del catálogo (0600). En GitHub: secretos `ALINEA_ANDROID_ALMACEN_B64` y `ALINEA_ANDROID_CLAVE` (2026-12-20) | Creada el 2026-12-20 (RSA 4096, ~33 años, «CN=Alinea»). Firma el APK de la web y el AAB; en Google Play es la **clave de subida** (la de firma la genera y guarda Google; ver `movil/tiendas/google-play.md`). **Guardar otra copia fuera del Mac**: sin ella, el APK de la web no se puede actualizar. |
| Firma de iPhone | Cuenta de Apple Developer del colaborador (equipo `CR6CKJ247R`), firma automática de Xcode | Desde este Mac, Xcode ya firma con su cuenta. Para que GitHub suba a TestFlight: clave de API de App Store Connect (rol Administrador) en los secretos `ASC_KEY_ID`, `ASC_ISSUER_ID`, `ASC_KEY_P8_B64` (sin crear). |
| Configuración del receptor de informes | servidor, `private/alinea-config.php` (fuera de la web) | `secreto` (firma de los tokens) y `destino` (correo que recibe los informes). |
| Verificación de Google Search Console | `web-publica/google2d6f2062d648b43a.html` | No borrar. |
| Clave de IndexNow | `web-publica/<clave>.txt` | Pública por diseño; no borrar. |

## 8. Servidor web

- Hosting con PHP; la web pública es `web-publica/` y lo privado está en `private/`, un nivel por
  encima, fuera de la web:
  - `private/informes/`: un `.json` por informe (y las imágenes del formulario), 0600. Se borran a
    los 12 meses (`caducar.php`).
  - `private/uso/AAAA-MM.jsonl`: avisos de uso. Cada mes se borra cuando han pasado 12 meses desde
    que terminó (`caducar.php`); quedan solo los totales del correo mensual.
  - `private/descargas/AAAA-MM.json`: descargas por día y tipo (sin IPs), de `contar-descargas.php`.
  - `private/descargas/equipos-AAAA-MM.json` y `clave-AAAA-MM`: huellas de IP del mes (HMAC-SHA256
    con una clave al azar de ese mes, 20 caracteres) para contar **equipos distintos** que
    descargan; `informe-mensual.php` las borra, con su clave, al enviar el resumen del mes. La web
    lo dice en «Privacidad».
  - `private/scripts/`: las tareas del servidor (de `servidor/` del repositorio; las sube
    `publicar-web.sh`).
  - `private/limite/`, `private/usados/`: límites de envío (huella de IP con sal diaria, se borra con el
    primer envío de cada día) y tokens ya usados.
- Cada informe llega también por correo, con el detalle adjunto.
- El servidor web guarda su propio registro de visitas (con IP) unas dos semanas (`log/`, un archivo
  por día), como cualquier hosting; la web lo dice en «Privacidad».
- **Tareas programadas** (`crontab` del usuario del sitio, líneas «# alinea», las deja
  `publicar-web.sh` en cada publicación):
  - **00:30 cada día**, `contar-descargas.php`: cuenta las descargas de ayer en el registro de
    visitas. Un equipo cuenta una vez por archivo y día (la IP solo en memoria); fuera rastreadores,
    herramientas y **analizadores de enlaces** (un mismo equipo que baja las tres versiones el mismo
    día, que se cuentan aparte como «analisis») y, desde el 2027-01-02, **navegadores que ya nadie
    usa** (`MSIE`, Chrome con más de año y medio, iOS anterior al 15) y direcciones con bytes raros
    tras el nombre del archivo: programas automáticos que se hacen pasar por personas. Las
    actualizaciones con un clic de la app (agente `Alinea/…`, antes `Go-http-client`) se cuentan
    aparte. Con `--todo` recuenta todo el registro disponible (unas dos semanas); un día en que todas
    las descargas eran de robots queda a cero.
  - **08:00 el día 1 de cada mes**, `informe-mensual.php`: correo «[Alinea] Uso de <mes>» al mismo
    destino que los informes, con **equipos distintos** que usan la app (instalaciones; nuevos y
    total desde el principio) y que la descargan (por IP, aproximado), sistemas, versiones, descargas,
    actualizaciones, análisis descartados, total de GitHub e informes recibidos por tipo, motivo y
    marca, comparado con el mes anterior. A mano: `php informe-mensual.php AAAA-MM` (envía) o con
    `--ver` (solo en pantalla). Las instalaciones «en los últimos 12 meses» (antes «desde el
    principio»): los avisos más antiguos ya no están.
  - **01:15 cada día**, `caducar.php`: borra lo que ha pasado su plazo (informes de más de 12 meses y
    meses de avisos de uso terminados hace más de 12). Son los plazos que promete la web en «Eliminar
    tus datos» (`#eliminar-datos`, dentro de `#ayuda`). A mano, `php caducar.php --ver` dice qué borraría.
- **Peticiones de borrado** (formulario con el motivo «Eliminar datos» o correo a
  `alinea@palabrea.com`): contestar y borrar en un máximo de 30 días el informe en `private/informes/`
  (su `.json` y sus imágenes) y el correo con el que llegó. La web nombra como responsable de los
  datos al autor.
- `.htaccess`: sin listado de carpetas (`Options -Indexes`), sin caché para HTML/JSON/firma y para
  las descargas (`.zip`, `.exe`), caché de un día para imágenes, texto en UTF-8.

## 9. Compilación en GitHub

- `.github/workflows/pruebas.yml`: `nucleo/probar.sh` en cada push a `main` y en cada pull request.
- `.github/workflows/windows.yml`: compila `Alinea.exe` y el instalador desde el repositorio (al
  etiquetar `v*` o a mano con `gh workflow run windows.yml`). Si existe `SIGNPATH_API_TOKEN`, firma el
  `.exe`, genera el instalador con ese `.exe` y firma el instalador; cada firma espera la aprobación
  manual en SignPath. Deja el artefacto `alinea-windows` (`exe/Alinea.exe`,
  `instalador/Alinea-Instalador.exe`).
- `.github/workflows/movil.yml`: apps del móvil en cada push a `main` que toque `movil/`, `nucleo/` o
  `VERSION`, con cada etiqueta `v*` y a mano. Android (Ubuntu): artefacto `alinea-android` con
  `Alinea-<versión>.apk` y `.aab` firmados. iOS (macOS): comprueba que compila; con los secretos
  `ASC_*`, firma y sube a App Store Connect con una etiqueta o con «subir_ios». Detalle: `MOVIL.md`.

## 10. Buscadores y agentes de IA

- Título y descripción con lo que se busca; `canonical`, Open Graph e imagen `og.png` (1200×630).
- Datos estructurados JSON-LD: `SoftwareApplication`, `WebSite` y `FAQPage`. **Las preguntas del
  JSON-LD tienen que coincidir con la sección visible «Preguntas frecuentes».**
- La tabla de marcas y la versión se escriben en el HTML al publicar (sin depender de JavaScript).
- **Inglés:** `web-publica/en/index.html` (https://alinea.palabrea.com/en/), traducción de la española con
  los mismos `id` (la app enlaza `/en/#descargas` y `/en/#ayuda`) y rutas absolutas (`/descargas/`, `/api/`).
  `hreflang` es/en/x-default (→ español) en las dos y en `sitemap.xml`; enlace «English» / «Español» en
  la cabecera y el pie. **Al cambiar un texto de la española, cambiar también la inglesa** (mismas
  preguntas en su JSON-LD). Su formulario manda `idioma=en` y `api/` responde los errores en inglés
  (`ERRORES_EN` en `comun.php`); los correos al autor siguen en español. Insignia `app-store-en.svg`.
- `llms.txt`: resumen para agentes de IA (con la lista de marcas, generada), en español y, debajo, en
  inglés (un solo archivo en la raíz, como pide la convención). `robots.txt` deja pasar a
  todos, incluidos los rastreadores de IA, y apunta a `sitemap.xml`.
- Alta en **Google Search Console** y **Bing Webmaster Tools** (2026-12-19), con el mapa del sitio
  enviado. IndexNow avisa a Bing en cada publicación.
- Ficha de GitHub: descripción en español e inglés y temas (antenna, nanostation, dbm…).
- **Palabras clave** (2026-12-20, a partir del autocompletado de Google): «alinear antenas punto a
  punto», «cómo alinear antenas Ubiquiti», «alinear antenas TP-Link / MikroTik», «llevar internet a
  otra casa», «orientar antena de internet», «airLink», «alinear con Google Maps». Cada una tiene su
  pregunta frecuente; «WiFi» va en el título y el H1, e «internet» en la descripción (se escribe
  siempre «WiFi», como se teclea, no «Wi‑Fi»). No se persiguen Starlink, satélite, TV ni 4G/5G (Alinea no sirve: abandonos);
  la pregunta de la antena del operador lo dice para filtrar desde el propio resultado. Ni consejos de
  compra («antena para 5 km»). Para ver cómo se busca: Search Console (Rendimiento → Consultas),
  Investigación de palabras clave de Bing, Planificador de palabras clave de Google Ads y Google Trends.
- **Favicon:** `favicon.ico`, `icono-192.png` y `apple-touch-icon.png` además de `icono.svg`
  (Google tarda semanas en cambiar el icono y el nombre del sitio en los resultados).

## 11. Métricas

- **Correo mensual** el día 1 (sección 8): el resumen de todo lo de abajo, sin hacer nada.
- **Uso:** `./scripts/uso.sh`.
- **Informes:** en el correo y en `private/informes/` del servidor.
- **Descargas:** `private/descargas/` (recuento diario, desde el 2026-12-09) y
  `gh api repos/curringas/alinea/releases -q '[.[].assets[].download_count] | add'`. El registro de
  visitas en bruto (`log/`) trae mucho ruido: rastreadores y analizadores de enlaces que bajan las
  tres versiones a la vez (en diciembre, 10 de 14 «descargas» lo eran). Desde el 2026-12-20 se
  cuenta también el APK de Android («android»), y el aviso de uso acepta los sistemas `android` e `ios`.
- **Búsquedas:** Search Console (Rendimiento, Páginas, Mejoras) y Bing Webmaster Tools.

## 12. Pendiente

Estado al 2027-01-02 (versión publicada: 0.2.21). Lo del producto (requisitos y fases) está en
`ESPECIFICACIONES.md`; aquí, lo operativo.

**Probar (lo tiene que hacer alguien con el equipo):**
- **Aspecto nuevo y avisos por sonido** (desde 0.2.17):
  con antenas reales, que el «ding‑ding» al superar el mejor no moleste con la señal oscilando y
  que el aviso de «aprieta el soporte» llegue bien; dentro de la ventana de la app en Mac y en
  Windows (WebView2); en un iPhone con el interruptor de silencio puesto; el icono nuevo en Windows.
- **Windows real**, con la 0.2.14 o 0.2.15 instalada: que salga «Actualizar ahora» y pase sola a
  la 0.2.16 (primera prueba real de la actualización con un clic en Windows); la página Privacidad
  del instalador; la versión portable ofrece «Descargar»; y desinstalar diciendo Sí a borrar los
  datos (contraseñas, caché y `%ProgramData%\Alinea` borrados).
- **Mac Intel o con macOS 13–26:** que la 0.2.16 abra (hasta la 0.2.15 solo abría en Apple Silicon
  con macOS 27.2). Y en este Mac, que la próxima actualización no vuelva a pedir el permiso de Red
  local (firma propia desde la 0.2.16).
- **Ubiquiti:** que con la 0.2.11 o posterior salga sola al buscar (llegará un informe automático
  «Conecta y lee la señal · airos» o «Entra en la antena…» con la huella).
- **Aviso de uso por POST:** que los avisos de la 0.2.15 o posterior lleguen (`./scripts/uso.sh` a
  partir del 2026-12-20).
- **Tareas del servidor:** que `private/descargas/2026-12.json` tenga el día 19 el 20 de diciembre
  (recuento nocturno) y que el 1 de enero llegue solo el correo «Uso de diciembre» (el de prueba,
  enviado a mano el 2026-12-19, llegó bien).

- **App del móvil** (hecha el 2026-12-20, `MOVIL.md`): probada por Curro en un Android y en su iPhone
  (instalación, pantallas y sonido de voz) y con el Mac contra un enlace Todaair real activo (0.2.18:
  −67 dBm estable, «enlace activo»). Falta confirmar en el móvil con el enlace activo: los pitidos con
  el tono nuevo, el aviso «se ha cortado el enlace» al mover la antena, el interruptor de silencio del
  iPhone, el adaptador USB a cable de red, una WiFi sin internet (Android), el panel de la antena y
  «Ayúdanos a añadir tu antena» dentro de la app.
- **Inglés (0.2.19):** comprobado en el navegador (pantallas del ordenador y del móvil, demostración,
  `/medir`) y con las pruebas (`TestSinRestosDeEspañol`, JavaScript traducido). Falta verlo en equipos
  reales en inglés: la voz en inglés en Android y iPhone, que el iPhone en inglés reciba la interfaz en
  inglés, el instalador de Windows en inglés y la ventana del Mac con el sistema en inglés.
- **Receta Todaair con `iw` (catálogo v4):** confirmada con el Mac; falta verla en firmwares Gargoyle
  sin `iw` (usa `update_strength.sh` de respaldo).

**De los informes recibidos (repaso del 2027-01-02):**
- **Publicado en la 0.2.21** (2027-01-02): el móvil sin Wi‑Fi ni cable ya no busca por
  los datos móviles y lo dice de título («Conecta el móvil a la Wi‑Fi», sin la lista de
  comprobaciones); escribir la IP a mano avisa de lo mismo. Antes, informes de Android con 504 en
  215 de 254 direcciones por el proxy del operador, y «No conecta» con la IP escrita a mano.
  **Probado el 2027-01-02 en el iPhone del autor** (Wi‑Fi apagada, datos móviles); en Android no
  se ha podido probar (mismo núcleo y misma página). Solo se activa en el móvil: el ordenador sin red
  usa 127.0.0.1 (`sistema.IPLocal`) y siempre tiene direcciones que probar, así que el texto del
  ordenador en `asistente.html` (`TIT_SIN_RED`) no llega a salir; quitarlo o usarlo en otra versión.
- **iPhone «0 equipos de 254»** (7 informes, 0.2.19–0.2.20): ni una petición; lo más probable, el
  permiso de Red local denegado o no estar en la red de la antena. Descartado en el iPhone del
  autor que el «cable» de tres de ellos sea una interfaz interna: con Wi‑Fi solo hay `en0`; con el
  cable USB al Mac, `en2` con 169.254 (ya se ignora); el Punto de acceso personal no es `en*`. Serían
  adaptadores de cable de red de verdad.
- **Descargas desde el 23-12:** casi todas eran programas automáticos; quitados, quedan 2 (Android).

**Esperando a terceros:**
- **App Store:** 0.2.18 **aprobada y publicada** (2026-12-21, «Ready for Distribution»):
  https://apps.apple.com/es/app/alinea-alinear-antenas/id6849973914. Sin China continental (pide
  evaluación de seguridad y declaración AIGC: si aparece marcada en Disponibilidad, quitarla). La **0.2.19**
  (compilación 14), con el inglés (en-US) añadido a la ficha (`movil/tiendas/app-store.en.md`;
  capturas, las españolas hasta tener inglesas), se envió a revisión y está **aprobada y publicada**
  («Ready for Sale», comprobado por la API el 2026-12-23). Si la tarea «ios» de GitHub sale cancelada sin error, es que no había Macs
  libres en GitHub (le pasó a la etiqueta v0.2.19): relanzarla con `gh run rerun <id> --failed`. En la web
  (2026-12-22): insignia «Consíguelo en el App Store» (`web-publica/app-store.svg`, la oficial con la
  primera línea en español) junto a las descargas y en la pregunta del móvil. GitHub ya sube las compilaciones de iPhone
  (secretos `ASC_*` puestos; primera subida, la ejecución 11 del flujo «Móvil»). Desde abril de
  2027 App Store Connect exige el SDK de iOS 27 (Xcode 27); Apple lo avisó al subir la 0.2.19 (ITMS-90725,
  hecha con el SDK de iOS 26.5). Desde el 2026-12-23 la tarea `ios` usa `runs-on: xcode-27` (runner
  estándar, gratis en repositorios públicos; `macos-latest` solo trae Xcode 26.x). La **0.2.20** (compilación 21, la primera
  con Xcode 27) se subió desde GitHub y se **envió a revisión** el 2027-01-01 por la API (`asc.py`), con las
  novedades en español e inglés: comprobar que Apple no manda el aviso ITMS-90725 y que la aprueba.
  La **0.2.21** (compilación 29) se compiló y subió **desde este Mac** con Xcode 27 y la clave de API
  (`xcodebuild archive` + `-exportArchive` con `exportar-appstore.plist`, los mismos pasos que
  `movil.yml`), porque la tarea `ios` de GitHub se quedó dos veces 15 min sin Mac `xcode-27` libre y
  salió cancelada. Enviada a revisión el 2027-01-02 por la API (`asc.py enviar`). Si vuelve a pasar,
  hacer lo mismo con un número de compilación mayor que el último de App Store Connect.
- **Google Play** (cuenta del autor; estado al 2026-12-22): app creada y la **0.2.18 publicada en
  la prueba interna** (lista de testers «Alinea interna», un solo tester: el autor). Hasta la revisión
  de Google sale como «es.alinea.app (unreviewed)»; desde el enlace de la prueba tarda ~1 h en
  aparecer. La cuenta exige **prueba cerrada con al menos 12 testers durante 14 días** antes de
  producción (la interna no cuenta). Pasos que faltan, en orden:
  1. Probarla en un Android desde Google Play (antena real y de demostración).
  2. ~~Cómo pedir que se borren los datos~~: hecho el 2026-12-23, apartado «Eliminar tus datos»
     (`#eliminar-datos`, dentro de `#ayuda`, en español e inglés), con plazos, responsable y
     `alinea@palabrea.com`; el formulario tiene el motivo «Eliminar mis datos». La app de Google Play no
     avisa de versiones nuevas (el núcleo del móvil va sin aviso de versión), así que no lleva al .apk.
  3. Reunir 12 testers con Android y su correo de Google (mejor 15 o más, por si alguno se da de baja).
     Desde el 2027-01-01 la prueba cerrada usa un Grupo de Google abierto: cada tester se une solo desde
     la invitación por correo (unirse al grupo, aceptar la prueba e instalar). Había 5 apuntados.
  4. Lanzar la prueba cerrada y mandarla a revisión; mantenerla 14 días con 12 o más apuntados.
  5. Pedir el acceso a producción y responder el cuestionario de Google sobre la prueba. Aunque la
     prueba cerrada empezara el 2026-12-23, no se podría pedir antes del 2027-01-06.
  La **0.2.20** (código 220) está en la prueba interna desde el 2027-01-01, subida por la API de Google
  Play (cuenta de servicio con permisos de publicar en pruebas). La prueba cerrada (`alpha`) tenía la 0.2.18
  publicada y desde el 2027-01-01 tiene también la 0.2.20 (pendiente de la revisión de Google). La
  **0.2.21** (código 221) está en las dos pruebas desde el 2027-01-02 (`play.py subir` + `promover … alpha`).
- **SignPath:** rechazada el 2026-12-20 por poca visibilidad pública. Volver a pedirlo cuando haya
  señales externas (estrellas, forks, menciones en foros, artículos o vídeos); va unido a la
  difusión de «Mejoras conocidas». Si aprueban, configurarlo (secciones 7 y 9).
- **Google y Bing:** que indexen la web; revisar Search Console (Páginas, Mejoras, Rendimiento) en un
  par de semanas.

**Decidir (Curro):**
- **Mac:** por ahora, certificado propio (sección 7). Si los datos de uso lo justifican (muchas
  instalaciones en Mac o abandonos por el aviso), cuenta personal de Apple Developer (99 $/año) para
  firmar con «Developer ID» y notarizar, sin ningún aviso al abrir.
- **Modelo comercial** (Q3 de las especificaciones): con la GPL, lo que se cobre tendría que ser un
  servicio del servidor (informe PDF, historial en la nube, soporte), no una parte del programa; y
  la web dice hoy «sin ánimo de lucro». Decidir con datos de uso.
- **Google Play:** a quién pedir que sea tester (12 o más, con Android) para la prueba cerrada.

**Mejoras conocidas, sin hacer:**
- La app no dice si la marca de una antena está verificada con equipo real (la web sí).
- **Actualización automática en el ordenador** (propuesta del 2026-12-23, aparcada por Curro): hoy
  Mac y Windows avisan y se instalan con un clic en «Actualizar ahora». La idea: descargar en segundo
  plano, comprobar la firma como ahora e instalar al cerrar la app o al abrirla la vez siguiente,
  nunca mientras se mide. Por orden:
  1. **Mac:** sin preguntar nada (la app está en Aplicaciones y se cambia ella misma). Probarlo aquí
     con una actualización de prueba (secciones 3–6), sin publicar.
  2. **Windows:** igual, pero el instalador va a «Archivos de programa» y Windows seguirá pidiendo
     «¿Permitir cambios?» una vez. Para que sea silencioso habría que instalar solo para el usuario
     (sin administrador) y pasar las instalaciones existentes a la carpeta nueva: solo con un Windows
     real para probarlo.
  3. **Android:** el .apk de la web no puede instalarse sin que la persona pulse «Instalar» (y Google
     Play prohíbe esa función en su versión). Cuando Play sea público, que la web lleve allí y se
     actualice sola. iPhone y Google Play ya se actualizan solos con la tienda. La versión portable
     de Windows seguirá solo con el aviso.
- Guardar una copia de la clave privada del catálogo y de la de firma de Android fuera del Mac (sección 7).
- Difusión: foros de WISP e instaladores, comunidades de Ubiquiti y MikroTik (enlaces hacia la web).
- **SEO:** a primeros de enero, mirar en Search Console qué consultas traen visitas y ajustar el título y
  las preguntas. Después, guías cortas por marca («Cómo alinear antenas Ubiquiti», «…TP-Link CPE210»,
  «…MikroTik»), cada una en su página. Probar con un cliente de internet rural por radio (la pregunta de
  la web dice «en principio sí, aún no probado»).
