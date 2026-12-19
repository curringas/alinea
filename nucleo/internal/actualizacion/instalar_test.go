package actualizacion

import (
	"context"
	"crypto/ed25519"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

type web struct {
	json, sig string
	archivo   []byte
}

func publicar(t *testing.T, priv ed25519.PrivateKey, version string, archivo []byte, huella string) *web {
	t.Helper()
	if huella == "" {
		h := sha256.Sum256(archivo)
		huella = hex.EncodeToString(h[:])
	}
	j := fmt.Sprintf(`{"version":%q,"fecha":"2026-12-19","sistemas":{"darwin":{"archivo":"Alinea-Mac.zip","sha256":%q,"tam":%d}}}`,
		version, huella, len(archivo))
	return &web{json: j, sig: base64.StdEncoding.EncodeToString(ed25519.Sign(priv, []byte(j))), archivo: archivo}
}

func (w *web) servir(t *testing.T) string {
	srv := httptest.NewServer(http.HandlerFunc(func(rw http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/descargas/actualizacion.json":
			_, _ = rw.Write([]byte(w.json))
		case "/descargas/actualizacion.json.sig":
			_, _ = rw.Write([]byte(w.sig))
		case "/descargas/Alinea-Mac.zip":
			_, _ = rw.Write(w.archivo)
		default:
			http.NotFound(rw, r)
		}
	}))
	t.Cleanup(srv.Close)
	return srv.URL + "/descargas/actualizacion.json"
}

func instalador(t *testing.T, url string, pub ed25519.PublicKey) (*Instalador, *string) {
	in := NuevoInstalador(url, "0.2.12", base64.StdEncoding.EncodeToString(pub))
	in.sistema = "darwin"
	in.puede = func() error { return nil }
	var instalado string
	in.instalar = func(ruta string) error {
		b, _ := os.ReadFile(ruta)
		instalado = string(b)
		return nil
	}
	return in, &instalado
}

func claves(t *testing.T) (ed25519.PublicKey, ed25519.PrivateKey) {
	pub, priv, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	return pub, priv
}

func TestActualizaConFirmaYHuellaCorrectas(t *testing.T) {
	pub, priv := claves(t)
	url := publicar(t, priv, "0.2.13", []byte("app nueva"), "").servir(t)
	in, instalado := instalador(t, url, pub)
	if !in.Disponible() {
		t.Fatal("debería estar disponible")
	}
	if err := in.Actualizar(context.Background()); err != nil {
		t.Fatal(err)
	}
	if *instalado != "app nueva" {
		t.Fatalf("ha instalado %q", *instalado)
	}
	if e := in.Estado(); e.Fase != FaseInstalando || e.Version != "0.2.13" {
		t.Fatalf("estado %+v", e)
	}
}

func TestNoInstalaSinFirmaValida(t *testing.T) {
	pub, _ := claves(t)
	_, otra := claves(t) // firmado con otra clave
	url := publicar(t, otra, "0.2.13", []byte("app nueva"), "").servir(t)
	in, instalado := instalador(t, url, pub)
	if err := in.Actualizar(context.Background()); err == nil || !strings.Contains(err.Error(), "firma") {
		t.Fatalf("error = %v", err)
	}
	if *instalado != "" {
		t.Fatal("ha instalado algo sin firma válida")
	}
}

func TestNoInstalaSiLaDescargaNoCoincide(t *testing.T) {
	pub, priv := claves(t)
	w := publicar(t, priv, "0.2.13", []byte("app nueva"), "")
	w.archivo = []byte("app cambiada") // el archivo del servidor no es el firmado
	in, instalado := instalador(t, w.servir(t), pub)
	if err := in.Actualizar(context.Background()); err == nil || !strings.Contains(err.Error(), "no coincide") {
		t.Fatalf("error = %v", err)
	}
	if *instalado != "" {
		t.Fatal("ha instalado una descarga que no coincide")
	}
}

func TestNoInstalaUnaVersionQueNoEsMasNueva(t *testing.T) {
	pub, priv := claves(t)
	url := publicar(t, priv, "0.2.12", []byte("misma"), "").servir(t)
	in, instalado := instalador(t, url, pub)
	if err := in.Actualizar(context.Background()); err == nil || *instalado != "" {
		t.Fatalf("no debería instalar la misma versión (err=%v)", err)
	}
}

func TestURLDesdeVersion(t *testing.T) {
	if u := URLDesdeVersion("https://x/descargas/version.json"); u != "https://x/descargas/actualizacion.json" {
		t.Fatal(u)
	}
}

func TestDentroDeDistingueInstalacionYPortable(t *testing.T) {
	pf := []string{`C:\Program Files`, `C:\Program Files (x86)`}
	casos := map[string]bool{
		`C:\Program Files\Alinea\Alinea.exe`:       true,
		`c:\program files\alinea\Alinea.exe`:       true,
		`C:\Users\ana\Downloads\Alinea\Alinea.exe`: false,
		`C:\Program Files Extra\Alinea\Alinea.exe`: false,
		`D:\Alinea.exe`: false,
	}
	for ruta, quiero := range casos {
		if dentroDe(ruta, pf...) != quiero {
			t.Errorf("dentroDe(%q) = %v, quiero %v", ruta, !quiero, quiero)
		}
	}
}
