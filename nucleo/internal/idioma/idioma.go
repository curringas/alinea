// Package idioma traduce la interfaz al inglés. El texto original (español) está en las propias
// páginas; las traducciones, en diccionarios por archivo (en/<archivo>.json: {"español": "inglés"}).
// Al servir una página en inglés se sustituye cada frase por su traducción (la más larga primero;
// los espacios y saltos de línea dentro de una frase no cuentan). Los mensajes del núcleo que llegan
// a la pantalla (errores, textos de las respuestas JSON) van en en/mensajes.json y admiten %s y %d.
package idioma

import (
	"bytes"
	"embed"
	"encoding/json"
	"fmt"
	"net/http"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// Idiomas de la interfaz.
const (
	ES = "es"
	EN = "en"
)

// Cookie con el idioma elegido a mano en la app (enlace «English» / «Español»).
const Cookie = "alinea_idioma"

//go:embed en/*.json
var diccionarios embed.FS

// Detectar elige el idioma de una petición: el elegido a mano (cookie) y, si no, el del aparato
// (Accept-Language). Español para es, ca, gl y eu; inglés para el resto. Sin cabecera, español.
func Detectar(r *http.Request) string {
	if c, err := r.Cookie(Cookie); err == nil && (c.Value == ES || c.Value == EN) {
		return c.Value
	}
	return DeCabecera(r.Header.Get("Accept-Language"))
}

// DeCabecera interpreta una cabecera Accept-Language («fr-FR,es;q=0.8,en;q=0.5»).
func DeCabecera(h string) string {
	if strings.TrimSpace(h) == "" {
		return ES
	}
	type pref struct {
		tag string
		q   float64
		i   int
	}
	var ps []pref
	for i, parte := range strings.Split(h, ",") {
		tag, q := strings.TrimSpace(parte), 1.0
		if j := strings.Index(tag, ";"); j >= 0 {
			if _, err := fmt.Sscanf(strings.TrimSpace(tag[j+1:]), "q=%g", &q); err != nil {
				q = 1
			}
			tag = strings.TrimSpace(tag[:j])
		}
		ps = append(ps, pref{strings.ToLower(tag), q, i})
	}
	sort.SliceStable(ps, func(a, b int) bool { return ps[a].q > ps[b].q })
	for _, p := range ps {
		if p.q <= 0 {
			continue
		}
		primario := strings.SplitN(strings.SplitN(p.tag, "-", 2)[0], "_", 2)[0]
		switch primario {
		case "es", "ca", "gl", "eu":
			return ES
		case "en":
			return EN
		}
	}
	return EN
}

// regla: una frase y su traducción, ya compilada.
type regla struct {
	re, ancla *regexp.Regexp // ancla: la frase entera (para T)
	por       string
}

var (
	mu     sync.Mutex
	reglas = map[string][]regla{} // por diccionario
	cache  = map[string][]byte{}  // páginas ya traducidas
	dics   = map[string]map[string]string{}
)

// cargar compila un diccionario (en/<nombre>.json). Un diccionario que no existe no traduce nada.
func cargar(nombre string, conHuecos bool) []regla {
	if r, ok := reglas[nombre]; ok {
		return r
	}
	var d map[string]string
	if b, err := diccionarios.ReadFile("en/" + nombre + ".json"); err == nil {
		if err := json.Unmarshal(b, &d); err != nil {
			panic(fmt.Sprintf("idioma: en/%s.json no es JSON válido: %v", nombre, err))
		}
	}
	claves := make([]string, 0, len(d))
	for k := range d {
		claves = append(claves, k)
	}
	sort.Slice(claves, func(a, b int) bool {
		if len(claves[a]) != len(claves[b]) {
			return len(claves[a]) > len(claves[b])
		}
		return claves[a] < claves[b]
	})
	rs := make([]regla, 0, len(claves))
	for _, k := range claves {
		re, por := compilar(k, d[k], conHuecos)
		rs = append(rs, regla{re, regexp.MustCompile(`^(?:` + re.String() + `)$`), por})
	}
	reglas[nombre] = rs
	return rs
}

var (
	reEspacios = regexp.MustCompile(`\s+`)
	reHueco    = regexp.MustCompile(`%[sd]`)
)

// compilar convierte una frase en una expresión que admite cualquier espacio en blanco donde la
// frase tiene espacios; con huecos, %s y %d recogen el valor y la traducción los repone en orden.
func compilar(es, en string, conHuecos bool) (*regexp.Regexp, string) {
	trozos := []string{}
	n := 0
	piezas := []string{es}
	if conHuecos {
		piezas = reHueco.Split(es, -1)
	}
	huecos := reHueco.FindAllString(es, -1)
	for i, p := range piezas {
		palabras := reEspacios.Split(p, -1)
		for j := range palabras {
			palabras[j] = regexp.QuoteMeta(palabras[j])
		}
		trozos = append(trozos, strings.Join(palabras, `\s+`))
		if conHuecos && i < len(huecos) {
			if huecos[i] == "%d" {
				trozos = append(trozos, `(-?\d+)`)
			} else {
				trozos = append(trozos, `(.*?)`)
			}
		}
	}
	por := strings.ReplaceAll(en, "$", "$$")
	if conHuecos {
		por = reHueco.ReplaceAllStringFunc(por, func(string) string { n++; return fmt.Sprintf("${%d}", n) })
	}
	return regexp.MustCompile(strings.Join(trozos, "")), por
}

func aplicar(rs []regla, b []byte) []byte {
	for _, r := range rs {
		b = r.re.ReplaceAll(b, []byte(r.por))
	}
	return b
}

// Pagina devuelve un archivo de la interfaz (página, script) en el idioma pedido.
func Pagina(lang, archivo string, b []byte) []byte {
	if lang != EN {
		return b
	}
	mu.Lock()
	defer mu.Unlock()
	if t, ok := cache[archivo]; ok {
		return t
	}
	t := aplicar(cargar(archivo, false), bytes.Clone(b))
	cache[archivo] = t
	return t
}

// Mensajes traduce los textos del núcleo que van dentro de una respuesta (JSON o HTML generado).
func Mensajes(lang string, b []byte) []byte {
	if lang != EN {
		return b
	}
	mu.Lock()
	rs := cargar("mensajes", true)
	mu.Unlock()
	return aplicar(rs, b)
}

// T traduce un mensaje del núcleo y, con argumentos, lo formatea (fmt.Sprintf) después.
func T(lang, s string, args ...any) string {
	if lang == EN {
		if en, ok := Diccionario("mensajes")[s]; ok { // la frase tal cual (con %s y %d sin rellenar)
			s = en
		} else {
			s = traducirEntera(s)
		}
	}
	if len(args) > 0 {
		return fmt.Sprintf(s, args...)
	}
	return s
}

// traducirEntera traduce un mensaje ya formateado (con los valores puestos) si es una frase entera.
func traducirEntera(s string) string {
	{
		mu.Lock()
		d := cargar("mensajes", true)
		mu.Unlock()
		for _, r := range d {
			if r.ancla.MatchString(s) {
				return r.ancla.ReplaceAllString(s, r.por)
			}
		}
	}
	return s
}

// Diccionario devuelve las frases de un diccionario (para las pruebas).
func Diccionario(nombre string) map[string]string {
	mu.Lock()
	defer mu.Unlock()
	if d, ok := dics[nombre]; ok {
		return d
	}
	var d map[string]string
	if b, err := diccionarios.ReadFile("en/" + nombre + ".json"); err == nil {
		_ = json.Unmarshal(b, &d)
	}
	dics[nombre] = d
	return d
}
