# Cómo colaborar con Alinea

¡Gracias por querer ayudar! Alinea es un proyecto sin ánimo de lucro para alinear enlaces
punto a punto de cualquier marca. Lo que más falta hace es **probar con antenas reales**.

## Si tienes una antena

- **No está en la lista o no lee la señal:** en la app, pulsa **«Ayúdanos a añadir tu antena»**.
  Abre el panel de tu antena a través de la app, entra como siempre y ve a la página de la señal.
  La app graba cómo funciona el panel (quitando contraseñas, cookies, IPs y MACs) y nos lo envía.
- **Algo falla:** botón **«Enviar informe»** en la app, o abre una
  [incidencia](https://github.com/curringas/alinea/issues/new/choose).
- **Funciona con una marca marcada «no verificada»:** ¡cuéntanoslo! Así la marcamos como probada.

## Si sabes programar

Las marcas son **recetas** (datos, no código) en
[`nucleo/internal/catalogo/catalogo.json`](nucleo/internal/catalogo/catalogo.json). El formato está
explicado en [`docs/CATALOGO.md`](docs/CATALOGO.md) y lo que sabemos de cada fabricante en
[`docs/FIRMWARES.md`](docs/FIRMWARES.md).

Para añadir o corregir una marca:

1. Edita su receta en `catalogo.json`.
2. Añade o ajusta su **simulador** en `nucleo/internal/catalogo/recetas_test.go` (copia uno
   existente), con respuestas reales del panel si las tienes, **sin IPs ni datos personales**.
3. `./nucleo/probar.sh` debe terminar en «Todo correcto».
4. Abre un *pull request* explicando con qué equipo y firmware lo has probado.

Normas del proyecto (ver [`docs/DESARROLLO.md`](docs/DESARROLLO.md)): textos para usuarios **novatos** (sin jerga,
Windows primero y luego Mac), nunca IPs, MACs ni contraseñas en el código o los informes, y nada
que necesite internet para escanear o medir.

Al colaborar aceptas que tu aportación se publique con la licencia del proyecto, [GPL‑3.0](LICENSE),
y con su [permiso adicional para las tiendas de aplicaciones](PERMISO-TIENDAS.md) (para que la app
del móvil pueda seguir en Google Play y la App Store).
