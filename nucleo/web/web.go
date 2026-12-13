// Package web contiene la interfaz (páginas, icono y librería del QR) embebida en el núcleo,
// para que todo funcione sin internet.
package web

import "embed"

//go:embed asistente.html medir.html movil.html icono.svg qrcode.min.js informe.js medicion.js
var Archivos embed.FS
