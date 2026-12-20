# Google Play: todo lo que hay que rellenar

Cuenta: la de Google Play del colaborador. Paso a paso para publicar:
[`docs/MOVIL.md`](../../docs/MOVIL.md). Imágenes: carpeta [`imagenes/`](imagenes/) (pantallas reales de la app con datos de ejemplo).

## Crear la app (Play Console › Crear app)

| Campo | Valor |
|---|---|
| Nombre de la app | `Alinea: alinear antenas WiFi` (28/30) |
| Idioma predeterminado | Español (España) – es-ES |
| App o juego | App |
| Gratis o de pago | Gratis |
| Declaraciones | Marcar las dos (políticas del programa y leyes de exportación de EE. UU.) |

## Ficha de Play Store (Crecimiento › Presencia en Play Store › Ficha principal)

**Nombre de la app** (30): `Alinea: alinear antenas WiFi`

**Descripción breve** (80):

```
Alinea tu enlace inalámbrico punto a punto guiándote por el sonido. Gratis.
```

**Descripción completa** (4000):

```
Alinea te ayuda a apuntar las antenas de un enlace inalámbrico punto a punto: las que llevan internet a otra casa, una nave, una finca o una casa de campo.

Subido al mástil no puedes mirar una pantalla. Por eso Alinea te guía con el sonido: el móvil pita más rápido cuanto mejor es la señal. Gira la antena despacio y quédate donde más pite. Cuando superas tu mejor señal oyes un «ding‑ding», y si te alejas, dos tonos que bajan. También puede decirte la cifra en voz alta.

SOLO CON EL MÓVIL
• Busca las antenas de tu red sin que tengas que saber su dirección.
• Reconoce la marca y entra con la contraseña de fábrica; si la cambiaste, te la pide y la guarda cifrada en el móvil.
• Te dice qué antena mide la señal y si las dos se oyen.
• Medidor grande, que se lee al sol, con la cifra en dBm, una escala de floja a excelente, tu mejor señal y la gráfica del último minuto.
• La pantalla no se apaga mientras alineas.

PENSADA PARA QUIEN NO SABE DE REDES
Sin configurar nada y sin jerga: paso a paso, encontrar la antena, comprobar el enlace y alinear con el sonido.

QUÉ NECESITAS
• Que el móvil esté conectado a la red de las antenas: la WiFi de tu casa o, si en el mástil no llega, un adaptador de USB a cable de red enchufado al alimentador de la antena.
• El móvil tiene que tener esa WiFi allí donde vas a alinear. Si no llega hasta el mástil, déjalo abajo, donde sí llegue, y sube con auriculares Bluetooth: alcanzan unos metros más.
• Antenas compatibles: probada a fondo con Ubiquiti (airMAX: NanoStation, LiteBeam, NanoBeam, PowerBeam…) y Todaair. Además reconoce MikroTik, TP‑Link Pharos (CPE210, CPE510…), Cambium ePMP, EnGenius, LigoWave, Tenda y Mimosa, aún sin probar con equipo real.

¿NO TIENES LA ANTENA A MANO?
Prueba la app con la antena de demostración: una señal simulada que sube y baja.

GRATIS, SIN PUBLICIDAD Y DE CÓDIGO ABIERTO
Proyecto sin ánimo de lucro con licencia GPL‑3.0. Alinea no configura tus antenas: solo lee la señal. Funciona sin internet junto a la antena.

También para ordenador (Windows y Mac) en https://alinea.palabrea.com
```

**Gráficos**

| Elemento | Archivo |
|---|---|
| Icono de la app (512×512) | `imagenes/icono-512.png` |
| Gráfico de funciones (1024×500) | `imagenes/grafico-play-1024x500.png` |
| Capturas de teléfono (2 a 8; 1080×2160) | `imagenes/android-1-medidor.png` … `android-5-marcas.png`, en ese orden |
| Vídeo | (ninguno) |

**Categoría y contacto** (Presencia en Play Store › Configuración de la tienda)

| Campo | Valor |
|---|---|
| Tipo de app | Aplicación |
| Categoría | Herramientas |
| Etiquetas | Herramientas de red, Utilidades (las que ofrezca Play más parecidas) |
| Correo de contacto | `alinea@palabrea.com` |
| Sitio web | `https://alinea.palabrea.com` |
| Teléfono | (vacío) |

## Contenido de la app (Política › Contenido de la app)

**Política de privacidad:** `https://alinea.palabrea.com/#privacidad`

**Acceso a la app:** «Todas las funciones están disponibles sin restricciones de acceso».
Instrucciones para la revisión (si las pide):

```
No hace falta cuenta. La app busca antenas inalámbricas en la red local del móvil; sin antenas mostrará «No he encontrado ninguna antena». Para probarla, pulse «Probar con una antena de demostración» al final de esa pantalla: abre el medidor con una señal simulada (pitidos, mejor señal, gráfica).
```

**Anuncios:** No, la app no contiene anuncios.

**Clasificación del contenido** (cuestionario IARC): correo de contacto `alinea@palabrea.com`;
categoría **«Todas las demás categorías de apps»** (utilidad, productividad, comunicación u otras).
Responder **No** a todo (violencia, sexo, lenguaje, drogas, apuestas, compras digitales,
interacción entre usuarios, compartir ubicación, contenido generado por usuarios). Resultado
esperado: PEGI 3 / Para todos.

**Público objetivo:** 18 años o más (solo esa franja). ¿Atrae a menores? No.

**Apps de noticias:** No. **Apps de salud:** ninguna. **Apps financieras:** ninguna.
**Apps del Gobierno:** No. **Rastreo de contactos / COVID:** No.

**Seguridad de los datos** (formulario):

| Pregunta | Respuesta |
|---|---|
| ¿Recoge o comparte datos de usuario de los tipos requeridos? | Sí |
| ¿Todos los datos se cifran en tránsito? | Sí (HTTPS) |
| ¿Ofreces una forma de solicitar que se eliminen los datos? | Sí: formulario de contacto de la web (`https://alinea.palabrea.com/#ayuda`) |
| Datos compartidos con terceros | Ninguno |

Tipos de datos recogidos (todos **no se comparten**, **no son obligatorios** —se pueden desactivar
en la app— y se tratan solo para lo indicado):

| Tipo (Play) | Qué es en Alinea | Finalidad |
|---|---|---|
| Rendimiento de la app › **Registros de fallos / Otros datos de rendimiento** (diagnóstico) | Informes técnicos cuando no encuentra antenas o no conecta: versión, sistema, respuestas de la antena, sin contraseñas, cookies, IPs ni MACs | Funciones de la app; analíticas |
| Actividad en la app › **Otras acciones del usuario** | Aviso de uso diario: número al azar de la instalación, versión, sistema y versión del catálogo | Analíticas |
| Información personal › **Dirección de correo electrónico** | Solo si el usuario lo escribe al enviar un informe, para responderle | Funciones de la app (comunicaciones con el desarrollador) |

Marcar en los tres: «Los datos se recogen» (no «se comparten»), «el tratamiento es
**opcional**» para el aviso de uso y los informes (se desactivan con un botón) y para el correo.

**Permisos sensibles / declaración:** no usa ninguno (ni ubicación, ni servicio en primer plano,
ni SMS, ni acceso a todos los archivos). Permisos: `INTERNET` y `ACCESS_NETWORK_STATE`.

**Tráfico HTTP en claro:** permitido porque los paneles de las antenas son equipos de la red local
con direcciones cualquiera y sin HTTPS válido (y la interfaz se sirve en 127.0.0.1). Todo lo que va
a internet usa HTTPS. Si Play pregunta, usar este texto.

## Versión (Probar y publicar)

1. **Firma de apps de Google Play:** al subir el primer AAB, elegir **«Usar una clave diferente» →
   «Exportar y subir una clave de un almacén de claves de Java»** y subir la de
   `~/.config/alinea/android-firma.jks` (alias `alinea`) con la herramienta PEPK que indica Play.
   Así el APK de la web y el de Google Play llevan la misma firma y se puede pasar de uno a otro sin
   desinstalar. (Si se deja que Google genere la clave, también funciona, pero el APK de la web y el
   de Play no se podrán actualizar entre sí.)
2. **Archivo:** `Alinea-<versión>.aab` del artefacto `alinea-android` de GitHub Actions
   (flujo «Móvil») o de `build/android/`.
3. **Nombre de la versión:** el número de `VERSION` (p. ej. `0.2.17`).
4. **Notas de la versión** (es-ES, 500):

```
Primera versión de Alinea para Android: busca tus antenas, mide la señal y pita más rápido cuanto mejor apuntas, todo desde el móvil. Incluye una antena de demostración para probarla.
```

5. **Prueba cerrada antes de producción:** si la cuenta es **personal y se creó después del
   13‑11‑2023**, Google exige una prueba cerrada con **12 testers durante 14 días seguidos** antes de
   pedir acceso a producción. Crear la pista «Prueba cerrada – Alpha», añadir los correos de los
   testers (lista de correo o Grupo de Google) y compartirles el enlace de unirse.
   Si la cuenta es de organización o anterior a esa fecha, se puede ir directamente a producción.
6. **Países:** todos (o, para empezar, España y Latinoamérica).
