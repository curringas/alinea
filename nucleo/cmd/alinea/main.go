// alinea: núcleo de Alinea. Sirve la interfaz web y la API local.
//
//	alinea [--puerto 8101] [--navegador] [--datos DIR] [--catalogo-url URL] [--borrar-datos] …
//
// En Mac lo lanza la ventana nativa (mac/main.swift). En Windows abre su propia ventana
// (WebView2). Para desarrollar: --navegador abre la interfaz en el navegador. Todas las opciones:
// docs/OPERACION.md.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"alinea/internal/actualizacion"
	"alinea/internal/catalogo"
	"alinea/internal/servidor"
	"alinea/internal/sistema"
)

// Version del núcleo (se puede fijar al compilar con -ldflags "-X main.Version=...").
var Version = "0.0.0-dev"

func main() {
	puerto := flag.Int("puerto", 8101, "puerto HTTP de la interfaz local")
	ventana := flag.Bool("ventana", runtime.GOOS == "windows", "abrir la interfaz en una ventana propia (Windows: WebView2)")
	navegador := flag.Bool("navegador", false, "abrir la interfaz en el navegador al arrancar")
	ssid := flag.String("ssid-archivo", os.Getenv("MEDIDOR_SSID_FILE"), "archivo con el nombre de la Wi-Fi (lo escribe la ventana nativa)")
	urlCat := flag.String("catalogo-url", catalogo.URLPorDefecto, "URL del catálogo de recetas (vacía = no descargar)")
	datos := flag.String("datos", "", "carpeta de datos (por defecto, la del usuario)")
	urlVer := flag.String("actualizacion-url", actualizacion.URLPorDefecto, "dónde mirar si hay versión nueva (vacía = no mirar)")
	soloMovil := flag.Bool("movil", false, "probar en el navegador la interfaz de la app del móvil (un solo aparato)")
	borrarDatos := flag.Bool("borrar-datos", false, "borra las contraseñas guardadas y los ajustes de Alinea y sale (lo usa el desinstalador)")
	flag.Parse()
	if u := os.Getenv("ALINEA_ACTUALIZACION_URL"); u != "" && *urlVer == actualizacion.URLPorDefecto {
		*urlVer = u // para probar la actualización contra una web local
	}

	carpeta := *datos
	if carpeta == "" {
		if d, err := os.UserConfigDir(); err == nil {
			carpeta = filepath.Join(d, "Alinea")
		}
	}
	if *borrarDatos {
		n, err := sistema.BorrarCredenciales()
		if err != nil {
			log.Printf("contraseñas: %v", err)
		}
		if carpeta != "" {
			if err := os.RemoveAll(carpeta); err != nil {
				log.Printf("ajustes: %v", err)
			}
		}
		log.Printf("Datos de Alinea borrados (%d contraseñas)", n)
		return
	}
	cat, err := catalogo.Nuevo(carpeta, *urlCat)
	if err != nil {
		log.Fatalf("catálogo: %v", err)
	}
	go func() { // al arrancar y cada 6 h; ActualizarSiToca solo descarga si ha pasado un día
		for {
			if nuevo, err := cat.ActualizarSiToca(context.Background(), false); err != nil {
				log.Printf("actualización del catálogo: %v (sigo con el actual)", err)
			} else if nuevo {
				log.Printf("catálogo actualizado: %+v", cat.Estado())
			}
			time.Sleep(6 * time.Hour)
		}
	}()

	act := actualizacion.Nuevo(*urlVer, Version)
	if *urlVer != "" {
		go act.Vigilar(context.Background(), 6*time.Hour) // solo consulta la web; sin red, no hace nada
	}

	sis := sistema.Nuevo()
	conVentana := *ventana && !*navegador
	var srv *servidor.Servidor
	reinicio := reiniciar
	if conVentana {
		// En la ventana propia, «Reiniciar» no relanza el proceso (cerraría la ventana):
		// vacía el estado y vuelve a la pantalla inicial.
		reinicio = func() { srv.Reiniciar() }
	}
	srv, err = servidor.Nuevo(servidor.Config{
		Puerto: *puerto, Version: Version, ArchivoSSID: *ssid, Catalogo: cat, Sistema: sis,
		Reiniciar: reinicio, Actualizacion: act, Carpeta: carpeta, SoloMovil: *soloMovil,
		Instalador: actualizacion.NuevoInstalador(actualizacion.URLDesdeVersion(*urlVer), Version, catalogo.ClavePublica),
	})
	if err != nil {
		log.Fatalf("servidor: %v", err)
	}
	if carpeta != "" {
		go srv.VigilarUso(context.Background(), 6*time.Hour) // aviso de uso anónimo (desactivable)
	}

	ln, err := escuchar(fmt.Sprintf("0.0.0.0:%d", *puerto))
	if err != nil {
		log.Fatalf("no puedo usar el puerto %d: %v", *puerto, err)
	}
	log.Printf("Alinea %s · catálogo v%d (%s) · asistente http://%s:%d/", Version,
		cat.Estado().Version, cat.Estado().Origen, sistema.IPLocal(), *puerto)
	hs := &http.Server{Handler: srv.Handler(), ReadHeaderTimeout: 10 * time.Second}
	fallo := make(chan error, 1)
	go func() { fallo <- hs.Serve(ln) }()

	local := fmt.Sprintf("http://127.0.0.1:%d/", *puerto)
	if conVentana {
		p := &puente{inicio: local, sis: sis, reiniciar: srv.Reiniciar}
		if abrirVentana(local, p) {
			os.Exit(0) // se ha cerrado la ventana: se cierra la app
		}
		log.Printf("no hay ventana propia disponible: abro en modo aplicación o en el navegador")
		if !abrirModoApp(local) {
			*navegador = true
		}
		avisoConsola()
	}
	if *navegador {
		go func() {
			time.Sleep(300 * time.Millisecond)
			_ = sis.AbrirNavegador(local)
		}()
		avisoConsola()
	}
	if err := <-fallo; err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Fatal(err)
	}
}

// avisoConsola explica en la ventana negra de Windows cómo cerrar la app.
func avisoConsola() {
	if runtime.GOOS == "windows" {
		if sistema.IdiomaSistema() == "es" {
			fmt.Println("Alinea está funcionando en tu navegador.")
			fmt.Println("Para cerrarla, cierra esta ventana.")
		} else {
			fmt.Println("Alinea is running in your browser.")
			fmt.Println("To close it, close this window.")
		}
	}
}

// puente atiende los mensajes de la página (botones Reiniciar, ajustes, abrir enlaces).
type puente struct {
	inicio    string
	sis       sistema.Sistema
	reiniciar func()
}

// mensaje procesa un mensaje; navegar recarga la ventana en una URL.
func (p *puente) mensaje(m string, navegar func(string)) {
	switch {
	case m == "restart":
		p.reiniciar()
		navegar(p.inicio)
	case m == "sharing":
		_ = p.sis.AbrirAjustesCompartir()
	case strings.HasPrefix(m, "open:"):
		u := strings.TrimPrefix(m, "open:")
		if strings.HasPrefix(u, "http://") || strings.HasPrefix(u, "https://") { // solo enlaces web
			_ = p.sis.AbrirNavegador(u)
		}
	}
}

// escuchar reintenta unos segundos por si el proceso anterior aún no ha soltado el puerto
// (tras un reinicio).
func escuchar(dir string) (net.Listener, error) {
	var err error
	for i := 0; i < 40; i++ {
		var ln net.Listener
		if ln, err = net.Listen("tcp", dir); err == nil {
			return ln, nil
		}
		time.Sleep(250 * time.Millisecond)
	}
	return nil, err
}

// reiniciar lanza una copia nueva del proceso y termina este.
func reiniciar() {
	exe, err := os.Executable()
	if err != nil {
		log.Printf("reinicio: %v", err)
		return
	}
	args := []string{"-navegador=false"} // el navegador ya está abierto
	for _, a := range os.Args[1:] {
		if !strings.Contains(a, "navegador") {
			args = append(args, a)
		}
	}
	cmd := exec.Command(exe, args...)
	cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
	if err := cmd.Start(); err != nil {
		log.Printf("reinicio: %v", err)
		return
	}
	os.Exit(0)
}
