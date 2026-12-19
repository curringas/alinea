package actualizacion

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"syscall"
	"unsafe"
)

// En Windows se ejecuta el instalador descargado en modo silencioso (/S). Windows pide permiso
// (es un instalador de administrador); el instalador cierra Alinea, la sustituye y la vuelve a
// abrir (ver nucleo/windows/instalador.nsi, .onInstSuccess).

// puedeInstalar: solo la app instalada (en Archivos de programa) se actualiza con el instalador. La
// versión portable (Alinea.exe suelto) no: el instalador la dejaría y crearía otra instalada; se
// ofrece descargarla desde la web.
func puedeInstalar() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}
	if !dentroDe(exe, os.Getenv("ProgramFiles"), os.Getenv("ProgramW6432"), os.Getenv("ProgramFiles(x86)")) {
		return errors.New("es la versión portable: descarga la nueva desde la web")
	}
	return nil
}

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
