# Alinea — Especificación de producto

> Versión 0.1 · 2026-12-05 · Estado: borrador para validar
> Punto de partida: prototipo macOS funcional (carpeta `mac/`), probado en un enlace real Todaair.

## 1. Problema

Quien monta un **enlace inalámbrico punto a punto** (llevar internet de una casa a otra, a una
nave, a una casa de campo) tiene que **orientar dos antenas** hasta que la señal sea buena.
La antena está en un mástil, lejos del ordenador, y la señal solo se ve en el panel web de la
antena. Los grandes fabricantes (Ubiquiti, MikroTik, Cambium) tienen su propia app con pitidos,
pero **solo para su marca**; las antenas **baratas** (Todaair, TP‑Link Pharos, genéricas con
OpenWrt/Gargoyle), que son las que compra un particular, **no tienen ninguna herramienta**.
Resultado: subir y bajar del mástil mirando un panel web, o quedarse con un enlace mal alineado
que pierde velocidad y se corta.

## 2. Usuarios

| Persona | Quién es | Qué necesita |
|---|---|---|
| **Particular novato** (principal) | Ha comprado dos antenas para llevar internet a otra casa. No sabe de redes. | Que la app encuentre las antenas sola y le diga, con sonido, cuándo está bien. Cero configuración técnica. |
| **Manitas / técnico ocasional** | Instala enlaces a familiares o pequeños clientes, de varias marcas. | Una sola herramienta para todas las marcas, rápida en el campo. |
| **Instalador profesional** (secundario) | Monta muchos enlaces. Ya usa la app de su fabricante. | Solo le interesa si mejora a la del fabricante (multi‑marca, valor objetivo, informe). |

## 3. Competencia (resumen; detalle en `COMPETENCIA.md`)

- Apps de fabricante **monomarca**: UISP Mobile (Ubiquiti, con pitidos), Aim Tool for MikroTik
  (terceros, SNMP), Cambium Installer, Rajant BC|Aim, RACOM RAyTools.
- **Ninguna multi‑marca** encontrada; **nada** para Todaair / TP‑Link Pharos / genéricas.
- Hay **patentes** sobre alinear con guía sonora (p. ej. US9780892, US10367592): revisar antes
  de comercializar.

**Propuesta de valor:** una app para **cualquier marca**, pensada para **novatos**, que se usa
**con el móvil y auriculares en el mástil**.

## 4. Estado actual (prototipo macOS)

Hecho y probado:
- Escaneo de la red, reconocimiento de la marca por su panel web, **emparejado del enlace** y
  diagrama de las dos antenas; detección de qué extremo mide (estación) y aviso si se elige el AP.
- Credenciales de fábrica automáticas; si no valen, formulario; guardado en el Llavero.
- Medidor en el móvil por QR: pitidos (más rápido = mejor), voz, «mejor valor», aviso de
  desconexión; adaptado a móvil y ordenador.
- **Situación de red** del ordenador (cable/Wi‑Fi, si comparte Wi‑Fi propia) y **elección** de
  cómo conectar el móvil: misma red o Wi‑Fi que crea el ordenador (modo campo sin Wi‑Fi).
- Botón Reiniciar, apertura de ajustes de compartir, copiar/abrir dirección.

Lecciones del prototipo (no repetir errores): ver `docs/LECCIONES.md`.

## 5. Debilidades frente a las apps de fabricante (lo que esta especificación ataca)

1. **Necesita ordenador** (las de fabricante van solo con el móvil).
2. **No es distribuible**: depende de Python instalado, sin firma/notarización de Apple, cada
   actualización resetea el permiso de Red local, solo macOS, solo español.
3. **Móvil = página web**: la pantalla se apaga (Wake Lock exige https), el sonido se para en
   segundo plano.
4. **Mide poco**: un solo número de un extremo, cada 2 s, sin **valor objetivo** según distancia.
5. **Solo verificada con Todaair**; el resto de marcas implementado por documentación.
6. **No ayuda a apuntar** (rumbo/inclinación) ni guía el barrido; no recuerda la mejor posición.
7. Página del móvil por http sin control de acceso.

## 6. Objetivos

| # | Objetivo | Cómo se mide |
|---|---|---|
| O1 | Un novato **alinea su enlace sin ayuda**. | En pruebas con 5 personas sin conocimientos: ≥4 de 5 completan desde «abrir la app» hasta «señal dentro del objetivo» sin ayuda, en ≤20 min. |
| O2 | **Instalar = descargar y abrir.** | Mac y Windows limpios (sin Python ni herramientas): 0 pasos técnicos; los avisos del sistema de la primera vez (app sin firma oficial, permisos) explicados con capturas, Windows primero y luego Mac. |
| O3 | **Multi‑marca real.** | Lectura de señal **verificada con equipo real** en ≥4 familias: Todaair/Gargoyle, Ubiquiti airOS, MikroTik RouterOS, TP‑Link Pharos. |
| O4 | El usuario **sabe cuándo ha terminado**. | La app muestra un **valor objetivo** y el margen restante; error de la estimación ≤6 dB en los enlaces de prueba. |
| O5 | Alinear **por oído** de verdad. | Latencia de la lectura al sonido ≤1 s; el sonido sigue con la pantalla bloqueada (app móvil, fase 5). |

## 7. Fuera de alcance (por ahora)

- **Configurar las antenas** (canal, modo, firmware): lo hacen las apps de fabricante; riesgo de dejar sin servicio al usuario.
- **Planificación de enlaces / mapas de cobertura** tipo UISP Design Center: otro producto.
- **Enlaces punto‑multipunto con gestión de muchos clientes**: solo se permite elegir el par a medir.
- **Equipos de microondas con licencia** (bandas de operador): otro mercado.
- **Medición del espectro / analizador**: requiere hardware específico.

## 8. Historias de usuario

**Particular novato**
1. Como novato, quiero **instalar la app sin instalar nada más**, para no atascarme antes de empezar.
2. Como novato, quiero que la app **encuentre mis dos antenas** y me diga cuál mide, para no tener que saber IPs.
3. Como novato, quiero **oír** si la señal mejora o empeora mientras muevo la antena, para alinear con las manos ocupadas y en lo alto del mástil.
4. Como novato, quiero saber **qué valor debería conseguir** y cuánto me falta, para saber cuándo parar de ajustar.
5. Como novato, quiero que la app **recuerde la mejor posición** y me avise si me paso, para volver a ella.
6. Como novato **sin Wi‑Fi en el campo**, quiero que el ordenador cree una red para el móvil con un botón, para no pelearme con los ajustes del sistema.
7. Como novato, quiero mensajes claros cuando algo falla (cable, permiso, contraseña, antena equivocada) con **qué hacer**, no con jerga.

**Manitas / técnico**
8. Como técnico, quiero usar **la misma app con cualquier marca**, para no llevar cinco apps.
9. Como técnico, quiero ver la **señal de los dos extremos** y cada polarización, para afinar la inclinación.
10. Como técnico, quiero un **informe** final (señal, ruido, capacidad, fecha) para entregarlo al cliente.

**Casos límite**
11. Si el enlace está **caído** (antenas sin verse), la app me guía para medir desde el extremo accesible.
12. Si hay **varios enlaces** (punto‑multipunto), puedo elegir qué par medir.
13. Si la marca se reconoce pero **no se puede leer**, me lo dice y me abre su panel web.

## 9. Requisitos y criterios de aceptación

### P0 — Imprescindibles (sin esto no se publica)

**R1. App autocontenida, sin dependencias** (historia 1)
- [ ] Mac: la app no requiere Python ni herramientas de desarrollo instaladas.
- [ ] Windows: un instalador o ejecutable único; no requiere runtimes adicionales.
- [ ] Probado en máquinas limpias (Mac y Windows recién instalados).
- Nota técnica: ver pregunta abierta Q1 (núcleo multiplataforma).

**R2. Firma y permisos estables, sin coste** (historia 1)
- Proyecto personal: **sin pagar** cuenta de Apple Developer ni certificado de Windows (Q2).
- [x] Mac firmada con un **certificado propio gratuito** (desde la 0.2.16) (`mac/crear-certificado.sh`); el aviso de la primera vez («desarrollador no identificado» → Ajustes › Privacidad y seguridad › «Abrir igualmente») se explica paso a paso.
- [ ] Actualizar la app **no** vuelve a pedir el permiso de Red local (si es posible con la firma propia; comprobar).
- [x] Windows sin firmar: el aviso de SmartScreen («Más información › Ejecutar de todas formas») se explica paso a paso.
- La firma oficial se podrá añadir más adelante sin cambiar nada más.

**R3. Valor objetivo** (historia 4)
- Dado que el usuario indica la distancia entre antenas (o dos puntos en un mapa) y la app conoce/pregunta el modelo,
- cuando mide,
- entonces muestra «objetivo ≈ −XX dBm · te faltan N dB» usando un balance de enlace (potencia TX + ganancias − pérdidas de espacio libre − margen), y el tono cambia al **entrar en el objetivo**.
- [ ] Tabla de modelos con potencia y ganancia típicas (al menos los del catálogo actual).
- [ ] Si no se conoce el modelo, se pide la ganancia de la antena (dBi) o se usa un valor por defecto prudente y se indica.

**R4. Marcas verificadas con equipo real** (historia 8)
- [ ] Ubiquiti airOS ✅ (2026-12-16, Windows) y MikroTik RouterOS verificados con antenas reales (además de Todaair).
- [ ] Cada adaptador de marca tiene **pruebas automáticas** contra un simulador del panel web/API (respuestas grabadas), para detectar roturas por cambios de firmware.
- [ ] La tabla «estado por marca» de la app y de la documentación refleja si está verificada o no. (Web, README y `llms.txt` sí, generados del catálogo; la app todavía no lo muestra.)

**R5. Lectura rápida** (historia 3)
- [ ] Intervalo de lectura ≤1 s cuando la marca lo permite; sesión reutilizada (sin login en cada lectura).
- [ ] Latencia de punta a punta (antena → sonido en el móvil) ≤1,5 s medida.

**R12. Catálogo de marcas actualizable** (historias 8 y 13)
- Las marcas se describen como **recetas** (datos: cómo reconocer el panel, entrar, saber el rol y leer la señal) en un catálogo que **viaja dentro de la app**.
- [x] Funciona **sin internet** con el catálogo incluido o el último descargado.
- [x] Con internet, la app descarga un catálogo nuevo y **solo lo acepta si está firmado** (ed25519, clave privada fuera del repo); uno manipulado se rechaza.
- [x] Dar de alta modelos, credenciales de fábrica o corregir una marca **no requiere sacar versión** de la app.
- [x] Las recetas no pueden ejecutar código ni hablar con otro equipo que no sea la antena elegida.
- Detalle: `docs/disenos/2026-12-06-fase1-nucleo-go-design.md` y `docs/CATALOGO.md`.

**R13. Informes y colaboración (beta)** — diseño en `docs/disenos/2026-12-06-informes-y-colaboracion-design.md` · funcionamiento y publicación en `docs/OPERACION.md`
- [x] «Enviar informe» desde la app en errores y en el pie: registro de las últimas peticiones a la antena, **limpio** (contraseñas y sus MD5/Base64/SHA, cookies, tokens, IPs y MAC → marcadores), vista previa antes de enviar.
- [x] «Ayúdanos a añadir tu antena»: proxy local que graba el panel mientras el usuario entra; la contraseña tecleada solo sirve para reconocerla (`<CLAVE en claro>`, `<MD5(CLAVE)>`…). Probado con la Todaair real.
- [x] **Informes automáticos** (activados con aviso visible y botón para desactivarlos; la elección se guarda en la carpeta de datos): al no encontrar antenas, al no reconocer la marca de una IP puesta a mano y al conectar (bien o mal). Un informe por motivo y marca, como mucho 3 por sesión (el receptor admite 5 al día por red). Llegan al correo como «Informe automático · <motivo>».
- [x] **Aviso de uso anónimo** (mismo interruptor): como mucho uno al día con un identificador al azar de la instalación, versión, sistema y versión del catálogo; el servidor no guarda la IP (`api/uso.php` → `private/uso/AAAA-MM.jsonl`). Resumen: `scripts/uso.sh`.
- [x] **Informe mensual de uso por correo** (2026-12-19): el día 1, equipos distintos que usan la app (instalaciones) y que la descargan (por IP con huella cifrada que se borra al enviar), descargas sin rastreadores ni analizadores de enlaces, actualizaciones con un clic e informes recibidos. Tareas del servidor en `servidor/` (ver `docs/OPERACION.md` §8).
- [x] **Actualizar con un clic** (0.2.13): `descargas/actualizacion.json` firmado (ed25519, clave del catálogo) con la huella de cada descarga. Mac: descomprime, cierra, manda la anterior a la Papelera, pone la nueva y la abre (probado). Windows: instalador con `/S` (pide permiso una vez), que cierra, sustituye y vuelve a abrir la app (sin probar en Windows real).
- [x] **Desinstalar en Windows** (0.2.14): desde Configuración › Aplicaciones o `Desinstalar Alinea.exe`; pregunta si borrar los datos (contraseñas del Administrador de credenciales `Alinea/…` y `%AppData%\Alinea`) con `Alinea.exe --borrar-datos`. Sin ventanas (`/S`) los conserva.
- [ ] **Firma de código de Windows (SignPath Foundation):** solicitada el 2026-12-19 y **rechazada el 2026-12-20** por poca visibilidad pública (no por el producto). Decisión: seguir sin firmar (coste cero) y volver a pedirlo cuando haya señales externas: estrellas, forks o colaboradores en GitHub, artículos o menciones en foros y vídeos, y actividad sostenida. Todo lo técnico sigue preparado (compilación en GitHub, privacidad en el instalador, políticas en la web y `docs/FIRMA.md`; `windows.yml` firma en cuanto existan el token y las variables `SIGNPATH_*`). Alternativa de pago descartada por ahora: Certum Open Source (~69 €).
- [x] Formulario en la web con capturas; todo llega a `alinea@palabrea.com`. Sin guardar IPs; token con hora, trampa, pregunta, filtro de publicidad y límites.

### P1 — Importantes, poco después

**R6. Mejor posición y guía de barrido** (historia 5): registrar el máximo con su hora; aviso sonoro distinto al pasarse del máximo; guía «gira despacio a la izquierda… ahora a la derecha… ahora inclina». *Hecho en parte (publicado en 0.2.17):* «ding‑ding» al superar el mejor, dos tonos al caer 3 dB por debajo y aviso de «aprieta el soporte» tras 20 s estable en el mejor; el móvil anuncia en voz alta lo que pasa en el ordenador (pausa, borrar el mejor, deja de medir, conexión perdida o recuperada). Falta la hora del máximo y la guía de barrido.
**R7. Señal de los dos extremos y por cadena** (historia 9) cuando la marca lo expone (airOS, RouterOS, Gargoyle por SSH/UCI si procede).
**R8. Activar la Wi‑Fi del ordenador con un botón** (historia 6): en Windows (`netsh`/API de Mobile Hotspot) y, si macOS lo permite, en Mac; si no, guía paso a paso con comprobación automática (ya existe la comprobación).
**R9. Mensajes de error accionables** (historia 7): catálogo de errores conocidos (cable sin enlace, Compartir Internet al revés, permiso de Red local denegado, contraseña incorrecta, AP en vez de estación) con detección y solución en pantalla.
**R10. Página del móvil segura**: token aleatorio en la URL del QR; opcionalmente https local para permitir Wake Lock.
**R11. Idiomas**: español e inglés. *Hecho en 0.2.19 (2026-12-22):* toda la app (pantallas, voz, Mac, instalador de Windows, apps del móvil), la web (`/en/`) y las fichas de las tiendas; cómo funciona y glosario en [`TRADUCCION.md`](TRADUCCION.md).

### P2 — Futuro (diseñar sin cerrarles la puerta)

- **App móvil nativa** (Android primero) que hable directamente con la antena, sin ordenador; sonido con pantalla bloqueada. **Viabilidad estudiada (2026-12-19): viable** reutilizando el núcleo Go (`gomobile`) y la interfaz web en una WebView; el móvil debe llegar a las antenas por Wi‑Fi o adaptador USB‑Ethernet; Google Play pide 12 testers durante 14 días; iOS con la cuenta de Apple Developer de un colaborador y un permiso adicional de la GPL para tiendas. Detalle y plan: `docs/disenos/2026-12-19-app-movil-viabilidad.md`.
  **Hecha (2026-12-20, beta):** Android (Kotlin) e iPhone (Swift) con el núcleo Go por `gomobile` en una WebView, compilados en GitHub Actions; APK en la web y fichas de las tiendas preparadas. Sin sonido con la pantalla bloqueada: la pantalla se queda encendida mientras se alinea. Falta probar en móviles reales y publicar en las tiendas. Ver `docs/MOVIL.md`.
- **Ayuda a apuntar**: rumbo e inclinación con GPS + brújula del móvil hacia el otro extremo.
- **Informe PDF** de instalación (historia 10).
- **Más marcas**: Cambium ePMP, Mimosa, LigoWave, EnGenius, TP‑Link Pharos verificada.
- **Punto‑multipunto**: medir varios clientes.

Implicación de arquitectura: separar desde ya **núcleo** (descubrimiento, adaptadores de marca,
lectura, balance de enlace) de **interfaz** (web/escritorio/móvil), con una API local estable.

## 10. Métricas de éxito

**Adelantadas** (en pruebas, días):
- % de personas que completan la alineación sin ayuda (objetivo ≥80 %, ideal 100 %).
- Tiempo de «abrir la app» a «señal en objetivo» (objetivo ≤20 min, ideal ≤10).
- Nº de bloqueos por error sin solución en pantalla (objetivo 0 en el flujo principal).

**Retrasadas** (tras publicar, meses):
- Instalaciones y usuarios que repiten (segundo enlace).
- Marcas detectadas en uso real (telemetría **solo con consentimiento**, sin IPs ni datos personales).
- Valoraciones / incidencias abiertas por tipo.

## 11. Preguntas abiertas

| # | Pregunta | Quién | ¿Bloquea? |
|---|---|---|---|
| Q1 | ~~Tecnología del núcleo multiplataforma~~ **Decidido (2026-12-06): Go**, ejecutable único que sirve la interfaz web; en Mac lo lanza la ventana Swift. | Ingeniería | Resuelta |
| Q2 | ~~¿Cuenta de Apple Developer y certificado de Windows?~~ **Decidido: no pagar.** Firma propia gratuita en Mac; avisos de la primera vez explicados (ver R2). | Autor | Resuelta |
| Q3 | **Modelo de negocio**: gratis, pago único, versión gratuita + pro (informe, multi‑enlace)… Con la GPL, lo de pago tendría que ser un servicio del servidor (informe PDF, historial, soporte), no una parte del programa; la web dice hoy «sin ánimo de lucro». Decidir con los datos del aviso de uso (2026-12-19). | Autor | No |
| Q4 | **Patentes** de alineación por audio (US9780892, US10367592): revisar alcance y vigencia antes de vender. | Legal | Sí para vender |
| Q5 | ¿Acceso a antenas reales de Ubiquiti y MikroTik para verificar (compra, préstamo)? | Autor | Sí para R4 |
| Q6 | ¿Distribución? Web propia, Mac App Store (sandbox complica el escaneo de red), Microsoft Store. | Autor + Ingeniería | No |
| Q7 | Fórmula y márgenes del **valor objetivo** por banda (5 GHz) y tipo de antena; validar con los enlaces reales. | Ingeniería | No |

## 12. Fases

| Fase | Contenido | Sale cuando |
|---|---|---|
| **0. Proyecto** | Repo, estructura, build reproducible, documentación. | Hecho en este commit. |
| **1. Núcleo distribuible** | Decidir Q1; núcleo sin dependencias; misma interfaz web; pruebas de adaptadores con simuladores. Catálogo de recetas firmado (R12). **En curso:** núcleo Go hecho y probado con la Todaair real. | R1, R2 (Mac), R5, R12. |
| **2. Saber cuándo parar** | Valor objetivo (R3), mejor posición y barrido (R6), errores accionables (R9). | Prueba con 5 novatos (O1, O4). |
| **3. Multi‑marca real** | Verificar Ubiquiti y MikroTik con equipo real (R4), ambos extremos (R7). | O3. |
| **4. Windows** | ~~Ventana propia~~ **hecha** (WebView2 en el mismo `alinea.exe`, con icono; si falta WebView2, Edge en modo aplicación y luego el navegador). Contraseñas guardadas en el Administrador de credenciales (hecho, 0.2.1). **0.2.5:** cable/Wi‑Fi, nombre de la Wi‑Fi y Zona con cobertura detectadas, con **botón para activarla** y QR para conectar el móvil a ella (R8). **Probado en un PC real (0.2.4):** instalador (un único permiso, menú Inicio, cortafuegos), ventana propia y conexión del móvil. Pendiente: instalador, hotspot con botón (R8) y situación de red. Sin firma de pago (avisos explicados). | O2 en Windows. |
| **5. Móvil nativo** | App Android/iOS directa a la antena. | Según resultados de fases 1–4. |

El prototipo anterior (`/Applications/Alinea.app`, puerto 8100) **se mantiene
operativo** durante todas las fases; el desarrollo usa «Alinea» (puerto 8101, `build/`).
