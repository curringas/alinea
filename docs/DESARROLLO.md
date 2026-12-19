# Guía de desarrollo — Alinea

App para **alinear enlaces inalámbricos punto a punto guiándose por el sonido**, para
**cualquier marca de antena** y para **usuarios novatos**. Lee primero
**`docs/ESPECIFICACIONES.md`** (qué y por qué, fases) y **`docs/LECCIONES.md`** (errores ya
resueltos: no repetirlos).

## Estructura

- `nucleo/` — núcleo Go: `cmd/alinea` (servidor + interfaz; en Windows, ventana WebView2),
  `cmd/alinea-catalogo` (validar/firmar catálogo), `internal/` (`recetas` intérprete y transporte
  HTTP tolerante, `catalogo` embebido + actualización firmada, `descubrimiento`, `lectura`,
  `sistema` por plataforma, `servidor`, `informe` = informes limpios + proxy de captura en el
  puerto 8102), `web/` (páginas embebidas), `windows/` (icono y manifiesto).
  Pruebas: `./nucleo/probar.sh`.
- `mac/` — ventana Swift que lanza `alinea-nucleo`. Construir: `./mac/construir.sh` (genera también
  `alinea.exe` y el instalador de Windows `Alinea-Instalador.exe`, si está `makensis`:
  `brew install makensis`; script en `nucleo/windows/instalador.nsi`).
- `web-publica/` — web y `api/` PHP de informes y aviso de uso; publicar con `scripts/publicar-web.sh`.
  Resumen de uso (instalaciones activas, sistemas, versiones): `scripts/uso.sh`.
  SEO: al publicar, `scripts/preparar-web.py` escribe en el HTML la tabla de marcas y la versión y
  genera `llms.txt` y `sitemap.xml`; después se avisa a Bing con IndexNow. Web dada de alta en
  Google Search Console y Bing Webmaster Tools (2026-12-19): no borrar
  `web-publica/google2d6f2062d648b43a.html` (verificación de Google) ni el `.txt` de IndexNow.
- `docs/` — especificación, competencia, lecciones, `FIRMWARES.md` (recetas por marca),
  `CATALOGO.md` (formato de recetas, firmar y publicar), `disenos/` (diseños).

## Reglas de producto

- Textos para un **novato**: sin jerga, neutros de plataforma («ordenador», «móvil»); en pasos
  de sistema, **Windows primero y luego Mac**.
- Mostrar la situación detectada y **dejar elegir**; no adivinar en silencio.
- Nunca pedir al usuario algo que la interfaz no le deja hacer: poner el botón o automatizarlo.
- Marcas = **recetas** (datos) en el catálogo; nada debe requerir internet para escanear o medir.
- Marca no verificada con equipo real = «no verificada».
- Privacidad: nada de IPs, MACs ni contraseñas en informes, registros ni en el repo; en el código
  solo credenciales **de fábrica** (públicas). Coste cero: nada de servicios de pago.

## Trabajo

- Responder y escribir commits en **español**.
- Verificar antes de dar algo por hecho (compilar, probar, medir); si algo no se ha podido
  probar (p. ej. en Windows o dentro de la ventana de la app), decirlo.
- **Versiones:** el número está en `VERSION` (lo usan la app, el `Info.plist` y `version.json` de la
  web). Para publicar una versión nueva: subir `VERSION` y `./scripts/publicar-web.sh --descargas`;
  las apps instaladas avisan solas («Hay una versión nueva») cuando tienen internet y, desde la
  0.2.13, se actualizan con un clic («Actualizar ahora»). El script genera y firma
  `descargas/actualizacion.json` (huella SHA-256 de cada descarga) con la clave del catálogo: sin
  esa clave no se puede publicar una actualización.
- **Windows firmado (SignPath Foundation, [docs/FIRMA.md](FIRMA.md)):** subir `VERSION`, commit y
  push; `gh workflow run windows.yml`; aprobar las dos firmas en SignPath (el `.exe` y el
  instalador); y `./scripts/publicar-web.sh --descargas --windows-github`, que publica los archivos
  de Windows de esa compilación. Sin `--windows-github` se publican los compilados en el Mac (sin
  firma). En GitHub: secreto `SIGNPATH_API_TOKEN` y variables `SIGNPATH_ORGANIZATION_ID`,
  `SIGNPATH_PROJECT_SLUG` y `SIGNPATH_SIGNING_POLICY_SLUG`; configuraciones de artefacto `exe` e
  `instalador` en SignPath.
- Puerto de desarrollo **8101** (8102 para el proxy de captura); al matar procesos, solo esos.
- Nunca versionar secretos: `secretos/`, `*.key` y `scripts/publicar.local.sh` están en
  `.gitignore`.
