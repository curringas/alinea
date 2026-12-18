package actualizacion

import (
	"errors"
	"fmt"
	"path/filepath"
	"syscall"
	"unsafe"
)

// En Windows se ejecuta el instalador descargado en modo silencioso (/S). Windows pide permiso
// (es un instalador de administrador); el instalador cierra Alinea, la sustituye y la vuelve a
// abrir (ver nucleo/windows/instalador.nsi, .onInstSuccess).

func puedeInstalar() error { return nil }

func instalarDescarga(exe string) error {
	verbo, _ := syscall.UTF16PtrFromString("open")
	archivo, _ := syscall.UTF16PtrFromString(exe)
	params, _ := syscall.UTF16PtrFromString("/S")
	dir, _ := syscall.UTF16PtrFromString(filepath.Dir(exe))
	r, _, _ := syscall.NewLazyDLL("shell32.dll").NewProc("ShellExecuteW").Call(0,
		uintptr(unsafe.Pointer(verbo)), uintptr(unsafe.Pointer(archivo)),
		uintptr(unsafe.Pointer(params)), uintptr(unsafe.Pointer(dir)), 1) // SW_SHOWNORMAL
	switch {
	case r == 5: // SE_ERR_ACCESSDENIED: se ha pulsado «No» en el aviso de Windows
		return errors.New("Windows no ha dado permiso para instalar. Vuelve a pulsar Actualizar y, en el aviso de Windows, pulsa Sí")
	case r <= 32:
		return fmt.Errorf("no se pudo abrir el instalador (código %d)", r)
	}
	return nil
}
