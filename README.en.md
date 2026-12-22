# Alinea

[Versión en español](README.md)

[![Tests](https://github.com/curringas/alinea/actions/workflows/pruebas.yml/badge.svg)](https://github.com/curringas/alinea/actions/workflows/pruebas.yml)
[![Latest version](https://img.shields.io/github/v/release/curringas/alinea?include_prereleases&label=version)](https://github.com/curringas/alinea/releases/latest)
[![License GPL-3.0](https://img.shields.io/github/license/curringas/alinea?label=license)](LICENSE)
![Windows and Mac](https://img.shields.io/badge/Windows%20%C2%B7%20Mac-desktop-0a84ff)

**Align your antennas guided by sound.** A free app for aligning point-to-point wireless links
(bringing internet to another house, a warehouse or a country house) from **any brand**, made for
people who don’t know about networks: the app finds the antennas on its own and beeps faster the
better the signal, on your computer or your phone, so you can align at the top of the mast with
headphones on.

<p align="center">
  <img src="docs/img/medir.png" alt="Alinea measuring: the signal in large type and the QR code to take the meter to your phone" width="760">
</p>
<p align="center">
  <img src="docs/img/inicio.png" alt="Alinea detects the link: both antennas and which one is measuring" width="460">
  &nbsp;
  <img src="docs/img/movil.png" alt="The meter on the phone" width="200">
</p>

The app and the website are in English and Spanish (the app follows your system language). The
technical documentation in `docs/` is in Spanish.

## Download

**[Alinea website](https://alinea.palabrea.com/en/)** (with step-by-step instructions) or the
**[latest version on GitHub](https://github.com/curringas/alinea/releases/latest)**:
`Alinea-Instalador.exe` (Windows 10 and 11; also `Alinea-Windows.zip`, the portable version) and
`Alinea-Mac.zip` (macOS 13 or later, Apple Silicon and Intel).
This is a **beta**: the first time, Windows and macOS show a warning because the app doesn’t have
a paid signature; the website explains how to open it.

It’s a personal, **non-profit**, **open source** project (GPL‑3.0), with no ads. To improve
the app, it sends technical reports (no passwords or IPs) and an anonymous usage ping once a day,
which you can turn off ([privacy](https://alinea.palabrea.com/en/#privacidad)). It’s made to
help; if you find it useful, great!

When there’s a new version, the app tells you and updates itself with the **“Update now”** button.

## How it works

1. Open Alinea on a computer connected to the antennas’ network.
2. The app finds the antennas, draws the link and connects to them (it tries the factory passwords).
3. Scan the QR code with your phone, put on your headphones and climb the mast: **it beeps faster
   the better you aim**. Your phone has to stay on the Wi‑Fi while you align: if the Wi‑Fi doesn’t
   reach the mast, leave the phone below and go up with Bluetooth headphones.

Or **with just your phone**: the iPhone app ([on the App Store](https://apps.apple.com/app/id6849973914))
or the Android app (beta, on the website) searches, measures and beeps without a computer.

## Supported antennas

| Status | Brands |
|---|---|
| Tested with real hardware | Todaair / Gargoyle, Ubiquiti airOS |
| Reads the signal (based on documentation, not yet tested with real hardware) | MikroTik RouterOS, Cambium ePMP, TP‑Link Pharos, EnGenius (firmware 3.x), LigoWave, Mimosa (with the REST API enabled) |
| Detects it only | Tenda outdoor |

Brands are described as **recipes** (data, not code) in a signed catalog that the app updates on
its own when it has internet: see [`docs/CATALOGO.md`](docs/CATALOGO.md) (in Spanish).

## How to help

- **If your antenna doesn’t read the signal or isn’t on the list:** in the app, click **“Help us
  add your antenna”**. Open your antenna’s web panel through the app and record how it works
  (without your passwords or IPs) so we can write its recipe.
- **If something goes wrong:** the **“Send report”** button in the app, or the form on the website.
  The app also sends technical reports on its own (no passwords or IPs) when something fails or
  connects and, once a day, a usage ping (a random number for the installation, version and
  system; no passwords or IPs). You can turn them off at the bottom of the window.
- **If you can code:** the recipes are in
  [`nucleo/internal/catalogo/catalogo.json`](nucleo/internal/catalogo/catalogo.json), with a
  simulator for each brand in the tests. See [`CONTRIBUTING.md`](CONTRIBUTING.md) (in Spanish);
  [issues](https://github.com/curringas/alinea/issues/new/choose) and pull requests are welcome,
  in English or Spanish.

## Structure

- `nucleo/` — core in Go, with no dependencies (except WebView2 on Windows): antenna discovery,
  recipe interpreter, signal reading, reports, local web server and interface.
- `mac/` — native macOS window (Swift) that launches the core.
- `web-publica/` — download website, report receiver and usage ping (PHP).
- `servidor/` — web server tasks (download count and monthly usage report).
- `scripts/` — publish the website and releases, usage summary.
- `docs/` — specification, lessons learned, [operation and publishing](docs/OPERACION.md),
  [code signing policy](docs/FIRMA.md), recipes by manufacturer (`FIRMWARES.md`) and designs.

## Building

Requirements: Go 1.27+; for the Mac app, Xcode Command Line Tools; for the Windows installer,
NSIS (`brew install makensis`).

```bash
./nucleo/probar.sh        # tests (and builds for Mac and Windows)
./mac/construir.sh        # build/Alinea.app, build/windows/alinea.exe and the installer
cd nucleo && go run ./cmd/alinea --navegador   # core only, in the browser (port 8101)
```

The app only accepts a catalog signed with the project’s key (`docs/CATALOGO.md`); to try your
own recipes, just edit the embedded catalog and build.

## Documentation (in Spanish)

- [Specification and roadmap](docs/ESPECIFICACIONES.md)
- [Competition](docs/COMPETENCIA.md)
- [Lessons learned](docs/LECCIONES.md)
- [Recipes by firmware brand](docs/FIRMWARES.md)
- [Recipe catalog](docs/CATALOGO.md)
- [Development guide](docs/DESARROLLO.md)
- [Operation, publishing, versions and certificates](docs/OPERACION.md)
- [Translation into English](docs/TRADUCCION.md)
- [Release notes](docs/versiones/)

## Privacy and code signing

- [Privacy](https://alinea.palabrea.com/en/#privacidad): what the app sends and how to turn it off.
- [Code signing policy](docs/FIRMA.md): the Windows programs are built on GitHub Actions from
  this repository; for now they aren’t signed.

## License

[GPL‑3.0](LICENSE): you can use, study, modify and share it; if you distribute a modified
version, it must stay free under the same license. With an
[additional permission](PERMISO-TIENDAS.md) so it can be published on Google Play and the App Store.
