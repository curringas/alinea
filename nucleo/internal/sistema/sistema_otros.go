//go:build !darwin && !windows

package sistema

import "os/exec"

type otro struct{}

// Nuevo devuelve el sistema de esta plataforma.
func Nuevo() Sistema { return otro{} }

func (otro) Nombre() string                             { return "otro" }
func (otro) TipoConexion(string) string                 { return "" }
func (otro) IPHotspot() string                          { return "" }
func (otro) GuardarCredencial(string, Credencial) error { return ErrNoDisponible }
func (otro) LeerCredencial(string) (*Credencial, error) { return nil, ErrNoDisponible }
func (otro) AbrirAjustesCompartir() error               { return ErrNoDisponible }
func (otro) AbrirNavegador(url string) error            { return exec.Command("xdg-open", url).Start() }

func (otro) SSID() string                          { return "" } // en Mac lo escribe la ventana Swift
func (otro) Hotspot() (*Hotspot, error)            { return nil, ErrNoDisponible }
func (otro) ActivarHotspot(bool) (*Hotspot, error) { return nil, ErrNoDisponible }

// BorrarCredenciales solo hace falta en Windows (lo usa su desinstalador).
func BorrarCredenciales() (int, error) { return 0, nil }
