package recetas

import (
	"net/http"
	"strings"
	"time"
)

// Intercambio es una petición a la antena y su respuesta, para los informes de error.
// Se guarda solo en memoria y se limpia (contraseñas, cookies, IPs) antes de enviarse.
type Intercambio struct {
	Cuando        time.Time         `json:"cuando"`
	Objetivo      string            `json:"objetivo"`
	Metodo        string            `json:"metodo"`
	URL           string            `json:"url"`
	CabecerasPet  map[string]string `json:"cabeceras_peticion,omitempty"`
	CuerpoPet     string            `json:"cuerpo_peticion,omitempty"`
	Estado        int               `json:"estado,omitempty"`
	CabecerasResp map[string]string `json:"cabeceras_respuesta,omitempty"`
	CuerpoResp    string            `json:"cuerpo_respuesta,omitempty"`
	Error         string            `json:"error,omitempty"`
}

// Observador recibe cada intercambio (lo pone el paquete de informes). nil = no se registra.
var Observador func(Intercambio)

// MaxCuerpoRegistro: tamaño máximo de cada cuerpo guardado en el registro.
const MaxCuerpoRegistro = 64 * 1024

var cabecerasInteresantes = []string{"Content-Type", "Cookie", "Set-Cookie", "Authorization", "Location",
	"Server", "WWW-Authenticate", "X-Csrf-Id", "X-Requested-With", "Referer"}

// ResumenCabeceras extrae las cabeceras útiles para diagnosticar.
func ResumenCabeceras(h http.Header) map[string]string {
	m := map[string]string{}
	for _, k := range cabecerasInteresantes {
		if v := h.Values(k); len(v) > 0 {
			m[k] = strings.Join(v, " | ")
		}
	}
	for k, v := range h {
		if strings.HasPrefix(strings.ToLower(k), "x-") && len(v) > 0 {
			m[k] = strings.Join(v, " | ")
		}
	}
	if len(m) == 0 {
		return nil
	}
	return m
}

// Recortar deja un texto en n bytes como mucho.
func Recortar(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n] + "\n…[recortado]"
}

func registrar(objetivo string, req *http.Request, cuerpoPet string, r *respuesta, err error) {
	if Observador == nil {
		return
	}
	i := Intercambio{Cuando: time.Now(), Objetivo: objetivo, Metodo: req.Method, URL: req.URL.RequestURI(),
		CabecerasPet: ResumenCabeceras(req.Header), CuerpoPet: Recortar(cuerpoPet, MaxCuerpoRegistro)}
	if r != nil {
		i.Estado, i.CabecerasResp, i.CuerpoResp = r.estado, ResumenCabeceras(r.cabeceras), Recortar(r.cuerpo, MaxCuerpoRegistro)
	}
	if err != nil {
		i.Error = err.Error()
	}
	Observador(i)
}
