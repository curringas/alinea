package nucleo

import (
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"

	"alinea/internal/sistema"
)

type plataformaFalsa struct{ guardado map[string]string }

func (plataformaFalsa) Nombre() string       { return "android" }
func (plataformaFalsa) IPLocal() string      { return "10.9.8.7" }
func (plataformaFalsa) TipoConexion() string { return "wifi" }
func (plataformaFalsa) SSID() string         { return "" }
func (p plataformaFalsa) GuardarCredencial(ip, datos string) error {
	p.guardado[ip] = datos
	return nil
}
func (p plataformaFalsa) LeerCredencial(ip string) string { return p.guardado[ip] }

func TestIniciar(t *testing.T) {
	p := plataformaFalsa{guardado: map[string]string{}}
	puerto, err := Iniciar(t.TempDir(), "9.9.9", p)
	if err != nil {
		t.Fatal(err)
	}
	defer Parar()
	if otro, _ := Iniciar(t.TempDir(), "9.9.9", p); otro != puerto {
		t.Fatalf("segundo Iniciar: puerto %d, esperaba %d", otro, puerto)
	}
	r, err := http.Get(fmt.Sprintf("http://127.0.0.1:%d/plataforma.js", puerto))
	if err != nil {
		t.Fatal(err)
	}
	b, _ := io.ReadAll(r.Body)
	r.Body.Close()
	if !strings.Contains(string(b), `"movil":true`) || !strings.Contains(string(b), `"sistema":"android"`) {
		t.Fatalf("plataforma.js = %s", b)
	}
	r, err = http.Get(fmt.Sprintf("http://127.0.0.1:%d/netstatus", puerto))
	if err != nil {
		t.Fatal(err)
	}
	b, _ = io.ReadAll(r.Body)
	r.Body.Close()
	if !strings.Contains(string(b), `"lan":"10.9.8.7"`) || !strings.Contains(string(b), `"kind":"wifi"`) {
		t.Fatalf("netstatus = %s", b)
	}
	// Contraseñas: van y vuelven por la plataforma en JSON.
	m := &movil{p: p}
	if err := m.GuardarCredencial("10.0.0.2", sistemaCred("admin", "x", "airos")); err != nil {
		t.Fatal(err)
	}
	c, err := m.LeerCredencial("10.0.0.2")
	if err != nil || c.User != "admin" || c.Pw != "x" || c.Firmware != "airos" {
		t.Fatalf("credencial = %+v, %v", c, err)
	}
	if _, err := m.LeerCredencial("10.0.0.3"); err == nil {
		t.Fatal("sin guardar debería dar error")
	}
}

func sistemaCred(u, p, f string) sistema.Credencial {
	return sistema.Credencial{User: u, Pw: p, Firmware: f}
}
