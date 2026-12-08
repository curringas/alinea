// Package sistema agrupa lo que depende del sistema operativo: tipo de conexión, Wi-Fi
// compartida, nombre de la Wi-Fi, contraseñas guardadas y abrir ajustes o el navegador.
// En los sistemas donde algo aún no está hecho, se responde «no disponible» y la interfaz
// lo tiene en cuenta.
package sistema

import (
	"errors"
	"net"
	"os"
	"strings"
)

// ErrNoDisponible: esta función no está disponible en este sistema (todavía).
var ErrNoDisponible = errors.New("no disponible en este sistema")

// Credencial guardada para una antena.
type Credencial struct {
	User     string `json:"user"`
	Pw       string `json:"pw"`
	Firmware string `json:"firmware"`
}

// Sistema es la interfaz que implementa cada plataforma.
type Sistema interface {
	Nombre() string                // "mac", "windows", ...
	TipoConexion(ip string) string // "wifi", "cable", "red" o "" si no se sabe
	IPHotspot() string             // IP del ordenador cuando comparte su Wi-Fi, o ""
	GuardarCredencial(ip string, c Credencial) error
	LeerCredencial(ip string) (*Credencial, error)
	AbrirAjustesCompartir() error
	AbrirNavegador(url string) error
	SSID() string               // nombre de la Wi-Fi, si el sistema lo sabe leer ("" si no)
	Hotspot() (*Hotspot, error) // estado de la Wi-Fi propia del ordenador (Windows)
	ActivarHotspot(encender bool) (*Hotspot, error)
}

// Hotspot es la Wi-Fi que crea el ordenador (Windows: Zona con cobertura inalámbrica móvil).
type Hotspot struct {
	Activo bool   `json:"activo"`
	SSID   string `json:"ssid"`
	Clave  string `json:"clave"`
}

// LeerSSID lee el nombre de la Wi-Fi que deja la ventana nativa en un archivo (en Mac lo
// obtiene con CoreWLAN, que pide permiso de Ubicación). Común a todos los sistemas.
func LeerSSID(archivo string) string {
	if archivo == "" {
		return ""
	}
	b, err := os.ReadFile(archivo)
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(b))
}

// IPLocal devuelve la IP del ordenador en la red local: la de la ruta por defecto (un
// «connect» UDP a una IP pública no envía nada) y, si no hay ruta, la primera IPv4 privada.
func IPLocal() string {
	if c, err := net.Dial("udp4", "198.51.100.1:9"); err == nil {
		ip := c.LocalAddr().(*net.UDPAddr).IP
		c.Close()
		if ip.IsPrivate() {
			return ip.String()
		}
	}
	ifs, _ := net.Interfaces()
	for _, i := range ifs {
		if i.Flags&net.FlagUp == 0 || i.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, _ := i.Addrs()
		for _, a := range addrs {
			if n, ok := a.(*net.IPNet); ok && n.IP.To4() != nil && n.IP.IsPrivate() {
				return n.IP.String()
			}
		}
	}
	return "127.0.0.1"
}
