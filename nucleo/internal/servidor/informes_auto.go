package servidor

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"alinea/internal/lectura"
)

// Informes automáticos: cuando la app no reconoce una antena, no consigue conectar o entra en
// ella (y entonces dice si lee la señal o no hay enlace), manda sola un informe limpio (sin claves, cookies, IPs ni MACs), igual que el botón
// «Enviar informe». Están activados salvo que el usuario los desactive; la pantalla lo avisa.
// El mismo interruptor controla el aviso de uso anónimo (uso.go).

const (
	archivoInformesAuto = "informes-automaticos" // contiene «no» si el usuario los desactivó
	maxAutoPorSesion    = 3                      // el receptor admite 5 informes al día por red
)

type informesAuto struct {
	mu        sync.Mutex
	enviados  map[string]bool
	esperando map[string]bool // marcas con un informe «tras entrar» esperando a la primera lectura
}

// Tras entrar en la antena no se sabe aún si hay enlace: el informe espera a las primeras
// lecturas (como mucho esperaLectura) y dice lo que pasó. Antes se mandaba «Conecta bien» al
// entrar, aunque la antena no oyera a la otra, y el correo parecía un éxito.
var (
	esperaLectura = 20 * time.Second
	pasoLectura   = 250 * time.Millisecond
)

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
		s.informeTrasLeer(p)
	case res["notready"] == true:
		s.informeAuto("Marca sin lectura integrada", p)
	case res["error"] != nil:
		p.Error, _ = res["error"].(string)
		s.informeAuto("No conecta", p)
	}
	// needcreds (falta la contraseña) y ap (es el punto de acceso) son pasos normales.
}

// informeTrasLeer espera a que la antena dé una cifra o un aviso y manda el informe con lo que
// ha pasado de verdad. Una sola espera por marca a la vez (la app puede volver a entrar varias
// veces seguidas).
func (s *Servidor) informeTrasLeer(p peticionPreparar) {
	if !s.autoActivo() {
		return
	}
	s.auto.mu.Lock()
	if s.auto.esperando == nil {
		s.auto.esperando = map[string]bool{}
	}
	if s.auto.esperando[p.Marca] {
		s.auto.mu.Unlock()
		return
	}
	s.auto.esperando[p.Marca] = true
	s.auto.mu.Unlock()

	go func() {
		defer func() {
			s.auto.mu.Lock()
			delete(s.auto.esperando, p.Marca)
			s.auto.mu.Unlock()
		}()
		var valor *int
		aviso := ""
		for fin := time.Now().Add(esperaLectura); time.Now().Before(fin); time.Sleep(pasoLectura) {
			marca, ip, _, _ := s.medidor.Activa()
			if marca != p.Marca || ip != p.IP {
				break // se paró o se cambió de antena: no hay lectura de esta
			}
			if valor, aviso = s.medidor.Situacion(); valor != nil || aviso != "" {
				break
			}
		}
		p.Pantalla, p.Error = motivoTrasLeer(valor, aviso)
		s.informeAuto(p.Pantalla, p)
	}()
}

// motivoTrasLeer traduce lo que vio el medidor tras entrar a un motivo de informe y su detalle.
// Solo el primero es un éxito; los demás dicen en qué se quedó.
func motivoTrasLeer(valor *int, aviso string) (motivo, detalle string) {
	switch {
	case valor != nil:
		return "Conecta y lee la señal", fmt.Sprintf("%d dBm", *valor)
	case aviso == lectura.AvisoSinEnlace:
		return "Entra en la antena, pero no tiene enlace con la otra",
			"la antena contesta, pero no está enlazada: no oye a la otra (apagada, sin apuntar o con otra configuración)"
	case aviso == lectura.AvisoSinRespuesta:
		return "Entra en la antena, pero luego no responde", "las lecturas no obtienen respuesta de la antena"
	case aviso == lectura.AvisoLecturaNoValida:
		return "Hay enlace, pero la lectura no es válida", "la antena no da una cifra de señal que sirva"
	case aviso == lectura.AvisoEnlaceCortado:
		return "Entra en la antena, pero se corta el enlace", "la antena que mide deja de responder y la otra punta sí"
	}
	return "Entra en la antena, sin lectura todavía", "se dejó de medir antes de la primera lectura"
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
