# Investigación: lectura de señal (dBm) por firmware

Notas técnicas para los adaptadores de la app genérica. Recopilado el 2026-12-05.
Leyenda: ✅ HTTP viable · 🟡 HTTP sin documentar (capturar con DevTools) · 📡 SNMP es el camino fiable.

---

## Todaair / Gargoyle ✅ (PROBADO)
- Login: `POST http://IP/utility/get_password_cookie.sh` con `password=...` → cookie `hash=...`.
- Señal (desde el catálogo v4, 2026-12-20): `POST http://IP/utility/run_commands.sh` con `hash` y
  `commands=` `iw dev <i> station dump` e `iw dev <i> link` de la interfaz en modo `managed`, y
  después `sh /usr/lib/gargoyle/update_strength.sh` (para firmwares sin `iw`). Se toma, en orden: la
  línea `signal:` si es negativa; si no, `beacon signal avg:`; si no, la cifra suelta de
  `update_strength.sh` si es negativa. «Connected to» = hay enlace aunque la cifra no valga.
- **Medido con equipo real (2026-12-20, dos TD63, chip QCA 168C:0056):** con el enlace funcionando
  (45 Mbit/s MCS 2), `update_strength.sh` y `signal:` de la estación dan casi siempre positivos falsos
  (+23 a +31; `26 [22, 26, 6, 6]`, cadenas sin uso a 6 en vez de −95) y el valor real (−67) solo 3 de
  30 veces; `beacon signal avg: -67 dBm` es estable y real. En el AP el cliente está en `wlan0.sta1`
  (tipo AP/VLAN), su `signal:` también es basura (`signal avg: 93`) y no hay `beacon signal avg`.
  Leer en la **estación**.

---

## EnGenius / Senao 🟢 receta (no verificada) — investigado 2026-12-06
Dos familias. **A (OpenWrt/LuCI, firmware 3.x):** EnStation5-AC, EnStationAC, EnStation6,
ENS500-AC, ENS620EXT, ENH1350EXT, EnJet, gama Fit outdoor. **B (Senao clásico 1.5.x):** ENH500 v1,
ENS500/EnStation5 no-AC → sin datos (capturar con DevTools).
- doc.engenius.ai = solo nube y guías rápidas; **no** documenta API local.
- **Login A** (firmware ENS620EXT 3.9.3.2, `sysauth.htm`; y `github.com/ryancdotorg/enfringement`):
  `POST /cgi-bin/luci` con `username`, `password` = **md5hex(contraseña + "\n")** si
  `SUPPORT_MD5_PASSWORD=1` (de fábrica). `md5("admin\n") = 456b7016a916a4b178dd72b947c152b7`.
  Sesión: cookie `sysauth` + `;stok=<32 hex>` en la URL (redirección tras el login).
- **Señal A:** `GET /cgi-bin/luci/;stok=…/admin/status/overview?status=1` (JSON). La UI pinta
  `iw.signal`/`iw.noise` en dBm (`wifi_status.htm`). **Claves JSON exactas sin confirmar**: la
  receta busca `"signal": -NN` con regex.
- Alternativa: API REST local `senao-openapi-server` HTTPS :4430, JWT Bearer, claves
  `signal_strength` (`get_wifi_client_info`, `wifi/sta_mode`, `wifi/wds_link`); rutas a confirmar.
- SNMP: OIDs 14125.1.2.30.* son de la línea Mesh; el ENH500 no tiene RSSI en la MIB → descartado.
- Capturar en equipo real: JSON de `overview?status=1` (campo de señal en modo estación/WDS).

## LigoWave 🟢 receta (no verificada) — investigado 2026-12-06
- **Login** (NetXMS subagente `ubntlw`, `Rest.java`: github.com/netxms/netxms; ONEKEY CVE-2024-4999):
  `POST /cgi-bin/main.cgi/login`, `Content-Type: application/json`,
  `{"username":"admin","password":"…","language":"en_US"}`, contraseña en claro. Error:
  `{"message":"Incorrect username or password","status":false}`. Sesión por cookie (`token`).
- **Señal:** `GET /cgi-bin/main.cgi/status` (JSON): local `wirelessInformation.peers[0].signal[0]`
  (y `[1]`), remota `remoteInformation[0].wireless.signal[0]`, ruido
  `wirelessInformation.radios.dev.wifi0.noise[0]`; dBm sin escala. Modo en
  `wirelessInformation.vaps[0].operationMode` (valores sin confirmar).
- Fábrica: admin/**admin01**, DHCP o 192.168.2.66.
- SNMP (base .1.3.6.1.4.1.32750, dBm): `ligoWiIfSignalLevel` …3.10.1.2.1.1.14.<ifIndex> (muestra
  real LibreNMS `ligoos_dlb15ac.snmprec`: −53), modo …3.10.1.2.1.1.3 (2 estación, 3 AP);
  W-Jet `wJetP2pSignalLevel` …3.6.1.3.1.1.6.<ifIndex>.<0 local|1 remoto>.
- Capturar en equipo real: JSON real de `main.cgi/status` (firmware actual).

## Ubiquiti airOS / airMAX ✅ (HTTP viable)
- HTTPS con cert autofirmado (verificación desactivada).
- Login clásico (v6 y v8<8.5): `POST /login.cgi` campos `username`,`password`,`uri=/index.cgi`.
  Cookie `AIROS_SESSIONID`. (v8.5+: `POST /api/auth` + devolver cabecera `X-CSRF-ID`.)
- Señal: `GET /status.cgi` (JSON):
  - **v6 (XM/XW, NanoStation M5):** `wireless.signal` (dBm). `wireless.rssi` es relativo (no usar).
  - **v8 (AC: LiteBeam/NanoBeam/PowerBeam/Rocket):** NO hay `wireless.signal`; usar
    `wireless.sta[0].signal` (dBm RX local) y `wireless.sta[0].remote.signal` (RX del otro extremo).
  - `wireless.mode`: `sta`/`sta-ptp` = estación (CPE); `ap-ptp`/`ap-ptmp` = AP.
- **Prueba real (2026-12-16, en Windows):** lee la señal bien con la receta. Modelo y versión sin apuntar.
  El escaneo no la reconoció (había que elegir la marca a mano): corregido en 0.2.11 siguiendo la
  redirección de «/». Pendiente de confirmar con el informe automático de la próxima prueba.

## MikroTik RouterOS ✅ (REST viable)
- Basic Auth, servicio `www`/`www-ssl`, usuario con políticas `rest-api`+`api`. HTTPS recomendado.
- Paquete **wireless** (LHG/SXT/mANTBox):
  - `GET /rest/interface/wireless/registration-table` → array; `signal-strength` = `"-65dBm@MCS15"`
    (parsear el número negativo inicial); también `signal-strength-ch0..3`, `signal-to-noise`, `tx-ccq`.
  - o `POST /rest/interface/wireless/monitor` body `{"numbers":"wlan1","once":""}` → `signal-strength`.
- Paquete **wifi/wifiwave2** (Wi-Fi 6, antes de 7.13 `/wifiwave2/`):
  - `GET /rest/interface/wifi/registration-table` → `signal` (entero dBm, directo).
- Estrategia: probar registration-table de `wifi` y de `wireless`; tomar el primer peer.

## TP-Link Pharos 🟢 receta (no verificada) — investigado 2026-12-06
Sacado del firmware oficial CPE510 v3.20 (PharOS 2.2.4 y 2.3.2, mismo comportamiento; la 2.3.3
viene cifrada). Sin integraciones de comunidad.
- **Login:** `GET /` → cookie **`COOKIE`** = nonce. `POST /data/version.json` (form):
  `encoded = usuario + ":" + MAYUS(md5hex(MAYUS(md5hex(contraseña)) + ":" + nonce))`, `nonce`.
  Respuesta `status`: 0 ok, 1 clave mala (`failedCount`, bloqueo a los 30 en 2.3.2), 2 caducada,
  3 sesiones llenas, 4 otro usuario conectado (`/data/loginConfirm.json`), 5 obliga a cambiar la
  contraseña. Logout `GET /data/version.json?option=logout`. Sesión ligada a la IP (+ cookie).
- **Señal:** `GET /data/antennaAlignment.json` → `data.signalStrength` (dBm; también
  `horizontalSignalStrength`, `verticalSignalStrength`, `noiseStrength`): es lo que usa su propia
  herramienta de alineación, cada 1 s. Alternativa `GET /data/info.json` → `rssiValueCombined`
  ("%d dBm"). En AP: `/data/station.json` (`signalNoiseCombined`).
- **Modo:** `GET /data/version.json` → `mode`: accessPoint, client, wdsRepeater, bridgeWithAP,
  apRouter, apClientRouter.
- Fábrica: 192.168.0.254, admin/admin (obliga a cambiarla al primer acceso).
- SNMP (`1.3.6.1.4.1.11863.20.1`): solo SNR (`.1.4.1.0`) y CCQ, **sin dBm**. SSH (dropbear):
  `iwconfig ath0` da `Signal level`.
- Fuentes: tp-link.com/us/support/download/cpe510/v3.20/ (firmware), guía oficial de monitorización
  (configurationId=18704), community.tp-link.com topic 96498 y 103063, jira.observium.org OBS-4751.
- Capturar en equipo real: si `COOKIE` llega en `GET /`, si hace falta `Referer`, JSON real de
  `antennaAlignment.json`.

## Cambium ePMP 🟢 receta (no verificada)
Login según Metasploit `epmp.rb` (ver receta en el catálogo); lectura en `/admin/get_ealign`.

## Tenda outdoor (O1/O3/O4/O6/O8/O9/OS3) 🟡 solo detecta — investigado 2026-12-06
- Panel `httpd` propio con `POST /goform/<handler>` y almacén clave-valor (`SetValue`/`GetValue`,
  claves tipo `adv.upnp.en`). Sesión: cookie **en claro** `<MODELO>V<ver>_user=admin` (p. ej.
  `O3V2.0_user=admin`). Fuentes: PoC de CVE-2025-7415/12212 (github.com/wudipjq/my_vuln …
  Tenda3/vuln_48), CVE-2024-6963.
- **Ruta de login, campos, transformación de la contraseña y endpoint de la señal: NO
  documentados en ninguna fuente pública.** Manual oficial: Status → Wireless Status muestra
  "Signal Strength" (en modo Client/WISP/Repeater/P2MP = señal del AP par) y "Background Noise".
- Default 192.168.2.1 admin/admin (los nuevos la crean). Sesión caduca a los 5 min. Telnet existe
  pero apagado; sin SNMP/SSH útiles; sin integraciones de comunidad.
- **Capturar con DevTools en un O3 real:** POST de login (URL, campos, si la contraseña va en
  claro/Base64/MD5, `Set-Cookie`) y la XHR que rellena Wireless Status (URL y campo del dBm).
  Con eso la receta es inmediata (el formato 2 ya soporta Base64/MD5).

## Mimosa 🟢 receta (no verificada; requiere activar la API REST) — investigado 2026-12-06
- **API REST oficial** (manual «Mimosa Backhaul Help Content» 2014, págs. 157-161): hay que activar
  **HTTPS + «REST Management»** en el panel y crear un usuario REST (apagada de fábrica; puede
  haber desaparecido en firmware 2.x: el manual de 2018 ya no la trae).
  `GET https://IP/core/api/service/status?username=U&password=P` → XML `<SignalStrength>-58.07</…>`
  (dBm, decimales), `<Noise>`. Modo: `/core/api/service/device-info` → `<DeviceMode>` "Access
  point" / "Station".
- Panel web (sin REST): login `POST /?q=index.login&mimosa_ajax=1` con
  `username=configure&password=…` en claro, cookie `PHPSESSID` (Oxidized `mimosab11.rb`); llamadas
  internas `/core/api/calls/*.php` (CVE-2020-25206). **Endpoint de señal en tiempo real del panel /
  «Aiming Mode»: no encontrado** → capturar con DevTools.
- Fábrica: 192.168.1.20 (Wi-Fi de gestión 192.168.25.1), contraseña «mimosa» (los nuevos obligan a
  crearla).
- SNMP v2c (base .1.3.6.1.4.1.43356, ÷10): RX total `.2.1.2.6.6.0`, por cadena `.2.1.2.6.1.1.3.n`,
  **señal objetivo** `.2.1.2.6.7.0` (dB, sin ÷10; útil para alinear), modo `.2.1.2.4.1.0`
  (1 AP, 2 estación). Fuentes: MIB LibreNMS, plantilla Zabbix C5c.

## Wavlink outdoor (WN570HA1…) ⚪ sin receta — visto en un informe el 2026-12-21

Apareció en un informe automático «No encuentra antenas» (Android): panel en `lighttpd` con
login solo de contraseña (`#login_pwd`, contraseña en MD5 con `jquery.md5.js`), un medidor
(`gaugeMeter`) y `js/theme_WN570HA1B_<n>.js`. Es un extensor/punto de acceso de exterior de Wavlink
que también hace de puente. Sin equipo ni documentación de su API no hay receta; si llegan más
informes o alguien lo envía con «Ayúdanos a añadir tu antena», investigarlo.

## Decisión de integración
- **HTTP real integrado:** Todaair (probado), airOS, MikroTik. Son las 3 marcas WISP más comunes.
- **Detección + abrir panel web:** TP-Link, Cambium, EnGenius, LigoWave, Tenda, Mimosa
  (API HTTP sin documentar o solo SNMP). OIDs SNMP guardados aquí para un futuro "modo SNMP".

---

## Nota de implementación (Todaair/Gargoyle): rol por MODO, no por señal
- **Distinguir estación vs AP:** `uci get wireless.@wifi-iface[0].mode` → `sta` (estación, la que
  mide) o `ap` (punto de acceso). Determinista.
- Leer la fuerza en el **AP** devuelve valores sin sentido (positivos: 96, 30, o débiles −12/−17).
  Se creyó que además «perturbaba» la estación (que daba 27); en 2026-12-20 se vio que la estación da
  esas cifras falsas por sí sola (ver arriba). El rol se decide por el modo y la fuerza solo se lee en
  la **estación**.
- La entrada manual comprueba el modo al conectar: si es `ap`, avisa y sugiere la otra IP.
