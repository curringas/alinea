# Traducción al inglés

Alinea está en español y en inglés. El español es el original; el inglés se saca de él.

## Cómo elige el idioma

- **App (núcleo, ordenador y móvil):** español si el aparato está en español, catalán, gallego o
  euskera; inglés para cualquier otro idioma (se mira la lista de idiomas preferidos, en orden). El
  enlace «English» / «Español» del pie de la pantalla principal lo cambia a mano y se recuerda
  (cookie `alinea_idioma`). El móvil que mide por QR usa su propio idioma.
- **Web:** `https://alinea.palabrea.com/` (español) y `https://alinea.palabrea.com/en/` (inglés), con
  `hreflang` entre las dos y un enlace para cambiar.
- **Apps del móvil (Android, iPhone):** textos propios en `values/` (inglés, el de reserva) y
  `values-es/` en Android (más `values-ca`, `-gl` y `-eu`, copias del español); catálogo de cadenas en iOS. La interfaz web de dentro, como en el ordenador.
- **Mac y Windows:** la ventana y el instalador siguen el idioma del sistema. En el Mac la ventana
  solo mira el **primer** idioma (la WKWebView manda solo ese en `Accept-Language`), así que un Mac
  en «francés, español» sale en inglés; el menú y la página van siempre en el mismo idioma. Los
  avisos de permisos los elige macOS con sus propias reglas.
- **iPhone:** la WKWebView manda el idioma con el que se abre la app (en o es); con el iPhone en
  catalán, gallego o euskera, `VistaWeb` pone la cookie `alinea_idioma=es` para esa sesión.

## Cómo funciona en el núcleo (`nucleo/internal/idioma`)

- Las páginas (`nucleo/web/*.html`, `*.js`) se escriben en español. Cada una tiene su diccionario
  `nucleo/internal/idioma/en/<archivo>.json` (`{"frase en español": "English phrase"}`). Al servir la
  página en inglés se cambia cada frase por la suya (la más larga primero; los espacios y saltos de
  línea dentro de la frase no cuentan).
- Los mensajes del núcleo que llegan a la pantalla (errores, respuestas JSON, textos de `/medir`
  hechos en Go) van en `en/mensajes.json`; admiten `%s` y `%d` (en el mismo orden en las dos lenguas).
  Se aplican a las respuestas JSON enteras, así que nunca frases de una sola palabra.
- **Al cambiar un texto en español hay que cambiar su clave en el diccionario.** Las pruebas
  (`./nucleo/probar.sh`) avisan de:
  - claves que ya no están en su archivo (traducción que dejaría de aplicarse);
  - texto que sigue en español en la versión inglesa (acentos y palabras corrientes del español);
  - comillas rectas nuevas en una traducción (romperían el JavaScript): usar ’ “ ”;
  - JavaScript roto en las páginas traducidas (`node --check`).
- Si una frase corta podría coincidir con código (nombres de variables, clases), la clave lleva
  alrededor sus comillas o su etiqueta: `'Iniciar'`, `>Cerrar<`.

## Estilo del inglés

- Inglés de Estados Unidos, sencillo y cercano, para alguien que **nunca** ha alineado un enlace:
  frases cortas, sin jerga, tuteo → «you». Mismas reglas que en español: neutro de plataforma
  («computer», «phone», «your browser») y, en pasos de sistema, **Windows primero y luego Mac**.
- Nombres de menús del sistema, tal como salen en inglés (ver glosario).
- Se mantienen: «Alinea», nombres de marcas y modelos, «dBm», «Wi‑Fi».

## Glosario

| Español | Inglés |
|---|---|
| alinear / alineación | align / alignment |
| antena | antenna (plural antennas) |
| enlace (punto a punto) | link (point-to-point link) |
| la otra punta / el otro lado | the other end |
| punto de acceso (AP) | access point |
| estación | station |
| señal | signal |
| medir / medidor / medición | measure / meter / measurement |
| pitido, pitar | beep |
| voz | voice |
| mejor (valor) | best |
| floja · justa · buena · excelente | weak · fair · good · excellent |
| ordenador | computer |
| móvil | phone |
| alimentador (PoE) | power adapter (PoE injector) — «the little box on the cable» |
| mástil | mast |
| soporte, apretar el soporte | mount, tighten the mount |
| panel (web) de la antena | the antenna’s web panel / settings page |
| contraseña de fábrica | factory (default) password |
| marca no verificada | brand not yet tested with real hardware / «not verified» |
| catálogo de marcas | brand catalog |
| buscar / escanear antenas | search / scan for antennas |
| Enviar informe | Send report |
| informe técnico | technical report |
| aviso de uso | usage ping |
| Ayúdanos a añadir tu antena | Help us add your antenna |
| antena de demostración | demo antenna |
| Reiniciar la app | Restart the app |
| Acerca de | About |
| Actualizar ahora | Update now |
| versión portable (Windows) | portable version |
| Wi‑Fi propia del ordenador | the computer’s own Wi‑Fi (hotspot) |
| adaptador de USB a cable de red | USB to Ethernet adapter |

**Nombres del sistema (en inglés):**

- Windows: Settings › Network & internet › **Mobile hotspot**; **Credential Manager**; en el aviso de
  Windows, **Yes**.
- macOS: System Settings › General › Sharing › **Internet Sharing**; **Keychain**; carpeta
  **Applications**; **Trash**; Privacy & Security › **Local Network**.
- iPhone: Settings › Privacy & Security › **Local Network**; Settings › General › **VPN & Device
  Management**; interruptor de silencio → **Silent mode**.
- Android: **Install unknown apps**.
