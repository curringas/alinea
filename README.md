# Alinea

[English version](README.en.md)

[![Pruebas](https://github.com/curringas/alinea/actions/workflows/pruebas.yml/badge.svg)](https://github.com/curringas/alinea/actions/workflows/pruebas.yml)
[![Última versión](https://img.shields.io/github/v/release/curringas/alinea?include_prereleases&label=versi%C3%B3n)](https://github.com/curringas/alinea/releases/latest)
[![Licencia GPL-3.0](https://img.shields.io/github/license/curringas/alinea?label=licencia)](LICENSE)
![Windows y Mac](https://img.shields.io/badge/Windows%20%C2%B7%20Mac-escritorio-0a84ff)

**Alinea tus antenas guiándote por el sonido.** App gratuita para alinear enlaces inalámbricos
punto a punto (llevar internet a otra casa, una nave o una casa de campo) de **cualquier marca**,
pensada para quien no sabe de redes: la app encuentra las antenas sola y pita más rápido cuanto
mejor es la señal, en el ordenador o en el móvil, para alinear en lo alto del mástil con auriculares.

<p align="center">
  <img src="docs/img/medir.png" alt="Alinea midiendo: la señal en grande y el QR para llevar el medidor al móvil" width="760">
</p>
<p align="center">
  <img src="docs/img/inicio.png" alt="Alinea detecta el enlace: las dos antenas y cuál mide" width="460">
  &nbsp;
  <img src="docs/img/movil.png" alt="El medidor en el móvil" width="200">
</p>

## Descargar

**[Web de Alinea](https://alinea.palabrea.com)** (con instrucciones paso a paso) o la
**[última versión en GitHub](https://github.com/curringas/alinea/releases/latest)**:
`Alinea-Instalador.exe` (Windows 10 y 11; también `Alinea-Windows.zip`, versión portable) y
`Alinea-Mac.zip` (macOS 13 o posterior, Apple Silicon e Intel).
Versión **beta**: la primera vez Windows y macOS avisan porque la app no lleva firma de pago;
en la web se explica cómo abrirla.

Es un proyecto personal, **sin ánimo de lucro** y de **código abierto** (GPL‑3.0), sin
publicidad. Para mejorarla envía informes técnicos (sin contraseñas ni IPs) y un aviso de uso
anónimo al día, que se pueden
desactivar ([privacidad](https://alinea.palabrea.com/#privacidad)). Está hecho para ayudar; si te
resulta útil, ¡genial!

Cuando hay una versión nueva, la app avisa y se actualiza con el botón **«Actualizar ahora»**.

## Cómo funciona

1. Abre Alinea en el ordenador conectado a la red de las antenas.
2. La app encuentra las antenas, dibuja el enlace y se conecta (prueba las contraseñas de fábrica).
3. Escanea el QR con el móvil, ponte los auriculares y sube al mástil: **pita más rápido cuanto
   mejor apuntas**. El móvil tiene que seguir en la WiFi mientras alineas: si no llega hasta el
   mástil, déjalo abajo y sube con auriculares Bluetooth.

O **solo con el móvil**: la app de iPhone ([en la App Store](https://apps.apple.com/app/id6849973914))
o la de Android (beta, en la web) busca, mide y pita sin ordenador.

## Antenas compatibles

| Estado | Marcas |
|---|---|
| Probada con equipo real | Todaair / Gargoyle, Ubiquiti airOS |
| Lee la señal (según documentación, sin probar con equipo real) | MikroTik RouterOS, Cambium ePMP, TP‑Link Pharos, EnGenius (firmware 3.x), LigoWave, Mimosa (con API REST activada) |
| Solo la detecta | Tenda outdoor |

Las marcas se describen como **recetas** (datos, no código) en un catálogo firmado que la app
actualiza sola cuando tiene internet: ver [`docs/CATALOGO.md`](docs/CATALOGO.md).

## Cómo ayudar

- **Si tu antena no lee la señal o no está en la lista:** dentro de la app, pulsa **«Ayúdanos a
  añadir tu antena»**. Abre el panel de tu antena a través de la app y graba cómo funciona
  (sin tus contraseñas ni IPs) para que podamos escribir su receta.
- **Si algo falla:** botón **«Enviar informe»** en la app, o el formulario de la web. La app también
  envía sola informes técnicos (sin contraseñas ni IPs) cuando algo falla o conecta y, una vez al día, un aviso de
  uso (un número al azar de la instalación, versión y sistema; sin contraseñas ni IPs). Se pueden
  desactivar en el pie de la ventana.
- **Si sabes programar:** las recetas están en
  [`nucleo/internal/catalogo/catalogo.json`](nucleo/internal/catalogo/catalogo.json), con un
  simulador por marca en las pruebas. Mira [`CONTRIBUTING.md`](CONTRIBUTING.md); las
  [incidencias](https://github.com/curringas/alinea/issues/new/choose) y los *pull requests* son bienvenidos.

## Estructura

- `nucleo/` — núcleo en Go, sin dependencias (salvo WebView2 en Windows): descubrimiento de
  antenas, intérprete de recetas, lectura de la señal, informes, servidor web local e interfaz.
- `mac/` — ventana nativa de macOS (Swift) que lanza el núcleo.
- `web-publica/` — web de descarga, receptor de informes y aviso de uso (PHP).
- `servidor/` — tareas del servidor web (recuento de descargas e informe mensual de uso).
- `scripts/` — publicar la web y las versiones, resumen de uso.
- `docs/` — especificación, lecciones aprendidas, [funcionamiento y publicación](docs/OPERACION.md),
  [política de firma de código](docs/FIRMA.md), recetas por fabricante (`FIRMWARES.md`) y diseños.

## Compilar

Requisitos: Go 1.27+; para la app de Mac, Xcode Command Line Tools; para el instalador de
Windows, NSIS (`brew install makensis`).

```bash
./nucleo/probar.sh        # pruebas (y compilación para Mac y Windows)
./mac/construir.sh        # build/Alinea.app, build/windows/alinea.exe y el instalador
cd nucleo && go run ./cmd/alinea --navegador   # núcleo solo, en el navegador (puerto 8101)
```

El catálogo de la app se acepta solo si está firmado con la clave del proyecto
(`docs/CATALOGO.md`); para probar recetas propias basta con editar el catálogo embebido y compilar.

## Documentación

- [Especificaciones y hoja de ruta](docs/ESPECIFICACIONES.md)
- [Competencia](docs/COMPETENCIA.md)
- [Lecciones aprendidas](docs/LECCIONES.md)
- [Recetas por marca de firmware](docs/FIRMWARES.md)
- [Catálogo de recetas](docs/CATALOGO.md)
- [Guía de desarrollo](docs/DESARROLLO.md)
- [Funcionamiento, publicación, versiones y certificados](docs/OPERACION.md)
- [Notas de cada versión](docs/versiones/)

## Privacidad y firma de código

- [Privacidad](https://alinea.palabrea.com/#privacidad): qué envía la app y cómo desactivarlo.
- [Política de firma de código (Code signing policy)](docs/FIRMA.md): los programas de Windows se
  compilan en GitHub Actions desde este repositorio; por ahora no van firmados.

## Licencia

[GPL‑3.0](LICENSE): puedes usarla, estudiarla, modificarla y compartirla; si distribuyes una
versión modificada, debe seguir siendo libre con la misma licencia. Con un
[permiso adicional](PERMISO-TIENDAS.md) para poder publicarla en Google Play y la App Store.
