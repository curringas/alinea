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
