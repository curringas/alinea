package actualizacion

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"syscall"
)

// En el Mac el núcleo vive dentro de la app (Alinea.app/Contents/MacOS/alinea-nucleo) y lo
// lanza la ventana (Alinea.app/Contents/MacOS/Alinea). Para actualizar: se descomprime la app
// nueva, un guion aparte cierra la ventana y el núcleo, manda la app anterior a la Papelera,
// pone la nueva en su sitio y la abre.

func appInstalada() (string, error) {
	exe, err := os.Executable()
	if err != nil {
		return "", err
	}
	if r, err := filepath.EvalSymlinks(exe); err == nil {
		exe = r
	}
	macos := filepath.Dir(exe)
	app := filepath.Dir(filepath.Dir(macos))
	if filepath.Base(macos) != "MacOS" || !strings.HasSuffix(app, ".app") {
		return "", errors.New("Alinea no está abierta como app")
	}
	if strings.Contains(app, "/AppTranslocation/") {
		return "", errors.New("mueve Alinea a la carpeta Aplicaciones y ábrela desde ahí")
	}
	return app, nil
}

// ventana devuelve el PID de la ventana de Alinea (el proceso que lanzó el núcleo).
func ventana(app string) (int, error) {
	pid := os.Getppid()
	out, err := exec.Command("/bin/ps", "-o", "comm=", "-p", strconv.Itoa(pid)).Output()
	if err != nil || strings.TrimSpace(string(out)) != filepath.Join(app, "Contents", "MacOS", "Alinea") {
		return 0, errors.New("abre Alinea desde su icono para actualizarla")
	}
	return pid, nil
}

func puedeInstalar() error {
	app, err := appInstalada()
	if err != nil {
		return err
	}
	if _, err := ventana(app); err != nil {
		return err
	}
	f, err := os.CreateTemp(filepath.Dir(app), ".alinea-prueba-")
	if err != nil {
		return errors.New("no tengo permiso para cambiar la app en su carpeta")
	}
	f.Close()
	os.Remove(f.Name())
	return nil
}

const guionMac = `
APP="$1"; NUEVA="$2"; VENTANA="$3"; NUCLEO="$4"; TEMPORAL="$5"
kill "$VENTANA" 2>/dev/null
for i in $(seq 50); do kill -0 "$VENTANA" 2>/dev/null || break; sleep 0.2; done
kill -9 "$VENTANA" "$NUCLEO" 2>/dev/null
sleep 0.5
mkdir -p "$HOME/.Trash"
ANTERIOR="$HOME/.Trash/Alinea anterior $(date +%Y%m%d-%H%M%S).app"
if mv "$APP" "$ANTERIOR"; then
  mv "$NUEVA" "$APP" || mv "$ANTERIOR" "$APP"
fi
open "$APP"
rm -rf "$TEMPORAL"
`

func instalarDescarga(zip string) error {
	app, err := appInstalada()
	if err != nil {
		return err
	}
	pid, err := ventana(app)
	if err != nil {
		return err
	}
	tmp := filepath.Dir(zip)
	dest := filepath.Join(tmp, "nueva")
	if out, err := exec.Command("/usr/bin/ditto", "-x", "-k", zip, dest).CombinedOutput(); err != nil {
		return errors.New("no se pudo abrir la descarga: " + strings.TrimSpace(string(out)))
	}
	nueva := filepath.Join(dest, "Alinea.app")
	if _, err := os.Stat(filepath.Join(nueva, "Contents", "MacOS", "Alinea")); err != nil {
		return errors.New("la descarga no contiene la app")
	}
	_ = exec.Command("/usr/bin/xattr", "-dr", "com.apple.quarantine", nueva).Run()
	cmd := exec.Command("/bin/sh", "-c", guionMac, "alinea-actualizar",
		app, nueva, strconv.Itoa(pid), strconv.Itoa(os.Getpid()), tmp)
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true} // que siga vivo al cerrar la app
	if err := cmd.Start(); err != nil {
		return err
	}
	return cmd.Process.Release()
}
