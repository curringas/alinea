# App del móvil (Android e iPhone)

Alinea solo con el móvil, sin ordenador: el móvil busca las antenas, mide y pita. Viabilidad y
decisiones: [`disenos/2026-12-19-app-movil-viabilidad.md`](disenos/2026-12-19-app-movil-viabilidad.md).

## Cómo está hecha

- **El mismo núcleo Go** que en el ordenador, compilado con `gomobile bind` como biblioteca
  (`movil/nucleo/`, módulo `alinea/movil`, que usa `nucleo/` con `replace`). `Iniciar(carpeta,
  versión, plataforma)` arranca el servidor local en `127.0.0.1:8101` (o un puerto libre) en modo
  **solo móvil** (`servidor.Config.SoloMovil`): sin QR ni WiFi propia, `/medir` lleva al medidor
  (`/movil`) y `/plataforma.js` avisa a las páginas para que cambien los textos («este móvil»,
  botón «Antenas» para volver). Sin aviso de versión nueva ni «Actualizar ahora»: actualizan las
  tiendas. El catálogo de marcas firmado se sigue actualizando solo.
- **Interfaz nativa mínima** que muestra esas páginas en una WebView:
  - **Android** (`movil/android/`, Kotlin, sin bibliotecas externas): `MainActivity` (WebView,
    pantalla siempre encendida, voz con el `TextToSpeech` del sistema porque la WebView de Android
    no trae síntesis de voz), `Red` (elige la WiFi o el cable USB y **ata la app a esa red** si no
    tiene internet, para no salir por los datos móviles), `Credenciales` (contraseñas cifradas con
    una clave del Android Keystore), `PanelActivity` (panel web de la antena dentro de la app).
    Android 8 o posterior; `targetSdk` 36.
  - **iPhone** (`movil/ios/`, Swift/SwiftUI, proyecto generado con xcodegen desde `project.yml`):
    `VistaWeb` (WKWebView, paneles de antenas dentro de la app, la web en Safari), `Plataforma`
    (IP de la WiFi `en0` o del adaptador de cable, contraseñas en el Llavero), audio en modo
    reproducción (suena con el interruptor de silencio) y pantalla siempre encendida. iOS 16 o
    posterior, solo iPhone. Permiso de **Red local** (`NSLocalNetworkUsageDescription`) y
    `NSAllowsLocalNetworking`. Manifiesto de privacidad en `Alinea/PrivacyInfo.xcprivacy`.
- **No se pide ubicación** (ni en Android ni en iOS): solo servía para mostrar el nombre de la WiFi.
  Tampoco hay servicio en primer plano ni audio en segundo plano: la pantalla se queda encendida
  mientras se alinea, que es más simple y evita justificarlo en la revisión de las tiendas.
- **Antena de demostración** (`lectura.IDDemo`, también en el ordenador): en «No he encontrado ninguna
  antena», botón «Probar con una antena de demostración». Señal simulada que sube y baja. Sirve para
  probar la app sin antenas y para la revisión de las tiendas.
- **Probar la interfaz del móvil en el navegador:** `go run ./cmd/alinea --movil --navegador
  --puerto 8131` (desde `nucleo/`).

## Idiomas (inglés y español)

La interfaz es la del núcleo, que elige el idioma con la regla de [`TRADUCCION.md`](TRADUCCION.md)
(cabecera `Accept-Language` de la WebView o la cookie `alinea_idioma` del enlace «English» /
«Español»). Lo nativo de las apps:

- **Android:** textos en `res/values/strings.xml` (inglés, el de reserva) y
  `res/values-es/strings.xml` (español), con las mismas claves; `values-ca`, `values-gl` y `values-eu` son
  copias de `values-es` (en esas lenguas la app va en español). La WebView manda los idiomas del
  móvil en `Accept-Language` (no se cambia). La voz (`TextToSpeech`) empieza en el idioma del móvil
  con la misma regla y cambia al de la interfaz cuando `/plataforma.js` llama a
  `AlineaAndroid.idioma("es"|"en")`.
- **iPhone:** región de desarrollo inglés y localizaciones `en` y `es` (`project.yml`:
  `developmentLanguage`, `CFBundleLocalizations`). Textos en `Alinea/Localizable.xcstrings` (clave
  en inglés) y el permiso de Red local en `Alinea/InfoPlist.xcstrings`. La WKWebView manda en
  `Accept-Language` el idioma con el que se abre la app (inglés o español). Con el iPhone en catalán,
  gallego o euskera la app se abriría en inglés: entonces `VistaWeb` pone la cookie del idioma en
  español solo para esa sesión (si no hay ya una elegida a mano).
- **Fichas de las tiendas en inglés:** [`movil/tiendas/app-store.en.md`](../movil/tiendas/app-store.en.md)
  y [`google-play.en.md`](../movil/tiendas/google-play.en.md) (traducciones de la ficha principal en
  español; capturas, las mismas mientras no haya en inglés).

## Compilar

```bash
./movil/construir.sh android   # núcleo (nucleo.aar) + APK y AAB en build/android/ (firmados)
./movil/construir.sh ios       # núcleo (Nucleo.xcframework) + proyecto movil/ios/Alinea.xcodeproj
```

Necesita Go, `gomobile` y `gobind` (`go install golang.org/x/mobile/cmd/gomobile@<versión de
movil/nucleo/go.mod>`), para Android el SDK con NDK y Java 17, y para iOS Xcode y `xcodegen`
(`brew install xcodegen`). La versión de las apps es la de `VERSION` (en Android, `versionCode` =
mayor·10000 + menor·100 + parche).

**GitHub Actions** (`.github/workflows/movil.yml`) hace lo mismo en cada cambio de `movil/` o
`nucleo/` y con cada etiqueta `v*`: artefacto `alinea-android` (APK y AAB firmados) y comprobación de
que iOS compila; con los secretos de App Store Connect, además firma y sube iOS a TestFlight (con una
etiqueta o lanzándolo a mano con «subir_ios»).

## Firma

- **Android:** clave `~/.config/alinea/android-firma.jks` (alias `alinea`; la contraseña, en
  `~/.config/alinea/android-firma.properties`, que lee `build.gradle.kts`). En GitHub, secretos
  `ALINEA_ANDROID_ALMACEN_B64` y `ALINEA_ANDROID_CLAVE`. **Guardar una copia fuera del Mac**:
  sin ella no se pueden publicar actualizaciones del APK de la web. En Google Play es la clave de
  subida; la de firma la genera y guarda Google (ver [`movil/tiendas/google-play.md`](../movil/tiendas/google-play.md)).
- **iPhone:** firma automática con el equipo del colaborador (`CR6CKJ247R`). Desde este Mac, Xcode
  ya firma con su cuenta. Para que GitHub suba
  las versiones a App Store Connect hace falta una **clave de API de App Store Connect** de su cuenta,
  con rol **Administrador** (para la firma gestionada en la nube): en App Store Connect › Usuarios y
  acceso › Integraciones › Claves de la API del equipo › «+». Guardar en GitHub los secretos
  `ASC_KEY_ID` (ID de la clave), `ASC_ISSUER_ID` (ID del emisor) y `ASC_KEY_P8_B64`
  (`base64 -i AuthKey_XXXX.p8`).

## Publicar

**APK en la web (beta, sin tiendas):** con el flujo «Móvil» terminado en GitHub para el commit
actual, `./scripts/publicar-web.sh --android` sube `descargas/Alinea-Android.apk` (o el de
`build/android/` si no hay compilación de GitHub). Se cuenta en las descargas del mes como «android».

**Google Play** (cuenta del colaborador; ficha completa en
[`movil/tiendas/google-play.md`](../movil/tiendas/google-play.md)):
1. Que el colaborador nos dé acceso en Play Console (Usuarios y permisos › Invitar: permisos de
   administrador de la app o, al menos, publicar y editar la ficha).
2. Crear la app, rellenar la ficha, el contenido de la app y la seguridad de los datos con los textos
   e imágenes de `movil/tiendas/`.
3. Subir el AAB (artefacto `alinea-android`) a la prueba interna (hecho con la 0.2.18, 2026-12-22) y
   después a la **prueba cerrada**: la cuenta pide 12 testers durante 14 días antes de producción (la
   prueba interna no cuenta). Estado y pasos que faltan: `OPERACION.md` §12.
4. Versiones siguientes: subir `VERSION`, esperar a GitHub Actions y subir el nuevo AAB.

**App Store** (cuenta del colaborador; ficha completa en
[`movil/tiendas/app-store.md`](../movil/tiendas/app-store.md)):
1. Crear la app en App Store Connect (ID del paquete `es.alinea.app`).
2. Subir una compilación: lanzar «Móvil» en GitHub con «subir_ios» (necesita los secretos `ASC_*`)
   o, desde este Mac, abrir `movil/ios/Alinea.xcodeproj` en Xcode › destino «Any iOS Device» ›
   Product › Archive › Distribute App › App Store Connect. El número de compilación debe crecer en
   cada subida (GitHub usa el número de ejecución).
3. Probar en TestFlight; rellenar la ficha, la privacidad y las notas para la revisión; enviar a
   revisión.

## Probar (pendiente con equipo real)

Ya probado: Android en el emulador (arranca, busca, entra en una Todaair real con la clave de fábrica
y la lee) y iPhone en el simulador (busca en la red real y encuentra la Todaair). Falta en móviles de
verdad: medir y pitar con un enlace activo, la voz, el interruptor de silencio del iPhone, el permiso
de Red local la primera vez (el primer escaneo puede salir vacío mientras se acepta: «Reintentar»),
el adaptador USB a cable de red, una WiFi sin internet (Android debe atarse a ella), el inglés (interfaz, voz y permiso) con el móvil en inglés y en catalán, y el panel de la
antena y «Ayúdanos a añadir tu antena» dentro de la app.
