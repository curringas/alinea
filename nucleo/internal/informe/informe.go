package informe

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
	"time"

	"alinea/internal/recetas"
)

// URLPorDefecto del receptor de informes (alinea.palabrea.com, ver web-publica/api).
const URLPorDefecto = "https://alinea.palabrea.com/api"

const (
	tamRegistro   = 60
	maxTotalBytes = 2 << 20
)

// Registro guarda en memoria los últimos intercambios con antenas.
type Registro struct {
	mu  sync.Mutex
	buf []recetas.Intercambio
	max int
}

// NuevoRegistro crea un registro circular de n intercambios.
func NuevoRegistro(n int) *Registro { return &Registro{max: n} }

// Añadir guarda un intercambio.
func (r *Registro) Añadir(i recetas.Intercambio) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.buf = append(r.buf, i)
	if len(r.buf) > r.max {
		r.buf = r.buf[len(r.buf)-r.max:]
	}
}

// Copia devuelve los intercambios guardados.
func (r *Registro) Copia() []recetas.Intercambio {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]recetas.Intercambio(nil), r.buf...)
}

// Vaciar borra el registro.
func (r *Registro) Vaciar() {
	r.mu.Lock()
	r.buf = nil
	r.mu.Unlock()
}

// Limpiar aplica el limpiador a una lista de intercambios, con un tope de tamaño total.
func Limpiar(l *Limpiador, is []recetas.Intercambio) []recetas.Intercambio {
	out := make([]recetas.Intercambio, 0, len(is))
	total := 0
	for i := len(is) - 1; i >= 0; i-- { // de lo más reciente a lo más antiguo
		x := is[i]
		x.Objetivo = l.Texto(x.Objetivo)
		x.URL = l.Texto(x.URL)
		x.CabecerasPet = l.Cabeceras(x.CabecerasPet)
		x.CabecerasResp = l.Cabeceras(x.CabecerasResp)
		x.CuerpoPet = l.Texto(x.CuerpoPet)
		x.CuerpoResp = l.Texto(x.CuerpoResp)
		x.Error = l.Texto(x.Error)
		total += len(x.CuerpoPet) + len(x.CuerpoResp) + len(x.URL) + 200
		if total > maxTotalBytes {
			break
		}
		out = append(out, x)
	}
	for i, j := 0, len(out)-1; i < j; i, j = i+1, j-1 { // volver a orden cronológico
		out[i], out[j] = out[j], out[i]
	}
	return out
}

// Preparado es un informe listo para enseñar al usuario y enviar.
type Preparado struct {
	ID     string         `json:"id"`
	Tipo   string         `json:"tipo"` // "error" | "captura"
	Marca  string         `json:"marca"`
	Datos  map[string]any `json:"datos"`
	token  string
	pedido time.Time
}

// Enviador gestiona los informes preparados y su envío.
type Enviador struct {
	mu        sync.Mutex
	url       string
	cliente   *http.Client
	preparado map[string]*Preparado
}

// NuevoEnviador crea un enviador hacia la URL base del receptor.
func NuevoEnviador(url string) *Enviador {
	return &Enviador{url: url, cliente: &http.Client{Timeout: 30 * time.Second}, preparado: map[string]*Preparado{}}
}

// Preparar guarda el informe, pide un token al servidor y lo devuelve para enseñarlo.
// Sin internet devuelve error (la vista previa se puede enseñar igualmente).
func (e *Enviador) Preparar(ctx context.Context, p *Preparado) error {
	b := make([]byte, 6)
	_, _ = rand.Read(b)
	p.ID = hex.EncodeToString(b)
	e.mu.Lock()
	e.preparado[p.ID] = p
	e.mu.Unlock()
	tok, err := e.pedirToken(ctx)
	if err != nil {
		return err
	}
	p.token, p.pedido = tok, time.Now()
	return nil
}

func (e *Enviador) pedirToken(ctx context.Context) (string, error) {
	req, _ := http.NewRequestWithContext(ctx, http.MethodGet, e.url+"/token.php", nil)
	resp, err := e.cliente.Do(req)
	if err != nil {
		return "", errors.New("sin conexión a internet")
	}
	defer resp.Body.Close()
	var d struct {
		Token string `json:"token"`
	}
	if json.NewDecoder(io.LimitReader(resp.Body, 4096)).Decode(&d) != nil || d.Token == "" {
		return "", errors.New("el servidor de Alinea no responde bien")
	}
	return d.Token, nil
}

// Respuesta del receptor.
type Respuesta struct {
	OK    bool   `json:"ok"`
	ID    string `json:"id,omitempty"`
	Error string `json:"error,omitempty"`
}

// Enviar manda un informe preparado con el comentario y el correo opcionales.
func (e *Enviador) Enviar(ctx context.Context, id, comentario, email string) (*Respuesta, error) {
	e.mu.Lock()
	p := e.preparado[id]
	e.mu.Unlock()
	if p == nil {
		return nil, errors.New("informe no encontrado: vuelve a prepararlo")
	}
	if p.token == "" {
		tok, err := e.pedirToken(ctx)
		if err != nil {
			return nil, err
		}
		p.token, p.pedido = tok, time.Now()
	}
	if espera := 3500*time.Millisecond - time.Since(p.pedido); espera > 0 { // el servidor rechaza tokens de <3 s
		select {
		case <-time.After(espera):
		case <-ctx.Done():
			return nil, ctx.Err()
		}
	}
	cuerpo, _ := json.Marshal(map[string]any{"token": p.token, "tipo": p.Tipo, "marca": p.Marca,
		"comentario": comentario, "email": email, "datos": p.Datos})
	req, _ := http.NewRequestWithContext(ctx, http.MethodPost, e.url+"/informe.php", bytes.NewReader(cuerpo))
	req.Header.Set("Content-Type", "application/json")
	resp, err := e.cliente.Do(req)
	if err != nil {
		return nil, errors.New("sin conexión a internet")
	}
	defer resp.Body.Close()
	var r Respuesta
	if json.NewDecoder(io.LimitReader(resp.Body, 1<<16)).Decode(&r) != nil {
		return nil, fmt.Errorf("respuesta inesperada del servidor (%d)", resp.StatusCode)
	}
	if r.OK {
		e.mu.Lock()
		delete(e.preparado, id)
		e.mu.Unlock()
	} else {
		p.token = "" // se pedirá otro al reintentar
	}
	return &r, nil
}
