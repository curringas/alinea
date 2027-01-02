// Package nucleo es el puente entre las apps del móvil (Android en Kotlin, iOS en Swift) y el
// núcleo de Alinea. Se compila con gomobile (ver movil/construir.sh): la app nativa llama a
// Iniciar, que arranca el mismo servidor local que en el ordenador, y abre su interfaz en una
// WebView contra http://127.0.0.1:<puerto>/.
//
// Solo usa tipos que gomobile sabe pasar a Java y a Objective-C/Swift (string, bool, int, error).
package nucleo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
	"sync"
	"time"

	"alinea/internal/catalogo"
	"alinea/internal/servidor"
	"alinea/internal/sistema"
)

// Plataforma es lo que pone la app nativa: lo que depende del móvil.
type Plataforma interface {
	// Nombre: "android" o "ios".
	Nombre() string
	// IPLocal: IP del móvil en la red de las antenas (Wi-Fi o cable), "" si no está en ninguna.
	// La da el sistema porque, si la Wi-Fi no tiene internet, la ruta por defecto puede ser la de
	// los datos móviles.
	IPLocal() string
	// TipoConexion: "wifi", "cable" o "".
	TipoConexion() string
	// SSID: nombre de la Wi-Fi, si el sistema deja leerlo ("" si no).
	SSID() string
	// GuardarCredencial guarda la contraseña de una antena (Keystore en Android, Llavero en iOS).
	// datos es un JSON {"user","pw","firmware"}.
	GuardarCredencial(ip, datos string) error
	// LeerCredencial devuelve el JSON guardado para esa IP, o "" si no hay.
	LeerCredencial(ip string) string
}

var (
	mu  sync.Mutex
	hs  *http.Server
	srv *servidor.Servidor
	pto int
	fin context.CancelFunc
)

// PuertoPreferido: el mismo que en el ordenador; si está ocupado, cualquiera libre.
const PuertoPreferido = 8101

// Iniciar arranca el núcleo (si no estaba ya) y devuelve el puerto local donde escucha.
// carpeta: carpeta privada de la app para el catálogo descargado y las preferencias.
func Iniciar(carpeta, version string, p Plataforma) (int, error) {
	mu.Lock()
	defer mu.Unlock()
	if hs != nil {
		return pto, nil
	}
	if p == nil {
		return 0, errors.New("falta la plataforma")
	}
	cat, err := catalogo.Nuevo(carpeta, catalogo.URLPorDefecto)
	if err != nil {
		return 0, fmt.Errorf("catálogo: %w", err)
	}
	ctx, cancel := context.WithCancel(context.Background())
	go func() { // al arrancar y cada 6 h; ActualizarSiToca solo descarga si ha pasado un día
		for {
			if _, err := cat.ActualizarSiToca(ctx, false); err != nil {
				log.Printf("actualización del catálogo: %v (sigo con el actual)", err)
			}
			select {
			case <-ctx.Done():
				return
			case <-time.After(6 * time.Hour):
			}
		}
	}()

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", PuertoPreferido))
	if err != nil {
		if ln, err = net.Listen("tcp", "127.0.0.1:0"); err != nil {
			cancel()
			return 0, err
		}
	}
	puerto := ln.Addr().(*net.TCPAddr).Port
	sis := &movil{p: p}
	// Las versiones nuevas las instalan las tiendas: sin aviso de versión ni «Actualizar ahora».
	s, err := servidor.Nuevo(servidor.Config{
		Puerto: puerto, Version: version, Catalogo: cat, Sistema: sis, Carpeta: carpeta,
		IPLocal: sis.ipLocal, SoloMovil: true,
	})
	if err != nil {
		ln.Close()
		cancel()
		return 0, err
	}
	go s.VigilarUso(ctx, 6*time.Hour) // aviso de uso anónimo (desactivable en la app)
	h := &http.Server{Handler: s.Handler(), ReadHeaderTimeout: 10 * time.Second}
	go func() {
		if err := h.Serve(ln); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("servidor: %v", err)
		}
	}()
	hs, srv, pto, fin = h, s, puerto, cancel
	log.Printf("Alinea %s (móvil) · catálogo v%d · http://127.0.0.1:%d/", version, cat.Estado().Version, puerto)
	return puerto, nil
}

// Reiniciar deja de medir y vacía el estado (botón «Reiniciar la app»), sin parar el servidor.
func Reiniciar() {
	mu.Lock()
	defer mu.Unlock()
	if srv != nil {
		srv.Reiniciar()
	}
}

// Parar detiene el núcleo (al cerrar la app).
func Parar() {
	mu.Lock()
	defer mu.Unlock()
	if hs == nil {
		return
	}
	srv.Reiniciar()
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = hs.Shutdown(ctx)
	fin()
	hs, srv, pto, fin = nil, nil, 0, nil
}

// movil adapta Plataforma a la interfaz sistema.Sistema del núcleo.
type movil struct{ p Plataforma }

func (m *movil) Nombre() string { return m.p.Nombre() }

// ipLocal: solo la red que da el móvil (Wi-Fi o cable). Sin ninguna, "" y no se busca: la ruta
// por defecto sería la de los datos móviles, donde no hay antenas y el proxy del operador
// contesta por todas las direcciones (informes de Android con 504 en 215 de 254).
func (m *movil) ipLocal() string {
	if ip := strings.TrimSpace(m.p.IPLocal()); net.ParseIP(ip) != nil && net.ParseIP(ip).To4() != nil {
		return ip
	}
	return ""
}

func (m *movil) TipoConexion(string) string { return m.p.TipoConexion() }
func (m *movil) IPHotspot() string          { return "" }
func (m *movil) SSID() string               { return m.p.SSID() }

func (m *movil) GuardarCredencial(ip string, c sistema.Credencial) error {
	b, err := json.Marshal(c)
	if err != nil {
		return err
	}
	return m.p.GuardarCredencial(ip, string(b))
}

func (m *movil) LeerCredencial(ip string) (*sistema.Credencial, error) {
	s := m.p.LeerCredencial(ip)
	if s == "" {
		return nil, errors.New("sin contraseña guardada")
	}
	var c sistema.Credencial
	if err := json.Unmarshal([]byte(s), &c); err != nil {
		return nil, err
	}
	return &c, nil
}

func (m *movil) AbrirAjustesCompartir() error { return sistema.ErrNoDisponible }
func (m *movil) AbrirNavegador(string) error  { return sistema.ErrNoDisponible }
func (m *movil) Hotspot() (*sistema.Hotspot, error) {
	return nil, sistema.ErrNoDisponible
}
func (m *movil) ActivarHotspot(bool) (*sistema.Hotspot, error) {
	return nil, sistema.ErrNoDisponible
}
