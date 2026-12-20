# App móvil sin ordenador: viabilidad (2026-12-19)

> **Hecha el 2026-12-20** siguiendo este plan, con dos cambios: Android e iOS a la vez, y sin sonido
> con la pantalla bloqueada (la pantalla se queda encendida). Cómo está hecha, compilar y publicar:
> [`../MOVIL.md`](../MOVIL.md).

**Objetivo:** alinear un enlace solo con el móvil, descargando Alinea desde Google Play y la App
Store, sin ordenador. Es la fase P2 «App móvil nativa» de `ESPECIFICACIONES.md`.

**Conclusión:** **viable**, con un límite importante: el móvil tiene que poder llegar por Wi‑Fi a la
red de las antenas (o con un adaptador USB‑Ethernet). Se puede reutilizar casi todo el núcleo en Go y
la interfaz web actual. Recomendado: **Android primero** y después iOS.

## 1. Qué hace hoy el ordenador y quién lo haría en el móvil

| Hoy lo hace el ordenador | En el móvil |
|---|---|
| Estar en la red de las antenas (normalmente por cable) | Por la **Wi‑Fi** de la casa (la antena cercana está en esa red y, con el enlace en puente, también la lejana). Si en el mástil no llega la Wi‑Fi: **adaptador USB‑C/Lightning a Ethernet** conectado al inyector PoE (Android e iPhone los admiten), o un pequeño router de viaje. |
| Buscar antenas, reconocer la marca, entrar y leer la señal | El **mismo núcleo Go**, compilado para el móvil con `gomobile` (ver §3). |
| Pitar en el móvil a través de su Wi‑Fi propia y un QR | Innecesario: el propio móvil busca, mide y pita. **Más simple para un novato** (un solo aparato). |
| Crear una Wi‑Fi si no la hay junto a la antena | No hace falta (ni es posible). |
| Guardar contraseñas | Llavero (iOS) / Keystore (Android). |

**Límites (los mismos o parecidos a los del ordenador):**
- Si la antena está en **otra subred** (p. ej. la IP de fábrica `192.168.1.20` en una casa con
  `192.168.0.x`), el móvil no llega. El ordenador tampoco, salvo configurando su red; en el móvil no
  se puede. Habrá que explicarlo y ofrecer el adaptador Ethernet + guía.
- Sin Wi‑Fi ni cable en el mástil, no hay medición.
- Pitar con la pantalla bloqueada: posible (audio en segundo plano en iOS, servicio en primer plano
  en Android), y hay que justificarlo en la revisión de las tiendas.

## 2. Requisitos técnicos por plataforma

**Ambas:** escanear la /24 por TCP (como hoy), HTTP en claro y HTTPS con certificado autofirmado
hacia la red local. Si lo hace el núcleo Go (su propio TLS), no aparece un «TrustManager inseguro» en
Java/Swift, que es lo que vigilan las tiendas.

**iOS:**
- Permiso de **Red local** (`NSLocalNetworkUsageDescription`), obligatorio para hablar con equipos
  de la red (también por IP directa).
- Excepción ATS `NSAllowsLocalNetworking` para HTTP en claro hacia la red local.
- Nombre de la Wi‑Fi: permiso de ubicación + capacidad «Access WiFi Information» (opcional).
- Modo de audio en segundo plano para pitar con la pantalla bloqueada.
- Compilar requiere Mac con Xcode (lo hay).

**Android:**
- Permisos `INTERNET` y `ACCESS_WIFI_STATE`; tráfico en claro permitido (configuración de seguridad
  de red), justificado por ser equipos locales.
- Servicio en primer plano con notificación para seguir pitando con la pantalla apagada.
- Android Studio + NDK para `gomobile`.

## 3. Cómo construirla reutilizando lo que hay

- **Núcleo:** `gomobile bind` del paquete Go (recetas, catálogo firmado, descubrimiento, lectura,
  informes, aviso de uso, servidor local). `golang.org/x/mobile` lo mantiene el equipo de Go como
  experimental (sin soporte); hay forks activos si hiciera falta.
- **Interfaz:** la app nativa (Kotlin / Swift, mínima) abre una **WebView** contra el servidor local
  del núcleo en `127.0.0.1`, como hace hoy la ventana del Mac. Se adaptan `asistente.html` y
  `movil.html` a pantalla pequeña y a «un solo aparato» (sin QR ni Wi‑Fi propia).
- **Lo propio de cada plataforma** es la interfaz `sistema.Sistema` (nombre del sistema, tipo de
  conexión, contraseñas, nombre de la Wi‑Fi; el hotspot devuelve «no disponible»), implementada en
  Kotlin/Swift y pasada al núcleo.
- **Actualizaciones:** las hacen las tiendas; se desactiva «Actualizar ahora» en móvil. El catálogo
  firmado se sigue actualizando solo.

## 4. Distribución, cuentas y licencia

| | Android | iOS |
|---|---|---|
| Tienda | Google Play | App Store |
| Cuenta | Probablemente la **cuenta de Google Play del mismo colaborador** (ya pagada; aparecería su nombre de desarrollador; hay que darnos acceso en Play Console). Si es **personal y se creó después del 13‑11‑2023**, exige una **prueba cerrada con 12 testers durante 14 días seguidos** antes de publicar; si es anterior o de organización, no. Alternativa: cuenta personal nueva (25 $ una vez, con los 12 testers). | Cuenta de Apple Developer de un colaborador, ya pagada (99 $/año). Aparecerá **su nombre como vendedor**. Hay que darnos acceso en App Store Connect (rol Admin o App Manager). |
| Alternativas sin coste | **APK firmado en la web** (descarga directa) y **F‑Droid** (gratis, compila desde el código; encaja con la GPL). | Ninguna para el público general (TestFlight para pruebas). |
| Revisión | Automática + manual; justificar tráfico en claro y servicio en primer plano. | Manual; justificar Red local, audio en segundo plano y que no es una herramienta de intrusión (solo lee la señal de antenas del usuario con sus credenciales). Etiquetas de privacidad: declarar informes técnicos y aviso de uso. |

**Licencia (GPL‑3.0 y App Store):** las condiciones de la App Store se consideran incompatibles con
la GPL (caso VLC, Wesnoth). La solución habitual (Signal, KDE Connect) es un **permiso adicional
(sección 7 de la GPLv3)** que autoriza distribuir por tiendas con condiciones restrictivas. Lo
puede dar el autor porque hoy **es el único titular del código** (43 commits, un autor); a partir
de entonces, las aportaciones de terceros tendrían que aceptarlo (añadirlo a `CONTRIBUTING.md`). Las
librerías incluidas son MIT/ISC/BSD (compatibles).

## 5. Recursos y estimación

| Recurso | Para qué |
|---|---|
| Un **móvil Android** y un **iPhone** de pruebas | Probar con antenas reales (Ubiquiti y Todaair ya disponibles). |
| Adaptador USB‑C (y Lightning, si el iPhone lo usa) a Ethernet | Probar el caso «sin Wi‑Fi en el mástil». |
| Android Studio + NDK; Xcode (ya está) | Compilar. |
| 12 personas con Android durante 14 días | Requisito de Google Play (si se publica en Play con cuenta personal). |
| Acceso a la cuenta de Apple Developer del colaborador | Publicar en iOS. |

Estimación de trabajo (orientativa): prueba de concepto con `gomobile` y WebView en Android,
~1 semana; Android completo (permisos, contraseñas, audio en segundo plano, pantallas adaptadas),
2–3 semanas; iOS, 2–3 semanas más; tiendas, 2–4 semanas de calendario (testers, revisiones).

## 6. Plan propuesto

1. **Prueba de concepto Android** (APK sin tienda): ¿encuentra y mide la Ubiquiti y la Todaair desde
   la Wi‑Fi de casa y con adaptador Ethernet? ¿Pita con la pantalla bloqueada? Decide si seguir.
2. **Android completo:** APK firmado en la web y F‑Droid; en paralelo, reunir los 12 testers para
   Google Play.
3. **Licencia:** añadir el permiso adicional para tiendas (GPLv3 §7) y la nota en `CONTRIBUTING.md`.
4. **iOS** con la cuenta del colaborador: TestFlight y después App Store.
5. Web y documentación: botones de Google Play / App Store, y «Con ordenador o solo con el móvil».

**Decisiones pendientes:** confirmar el tipo y la fecha de alta de la cuenta de Google Play del
colaborador (decide si hacen falta los 12 testers), o solo APK + F‑Droid al principio; quién aparece como vendedor en la App Store (el colaborador) y si eso encaja con
cómo se presenta el proyecto; y conseguir los móviles de prueba.

Fuentes: [Google Play, requisito de prueba cerrada](https://support.google.com/googleplay/android-developer/answer/14151465);
[golang.org/x/mobile](https://pkg.go.dev/golang.org/x/mobile); [Signal, permiso adicional para la App Store](https://signal.org/blog/license-update/).
