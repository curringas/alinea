package servidor

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"io"
	"log"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Aviso de uso anónimo: una vez al día como mucho, la app dice al servidor de Alinea que sigue
// en uso, con un número al azar propio de esta instalación, la versión, el sistema y la versión
// del catálogo. Nada de IPs, redes ni antenas. Va con el mismo interruptor que los informes
// automáticos (si el usuario los desactiva, tampoco se envía).

const (
	archivoInstalacion = "instalacion"  // identificador al azar de esta instalación
	archivoUltimoUso   = "ultimo-aviso" // fecha (AAAA-MM-DD) del último aviso enviado
)

var reInstalacion = regexp.MustCompile(`^[0-9a-f]{16}$`)

// idInstalacion lee el identificador de esta instalación o crea uno nuevo.
func (s *Servidor) idInstalacion() (string, error) {
	f := filepath.Join(s.cfg.Carpeta, archivoInstalacion)
	if b, err := os.ReadFile(f); err == nil {
		if id := strings.TrimSpace(string(b)); reInstalacion.MatchString(id) {
			return id, nil
		}
	}
	b := make([]byte, 8)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	id := hex.EncodeToString(b)
	if err := os.MkdirAll(s.cfg.Carpeta, 0o755); err != nil {
		return "", err
	}
	return id, os.WriteFile(f, []byte(id+"\n"), 0o644)
}

// AvisarUso manda el aviso si toca (activado y no enviado hoy). Devuelve true si lo ha enviado.
func (s *Servidor) AvisarUso(ctx context.Context) bool {
	if !s.autoActivo() {
		return false
	}
	hoy := time.Now().Format("2006-01-02")
	marca := filepath.Join(s.cfg.Carpeta, archivoUltimoUso)
	if b, err := os.ReadFile(marca); err == nil && strings.TrimSpace(string(b)) == hoy {
		return false
	}
	id, err := s.idInstalacion()
	if err != nil {
		log.Printf("aviso de uso: %v", err)
		return false
	}
	q := url.Values{}
	q.Set("i", id)
	q.Set("v", s.cfg.Version)
	q.Set("s", s.cfg.Sistema.Nombre())
	q.Set("c", strconv.Itoa(s.cfg.Catalogo.Estado().Version))
	ctx, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	// Por POST: los datos van en el cuerpo y no quedan en el registro de visitas del servidor.
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, s.cfg.URLInformes+"/uso.php", strings.NewReader(q.Encode()))
	if err != nil {
		return false
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	req.Header.Set("User-Agent", "Alinea/"+s.cfg.Version)
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return false // sin internet: se intentará más tarde
	}
	_, _ = io.Copy(io.Discard, io.LimitReader(resp.Body, 4096))
	resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return false
	}
	_ = os.WriteFile(marca, []byte(hoy+"\n"), 0o644)
	return true
}

// VigilarUso avisa al arrancar y vuelve a mirar cada cierto tiempo (la app puede quedarse
// abierta días); AvisarUso ya se encarga de no repetir en el mismo día.
func (s *Servidor) VigilarUso(ctx context.Context, cada time.Duration) {
	for {
		s.AvisarUso(ctx)
		select {
		case <-ctx.Done():
			return
		case <-time.After(cada):
		}
	}
}
