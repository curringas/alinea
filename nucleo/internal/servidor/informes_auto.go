package servidor

import (
	"context"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// Informes automáticos: cuando la app no reconoce una antena, no consigue conectar o conecta
// bien, manda sola un informe limpio (sin claves, cookies, IPs ni MACs), igual que el botón
// «Enviar informe». Están activados salvo que el usuario los desactive; la pantalla lo avisa.
// El mismo interruptor controla el aviso de uso anónimo (uso.go).

const (
	archivoInformesAuto = "informes-automaticos" // contiene «no» si el usuario los desactivó
	maxAutoPorSesion    = 3                      // el receptor admite 5 informes al día por red
)

type informesAuto struct {
	mu       sync.Mutex
	enviados map[string]bool
}

// autoDisponible: hace falta una carpeta de datos para recordar la elección del usuario. Sin
// ella (pruebas) no se envía nada.
func (s *Servidor) autoDisponible() bool { return s.cfg.Carpeta != "" }

func (s *Servidor) autoActivo() bool {
	if !s.autoDisponible() {
		return false
	}
	// 1) lo que el usuario eligió en la app; 2) si no eligió nada, lo que se marcó al instalar en
	// Windows (carpeta común del equipo, para que valga aunque el permiso lo diera otra cuenta).
	b, err := os.ReadFile(filepath.Join(s.cfg.Carpeta, archivoInformesAuto))
	if err != nil {
		if pd := os.Getenv("ProgramData"); pd != "" {
			b, err = os.ReadFile(filepath.Join(pd, "Alinea", archivoInformesAuto))
		}
	}
	return err != nil || strings.TrimSpace(string(b)) != "no"
}

func (s *Servidor) fijarAuto(activo bool) error {
	if err := os.MkdirAll(s.cfg.Carpeta, 0o755); err != nil {
		return err
	}
	v := "si\n"
	if !activo {
		v = "no\n"
	}
	return os.WriteFile(filepath.Join(s.cfg.Carpeta, archivoInformesAuto), []byte(v), 0o644)
}

// informeAuto envía en segundo plano un informe de lo que acaba de pasar. Cada motivo (y
// marca) se envía una sola vez por sesión, y como mucho maxAutoPorSesion en total.
func (s *Servidor) informeAuto(motivo string, p peticionPreparar) {
	if !s.autoActivo() {
		return
	}
	clave := motivo + "|" + p.Marca
	s.auto.mu.Lock()
	if s.auto.enviados == nil {
		s.auto.enviados = map[string]bool{}
	}
	if s.auto.enviados[clave] || len(s.auto.enviados) >= maxAutoPorSesion {
		s.auto.mu.Unlock()
		return
	}
	s.auto.enviados[clave] = true
	s.auto.mu.Unlock()

	if p.Pantalla == "" {
		p.Pantalla = motivo
	}
	prep, _ := s.montarInforme(p) // se monta ya: el registro sigue cambiando
	prep.Tipo = "automatico"
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		defer cancel()
		if err := s.enviador.Preparar(ctx, prep); err != nil {
			log.Printf("informe automático (%s): %v", motivo, err)
			return
		}
		r, err := s.enviador.Enviar(ctx, prep.ID, "Automático: "+motivo, "")
		switch {
		case err != nil:
			log.Printf("informe automático (%s): %v", motivo, err)
		case !r.OK:
			log.Printf("informe automático (%s): %s", motivo, r.Error)
		}
	}()
}

// informeTrasConectar decide si el resultado de /connect merece un informe automático.
func (s *Servidor) informeTrasConectar(marca, ip, clave string, res map[string]any) {
	p := peticionPreparar{Marca: marca, IP: ip, Clave: clave}
	switch {
	case res["ok"] == true:
		s.informeAuto("Conecta bien", p)
	case res["notready"] == true:
		s.informeAuto("Marca sin lectura integrada", p)
	case res["error"] != nil:
		p.Error, _ = res["error"].(string)
		s.informeAuto("No conecta", p)
	}
	// needcreds (falta la contraseña) y ap (es el punto de acceso) son pasos normales.
}

func (s *Servidor) informeAutoEstado(w http.ResponseWriter, _ *http.Request) {
	s.ok(w, map[string]any{"disponible": s.autoDisponible(), "activo": s.autoActivo()})
}

func (s *Servidor) informeAutoFijar(w http.ResponseWriter, r *http.Request) {
	var p struct{ Activo bool }
	leerJSON(r, &p)
	if !s.autoDisponible() {
		s.ok(w, map[string]any{"ok": false, "error": "no disponible"})
		return
	}
	if err := s.fijarAuto(p.Activo); err != nil {
		s.ok(w, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	s.ok(w, map[string]any{"ok": true, "disponible": true, "activo": s.autoActivo()})
}
