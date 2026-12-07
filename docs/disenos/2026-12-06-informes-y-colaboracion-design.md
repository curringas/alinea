# Informes y colaboración (beta)

> Diseño · 2026-12-06 · **Implementado** (núcleo `internal/informe`, `web/informe.js`, `web-publica/api/`). Decidido por el autor: opciones A (informe desde la app) + B (formulario web),
> correo `alinea@palabrea.com` (reenviado al autor), **sin guardar IPs**, defensas contra
> bots y publicidad.

## Por qué
Para completar o corregir recetas no sirven pantallazos: hace falta **cómo habla el panel web**
(login, página de estado). Un novato no sabe capturarlo con DevTools, pero la app sí puede.

## A. Desde la app
1. **«Enviar informe a Alinea»** en las pantallas de error (no encuentra antenas, no conecta, marca
   no integrada, no lee). La app adjunta: versión, sistema, catálogo, marca detectada, error y el
   **registro de las últimas peticiones a la antena** (el núcleo guarda un registro circular).
2. **«Ayúdanos a añadir tu antena»** (marcas «solo detecta» o desconocidas): la app abre el panel
   de la antena **a través de un proxy propio** (puerto 8102 en desarrollo, raíz completa, sin
   reescribir rutas) y graba las peticiones mientras el usuario entra y abre la página de la señal.
   Antes, la app pide la contraseña **solo para reconocerla** en lo grabado (no se envía): cada
   aparición se sustituye por un marcador que dice cómo viaja (`<CLAVE en claro>`, `<MD5(CLAVE)>`,
   `<MD5(CLAVE+\n)>`, `<BASE64(CLAVE)>`, `<SHA256(CLAVE)>`…). Así sabemos la transformación sin
   recibir la contraseña.
3. **Limpieza siempre** (informe y captura): contraseñas y sus derivados, valores de cookies,
   `Authorization`, tokens largos → marcadores coherentes (`<cookie-1>`); IPv4/IPv6 y MAC →
   `x.x.x.N`/`xx:xx:..`; solo respuestas de texto (HTML/JSON/JS/XML), cada una ≤64 KB, total ≤2 MB.
4. El usuario **ve lo que se va a enviar** y confirma. Puede añadir un comentario y un correo
   opcional para que le respondan.

## B. Formulario en la web
Sección «¿Algo falla? Escríbenos»: marca/modelo, mensaje, correo opcional, hasta 3 imágenes (JPG/PNG,
≤3 MB). Llega por correo con las imágenes adjuntas.

## Servidor (alinea.palabrea.com)
- PHP activado en el sitio. `api/token.php` (token firmado con hora) y `api/informe.php` (recibe A y B).
- Guarda cada informe en `private/informes/` (fuera de la web) y envía un correo a
  el correo del autor (configurado en `private/alinea-config.php`) desde `alinea@palabrea.com` (Reply-To: el correo del usuario si lo da).
- `alinea@palabrea.com`: reenvío al correo del autor.
- **Sin IPs:** no se guardan en informes ni correos. El límite de envíos usa una huella
  `sha256(IP + sal diaria aleatoria)` que solo vive ese día (la sal se borra al cambiar de día).
  Los registros de acceso de Apache del sitio siguen activos (decisión anterior).

## Anti-bots y publicidad
- Token firmado (HMAC) con hora: se rechaza si llega en <3 s o >2 h, o si se reutiliza.
- Campo trampa oculto (honeypot).
- Pregunta sencilla en el formulario web («¿Cuántas antenas tiene un enlace punto a punto?»).
- Filtros: más de 2 enlaces en el texto, palabras típicas de spam, tamaños máximos, imágenes
  validadas como imagen real.
- Límite: 5 envíos por huella y día; 60 en total por hora.
- La app firma sus envíos con el mismo token (lo pide antes de enviar).

## Fuera de alcance
Panel para revisar informes (llegan por correo y quedan en `private/informes/`), respuestas
automáticas, informes anónimos sin red (se envían cuando hay internet).
