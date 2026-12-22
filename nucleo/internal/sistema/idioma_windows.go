package sistema

import (
	"syscall"

	xwin "golang.org/x/sys/windows"
)

// idiomasPreferidos: los idiomas de la interfaz de Windows del usuario, en orden («es-ES», «en-US»).
func idiomasPreferidos() []string {
	if l, err := xwin.GetUserPreferredUILanguages(xwin.MUI_LANGUAGE_NAME); err == nil && len(l) > 0 {
		return l
	}
	// Reserva: el idioma de la interfaz como número (LANGID); basta con el idioma principal.
	id, _, _ := syscall.NewLazyDLL("kernel32.dll").NewProc("GetUserDefaultUILanguage").Call()
	switch id & 0x3ff {
	case 0x0a:
		return []string{"es"}
	case 0x03:
		return []string{"ca"}
	case 0x56:
		return []string{"gl"}
	case 0x2d:
		return []string{"eu"}
	}
	return nil
}
