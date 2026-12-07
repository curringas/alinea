# Fase 1 — Núcleo distribuible en Go con catálogo de recetas

> Diseño · 2026-12-06 · Estado: aprobado (el autor delegó las decisiones técnicas) · implementado en `nucleo/`
> Contexto: `docs/ESPECIFICACIONES.md` (fase 1: R1, R2, R5; pregunta Q1) y `docs/LECCIONES.md`.

## 1. Intención

Sustituir el servidor del prototipo (`mac/servidor.py`) por un **núcleo en Go**: un ejecutable
único, sin Python ni nada instalado, que descubre las antenas, reconoce la marca, entra, sabe el
rol (estación/AP) y lee la señal, y sirve **la misma interfaz web** de hoy.

Dos ideas guían el diseño:

1. **Poder ir mejorando sin reescribir.** El núcleo queda separado de la interfaz y de lo que
   depende del sistema operativo, para que Windows (fase 4) y el móvil (fase 5) reutilicen todo.
2. **Las marcas son datos, no código.** Cada marca se describe con una **receta** (cómo se
   reconoce, cómo se entra, cómo se lee) dentro de un **catálogo**. El catálogo viaja dentro de la
   app y se actualiza solo cuando hay internet, así se pueden dar de alta modelos, credenciales de
   fábrica o corregir una marca **sin sacar versión nueva de la app**. La alineación suele hacerse
   **sin internet**: la app nunca depende de la red para funcionar.

Es un proyecto personal sin presupuesto: **coste cero** (sin cuenta de Apple Developer ni
certificado de Windows de pago, sin servidores).

## 2. Objetivos, no objetivos, anti‑objetivos

**Objetivos de la fase**
- Ejecutable Go para macOS (arm64 + x86_64) y Windows (x86_64), compilado desde el Mac.
- Paridad funcional con el prototipo en Mac: escaneo, reconocimiento, emparejado del enlace,
  rol, conexión con credenciales de fábrica/formulario/Llavero, medidor del móvil, situación de
  red, botón Reiniciar.
- Catálogo de recetas embebido, con actualización firmada cuando hay internet.
- Lectura cada **1 s** con la sesión reutilizada (R5).
- Pruebas automáticas de cada receta contra un simulador de su panel.
- Windows **provisional**: el mismo ejecutable arranca solo y abre el navegador; lo que dependa
  del sistema aparece como «no disponible».

**No objetivos (otras fases)**
- Valor objetivo / balance de enlace (R3), mejor posición (R6), errores accionables (R9): fase 2.
- Ventana propia en Windows, hotspot con botón (R8): fase 4.
- SNMP (LigoWave, Mimosa): queda previsto en el formato, se implementa en fase 3.
- Recetas cargadas por el usuario desde un archivo: más adelante.
- Cambios visuales en la interfaz.

**Anti‑objetivos (sería un fracaso aunque funcione)**
- Que la app necesite internet para escanear o medir.
- Que una actualización del catálogo pueda ejecutar código en el ordenador o mandar órdenes a
  equipos que no sean la antena que el usuario eligió.
- Romper el prototipo instalado (`/Applications/Alinea.app`, puerto 8100).
- Empeorar la experiencia del novato respecto al prototipo (más pasos, jerga, pantallas vacías).
- Cualquier gasto obligatorio.

## 3. Restricciones

- Puerto **8101**, nombre «Alinea», bundle `es.alinea.dev`, Llavero `Alinea`. Nunca instalar
  en `/Applications` ni tocar el proyecto del prototipo. Matar procesos solo del 8101.
- Nada de IPs ni datos de la red del autor en el repo. **Hay que corregir** `mi_ip()`, que hoy
  usa una IP de router fija para averiguar la IP local: usar la ruta por defecto (UDP
  `connect` a una IP pública, sin enviar datos) y, si no hay ruta, la primera interfaz privada.
- Solo credenciales **de fábrica** (públicas) en el código y en el catálogo.
- Go solo con la biblioteca estándar salvo necesidad justificada (menos dependencias = menos
  roturas y binario pequeño). Go no está instalado: `brew install go` (gratis; solo para
  desarrollar, el usuario final no lo necesita).
- Respetar `docs/LECCIONES.md` (leer señal solo en la estación, escaneo en paralelo, claves del
  `Info.plist` bien anidadas, primer clic, etc.).
- Textos para novatos, neutros de plataforma, Windows primero en pasos de sistema.

## 4. Enfoques considerados

### 4.1 Cómo se abre la app (decidido por el autor: A)

| | Enfoque | Ventajas | Inconvenientes |
|---|---|---|---|
| **A ✔** | Ventana Swift actual que lanza el ejecutable Go en vez de Python | Cambio mínimo; conserva nombre de la Wi‑Fi (CoreWLAN), botón ↻, primer clic arreglado | Windows necesita su propia ventana (fase 4) |
| B | Solo Go, que abre el navegador | Un único ejecutable en todos los sistemas | Se pierde el nombre de la Wi‑Fi y la ventana; el novato puede cerrar la pestaña |
| C | Go con ventana webview propia | Una sola app en los dos sistemas | Rehacer permisos y primer clic; dependencias de compilación (cgo) |

A se complementa con el modo «solo Go + navegador» de B como Windows provisional y para
desarrollar.

### 4.2 Cómo se describen las marcas (decisión técnica, aceptada por el autor)

| | Enfoque | Por qué sí / no |
|---|---|---|
| **Recetas declarativas, catálogo embebido + actualización firmada ✔** | Funciona sin internet; marcas nuevas sin sacar versión; seguro porque no ejecuta código |
| Base de datos en un servidor consultada en vivo | Falla justo en el campo; mantener un servidor cuesta | 
| Todo programado en Go | Cada cambio de marca = versión nueva, firmar, que la gente actualice |
| Scripts descargables (JS/Lua) | Más potente, pero un catálogo manipulado ejecutaría código; demasiado riesgo |

Lo que una receta no pueda expresar (SNMP, logins con cifrado propio) se programa en Go como
**motor nativo** y la receta lo referencia por nombre. Eso sí requiere versión nueva, y será raro.

### 4.3 Tecnología del núcleo (Q1, decidido por el autor: Go)

Go frente a Python empaquetado (binarios grandes, problemas con antivirus y firma, sin separar
núcleo) y Tauri (más curva, rehacer la ventana).

## 5. Arquitectura

```
┌─────────────── Alinea.app (Mac) ───────────────┐
│ main.swift: ventana WKWebView, permisos, ↻, SSID   │
│      │ lanza y vigila                              │
│      ▼                                             │
│ alinea-nucleo (Go) ── HTTP :8101 ──► interfaz web  │◄── móvil (QR, misma red / hotspot)
│   ├─ servidor   (API + páginas embebidas)          │
│   ├─ descubrimiento (escaneo TCP + huella HTTP)    │
│   ├─ recetas    (intérprete del formato)           │
│   ├─ catalogo   (embebido, actualización, firma)   │
│   ├─ lectura    (sesión activa, bucle 1 s)         │
│   └─ sistema    (interfaz; darwin / windows)       │
└────────────────────────────────────────────────────┘
```

Estructura propuesta del repositorio:

```
nucleo/                      módulo Go (go.mod: alinea)
  cmd/alinea/                main: flags --puerto, --navegador, --ssid-archivo
  cmd/alinea-catalogo/       herramienta: validar, firmar y generar claves del catálogo
  internal/servidor/         rutas HTTP, plantillas, estáticos (go:embed)
  internal/descubrimiento/   red local, escaneo, huella, agrupado en enlaces
  internal/recetas/          tipos del formato + intérprete + motores nativos
  internal/catalogo/         carga embebida, descarga, verificación ed25519, caché
  internal/lectura/          antena activa, sesión, bucle, re-login anti-bloqueo
  internal/sistema/          interfaz Sistema; sistema_darwin.go, sistema_windows.go
  web/                       HTML/CSS/JS sacados de servidor.py
(el catálogo vive en nucleo/internal/catalogo/catalogo.json, un solo archivo, y sus
 simuladores en internal/catalogo/recetas_test.go: decisión del constructor, más simple)
mac/                         ventana Swift, Info.plist, icono, construir.sh
```

`mac/servidor.py` se mantiene hasta que la versión Go se haya probado en el campo con la Todaair;
después se borra en un commit propio.

### 5.1 API local

Se mantienen **las mismas rutas y respuestas JSON** que el prototipo para que las páginas sigan
funcionando sin cambios: `GET /`, `/medir`, `/movil` (`/meter`), `/signal`, `/ssid`, `/scan`,
`/analyze`, `/catalog`, `/validate?ip=`, `/netstatus`, `/icono.svg`; `POST /connect`,
`/open-sharing`, `/restart`.

Nuevas:
- `GET /version` → versión del núcleo, versión y fecha del catálogo en uso, origen
  (`embebido` | `descargado`).
- `POST /catalogo/actualizar` → fuerza la comprobación (botón en la interfaz, opcional).

`/signal` sigue devolviendo `{"dbm": n|null}`; la lectura la hace el bucle en segundo plano y la
ruta devuelve el último valor (más su antigüedad en `edad_ms`), en vez de leer la antena en cada
petición.

### 5.2 Formato de receta

JSON (biblioteca estándar, firmable byte a byte). Un archivo por marca en `catalogo/`; la
herramienta los une en `catalogo.json`. Esquema versionado (`formato: 1`): el núcleo **ignora**
recetas de un formato mayor que el que entiende, y lo indica.

Ejemplo (Todaair/Gargoyle, como hoy):

```json
{
  "id": "gargoyle",
  "nombre": "Todaair / Gargoyle",
  "verificada": true,
  "modelos": "CPE Gargoyle 5 GHz (enlaces WISP punto a punto)",
  "fabrica": { "usuario": "", "clave": "password", "solo_clave": true, "ips": ["192.168.1.1"] },
  "huella": [ { "cabecera": "Server", "contiene": "gargoyle" } ],
  "entrar": [
    { "pasos": [
      { "peticion": { "metodo": "POST", "esquemas": ["http"], "ruta": "/utility/get_password_cookie.sh",
                      "formulario": { "password": "${clave}" } },
        "extraer": { "hash": { "cuerpo_regex": "hash=([A-Fa-f0-9]+)" } },
        "exigir": "hash" }
    ] }
  ],
  "rol": {
    "peticion": { "metodo": "POST", "ruta": "/utility/run_commands.sh",
                  "cookie": "hash=${hash}",
                  "formulario": { "commands": "uci get wireless.@wifi-iface[0].mode", "hash": "${hash}" } },
    "valores": { "sta": "estacion", "ap": "ap" }
  },
  "leer": {
    "solo_en": "estacion",
    "peticion": { "metodo": "POST", "ruta": "/utility/run_commands.sh",
                  "cookie": "hash=${hash}",
                  "formulario": { "commands": "sh /usr/lib/gargoyle/update_strength.sh", "hash": "${hash}" } },
    "valor": { "cuerpo_regex": "(-?\\d+)" },
    "rango": [-95, -25],
    "positivo_es": "sesion_caducada"
  },
  "intervalo_min_ms": 1000
}
```

Piezas del formato (mínimas para cubrir las marcas actuales; el constructor puede ajustar
nombres):
- `huella`: lista de reglas (cabecera contiene / cuerpo contiene / título), con `prioridad` entre
  recetas para resolver solapes (hoy el orden del `if` en `fingerprint`).
- `entrar`: lista de **alternativas** (se prueban en orden: airOS clásico y `/api/auth`, rutas de
  MikroTik, http/https); cada alternativa es una secuencia de pasos. Un paso: `peticion`
  (método, esquemas, ruta, formulario, cuerpo JSON, cabeceras, autenticación básica), `extraer`
  variables (de cabecera, cookie, regex del cuerpo, ruta JSON), `exigir` (variable presente,
  cuerpo contiene, código HTTP), y errores reconocidos (`401/403` → «usuario o contraseña
  incorrectos»).
- Variables `${...}`: `usuario`, `clave`, `ip` y lo extraído. La cookie de sesión se guarda sola
  (tarro de cookies por sesión).
- `rol` (opcional) y `leer`: petición + extracción del valor (regex, ruta JSON con alternativas
  como `wireless.signal` → `wireless.sta[0].signal`), `escala` (p. ej. ÷10), `rango` válido,
  `solo_en`.
- `motor`: `"recetas"` (por defecto) o el nombre de un motor nativo Go (`"snmp"` en fase 3).
  Las marcas sin lectura (Pharos, EnGenius, LigoWave, Tenda, Mimosa) llevan `"leer": null` →
  la app dice «se reconoce pero aún no se puede leer» y abre su panel (como `NotReady` hoy).

**Límites de seguridad que impone el intérprete** (no dependen de la receta):
- Solo habla con la **IP de la antena** que se está tratando; nunca con otro host ni redirecciones
  fuera de ella.
- Tiempos máximos por petición y tamaño máximo de respuesta leída.
- Nada se ejecuta en el ordenador: el intérprete solo hace peticiones HTTP y extrae texto.

### 5.3 Catálogo: embebido, actualización y firma

- **Embebido:** `catalogo.json` + `catalogo.json.sig` dentro del ejecutable (`go:embed`). Siempre
  disponible.
- **Actualización:** al arrancar (en segundo plano, sin retrasar nada) y como mucho una vez al
  día, si hay internet: descargar `catalogo.json` y su `.sig` de una URL configurable; verificar
  la firma **ed25519** con la clave pública embebida; comprobar `formato` compatible y `version`
  mayor que la que se usa; guardar en la carpeta de datos del usuario
  (`os.UserConfigDir()/Alinea/`). Cualquier fallo (sin red, firma mala, JSON roto) se
  registra y se sigue con lo que hay.
- **Cuál se usa:** el de mayor `version` entre el embebido y el descargado válido.
- **Interfaz:** muestra discretamente «Catálogo de marcas: 3 mar 2027» (y si es el embebido).
- **Firmar (gratis):** `alinea-catalogo claves` genera el par; la clave privada va a
  `~/.config/alinea/catalogo-privada.key` (permisos 0600, nunca en el repo; otra ruta con
  `ALINEA_CATALOGO_CLAVE_ARCHIVO`); `alinea-catalogo firmar`
  valida el esquema, ejecuta las pruebas de las recetas y firma. La clave pública se compila en
  el núcleo.
- **Dónde se publica:** por decidir más adelante (gratis: repositorio público o página
  estática). En esta fase la URL es una constante configurable; si está vacía, no se intenta
  descargar.

### 5.4 Lectura

- Una antena activa (como hoy). Tras `connect`, un bucle lee cada `max(1 s, intervalo_min_ms)` y
  guarda el último valor; se detiene al cambiar de antena o si nadie pide `/signal` en 30 s.
- Sesión reutilizada; si una lectura falla, re-login **como mucho una vez cada 15 s** (evita
  bloqueos de cuenta, como el prototipo).
- Solo se lee la señal donde la receta lo permite (`solo_en: estacion`). Si el rol es AP, se
  avisa como hoy (`{"ap": true}`) y solo se lee con `force`.
- Valores fuera de `rango` se descartan.

### 5.5 Lo que depende del sistema

Interfaz `Sistema` en el núcleo:

| Función | Mac (esta fase) | Windows (esta fase) |
|---|---|---|
| IP local y red a escanear | común (Go estándar) | común |
| Tipo de conexión (cable/Wi‑Fi) | `networksetup` como hoy | «no disponible» |
| Hotspot activo (Compartir Internet) | `ifconfig`: `bridge100` 192.168.2.x con miembro `apN` | «no disponible» |
| Nombre de la Wi‑Fi | archivo que escribe la ventana Swift (`--ssid-archivo`) | «no disponible» |
| Guardar/leer credenciales | Llavero, servicio `Alinea` (`security`) | no se guardan (se piden cada vez) |
| Abrir ajustes de compartir | `open x-apple.systempreferences:…` | «no disponible» |
| Abrir navegador (modo solo) | `open` | `rundll32 url.dll,FileProtocolHandler` |

La interfaz web ya debe tolerar «no disponible» sin romperse (ocultar la parte o explicar).

### 5.6 Interfaz web

Las páginas (`pagina_asistente`, `pagina_medir`, `PAGINA_MOVIL`, CSS, JS) salen de las cadenas de
Python a archivos en `nucleo/web/`, embebidos. Donde el servidor inyecta datos se usa
`html/template`. Sin cambios visuales ni de textos, salvo la línea del catálogo y los «no
disponible» de Windows.

### 5.7 Ventana Mac y firma gratuita

- `main.swift`: lanzar `Contents/MacOS/alinea-nucleo --puerto 8101 --ssid-archivo …` en lugar de
  Python (desaparece `findPython`). Lo demás igual.
- `construir.sh`: compila el núcleo para arm64 y x86_64, une con `lipo`, copia al bundle, compila
  Swift y firma. Además genera `build/windows/alinea.exe`.
- **Firma sin pagar:** certificado autofirmado de firma de código «Alinea» en el Llavero
  (creado una vez con un script `mac/crear-certificado.sh`). `construir.sh` lo usa si existe y si
  no, firma ad‑hoc como hoy. **Hay que comprobar** si con identidad estable el permiso de Red
  local se mantiene entre reconstrucciones; si no, documentarlo en `LECCIONES.md`.

### 5.8 Pruebas

- **Por receta:** un simulador (`httptest`) responde con respuestas grabadas en
  `catalogo/pruebas/<marca>/` y la prueba recorre huella → entrar → rol → leer. Para Todaair, las
  respuestas se graban de la antena real **quitando cualquier IP o dato de la red**; para las demás
  se escriben desde `FIRMWARES.md` y quedan como «no verificada».
- **Intérprete:** pruebas de cada pieza del formato (alternativas, extracción, escala, rango,
  límites de seguridad: rechazo de otros hosts y redirecciones externas).
- **Catálogo:** firma válida/ inválida, formato mayor, versión menor, sin red.
- **Descubrimiento:** agrupado en enlaces con datos simulados (par, solitario, punto‑multipunto).
- **Script `nucleo/probar.sh`:** `go vet`, `go test ./...`, compilación para darwin y windows.
  Opcional: integración continua gratuita con lo mismo.

## 6. Cambios en `ESPECIFICACIONES.md`

- Q1: decidida (Go). Q2: decidida (no pagar; firma propia gratuita).
- R2 pasa a: «sin coste; los avisos del sistema de la primera vez se explican paso a paso
  (Windows primero, luego Mac); el permiso de Red local no se vuelve a pedir al actualizar (si
  es posible sin pagar). La firma oficial se podrá añadir sin cambiar nada más».
- O2 pasa a: «Instalar = descargar y abrir, sin Python ni herramientas; los avisos de la primera
  vez explicados con capturas».
- Nuevo requisito (P0): **catálogo de marcas actualizable** sin nueva versión, que funciona sin
  internet y solo acepta catálogos firmados.

## 7. Criterios de aceptación de la fase 1

- [ ] `./mac/construir.sh` produce `build/Alinea.app` sin Python dentro y `build/windows/alinea.exe`.
- [ ] En el Mac, con la app nueva: escanea, reconoce la Todaair, empareja el enlace, detecta la
      estación, conecta con la clave de fábrica y el medidor del móvil pita como el prototipo
      (prueba manual del autor en un enlace real).
- [ ] Lectura cada ≤1 s con sesión reutilizada; latencia antena → móvil medida y anotada.
- [ ] `nucleo/probar.sh` pasa; cada receta tiene su prueba con simulador.
- [ ] Un catálogo con versión mayor, firmado, servido desde una URL local, se descarga y se usa;
      uno mal firmado se rechaza; sin red todo funciona con el embebido.
- [ ] `alinea.exe --navegador` en un Windows abre la interfaz, escanea y lee una antena (o, si no
      hay Windows a mano, se dice que no se ha probado).
- [ ] Ninguna IP ni dato de la red del autor en el repo (`mi_ip` corregida).
- [ ] `ESPECIFICACIONES.md` actualizado (sección 6) y `LECCIONES.md` con lo aprendido.

## 8. Decisiones que quedan al constructor

- Nombres exactos de campos del formato y de paquetes, siempre que cubran lo descrito en 5.2.
- Cómo se registran los errores internos (archivo de registro en la carpeta de datos, por ejemplo).
- Detalles del bucle de lectura (canal, mutex) y de los tiempos máximos.
- Orden de trabajo, mientras el prototipo instalado siga intacto.
