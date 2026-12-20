// Package web contiene la interfaz (páginas, estilo, fuentes, iconos y librería del QR) embebida en el núcleo,
// para que todo funcione sin internet.
package web

import "embed"

//go:embed asistente.html medir.html movil.html icono.svg iconos.svg estilo.css qrcode.min.js informe.js medicion.js fuentes/*.woff2 fuentes/OFL.txt
var Archivos embed.FS
