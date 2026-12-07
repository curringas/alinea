# Competencia y valor diferencial

> Revisión: 2026-12-05. Fuentes al final.

## Qué existe

| Marca | App | Guía sonora | Limitación |
|---|---|---|---|
| Ubiquiti | **UISP Mobile** (iOS/Android) | Sí, pita más rápido con mejor señal | Solo Ubiquiti; suele conectar por la radio de gestión Bluetooth/Wi‑Fi, que se apaga ~15 min tras arrancar |
| MikroTik | **Aim Tool for MikroTik** (iOS, terceros, gratis) | Sí | Solo MikroTik; requiere SNMP activado |
| MikroTik | Herramienta *Align* de RouterOS | Pita el router | Funcionamiento irregular según modelo (foros) |
| Cambium | **Cambium Installer** (antes cnArcher) | No confirmado | Solo Cambium; clientes piden tonos en el foro |
| Rajant | BC\|Aim Assistant | Sí | Solo Rajant; Android 14+ |
| RACOM | RAyTools | Sí (salida acústica) | Solo radios RACOM |
| TP‑Link Pharos, Todaair, genéricas OpenWrt/Gargoyle | — | — | **Nada encontrado** |
| Multi‑marca (hardware) | Smart Aligner, Viavi 3Z RF Vision | — | Aparatos de medida profesionales caros |

No se encontró **ninguna app multi‑marca** para alinear enlaces.

## Dónde aportamos

1. **Multi‑marca**: una app para cualquier antena (y enlaces mixtos).
2. **Antenas baratas** sin herramienta propia: el mercado del particular.
3. **Pensada para novatos**: descubre, empareja, prueba credenciales de fábrica, detecta el extremo equivocado, explica la red.
4. **Móvil + auriculares en el mástil**, y modo campo sin Wi‑Fi (el ordenador crea la red).

## Dónde somos peores (ver ESPECIFICACIONES §5)

Necesita ordenador · no distribuible (Python, sin firma) · móvil = web (se apaga, sin sonido en segundo plano) · mide poco y sin valor objetivo · solo verificada con Todaair · no ayuda a apuntar · no configura.

## Riesgos

- **Patentes** sobre alineación con guía sonora: US9780892, US10367592 (revisar antes de comercializar).
- Leer paneles web es frágil ante actualizaciones de firmware → pruebas con simuladores.

## Fuentes

- UISP Mobile: https://apps.apple.com/us/app/uisp-mobile/id1183022489
- Ubiquiti, alineación: https://help.uisp.com/hc/en-us/articles/22590760854935-ISP-Wireless-Antenna-Alignment-for-Outdoor-Wireless-Links
- NYC Mesh, alinear LiteBeam: https://wiki.nycmesh.net/books/2-install-maintenance-guides/page/aligning-a-litebeam/revisions/1854/changes
- NMSU, herramientas: https://agit.nmsu.edu/projects/popmodule4d.html
- Ubiquiti 5AC con UISP: https://www.wlan-shop24.de/ubiquiti-5ac-uisp-app-setup-guide
- Aim Tool for MikroTik: https://apps.apple.com/app/id1506863988
- Foro MikroTik, Align: https://forum.mikrotik.com/t/antenna-alignment-using-the-alignment-tool/58458
- Foro MikroTik, script con pitidos: https://forum.mikrotik.com/t/yet-another-wireless-alignment-script-with-leds-and-beeps/26394
- Cambium Installer: https://cambiumnetworks.com/products/software/cnarcher
- Foro Cambium, piden tonos: https://community.cambiumnetworks.com/t/epmp-aligment-iphone-or-android-aligment-app/50887
- Rajant BC|Aim: https://rajant.com/wp-content/uploads/2025/06/AIM_Assistant_FB_Brochure_download_06102025.pdf
- RAyTools: https://apps.apple.com/ie/app/raytools/id1667871328
- Smart Aligner: https://apps.apple.com/us/app/id861898681
- Patentes: https://patents.google.com/patent/US9780892 · https://patents.google.com/patent/US10367592
