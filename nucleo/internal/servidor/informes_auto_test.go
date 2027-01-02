package servidor

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"alinea/internal/catalogo"
	"alinea/internal/lectura"
)

// receptorFalso hace de alinea.palabrea.com/api y guarda los informes que le llegan.
type receptorFalso struct {
	mu        sync.Mutex
	recibidos []map[string]any
}

func (rf *receptorFalso) servir(t *testing.T) *httptest.Server {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Path {
		case "/token.php":
			_, _ = w.Write([]byte(`{"token":"t"}`))
		case "/informe.php":
			var d map[string]any
			b, _ := io.ReadAll(r.Body)
			_ = json.Unmarshal(b, &d)
			rf.mu.Lock()
			rf.recibidos = append(rf.recibidos, d)
			rf.mu.Unlock()
			_, _ = w.Write([]byte(`{"ok":true,"id":"x"}`))
		}
	}))
	t.Cleanup(srv.Close)
	return srv
}

func (rf *receptorFalso) cuantos() int {
	rf.mu.Lock()
	defer rf.mu.Unlock()
	return len(rf.recibidos)
}

func nuevoConInformes(t *testing.T, url, carpeta string) *httptest.Server {
	t.Helper()
	return nuevoConInformesHosts(t, url, carpeta, nil)
}

func nuevoConInformesHosts(t *testing.T, url, carpeta string, hosts []string) *httptest.Server {
	t.Helper()
	cat, err := catalogo.Nuevo("", "")
	if err != nil {
		t.Fatal(err)
	}
	s, err := Nuevo(Config{Puerto: 8101, Version: "test", Catalogo: cat, Sistema: sisFalso{},
		IPLocal: func() string { return "10.9.8.7" }, Hosts: func() []string { return hosts },
		URLInformes: url, Carpeta: carpeta})
	if err != nil {
		t.Fatal(err)
	}
	srv := httptest.NewServer(s.Handler())
	t.Cleanup(srv.Close)
	return srv
}

func esperar(t *testing.T, cond func() bool) bool {
	t.Helper()
	for fin := time.Now().Add(10 * time.Second); time.Now().Before(fin); time.Sleep(100 * time.Millisecond) {
		if cond() {
			return true
		}
	}
	return false
}

func TestInformeAutomaticoAlNoEncontrarAntenas(t *testing.T) {
	rf := &receptorFalso{}
	app := nuevoConInformes(t, rf.servir(t).URL, t.TempDir())
	// sin direcciones que probar (móvil sin Wi-Fi ni cable): no se busca y se dice
	if r := get(t, app.URL+"/analyze"); !strings.Contains(r, `"no_network":true`) {
		t.Fatalf("sin red local, /analyze no lo dice: %s", r)
	}
	if !esperar(t, func() bool { return rf.cuantos() == 1 }) {
		t.Fatal("no ha llegado el informe automático")
	}
	d := rf.recibidos[0]
	if d["tipo"] != "automatico" || !strings.HasPrefix(d["comentario"].(string), "Automático: No encuentra antenas") {
		t.Fatalf("informe inesperado: tipo=%v comentario=%v", d["tipo"], d["comentario"])
	}
	if r := fmt.Sprint(d["datos"].(map[string]any)["resumen"]); !strings.Contains(r, "sin red local en la que buscar") {
		t.Fatalf("resumen sin el motivo: %q", r)
	}
	// el mismo motivo no se repite en la misma sesión
	get(t, app.URL+"/analyze")
	time.Sleep(4500 * time.Millisecond)
	if n := rf.cuantos(); n != 1 {
		t.Fatalf("se ha repetido el informe: %d", n)
	}
}

// Con red local, el resumen dice cuántos equipos respondieron, para distinguir «nadie responde»
// de «marca desconocida».
func TestInformeAutomaticoCuentaEquipos(t *testing.T) {
	rf := &receptorFalso{}
	app := nuevoConInformesHosts(t, rf.servir(t).URL, t.TempDir(), []string{"192.0.2.77"}) // no existe
	if r := get(t, app.URL+"/analyze"); strings.Contains(r, "no_network") {
		t.Fatalf("con red local no debe decir que no hay red: %s", r)
	}
	if !esperar(t, func() bool { return rf.cuantos() == 1 }) {
		t.Fatal("no ha llegado el informe automático")
	}
	if r := fmt.Sprint(rf.recibidos[0]["datos"].(map[string]any)["resumen"]); !strings.Contains(r, "0 equipos con panel web de 1 direcciones probadas") {
		t.Fatalf("resumen sin el recuento de equipos: %q", r)
	}
}

func TestInformeAutomaticoDesactivado(t *testing.T) {
	rf := &receptorFalso{}
	carpeta := t.TempDir()
	app := nuevoConInformes(t, rf.servir(t).URL, carpeta)
	if !strings.Contains(get(t, app.URL+"/informe/auto"), `"activo":true`) {
		t.Fatal("deberían estar activados por defecto")
	}
	r, err := http.Post(app.URL+"/informe/auto", "application/json", strings.NewReader(`{"activo":false}`))
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	// la elección se recuerda al volver a abrir la app
	app2 := nuevoConInformes(t, rf.servir(t).URL, carpeta)
	if !strings.Contains(get(t, app2.URL+"/informe/auto"), `"activo":false`) {
		t.Fatal("no recuerda que se desactivaron")
	}
	get(t, app2.URL+"/analyze")
	time.Sleep(4500 * time.Millisecond)
	if n := rf.cuantos(); n != 0 {
		t.Fatalf("ha enviado %d informes estando desactivados", n)
	}
}

func TestSinCarpetaNoHayInformesAutomaticos(t *testing.T) {
	srv := nuevo(t, "")
	if !strings.Contains(get(t, srv.URL+"/informe/auto"), `"disponible":false`) {
		t.Fatal("sin carpeta de datos no deberían estar disponibles")
	}
}

// En Windows, la casilla del instalador se guarda en la carpeta común del equipo (ProgramData) y
// vale mientras el usuario no elija otra cosa en la app.
func TestEleccionDelInstaladorEnLaCarpetaComun(t *testing.T) {
	comun := t.TempDir()
	t.Setenv("ProgramData", comun)
	if err := os.MkdirAll(filepath.Join(comun, "Alinea"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(comun, "Alinea", archivoInformesAuto), []byte("no"), 0o644); err != nil {
		t.Fatal(err)
	}
	rf := &receptorFalso{}
	app := nuevoConInformes(t, rf.servir(t).URL, t.TempDir())
	if !strings.Contains(get(t, app.URL+"/informe/auto"), `"activo":false`) {
		t.Fatal("no respeta lo marcado al instalar")
	}
	r, err := http.Post(app.URL+"/informe/auto", "application/json", strings.NewReader(`{"activo":true}`))
	if err != nil {
		t.Fatal(err)
	}
	r.Body.Close()
	if !strings.Contains(get(t, app.URL+"/informe/auto"), `"activo":true`) {
		t.Fatal("la elección en la app debería mandar sobre la del instalador")
	}
}

// Tras entrar, el informe dice si hubo lectura o por qué no: «entra pero no hay enlace» no puede
// llegar como un éxito.
func TestMotivoTrasLeer(t *testing.T) {
	v := -67
	casos := []struct {
		valor  *int
		aviso  string
		quiere string
	}{
		{&v, "", "Conecta y lee la señal"},
		{nil, lectura.AvisoSinEnlace, "Entra en la antena, pero no tiene enlace con la otra"},
		{nil, lectura.AvisoSinRespuesta, "Entra en la antena, pero luego no responde"},
		{nil, lectura.AvisoLecturaNoValida, "Hay enlace, pero la lectura no es válida"},
		{nil, lectura.AvisoEnlaceCortado, "Entra en la antena, pero se corta el enlace"},
		{nil, "", "Entra en la antena, sin lectura todavía"},
	}
	for _, c := range casos {
		if m, d := motivoTrasLeer(c.valor, c.aviso); m != c.quiere || d == "" {
			t.Errorf("(%v, %q) = %q, %q; quiero %q con detalle", c.valor, c.aviso, m, d, c.quiere)
		}
	}
	if _, d := motivoTrasLeer(&v, ""); d != "-67 dBm" {
		t.Errorf("detalle con cifra = %q", d)
	}
}

func TestResumenInformeSinDosPuntosColgando(t *testing.T) {
	if r := resumenInforme("Conecta y lee la señal", ""); r != "Conecta y lee la señal" {
		t.Errorf("sin error: %q", r)
	}
	if r := resumenInforme("No conecta", "clave incorrecta"); r != "No conecta: clave incorrecta" {
		t.Errorf("con error: %q", r)
	}
}

// Si tras entrar ya no hay antena activa (se paró), el informe no espera ni dice que conecta bien.
func TestInformeTrasEntrarSinLectura(t *testing.T) {
	rf := &receptorFalso{}
	cat, err := catalogo.Nuevo("", "")
	if err != nil {
		t.Fatal(err)
	}
	s, err := Nuevo(Config{Puerto: 8101, Version: "test", Catalogo: cat, Sistema: sisFalso{},
		IPLocal: func() string { return "10.9.8.7" }, Hosts: func() []string { return nil },
		URLInformes: rf.servir(t).URL, Carpeta: t.TempDir()})
	if err != nil {
		t.Fatal(err)
	}
	s.informeTrasConectar("gargoyle", "10.9.8.20", "", map[string]any{"ok": true})
	s.informeTrasConectar("gargoyle", "10.9.8.20", "", map[string]any{"ok": true}) // vuelve a entrar
	if !esperar(t, func() bool { return rf.cuantos() >= 1 }) {
		t.Fatal("no ha llegado el informe")
	}
	time.Sleep(300 * time.Millisecond)
	if n := rf.cuantos(); n != 1 {
		t.Fatalf("han llegado %d informes, quiero 1", n)
	}
	rf.mu.Lock()
	d := rf.recibidos[0]
	rf.mu.Unlock()
	if c := d["comentario"].(string); c != "Automático: Entra en la antena, sin lectura todavía" {
		t.Errorf("comentario = %q", c)
	}
}
