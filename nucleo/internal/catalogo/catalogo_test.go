package catalogo

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func catalogoVersion(v int) []byte {
	return []byte(fmt.Sprintf(`{"formato":1,"version":%d,"fecha":"2027-01-01","marcas":[
	 {"id":"x","nombre":"X","huella":[{"cuerpo_contiene":["x"]}]}]}`, v))
}

// gestorConClave crea un gestor que confía en una clave de prueba.
func gestorConClave(t *testing.T, carpeta, url string) (*Gestor, ed25519.PrivateKey) {
	t.Helper()
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	g, err := Nuevo(carpeta, url)
	if err != nil {
		t.Fatal(err)
	}
	g.clave = pub
	return g, priv
}

func TestEmbebidoValido(t *testing.T) {
	g, err := Nuevo("", "")
	if err != nil {
		t.Fatal(err)
	}
	if e := g.Estado(); e.Origen != "embebido" || e.Marcas < 9 {
		t.Fatalf("estado: %+v", e)
	}
}

func TestVerificarFirma(t *testing.T) {
	pub, priv, _ := ed25519.GenerateKey(rand.Reader)
	datos := catalogoVersion(5)
	firma := Firmar(datos, priv)
	if _, err := Verificar(datos, []byte(firma), pub); err != nil {
		t.Fatalf("firma buena rechazada: %v", err)
	}
	manipulado := []byte(strings.Replace(string(datos), `"X"`, `"Y"`, 1))
	if _, err := Verificar(manipulado, []byte(firma), pub); err == nil {
		t.Fatal("catálogo manipulado aceptado")
	}
	_, otra, _ := ed25519.GenerateKey(rand.Reader)
	if _, err := Verificar(datos, []byte(Firmar(datos, otra)), pub); err == nil {
		t.Fatal("firma de otra clave aceptada")
	}
}

func TestFormatoMayorRechazado(t *testing.T) {
	if _, err := Analizar([]byte(`{"formato":99,"version":9,"marcas":[]}`)); err == nil {
		t.Fatal("formato mayor aceptado")
	}
}

func TestRecetaConFormatoMayorIgnorada(t *testing.T) {
	c, err := Analizar([]byte(`{"formato":1,"version":2,"marcas":[
	 {"id":"a","nombre":"A","huella":[{"cuerpo_contiene":["a"]}]},
	 {"id":"b","nombre":"B","formato":7,"huella":[{"cuerpo_contiene":["b"]}]}]}`))
	if err != nil {
		t.Fatal(err)
	}
	if len(c.Marcas) != 1 || c.Marcas[0].ID != "a" {
		t.Fatalf("marcas: %+v", c.Marcas)
	}
}

func TestValidarRutas(t *testing.T) {
	_, err := Analizar([]byte(`{"formato":1,"version":2,"marcas":[
	 {"id":"a","nombre":"A","huella":[{"cuerpo_contiene":["a"]}],
	  "entrar":[{"pasos":[{"peticion":{"ruta":"http://otro.equipo/x"}}]}],
	  "leer":{"peticion":{"ruta":"/s"},"valor":{}}}]}`))
	if err == nil {
		t.Fatal("ruta absoluta a otro equipo aceptada")
	}
}

func servidorCatalogo(datos []byte, firma string) *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/catalogo.json":
			_, _ = w.Write(datos)
		case "/catalogo.json.sig":
			fmt.Fprint(w, firma)
		default:
			http.NotFound(w, r)
		}
	}))
}

func TestActualizarDescargaFirmada(t *testing.T) {
	dir := t.TempDir()
	datos := catalogoVersion(50)
	var priv ed25519.PrivateKey
	srv := servidorCatalogo(datos, "")
	defer srv.Close()
	g, priv := gestorConClave(t, dir, srv.URL+"/catalogo.json")
	srv.Config.Handler = servidorCatalogo(datos, Firmar(datos, priv)).Config.Handler

	nuevo, err := g.ActualizarSiToca(context.Background(), true)
	if err != nil || !nuevo {
		t.Fatalf("nuevo=%v err=%v", nuevo, err)
	}
	if e := g.Estado(); e.Version != 50 || e.Origen != "descargado" {
		t.Fatalf("estado: %+v", e)
	}
	if _, err := os.Stat(filepath.Join(dir, "catalogo.json.sig")); err != nil {
		t.Fatal("no guardó el catálogo descargado")
	}
	// Sin forzar, no vuelve a comprobar en el mismo día.
	if nuevo, _ := g.ActualizarSiToca(context.Background(), false); nuevo {
		t.Fatal("comprobó dos veces el mismo día")
	}
}

func TestActualizarRechazaMalFirmado(t *testing.T) {
	dir := t.TempDir()
	datos := catalogoVersion(50)
	_, otra, _ := ed25519.GenerateKey(rand.Reader)
	srv := servidorCatalogo(datos, Firmar(datos, otra))
	defer srv.Close()
	g, _ := gestorConClave(t, dir, srv.URL+"/catalogo.json")
	if _, err := g.ActualizarSiToca(context.Background(), true); err == nil {
		t.Fatal("aceptó un catálogo mal firmado")
	}
	if g.Estado().Origen != "embebido" {
		t.Fatal("cambió de catálogo")
	}
}

func TestActualizarIgnoraVersionMenor(t *testing.T) {
	dir := t.TempDir()
	datos := catalogoVersion(1)
	srv := servidorCatalogo(datos, "")
	defer srv.Close()
	g, priv := gestorConClave(t, dir, srv.URL+"/catalogo.json")
	srv.Config.Handler = servidorCatalogo(datos, Firmar(datos, priv)).Config.Handler
	if nuevo, err := g.ActualizarSiToca(context.Background(), true); err != nil || nuevo {
		t.Fatalf("nuevo=%v err=%v", nuevo, err)
	}
}

func TestSinRedSigueConElEmbebido(t *testing.T) {
	g, _ := gestorConClave(t, t.TempDir(), "http://127.0.0.1:1/catalogo.json")
	if _, err := g.ActualizarSiToca(context.Background(), true); err == nil {
		t.Fatal("esperaba error de red")
	}
	if g.Estado().Origen != "embebido" || len(g.Actual().Marcas) < 9 {
		t.Fatal("perdió el catálogo embebido")
	}
}
