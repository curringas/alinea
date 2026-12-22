//go:build !windows

package sistema

import (
	"os"
	"strings"
)

// idiomasPreferidos: en Mac, Linux y el móvil, las variables de entorno del idioma. En el Mac los
// textos de la ventana los pone la app Swift, y la interfaz sigue la cabecera Accept-Language.
func idiomasPreferidos() []string {
	var l []string
	if v := os.Getenv("LANGUAGE"); v != "" {
		l = append(l, strings.Split(v, ":")...)
	}
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LANG"} {
		if v := os.Getenv(k); v != "" && v != "C" && v != "POSIX" {
			l = append(l, v)
		}
	}
	return l
}
