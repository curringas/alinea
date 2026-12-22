package sistema

import "strings"

// IdiomaSistema devuelve "es" o "en" según el idioma del sistema: español si en la lista de
// idiomas preferidos aparece antes español, catalán, gallego o euskera que inglés; inglés en
// cualquier otro caso. Es la misma regla que usa la interfaz (internal/idioma) con la cabecera
// Accept-Language. Sirve para los pocos textos que no pasan por la interfaz (consola de Windows).
func IdiomaSistema() string { return idiomaDeLista(idiomasPreferidos()) }

// idiomaDeLista aplica la regla a una lista de etiquetas («es-ES», «ca_ES.UTF-8», «en-US»…).
func idiomaDeLista(lista []string) string {
	for _, l := range lista {
		l = strings.ToLower(strings.TrimSpace(l))
		primario := strings.FieldsFunc(l, func(r rune) bool { return r == '-' || r == '_' || r == '.' || r == '@' })
		if len(primario) == 0 {
			continue
		}
		switch primario[0] {
		case "es", "ca", "gl", "eu":
			return "es"
		case "en":
			return "en"
		}
	}
	return "en"
}
