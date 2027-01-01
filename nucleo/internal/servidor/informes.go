package servidor

import (
	"bytes"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"time"

	"alinea/internal/informe"
	"alinea/internal/recetas"
)

type peticionPreparar struct {
	Tipo     string `json:"tipo"` // "error" | "captura"
	Pantalla string `json:"pantalla"`
	Error    string `json:"error"`
	Marca    string `json:"marca"`
	IP       string `json:"ip"`
	Clave    string `json:"clave"` // solo para reconocerla y quitarla; nunca se envía
}

func leerJSON(r *http.Request, v any) {
	b, _ := io.ReadAll(io.LimitReader(r.Body, 64<<10))
	_ = json.Unmarshal(b, v)
}

// montarInforme reúne el informe limpio (sin claves, cookies, IPs ni MACs) de lo último que
// ha pasado con las antenas.
func (s *Servidor) montarInforme(p peticionPreparar) (*informe.Preparado, int) {
	secretos := map[string]string{}
	if p.Clave != "" {
		secretos["CLAVE"] = p.Clave
	}
	marcaActiva, _, _, claveActiva := s.medidor.Activa()
	if claveActiva != "" && claveActiva != p.Clave {
		secretos["CLAVE_GUARDADA"] = claveActiva
	}
	marca := p.Marca
	if marca == "" {
		marca = marcaActiva
	}
	if rc := s.cfg.Catalogo.Receta(marca); rc != nil && rc.Fabrica.Clave != "" {
		if _, ya := secretos["CLAVE"]; !ya || secretos["CLAVE"] != rc.Fabrica.Clave {
			secretos["CLAVE_FABRICA"] = rc.Fabrica.Clave
		}
	}
	e := s.estadoRed()
	if e.SSID != nil && len(*e.SSID) >= 3 {
		secretos["WIFI"] = *e.SSID // el nombre de la Wi-Fi del usuario tampoco viaja
	}
	l := informe.NuevoLimpiador(secretos)

	var registro []recetas.Intercambio
	tipo := "error"
	if p.Tipo == "captura" {
		tipo = "captura"
		registro, _ = s.captura.Terminar()
	} else {
		registro = s.registro.Copia()
	}
	cat := s.cfg.Catalogo.Estado()
	datos := map[string]any{
		"version":  s.cfg.Version,
		"sistema":  s.cfg.Sistema.Nombre(),
		"catalogo": map[string]any{"version": cat.Version, "origen": cat.Origen},
		"resumen":  l.Texto(resumenInforme(p.Pantalla, p.Error)),
		"red":      map[string]any{"conexion": e.Kind, "comparte_wifi": e.Sharing},
		"registro": informe.Limpiar(l, registro),
	}
	return &informe.Preparado{Tipo: tipo, Marca: l.Texto(marca), Datos: datos}, len(registro)
}

// informePreparar monta el informe limpio, lo devuelve para enseñarlo y pide token.
func (s *Servidor) informePreparar(w http.ResponseWriter, r *http.Request) {
	var p peticionPreparar
	leerJSON(r, &p)
	prep, n := s.montarInforme(p)
	tipo, datos := prep.Tipo, prep.Datos
	ctx, cancel := context.WithTimeout(r.Context(), 15*time.Second)
	defer cancel()
	err := s.enviador.Preparar(ctx, prep)
	var buf bytes.Buffer
	enc := json.NewEncoder(&buf)
	enc.SetEscapeHTML(false) // que se lean los marcadores <CLAVE…>, <ip-1>…
	enc.SetIndent("", "  ")
	_ = enc.Encode(map[string]any{"tipo": tipo, "marca": prep.Marca, "datos": datos})
	vista := buf.Bytes()
	res := map[string]any{"ok": true, "id": prep.ID, "vista": string(vista), "peticiones": n}
	if err != nil {
		res["aviso"] = err.Error()
	}
	s.ok(w, res)
}

func (s *Servidor) informeEnviar(w http.ResponseWriter, r *http.Request) {
	var p struct{ ID, Comentario, Email string }
	leerJSON(r, &p)
	ctx, cancel := context.WithTimeout(r.Context(), 40*time.Second)
	defer cancel()
	resp, err := s.enviador.Enviar(ctx, p.ID, p.Comentario, p.Email)
	if err != nil {
		s.ok(w, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	s.ok(w, resp)
}

func (s *Servidor) capturaIniciar(w http.ResponseWriter, r *http.Request) {
	var p struct{ IP string }
	leerJSON(r, &p)
	u, err := s.captura.Iniciar(p.IP, s.cfg.Puerto+1)
	if err != nil {
		s.ok(w, map[string]any{"ok": false, "error": err.Error()})
		return
	}
	s.ok(w, map[string]any{"ok": true, "url": u})
}

func (s *Servidor) capturaEstado(w http.ResponseWriter, _ *http.Request) {
	activa, _, n, u := s.captura.Estado()
	s.ok(w, map[string]any{"activa": activa, "peticiones": n, "url": u})
}

// resumenInforme junta la pantalla y el error sin dejar «: » colgando si no hay error.
func resumenInforme(pantalla, err string) string {
	switch {
	case err == "":
		return pantalla
	case pantalla == "":
		return err
	}
	return pantalla + ": " + err
}
