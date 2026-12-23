# App Store: todo lo que hay que rellenar

Cuenta: Apple Developer del colaborador (equipo `CR6CKJ247R`); en la tienda
aparecerá él como vendedor. Paso a paso para publicar: [`docs/MOVIL.md`](../../docs/MOVIL.md).
Imágenes: carpeta [`imagenes/`](imagenes/) (pantallas reales de la app con la antena de demostración y datos de ejemplo).

## Crear la app (App Store Connect › Apps › +  › Nueva app)

| Campo | Valor |
|---|---|
| Plataformas | iOS |
| Nombre | `Alinea: alinear antenas` (23/30) |
| Idioma principal | Español (España) |
| ID del paquete | `es.alinea.app` (ya registrado en el equipo al compilar desde Xcode) |
| SKU | `alinea-ios` |
| Acceso de usuarios | Acceso total |

## Información de la app

| Campo | Valor |
|---|---|
| Subtítulo (30) | `Alinea tu enlace por el sonido` (30) |
| Categoría principal | Utilidades |
| Categoría secundaria | Productividad |
| Derechos de contenido | No contiene, muestra ni accede a contenido de terceros |
| Clasificación por edades | Responder «No»/«Ninguno» a todo el cuestionario → **4+** |
| URL de la política de privacidad | `https://alinea.palabrea.com/#privacidad` |
| Licencia | Contrato de licencia estándar de Apple |

## Versión 1 (página de la versión, es-ES)

**Texto promocional** (170, se puede cambiar sin nueva versión):

```
Alinea tu antena sin mirar la pantalla: el iPhone pita más rápido cuanto mejor apuntas. Gratis, sin anuncios y con una antena de demostración para probarla.
```

**Descripción** (4000):

```
Alinea te ayuda a apuntar las antenas de un enlace inalámbrico punto a punto: las que llevan internet a otra casa, una nave, una finca o una casa de campo.

Subido al mástil no puedes mirar una pantalla. Por eso Alinea te guía con el sonido: el iPhone pita más rápido cuanto mejor es la señal. Gira la antena despacio y quédate donde más pite. Cuando superas tu mejor señal oyes un «ding‑ding», y si te alejas, dos tonos que bajan. También puede decirte la cifra en voz alta. Suena aunque tengas el interruptor de silencio puesto.

SOLO CON EL IPHONE
• Busca las antenas de tu red sin que tengas que saber su dirección.
• Reconoce la marca y entra con la contraseña de fábrica; si la cambiaste, te la pide y la guarda en el llavero del iPhone.
• Te dice qué antena mide la señal y si las dos se oyen.
• Medidor grande, que se lee al sol, con la cifra en dBm, una escala de floja a excelente, tu mejor señal y la gráfica del último minuto.
• La pantalla no se apaga mientras alineas.

PENSADA PARA QUIEN NO SABE DE REDES
Sin configurar nada y sin jerga: paso a paso, encontrar la antena, comprobar el enlace y alinear con el sonido.

QUÉ NECESITAS
• Que el iPhone esté conectado a la red de las antenas: la WiFi de tu casa o, si en el mástil no llega, un adaptador de USB‑C o Lightning a cable de red enchufado al alimentador de la antena.
• El iPhone tiene que tener esa WiFi allí donde vas a alinear. Si no llega hasta el mástil, déjalo abajo, donde sí llegue, y sube con auriculares Bluetooth: alcanzan unos metros más.
• Antenas compatibles: probada a fondo con Ubiquiti (airMAX: NanoStation, LiteBeam, NanoBeam, PowerBeam…) y Todaair. Además reconoce MikroTik, TP‑Link Pharos (CPE210, CPE510…), Cambium ePMP, EnGenius, LigoWave, Tenda y Mimosa, aún sin probar con equipo real.

¿NO TIENES LA ANTENA A MANO?
Prueba la app con la antena de demostración: una señal simulada que sube y baja.

GRATIS, SIN PUBLICIDAD Y DE CÓDIGO ABIERTO
Proyecto sin ánimo de lucro con licencia GPL‑3.0. Alinea no configura tus antenas: solo lee la señal. Funciona sin internet junto a la antena.

También para ordenador (Windows y Mac) en alinea.palabrea.com
```

**Palabras clave** (100, separadas por comas, sin espacios):

```
antena,alinear,enlace,wifi,punto a punto,señal,dBm,ubiquiti,mikrotik,tp-link,airmax,wisp,cpe,radio
```

| Campo | Valor |
|---|---|
| URL de soporte | `https://alinea.palabrea.com/#ayuda` |
| URL de marketing | `https://alinea.palabrea.com` |
| Copyright | `2026 Alinea` |
| Versión | el número de `VERSION` (p. ej. `0.2.17`) |
| Compilación | la subida desde GitHub Actions o Xcode (aparece tras unos minutos de proceso) |

**Capturas de pantalla** (iPhone 6,9", 1290×2796; valen para todos los tamaños de iPhone), en este
orden: `imagenes/iphone-1-medidor.png`, `iphone-2-enlace.png`, `iphone-3-mejor.png`,
`iphone-4-antes.png`, `iphone-5-marcas.png`. La app es solo para iPhone (no hace falta iPad).

**Icono:** va dentro de la app (`movil/ios/Alinea/Assets.xcassets/AppIcon.appiconset/icono-1024.png`).

**Novedades de la versión** (0.2.19; para la primera versión no se pide):

```
Alinea ya habla inglés: la app sigue el idioma de tu iPhone (español o inglés) y puedes cambiarlo abajo en la pantalla principal. Además, si la primera búsqueda no encuentra nada, la app vuelve a buscar y te recuerda el permiso de Red local.
```

## Información para la revisión de la app (App Review)

| Campo | Valor |
|---|---|
| Inicio de sesión necesario | No |
| Contacto | Nombre y teléfono del colaborador; correo `alinea@palabrea.com` |

**Notas para la revisión** (en inglés, que es lo que leen; las mismas que en [`app-store.en.md`](app-store.en.md)):

```
Alinea helps people align point-to-point wireless antenna links (e.g. Ubiquiti, MikroTik, TP-Link CPEs) by sound: it reads the antenna's signal level over the local network and beeps faster as the signal improves, so the user can align the antenna on a mast without looking at the screen.

No account is needed. The app scans the iPhone's local network for the user's own antennas (that is why it asks for Local Network access) and only reads the signal level with the antenna's factory password or the one the user types in. It never changes the antenna's configuration.

Without antennas on your network, the app shows "I couldn't find any antennas". To try it, tap "Try it with a demo antenna" at the bottom of that screen: it opens the meter with a simulated signal (beeps, best value, graph). Tap "Start measuring" to start.

The interface is in English or Spanish, following the device language (it can be switched at the bottom of the main screen). The app is free, open source (GPL-3.0 with an additional permission for app stores: https://github.com/curringas/alinea/blob/main/PERMISO-TIENDAS.md) and has no ads or tracking.
```

## Privacidad de la app (App Store Connect › Privacidad de la app)

«¿Recopilas datos de esta app?» **Sí**. Tipos (coinciden con `PrivacyInfo.xcprivacy`):

| Tipo | Uso | ¿Vinculado a la identidad? | ¿Rastreo? |
|---|---|---|---|
| Diagnóstico › **Otros datos de diagnóstico** (informes técnicos sin contraseñas, IPs ni MACs) | Funcionalidad de la app | No | No |
| Uso › **Interacción con el producto** (aviso de uso diario: número al azar, versión, sistema) | Análisis | No | No |
| Información de contacto › **Correo electrónico** (solo si lo escribe al enviar un informe) | Funcionalidad de la app | Sí | No |

Resultado en la tienda: «Datos no vinculados a ti: Diagnóstico, Uso» y «Datos vinculados a ti:
Información de contacto». Sin rastreo.

## Exportación y cifrado

`ITSAppUsesNonExemptEncryption = NO` ya está en el `Info.plist`: solo usa el cifrado estándar del
sistema (HTTPS). No hace falta documentación de exportación.

## Precio y disponibilidad

Gratis. Todos los países (o, para empezar, España y Latinoamérica). Disponible también en Mac con
Apple Silicon: **desmarcar** «Disponible en Mac» (hay app propia para Mac).
