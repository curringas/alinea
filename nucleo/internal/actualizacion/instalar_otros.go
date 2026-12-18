//go:build !darwin && !windows

package actualizacion

import "errors"

func puedeInstalar() error {
	return errors.New("en este sistema no se puede actualizar con un clic")
}

func instalarDescarga(string) error { return puedeInstalar() }
