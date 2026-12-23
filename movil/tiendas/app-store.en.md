# App Store: ficha en inglés

Versión inglesa de la ficha de [`app-store.md`](app-store.md) (que sigue siendo la principal, en
español). Solo cambian los textos: categorías, privacidad, cifrado, precio y el resto de datos son
los de `app-store.md`.

**Dónde se pone:** App Store Connect › la app › Información de la app y página de la versión ›
selector de idioma (arriba a la derecha) › **Añadir idioma › English (U.S.)**. Si algún día se quiere
el inglés como idioma principal (para los países sin ficha propia), se cambia en Información de la
app › Idioma principal.

**Capturas:** mientras no haya capturas en inglés, se pueden usar las mismas de `imagenes/`
(`iphone-1-medidor.png` … `iphone-5-marcas.png`); App Store Connect usa las del idioma principal si
no se suben otras.

## Crear la app

| Campo | Valor |
|---|---|
| Nombre (30) | `Alinea: Antenna Alignment` (25/30) |

## Información de la app

| Campo | Valor |
|---|---|
| Subtítulo (30) | `Align your antenna by sound` (27/30) |
| URL de la política de privacidad | `https://alinea.palabrea.com/en/#privacidad` |

## Versión 1 (página de la versión, en-US)

**Texto promocional** (170; 147/170):

```
Align your antenna without looking at the screen: your iPhone beeps faster the better you aim. Free, no ads, with a demo antenna so you can try it.
```

**Descripción** (4000):

```
Alinea helps you aim the antennas of a point-to-point wireless link: the ones that bring internet to another house, a warehouse, a farm or a country home.

Up on the mast you can’t look at a screen. That’s why Alinea guides you by sound: your iPhone beeps faster the better the signal. Turn the antenna slowly and stay where it beeps the most. When you beat your best signal you hear a “ding-ding”, and if you move away, two falling tones. It can also read the number out loud. It plays even with Silent mode on.

JUST YOUR IPHONE
• Finds the antennas on your network without you having to know their address.
• Recognizes the brand and signs in with the factory password; if you changed it, it asks for it and saves it in your iPhone’s Keychain.
• Tells you which antenna measures the signal and whether the two can hear each other.
• A big meter you can read in the sun, with the number in dBm, a scale from weak to excellent, your best signal and a graph of the last minute.
• The screen stays on while you align.

MADE FOR PEOPLE WHO DON’T KNOW ABOUT NETWORKS
Nothing to set up and no jargon: step by step, find the antenna, check the link and align by sound.

WHAT YOU NEED
• Your iPhone connected to the antennas’ network: your home Wi-Fi or, if it doesn’t reach the mast, a USB-C or Lightning to Ethernet adapter plugged into the antenna’s power adapter (the little box on the cable).
• Your iPhone needs that Wi-Fi where you’ll be aligning. If it doesn’t reach the mast, leave the iPhone below, where it does, and climb up with Bluetooth headphones: they reach a few more meters.
• Supported antennas: fully tested with Ubiquiti (airMAX: NanoStation, LiteBeam, NanoBeam, PowerBeam…) and Todaair. It also recognizes MikroTik, TP-Link Pharos (CPE210, CPE510…), Cambium ePMP, EnGenius, LigoWave, Tenda and Mimosa, not yet tested with real hardware.

NO ANTENNA AT HAND?
Try the app with the demo antenna: a simulated signal that goes up and down.

FREE, NO ADS AND OPEN SOURCE
A non-profit project under the GPL-3.0 license. Alinea doesn’t change your antennas’ settings: it only reads the signal. It works without internet next to the antenna.

In English and Spanish, following your iPhone’s language.

Also for computers (Windows and Mac) at alinea.palabrea.com
```

**Palabras clave** (100, separadas por comas, sin espacios; las palabras del nombre ya cuentan y no
se repiten; 98/100):

```
align,wifi,point to point,ptp,link,signal,dbm,meter,ubiquiti,mikrotik,tp-link,airmax,wisp,cpe,beam
```

| Campo | Valor |
|---|---|
| URL de soporte | `https://alinea.palabrea.com/en/#ayuda` |
| URL de marketing | `https://alinea.palabrea.com/en/` |

**Novedades de la versión** (si se pide; para la primera versión no):

```
Alinea now speaks English: the app follows your iPhone’s language (English or Spanish), and you can switch it at the bottom of the main screen. Also, if the first search finds nothing, the app searches again and reminds you about the Local Network permission.
```

## Información para la revisión de la app (App Review)

Las notas de `app-store.md` sirven, cambiando el último párrafo por este (la interfaz ya sale en
inglés en un iPhone en inglés):

```
Alinea helps people align point-to-point wireless antenna links (e.g. Ubiquiti, MikroTik, TP-Link CPEs) by sound: it reads the antenna's signal level over the local network and beeps faster as the signal improves, so the user can align the antenna on a mast without looking at the screen.

No account is needed. The app scans the iPhone's local network for the user's own antennas (that is why it asks for Local Network access) and only reads the signal level with the antenna's factory password or the one the user types in. It never changes the antenna's configuration.

Without antennas on your network, the app shows "I couldn't find any antennas". To try it, tap "Try it with a demo antenna" at the bottom of that screen: it opens the meter with a simulated signal (beeps, best value, graph). Tap "Start measuring" to start.

The interface is in English or Spanish, following the device language (it can be switched at the bottom of the main screen). The app is free, open source (GPL-3.0 with an additional permission for app stores: https://github.com/curringas/alinea/blob/main/PERMISO-TIENDAS.md) and has no ads or tracking.
```
