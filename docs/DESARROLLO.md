# Guía de desarrollo — Alinea

App para **alinear enlaces inalámbricos punto a punto guiándose por el sonido**, para
**cualquier marca de antena** y para **usuarios novatos**. Lee primero
**`docs/ESPECIFICACIONES.md`** (qué y por qué, fases) y **`docs/LECCIONES.md`** (errores ya
resueltos: no repetirlos). Cómo funciona por fuera (informes, aviso de uso, actualizaciones),
cómo se publica, versiones y certificados: **`docs/OPERACION.md`**.

## Estructura

- `nucleo/` — núcleo Go: `cmd/alinea` (servidor + interfaz; en Windows, ventana WebView2),
  `cmd/alinea-catalogo` (validar/firmar catálogo), `internal/` (`recetas` intérprete y transporte
  HTTP tolerante, `catalogo` embebido + actualización firmada, `descubrimiento`, `lectura`,
  `sistema` por plataforma, `servidor`, `informe` = informes limpios + proxy de captura en el
  puerto 8102, `idioma` = traducción al inglés ([`TRADUCCION.md`](TRADUCCION.md)), `actualizacion` aviso de versión nueva y actualizar con un clic), `web/` (páginas
  embebidas; aspecto común en `estilo.css`, iconos propios en `iconos.svg`, fuentes Barlow en
  `fuentes/` con su licencia OFL: todo va dentro del núcleo y funciona sin internet), `windows/` (icono, manifiesto, información de versión e instalador NSIS).
  Pruebas: `./nucleo/probar.sh`.
- `mac/` — ventana Swift que lanza `alinea-nucleo`. Construir: `./mac/construir.sh` (genera también
  `alinea.exe` y el instalador de Windows `Alinea-Instalador.exe`, si está `makensis`:
  `brew install makensis`; script en `nucleo/windows/instalador.nsi`).
- `movil/` — apps del móvil sin ordenador ([`MOVIL.md`](MOVIL.md)): `nucleo/` (puente gomobile del núcleo),
  `android/` (Kotlin), `ios/` (Swift, proyecto de xcodegen), `tiendas/` (fichas, imágenes y capturas de
  Google Play y App Store). Construir: `./movil/construir.sh android|ios`.
- `web-publica/` — web (con `llms.txt`, `robots.txt`, `sitemap.xml`, `og.png`) y `api/` PHP de
  informes y aviso de uso. No borrar `google2d6f2062d648b43a.html` (Search Console) ni el `.txt` de
  IndexNow.
- `servidor/` — tareas del servidor web (recuento diario de descargas, informe mensual de uso por
  correo); se suben a `private/scripts/` al publicar.
- `scripts/` — `publicar-web.sh` (publicar web y versiones), `preparar-web.py` (lo usa el anterior),
  `uso.sh` (resumen de uso); `publicar.local.sh` es privado.
- `.github/workflows/` — `pruebas.yml`, `windows.yml` (Windows compilado y, con SignPath, firmado) y
  `movil.yml` (APK/AAB firmados e iOS).
- `docs/` — especificación, competencia, lecciones, `OPERACION.md` (funcionamiento, publicación,
  versiones y certificados), `FIRMA.md` (política de firma de código), `FIRMWARES.md` (recetas por
  marca), `CATALOGO.md` (formato de recetas, firmar y publicar), `versiones/` (notas de cada
  versión), `disenos/` (diseños).

## Reglas de producto

- Textos para un **novato**: sin jerga, neutros de plataforma («ordenador», «móvil»); en pasos
  de sistema, **Windows primero y luego Mac**.
- Mostrar la situación detectada y **dejar elegir**; no adivinar en silencio.
- Nunca pedir al usuario algo que la interfaz no le deja hacer: poner el botón o automatizarlo.
- Aspecto de la app y de la web («chaleco de obra», desde 2026-12-20): fondo claro, tinta negra,
  bordes de 3 px y amarillo flúor **solo en lo activo**; sin degradados, sombras ni emojis; iconos de
  `iconos.svg`. Lo esencial del medidor llega también por sonido y voz. El icono de la app está en
  `mac/icono.svg` (y su `app.icns`/`icon_1024.png`), `nucleo/web/icono.svg`, `web-publica/icono.svg` y
  `nucleo/windows/alinea.ico`: si se cambia, cambiar los cuatro. La web usa además copias:
  `web-publica/favicon.ico` (= `alinea.ico`), `icono-192.png` y `apple-touch-icon.png` (180 px), sacadas
  de `icon_1024.png` con `sips -z`. El `favicon.ico` sustituye al que pone el panel del hosting.
- Marcas = **recetas** (datos) en el catálogo; nada debe requerir internet para escanear o medir.
- Marca no verificada con equipo real = «no verificada».
- Privacidad: nada de IPs, MACs ni contraseñas en informes, registros ni en el repo; en el código
  solo credenciales **de fábrica** (públicas). Coste cero: nada de servicios de pago.

## Trabajo

- Responder y escribir commits en **español**.
- Verificar antes de dar algo por hecho (compilar, probar, medir); si algo no se ha podido
  probar (p. ej. en Windows o dentro de la ventana de la app), decirlo.
- **Versiones y publicación:** el número está en `VERSION` y cada versión lleva sus notas en
  `docs/versiones/`. Publicar: `./scripts/publicar-web.sh --descargas` (o, con la firma de Windows
  activa, `gh workflow run windows.yml`, aprobar en SignPath y `--descargas --windows-github`).
  Paso a paso, qué hace el script y cómo probar una actualización sin publicar:
  [`OPERACION.md`](OPERACION.md) (secciones 3, 5 y 6).
- **Claves:** la clave privada del catálogo firma también las actualizaciones; sin ella no se puede
  publicar ni catálogo ni versión que se instale con un clic ([`OPERACION.md`](OPERACION.md), sección 7).
- La versión de Windows sin instalar se llama **«portable»**.
- Puerto de desarrollo **8101** (8102 para el proxy de captura); al matar procesos, solo esos.
- Nunca versionar secretos: `secretos/`, `*.key` y `scripts/publicar.local.sh` están en
  `.gitignore`.
