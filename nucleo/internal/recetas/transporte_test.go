package recetas

import (
	"bufio"
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// Respuesta real de una Todaair/Gargoyle (httpd_gargoyle/1.0): mete una segunda línea de
// estado entre las cabeceras. El cliente estándar de Go la rechaza; Python la tolera.
const respuestaGargoyle = "HTTP/1.0 302 Found\r\nServer: httpd_gargoyle/1.0 14mar2008\r\n" +
	"Date: Sun, 06 Dec 2026 18:59:28 GMT\r\nHTTP/1.1 301 Moved Permanently\nLocation: login.sh\n\n<html>login</html>"

func servidorCrudo(t *testing.T, resp string) string {
	t.Helper()
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { ln.Close() })
	go func() {
		for {
			c, err := ln.Accept()
			if err != nil {
				return
			}
			go func(c net.Conn) {
				defer c.Close()
				br := bufio.NewReader(c)
				for {
					l, err := br.ReadString('\n')
					if err != nil || strings.TrimSpace(l) == "" {
						break
					}
				}
				_, _ = c.Write([]byte(resp))
			}(c)
		}
	}()
	return ln.Addr().String()
}

func TestHuellaToleraCabecerasMalFormadas(t *testing.T) {
	obj := servidorCrudo(t, respuestaGargoyle)
	marcas := []Receta{{ID: "gargoyle", Nombre: "G", Huella: []ReglaHuella{{Cabecera: "Server", CabeceraContiene: "gargoyle"}}}}
	if r := Huella(context.Background(), obj, marcas); r == nil {
		t.Fatal("no reconoce la Gargoyle con cabeceras mal formadas")
	}
}

func TestTransporteLeeCuerpoYCabeceras(t *testing.T) {
	obj := servidorCrudo(t, respuestaGargoyle)
	cl := nuevoCliente(obj, tiempoPeticion)
	cl.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := cl.Get("http://" + obj + "/")
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != 302 || resp.Header.Get("Location") != "login.sh" {
		t.Fatalf("estado=%d location=%q", resp.StatusCode, resp.Header.Get("Location"))
	}
}

// Como una airOS: «/» devuelve una redirección sin cuerpo a la página de entrada, que es la
// que deja ver la marca.
func TestHuellaSigueRedireccionEnElMismoEquipo(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			http.Redirect(w, r, "/login.cgi?uri=/", http.StatusFound)
			return
		}
		_, _ = w.Write([]byte(`<html><title>Login</title><img src="/images/airos_logo.png"></html>`))
	}))
	defer srv.Close()
	obj := strings.TrimPrefix(srv.URL, "http://")
	marcas := []Receta{{ID: "airos", Nombre: "U", Huella: []ReglaHuella{{CuerpoContiene: []string{"airos"}}}}}
	if r := Huella(context.Background(), obj, marcas); r == nil || r.ID != "airos" {
		t.Fatal("no sigue la redirección hasta la página de entrada")
	}
}

func TestHuellaNoSigueRedireccionAOtroEquipo(t *testing.T) {
	otro := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte("airos"))
	}))
	defer otro.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, otro.URL+"/", http.StatusFound)
	}))
	defer srv.Close()
	obj := strings.TrimPrefix(srv.URL, "http://")
	marcas := []Receta{{ID: "airos", Nombre: "U", Huella: []ReglaHuella{{CuerpoContiene: []string{"airos"}}}}}
	if r := Huella(context.Background(), obj, marcas); r != nil {
		t.Fatal("ha seguido una redirección a otro equipo")
	}
}
