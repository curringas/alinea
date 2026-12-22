package idioma

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"alinea/web"
)

// Archivos de la interfaz que se traducen (deben tener su en/<archivo>.json).
var traducibles = []string{"asistente.html", "medir.html", "movil.html", "medicion.js", "informe.js"}

func TestDeCabecera(t *testing.T) {
	casos := map[string]string{
		"":                         ES,
		"es-ES,es;q=0.9":           ES,
		"ca-ES":                    ES,
		"en-US,en;q=0.9":           EN,
		"fr-FR,es;q=0.8,en;q=0.5":  ES,
		"fr-FR,en;q=0.8,es;q=0.5":  EN,
		"de-DE":                    EN,
		"en;q=0.3,es;q=0.9":        ES,
		"pt-BR,pt;q=0.9":           EN,
		"es_ES":                    ES,
		"en-GB;q=0.5, es-MX;q=0.0": EN,
	}
	for h, want := range casos {
		if got := DeCabecera(h); got != want {
			t.Errorf("DeCabecera(%q) = %q, quiero %q", h, got, want)
		}
	}
}

func TestDetectarCookie(t *testing.T) {
	r := httptest.NewRequest("GET", "/", nil)
	r.Header.Set("Accept-Language", "en-US")
	r.Header.Set("Cookie", Cookie+"=es")
	if Detectar(r) != ES {
		t.Fatal("la cookie debe mandar sobre el idioma del aparato")
	}
}

func TestHuecos(t *testing.T) {
	if got := T(EN, "la web de Alinea no responde bien (%d)", 503); !strings.Contains(got, "503") || strings.Contains(got, "responde") {
		t.Errorf("T con hueco: %q", got)
	}
	if got := string(Mensajes(EN, []byte(`{"error":"la web de Alinea no responde bien (502)"}`))); strings.Contains(got, "responde") || !strings.Contains(got, "502") {
		t.Errorf("Mensajes con hueco: %q", got)
	}
	if got := T(ES, "hola %s", "x"); got != "hola x" {
		t.Errorf("T en español: %q", got)
	}
}

// Cada frase del diccionario tiene que estar en su archivo: si se cambia el texto original y no
// la clave, la traducción deja de aplicarse sin avisar.
func TestFrasesExisten(t *testing.T) {
	for _, f := range traducibles {
		b, err := web.Archivos.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		d := Diccionario(f)
		if len(d) == 0 {
			t.Errorf("%s: falta en/%s.json", f, f)
		}
		for es, en := range d {
			re, _ := compilar(es, en, false)
			if !re.Match(b) {
				t.Errorf("%s: la frase ya no está en el archivo: %q", f, es)
			}
		}
	}
}

// Las traducciones van dentro de cadenas de JavaScript y atributos: sin comillas rectas nuevas
// (usar ’ “ ”), o se rompe el código.
func TestComillas(t *testing.T) {
	for _, f := range append(traducibles, "mensajes") {
		for es, en := range Diccionario(f) {
			for _, q := range []string{"'", `"`, "`"} {
				if strings.Count(en, q) != strings.Count(es, q) {
					t.Errorf("%s: comillas %s distintas en la traducción de %q: %q", f, q, es, en)
				}
			}
			if strings.TrimSpace(en) == "" {
				t.Errorf("%s: traducción vacía de %q", f, es)
			}
		}
	}
}

// Los mensajes se aplican a respuestas JSON enteras: nada de frases de una sola palabra, que
// podrían cambiar datos (nombres de antenas, de redes…).
func TestMensajesLargos(t *testing.T) {
	for es := range Diccionario("mensajes") {
		if !strings.ContainsAny(strings.TrimSpace(es), " ") {
			t.Errorf("mensajes: frase de una sola palabra: %q", es)
		}
	}
}

var (
	reComHTML  = regexp.MustCompile(`(?s)<!--.*?-->`)
	reComBlq   = regexp.MustCompile(`(?s)/\*.*?\*/`)
	reComLinea = regexp.MustCompile(`(?m)(^|[\s;{}(),])//[^\n]*`)
	reEstilo   = regexp.MustCompile(`(?s)<style>.*?</style>`)
	reAcento   = regexp.MustCompile(`[áéíóúñÁÉÍÓÚÑ¿¡]`)
	reCadena   = regexp.MustCompile(`'(?:[^'\\\n]|\\.)*'|"(?:[^"\\\n]|\\.)*"|>[^<>]+<`)
	reEtiqueta = regexp.MustCompile(`<[^>]*>?`)
	rePalabra  = regexp.MustCompile(`\p{L}+`)
)

// Palabras corrientes del español que no existen en inglés: si quedan en un texto, falta traducirlo.
var palabrasES = map[string]bool{}

func init() {
	for _, p := range strings.Fields(`de del la las los el una unos unas para por con sin que tu tus su sus esta este estas estos
		ese esa eso aquí ahí cuando como pero más muy ya hay ver otra otro otras otros antena antenas señal enlace
		ordenador móvil movil contraseña usuario marca marcas ayuda buscar busca medir mide medición cerrar continuar
		conectar conectando reintentar volver enviar informe empezar iniciar pausar pausa seguir mejor peor sonido
		voz pitido pitidos wifi también solo puedes pulsa abre escribe prueba probar está están es son tiene
		dirección fábrica panel ninguna ningún nada algo todo todos todas cada ahora antes después luego hasta
		desde entre sobre bien mal alta baja floja justa buena excelente actualizar versión nueva descargar`) {
		palabrasES[p] = true
	}
}

// restos devuelve las líneas de un archivo traducido que aún parecen tener texto en español.
func restos(s string) []string {
	s = reEstilo.ReplaceAllString(s, "")
	s = reComHTML.ReplaceAllString(s, "")
	s = reComBlq.ReplaceAllString(s, "")
	s = reComLinea.ReplaceAllString(s, "$1")
	var out []string
	for _, l := range strings.Split(s, "\n") {
		malo := ""
		for _, c := range reCadena.FindAllString(l, -1) {
			txt := reEtiqueta.ReplaceAllString(c[1:len(c)-1], " ")
			if reAcento.MatchString(txt) {
				malo = txt
				break
			}
			for _, w := range rePalabra.FindAllString(txt, -1) {
				if palabrasES[strings.ToLower(w)] {
					malo = txt
					break
				}
			}
			if malo != "" {
				break
			}
		}
		if malo == "" && reAcento.MatchString(reCadena.ReplaceAllString(l, "")) {
			malo = l
		}
		if malo != "" && !permitido(malo) {
			out = append(out, strings.TrimSpace(malo))
		}
	}
	return out
}

// permitidos: textos que dan positivo pero no son español visible (nombres de clases, rutas…).
var permitidos = []string{
	"/informe", "/medir", "/actualizar", "/captura/iniciar", // rutas del núcleo
	"inf-mal",                                                                // clase CSS
	"/iconos.svg#", "/signal?origen=", "/medicion/pausa?pausado=", ".marca2", // medir, movil, medicion
	"panel med", "panel mov", "panel instr", "btn empezar", // clases CSS (medir, movil)
}

// permitidosExactos: textos que dan positivo solo si son la cadena entera (iconos, valores de código).
var permitidosExactos = []string{
	"Español",        // el enlace «Español» del pie (su atributo lang=es va en la misma etiqueta)
	"wifi", "antena", // ico('wifi'), ico('antena')
	" mide",                                           // clase CSS de la antena que mide
	"es",                                              // valor de la cookie de idioma
	"con", "pausa", "sonido", "iniciar", "sin_enlace", // ids, iconos, clases y avisos (medir, movil)
}

func permitido(s string) bool {
	for _, p := range permitidosExactos {
		if s == p {
			return true
		}
	}
	for _, p := range permitidos {
		if strings.Contains(s, p) {
			return true
		}
	}
	return false
}

// Lo que se sirve en inglés no debe dejar texto en español a la vista.
func TestSinRestosDeEspañol(t *testing.T) {
	for _, f := range traducibles {
		b, _ := web.Archivos.ReadFile(f)
		cache = map[string][]byte{}
		r := restos(string(Pagina(EN, f, b)))
		for _, l := range r {
			t.Errorf("%s: sin traducir: %s", f, l)
		}
	}
}

// ALINEA_EXPORTAR_EN=<carpeta>: guarda las páginas en inglés para comprobar su JavaScript.
func TestExportar(t *testing.T) {
	dir := os.Getenv("ALINEA_EXPORTAR_EN")
	if dir == "" {
		t.Skip()
	}
	for _, f := range traducibles {
		b, _ := web.Archivos.ReadFile(f)
		if err := os.WriteFile(filepath.Join(dir, f), Pagina(EN, f, b), 0o644); err != nil {
			t.Fatal(err)
		}
	}
}
