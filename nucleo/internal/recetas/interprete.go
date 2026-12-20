package recetas

import (
	"context"
	"crypto/md5"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/http/cookiejar"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// Errores que la interfaz distingue.
var (
	// ErrNoLista: la marca se reconoce pero su lectura aún no está integrada.
	ErrNoLista = errors.New("lectura de esta marca no integrada")
	// ErrSesionCaducada: hay que volver a entrar.
	ErrSesionCaducada = errors.New("sesión caducada")
	// ErrLecturaNoValida: la antena dice que está enlazada (Lectura.EnlaceSiContiene), pero no da
	// una cifra válida (positiva, fuera de rango o ninguna). No es una sesión caducada.
	ErrLecturaNoValida = errors.New("enlace activo, lectura de señal no válida")
	// ErrEsAP: se intentó leer en el punto de acceso.
	ErrEsAP = errors.New("es el punto de acceso")
)

// ErrAcceso es un fallo al entrar con un mensaje para el usuario.
type ErrAcceso struct{ Mensaje string }

func (e *ErrAcceso) Error() string { return e.Mensaje }

const (
	maxCuerpo       = 512 * 1024 // máximo leído de cada respuesta
	tiempoPeticion  = 6 * time.Second
	tiempoHuella    = 2 * time.Second
	maxCuerpoHuella = 32 * 1024
	maxSaltosHuella = 3
)

// Sesion es el estado tras entrar en una antena.
type Sesion struct {
	Objetivo string // IP (o IP:puerto en pruebas)
	Esquema  string
	Vars     map[string]string
	cliente  *http.Client
}

// nuevoCliente crea un cliente HTTP que solo puede hablar con el objetivo: rechaza las
// redirecciones a otro equipo y acepta certificados autofirmados (lo normal en antenas).
func nuevoCliente(objetivo string, timeout time.Duration) *http.Client {
	jar, _ := cookiejar.New(nil)
	return &http.Client{
		Timeout:   timeout,
		Jar:       jar,
		Transport: &transporteTolerante{timeout: timeout},
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if len(via) >= 5 {
				return errors.New("demasiadas redirecciones")
			}
			if req.URL.Host != objetivo {
				return fmt.Errorf("redirección a otro equipo (%s) bloqueada", req.URL.Host)
			}
			return nil
		},
	}
}

var reVar = regexp.MustCompile(`\$\{([a-zA-Z0-9_]+)\}`)

func sustituir(s string, vars map[string]string) string {
	return reVar.ReplaceAllStringFunc(s, func(m string) string {
		return vars[m[2:len(m)-1]]
	})
}

// respuesta simplificada.
type respuesta struct {
	estado    int
	cabeceras http.Header
	cuerpo    string
	url       string // URL final, tras redirecciones
}

// hacer ejecuta una petición contra el objetivo. La URL siempre se construye con el
// objetivo de la sesión: la receta solo aporta la ruta.
func hacer(ctx context.Context, cl *http.Client, esquema, objetivo string, p Peticion, vars map[string]string) (*respuesta, error) {
	ruta := sustituir(p.Ruta, vars)
	if !strings.HasPrefix(ruta, "/") || strings.HasPrefix(ruta, "//") {
		return nil, fmt.Errorf("ruta no válida en la receta: %q", p.Ruta)
	}
	u := &url.URL{Scheme: esquema, Host: objetivo}
	full := u.String() + ruta
	pu, err := url.Parse(full)
	if err != nil || pu.Host != objetivo {
		return nil, fmt.Errorf("ruta no válida en la receta: %q", p.Ruta)
	}
	metodo := strings.ToUpper(p.Metodo)
	if metodo == "" {
		metodo = http.MethodGet
	}
	var cuerpo io.Reader
	cuerpoTxt := ""
	tipo := ""
	switch {
	case p.Formulario != nil:
		f := url.Values{}
		for k, v := range p.Formulario {
			f.Set(k, sustituir(v, vars))
		}
		cuerpoTxt = f.Encode()
		tipo = "application/x-www-form-urlencoded"
	case p.CuerpoTexto != "":
		cuerpoTxt = sustituir(p.CuerpoTexto, vars)
		tipo = "application/x-www-form-urlencoded"
	}
	if cuerpoTxt != "" {
		cuerpo = strings.NewReader(cuerpoTxt)
	}
	req, err := http.NewRequestWithContext(ctx, metodo, full, cuerpo)
	if err != nil {
		return nil, err
	}
	if tipo != "" {
		req.Header.Set("Content-Type", tipo)
	}
	req.Header.Set("User-Agent", "Alinea")
	for k, v := range p.Cabeceras {
		if val := sustituir(v, vars); val != "" {
			req.Header.Set(k, val)
		}
	}
	if p.Cookie != "" {
		if c := sustituir(p.Cookie, vars); c != "" {
			req.Header.Set("Cookie", c)
		}
	}
	if p.Basica {
		req.SetBasicAuth(vars["usuario"], vars["clave"])
	}
	if req.Header.Get("Cookie") != "" && cl.Jar != nil {
		// La receta pone la cookie a mano: no añadir también las del tarro (se duplicarían
		// y algunos firmwares, como Gargoyle, invalidan la sesión).
		sinTarro := *cl
		sinTarro.Jar = nil
		cl = &sinTarro
	}
	resp, err := cl.Do(req)
	if err != nil {
		registrar(objetivo, req, cuerpoTxt, nil, err)
		return nil, err
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(io.LimitReader(resp.Body, maxCuerpo))
	defer func() {
		registrar(objetivo, req, cuerpoTxt, &respuesta{estado: resp.StatusCode, cabeceras: resp.Header, cuerpo: string(b)}, nil)
	}()
	final := full
	if resp.Request != nil && resp.Request.URL != nil {
		final = resp.Request.URL.String()
	}
	return &respuesta{estado: resp.StatusCode, cabeceras: resp.Header, cuerpo: string(b), url: final}, nil
}

// ----------------------------------------------------------------------------- huella

// Huella devuelve la receta que reconoce el panel web del objetivo, o nil.
// Prueba http y luego https. Si la respuesta no basta para reconocer la marca (muchas antenas
// contestan en «/» con una redirección vacía a la página de entrada o a https), sigue las
// redirecciones dentro del mismo equipo y prueba también el otro esquema.
func Huella(ctx context.Context, objetivo string, marcas []Receta) *Receta {
	cl := nuevoCliente(objetivo, tiempoHuella)
	cl.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	vistas := map[string]bool{}
	for _, esq := range []string{"http", "https"} {
		dir := esq + "://" + objetivo + "/"
		for salto := 0; salto <= maxSaltosHuella && dir != "" && !vistas[dir]; salto++ {
			vistas[dir] = true
			req, err := http.NewRequestWithContext(ctx, http.MethodGet, dir, nil)
			if err != nil {
				break
			}
			resp, err := cl.Do(req)
			if err != nil {
				break
			}
			b, _ := io.ReadAll(io.LimitReader(resp.Body, maxCuerpoHuella))
			resp.Body.Close()
			registrar(objetivo, req, "", &respuesta{estado: resp.StatusCode, cabeceras: resp.Header, cuerpo: string(b)}, nil)
			if r := ReconocerPanel(resp.Header, string(b), marcas); r != nil {
				return r
			}
			dir = redireccionMismoEquipo(req.URL, resp, objetivo)
		}
	}
	return nil
}

// redireccionMismoEquipo devuelve el destino de una redirección si es al mismo equipo, o "".
func redireccionMismoEquipo(base *url.URL, resp *http.Response, objetivo string) string {
	if resp.StatusCode < 300 || resp.StatusCode > 399 {
		return ""
	}
	loc, err := base.Parse(resp.Header.Get("Location"))
	if err != nil || resp.Header.Get("Location") == "" || loc.Host != objetivo {
		return ""
	}
	if loc.Scheme != "http" && loc.Scheme != "https" {
		return ""
	}
	return loc.String()
}

// ReconocerPanel aplica las reglas de huella a una respuesta ya obtenida.
func ReconocerPanel(h http.Header, cuerpo string, marcas []Receta) *Receta {
	txt := strings.ToLower(cuerpo)
	for i := range marcas {
		for _, r := range marcas[i].Huella {
			if cumpleRegla(r, h, txt) {
				return &marcas[i]
			}
		}
	}
	return nil
}

func cumpleRegla(r ReglaHuella, h http.Header, txt string) bool {
	if r.Cabecera == "" && len(r.CuerpoContiene) == 0 {
		return false
	}
	if r.Cabecera != "" {
		v := strings.ToLower(h.Get(r.Cabecera))
		if v == "" || !strings.Contains(v, strings.ToLower(r.CabeceraContiene)) {
			return false
		}
	}
	for _, c := range r.CuerpoContiene {
		if !strings.Contains(txt, strings.ToLower(c)) {
			return false
		}
	}
	return true
}

// ----------------------------------------------------------------------------- entrar

// Lista indica si la receta permite leer la señal con este intérprete.
func (r *Receta) Lista() bool {
	return r.Leer != nil && len(r.Entrar) > 0 && (r.Motor == "" || r.Motor == "recetas")
}

func (r *Receta) esquemas() []string {
	if len(r.Esquemas) > 0 {
		return r.Esquemas
	}
	return []string{"https", "http"}
}

// Entrar inicia sesión en la antena probando esquemas (fuera) y alternativas (dentro).
func Entrar(ctx context.Context, r *Receta, objetivo, usuario, clave string) (*Sesion, error) {
	if !r.Lista() {
		return nil, ErrNoLista
	}
	ultimo := error(&ErrAcceso{Mensaje: "No pude acceder a la antena"})
	for _, esq := range r.esquemas() {
		for _, alt := range r.Entrar {
			vars := map[string]string{"usuario": usuario, "clave": clave, "ip": objetivo}
			cl := nuevoCliente(objetivo, tiempoPeticion)
			err := ejecutarAlternativa(ctx, cl, esq, objetivo, alt, vars)
			if err == nil {
				for k, v := range alt.Fijar {
					vars[k] = v
				}
				return &Sesion{Objetivo: objetivo, Esquema: esq, Vars: vars, cliente: cl}, nil
			}
			if esDefinitivo(err) {
				return nil, err
			}
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			ultimo = err
		}
	}
	var ea *ErrAcceso
	if errors.As(ultimo, &ea) {
		return nil, ultimo
	}
	return nil, &ErrAcceso{Mensaje: "No pude acceder a la antena (usuario, contraseña o modelo no compatible)"}
}

type errDefinitivo struct{ ErrAcceso }

func esDefinitivo(err error) bool {
	var d *errDefinitivo
	return errors.As(err, &d)
}

func (e *errDefinitivo) Unwrap() error { return &e.ErrAcceso }

func ejecutarAlternativa(ctx context.Context, cl *http.Client, esq, objetivo string, alt Alternativa, vars map[string]string) error {
	for k, v := range alt.Fijar {
		vars[k] = v
	}
	for _, p := range alt.Pasos {
		if err := calcular(p.Calcular, vars); err != nil {
			return err
		}
		resp, err := hacer(ctx, cl, esq, objetivo, p.Peticion, vars)
		if err != nil {
			if p.Peticion.Opcional {
				continue
			}
			return err
		}
		for _, ec := range p.Errores {
			if coincideError(ec, resp) {
				return &errDefinitivo{ErrAcceso{Mensaje: ec.Mensaje}}
			}
		}
		if resp.estado >= 400 && !p.Peticion.Opcional {
			return fmt.Errorf("respuesta %d", resp.estado)
		}
		for nombre, ex := range p.Extraer {
			if v, ok := extraer(ex, resp); ok {
				vars[nombre] = v
			}
		}
		if p.Exigir != nil {
			if err := comprobar(*p.Exigir, resp, vars); err != nil {
				if p.Exigir.Mensaje != "" {
					return &errDefinitivo{ErrAcceso{Mensaje: p.Exigir.Mensaje}}
				}
				return err
			}
		}
	}
	return nil
}

// calcular aplica los cálculos de un paso. Solo transformaciones de texto: nada se ejecuta.
func calcular(cs []Calculo, vars map[string]string) error {
	for _, c := range cs {
		if c.Var == "" {
			return errors.New("cálculo sin variable")
		}
		t := sustituir(c.Texto, vars)
		switch c.Op {
		case "":
		case "md5":
			t = fmt.Sprintf("%x", md5.Sum([]byte(t)))
		case "md5_mayus":
			t = strings.ToUpper(fmt.Sprintf("%x", md5.Sum([]byte(t))))
		case "base64":
			t = base64.StdEncoding.EncodeToString([]byte(t))
		case "json":
			b, _ := json.Marshal(t)
			t = string(b[1 : len(b)-1])
		case "url":
			t = url.QueryEscape(t)
		default:
			return fmt.Errorf("operación desconocida %q", c.Op)
		}
		vars[c.Var] = t
	}
	return nil
}

func coincideError(ec ErrorConocido, r *respuesta) bool {
	if len(ec.Estados) == 0 && ec.CuerpoContiene == "" && ec.CuerpoRegex == "" {
		return false
	}
	if ec.CuerpoRegex != "" {
		if re, err := regexp.Compile(ec.CuerpoRegex); err != nil || !re.MatchString(r.cuerpo) {
			return false
		}
	}
	if len(ec.Estados) > 0 {
		ok := false
		for _, s := range ec.Estados {
			if s == r.estado {
				ok = true
			}
		}
		if !ok {
			return false
		}
	}
	return ec.CuerpoContiene == "" || strings.Contains(r.cuerpo, ec.CuerpoContiene)
}

func comprobar(e Exigencia, r *respuesta, vars map[string]string) error {
	for _, v := range e.Variables {
		if vars[v] == "" {
			return fmt.Errorf("falta %q en la respuesta", v)
		}
	}
	if e.CuerpoContiene != "" && !strings.Contains(r.cuerpo, e.CuerpoContiene) {
		return fmt.Errorf("la respuesta no contiene %q", e.CuerpoContiene)
	}
	if e.CuerpoRegex != "" {
		re, err := regexp.Compile(e.CuerpoRegex)
		if err != nil || !re.MatchString(r.cuerpo) {
			return errors.New("la respuesta no es la esperada")
		}
	}
	if e.JSONValido && !json.Valid([]byte(r.cuerpo)) {
		return errors.New("la respuesta no es JSON")
	}
	return nil
}

// ----------------------------------------------------------------------------- extraer

var rePares = regexp.MustCompile(`([A-Za-z]+)=([^;\s]+)`)

func extraer(ex Extractor, r *respuesta) (string, bool) {
	if len(ex.JSON) > 0 {
		var doc any
		if json.Unmarshal([]byte(r.cuerpo), &doc) == nil {
			for _, ruta := range ex.JSON {
				if v, ok := rutaJSON(doc, ruta); ok {
					return v, true
				}
			}
		}
	}
	for _, expr := range ex.Regex {
		re, err := regexp.Compile(expr)
		if err != nil {
			continue
		}
		m := re.FindStringSubmatch(r.cuerpo)
		if m == nil {
			continue
		}
		if len(m) > 1 {
			return m[1], true
		}
		return m[0], true
	}
	for _, expr := range ex.URL {
		if re, err := regexp.Compile(expr); err == nil {
			if m := re.FindStringSubmatch(r.url); m != nil {
				if len(m) > 1 {
					return m[1], true
				}
				return m[0], true
			}
		}
	}
	if ex.Cabecera != "" {
		if v := r.cabeceras.Get(ex.Cabecera); v != "" {
			return v, true
		}
	}
	if ex.Cookie != "" {
		for _, c := range (&http.Response{Header: r.cabeceras}).Cookies() {
			if c.Name == ex.Cookie && c.Value != "" {
				return c.Value, true
			}
		}
	}
	if ex.ParesCuerpo {
		var partes []string
		for _, m := range rePares.FindAllStringSubmatch(r.cuerpo, -1) {
			k := strings.ToLower(m[1])
			if k == "path" || k == "expires" || k == "domain" {
				continue
			}
			partes = append(partes, m[1]+"="+m[2])
		}
		if len(partes) > 0 {
			return strings.Join(partes, ";"), true
		}
	}
	return "", false
}

var reSegmento = regexp.MustCompile(`^([^\[\]]*)((?:\[\d+\])*)$`)
var reIndice = regexp.MustCompile(`\[(\d+)\]`)

// rutaJSON navega rutas tipo "a.b[0].c" o "[0].signal".
func rutaJSON(doc any, ruta string) (string, bool) {
	cur := doc
	for _, seg := range strings.Split(ruta, ".") {
		m := reSegmento.FindStringSubmatch(seg)
		if m == nil {
			return "", false
		}
		if m[1] != "" {
			obj, ok := cur.(map[string]any)
			if !ok {
				return "", false
			}
			if cur, ok = obj[m[1]]; !ok {
				return "", false
			}
		}
		for _, idx := range reIndice.FindAllStringSubmatch(m[2], -1) {
			n, _ := strconv.Atoi(idx[1])
			arr, ok := cur.([]any)
			if !ok || n >= len(arr) {
				return "", false
			}
			cur = arr[n]
		}
	}
	switch v := cur.(type) {
	case nil:
		return "", false
	case string:
		return v, v != ""
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64), true
	case bool:
		return "", false
	default:
		b, _ := json.Marshal(v)
		return string(b), true
	}
}

// ----------------------------------------------------------------------------- rol y lectura

// Rol devuelve RolEstacion, RolAP o "" si no se sabe.
func Rol(ctx context.Context, r *Receta, s *Sesion) string {
	if r.Rol == nil {
		return ""
	}
	resp, err := hacer(ctx, s.cliente, s.Esquema, s.Objetivo, r.Rol.Peticion, s.Vars)
	if err != nil || resp.estado >= 400 {
		return ""
	}
	v, ok := extraer(r.Rol.Valor, resp)
	if !ok {
		v = resp.cuerpo
	}
	v = strings.ToLower(v)
	for _, regla := range r.Rol.Reglas {
		if strings.Contains(v, strings.ToLower(regla.Contiene)) {
			return regla.Rol
		}
	}
	return ""
}

var reNumero = regexp.MustCompile(`-?\d+(?:\.\d+)?`)

// Leer devuelve la señal en dBm. nil sin error = no hay valor ahora mismo.
func Leer(ctx context.Context, r *Receta, s *Sesion) (*int, error) {
	if r.Leer == nil {
		return nil, ErrNoLista
	}
	l := r.Leer
	resp, err := hacer(ctx, s.cliente, s.Esquema, s.Objetivo, l.Peticion, s.Vars)
	if err != nil {
		return nil, err
	}
	if resp.estado == http.StatusUnauthorized || resp.estado == http.StatusForbidden {
		return nil, ErrSesionCaducada
	}
	if resp.estado >= 400 {
		return nil, fmt.Errorf("respuesta %d", resp.estado)
	}
	for _, c := range l.CaducaSiContiene {
		if strings.Contains(resp.cuerpo, c) {
			return nil, ErrSesionCaducada
		}
	}
	enlace := false
	for _, c := range l.EnlaceSiContiene {
		if strings.Contains(resp.cuerpo, c) {
			enlace = true
			break
		}
	}
	// sinCifra: no hay una cifra válida. Si la antena dice que está enlazada, es una lectura no
	// válida (no «sin enlace»); si no, no hay enlace.
	sinCifra := func() (*int, error) {
		if enlace {
			return nil, ErrLecturaNoValida
		}
		return nil, nil
	}
	txt, ok := extraer(l.Valor, resp)
	if !ok {
		return sinCifra()
	}
	num := reNumero.FindString(txt)
	if num == "" {
		return sinCifra()
	}
	f, err := strconv.ParseFloat(num, 64)
	if err != nil {
		return sinCifra()
	}
	if l.Divisor != 0 {
		f /= l.Divisor
	}
	v := int(math.Round(f))
	if v >= 0 {
		if l.PositivoCaduca && !enlace {
			return nil, ErrSesionCaducada
		}
		return sinCifra()
	}
	if len(l.Rango) == 2 && (v < l.Rango[0] || v > l.Rango[1]) {
		return sinCifra()
	}
	return &v, nil
}
